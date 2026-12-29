package application

import (
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-code-provider/internal/manifest"
	"github.com/quanttide/qtcloud-code-provider/internal/store"
)

var (
	errInvalidSource = errors.New("source 只支持 draft / published")
	errNotPublished  = errors.New("应用尚未发布")
)

// contentFile 是内部只读内容接口返回的文件元信息。
type contentFile struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	ETag      string `json:"etag"`
	UpdatedAt string `json:"updated_at"`
}

// sourcePrefix 按 source（draft / published）返回应用内容所在的对象前缀。
func (h *Handler) sourcePrefix(app *Application, source string) (string, error) {
	switch strings.TrimSpace(source) {
	case "", "draft":
		return codebaseFilesPrefix(app.Codebase), nil
	case "published":
		if app.Published == nil || app.Published.Version == "" {
			return "", errNotPublished
		}
		return publishedVersionPrefix(app.Name, app.Published.Version), nil
	default:
		return "", errInvalidSource
	}
}

func (h *Handler) resolveContentSource(w http.ResponseWriter, r *http.Request) (string, bool) {
	app, ok := h.loadTarget(w, r)
	if !ok {
		return "", false
	}
	prefix, err := h.sourcePrefix(app, r.URL.Query().Get("source"))
	if err != nil {
		if errors.Is(err, errNotPublished) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return "", false
		}
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return "", false
	}
	return prefix, true
}

func (h *Handler) internalManifest(w http.ResponseWriter, r *http.Request) {
	prefix, ok := h.resolveContentSource(w, r)
	if !ok {
		return
	}
	raw, err := h.st.GetObject(prefix + "app.yaml")
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnprocessableEntity, "invalid_manifest", "app.yaml 不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取 app.yaml 失败: "+err.Error())
		return
	}
	m, err := manifest.Parse(raw)
	if err != nil {
		writeManifestError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (h *Handler) internalListFiles(w http.ResponseWriter, r *http.Request) {
	prefix, ok := h.resolveContentSource(w, r)
	if !ok {
		return
	}
	listing, err := h.st.ListObjects(prefix, "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "列出文件失败: "+err.Error())
		return
	}
	files := make([]contentFile, 0, len(listing.Objects))
	for _, obj := range listing.Objects {
		if strings.HasSuffix(obj.Key, "/") {
			continue
		}
		name := strings.TrimPrefix(obj.Key, prefix)
		if name == "" {
			continue
		}
		files = append(files, contentFile{
			Name:      name,
			Size:      obj.Size,
			ETag:      obj.ETag,
			UpdatedAt: obj.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	writeJSON(w, http.StatusOK, map[string]any{"files": files})
}

func (h *Handler) internalGetFile(w http.ResponseWriter, r *http.Request) {
	prefix, ok := h.resolveContentSource(w, r)
	if !ok {
		return
	}
	filePath, err := cleanFilePath(r.PathValue("path"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	key := prefix + filePath
	obj, err := h.st.StatObject(key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "文件不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取文件元信息失败: "+err.Error())
		return
	}
	data, err := h.st.GetObject(key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "文件不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取文件失败: "+err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	if obj.ETag != "" {
		w.Header().Set("ETag", `"`+obj.ETag+`"`)
	}
	if !obj.UpdatedAt.IsZero() {
		w.Header().Set("Last-Modified", obj.UpdatedAt.UTC().Format(http.TimeFormat))
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
