package manifest

import (
	"strings"
	"testing"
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
  - id: records-table
    title: 查询记录
    type: table
    entity: records
    columns: [student_id, class_id, recorded_at, content]
`

func TestParseValidManifest(t *testing.T) {
	m, issues := Parse([]byte(classManagerYAML))
	if len(issues) > 0 {
		t.Fatalf("合法 manifest 不应有校验问题: %+v", issues)
	}
	if m.Name != "class-manager" || len(m.Entities) != 3 || len(m.Views) != 3 {
		t.Fatalf("解析结果不对: %+v", m)
	}
	field := m.Entities["students"].Fields["class_id"]
	if field.Type != "reference" || field.Target != "classes" || !field.Required {
		t.Fatalf("字段声明不对: %+v", field)
	}
}

func TestParseIssueMatrix(t *testing.T) {
	raw := []byte("name: demo\nentities:\n  items:\n    fields:\n      owner: {type: reference, target: users}\nviews:\n  - {id: grid, type: kanban, entity: items}\n")
	_, issues := Parse(raw)
	if len(issues) == 0 {
		t.Fatal("应返回校验问题")
	}
	joined := ""
	for _, issue := range issues {
		joined += issue.Path + "|" + issue.Message + "\n"
	}
	for _, want := range []string{
		`entities.items.fields.owner.target|目标实体 "users" 不存在`,
		`views[0](grid).type|不支持的类型 "kanban"`,
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("缺少问题 %q:\n%s", want, joined)
		}
	}

	cases := map[string]string{
		"name: demo\nversion: 1\n": "field version not found",
		"name: Bad Name\n":         "name",
		"name: demo\nentities:\n  items:\n    fields:\n      n: {type: money}\n":     "不支持的类型",
		"name: demo\nentities:\n  items:\n    fields:\n      o: {type: reference}\n": "必须指定目标实体",
		"": "文件为空",
	}
	for yaml, want := range cases {
		_, issues := Parse([]byte(yaml))
		if len(issues) == 0 {
			t.Errorf("应校验失败: %q", yaml)
			continue
		}
		found := false
		for _, issue := range issues {
			if strings.Contains(issue.Path+issue.Message, want) || strings.Contains(issue.Message, want) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("错误缺 %q: %+v", want, issues)
		}
	}
}
