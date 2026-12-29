package integration

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/quanttide/qtcloud-code-runner/internal/contentsource"
	"github.com/quanttide/qtcloud-code-runner/internal/records"
	"github.com/quanttide/qtcloud-code-runner/internal/static"
	"github.com/quanttide/qtcloud-code-runner/internal/store"
	"github.com/quanttide/qtcloud-code-runner/internal/views"
)

type mapSource struct {
	files map[string]string
}

func (s *mapSource) Open(_ context.Context, app, from, path string) (io.ReadCloser, contentsource.Meta, error) {
	content, ok := s.files[app+"|"+from+"|"+path]
	if !ok {
		return nil, contentsource.Meta{}, contentsource.ErrNotFound
	}
	return io.NopCloser(strings.NewReader(content)), contentsource.Meta{Name: path, Size: int64(len(content))}, nil
}

func loadClassManager(t *testing.T) map[string]string {
	t.Helper()
	appYAML, err := os.ReadFile(filepath.Join("..", "..", "testdata", "class-manager", "app.yaml"))
	if err != nil {
		t.Fatalf("读取样例 app.yaml: %v", err)
	}
	indexHTML, err := os.ReadFile(filepath.Join("..", "..", "testdata", "class-manager", "index.html"))
	if err != nil {
		t.Fatalf("读取样例 index.html: %v", err)
	}
	files := map[string]string{
		"class-manager|draft|app.yaml":   string(appYAML),
		"class-manager|draft|index.html": string(indexHTML),
	}
	return files
}

func buildMux(t *testing.T, src *mapSource, dataDir string) *http.ServeMux {
	t.Helper()
	st, err := store.NewFile(dataDir)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	mux := http.NewServeMux()
	static.NewHandler(src).Register(mux)
	records.NewHandler(src, st).Register(mux)
	views.NewHandler(src).Register(mux)
	return mux
}

func do(mux *http.ServeMux, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func mustObject(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("解析响应: %v body=%s", err, rec.Body.String())
	}
	return out
}

func TestClassManagerEndToEnd(t *testing.T) {
	src := &mapSource{files: loadClassManager(t)}
	dataDir := t.TempDir()
	mux := buildMux(t, src, dataDir)

	// 预览静态页面、SDK、标准视图
	preview := do(mux, http.MethodGet, "/preview/class-manager/", "")
	if preview.Code != http.StatusOK || preview.Header().Get("Content-Type") != "text/html" {
		t.Fatalf("预览页面 = %d %q", preview.Code, preview.Header().Get("Content-Type"))
	}
	if !strings.Contains(preview.Body.String(), "__sdk.js") || !strings.Contains(preview.Body.String(), "班级管理") {
		t.Fatalf("预览页面内容不对")
	}
	sdk := do(mux, http.MethodGet, "/preview/class-manager/__sdk.js", "")
	if sdk.Code != http.StatusOK || !strings.Contains(sdk.Body.String(), `var SOURCE = "draft";`) {
		t.Fatalf("预览 SDK = %d", sdk.Code)
	}
	viewPage := do(mux, http.MethodGet, "/preview/class-manager/__views/classes-table", "")
	if viewPage.Code != http.StatusOK || !strings.Contains(viewPage.Body.String(), `renderTable("classes-table"`) {
		t.Fatalf("标准视图 = %d", viewPage.Code)
	}

	// 通过 API 建班级、登记学员、创建记录并查询
	classRec := do(mux, http.MethodPost, "/api/class-manager/records/classes?source=draft",
		`{"name":"高一（1）班","grade":"高一","note":"实验班"}`)
	if classRec.Code != http.StatusCreated {
		t.Fatalf("创建班级 = %d %s", classRec.Code, classRec.Body.String())
	}
	classID := mustObject(t, classRec)["id"].(string)

	studentRec := do(mux, http.MethodPost, "/api/class-manager/records/students?source=draft",
		`{"name":"张三","class_id":"`+classID+`","phone":"13800000000"}`)
	if studentRec.Code != http.StatusCreated {
		t.Fatalf("登记学员 = %d %s", studentRec.Code, studentRec.Body.String())
	}
	studentID := mustObject(t, studentRec)["id"].(string)

	recordRec := do(mux, http.MethodPost, "/api/class-manager/records/records?source=draft",
		`{"student_id":"`+studentID+`","class_id":"`+classID+`","recorded_at":"2026-12-29","content":"迟到"}`)
	if recordRec.Code != http.StatusCreated {
		t.Fatalf("创建登记记录 = %d %s", recordRec.Code, recordRec.Body.String())
	}

	query := do(mux, http.MethodGet, "/api/class-manager/records/records?source=draft&class_id="+classID, "")
	if query.Code != http.StatusOK || !strings.Contains(query.Body.String(), `"total":1`) || !strings.Contains(query.Body.String(), `"content":"迟到"`) {
		t.Fatalf("查询记录 = %d %s", query.Code, query.Body.String())
	}
	students := do(mux, http.MethodGet, "/api/class-manager/records/students?source=draft&class_id="+classID, "")
	if students.Code != http.StatusOK || !strings.Contains(students.Body.String(), `"name":"张三"`) {
		t.Fatalf("查询学员 = %d %s", students.Code, students.Body.String())
	}

	// 模拟发布：冻结草稿到发布快照，发布访问仍读写同一记录存储
	for key, content := range src.files {
		if strings.HasPrefix(key, "class-manager|draft|") {
			src.files[strings.Replace(key, "|draft|", "|published|", 1)] = content
		}
	}
	livePage := do(mux, http.MethodGet, "/a/class-manager/", "")
	if livePage.Code != http.StatusOK || !strings.Contains(livePage.Body.String(), "班级管理") {
		t.Fatalf("发布页面 = %d", livePage.Code)
	}
	pubSDK := do(mux, http.MethodGet, "/a/class-manager/__sdk.js", "")
	if pubSDK.Code != http.StatusOK || !strings.Contains(pubSDK.Body.String(), `var SOURCE = "published";`) {
		t.Fatalf("发布 SDK = %d", pubSDK.Code)
	}
	liveClasses := do(mux, http.MethodGet, "/api/class-manager/records/classes", "")
	if liveClasses.Code != http.StatusOK || !strings.Contains(liveClasses.Body.String(), `"total":1`) {
		t.Fatalf("发布后读取班级 = %d %s", liveClasses.Code, liveClasses.Body.String())
	}
	pubCreate := do(mux, http.MethodPost, "/api/class-manager/records/classes",
		`{"name":"高二（1）班","grade":"高二"}`)
	if pubCreate.Code != http.StatusCreated {
		t.Fatalf("发布访问创建班级 = %d %s", pubCreate.Code, pubCreate.Body.String())
	}
	shared := do(mux, http.MethodGet, "/api/class-manager/records/classes?source=draft", "")
	if shared.Code != http.StatusOK || !strings.Contains(shared.Body.String(), `"total":2`) {
		t.Fatalf("草稿与发布应共享记录: %d %s", shared.Code, shared.Body.String())
	}

	// 持久化：重建处理器（模拟进程重启）后记录仍在
	restarted := buildMux(t, src, dataDir)
	after := do(restarted, http.MethodGet, "/api/class-manager/records/records?source=published", "")
	if after.Code != http.StatusOK || !strings.Contains(after.Body.String(), `"content":"迟到"`) {
		t.Fatalf("重启后记录丢失: %d %s", after.Code, after.Body.String())
	}
}
