package views

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-code-runner/internal/contentsource"
	"github.com/quanttide/qtcloud-code-runner/internal/static"
)

const viewAppYAML = `
name: demo
entities:
  classes:
    fields:
      name: {type: string, required: true}
      grade: {type: string}
views:
  - id: classes-table
    title: 班级列表
    type: table
    entity: classes
    columns: [name, grade]
  - id: class-form
    title: 新建班级
    type: form
    entity: classes
    fields: [name, grade]
`

type fakeSource struct {
	files map[string]string
}

func (s *fakeSource) Open(_ context.Context, app, from, path string) (io.ReadCloser, contentsource.Meta, error) {
	content, ok := s.files[app+"|"+from+"|"+path]
	if !ok {
		return nil, contentsource.Meta{}, contentsource.ErrNotFound
	}
	return io.NopCloser(strings.NewReader(content)), contentsource.Meta{Name: path, Size: int64(len(content))}, nil
}

func newMux(t *testing.T) (*http.ServeMux, *fakeSource) {
	t.Helper()
	src := &fakeSource{files: map[string]string{
		"demo|draft|app.yaml":     viewAppYAML,
		"demo|draft|index.html":   "<h1>demo</h1>",
		"demo|published|app.yaml": viewAppYAML,
		"bad|draft|app.yaml":      "name: Bad Name\nentities:\n  items:\n    fields:\n      x: {type: money}\n",
	}}
	mux := http.NewServeMux()
	static.NewHandler(src).Register(mux)
	NewHandler(src).Register(mux)
	return mux, src
}

func get(mux *http.ServeMux, method, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestSDKAndViews(t *testing.T) {
	mux, _ := newMux(t)

	// 静态服务的通配路由不应吞掉 __sdk.js 与 __views
	sdk := get(mux, http.MethodGet, "/preview/demo/__sdk.js")
	if sdk.Code != http.StatusOK {
		t.Fatalf("预览 SDK = %d %s", sdk.Code, sdk.Body.String())
	}
	if sdk.Header().Get("Content-Type") != "text/javascript; charset=utf-8" || sdk.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("SDK 响应头不对: %v", sdk.Header())
	}
	if sdk.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("预览 SDK 缓存头 = %q", sdk.Header().Get("Cache-Control"))
	}
	for _, want := range []string{"window.qtcloudCode", "renderForm", "renderTable", `"/api/"`, `var APP = "demo";`, `var SOURCE = "draft";`} {
		if !strings.Contains(sdk.Body.String(), want) {
			t.Errorf("SDK 缺少 %q", want)
		}
	}
	if strings.Contains(sdk.Body.String(), "Authorization") {
		t.Fatal("SDK 不应持有或发送管理凭据")
	}

	pubSDK := get(mux, http.MethodGet, "/a/demo/__sdk.js")
	if pubSDK.Code != http.StatusOK || !strings.Contains(pubSDK.Body.String(), `var SOURCE = "published";`) {
		t.Fatalf("发布 SDK = %d", pubSDK.Code)
	}
	if !strings.HasPrefix(pubSDK.Header().Get("Cache-Control"), "public") {
		t.Fatalf("发布 SDK 缓存头 = %q", pubSDK.Header().Get("Cache-Control"))
	}

	table := get(mux, http.MethodGet, "/preview/demo/__views/classes-table")
	if table.Code != http.StatusOK || table.Header().Get("Content-Type") != "text/html" {
		t.Fatalf("表格视图 = %d %q", table.Code, table.Header().Get("Content-Type"))
	}
	for _, want := range []string{`src="../__sdk.js"`, `renderTable("classes-table"`, "班级列表"} {
		if !strings.Contains(table.Body.String(), want) {
			t.Errorf("表格视图缺少 %q: %s", want, table.Body.String())
		}
	}
	form := get(mux, http.MethodGet, "/preview/demo/__views/class-form")
	if form.Code != http.StatusOK || !strings.Contains(form.Body.String(), `renderForm("class-form"`) {
		t.Fatalf("表单视图 = %d %s", form.Code, form.Body.String())
	}
	pubView := get(mux, http.MethodGet, "/a/demo/__views/classes-table")
	if pubView.Code != http.StatusOK || !strings.HasPrefix(pubView.Header().Get("Cache-Control"), "public") {
		t.Fatalf("发布视图 = %d %q", pubView.Code, pubView.Header().Get("Cache-Control"))
	}

	// 静态文件仍正常
	index := get(mux, http.MethodGet, "/preview/demo/")
	if index.Code != http.StatusOK || index.Body.String() != "<h1>demo</h1>" {
		t.Fatalf("静态索引 = %d %q", index.Code, index.Body.String())
	}

	// 校验与错误
	if code := get(mux, http.MethodGet, "/preview/demo/__views/missing").Code; code != http.StatusNotFound {
		t.Fatalf("缺失视图 = %d, want 404", code)
	}
	if code := get(mux, http.MethodGet, "/a/missing/__views/classes-table").Code; code != http.StatusNotFound {
		t.Fatalf("未发布应用视图 = %d, want 404", code)
	}
	if code := get(mux, http.MethodGet, "/preview/Bad_App/__sdk.js").Code; code != http.StatusBadRequest {
		t.Fatalf("非法应用名 = %d, want 400", code)
	}
	if code := get(mux, http.MethodGet, "/preview/demo/__views/Bad_View").Code; code != http.StatusBadRequest {
		t.Fatalf("非法视图 id = %d, want 400", code)
	}
	bad := get(mux, http.MethodGet, "/preview/bad/__views/classes-table")
	if bad.Code != http.StatusUnprocessableEntity || !strings.Contains(bad.Body.String(), "invalid_manifest") || !strings.Contains(bad.Body.String(), "details") {
		t.Fatalf("非法 manifest 视图 = %d %s", bad.Code, bad.Body.String())
	}
	head := get(mux, http.MethodHead, "/preview/demo/__sdk.js")
	if head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Fatalf("HEAD SDK = %d body=%q", head.Code, head.Body.String())
	}
}
