package provider

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-code-runner/internal/contentsource"
)

func TestClientOpen(t *testing.T) {
	modified := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	var gotPath, gotSource, gotAuth, gotRaw string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotRaw = r.URL.EscapedPath()
		gotSource = r.URL.Query().Get("source")
		gotAuth = r.Header.Get("Authorization")
		if r.URL.Path != "/internal/applications/class-manager/files/src/main.js" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Length", "5")
		w.Header().Set("ETag", `"etag-1"`)
		w.Header().Set("Last-Modified", modified.Format(http.TimeFormat))
		_, _ = w.Write([]byte("hello"))
	}))
	defer srv.Close()

	c := New(Config{BaseURL: srv.URL + "/", Token: "tok"})
	rc, meta, err := c.Open(context.Background(), "class-manager", contentsource.SourceDraft, "src/main.js")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rc.Close()
	body, _ := io.ReadAll(rc)
	if string(body) != "hello" {
		t.Fatalf("正文 = %q", body)
	}
	if gotPath != "/internal/applications/class-manager/files/src/main.js" {
		t.Fatalf("服务端收到路径 = %q", gotPath)
	}
	if !strings.Contains(gotRaw, "%2F") {
		t.Fatalf("多段路径应以 %%2F 编码通过网关: %q", gotRaw)
	}
	if gotSource != "draft" || gotAuth != "Bearer tok" {
		t.Fatalf("source=%q auth=%q", gotSource, gotAuth)
	}
	if meta.Name != "src/main.js" || meta.Size != 5 || meta.ETag != `"etag-1"` || !meta.Modified.Equal(modified) {
		t.Fatalf("meta = %+v", meta)
	}
}

func TestClientErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("source") {
		case "published":
			http.NotFound(w, r)
		default:
			http.Error(w, `{"error":{"code":"internal_error","message":"boom"}}`, http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	c := New(Config{BaseURL: srv.URL})
	if _, _, err := c.Open(context.Background(), "app", contentsource.SourcePublished, "index.html"); !errors.Is(err, contentsource.ErrNotFound) {
		t.Fatalf("404 应映射 ErrNotFound: %v", err)
	}
	if _, _, err := c.Open(context.Background(), "app", contentsource.SourceDraft, "index.html"); err == nil || errors.Is(err, contentsource.ErrNotFound) {
		t.Fatalf("500 应为上游错误: %v", err)
	}

	empty := New(Config{})
	if _, _, err := empty.Open(context.Background(), "app", contentsource.SourceDraft, "index.html"); err == nil {
		t.Fatal("未配置基址应报错")
	}
}
