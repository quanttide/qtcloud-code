// Package application 提供应用（Application）的 HTTP 处理器。
//
// 应用引用一个代码库（缺省与 name 同名），承接运行、发布与记录归属：
//
//	GET    /applications                          列出应用
//	POST   /applications                          创建应用（必要时一并创建绑定代码库）
//	GET    /applications/{app}                    读取应用（含 app.yaml 的 manifest 投影）
//	DELETE /applications/{app}                    删除应用与发布快照（不删代码库）
//	POST   /applications/{app}/run                校验 Runner 并返回草稿预览地址
//	POST   /applications/{app}/publish            发布前静态检查并冻结发布快照
//
// 内部只读内容接口（供 Runner 读取草稿或发布快照）见 content.go。
// 对象键：applications/<应用>.json、applications/<应用>/published/<版本>/<路径>。
package application

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-code-provider/internal/auth"
	"github.com/quanttide/qtcloud-code-provider/internal/codebase"
	"github.com/quanttide/qtcloud-code-provider/internal/manifest"
	"github.com/quanttide/qtcloud-code-provider/internal/store"
)

const (
	StatusDraft     = "draft"
	StatusPublished = "published"

	maxRequestBytes = 1 << 20
)

var (
	slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
)

// Published 是应用的发布指针。
type Published struct {
	Version     string `json:"version"`
	PublishedAt string `json:"published_at"`
	URL         string `json:"url"`
}

