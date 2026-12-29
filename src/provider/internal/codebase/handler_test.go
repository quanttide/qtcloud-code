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

const validAppYAML = `name: identity
entities:
  classes:
    title: 班级
    fields:
      name: {type: string, required: true}
views:
  - id: classes-table
    title: 班级列表
    type: table
    entity: classes
    columns: [name]
`

func TestCodebaseFiles(t *testing.T) {
	mux, _ := newMux(t)
	if code := do(mux, http.MethodGet, "/codebases/identity/files", "").Code; code != http.StatusNotFound {
		t.Fatalf("代码库不存在时列文件 = %d, want 404", code)
	}
	createCodebase(t, mux)

	t.Run("app.yaml 校验", func(t *testing.T) {
		bad := doRaw(mux, http.MethodPut, "/codebases/identity/files/app.yaml", "name: Bad Name\n", nil)
		if bad.Code != http.StatusUnprocessableEntity || !strings.Contains(bad.Body.String(), "invalid_manifest") {
			t.Fatalf("非法 app.yaml = %d %s", bad.Code, bad.Body.String())
		}
		if code := do(mux, http.MethodGet, "/codebases/identity/files/app.yaml", "").Code; code != http.StatusNotFound {
			t.Fatalf("非法 app.yaml 不应写入 = %d", code)
		}
		ok := doRaw(mux, http.MethodPut, "/codebases/identity/files/app.yaml", validAppYAML, nil)
		if ok.Code != http.StatusOK {
			t.Fatalf("合法 app.yaml = %d %s", ok.Code, ok.Body.String())
		}
		again := doRaw(mux, http.MethodPut, "/codebases/identity/files/app.yaml", "name: [unclosed\n", nil)
		if again.Code != http.StatusUnprocessableEntity {
			t.Fatalf("非法 app.yaml 覆盖 = %d %s", again.Code, again.Body.String())
		}
		got := do(mux, http.MethodGet, "/codebases/identity/files/app.yaml", "")
		if got.Code != http.StatusOK || got.Body.String() != validAppYAML {
			t.Fatalf("非法写入不应改原文件 = %d %q", got.Code, got.Body.String())
		}
	})

	put := doRaw(mux, http.MethodPut, "/codebases/identity/files/src/main.js", "console.log(1)\n", map[string]string{"Content-Type": "text/plain"})
	if put.Code != http.StatusOK {
		t.Fatalf("写文件 = %d %s", put.Code, put.Body.String())
	}
	var f File
	if err := json.Unmarshal(put.Body.Bytes(), &f); err != nil {
		t.Fatalf("响应不是 File: %v", err)
	}
	if f.Name != "src/main.js" || f.ETag == "" || f.Size != int64(len("console.log(1)\n")) {
		t.Fatalf("文件字段不对: %+v", f)
	}

	if code := do(mux, http.MethodPut, "/codebases/identity/files/index.html", "<h1>hi</h1>").Code; code != http.StatusOK {
		t.Fatalf("写入口 = %d", code)
	}

	get := do(mux, http.MethodGet, "/codebases/identity/files/src/main.js", "")
	if get.Code != http.StatusOK || get.Body.String() != "console.log(1)\n" {
		t.Fatalf("读文件 = %d %q", get.Code, get.Body.String())
	}
	if get.Header().Get("ETag") == "" || get.Header().Get("Last-Modified") == "" {
		t.Fatalf("响应头缺 ETag / Last-Modified: %v", get.Header())
	}

	list := do(mux, http.MethodGet, "/codebases/identity/files", "")
	if list.Code != http.StatusOK {
		t.Fatalf("列文件 = %d %s", list.Code, list.Body.String())
	}
	body := list.Body.String()
	if !strings.Contains(body, `"name":"app.yaml"`) || !strings.Contains(body, `"name":"index.html"`) || !strings.Contains(body, `"name":"src/main.js"`) {
		t.Fatalf("列文件缺项: %s", body)
	}
	if strings.Index(body, "app.yaml") > strings.Index(body, "index.html") {
		t.Fatalf("文件未按 name 升序: %s", body)
	}

	conflict := doRaw(mux, http.MethodPut, "/codebases/identity/files/src/main.js", "changed", map[string]string{"If-Match": `"wrong"`})
	if conflict.Code != http.StatusConflict || !strings.Contains(conflict.Body.String(), "etag_mismatch") {
		t.Fatalf("If-Match 冲突 = %d %s", conflict.Code, conflict.Body.String())
	}
	matched := doRaw(mux, http.MethodPut, "/codebases/identity/files/src/main.js", "updated\n", map[string]string{"If-Match": `"` + f.ETag + `"`})
	if matched.Code != http.StatusOK {
		t.Fatalf("If-Match 匹配 = %d %s", matched.Code, matched.Body.String())
	}

	badPath := doRaw(mux, http.MethodPut, "/codebases/identity/files/a%5Cb", "x", nil)
	if badPath.Code != http.StatusBadRequest {
		t.Fatalf("非法路径 = %d %s", badPath.Code, badPath.Body.String())
	}
	traversal := doRaw(mux, http.MethodPut, "/codebases/identity/files/..%2Fescape.txt", "x", nil)
	if traversal.Code != http.StatusBadRequest && traversal.Code != http.StatusNotFound && traversal.Code != http.StatusMovedPermanently {
		t.Fatalf("路径穿越 = %d %s", traversal.Code, traversal.Body.String())
	}

	huge := strings.Repeat("a", maxFileBytes+1)
	tooLarge := doRaw(mux, http.MethodPut, "/codebases/identity/files/big.txt", huge, nil)
	if tooLarge.Code != http.StatusRequestEntityTooLarge || !strings.Contains(tooLarge.Body.String(), "payload_too_large") {
		t.Fatalf("超大文件 = %d", tooLarge.Code)
	}

	if code := do(mux, http.MethodDelete, "/codebases/identity/files/src/main.js", "").Code; code != http.StatusNoContent {
		t.Fatalf("删除文件 = %d", code)
	}
	if code := do(mux, http.MethodDelete, "/codebases/identity/files/src/main.js", "").Code; code != http.StatusNoContent {
		t.Fatalf("重复删除 = %d, want 204", code)
	}
	if code := do(mux, http.MethodGet, "/codebases/identity/files/src/main.js", "").Code; code != http.StatusNotFound {
		t.Fatalf("删除后读取 = %d, want 404", code)
	}
	if code := do(mux, http.MethodGet, "/codebases/identity/files/missing.txt", "").Code; code != http.StatusNotFound {
		t.Fatalf("读取不存在文件 = %d, want 404", code)
	}

	del := do(mux, http.MethodDelete, "/codebases/identity", "")
	if del.Code != http.StatusNoContent {
		t.Fatalf("删代码库 = %d", del.Code)
	}
	if code := do(mux, http.MethodGet, "/codebases/identity/files/app.yaml", "").Code; code != http.StatusNotFound {
		t.Fatalf("删代码库后读文件 = %d, want 404", code)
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

func TestContractGate(t *testing.T) {
	mux, st := newMux(t)
	if err := st.PutObject("contract.yaml", []byte("quality:\n  coverage_min: 80\n  blocked_on_fail: true\n  tests:\n    provider: go test ./...\n")); err != nil {
		t.Fatalf("写契约: %v", err)
	}
	if code := do(mux, http.MethodPost, "/codebases", `{"name":"web","title":"网页生成"}`).Code; code != http.StatusCreated {
		t.Fatalf("建代码库 = %d", code)
	}
	rec := do(mux, http.MethodPost, "/codebases/web/deliverables", `{"title":"落地页"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("建交付物 = %d", rec.Code)
	}
	var d Deliverable
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatalf("解析交付物: %v", err)
	}
	vurl := "/codebases/web/deliverables/" + d.ID + "/verification"
	surl := "/codebases/web/deliverables/" + d.ID + "/submit"

	if code := do(mux, http.MethodGet, vurl, "").Code; code != http.StatusNotFound {
		t.Fatalf("无自查结果读取 = %d, want 404", code)
	}
	if code := doRaw(mux, http.MethodPut, vurl, `{"coverage_percent": 50, "tests": [{"command":"go test ./...","status":"failed"}]}`, nil).Code; code != http.StatusOK {
		t.Fatalf("写自查结果 = %d", code)
	}
	blocked := do(mux, http.MethodPost, surl, "")
	if blocked.Code != http.StatusUnprocessableEntity || !strings.Contains(blocked.Body.String(), "contract_violation") || !strings.Contains(blocked.Body.String(), "coverage_min") || !strings.Contains(blocked.Body.String(), "quality.tests.provider") {
		t.Fatalf("闸门拦截 = %d %s", blocked.Code, blocked.Body.String())
	}

	if code := doRaw(mux, http.MethodPut, vurl, `{"coverage_percent": 90, "tests": [{"command":"go test ./...","status":"passed"}]}`, nil).Code; code != http.StatusOK {
		t.Fatalf("写合格自查结果 = %d", code)
	}
	ok := do(mux, http.MethodPost, surl, "")
	if ok.Code != http.StatusOK {
		t.Fatalf("过闸提交 = %d %s", ok.Code, ok.Body.String())
	}
	if err := json.Unmarshal(ok.Body.Bytes(), &d); err != nil {
		t.Fatalf("解析提交响应: %v", err)
	}
	if d.Status != "submitted" || d.Check == nil || d.Check.Verdict != "passed" || len(d.Check.Findings) != 0 {
		t.Fatalf("过闸结果 = %+v", d)
	}

	// submitted 后改文件：退回 draft，清判定与自查结果
	if code := doRaw(mux, http.MethodPut, "/codebases/web/deliverables/"+d.ID+"/files/index.html", "<h1>x</h1>", nil).Code; code != http.StatusOK {
		t.Fatalf("提交后写文件 = %d", code)
	}
	got := do(mux, http.MethodGet, "/codebases/web/deliverables/"+d.ID, "")
	var after Deliverable
	if err := json.Unmarshal(got.Body.Bytes(), &after); err != nil {
		t.Fatalf("解析交付物: %v", err)
	}
	if after.Status != "draft" || after.Check != nil {
		t.Fatalf("改文件后应退回 draft 并清判定: %+v", after)
	}
	if code := do(mux, http.MethodGet, vurl, "").Code; code != http.StatusNotFound {
		t.Fatalf("改文件后自查结果应失效 = %d, want 404", code)
	}

	// 校验：自查结果字段约束
	if code := doRaw(mux, http.MethodPut, vurl, `{"tests":[{"command":"x","status":"unknown"}]}`, nil).Code; code != http.StatusBadRequest {
		t.Fatalf("非法 status = %d, want 400", code)
	}
	if code := doRaw(mux, http.MethodPut, vurl, `{}`, nil).Code; code != http.StatusBadRequest {
		t.Fatalf("空自查结果 = %d, want 400", code)
	}
}
