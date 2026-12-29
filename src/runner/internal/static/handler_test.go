package static

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-code-runner/internal/contentsource"
)

type fakeFile struct {
	content  string
	etag     string
	modified time.Time
}

type fakeCall struct {
	app, from, path string
}

type fakeSource struct {
	files map[string]fakeFile
	calls []fakeCall
	err   error
}

func (f *fakeSource) Open(_ context.Context, app, from, path string) (io.ReadCloser, contentsource.Meta, error) {
	f.calls = append(f.calls, fakeCall{app: app, from: from, path: path})
	if f.err != nil {
		return nil, contentsource.Meta{}, f.err
	}
	file, ok := f.files[app+"|"+from+"|"+path]
	if !ok {
		return nil, contentsource.Meta{}, contentsource.ErrNotFound
	}
	return io.NopCloser(strings.NewReader(file.content)), contentsource.Meta{
		Name:     path,
		Size:     int64(len(file.content)),
		ETag:     file.etag,
		Modified: file.modified,
	}, nil
}

func newMux(src contentsource.Source) *http.ServeMux {
	mux := http.NewServeMux()
	NewHandler(src).Register(mux)
	return mux
}

func get(mux *http.ServeMux, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestStaticContentDelivery(t *testing.T) {
	modified := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	src := &fakeSource{files: map[string]fakeFile{
		"class-manager|draft|index.html":     {content: "<h1>draft</h1>", etag: `"d1"`, modified: modified},
		"class-manager|published|index.html": {content: "<h1>live</h1>", etag: `"p1"`, modified: modified},
		"class-manager|draft|main.js":        {content: "console.log(1)", etag: `"j1"`},
		"class-manager|draft|assets/app.css": {content: "body{}", etag: `"c1"`},
		"class-manager|draft|sub/index.html": {content: "<h1>sub</h1>", etag: `"s1"`},
		"class-manager|draft|about.html":     {content: "<h1>about</h1>", etag: `"a1"`},
	}}
	mux := newMux(src)

	rec := get(mux, http.MethodGet, "/preview/class-manager/", nil)
	if rec.Code != http.StatusOK || rec.Body.String() != "<h1>draft</h1>" {
		t.Fatalf("预览首页 = %d %q", rec.Code, rec.Body.String())
	}
	hdr := rec.Header()
	if hdr.Get("Content-Type") != "text/html" {
		t.Fatalf("HTML Content-Type 应严格为 text/html: %q", hdr.Get("Content-Type"))
	}
	if hdr.Get("X-Content-Type-Options") != "nosniff" || hdr.Get("Content-Disposition") != "inline" {
		t.Fatalf("安全与处置响应头缺失: %v", hdr)
	}
	if hdr.Get("Cache-Control") != "no-store" {
		t.Fatalf("预览缓存头 = %q", hdr.Get("Cache-Control"))
	}
	if hdr.Get("ETag") != `"d1"` || hdr.Get("Last-Modified") == "" || hdr.Get("Accept-Ranges") != "bytes" {
		t.Fatalf("内容元信息头缺失: %v", hdr)
	}

	live := get(mux, http.MethodGet, "/a/class-manager/", nil)
	if live.Code != http.StatusOK || live.Body.String() != "<h1>live</h1>" {
		t.Fatalf("发布首页 = %d %q", live.Code, live.Body.String())
	}
	if !strings.HasPrefix(live.Header().Get("Cache-Control"), "public") {
		t.Fatalf("发布缓存头 = %q", live.Header().Get("Cache-Control"))
	}
	if live.Header().Get("ETag") != `"p1"` {
		t.Fatalf("发布 ETag = %q", live.Header().Get("ETag"))
	}

	js := get(mux, http.MethodGet, "/preview/class-manager/main.js", nil)
	if js.Code != http.StatusOK || js.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
		t.Fatalf("JS = %d %q", js.Code, js.Header().Get("Content-Type"))
	}
	css := get(mux, http.MethodGet, "/preview/class-manager/assets/app.css", nil)
	if css.Code != http.StatusOK || css.Header().Get("Content-Type") != "text/css; charset=utf-8" {
		t.Fatalf("CSS = %d %q", css.Code, css.Header().Get("Content-Type"))
	}
	sub := get(mux, http.MethodGet, "/preview/class-manager/sub/", nil)
	if sub.Code != http.StatusOK || sub.Body.String() != "<h1>sub</h1>" {
		t.Fatalf("目录首页 = %d %q", sub.Code, sub.Body.String())
	}
	about := get(mux, http.MethodGet, "/preview/class-manager/about.html", nil)
	if about.Code != http.StatusOK || about.Body.String() != "<h1>about</h1>" {
		t.Fatalf("页面文件 = %d %q", about.Code, about.Body.String())
	}

	head := get(mux, http.MethodHead, "/preview/class-manager/", nil)
	if head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Fatalf("HEAD = %d body=%q", head.Code, head.Body.String())
	}
	if head.Header().Get("Content-Length") != strconv.Itoa(len("<h1>draft</h1>")) {
		t.Fatalf("HEAD Content-Length = %q", head.Header().Get("Content-Length"))
	}

	redirect := get(mux, http.MethodGet, "/preview/class-manager", nil)
	if redirect.Code != http.StatusMovedPermanently || redirect.Header().Get("Location") != "/preview/class-manager/" {
		t.Fatalf("无尾斜杠 = %d %q", redirect.Code, redirect.Header().Get("Location"))
	}
}