// Application 是接口返回的应用对象。
type Application struct {
	Name        string             `json:"name"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Codebase    string             `json:"codebase"`
	Manifest    *manifest.Manifest `json:"manifest,omitempty"`
	Status      string             `json:"status"`
	PreviewURL  string             `json:"preview_url"`
	AccessURL   string             `json:"access_url"`
	Published   *Published         `json:"published,omitempty"`
	CreatedAt   string             `json:"created_at"`
	UpdatedAt   string             `json:"updated_at"`
}

// Config 是应用处理器的运行配置。
type Config struct {
	// RunnerBaseURL 是 Runner 的基址（如 https://apps.code.cloud.quanttide.com）。
	RunnerBaseURL string
	// HTTPClient 用于探测 Runner；缺省 5 秒超时。
	HTTPClient *http.Client
}

// Handler 是应用端点与内部内容接口的 HTTP 处理器。
type Handler struct {
	st            store.Store
	a             *auth.Authenticator
	now           func() time.Time
	runnerBaseURL string
	httpClient    *http.Client
}

// NewHandler 构造处理器。
func NewHandler(st store.Store, a *auth.Authenticator, cfg Config) *Handler {
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	return &Handler{
		st:            st,
		a:             a,
		now:           time.Now,
		runnerBaseURL: strings.TrimRight(strings.TrimSpace(cfg.RunnerBaseURL), "/"),
		httpClient:    client,
	}
}

// Register 挂载应用业务路由与内部只读内容路由。
func (h *Handler) Register(mux *http.ServeMux) {
	sub := http.NewServeMux()
	sub.HandleFunc("GET /applications", h.list)
	sub.HandleFunc("POST /applications", h.create)
	sub.HandleFunc("GET /applications/{app}", h.get)
	sub.HandleFunc("DELETE /applications/{app}", h.delete)
	sub.HandleFunc("POST /applications/{app}/run", h.run)
	sub.HandleFunc("POST /applications/{app}/publish", h.publish)

	sub.HandleFunc("GET /internal/applications/{app}/manifest", h.internalManifest)
	sub.HandleFunc("GET /internal/applications/{app}/files", h.internalListFiles)
	sub.HandleFunc("GET /internal/applications/{app}/files/{path...}", h.internalGetFile)

	mux.Handle("/applications", h.a.Require(sub))
	mux.Handle("/applications/", h.a.Require(sub))
	mux.Handle("/internal/", h.a.Require(sub))
}

func applicationKey(name string) string {
	return "applications/" + name + ".json"
}

func applicationPrefix(name string) string {
	return "applications/" + name + "/"
}

func publishedPrefix(name string) string {
	return applicationPrefix(name) + "published/"
}

func publishedVersionPrefix(name, version string) string {
	return publishedPrefix(name) + version + "/"
}

func codebaseFilesPrefix(codebaseName string) string {
	return "codebases/" + codebaseName + "/files/"
}

func codebaseFileKey(codebaseName, path string) string {
	return codebaseFilesPrefix(codebaseName) + path
}

func validSlug(s string) bool {
	return slugPattern.MatchString(s)
}

func cleanFilePath(raw string) (string, error) {
	if raw == "" || strings.Contains(raw, "\\") {
		return "", errors.New("文件路径不合法")
	}
	segments := strings.Split(raw, "/")
	for _, seg := range segments {
		if seg == "" || seg == "." || seg == ".." {
			return "", errors.New("文件路径不合法")
		}
	}
	return strings.Join(segments, "/"), nil
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("app-%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	})
}

func (h *Handler) load(name string) (*Application, error) {
	raw, err := h.st.GetObject(applicationKey(name))
	if err != nil {
		return nil, err
	}
	var app Application
	if err := json.Unmarshal(raw, &app); err != nil {
		return nil, fmt.Errorf("解析应用: %w", err)
	}
	if app.Codebase == "" {
		app.Codebase = app.Name
	}
	return &app, nil
}

func allApplicationsFrom(st store.Store) ([]Application, error) {
	listing, err := st.ListObjects("applications/", "/")
	if err != nil {
		return nil, err
	}
	out := make([]Application, 0)
	for _, obj := range listing.Objects {
		if !strings.HasSuffix(obj.Key, ".json") {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(obj.Key, "applications/"), ".json")
		if name == "" || strings.Contains(name, "/") {
			continue
		}
		raw, err := st.GetObject(obj.Key)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return nil, err
		}
		var app Application
		if err := json.Unmarshal(raw, &app); err != nil {
			return nil, fmt.Errorf("解析应用 %s: %w", name, err)
		}
		if app.Codebase == "" {
			app.Codebase = app.Name
		}
		out = append(out, app)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// CodebaseInUse 查询代码库是否仍被应用引用（供代码库删除保护使用）。
func (h *Handler) CodebaseInUse(name string) (bool, error) {
	apps, err := allApplicationsFrom(h.st)
	if err != nil {
		return false, err
	}
	for _, app := range apps {
		if app.Codebase == name {
			return true, nil
		}
	}
	return false, nil
}

func (h *Handler) save(app *Application) error {
	raw, err := json.MarshalIndent(app, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(applicationKey(app.Name), raw)
}

func (h *Handler) loadTarget(w http.ResponseWriter, r *http.Request) (*Application, bool) {
	name := r.PathValue("app")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "应用名称不合法")
		return nil, false
	}
	app, err := h.load(name)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "应用不存在")
			return nil, false
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取应用失败: "+err.Error())
		return nil, false
	}
	return app, true
}

// readManifest 读取并解析绑定代码库根目录的 app.yaml；不存在时返回 nil, nil。
func (h *Handler) readManifest(codebaseName string) (*manifest.Manifest, error) {
	raw, err := h.st.GetObject(codebaseFileKey(codebaseName, "app.yaml"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return manifest.Parse(raw)
}

func writeManifestError(w http.ResponseWriter, err error) {
	var vErr *manifest.ValidationError
	if errors.As(err, &vErr) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_manifest", vErr.Error())
		return
	}
	writeError(w, http.StatusInternalServerError, "internal_error", "读取 manifest 失败: "+err.Error())
}

func (h *Handler) list(w http.ResponseWriter, _ *http.Request) {
	apps, err := allApplicationsFrom(h.st)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "列出应用失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"applications": apps})
}

type createRequest struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Codebase    string `json:"codebase"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if !validSlug(req.Name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "name 须匹配 ^[a-z0-9][a-z0-9-]*$")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "title 必填")
		return
	}
	codebaseName := strings.TrimSpace(req.Codebase)
	if codebaseName == "" {
		codebaseName = req.Name
	}
	if !validSlug(codebaseName) {
		writeError(w, http.StatusBadRequest, "invalid_request", "codebase 须匹配 ^[a-z0-9][a-z0-9-]*$")
		return
	}
	if _, err := h.load(req.Name); err == nil {
		writeError(w, http.StatusConflict, "conflict", "应用已存在")
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusInternalServerError, "internal_error", "检查应用失败: "+err.Error())
		return
	}
	if _, err := codebase.EnsureCodebase(h.st, codebaseName, req.Title); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "准备代码库失败: "+err.Error())
		return
	}
	projected, err := h.readManifest(codebaseName)
	if err != nil {
		writeManifestError(w, err)
		return
	}

	now := h.now().UTC().Format(time.RFC3339)
	app := Application{
		Name:        req.Name,
		Title:       req.Title,
		Description: req.Description,
		Codebase:    codebaseName,
		Manifest:    projected,
		Status:      StatusDraft,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := h.save(&app); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存应用失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, app)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	app, ok := h.loadTarget(w, r)
	if !ok {
		return
	}
	projected, err := h.readManifest(app.Codebase)
	if err != nil {
		writeManifestError(w, err)
		return
	}
	app.Manifest = projected
	writeJSON(w, http.StatusOK, app)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	app, ok := h.loadTarget(w, r)
	if !ok {
		return
	}
	if err := h.st.DeletePrefix(publishedPrefix(app.Name)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除发布快照失败: "+err.Error())
		return
	}
	if err := h.st.DeleteObject(applicationKey(app.Name)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除应用失败: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) run(w http.ResponseWriter, r *http.Request) {
	app, ok := h.loadTarget(w, r)
	if !ok {
		return
	}
	if h.runnerBaseURL == "" {
		writeError(w, http.StatusBadGateway, "upstream_unavailable", "未配置 QTCLOUD_CODE_RUNNER_BASE_URL")
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, h.runnerBaseURL+"/healthz", nil)
	if err != nil {
		writeError(w, http.StatusBadGateway, "upstream_unavailable", "构造 Runner 请求失败: "+err.Error())
		return
	}
	resp, err := h.httpClient.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, "upstream_unavailable", "Runner 不可达: "+err.Error())
		return
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxRequestBytes))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		writeError(w, http.StatusBadGateway, "upstream_unavailable", fmt.Sprintf("Runner 健康检查返回 %d", resp.StatusCode))
		return
	}
	previewURL := h.runnerBaseURL + "/preview/" + app.Name + "/"
	app.PreviewURL = previewURL
	app.UpdatedAt = h.now().UTC().Format(time.RFC3339)
	if err := h.save(app); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存应用失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"app":         app.Name,
		"preview_url": previewURL,
	})
}

