package records

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-code-runner/internal/contentsource"
	"github.com/quanttide/qtcloud-code-runner/internal/store"
)

const classManagerYAML = `
name: class-manager
title: 班级管理
entities:
  classes:
    title: 班级
    fields:
      name: {type: string, required: true}
      grade: {type: string}
      note: {type: text}
  students:
    title: 学员
    fields:
      name: {type: string, required: true}
      class_id: {type: reference, target: classes, required: true}
      phone: {type: string}
  records:
    title: 登记记录
    fields:
      student_id: {type: reference, target: students, required: true}
      class_id: {type: reference, target: classes}
      recorded_at: {type: date, required: true}
      content: {type: text}
views:
  - id: classes-table
    title: 班级列表
    type: table
    entity: classes
    columns: [name, grade, note]
  - id: student-form
    title: 登记学员
    type: form
    entity: students
    fields: [name, class_id, phone]
`

const typedAppYAML = `
name: typed
entities:
  items:
    fields:
      title: {type: string, required: true}
      count: {type: number}
      active: {type: boolean}
      due_at: {type: datetime}
      note: {type: text}
`

type testSource struct {
	files map[string]string
	err   error
}

func (s *testSource) Open(_ context.Context, app, from, path string) (io.ReadCloser, contentsource.Meta, error) {
	if s.err != nil {
		return nil, contentsource.Meta{}, s.err
	}
	content, ok := s.files[app+"|"+from+"|"+path]
	if !ok {
		return nil, contentsource.Meta{}, contentsource.ErrNotFound
	}
	return io.NopCloser(strings.NewReader(content)), contentsource.Meta{Name: path, Size: int64(len(content))}, nil
}

type testEnv struct {
	t   *testing.T
	mux *http.ServeMux
	src *testSource
	h   *Handler
	st  *store.FileStore
	now time.Time
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	st, err := store.NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	env := &testEnv{
		t: t,
		src: &testSource{files: map[string]string{
			"class-manager|draft|app.yaml": classManagerYAML,
			"typed|draft|app.yaml":         typedAppYAML,
		}},
		st:  st,
		now: time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC),
	}
	env.h = NewHandler(env.src, st)
	env.h.now = func() time.Time { return env.now }
	env.mux = http.NewServeMux()
	env.h.Register(env.mux)
	return env
}

func (e *testEnv) do(method, target, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}

func (e *testEnv) advance(d time.Duration) {
	e.now = e.now.Add(d)
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("解析响应失败: %v body=%s", err, rec.Body.String())
	}
	return out
}