func TestRangeAndConditionalRequests(t *testing.T) {
	modified := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	src := &fakeSource{files: map[string]fakeFile{
		"app|draft|data.txt": {content: "0123456789", etag: `"r1"`, modified: modified},
	}}
	mux := newMux(src)

	cases := []struct {
		rangeHeader string
		wantStatus  int
		wantBody    string
		wantCR      string
	}{
		{"bytes=0-3", http.StatusPartialContent, "0123", "bytes 0-3/10"},
		{"bytes=-3", http.StatusPartialContent, "789", "bytes 7-9/10"},
		{"bytes=5-", http.StatusPartialContent, "56789", "bytes 5-9/10"},
		{"bytes=10-20", http.StatusRequestedRangeNotSatisfiable, "", "bytes */10"},
		{"bytes=3-1", http.StatusRequestedRangeNotSatisfiable, "", "bytes */10"},
	}
	for _, tc := range cases {
		rec := get(mux, http.MethodGet, "/preview/app/data.txt", map[string]string{"Range": tc.rangeHeader})
		if rec.Code != tc.wantStatus {
			t.Fatalf("Range %q 状态 = %d, want %d", tc.rangeHeader, rec.Code, tc.wantStatus)
		}
		if tc.wantStatus == http.StatusPartialContent {
			if rec.Body.String() != tc.wantBody {
				t.Fatalf("Range %q 正文 = %q, want %q", tc.rangeHeader, rec.Body.String(), tc.wantBody)
			}
			if rec.Header().Get("Content-Range") != tc.wantCR {
				t.Fatalf("Range %q Content-Range = %q", tc.rangeHeader, rec.Header().Get("Content-Range"))
			}
		} else if rec.Header().Get("Content-Range") != tc.wantCR {
			t.Fatalf("416 Content-Range = %q", rec.Header().Get("Content-Range"))
		}
	}

	// 条件请求
	notModified := get(mux, http.MethodGet, "/preview/app/data.txt", map[string]string{"If-None-Match": `"r1"`})
	if notModified.Code != http.StatusNotModified || notModified.Body.Len() != 0 {
		t.Fatalf("If-None-Match = %d body=%q", notModified.Code, notModified.Body.String())
	}
	weakMatch := get(mux, http.MethodGet, "/preview/app/data.txt", map[string]string{"If-None-Match": `W/"r1"`})
	if weakMatch.Code != http.StatusNotModified {
		t.Fatalf("弱 ETag 匹配 = %d", weakMatch.Code)
	}
	unchanged := get(mux, http.MethodGet, "/preview/app/data.txt",
		map[string]string{"If-Modified-Since": modified.Add(time.Hour).Format(http.TimeFormat)})
	if unchanged.Code != http.StatusNotModified {
		t.Fatalf("If-Modified-Since = %d", unchanged.Code)
	}
	changed := get(mux, http.MethodGet, "/preview/app/data.txt",
		map[string]string{"If-Modified-Since": modified.Add(-time.Hour).Format(http.TimeFormat)})
	if changed.Code != http.StatusOK {
		t.Fatalf("If-Modified-Since 早于修改时间 = %d", changed.Code)
	}
	conditionalRange := get(mux, http.MethodGet, "/preview/app/data.txt",
		map[string]string{"Range": "bytes=0-3", "If-None-Match": `"r1"`})
	if conditionalRange.Code != http.StatusNotModified {
		t.Fatalf("条件请求应优先于 Range: %d", conditionalRange.Code)
	}
}