func nextVersion(prev *Published) string {
	if prev == nil || prev.Version == "" {
		return "v1"
	}
	if strings.HasPrefix(prev.Version, "v") {
		if n, err := strconv.Atoi(strings.TrimPrefix(prev.Version, "v")); err == nil && n >= 1 {
			return fmt.Sprintf("v%d", n+1)
		}
	}
	return "v1"
}

func (h *Handler) publish(w http.ResponseWriter, r *http.Request) {
	app, ok := h.loadTarget(w, r)
	if !ok {
		return
	}
	m, err := h.readManifest(app.Codebase)
	if err != nil {
		writeManifestError(w, err)
		return
	}
	if m == nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_manifest", "app.yaml 不存在")
		return
	}
	if m.Name != app.Name {
		writeError(w, http.StatusUnprocessableEntity, "invalid_manifest",
			fmt.Sprintf("app.yaml 的 name %q 与应用 name %q 不一致", m.Name, app.Name))
		return
	}
	filesPrefix := codebaseFilesPrefix(app.Codebase)
	entry, err := h.st.GetObject(filesPrefix + "index.html")
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusBadRequest, "invalid_request", "缺少入口 index.html")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取入口失败: "+err.Error())
		return
	}
	missing, err := missingEntryDependencies(h.st, filesPrefix, entry)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "检查入口依赖失败: "+err.Error())
		return
	}
	if len(missing) > 0 {
		writeError(w, http.StatusBadRequest, "invalid_request",
			"入口 index.html 引用的资源不存在: "+strings.Join(missing, "、"))
		return
	}
	if h.runnerBaseURL == "" {
		writeError(w, http.StatusBadGateway, "upstream_unavailable", "未配置 QTCLOUD_CODE_RUNNER_BASE_URL")
		return
	}

	version := nextVersion(app.Published)
	targetPrefix := publishedVersionPrefix(app.Name, version)
	listing, err := h.st.ListObjects(filesPrefix, "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "列出代码库文件失败: "+err.Error())
		return
	}
	for _, obj := range listing.Objects {
		if strings.HasSuffix(obj.Key, "/") {
			continue
		}
		rel := strings.TrimPrefix(obj.Key, filesPrefix)
		if rel == "" {
			continue
		}
		data, err := h.st.GetObject(obj.Key)
		if err != nil {
			_ = h.st.DeletePrefix(targetPrefix)
			writeError(w, http.StatusInternalServerError, "internal_error", "读取代码库文件失败: "+err.Error())
			return
		}
		if err := h.st.PutObject(targetPrefix+rel, data); err != nil {
			_ = h.st.DeletePrefix(targetPrefix)
			writeError(w, http.StatusInternalServerError, "internal_error", "写入发布快照失败: "+err.Error())
			return
		}
	}

	now := h.now().UTC().Format(time.RFC3339)
	url := h.runnerBaseURL + "/a/" + app.Name + "/"
	app.Status = StatusPublished
	app.AccessURL = url
	app.Published = &Published{Version: version, PublishedAt: now, URL: url}
	app.UpdatedAt = now
	if err := h.save(app); err != nil {
		_ = h.st.DeletePrefix(targetPrefix)
		writeError(w, http.StatusInternalServerError, "internal_error", "保存应用发布指针失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"app":          app.Name,
		"version":      version,
		"url":          url,
		"published_at": now,
	})
}
