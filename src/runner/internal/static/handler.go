// Package static 提供应用草稿预览与发布快照的静态内容服务。
//
// 路由：
//
//	GET/HEAD /preview/{app}/...  读取绑定代码库草稿（source=draft）
//	GET/HEAD /a/{app}/...        读取当前发布快照（source=published）
//
// 内容交付协议：按扩展名定 Content-Type（HTML 严格 text/html）、nosniff、
// inline、ETag/Last-Modified 条件请求 304、单段 Range 206、路径穿越拒绝、
// README.md / SOURCE.txt 不暴露、SPA 回退仅对无扩展名路径生效。
package static

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-code-runner/internal/contentsource"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Handler 是静态内容处理器。
type Handler struct {
	source contentsource.Source
}

// NewHandler 构造静态内容处理器。
func NewHandler(source contentsource.Source) *Handler {
	return &Handler{source: source}
}

// Register 挂载预览与发布访问路由。
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /preview/{app}", h.redirectToSlash)
	mux.HandleFunc("GET /preview/{app}/{path...}", h.handle(contentsource.SourceDraft))
	mux.HandleFunc("GET /a/{app}", h.redirectToSlash)
	mux.HandleFunc("GET /a/{app}/{path...}", h.handle(contentsource.SourcePublished))
}

func (h *Handler) redirectToSlash(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, r.URL.Path+"/", http.StatusMovedPermanently)
}

func (h *Handler) handle(from string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		app := r.PathValue("app")
		if !slugPattern.MatchString(app) {
			writeError(w, http.StatusBadRequest, "invalid_request", "应用名称不合法")
			return
		}
		rawPath := r.PathValue("path")
		filePath, err := cleanRequestPath(rawPath)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
			return
		}
		if isMetaFile(filePath) {
			writeError(w, http.StatusNotFound, "not_found", "文件不存在")
			return
		}

		reader, meta, err := h.source.Open(r.Context(), app, from, filePath)
		if err != nil {
			if !errors.Is(err, contentsource.ErrNotFound) {
				writeError(w, http.StatusBadGateway, "upstream_unavailable", "读取内容失败: "+err.Error())
				return
			}
			if !shouldFallback(rawPath) || filePath == "index.html" {
				writeError(w, http.StatusNotFound, "not_found", "文件不存在")
				return
			}
			reader, meta, err = h.source.Open(r.Context(), app, from, "index.html")
			if err != nil {
				if errors.Is(err, contentsource.ErrNotFound) {
					writeError(w, http.StatusNotFound, "not_found", "文件不存在")
					return
				}
				writeError(w, http.StatusBadGateway, "upstream_unavailable", "读取内容失败: "+err.Error())
				return
			}
			filePath = "index.html"
		}
		defer reader.Close()
		serveContent(w, r, from, filePath, reader, meta)
	}
}

// cleanRequestPath 把请求路径规整为应用内相对文件路径：
// 根路径与以 / 结尾的目录路径补 index.html；拒绝反斜杠、空段、. 与 ..。
func cleanRequestPath(raw string) (string, error) {
	if strings.Contains(raw, "\\") {
		return "", errors.New("文件路径不合法")
	}
	trimmed := strings.TrimPrefix(raw, "/")
	if trimmed == "" {
		return "index.html", nil
	}
	trailingSlash := strings.HasSuffix(trimmed, "/")
	trimmed = strings.TrimSuffix(trimmed, "/")
	if trimmed == "" {
		return "", errors.New("文件路径不合法")
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", errors.New("文件路径不合法")
		}
	}
	if trailingSlash {
		return trimmed + "/index.html", nil
	}
	return trimmed, nil
}

func isMetaFile(filePath string) bool {
	base := strings.ToLower(path.Base(filePath))
	return base == "readme.md" || base == "source.txt"
}

// shouldFallback 判断文件缺失时是否回退到入口 HTML：仅无扩展名的页面路径。
func shouldFallback(rawPath string) bool {
	trimmed := strings.TrimPrefix(rawPath, "/")
	if trimmed == "" || strings.HasSuffix(trimmed, "/") {
		return true
	}
	last := trimmed
	if i := strings.LastIndex(trimmed, "/"); i >= 0 {
		last = trimmed[i+1:]
	}
	return path.Ext(last) == ""
}

