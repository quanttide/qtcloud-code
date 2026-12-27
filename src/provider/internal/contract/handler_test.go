package contract

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-code-provider/internal/store"
)

const testToken = "test-code-token"

func newMux(t *testing.T) *http.ServeMux {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	mux := http.NewServeMux()
	NewHandler(st, testToken).Register(mux)
	return mux
}

func call(mux *http.ServeMux, method, body string, headers map[string]string, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/contract", strings.NewReader(body))
	if token != "" {
		req.Header.Set(tokenHeader, token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestTokenRequired(t *testing.T) {
	mux := newMux(t)
	if rec := call(mux, http.MethodGet, "", nil, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("无令牌 = %d, want 403", rec.Code)
	}
	if rec := call(mux, http.MethodGet, "", nil, "wrong"); rec.Code != http.StatusForbidden {
		t.Fatalf("错误令牌 = %d, want 403", rec.Code)
	}
}

func TestContractLifecycle(t *testing.T) {
	mux := newMux(t)

	if rec := call(mux, http.MethodGet, "", nil, testToken); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `"not_found"`) {
		t.Fatalf("无契约读取 = %d %s", rec.Code, rec.Body.String())
	}

	if rec := call(mux, http.MethodPut, "a: [unclosed\n", nil, testToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("非法 YAML = %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(mux, http.MethodPut, "   \n", nil, testToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("空契约 = %d, want 400", rec.Code)
	}

	body := "quality:\n  coverage_min: 80\n"
	put := call(mux, http.MethodPut, body, nil, testToken)
	if put.Code != http.StatusOK {
		t.Fatalf("写契约 = %d %s", put.Code, put.Body.String())
	}
	var meta Contract
	if err := json.Unmarshal(put.Body.Bytes(), &meta); err != nil {
		t.Fatalf("契约响应不是 JSON: %v", err)
	}
	if meta.ETag == "" || meta.Size == 0 || meta.UpdatedAt == "" {
		t.Fatalf("契约元信息不完整: %+v", meta)
	}

	got := call(mux, http.MethodGet, "", nil, testToken)
	if got.Code != http.StatusOK {
		t.Fatalf("读契约 = %d %s", got.Code, got.Body.String())
	}
	if got.Body.String() != body {
		t.Fatalf("契约正文 = %q", got.Body.String())
	}
	if got.Header().Get("ETag") != `"`+meta.ETag+`"` {
		t.Fatalf("契约 ETag 响应头 = %q", got.Header().Get("ETag"))
	}
	if !strings.HasPrefix(got.Header().Get("Content-Type"), "application/yaml") {
		t.Fatalf("契约 Content-Type = %q", got.Header().Get("Content-Type"))
	}

	conflict := call(mux, http.MethodPut, "quality:\n  coverage_min: 90\n", map[string]string{"If-Match": `"wrong"`}, testToken)
	if conflict.Code != http.StatusConflict || !strings.Contains(conflict.Body.String(), "etag_mismatch") {
		t.Fatalf("契约 If-Match 冲突 = %d %s", conflict.Code, conflict.Body.String())
	}
	ok := call(mux, http.MethodPut, "quality:\n  coverage_min: 90\n", map[string]string{"If-Match": `"` + meta.ETag + `"`}, testToken)
	if ok.Code != http.StatusOK {
		t.Fatalf("契约 If-Match 匹配 = %d %s", ok.Code, ok.Body.String())
	}

	if rec := call(mux, http.MethodPost, "", nil, testToken); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST 契约 = %d, want 405", rec.Code)
	}

	if rec := call(mux, http.MethodDelete, "", nil, testToken); rec.Code != http.StatusNoContent {
		t.Fatalf("删除契约 = %d", rec.Code)
	}
	if rec := call(mux, http.MethodDelete, "", nil, testToken); rec.Code != http.StatusNoContent {
		t.Fatalf("重复删除契约 = %d, want 204", rec.Code)
	}
	if rec := call(mux, http.MethodGet, "", nil, testToken); rec.Code != http.StatusNotFound {
		t.Fatalf("删除后读契约 = %d, want 404", rec.Code)
	}
}
