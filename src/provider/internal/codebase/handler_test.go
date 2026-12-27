package codebase

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-code-provider/internal/auth/authtest"
	"github.com/quanttide/qtcloud-code-provider/internal/store"
)

var testBearer string

func newMux(t *testing.T) (*http.ServeMux, *store.FileStore) {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	a, token := authtest.New(t)
	testBearer = token
	NewHandler(st, a).Register(mux)
	return mux, st
}

func do(mux *http.ServeMux, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+testBearer)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func doRaw(mux *http.ServeMux, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+testBearer)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestTokenRequired(t *testing.T) {
	mux, _ := newMux(t)

	req := httptest.NewRequest(http.MethodGet, "/codebases", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无凭据 = %d, want 401", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/codebases", nil)
	req.Header.Set("Authorization", "Bearer wrong")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("错误凭据 = %d, want 401", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz = %d, want 200", rec.Code)
	}
}

func TestCodebaseLifecycle(t *testing.T) {
	mux, st := newMux(t)

	rec := do(mux, http.MethodPost, "/codebases",
		`{"name":"identity","title":"身份云","description":"身份与账号相关代码","target":"devops/identity"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建代码库 = %d %s", rec.Code, rec.Body.String())
	}
	var created Codebase
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("响应不是 Codebase: %v", err)
	}
	if created.ID == "" || created.CreatedAt == "" || created.UpdatedAt == "" || created.Target != "devops/identity" {
		t.Fatalf("服务端字段缺失: %+v", created)
	}

	list := do(mux, http.MethodGet, "/codebases", "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"identity"`) {
		t.Fatalf("列表 = %d %s", list.Code, list.Body.String())
	}

	got := do(mux, http.MethodGet, "/codebases/identity", "")
	if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"title":"身份云"`) {
		t.Fatalf("读取 = %d %s", got.Code, got.Body.String())
	}

	dup := do(mux, http.MethodPost, "/codebases", `{"name":"identity","title":"重复"}`)
	if dup.Code != http.StatusConflict {
		t.Fatalf("重名 = %d", dup.Code)
	}

	patched := do(mux, http.MethodPatch, "/codebases/identity",
		`{"title":"身份与认证","target":"devops/identity-cloud"}`)
	if patched.Code != http.StatusOK ||
		!strings.Contains(patched.Body.String(), `"title":"身份与认证"`) ||
		!strings.Contains(patched.Body.String(), `"target":"devops/identity-cloud"`) {
		t.Fatalf("更新 = %d %s", patched.Code, patched.Body.String())
	}

	changedName := do(mux, http.MethodPatch, "/codebases/identity", `{"name":"other"}`)
	if changedName.Code != http.StatusBadRequest {
		t.Fatalf("改名 = %d", changedName.Code)
	}

	md := do(mux, http.MethodGet, "/metadata", "")
	if md.Code != http.StatusOK || !strings.Contains(md.Body.String(), `"schema":"qtcloud.code/1"`) {
		t.Fatalf("metadata = %d %s", md.Code, md.Body.String())
	}
	raw, err := st.GetObject("metadata.json")
	if err != nil {
		t.Fatalf("metadata.json 未写入: %v", err)
	}
	if !strings.Contains(string(raw), `"identity"`) {
		t.Fatalf("metadata.json 未登记代码库: %s", string(raw))
	}

	del := do(mux, http.MethodDelete, "/codebases/identity", "")
	if del.Code != http.StatusNoContent {
		t.Fatalf("删除 = %d %s", del.Code, del.Body.String())
	}
	after := do(mux, http.MethodGet, "/codebases/identity", "")
	if after.Code != http.StatusNotFound {
		t.Fatalf("删除后读取 = %d", after.Code)
	}
}

func createCodebase(t *testing.T, mux *http.ServeMux) {
	t.Helper()
	rec := do(mux, http.MethodPost, "/codebases",
		`{"name":"identity","title":"身份云","target":"devops/identity"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建代码库 = %d %s", rec.Code, rec.Body.String())
	}
}

