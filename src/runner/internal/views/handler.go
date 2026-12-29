// Package views 提供运行时的薄 JS SDK 与标准表单/表格视图页面。
//
// 路由：
//
//	GET /preview/{app}/__sdk.js         预览页 SDK（读取草稿 manifest）
//	GET /a/{app}/__sdk.js               发布页 SDK（读取发布快照 manifest）
//	GET /preview/{app}/__views/{view}   按 manifest 的 view 渲染表单/表格页面
//	GET /a/{app}/__views/{view}         同上，读取发布快照
//
// SDK 只请求同源 `/api/{app}/...`，不持有任何管理凭据。
package views

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/quanttide/qtcloud-code-runner/internal/contentsource"
	"github.com/quanttide/qtcloud-code-runner/internal/manifest"
)

const maxManifestBytes = 1 << 20

var (
	appSlugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	viewIDPattern  = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

// Handler 是 SDK 与标准视图页面的处理器。
type Handler struct {
	source contentsource.Source
}

// NewHandler 构造处理器。
func NewHandler(source contentsource.Source) *Handler {
	return &Handler{source: source}
}

// Register 挂载 SDK 与视图路由。
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /preview/{app}/__sdk.js", h.sdk(contentsource.SourceDraft))
	mux.HandleFunc("GET /a/{app}/__sdk.js", h.sdk(contentsource.SourcePublished))
	mux.HandleFunc("GET /preview/{app}/__views/{view}", h.view(contentsource.SourceDraft))
	mux.HandleFunc("GET /a/{app}/__views/{view}", h.view(contentsource.SourcePublished))
}

func writeError(w http.ResponseWriter, status int, code, message string, details []manifest.Issue) {
	body := map[string]any{"code": code, "message": message}
	if len(details) > 0 {
		body["details"] = details
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": body})
}

func (h *Handler) loadManifest(ctx context.Context, app, from string) (*manifest.Manifest, int, string, []manifest.Issue) {
	rc, _, err := h.source.Open(ctx, app, from, "app.yaml")
	if err != nil {
		if errors.Is(err, contentsource.ErrNotFound) {
			if from == contentsource.SourcePublished {
				return nil, http.StatusNotFound, "发布快照不存在或缺少 app.yaml", nil
			}
			return nil, http.StatusUnprocessableEntity, "app.yaml 不存在", []manifest.Issue{{Message: "app.yaml 不存在"}}
		}
		return nil, http.StatusBadGateway, "读取 manifest 失败: " + err.Error(), nil
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, maxManifestBytes+1))
	if err != nil {
		return nil, http.StatusBadGateway, "读取 manifest 失败: " + err.Error(), nil
	}
	if len(data) > maxManifestBytes {
		return nil, http.StatusUnprocessableEntity, "app.yaml 超过 1 MiB", []manifest.Issue{{Message: "app.yaml 超过 1 MiB"}}
	}
	m, issues := manifest.Parse(data)
	if len(issues) > 0 {
		return nil, http.StatusUnprocessableEntity, "app.yaml 不合法", issues
	}
	return m, 0, "", nil
}

func (h *Handler) sdk(from string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		app := r.PathValue("app")
		if !appSlugPattern.MatchString(app) {
			writeError(w, http.StatusBadRequest, "invalid_request", "应用名称不合法", nil)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Disposition", "inline")
		if from == contentsource.SourceDraft {
			w.Header().Set("Cache-Control", "no-store")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=300")
		}
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodHead {
			return
		}
		_, _ = io.WriteString(w, sdkScript(app, from))
	}
}

func (h *Handler) view(from string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		app := r.PathValue("app")
		if !appSlugPattern.MatchString(app) {
			writeError(w, http.StatusBadRequest, "invalid_request", "应用名称不合法", nil)
			return
		}
		viewID := r.PathValue("view")
		if !viewIDPattern.MatchString(viewID) {
			writeError(w, http.StatusBadRequest, "invalid_request", "视图 id 不合法", nil)
			return
		}
		m, status, message, issues := h.loadManifest(r.Context(), app, from)
		if status != 0 {
			writeError(w, status, manifestErrorCode(status), message, issues)
			return
		}
		var view *manifest.View
		for i := range m.Views {
			if m.Views[i].ID == viewID {
				view = &m.Views[i]
				break
			}
		}
		if view == nil {
			writeError(w, http.StatusNotFound, "not_found", "视图不存在", nil)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Disposition", "inline")
		if from == contentsource.SourceDraft {
			w.Header().Set("Cache-Control", "no-store")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
		}
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodHead {
			return
		}
		_, _ = io.WriteString(w, viewPage(view))
	}
}

