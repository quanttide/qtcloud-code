package application

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-code-provider/internal/auth/authtest"
	"github.com/quanttide/qtcloud-code-provider/internal/codebase"
	"github.com/quanttide/qtcloud-code-provider/internal/store"
)

type testEnv struct {
	t      *testing.T
	mux    *http.ServeMux
	st     store.Store
	bearer string
	app    *Handler
	runner *httptest.Server
}

func newEnv(t *testing.T, runnerStatus int) *testEnv {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	runner := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(runnerStatus)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(runner.Close)

	a, token := authtest.New(t)
	appHandler := NewHandler(st, a, Config{RunnerBaseURL: runner.URL})
	cbHandler := codebase.NewHandler(st, a)
	cbHandler.SetReferenceChecker(appHandler)
	mux := http.NewServeMux()
	cbHandler.Register(mux)
	appHandler.Register(mux)
	return &testEnv{t: t, mux: mux, st: st, bearer: token, app: appHandler, runner: runner}
}

func (e *testEnv) do(method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+e.bearer)
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}

func (e *testEnv) doNoAuth(method, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}

func (e *testEnv) putFile(codebaseName, path, content string) {
	e.t.Helper()
	if err := e.st.PutObject(codebaseFileKey(codebaseName, path), []byte(content)); err != nil {
		e.t.Fatalf("写文件 %s: %v", path, err)
	}
}

