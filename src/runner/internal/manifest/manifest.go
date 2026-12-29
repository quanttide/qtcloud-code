// Package manifest 解析与校验应用的 app.yaml 结构声明。
//
// 校验失败返回 Issue 列表（HTTP 层映射为 422 invalid_manifest 与 details）；
// 记录 API 用同一份 manifest 做字段类型、必填与引用校验。
package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	appNamePattern    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	entitySlugPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	fieldSlugPattern  = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	viewIDPattern     = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
)

var fieldTypes = map[string]bool{
	"string":    true,
	"text":      true,
	"number":    true,
	"boolean":   true,
	"date":      true,
	"datetime":  true,
	"reference": true,
}

// Manifest 是 app.yaml 的解析结果，也是 `/api/{app}/schema` 的响应体。
type Manifest struct {
	Name     string            `yaml:"name" json:"name"`
	Title    string            `yaml:"title" json:"title,omitempty"`
	Entities map[string]Entity `yaml:"entities" json:"entities"`
	Views    []View            `yaml:"views" json:"views,omitempty"`
}

// Entity 是一个实体（数据表）的声明。
type Entity struct {
	Title  string           `yaml:"title" json:"title,omitempty"`
	Fields map[string]Field `yaml:"fields" json:"fields"`
}

// Field 是一个字段的声明。
type Field struct {
	Type     string `yaml:"type" json:"type"`
	Required bool   `yaml:"required" json:"required,omitempty"`
	Target   string `yaml:"target" json:"target,omitempty"`
}

// View 是一个标准表单/表格视图的声明。
type View struct {
	ID      string   `yaml:"id" json:"id"`
	Title   string   `yaml:"title" json:"title,omitempty"`
	Type    string   `yaml:"type" json:"type"`
	Entity  string   `yaml:"entity" json:"entity"`
	Columns []string `yaml:"columns" json:"columns,omitempty"`
	Fields  []string `yaml:"fields" json:"fields,omitempty"`
}

// Issue 是一条校验不合格项。
type Issue struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// Parse 严格解析并校验 app.yaml（拒绝未知字段），返回 manifest 与不合格项。
func Parse(raw []byte) (*Manifest, []Issue) {
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, []Issue{{Message: "文件为空"}}
		}
		return nil, []Issue{{Message: err.Error()}}
	}
	if issues := Validate(&m); len(issues) > 0 {
		return nil, issues
	}
	return &m, nil
}

// Validate 校验已解析的 manifest，返回按路径排序的不合格项。
func Validate(m *Manifest) []Issue {
	if m == nil {
		return []Issue{{Message: "manifest 为空"}}
	}
	var issues []Issue
	add := func(path, format string, args ...any) {
		issues = append(issues, Issue{Path: path, Message: fmt.Sprintf(format, args...)})
	}

	name := strings.TrimSpace(m.Name)
	if name == "" {
		add("name", "必填")
	} else if !appNamePattern.MatchString(name) {
		add("name", "须匹配 ^[a-z0-9][a-z0-9-]*$")
	}

	entityNames := make([]string, 0, len(m.Entities))
	for slug := range m.Entities {
		entityNames = append(entityNames, slug)
	}
	sort.Strings(entityNames)

	for _, slug := range entityNames {
		entity := m.Entities[slug]
		base := "entities." + slug
		if !entitySlugPattern.MatchString(slug) {
			add(base, "实体名须匹配 ^[a-z][a-z0-9-]*$")
		}
		fieldNames := make([]string, 0, len(entity.Fields))
		for field := range entity.Fields {
			fieldNames = append(fieldNames, field)
		}
		sort.Strings(fieldNames)
		for _, field := range fieldNames {
			decl := entity.Fields[field]
			path := base + ".fields." + field
			if !fieldSlugPattern.MatchString(field) {
				add(path, "字段名须匹配 ^[a-z][a-z0-9_]*$")
			}
			if decl.Type == "" {
				add(path+".type", "必填")
			} else if !fieldTypes[decl.Type] {
				add(path+".type", "不支持的类型 %q", decl.Type)
			}
			if decl.Type == "reference" {
				if decl.Target == "" {
					add(path+".target", "reference 字段必须指定目标实体")
				} else if _, ok := m.Entities[decl.Target]; !ok {
					add(path+".target", "目标实体 %q 不存在", decl.Target)
				}
			}
		}
	}

	seenViews := make(map[string]bool, len(m.Views))
	for i, view := range m.Views {
		base := fmt.Sprintf("views[%d]", i)
		path := base
		if view.ID != "" {
			path = base + "(" + view.ID + ")"
		}
		if view.ID == "" {
			add(base+".id", "必填")
		} else if !viewIDPattern.MatchString(view.ID) {
			add(path+".id", "视图 id 须匹配 ^[a-z][a-z0-9-]*$")
		} else if seenViews[view.ID] {
			add(path+".id", "视图 id %q 重复", view.ID)
		}
		seenViews[view.ID] = true

		entity, ok := m.Entities[view.Entity]
		if view.Entity == "" {
			add(base+".entity", "必填")
		} else if !ok {
			add(path+".entity", "实体 %q 不存在", view.Entity)
		}

		switch view.Type {
		case "form":
			if len(view.Fields) == 0 {
				add(path+".fields", "表单视图至少声明一个字段")
			}
			for j, field := range view.Fields {
				if !ok {
					break
				}
				if _, exists := entity.Fields[field]; !exists {
					add(fmt.Sprintf("%s.fields[%d]", path, j), "实体 %q 不存在字段 %q", view.Entity, field)
				}
			}
		case "table":
			if len(view.Columns) == 0 {
				add(path+".columns", "表格视图至少声明一列")
			}
			for j, field := range view.Columns {
				if !ok {
					break
				}
				if _, exists := entity.Fields[field]; !exists {
					add(fmt.Sprintf("%s.columns[%d]", path, j), "实体 %q 不存在字段 %q", view.Entity, field)
				}
			}
		case "":
			add(path+".type", "必填")
		default:
			add(path+".type", "不支持的类型 %q（只支持 form / table）", view.Type)
		}
	}

	sort.SliceStable(issues, func(i, j int) bool { return issues[i].Path < issues[j].Path })
	return issues
}
