package assistant

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/quanttide/qtcloud-code-provider/internal/auth/authtest"
	"github.com/quanttide/qtcloud-code-provider/internal/codebase"
	"github.com/quanttide/qtcloud-code-provider/internal/pi"
	"github.com/quanttide/qtcloud-code-provider/internal/store"
)

var testBearer string

type piState struct {
	mu       sync.Mutex
	agents   map[string]map[string]string
	messages []string
	nextID   int
}

func newAssistantEnv(t *testing.T) (*http.ServeMux, *store.FileStore, *piState) {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	state := &piState{agents: map[string]map[string]string{}, nextID: 1}
	piServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state.mu.Lock()
		defer state.mu.Unlock()
		path := r.URL.Path
		switch {
		case path == "/agents" && r.Method == http.MethodPost:
			id := fmt.Sprintf("sbx-%d", state.nextID)
			state.nextID++
			state.agents[id] = map[string]string{}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]string{"id": id})
		case strings.HasSuffix(path, "/messages") && r.Method == http.MethodPost:
			id := strings.TrimSuffix(strings.TrimPrefix(path, "/agents/"), "/messages")
			if _, ok := state.agents[id]; !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			var body struct {
				Message string `json:"message"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			state.messages = append(state.messages, body.Message)
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("event: token\ndata: {\"text\":\"ok\"}\n\nevent: done\ndata: {}\n\n"))
		case strings.HasSuffix(path, "/files/list") && r.Method == http.MethodGet:
			id := strings.TrimSuffix(strings.TrimPrefix(path, "/agents/"), "/files/list")
			files, ok := state.agents[id]
			if !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			prefix := r.URL.Query().Get("prefix")
			names := make([]string, 0, len(files))
			for name := range files {
				if prefix == "" || strings.HasPrefix(name, prefix) {
					names = append(names, name)
				}
			}
			sort.Strings(names)
			_ = json.NewEncoder(w).Encode(map[string]any{"files": names})
		case strings.HasSuffix(path, "/files"):
			id := strings.TrimSuffix(strings.TrimPrefix(path, "/agents/"), "/files")
			files, ok := state.agents[id]
			if !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			filePath := r.URL.Query().Get("path")
			switch r.Method {
			case http.MethodPut:
				var body struct {
					Path    string `json:"path"`
					Content string `json:"content"`
				}
				_ = json.NewDecoder(r.Body).Decode(&body)
				files[body.Path] = body.Content
				w.WriteHeader(http.StatusNoContent)
			case http.MethodGet:
				content, ok := files[filePath]
				if !ok {
					http.Error(w, "not found", http.StatusNotFound)
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]string{"path": filePath, "content": content})
			case http.MethodDelete:
				delete(files, filePath)
				w.WriteHeader(http.StatusNoContent)
			}
		case strings.HasPrefix(path, "/agents/") && r.Method == http.MethodDelete:
			id := strings.TrimPrefix(path, "/agents/")
			if _, ok := state.agents[id]; !ok {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			delete(state.agents, id)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(piServer.Close)

	mux := http.NewServeMux()
	a, token := authtest.New(t)
	testBearer = token
	codebase.NewHandler(st, a).Register(mux)
	NewHandler(st, pi.NewClient(pi.Config{BaseURL: piServer.URL}), a).Register(mux)
	return mux, st, state
}

func do(mux *http.ServeMux, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+testBearer)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func assertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, want, rec.Body.String())
	}
}

func createDeliverable(t *testing.T, mux *http.ServeMux) string {
	t.Helper()
	assertStatus(t, do(mux, http.MethodPost, "/codebases", `{"name":"web","title":"网页生成","target":"devops/web"}`), http.StatusCreated)
	rec := do(mux, http.MethodPost, "/codebases/web/deliverables", `{"title":"落地页","summary":"生成静态页"}`)
	assertStatus(t, rec, http.StatusCreated)
	var d struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil || d.ID == "" {
		t.Fatalf("解析交付物失败: %v body=%s", err, rec.Body.String())
	}
	return d.ID
}

func TestAssistantTokenRequired(t *testing.T) {
	mux, _, _ := newAssistantEnv(t)
	req := httptest.NewRequest(http.MethodPost, "/assistant/sessions/s1/messages", strings.NewReader(`{"message":"hi"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	assertStatus(t, rec, http.StatusUnauthorized)

	req = httptest.NewRequest(http.MethodPost, "/assistant/sessions/s1/messages", strings.NewReader(`{"message":"hi"}`))
	req.Header.Set("Authorization", "Bearer wrong")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	assertStatus(t, rec, http.StatusUnauthorized)
}

func TestAssistantDeliverableFlow(t *testing.T) {
	mux, st, state := newAssistantEnv(t)
	id := createDeliverable(t, mux)

	assertStatus(t, do(mux, http.MethodPut, "/codebases/web/deliverables/"+id+"/files/index.html", "<h1>初始</h1>"), http.StatusOK)

	msgRec := do(mux, http.MethodPost, "/assistant/sessions/sess-1/messages",
		`{"message":"做一个页面","codebase":"web","deliverable":"`+id+`"}`)
	assertStatus(t, msgRec, http.StatusOK)
	if !strings.Contains(msgRec.Body.String(), "event: token") {
		t.Fatalf("SSE 响应异常: %s", msgRec.Body.String())
	}

	state.mu.Lock()
	if len(state.messages) != 1 {
		state.mu.Unlock()
		t.Fatalf("messages = %#v", state.messages)
	}
	injected := state.messages[0]
	root := "codebases/web/deliverables/" + id + "/files/"
	if got := state.agents["sbx-1"][root+"index.html"]; got != "<h1>初始</h1>" {
		state.mu.Unlock()
		t.Fatalf("同步到沙箱的 index.html = %q", got)
	}
	state.mu.Unlock()
	for _, want := range []string{"[代码库资料]", "网页生成", "web", "落地页", root + "index.html", "做一个页面"} {
		if !strings.Contains(injected, want) {
			t.Errorf("注入消息缺少 %q: %s", want, injected)
		}
	}
	if strings.Contains(injected, "<h1>初始</h1>") {
		t.Fatalf("注入消息不应包含文件正文: %s", injected)
	}

	state.mu.Lock()
	state.agents["sbx-1"][root+"index.html"] = "<h1>更新</h1>"
	state.agents["sbx-1"][root+"app.js"] = "console.log(1)"
	state.mu.Unlock()

	changesRec := do(mux, http.MethodGet, "/assistant/sessions/sess-1/deliverable/changes?codebase=web&deliverable="+id, "")
	assertStatus(t, changesRec, http.StatusOK)
	var changesResp struct {
		Codebase    string              `json:"codebase"`
		Deliverable string              `json:"deliverable"`
		Changes     []DeliverableChange `json:"changes"`
	}
	_ = json.Unmarshal(changesRec.Body.Bytes(), &changesResp)
	if changesResp.Codebase != "web" || changesResp.Deliverable != id || len(changesResp.Changes) != 2 {
		t.Fatalf("changes = %+v", changesResp)
	}
	actions := map[string]string{}
	for _, change := range changesResp.Changes {
		actions[change.Path] = change.Action
	}
	if actions["index.html"] != "update" || actions["app.js"] != "create" {
		t.Fatalf("actions = %#v", actions)
	}

	applyRec := do(mux, http.MethodPost, "/assistant/sessions/sess-1/deliverable/apply",
		`{"codebase":"web","deliverable":"`+id+`"}`)
	assertStatus(t, applyRec, http.StatusOK)
	if !strings.Contains(applyRec.Body.String(), `"applied":2`) {
		t.Fatalf("apply 响应 = %s", applyRec.Body.String())
	}
	if rec := do(mux, http.MethodGet, "/codebases/web/deliverables/"+id+"/files/index.html", ""); rec.Body.String() != "<h1>更新</h1>" {
		t.Fatalf("apply 后 index.html = %q", rec.Body.String())
	}
	if rec := do(mux, http.MethodGet, "/codebases/web/deliverables/"+id+"/files/app.js", ""); rec.Body.String() != "console.log(1)" {
		t.Fatalf("apply 后 app.js = %q", rec.Body.String())
	}

	afterRec := do(mux, http.MethodGet, "/assistant/sessions/sess-1/deliverable/changes?codebase=web&deliverable="+id, "")
	var afterResp struct {
		Changes []DeliverableChange `json:"changes"`
	}
	_ = json.Unmarshal(afterRec.Body.Bytes(), &afterResp)
	if len(afterResp.Changes) != 0 {
		t.Fatalf("apply 后仍有变更 = %+v", afterResp.Changes)
	}

	// 已装配后拒绝写回
	state.mu.Lock()
	state.agents["sbx-1"][root+"index.html"] = "<h1>装配后</h1>"
	state.mu.Unlock()
	assertStatus(t, do(mux, http.MethodPost, "/codebases/web/deliverables/"+id+"/submit", ""), http.StatusOK)
	assertStatus(t, do(mux, http.MethodPatch, "/codebases/web/deliverables/"+id, `{"status":"assembled"}`), http.StatusOK)
	blocked := do(mux, http.MethodPost, "/assistant/sessions/sess-1/deliverable/apply",
		`{"codebase":"web","deliverable":"`+id+`"}`)
	assertStatus(t, blocked, http.StatusConflict)

	// 删除会话：释放 Agent 并清理会话状态；重复删除幂等
	assertStatus(t, do(mux, http.MethodDelete, "/assistant/sessions/sess-1", ""), http.StatusNoContent)
	state.mu.Lock()
	_, agentExists := state.agents["sbx-1"]
	state.mu.Unlock()
	if agentExists {
		t.Fatal("DELETE session 未释放上游 Agent")
	}
	if _, err := st.GetObject(sessionKey("sess-1")); err == nil {
		t.Fatal("DELETE session 未清理会话对象")
	}
	assertStatus(t, do(mux, http.MethodDelete, "/assistant/sessions/sess-1", ""), http.StatusNoContent)
}

func TestAssistantPlainMessageAndRecreateAgent(t *testing.T) {
	mux, _, state := newAssistantEnv(t)

	msgRec := do(mux, http.MethodPost, "/assistant/sessions/sess-plain/messages", `{"message":"你好"}`)
	assertStatus(t, msgRec, http.StatusOK)
	state.mu.Lock()
	if len(state.messages) != 1 || state.messages[0] != "你好" {
		state.mu.Unlock()
		t.Fatalf("messages = %#v", state.messages)
	}
	delete(state.agents, "sbx-1")
	state.mu.Unlock()

	// Agent 过期后重建并重试一次
	msgRec = do(mux, http.MethodPost, "/assistant/sessions/sess-plain/messages", `{"message":"重试"}`)
	assertStatus(t, msgRec, http.StatusOK)
	state.mu.Lock()
	_, ok := state.agents["sbx-2"]
	messages := append([]string(nil), state.messages...)
	state.mu.Unlock()
	if !ok {
		t.Fatal("Agent 过期后未重建")
	}
	if len(messages) != 2 || messages[1] != "重试" {
		t.Fatalf("messages after recreate = %#v", messages)
	}

	// 同一会话再次带 codebase 时继续使用现有 Agent 并注入清单
	id := createDeliverable(t, mux)
	msgRec = do(mux, http.MethodPost, "/assistant/sessions/sess-plain/messages",
		`{"message":"再看代码库","codebase":"web","deliverable":"`+id+`"}`)
	assertStatus(t, msgRec, http.StatusOK)
	state.mu.Lock()
	last := state.messages[len(state.messages)-1]
	state.mu.Unlock()
	if !strings.Contains(last, "[代码库资料]") || !strings.Contains(last, "再看代码库") {
		t.Fatalf("后续消息未注入代码库资料: %q", last)
	}
}

func TestAssistantValidation(t *testing.T) {
	mux, _, _ := newAssistantEnv(t)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/s1/messages", `{"message":""}`), http.StatusBadRequest)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/s1/messages", `{"message":"x","deliverable":"dl-1"}`), http.StatusBadRequest)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/s1/messages", `{"message":"x","codebase":"bad/name"}`), http.StatusBadRequest)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/s1/messages", `{"message":"x","codebase":"missing"}`), http.StatusNotFound)
	assertStatus(t, do(mux, http.MethodGet, "/assistant/sessions/s1/deliverable/changes", ""), http.StatusBadRequest)
	assertStatus(t, do(mux, http.MethodGet, "/assistant/sessions/s1/deliverable/changes?codebase=missing&deliverable=dl-1", ""), http.StatusNotFound)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/s1/deliverable/apply", `{"codebase":"","deliverable":""}`), http.StatusBadRequest)
}