const validAppYAML = `name: class-manager
title: 班级管理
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

func TestApplicationLifecycle(t *testing.T) {
	env := newEnv(t, http.StatusOK)

	if rec := env.doNoAuth(http.MethodGet, "/applications"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("无凭据 = %d, want 401", rec.Code)
	}

	rec := env.do(http.MethodPost, "/applications",
		`{"name":"class-manager","title":"班级管理","description":"管理班级、登记学员、查询记录"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建应用 = %d %s", rec.Code, rec.Body.String())
	}
	var created Application
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("响应不是 Application: %v", err)
	}
	if created.Name != "class-manager" || created.Codebase != "class-manager" ||
		created.Status != StatusDraft || created.CreatedAt == "" || created.Manifest != nil {
		t.Fatalf("创建响应字段不对: %+v", created)
	}
	if _, err := env.st.GetObject("codebases/class-manager.json"); err != nil {
		t.Fatalf("缺省代码库未创建: %v", err)
	}

	dup := env.do(http.MethodPost, "/applications", `{"name":"class-manager","title":"重复"}`)
	if dup.Code != http.StatusConflict {
		t.Fatalf("重名应用 = %d", dup.Code)
	}
	for _, body := range []string{
		`{"name":"Bad Name","title":"x"}`,
		`{"name":"ok-name"}`,
		`{"name":"ok-name","title":"x","codebase":"bad codebase"}`,
	} {
		if code := env.do(http.MethodPost, "/applications", body).Code; code != http.StatusBadRequest {
			t.Fatalf("非法创建 %s = %d, want 400", body, code)
		}
	}

	explicit := env.do(http.MethodPost, "/applications",
		`{"name":"report","title":"报表","codebase":"shared-cb"}`)
	if explicit.Code != http.StatusCreated || !strings.Contains(explicit.Body.String(), `"codebase":"shared-cb"`) {
		t.Fatalf("显式 codebase = %d %s", explicit.Code, explicit.Body.String())
	}
	if _, err := env.st.GetObject("codebases/shared-cb.json"); err != nil {
		t.Fatalf("显式代码库未创建: %v", err)
	}

	list := env.do(http.MethodGet, "/applications", "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"class-manager"`) || !strings.Contains(list.Body.String(), `"report"`) {
		t.Fatalf("应用列表 = %d %s", list.Code, list.Body.String())
	}

	env.putFile("class-manager", "app.yaml", validAppYAML)
	got := env.do(http.MethodGet, "/applications/class-manager", "")
	if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"manifest":{"name":"class-manager"`) {
		t.Fatalf("读取应用含 manifest = %d %s", got.Code, got.Body.String())
	}

	env.putFile("class-manager", "app.yaml", "name: Bad Name\n")
	broken := env.do(http.MethodGet, "/applications/class-manager", "")
	if broken.Code != http.StatusUnprocessableEntity || !strings.Contains(broken.Body.String(), "invalid_manifest") {
		t.Fatalf("非法 app.yaml 读取 = %d %s", broken.Code, broken.Body.String())
	}
	env.putFile("class-manager", "app.yaml", validAppYAML)

	if code := env.do(http.MethodDelete, "/codebases/class-manager", "").Code; code != http.StatusConflict {
		t.Fatalf("删除仍被引用代码库 = %d, want 409", code)
	}
	if code := env.do(http.MethodDelete, "/applications/class-manager", "").Code; code != http.StatusNoContent {
		t.Fatalf("删除应用 = %d", code)
	}
	if code := env.do(http.MethodGet, "/applications/class-manager", "").Code; code != http.StatusNotFound {
		t.Fatalf("删除后读取 = %d, want 404", code)
	}
	if _, err := env.st.GetObject("codebases/class-manager.json"); err != nil {
		t.Fatalf("删除应用不应删代码库: %v", err)
	}
	if code := env.do(http.MethodDelete, "/codebases/class-manager", "").Code; code != http.StatusNoContent {
		t.Fatalf("解除引用后删代码库 = %d", code)
	}
	if code := env.do(http.MethodDelete, "/codebases/class-manager", "").Code; code != http.StatusNotFound {
		t.Fatalf("删除不存在代码库 = %d, want 404", code)
	}
}

func TestApplicationRunAndPublish(t *testing.T) {
	env := newEnv(t, http.StatusOK)
	rec := env.do(http.MethodPost, "/applications", `{"name":"class-manager","title":"班级管理"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建应用 = %d %s", rec.Code, rec.Body.String())
	}

	env.putFile("class-manager", "app.yaml", validAppYAML)

	noEntry := env.do(http.MethodPost, "/applications/class-manager/publish", "")
	if noEntry.Code != http.StatusBadRequest || !strings.Contains(noEntry.Body.String(), "index.html") {
		t.Fatalf("缺入口发布 = %d %s", noEntry.Code, noEntry.Body.String())
	}

	env.putFile("class-manager", "index.html",
		`<html><head><link rel="stylesheet" href="styles.css"></head><body><script src="./main.js"></script><a href="https://example.com/x">x</a><a href="#top">top</a></body></html>`)
	missing := env.do(http.MethodPost, "/applications/class-manager/publish", "")
	if missing.Code != http.StatusBadRequest {
		t.Fatalf("缺依赖发布 = %d %s", missing.Code, missing.Body.String())
	}
	if !strings.Contains(missing.Body.String(), "main.js") || !strings.Contains(missing.Body.String(), "styles.css") {
		t.Fatalf("缺依赖信息不全: %s", missing.Body.String())
	}

	env.putFile("class-manager", "main.js", "console.log('v1')\n")
	env.putFile("class-manager", "styles.css", "body{}\n")

	run := env.do(http.MethodPost, "/applications/class-manager/run", "")
	if run.Code != http.StatusOK || !strings.Contains(run.Body.String(), `"preview_url":"`+env.runner.URL+`/preview/class-manager/"`) {
		t.Fatalf("运行预览 = %d %s", run.Code, run.Body.String())
	}

	pub := env.do(http.MethodPost, "/applications/class-manager/publish", "")
	if pub.Code != http.StatusOK {
		t.Fatalf("发布 = %d %s", pub.Code, pub.Body.String())
	}
	var pubResp struct {
		App         string `json:"app"`
		Version     string `json:"version"`
		URL         string `json:"url"`
		PublishedAt string `json:"published_at"`
	}
	if err := json.Unmarshal(pub.Body.Bytes(), &pubResp); err != nil {
		t.Fatalf("解析发布响应: %v", err)
	}
	if pubResp.App != "class-manager" || pubResp.Version != "v1" || pubResp.URL != env.runner.URL+"/a/class-manager/" || pubResp.PublishedAt == "" {
		t.Fatalf("发布响应不对: %+v", pubResp)
	}

	got := env.do(http.MethodGet, "/applications/class-manager", "")
	var app Application
	if err := json.Unmarshal(got.Body.Bytes(), &app); err != nil {
		t.Fatalf("解析应用: %v", err)
	}
	if app.Status != StatusPublished || app.AccessURL != pubResp.URL || app.PreviewURL == "" ||
		app.Published == nil || app.Published.Version != "v1" {
		t.Fatalf("发布后应用字段不对: %+v", app)
	}

	// 草稿修改不影响已发布快照
	env.putFile("class-manager", "main.js", "console.log('v2')\n")
	publishedMain := env.do(http.MethodGet, "/internal/applications/class-manager/files/main.js?source=published", "")
	if publishedMain.Code != http.StatusOK || publishedMain.Body.String() != "console.log('v1')\n" {
		t.Fatalf("发布快照被草稿影响: %d %q", publishedMain.Code, publishedMain.Body.String())
	}
	draftMain := env.do(http.MethodGet, "/internal/applications/class-manager/files/main.js", "")
	if draftMain.Code != http.StatusOK || draftMain.Body.String() != "console.log('v2')\n" {
		t.Fatalf("草稿内容不对: %d %q", draftMain.Code, draftMain.Body.String())
	}

	again := env.do(http.MethodPost, "/applications/class-manager/publish", "")
	if again.Code != http.StatusOK || !strings.Contains(again.Body.String(), `"version":"v2"`) {
		t.Fatalf("二次发布 = %d %s", again.Code, again.Body.String())
	}
	v2Main := env.do(http.MethodGet, "/internal/applications/class-manager/files/main.js?source=published", "")
	if v2Main.Code != http.StatusOK || v2Main.Body.String() != "console.log('v2')\n" {
		t.Fatalf("v2 快照不对: %d %q", v2Main.Code, v2Main.Body.String())
	}
	// 旧版本保留
	if _, err := env.st.GetObject("applications/class-manager/published/v1/main.js"); err != nil {
		t.Fatalf("旧版本快照应保留: %v", err)
	}

	// manifest name 不一致拒绝发布
	if code := env.do(http.MethodPost, "/applications", `{"name":"other-app","title":"其他"}`).Code; code != http.StatusCreated {
		t.Fatalf("创建第二个应用 = %d", code)
	}
	env.putFile("other-app", "app.yaml", validAppYAML)
	env.putFile("other-app", "index.html", "<h1>x</h1>")
	mismatch := env.do(http.MethodPost, "/applications/other-app/publish", "")
	if mismatch.Code != http.StatusUnprocessableEntity || !strings.Contains(mismatch.Body.String(), "invalid_manifest") {
		t.Fatalf("manifest name 不一致 = %d %s", mismatch.Code, mismatch.Body.String())
	}

	// 缺 app.yaml 拒绝发布
	if code := env.do(http.MethodPost, "/applications", `{"name":"no-manifest","title":"无结构"}`).Code; code != http.StatusCreated {
		t.Fatalf("创建第三个应用 = %d", code)
	}
	env.putFile("no-manifest", "index.html", "<h1>x</h1>")
	noManifest := env.do(http.MethodPost, "/applications/no-manifest/publish", "")
	if noManifest.Code != http.StatusUnprocessableEntity || !strings.Contains(noManifest.Body.String(), "invalid_manifest") {
		t.Fatalf("缺 app.yaml 发布 = %d %s", noManifest.Code, noManifest.Body.String())
	}

	// 删除应用连带删除发布快照，保留代码库
	if code := env.do(http.MethodDelete, "/applications/class-manager", "").Code; code != http.StatusNoContent {
		t.Fatalf("删除应用 = %d", code)
	}
	if _, err := env.st.GetObject("applications/class-manager/published/v1/main.js"); err == nil {
		t.Fatalf("删除应用后发布快照应删除")
	}
	if _, err := env.st.GetObject("codebases/class-manager/files/main.js"); err != nil {
		t.Fatalf("删除应用不应删代码库文件: %v", err)
	}
}