func TestDeliverableLifecycle(t *testing.T) {
	mux, _ := newMux(t)
	createCodebase(t, mux)

	rec := do(mux, http.MethodPost, "/codebases/identity/deliverables",
		`{"title":"登录接口","summary":"补齐登录与刷新令牌","base":"rev-001"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建交付物 = %d %s", rec.Code, rec.Body.String())
	}
	var d Deliverable
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatalf("响应不是 Deliverable: %v", err)
	}
	if d.ID == "" || d.Status != "draft" || d.Target != "devops/identity" || d.Base != "rev-001" {
		t.Fatalf("交付物字段不对: %+v", d)
	}

	list := do(mux, http.MethodGet, "/codebases/identity/deliverables", "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), d.ID) {
		t.Fatalf("交付物列表 = %d %s", list.Code, list.Body.String())
	}

	tooEarly := do(mux, http.MethodPatch, "/codebases/identity/deliverables/"+d.ID, `{"status":"assembled"}`)
	if tooEarly.Code != http.StatusConflict {
		t.Fatalf("draft 直接 assembled = %d", tooEarly.Code)
	}

	submitted := do(mux, http.MethodPost, "/codebases/identity/deliverables/"+d.ID+"/submit", "")
	if submitted.Code != http.StatusOK || !strings.Contains(submitted.Body.String(), `"status":"submitted"`) {
		t.Fatalf("提交 = %d %s", submitted.Code, submitted.Body.String())
	}

	again := do(mux, http.MethodPost, "/codebases/identity/deliverables/"+d.ID+"/submit", "")
	if again.Code != http.StatusOK {
		t.Fatalf("重复提交 = %d", again.Code)
	}

	assembled := do(mux, http.MethodPatch, "/codebases/identity/deliverables/"+d.ID, `{"status":"assembled"}`)
	if assembled.Code != http.StatusOK || !strings.Contains(assembled.Body.String(), `"status":"assembled"`) {
		t.Fatalf("装配 = %d %s", assembled.Code, assembled.Body.String())
	}

	rejectedAfter := do(mux, http.MethodPatch, "/codebases/identity/deliverables/"+d.ID, `{"status":"rejected"}`)
	if rejectedAfter.Code != http.StatusConflict {
		t.Fatalf("assembled 后 rejected = %d", rejectedAfter.Code)
	}

	rej := do(mux, http.MethodPost, "/codebases/identity/deliverables", `{"title":"驳回用例"}`)
	if rej.Code != http.StatusCreated {
		t.Fatalf("创建第二份 = %d", rej.Code)
	}
	var d2 Deliverable
	if err := json.Unmarshal(rej.Body.Bytes(), &d2); err != nil {
		t.Fatalf("解析交付物: %v", err)
	}
	if code := do(mux, http.MethodPost, "/codebases/identity/deliverables/"+d2.ID+"/submit", "").Code; code != http.StatusOK {
		t.Fatalf("提交第二份 = %d", code)
	}
	rejected := do(mux, http.MethodPatch, "/codebases/identity/deliverables/"+d2.ID, `{"status":"rejected"}`)
	if rejected.Code != http.StatusOK || !strings.Contains(rejected.Body.String(), `"status":"rejected"`) {
		t.Fatalf("驳回 = %d %s", rejected.Code, rejected.Body.String())
	}

	del := do(mux, http.MethodDelete, "/codebases/identity/deliverables/"+d.ID, "")
	if del.Code != http.StatusNoContent {
		t.Fatalf("删除交付物 = %d", del.Code)
	}
	if code := do(mux, http.MethodGet, "/codebases/identity/deliverables/"+d.ID, "").Code; code != http.StatusNotFound {
		t.Fatalf("删除后读取 = %d", code)
	}
}

func TestDeliverableFiles(t *testing.T) {
	mux, _ := newMux(t)
	createCodebase(t, mux)

	rec := do(mux, http.MethodPost, "/codebases/identity/deliverables", `{"title":"登录接口"}`)
	var d Deliverable
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatalf("解析交付物: %v", err)
	}
	base := "/codebases/identity/deliverables/" + d.ID + "/files/"

	put := doRaw(mux, http.MethodPut, base+"src/main.go", "package main\n", map[string]string{"Content-Type": "text/plain"})
	if put.Code != http.StatusOK {
		t.Fatalf("写文件 = %d %s", put.Code, put.Body.String())
	}
	var f File
	if err := json.Unmarshal(put.Body.Bytes(), &f); err != nil {
		t.Fatalf("响应不是 File: %v", err)
	}
	if f.Name != "src/main.go" || f.ETag == "" {
		t.Fatalf("文件字段不对: %+v", f)
	}

	get := do(mux, http.MethodGet, base+"src/main.go", "")
	if get.Code != http.StatusOK || get.Body.String() != "package main\n" {
		t.Fatalf("读文件 = %d %q", get.Code, get.Body.String())
	}
	if get.Header().Get("ETag") == "" || get.Header().Get("Last-Modified") == "" {
		t.Fatalf("响应头缺 ETag / Last-Modified: %v", get.Header())
	}

	list := do(mux, http.MethodGet, "/codebases/identity/deliverables/"+d.ID+"/files", "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"name":"src/main.go"`) {
		t.Fatalf("列文件 = %d %s", list.Code, list.Body.String())
	}

	conflict := doRaw(mux, http.MethodPut, base+"src/main.go", "changed", map[string]string{"If-Match": `"wrong"`})
	if conflict.Code != http.StatusConflict {
		t.Fatalf("If-Match 冲突 = %d %s", conflict.Code, conflict.Body.String())
	}
	ok := doRaw(mux, http.MethodPut, base+"src/main.go", "package main\n// ok\n", map[string]string{"If-Match": `"` + f.ETag + `"`})
	if ok.Code != http.StatusOK {
		t.Fatalf("If-Match 匹配 = %d %s", ok.Code, ok.Body.String())
	}

	bad := doRaw(mux, http.MethodPut, base+"a%5Cb", "x", map[string]string{"Content-Type": "text/plain"})
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("非法路径 = %d %s", bad.Code, bad.Body.String())
	}

	if code := do(mux, http.MethodPost, "/codebases/identity/deliverables/"+d.ID+"/submit", "").Code; code != http.StatusOK {
		t.Fatalf("提交 = %d", code)
	}
	if code := do(mux, http.MethodPatch, "/codebases/identity/deliverables/"+d.ID, `{"status":"assembled"}`).Code; code != http.StatusOK {
		t.Fatalf("装配 = %d", code)
	}
	locked := doRaw(mux, http.MethodPut, base+"src/main.go", "x", map[string]string{"Content-Type": "text/plain"})
	if locked.Code != http.StatusConflict {
		t.Fatalf("已装配后写文件 = %d %s", locked.Code, locked.Body.String())
	}

	del := do(mux, http.MethodDelete, "/codebases/identity/deliverables/"+d.ID, "")
	if del.Code != http.StatusNoContent {
		t.Fatalf("删除交付物 = %d", del.Code)
	}
	if code := do(mux, http.MethodGet, base+"src/main.go", "").Code; code != http.StatusNotFound {
		t.Fatalf("删除交付物后读文件 = %d", code)
	}
}