func manifestErrorCode(status int) string {
	switch status {
	case http.StatusUnprocessableEntity:
		return "invalid_manifest"
	case http.StatusNotFound:
		return "not_found"
	case http.StatusBadGateway:
		return "upstream_unavailable"
	default:
		return "invalid_request"
	}
}

func viewPage(view *manifest.View) string {
	renderFn := "renderForm"
	if view.Type == "table" {
		renderFn = "renderTable"
	}
	title := view.Title
	if title == "" {
		title = view.ID
	}
	viewIDJSON, _ := json.Marshal(view.ID)
	return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + html.EscapeString(title) + `</title>
<style>
body { font-family: system-ui, sans-serif; margin: 1.5rem; color: #1f2328; }
table { border-collapse: collapse; width: 100%; }
th, td { border: 1px solid #d0d7de; padding: 0.4rem 0.6rem; text-align: left; }
th { background: #f6f8fa; }
label { display: block; margin: 0.6rem 0; }
label span { display: block; margin-bottom: 0.2rem; }
input, textarea { width: 100%; max-width: 28rem; padding: 0.3rem; }
button { padding: 0.4rem 0.9rem; }
.qtcloud-message { color: #57606a; }
</style>
</head>
<body>
<div id="app"></div>
<script src="../__sdk.js"></script>
<script>
window.qtcloudCode.` + renderFn + `(` + string(viewIDJSON) + `, document.getElementById("app"));
</script>
</body>
</html>
`
}

func sdkScript(app, source string) string {
	appJSON, _ := json.Marshal(app)
	sourceJSON, _ := json.Marshal(source)
	script := strings.ReplaceAll(sdkTemplate, "__APP__", string(appJSON))
	return strings.ReplaceAll(script, "__SOURCE__", string(sourceJSON))
}