func TestApplicationWithoutRunnerBase(t *testing.T) {
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	a, token := authtest.New(t)
	appHandler := NewHandler(st, a, Config{})
	mux := http.NewServeMux()
	appHandler.Register(mux)
	env := &testEnv{t: t, mux: mux, st: st, bearer: token, app: appHandler}
	if code := env.do(http.MethodPost, "/applications", `{"name":"class-manager","title":"班级管理"}`).Code; code != http.StatusCreated {
		t.Fatalf("创建应用 = %d", code)
	}
	env.putFile("class-manager", "app.yaml", validAppYAML)
	env.putFile("class-manager", "index.html", "<h1>hi</h1>")
	for _, action := range []string{"run", "publish"} {
		rec := env.do(http.MethodPost, "/applications/class-manager/"+action, "")
		if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "upstream_unavailable") {
			t.Fatalf("%s 未配置 Runner = %d %s", action, rec.Code, rec.Body.String())
		}
	}
}

func TestApplicationRunRunnerUnavailable(t *testing.T) {
	env := newEnv(t, http.StatusInternalServerError)
	if code := env.do(http.MethodPost, "/applications", `{"name":"class-manager","title":"班级管理"}`).Code; code != http.StatusCreated {
		t.Fatalf("创建应用 = %d", code)
	}
	run := env.do(http.MethodPost, "/applications/class-manager/run", "")
	if run.Code != http.StatusBadGateway || !strings.Contains(run.Body.String(), "upstream_unavailable") {
		t.Fatalf("Runner 不可用 = %d %s", run.Code, run.Body.String())
	}
}