const codebaseAppYAML = `name: class-manager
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

func TestAssistantCodebaseFlow(t *testing.T) {
	mux, _, state := newAssistantEnv(t)
	assertStatus(t, do(mux, http.MethodPost, "/codebases", `{"name":"class-manager","title":"班级管理"}`), http.StatusCreated)
	assertStatus(t, do(mux, http.MethodPut, "/codebases/class-manager/files/app.yaml", codebaseAppYAML), http.StatusOK)
	assertStatus(t, do(mux, http.MethodPut, "/codebases/class-manager/files/index.html", "<h1>初始</h1>"), http.StatusOK)
	assertStatus(t, do(mux, http.MethodPut, "/codebases/class-manager/files/old.txt", "old"), http.StatusOK)

	msgRec := do(mux, http.MethodPost, "/assistant/sessions/sess-cb/messages",
		`{"message":"做一个班级管理应用","codebase":"class-manager"}`)
	assertStatus(t, msgRec, http.StatusOK)
	if !strings.Contains(msgRec.Body.String(), "event: token") {
		t.Fatalf("SSE 响应异常: %s", msgRec.Body.String())
	}

	root := "codebases/class-manager/files/"
	state.mu.Lock()
	if len(state.messages) != 1 {
		state.mu.Unlock()
		t.Fatalf("messages = %#v", state.messages)
	}
	injected := state.messages[0]
	if got := state.agents["sbx-1"][root+"app.yaml"]; got != codebaseAppYAML {
		state.mu.Unlock()
		t.Fatalf("同步到沙箱的 app.yaml = %q", got)
	}
	if got := state.agents["sbx-1"][root+"index.html"]; got != "<h1>初始</h1>" {
		state.mu.Unlock()
		t.Fatalf("同步到沙箱的 index.html = %q", got)
	}
	state.mu.Unlock()
	for _, want := range []string{"[代码库资料]", "班级管理", root + "app.yaml", root + "index.html", "做一个班级管理应用"} {
		if !strings.Contains(injected, want) {
			t.Errorf("注入消息缺少 %q: %s", want, injected)
		}
	}
	if strings.Contains(injected, "<h1>初始</h1>") {
		t.Fatalf("注入消息不应包含文件正文: %s", injected)
	}

	state.mu.Lock()
	state.agents["sbx-1"][root+"index.html"] = "<h1>更新</h1>"
	state.agents["sbx-1"][root+"main.js"] = "console.log(1)"
	delete(state.agents["sbx-1"], root+"old.txt")
	state.mu.Unlock()

	changesRec := do(mux, http.MethodGet, "/assistant/sessions/sess-cb/codebase/changes?codebase=class-manager", "")
	assertStatus(t, changesRec, http.StatusOK)
	var changesResp struct {
		Codebase string              `json:"codebase"`
		Changes  []DeliverableChange `json:"changes"`
	}
	if err := json.Unmarshal(changesRec.Body.Bytes(), &changesResp); err != nil {
		t.Fatalf("解析 changes: %v", err)
	}
	actions := map[string]string{}
	for _, change := range changesResp.Changes {
		actions[change.Path] = change.Action
	}
	if changesResp.Codebase != "class-manager" || len(actions) != 3 ||
		actions["index.html"] != "update" || actions["main.js"] != "create" || actions["old.txt"] != "delete" {
		t.Fatalf("changes = %+v", changesResp)
	}

	applyRec := do(mux, http.MethodPost, "/assistant/sessions/sess-cb/codebase/apply", `{"codebase":"class-manager"}`)
	assertStatus(t, applyRec, http.StatusOK)
	if !strings.Contains(applyRec.Body.String(), `"applied":3`) {
		t.Fatalf("apply 响应 = %s", applyRec.Body.String())
	}
	if rec := do(mux, http.MethodGet, "/codebases/class-manager/files/index.html", ""); rec.Body.String() != "<h1>更新</h1>" {
		t.Fatalf("apply 后 index.html = %q", rec.Body.String())
	}
	if rec := do(mux, http.MethodGet, "/codebases/class-manager/files/main.js", ""); rec.Body.String() != "console.log(1)" {
		t.Fatalf("apply 后 main.js = %q", rec.Body.String())
	}
	if code := do(mux, http.MethodGet, "/codebases/class-manager/files/old.txt", "").Code; code != http.StatusNotFound {
		t.Fatalf("apply 后 old.txt = %d, want 404", code)
	}

	afterRec := do(mux, http.MethodGet, "/assistant/sessions/sess-cb/codebase/changes?codebase=class-manager", "")
	var afterResp struct {
		Changes []DeliverableChange `json:"changes"`
	}
	if err := json.Unmarshal(afterRec.Body.Bytes(), &afterResp); err != nil {
		t.Fatalf("解析 changes: %v", err)
	}
	if len(afterResp.Changes) != 0 {
		t.Fatalf("apply 后仍有变更 = %+v", afterResp.Changes)
	}

	// 再次发送消息重新同步沙箱（模拟下一轮对话）
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/sess-cb/messages",
		`{"message":"继续","codebase":"class-manager"}`), http.StatusOK)

	// app.yaml 不合法：整次写回失败，同批其他文件也不写入
	state.mu.Lock()
	state.agents["sbx-1"][root+"app.yaml"] = "name: Bad Name\n"
	state.agents["sbx-1"][root+"main2.js"] = "should-not-write"
	state.mu.Unlock()
	invalid := do(mux, http.MethodPost, "/assistant/sessions/sess-cb/codebase/apply", `{"codebase":"class-manager"}`)
	assertStatus(t, invalid, http.StatusUnprocessableEntity)
	if !strings.Contains(invalid.Body.String(), "invalid_manifest") {
		t.Fatalf("非法 app.yaml 写回 = %s", invalid.Body.String())
	}
	if code := do(mux, http.MethodGet, "/codebases/class-manager/files/main2.js", "").Code; code != http.StatusNotFound {
		t.Fatalf("校验失败时不应写入其他文件: %d", code)
	}

	// 禁止删除 app.yaml
	state.mu.Lock()
	delete(state.agents["sbx-1"], root+"app.yaml")
	state.mu.Unlock()
	deleted := do(mux, http.MethodPost, "/assistant/sessions/sess-cb/codebase/apply", `{"codebase":"class-manager"}`)
	assertStatus(t, deleted, http.StatusUnprocessableEntity)
	if !strings.Contains(deleted.Body.String(), "invalid_manifest") {
		t.Fatalf("删除 app.yaml = %s", deleted.Body.String())
	}

	// 校验
	assertStatus(t, do(mux, http.MethodGet, "/assistant/sessions/sess-cb/codebase/changes", ""), http.StatusBadRequest)
	assertStatus(t, do(mux, http.MethodGet, "/assistant/sessions/sess-cb/codebase/changes?codebase=missing", ""), http.StatusNotFound)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/sess-cb/codebase/apply", `{"codebase":"bad/name"}`), http.StatusBadRequest)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/sess-cb/codebase/apply", `{"codebase":"missing"}`), http.StatusNotFound)
}

func TestAssistantAgentExpired(t *testing.T) {
	mux, st, state := newAssistantEnv(t)
	id := createDeliverable(t, mux)
	assertStatus(t, do(mux, http.MethodPut, "/codebases/web/deliverables/"+id+"/files/index.html", "<h1>初始</h1>"), http.StatusOK)
	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/sess-expired/messages",
		`{"message":"整理","codebase":"web","deliverable":"`+id+`"}`), http.StatusOK)

	readAgentID := func() string {
		t.Helper()
		raw, err := st.GetObject(sessionKey("sess-expired"))
		if err != nil {
			t.Fatalf("读取会话对象失败: %v", err)
		}
		var rec sessionRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			t.Fatalf("解析会话对象失败: %v", err)
		}
		return rec.AgentID
	}

	state.mu.Lock()
	delete(state.agents, "sbx-1")
	state.mu.Unlock()

	changesRec := do(mux, http.MethodGet, "/assistant/sessions/sess-expired/deliverable/changes?codebase=web&deliverable="+id, "")
	assertStatus(t, changesRec, http.StatusNotFound)
	if !strings.Contains(changesRec.Body.String(), `"not_found"`) {
		t.Fatalf("changes 404 响应异常: %s", changesRec.Body.String())
	}
	if got := readAgentID(); got != "" {
		t.Fatalf("Agent 过期后会话仍保留 agentId=%q", got)
	}

	assertStatus(t, do(mux, http.MethodPost, "/assistant/sessions/sess-expired/messages",
		`{"message":"重新开始","codebase":"web","deliverable":"`+id+`"}`), http.StatusOK)
	if got := readAgentID(); got != "sbx-2" {
		t.Fatalf("重建后的 agentId = %q, want sbx-2", got)
	}

	state.mu.Lock()
	delete(state.agents, "sbx-2")
	state.mu.Unlock()

	applyRec := do(mux, http.MethodPost, "/assistant/sessions/sess-expired/deliverable/apply",
		`{"codebase":"web","deliverable":"`+id+`"}`)
	assertStatus(t, applyRec, http.StatusNotFound)
	if !strings.Contains(applyRec.Body.String(), `"not_found"`) {
		t.Fatalf("apply 404 响应异常: %s", applyRec.Body.String())
	}
	if got := readAgentID(); got != "" {
		t.Fatalf("apply 遇到 Agent 过期后仍保留 agentId=%q", got)
	}
}
