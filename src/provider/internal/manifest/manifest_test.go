package manifest

import (
	"errors"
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

func TestParseClassManagerManifest(t *testing.T) {
	m, err := Parse([]byte(classManagerYAML))
	if err != nil {
		t.Fatalf("解析合法 manifest 失败: %v", err)
	}
	if m.Name != "class-manager" || len(m.Entities) != 3 || len(m.Views) != 3 {
		t.Fatalf("解析结果不对: %+v", m)
	}
	field := m.Entities["students"].Fields["class_id"]
	if field.Type != "reference" || field.Target != "classes" || !field.Required {
		t.Fatalf("字段声明不对: %+v", field)
	}
}

func TestParseManifestIssues(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "缺少 name",
			yaml: "title: 无标识\nentities: {}\n",
			want: "name: 必填",
		},
		{
			name: "非法 name",
			yaml: "name: Class Manager\n",
			want: "name: 须匹配",
		},
		{
			name: "未知字段",
			yaml: "name: demo\nversion: 1\n",
			want: "field version not found",
		},
		{
			name: "不支持的字段类型",
			yaml: "name: demo\nentities:\n  items:\n    fields:\n      price: {type: money}\n",
			want: "entities.items.fields.price.type: 不支持的类型",
		},
		{
			name: "reference 缺 target",
			yaml: "name: demo\nentities:\n  items:\n    fields:\n      owner: {type: reference}\n",
			want: "entities.items.fields.owner.target: reference 字段必须指定目标实体",
		},
		{
			name: "reference 目标不存在",
			yaml: "name: demo\nentities:\n  items:\n    fields:\n      owner: {type: reference, target: users}\n",
			want: `目标实体 "users" 不存在`,
		},
		{
			name: "视图实体不存在",
			yaml: "name: demo\nviews:\n  - {id: list, type: table, entity: missing, columns: [name]}\n",
			want: `views[0](list).entity: 实体 "missing" 不存在`,
		},
		{
			name: "表格视图字段不存在",
			yaml: "name: demo\nentities:\n  items:\n    fields:\n      name: {type: string}\nviews:\n  - {id: list, type: table, entity: items, columns: [name, missing]}\n",
			want: `views[0](list).columns[1]: 实体 "items" 不存在字段 "missing"`,
		},
		{
			name: "视图类型不支持",
			yaml: "name: demo\nentities:\n  items:\n    fields:\n      name: {type: string}\nviews:\n  - {id: grid, type: kanban, entity: items}\n",
			want: `views[0](grid).type: 不支持的类型 "kanban"`,
		},
		{
			name: "视图 id 重复",
			yaml: "name: demo\nentities:\n  items:\n    fields:\n      name: {type: string}\nviews:\n  - {id: list, type: table, entity: items, columns: [name]}\n  - {id: list, type: form, entity: items, fields: [name]}\n",
			want: `views[1](list).id: 视图 id "list" 重复`,
		},
		{
			name: "空文件",
			yaml: "",
			want: "文件为空",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.yaml))
			if err == nil {
				t.Fatalf("应校验失败")
			}
			var vErr *ValidationError
			if !errors.As(err, &vErr) {
				t.Fatalf("错误类型应为 ValidationError: %v", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误信息缺 %q: %v", tc.want, err)
			}
		})
	}
}