func TestInternalContent(t *testing.T) {
	env := newEnv(t, http.StatusOK)
	if code := env.do(http.MethodPost, "/applications", `{"name":"class-manager","title":"班级管理"}`).Code; code != http.StatusCreated {
		t.Fatalf("创建应用 = %d", code)
	}

	list := env.do(http.MethodGet, "/internal/applications/class-manager/files", "")
	if list.Code != http.StatusOK || strings.TrimSpace(list.Body.String()) != `{"files":[]}` {
		t.Fatalf("空草稿列表 = %d %s", list.Code, list.Body.String())
	}
	noManifest := env.do(http.MethodGet, "/internal/applications/class-manager/manifest", "")
	if noManifest.Code != http.StatusUnprocessableEntity || !strings.Contains(noManifest.Body.String(), "invalid_manifest") {
		t.Fatalf("缺 manifest = %d %s", noManifest.Code, noManifest.Body.String())
	}

	env.putFile("class-manager", "app.yaml", validAppYAML)
	env.putFile("class-manager", "index.html", "<h1>hi</h1>")
	manifestResp := env.do(http.MethodGet, "/internal/applications/class-manager/manifest", "")
	if manifestResp.Code != http.StatusOK || !strings.Contains(manifestResp.Body.String(), `"name":"class-manager"`) {
		t.Fatalf("草稿 manifest = %d %s", manifestResp.Code, manifestResp.Body.String())
	}
	list = env.do(http.MethodGet, "/internal/applications/class-manager/files", "")
	if !strings.Contains(list.Body.String(), `"name":"app.yaml"`) || !strings.Contains(list.Body.String(), `"name":"index.html"`) {
		t.Fatalf("草稿列表 = %d %s", list.Code, list.Body.String())
	}

	unpublished := env.do(http.MethodGet, "/internal/applications/class-manager/files/index.html?source=published", "")
	if unpublished.Code != http.StatusNotFound {
		t.Fatalf("未发布读快照 = %d, want 404", unpublished.Code)
	}
	if code := env.do(http.MethodGet, "/internal/applications/class-manager/files/index.html?source=bogus", "").Code; code != http.StatusBadRequest {
		t.Fatalf("非法 source = %d, want 400", code)
	}
	if code := env.do(http.MethodGet, "/internal/applications/missing/files", "").Code; code != http.StatusNotFound {
		t.Fatalf("不存在应用 = %d, want 404", code)
	}
	if code := env.do(http.MethodGet, "/internal/applications/class-manager/files/a%5Cb", "").Code; code != http.StatusBadRequest {
		t.Fatalf("非法路径 = %d, want 400", code)
	}

	if code := env.do(http.MethodPost, "/applications/class-manager/publish", "").Code; code != http.StatusOK {
		t.Fatalf("发布 = %d", code)
	}
	pubManifest := env.do(http.MethodGet, "/internal/applications/class-manager/manifest?source=published", "")
	if pubManifest.Code != http.StatusOK || !strings.Contains(pubManifest.Body.String(), `"name":"class-manager"`) {
		t.Fatalf("发布快照 manifest = %d %s", pubManifest.Code, pubManifest.Body.String())
	}
	pubIndex := env.do(http.MethodGet, "/internal/applications/class-manager/files/index.html?source=published", "")
	if pubIndex.Code != http.StatusOK || pubIndex.Body.String() != "<h1>hi</h1>" {
		t.Fatalf("发布快照文件 = %d %q", pubIndex.Code, pubIndex.Body.String())
	}
	if pubIndex.Header().Get("ETag") == "" || pubIndex.Header().Get("Last-Modified") == "" {
		t.Fatalf("快照响应头缺 ETag / Last-Modified: %v", pubIndex.Header())
	}
}

func TestPublishIgnoresRunnerProvidedRefs(t *testing.T) {
	env := newEnv(t, http.StatusOK)
	if code := env.do(http.MethodPost, "/applications", `{"name":"class-manager","title":"班级管理"}`).Code; code != http.StatusCreated {
		t.Fatalf("创建应用 = %d", code)
	}
	env.putFile("class-manager", "app.yaml", validAppYAML)
	env.putFile("class-manager", "index.html",
		`<script src="__sdk.js"></script><a href="__views/classes-table">view</a><a href="__views/missing">x</a>`)
	pub := env.do(http.MethodPost, "/applications/class-manager/publish", "")
	if pub.Code != http.StatusOK {
		t.Fatalf("Runner 注入的 __sdk.js / __views 不应算缺失依赖: %d %s", pub.Code, pub.Body.String())
	}
}