func serveContent(w http.ResponseWriter, r *http.Request, from, filePath string, reader io.ReadCloser, meta contentsource.Meta) {
	etag := meta.ETag
	if etag == "" {
		etag = weakETag(filePath, meta.Size, meta.Modified)
	}
	modified := meta.Modified

	cacheControl := cacheControlFor(from, filePath)
	hdr := w.Header()
	hdr.Set("Content-Type", contentTypeForPath(filePath))
	hdr.Set("X-Content-Type-Options", "nosniff")
	hdr.Set("Content-Disposition", "inline")
	hdr.Set("Accept-Ranges", "bytes")
	hdr.Set("Cache-Control", cacheControl)
	hdr.Set("ETag", etag)
	if !modified.IsZero() {
		hdr.Set("Last-Modified", modified.UTC().Format(http.TimeFormat))
	}

	if notModified(r, etag, modified) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	status := http.StatusOK
	rangeStart, rangeEnd := int64(0), int64(-1)
	if rangeHeader := strings.TrimSpace(r.Header.Get("Range")); rangeHeader != "" && meta.Size >= 0 {
		start, end, ok, valid := parseRange(rangeHeader, meta.Size)
		if !valid {
			hdr.Set("Content-Range", fmt.Sprintf("bytes */%d", meta.Size))
			writeError(w, http.StatusRequestedRangeNotSatisfiable, "invalid_request", "Range 不满足")
			return
		}
		if ok {
			status = http.StatusPartialContent
			rangeStart, rangeEnd = start, end
			hdr.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, meta.Size))
			hdr.Set("Content-Length", strconv.FormatInt(end-start+1, 10))
		}
	}
	if status == http.StatusOK && meta.Size >= 0 {
		hdr.Set("Content-Length", strconv.FormatInt(meta.Size, 10))
	}

	w.WriteHeader(status)
	if r.Method == http.MethodHead {
		return
	}
	if status == http.StatusPartialContent {
		if rangeStart > 0 {
			if _, err := io.CopyN(io.Discard, reader, rangeStart); err != nil {
				return
			}
		}
		_, _ = io.CopyN(w, reader, rangeEnd-rangeStart+1)
		return
	}
	_, _ = io.Copy(w, reader)
}

func notModified(r *http.Request, etag string, modified time.Time) bool {
	if inm := strings.TrimSpace(r.Header.Get("If-None-Match")); inm != "" {
		for _, candidate := range strings.Split(inm, ",") {
			candidate = strings.TrimSpace(candidate)
			if candidate == "*" {
				return true
			}
			if a, b := normalizeETag(candidate), normalizeETag(etag); a != "" && a == b {
				return true
			}
		}
		return false
	}
	if ims := strings.TrimSpace(r.Header.Get("If-Modified-Since")); ims != "" && !modified.IsZero() {
		if t, err := http.ParseTime(ims); err == nil {
			if !modified.Truncate(time.Second).After(t) {
				return true
			}
		}
	}
	return false
}

func normalizeETag(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToUpper(s), "W/") {
		s = strings.TrimSpace(s[2:])
	}
	return strings.Trim(s, `"`)
}

// parseRange 解析单段 Range。
// 返回值 valid=false 表示 Range 不合法或不满足；ok=false 且 valid=true 表示无可处理的 Range。
func parseRange(header string, size int64) (start, end int64, ok, valid bool) {
	if !strings.HasPrefix(strings.ToLower(header), "bytes=") {
		return 0, 0, false, true
	}
	spec := strings.TrimSpace(header[len("bytes="):])
	if spec == "" || strings.Contains(spec, ",") {
		return 0, 0, false, false
	}
	dash := strings.IndexByte(spec, '-')
	if dash < 0 {
		return 0, 0, false, false
	}
	left := strings.TrimSpace(spec[:dash])
	right := strings.TrimSpace(spec[dash+1:])
	if left == "" {
		suffix, err := strconv.ParseInt(right, 10, 64)
		if err != nil || suffix <= 0 || size == 0 {
			return 0, 0, false, false
		}
		if suffix >= size {
			return 0, size - 1, true, true
		}
		return size - suffix, size - 1, true, true
	}
	s, err := strconv.ParseInt(left, 10, 64)
	if err != nil || s < 0 {
		return 0, 0, false, false
	}
	if s >= size {
		return 0, 0, false, false
	}
	if right == "" {
		return s, size - 1, true, true
	}
	e, err := strconv.ParseInt(right, 10, 64)
	if err != nil || e < s {
		return 0, 0, false, false
	}
	if e >= size {
		e = size - 1
	}
	return s, e, true, true
}

func cacheControlFor(from, filePath string) string {
	if from == contentsource.SourceDraft {
		return "no-store"
	}
	switch strings.ToLower(path.Ext(filePath)) {
	case ".html", ".htm":
		return "public, max-age=0, must-revalidate"
	default:
		return "public, max-age=300"
	}
}

func contentTypeForPath(filePath string) string {
	switch strings.ToLower(path.Ext(filePath)) {
	case ".html", ".htm":
		return "text/html"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".mp4":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".ico":
		return "image/x-icon"
	case ".txt":
		return "text/plain; charset=utf-8"
	}
	return "application/octet-stream"
}

func weakETag(parts ...any) string {
	return fmt.Sprintf(`W/"%x"`, hashParts(parts))
}

func hashParts(parts []any) uint64 {
	const offset64 = 14695981039346656037
	const prime64 = 1099511628211
	h := uint64(offset64)
	for _, part := range parts {
		text := fmt.Sprint(part)
		for i := 0; i < len(text); i++ {
			h ^= uint64(text[i])
			h *= prime64
		}
		h ^= 0x1f
		h *= prime64
	}
	return h
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, `{"error":{"code":%q,"message":%q}}`+"\n", code, message)
}