func TestPathSafetyMetaAndSPAFallback(t *testing.T) {
	src := &fakeSource{files: map[string]fakeFile{
		"app|draft|index.html": {content: "<h1>spa</h1>", etag: `"i1"`},
		"app|draft|README.md":  {content: "secret", etag: `"m1"`},
		"app|draft|SOURCE.txt": {content: "secret", etag: `"m2"`},
	}}
	mux := newMux(src)

	for _, target := range []string{"/preview/app/README.md", "/preview/app/SOURCE.txt", "/preview/app/sub/README.md"} {
		if code := get(mux, http.MethodGet, target, nil).Code; code != http.StatusNotFound {
			t.Fatalf("%s = %d, want 404", target, code)
		}
	}
	for _, target := range []string{"/preview/app/..%2Fsecret.txt", "/preview/app/%2e%2e%2fsecret.txt", "/preview/app/a%5Cb"} {
		rec := get(mux, http.MethodGet, target, nil)
		if rec.Code != http.StatusBadRequest && rec.Code != http.StatusNotFound {
			t.Fatalf("%s = %d, want 400/404", target, rec.Code)
		}
	}

	spa := get(mux, http.MethodGet, "/preview/app/about", nil)
	if spa.Code != http.StatusOK || spa.Body.String() != "<h1>spa</h1>" || spa.Header().Get("Content-Type") != "text/html" {
		t.Fatalf("SPA 回退 = %d %q %q", spa.Code, spa.Body.String(), spa.Header().Get("Content-Type"))
	}
	deep := get(mux, http.MethodGet, "/preview/app/users/42", nil)
	if deep.Code != http.StatusOK || deep.Body.String() != "<h1>spa</h1>" {
		t.Fatalf("深层 SPA 回退 = %d %q", deep.Code, deep.Body.String())
	}
	missingJS := get(mux, http.MethodGet, "/preview/app/missing.js", nil)
	if missingJS.Code != http.StatusNotFound {
		t.Fatalf("缺失静态资源不得回退 HTML: %d %q", missingJS.Code, missingJS.Body.String())
	}
	invalidApp := get(mux, http.MethodGet, "/preview/Bad_App/", nil)
	if invalidApp.Code != http.StatusBadRequest {
		t.Fatalf("非法应用名 = %d, want 400", invalidApp.Code)
	}
}

func TestPreviewAndPublishedIsolation(t *testing.T) {
	src := &fakeSource{files: map[string]fakeFile{
		"app|draft|index.html":     {content: "draft", etag: `"d"`},
		"app|published|index.html": {content: "published", etag: `"p"`},
	}}
	mux := newMux(src)
	if rec := get(mux, http.MethodGet, "/preview/app/", nil); rec.Body.String() != "draft" {
		t.Fatalf("预览应读草稿: %q", rec.Body.String())
	}
	if rec := get(mux, http.MethodGet, "/a/app/", nil); rec.Body.String() != "published" {
		t.Fatalf("发布应读快照: %q", rec.Body.String())
	}
	if len(src.calls) != 2 || src.calls[0].from != contentsource.SourceDraft || src.calls[1].from != contentsource.SourcePublished {
		t.Fatalf("来源调用不对: %+v", src.calls)
	}
}

func TestUpstreamFailure(t *testing.T) {
	src := &fakeSource{err: errors.New("provider down")}
	mux := newMux(src)
	rec := get(mux, http.MethodGet, "/preview/app/", nil)
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "upstream_unavailable") {
		t.Fatalf("上游失败 = %d %s", rec.Code, rec.Body.String())
	}
}