const sdkTemplate = `(function () {
  "use strict";
  var APP = __APP__;
  var SOURCE = __SOURCE__;

  function apiUrl(path, params) {
    var url = "/api/" + encodeURIComponent(APP) + path + "?source=" + encodeURIComponent(SOURCE);
    if (params) {
      Object.keys(params).forEach(function (key) {
        var value = params[key];
        if (value === undefined || value === null) return;
        url += "&" + encodeURIComponent(key) + "=" + encodeURIComponent(value);
      });
    }
    return url;
  }

  function request(path, options, params) {
    return fetch(apiUrl(path, params), options || {}).then(function (res) {
      if (res.status === 204) return null;
      return res.json().catch(function () { return {}; }).then(function (body) {
        if (!res.ok) {
          var err = (body && body.error) || {};
          var error = new Error(err.message || ("请求失败: " + res.status));
          error.code = err.code;
          error.details = err.details || [];
          throw error;
        }
        return body;
      });
    });
  }

  function schema() {
    return request("/schema");
  }

  function records(entity) {
    var base = "/records/" + encodeURIComponent(entity);
    var jsonHeaders = { "Content-Type": "application/json" };
    return {
      list: function (params) { return request(base, undefined, params); },
      create: function (data) {
        return request(base, { method: "POST", headers: jsonHeaders, body: JSON.stringify(data || {}) });
      },
      get: function (id) { return request(base + "/" + encodeURIComponent(id)); },
      update: function (id, data) {
        return request(base + "/" + encodeURIComponent(id), { method: "PATCH", headers: jsonHeaders, body: JSON.stringify(data || {}) });
      },
      remove: function (id) { return request(base + "/" + encodeURIComponent(id), { method: "DELETE" }); }
    };
  }

  function resolveContainer(container) {
    if (typeof container === "string") return document.querySelector(container);
    return container;
  }

  function el(tag, attrs, text) {
    var node = document.createElement(tag);
    if (attrs) {
      Object.keys(attrs).forEach(function (key) {
        if (key === "className") node.className = attrs[key];
        else if (key === "type") node.type = attrs[key];
        else if (key === "name") node.name = attrs[key];
        else if (key === "placeholder") node.placeholder = attrs[key];
        else node.setAttribute(key, attrs[key]);
      });
    }
    if (text !== undefined) node.textContent = text;
    return node;
  }

  function findView(m, viewId) {
    var views = m.views || [];
    for (var i = 0; i < views.length; i++) {
      if (views[i].id === viewId) return views[i];
    }
    throw new Error("视图不存在: " + viewId);
  }

  function fieldLabel(entity, name) {
    var decl = entity && entity.fields ? entity.fields[name] : null;
    return (decl && decl.title) || name;
  }

  function renderTable(viewId, container) {
    var root = resolveContainer(container);
    return schema().then(function (m) {
      var view = findView(m, viewId);
      var entity = m.entities[view.entity];
      var columns = view.columns || [];
      return records(view.entity).list({ limit: 200 }).then(function (data) {
        if (root) root.textContent = "";
        var wrap = el("div", { className: "qtcloud-view" });
        if (view.title) wrap.appendChild(el("h2", null, view.title));
        var table = el("table");
        var thead = el("thead");
        var headRow = el("tr");
        columns.forEach(function (column) {
          headRow.appendChild(el("th", null, fieldLabel(entity, column)));
        });
        thead.appendChild(headRow);
        table.appendChild(thead);
        var tbody = el("tbody");
        (data.records || []).forEach(function (rec) {
          var row = el("tr");
          columns.forEach(function (column) {
            var value = rec[column];
            row.appendChild(el("td", null, value === undefined || value === null ? "" : String(value)));
          });
          tbody.appendChild(row);
        });
        table.appendChild(tbody);
        wrap.appendChild(table);
        wrap.appendChild(el("p", { className: "qtcloud-message" }, "共 " + (data.total || 0) + " 条"));
        if (root) root.appendChild(wrap);
        return data;
      });
    });
  }

  function renderForm(viewId, container, options) {
    var root = resolveContainer(container);
    return schema().then(function (m) {
      var view = findView(m, viewId);
      var entity = m.entities[view.entity];
      var names = view.fields || [];
      if (root) root.textContent = "";
      var form = el("form", { className: "qtcloud-form" });
      if (view.title) form.appendChild(el("h2", null, view.title));
      var inputs = {};
      names.forEach(function (name) {
        var decl = (entity && entity.fields ? entity.fields[name] : null) || { type: "string" };
        var row = el("label", { className: "qtcloud-field" });
        row.appendChild(el("span", null, fieldLabel(entity, name) + (decl.required ? " *" : "")));
        var input;
        if (decl.type === "boolean") {
          input = el("input", { type: "checkbox", name: name });
        } else if (decl.type === "text") {
          input = el("textarea", { name: name });
        } else if (decl.type === "number") {
          input = el("input", { type: "number", name: name });
        } else if (decl.type === "date") {
          input = el("input", { type: "date", name: name });
        } else if (decl.type === "datetime") {
          input = el("input", { type: "text", name: name, placeholder: "2026-12-29T10:00:00Z" });
        } else {
          input = el("input", { type: "text", name: name });
        }
        if (decl.required && decl.type !== "boolean") input.required = true;
        row.appendChild(input);
        form.appendChild(row);
        inputs[name] = { input: input, decl: decl };
      });
      var submit = el("button", { type: "submit" }, "提交");
      form.appendChild(submit);
      var message = el("p", { className: "qtcloud-message" });
      form.appendChild(message);
      form.addEventListener("submit", function (evt) {
        evt.preventDefault();
        var data = {};
        names.forEach(function (name) {
          var item = inputs[name];
          var input = item.input;
          var decl = item.decl;
          if (decl.type === "boolean") { data[name] = !!input.checked; return; }
          var raw = input.value;
          if (raw === "" && !decl.required) return;
          if (decl.type === "number") data[name] = Number(raw);
          else data[name] = raw;
        });
        message.textContent = "提交中…";
        records(view.entity).create(data).then(function () {
          message.textContent = "已提交";
          form.reset();
          if (options && typeof options.onSubmitted === "function") options.onSubmitted();
        }).catch(function (err) {
          message.textContent = "提交失败：" + err.message;
        });
      });
      if (root) root.appendChild(form);
      return form;
    });
  }

  window.qtcloudCode = {
    app: APP,
    source: SOURCE,
    schema: schema,
    records: records,
    renderForm: renderForm,
    renderTable: renderTable
  };
})();
`