func errorDetails(t *testing.T, rec *httptest.ResponseRecorder) (string, []detail) {
	t.Helper()
	var out struct {
		Error struct {
			Code    string   `json:"code"`
			Message string   `json:"message"`
			Details []detail `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("解析错误响应失败: %v body=%s", err, rec.Body.String())
	}
	return out.Error.Code, out.Error.Details
}

func hasDetail(details []detail, path, contains string) bool {
	for _, d := range details {
		if d.Path == path && strings.Contains(d.Message, contains) {
			return true
		}
	}
	return false
}

func TestSchemaAndManifestErrors(t *testing.T) {
	env := newTestEnv(t)

	rec := env.do(http.MethodGet, "/api/class-manager/schema", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("schema = %d %s", rec.Code, rec.Body.String())
	}
	var schema map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &schema); err != nil {
		t.Fatalf("解析 schema: %v", err)
	}
	if schema["name"] != "class-manager" || len(schema["views"].([]any)) != 2 {
		t.Fatalf("schema 内容不对: %v", schema)
	}

	// 未发布时显式取 published 应为 404
	if code := env.do(http.MethodGet, "/api/class-manager/schema?source=published", "").Code; code != http.StatusNotFound {
		t.Fatalf("未发布快照 schema = %d, want 404", code)
	}
	if code := env.do(http.MethodGet, "/api/class-manager/schema?source=bogus", "").Code; code != http.StatusBadRequest {
		t.Fatalf("非法 source = %d, want 400", code)
	}

	// 默认优先发布快照，显式 draft 取草稿
	env.src.files["class-manager|published|app.yaml"] = "name: class-manager\ntitle: 已发布\nentities:\n  items:\n    fields:\n      name: {type: string}\n"
	pub := env.do(http.MethodGet, "/api/class-manager/schema", "")
	if pub.Code != http.StatusOK || !strings.Contains(pub.Body.String(), `"title":"已发布"`) {
		t.Fatalf("默认应读发布快照: %d %s", pub.Code, pub.Body.String())
	}
	draft := env.do(http.MethodGet, "/api/class-manager/schema?source=draft", "")
	if draft.Code != http.StatusOK || !strings.Contains(draft.Body.String(), `"title":"班级管理"`) {
		t.Fatalf("source=draft 应读草稿: %d %s", draft.Code, draft.Body.String())
	}
	delete(env.src.files, "class-manager|published|app.yaml")

	env.src.files["bad-app|draft|app.yaml"] = "name: Bad Name\nentities:\n  items:\n    fields:\n      price: {type: money}\n"
	bad := env.do(http.MethodGet, "/api/bad-app/schema", "")
	if bad.Code != http.StatusUnprocessableEntity {
		t.Fatalf("非法 manifest = %d %s", bad.Code, bad.Body.String())
	}
	code, details := errorDetails(t, bad)
	if code != "invalid_manifest" || !hasDetail(details, "name", "须匹配") || !hasDetail(details, "entities.items.fields.price.type", "不支持的类型") {
		t.Fatalf("非法 manifest 错误 = %s %+v", code, details)
	}

	missing := env.do(http.MethodGet, "/api/missing-app/schema", "")
	if missing.Code != http.StatusUnprocessableEntity {
		t.Fatalf("缺 manifest = %d %s", missing.Code, missing.Body.String())
	}

	env.src.err = errors.New("provider down")
	down := env.do(http.MethodGet, "/api/class-manager/schema", "")
	if down.Code != http.StatusBadGateway || !strings.Contains(down.Body.String(), "upstream_unavailable") {
		t.Fatalf("上游失败 = %d %s", down.Code, down.Body.String())
	}
}

func TestRecordCRUDAndValidation(t *testing.T) {
	env := newTestEnv(t)

	created := env.do(http.MethodPost, "/api/class-manager/records/classes",
		`{"name":"高一（1）班","grade":"高一","id":"hack","created_at":"bad"}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("创建班级 = %d %s", created.Code, created.Body.String())
	}
	classRec := decodeBody(t, created)
	classID, _ := classRec["id"].(string)
	if !strings.HasPrefix(classID, "rec-") || classID == "hack" {
		t.Fatalf("记录 id = %q", classID)
	}
	if classRec["name"] != "高一（1）班" || classRec["grade"] != "高一" {
		t.Fatalf("记录字段 = %v", classRec)
	}
	if classRec["created_at"] != "2026-12-29T10:00:00Z" || classRec["updated_at"] != classRec["created_at"] {
		t.Fatalf("时间戳 = %v / %v", classRec["created_at"], classRec["updated_at"])
	}

	// 必填缺失 / 未知字段 / 类型不符
	for _, tc := range []struct {
		body string
		path string
		msg  string
	}{
		{`{"grade":"高一"}`, "name", "必填缺失"},
		{`{"name":"x","bogus":1}`, "bogus", "未知字段"},
		{`{"name":123}`, "name", "类型不符"},
	} {
		rec := env.do(http.MethodPost, "/api/class-manager/records/classes", tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("非法记录 %s = %d %s", tc.body, rec.Code, rec.Body.String())
		}
		code, details := errorDetails(t, rec)
		if code != "invalid_record" || !hasDetail(details, tc.path, tc.msg) {
			t.Fatalf("错误明细 %s = %s %+v", tc.body, code, details)
		}
	}

	// 引用：存在的班级可以登记学员，不存在的拒绝
	student := env.do(http.MethodPost, "/api/class-manager/records/students",
		`{"name":"张三","class_id":"`+classID+`","phone":"13800000000"}`)
	if student.Code != http.StatusCreated {
		t.Fatalf("登记学员 = %d %s", student.Code, student.Body.String())
	}
	studentRec := decodeBody(t, student)
	studentID, _ := studentRec["id"].(string)
	missingRef := env.do(http.MethodPost, "/api/class-manager/records/students",
		`{"name":"李四","class_id":"rec-missing"}`)
	if missingRef.Code != http.StatusBadRequest {
		t.Fatalf("引用不存在 = %d %s", missingRef.Code, missingRef.Body.String())
	}
	code, details := errorDetails(t, missingRef)
	if code != "invalid_record" || !hasDetail(details, "class_id", "引用目标不存在") {
		t.Fatalf("引用错误明细 = %s %+v", code, details)
	}

	// 日期与 text
	if code := env.do(http.MethodPost, "/api/class-manager/records/records",
		`{"student_id":"`+studentID+`","recorded_at":"2026-13-01","content":"迟到"}`).Code; code != http.StatusBadRequest {
		t.Fatalf("非法日期 = %d", code)
	}
	recordRec := env.do(http.MethodPost, "/api/class-manager/records/records",
		`{"student_id":"`+studentID+`","class_id":"`+classID+`","recorded_at":"2026-12-29","content":"迟到"}`)
	if recordRec.Code != http.StatusCreated {
		t.Fatalf("创建登记记录 = %d %s", recordRec.Code, recordRec.Body.String())
	}

	// 读取
	if rec := env.do(http.MethodGet, "/api/class-manager/records/classes/"+classID, ""); rec.Code != http.StatusOK {
		t.Fatalf("读取记录 = %d", rec.Code)
	}
	if rec := env.do(http.MethodGet, "/api/class-manager/records/classes/rec-000", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("记录不存在 = %d, want 404", rec.Code)
	}
	if rec := env.do(http.MethodGet, "/api/class-manager/records/classes/bad_id", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("非法记录 id = %d, want 400", rec.Code)
	}
	if rec := env.do(http.MethodGet, "/api/class-manager/records/nope", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("实体不存在 = %d, want 404", rec.Code)
	}

	// 更新
	env.advance(5 * time.Minute)
	patched := env.do(http.MethodPatch, "/api/class-manager/records/classes/"+classID, `{"grade":"高二","note":"实验班"}`)
	if patched.Code != http.StatusOK {
		t.Fatalf("更新记录 = %d %s", patched.Code, patched.Body.String())
	}
	patchedRec := decodeBody(t, patched)
	if patchedRec["grade"] != "高二" || patchedRec["note"] != "实验班" || patchedRec["name"] != "高一（1）班" {
		t.Fatalf("更新结果 = %v", patchedRec)
	}
	if patchedRec["created_at"] != "2026-12-29T10:00:00Z" || patchedRec["updated_at"] == patchedRec["created_at"] {
		t.Fatalf("更新时间戳 = %v / %v", patchedRec["created_at"], patchedRec["updated_at"])
	}
	for _, tc := range []struct {
		body string
		path string
		msg  string
	}{
		{`{"bogus":1}`, "bogus", "未知字段"},
		{`{"name":null}`, "name", "不能为 null"},
		{`{"name":42}`, "name", "类型不符"},
		{`{"name":""}`, "name", ""},
	} {
		rec := env.do(http.MethodPatch, "/api/class-manager/records/classes/"+classID, tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("非法更新 %s = %d %s", tc.body, rec.Code, rec.Body.String())
		}
		if tc.msg != "" {
			_, details := errorDetails(t, rec)
			if !hasDetail(details, tc.path, tc.msg) {
				t.Fatalf("更新错误明细 %s = %+v", tc.body, details)
			}
		}
	}
	// 更新引用不存在
	badPatch := env.do(http.MethodPatch, "/api/class-manager/records/students/"+studentID, `{"class_id":"rec-missing"}`)
	if badPatch.Code != http.StatusBadRequest {
		t.Fatalf("更新引用不存在 = %d %s", badPatch.Code, badPatch.Body.String())
	}
	if rec := env.do(http.MethodPatch, "/api/class-manager/records/classes/rec-000", `{"grade":"x"}`); rec.Code != http.StatusNotFound {
		t.Fatalf("更新不存在记录 = %d, want 404", rec.Code)
	}

	// 删除
	if rec := env.do(http.MethodDelete, "/api/class-manager/records/students/"+studentID, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("删除记录 = %d", rec.Code)
	}
	if rec := env.do(http.MethodDelete, "/api/class-manager/records/students/"+studentID, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("重复删除 = %d, want 404", rec.Code)
	}
	if rec := env.do(http.MethodGet, "/api/class-manager/records/students/"+studentID, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("删除后读取 = %d, want 404", rec.Code)
	}
}

func TestNumberBooleanDatetimeValidationAndFilter(t *testing.T) {
	env := newTestEnv(t)

	for _, tc := range []struct {
		body string
		path string
		msg  string
	}{
		{`{"title":"x","count":"many"}`, "count", "应为数字"},
		{`{"title":"x","active":"yes"}`, "active", "应为布尔值"},
		{`{"title":"x","due_at":"2026-12-29"}`, "due_at", "RFC3339"},
	} {
		rec := env.do(http.MethodPost, "/api/typed/records/items", tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("类型校验 %s = %d %s", tc.body, rec.Code, rec.Body.String())
		}
		_, details := errorDetails(t, rec)
		if !hasDetail(details, tc.path, tc.msg) {
			t.Fatalf("类型错误明细 %s = %+v", tc.body, details)
		}
	}
	rec := env.do(http.MethodPost, "/api/typed/records/items",
		`{"title":"任务","count":3,"active":true,"due_at":"2026-12-29T10:00:00Z","note":"说明"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建 typed 记录 = %d %s", rec.Code, rec.Body.String())
	}
	if list := env.do(http.MethodGet, "/api/typed/records/items?count=3&active=true", ""); list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"total":1`) {
		t.Fatalf("数字/布尔过滤 = %d %s", list.Code, list.Body.String())
	}
	if list := env.do(http.MethodGet, "/api/typed/records/items?count=4", ""); !strings.Contains(list.Body.String(), `"total":0`) {
		t.Fatalf("过滤无匹配 = %d %s", list.Code, list.Body.String())
	}
}

func TestListPaginationFilterAndIsolation(t *testing.T) {
	env := newTestEnv(t)
	var ids []string
	for _, name := range []string{"一班", "二班", "三班", "四班", "五班"} {
		rec := env.do(http.MethodPost, "/api/class-manager/records/classes", `{"name":"`+name+`","grade":"高一"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("创建 %s = %d", name, rec.Code)
		}
		body := decodeBody(t, rec)
		ids = append(ids, body["id"].(string))
		env.advance(time.Second)
	}

	first := env.do(http.MethodGet, "/api/class-manager/records/classes?limit=2&offset=0", "")
	if first.Code != http.StatusOK {
		t.Fatalf("分页 = %d %s", first.Code, first.Body.String())
	}
	var page struct {
		Records []map[string]any `json:"records"`
		Total   int              `json:"total"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &page); err != nil {
		t.Fatalf("解析分页: %v", err)
	}
	if page.Total != 5 || len(page.Records) != 2 || page.Records[0]["id"] != ids[0] || page.Records[1]["id"] != ids[1] {
		t.Fatalf("第一页 = %+v", page)
	}
	second := env.do(http.MethodGet, "/api/class-manager/records/classes?limit=2&offset=4", "")
	if err := json.Unmarshal(second.Body.Bytes(), &page); err != nil {
		t.Fatalf("解析第二页: %v", err)
	}
	if page.Total != 5 || len(page.Records) != 1 || page.Records[0]["id"] != ids[4] {
		t.Fatalf("尾页 = %+v", page)
	}
	clamped := env.do(http.MethodGet, "/api/class-manager/records/classes?limit=999", "")
	if clamped.Code != http.StatusOK {
		t.Fatalf("limit 上限 = %d", clamped.Code)
	}
	for _, target := range []string{
		"/api/class-manager/records/classes?limit=0",
		"/api/class-manager/records/classes?offset=-1",
		"/api/class-manager/records/classes?bogus=1",
	} {
		if code := env.do(http.MethodGet, target, "").Code; code != http.StatusBadRequest {
			t.Fatalf("%s = %d, want 400", target, code)
		}
	}
	filtered := env.do(http.MethodGet, "/api/class-manager/records/classes?grade=%E9%AB%98%E4%B8%80", "")
	if !strings.Contains(filtered.Body.String(), `"total":5`) {
		t.Fatalf("字段过滤 = %s", filtered.Body.String())
	}

	// 应用隔离：另一个应用看不到 class-manager 的记录
	env.src.files["other-app|draft|app.yaml"] = strings.Replace(classManagerYAML, "name: class-manager", "name: other-app", 1)
	if list := env.do(http.MethodGet, "/api/other-app/records/classes", ""); !strings.Contains(list.Body.String(), `"total":0`) {
		t.Fatalf("新应用应有 0 条记录: %s", list.Body.String())
	}
	other := env.do(http.MethodPost, "/api/other-app/records/classes", `{"name":"其他班"}`)
	if other.Code != http.StatusCreated {
		t.Fatalf("其他应用创建 = %d %s", other.Code, other.Body.String())
	}
	if code := env.do(http.MethodGet, "/api/other-app/records/classes/"+ids[0], "").Code; code != http.StatusNotFound {
		t.Fatalf("跨应用读取记录 = %d, want 404", code)
	}
	if list := env.do(http.MethodGet, "/api/class-manager/records/classes", ""); !strings.Contains(list.Body.String(), `"total":5`) {
		t.Fatalf("class-manager 记录数被污染: %s", list.Body.String())
	}

	// 非法应用名
	if code := env.do(http.MethodGet, "/api/Bad_App/records/classes", "").Code; code != http.StatusBadRequest {
		t.Fatalf("非法应用名 = %d, want 400", code)
	}
}
