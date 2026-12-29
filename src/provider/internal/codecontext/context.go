// Package codecontext 组装交给 Agent 的代码库上下文。
//
// 这里只做领域快照的渲染与摘要，不依赖 HTTP 与 qtcloud-pi；代码库与交付物
// 快照由 assistant 从对象存储读取组装。
package codecontext

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// File 是一个同步到 Agent 沙箱的交付物文件。
type File struct {
	Path      string
	UpdatedAt string
	Content   string
}

// Deliverable 是上下文里描述的交付物。
type Deliverable struct {
	ID      string
	Title   string
	Summary string
	Base    string
	Target  string
	Status  string
}

// DeliverableSummary 是未指定交付物时列出的代码库交付物摘要。
type DeliverableSummary struct {
	ID     string
	Title  string
	Status string
}

// Snapshot 是某个代码库（及可选交付物）的文件快照。
// CodebaseFiles 为 true 时按代码库直接持文件渲染（MVP 主模式，交付物为空）。
type Snapshot struct {
	Codebase      string
	Title         string
	Description   string
	Target        string
	CodebaseFiles bool
	Deliverable   *Deliverable
	Deliverables  []DeliverableSummary
	Files         []File
	// Omitted 记录因非文本原因未同步到沙箱的文件路径。
	Omitted []string
}

// SandboxRoot 返回交付物文件在 Agent 沙箱中的相对目录。
func SandboxRoot(codebase, deliverable string) string {
	return fmt.Sprintf("codebases/%s/deliverables/%s/files", codebase, deliverable)
}

// CodebaseSandboxRoot 返回代码库直接挂文件时在 Agent 沙箱中的相对目录。
func CodebaseSandboxRoot(codebase string) string {
	return fmt.Sprintf("codebases/%s/files", codebase)
}

// FilePath 返回文件在 Agent 沙箱中的相对路径。
func (s Snapshot) FilePath(path string) string {
	if s.Deliverable != nil {
		return SandboxRoot(s.Codebase, s.Deliverable.ID) + "/" + path
	}
	return CodebaseSandboxRoot(s.Codebase) + "/" + path
}

// Render 把代码库与交付物清单渲染成给 Agent 的文本上下文。
// 文件正文不进入上下文，以沙箱文件为准，由 Agent 按需读取。
func (s Snapshot) Render() string {
	var b strings.Builder
	b.WriteString("[代码库资料]\n")
	name := s.Codebase
	if s.Title != "" && s.Title != s.Codebase {
		name = fmt.Sprintf("%s（%s）", s.Title, s.Codebase)
	}
	fmt.Fprintf(&b, "代码库：%s\n", name)
	if s.Description != "" {
		fmt.Fprintf(&b, "说明：%s\n", s.Description)
	}
	if s.Target != "" {
		fmt.Fprintf(&b, "装配目标：%s\n", s.Target)
	}
	if s.Deliverable == nil && s.CodebaseFiles {
		fmt.Fprintf(&b, "沙箱目录：%s/\n", CodebaseSandboxRoot(s.Codebase))
		b.WriteString("代码库文件（含根目录 app.yaml）已同步到沙箱，需要内容时请读取文件；直接修改、新增或删除沙箱里的文件后，系统会列出变更，由用户确认写回代码库。应用结构声明放在沙箱目录根下 app.yaml，实体、字段与视图遵循 app.yaml 协议（name、entities、views）。生成的入口页面放在 index.html，入口引用的相对路径资源需一并生成。\n")
		if len(s.Files) == 0 {
			b.WriteString("代码库内暂无文件。\n")
		}
		for _, file := range s.Files {
			line := fmt.Sprintf("- %s", s.FilePath(file.Path))
			if file.UpdatedAt != "" {
				line += fmt.Sprintf("（更新于 %s）", file.UpdatedAt)
			}
			b.WriteString(line + "\n")
		}
		if len(s.Omitted) > 0 {
			fmt.Fprintf(&b, "\n以下文件不是 UTF-8 文本，未同步到沙箱：%s\n", strings.Join(s.Omitted, "、"))
		}
		return strings.TrimRight(b.String(), "\n")
	}
	if s.Deliverable == nil {
		b.WriteString("当前未指定交付物，沙箱未同步文件。\n")
		if len(s.Deliverables) == 0 {
			b.WriteString("该代码库下暂无交付物，请先在代码库内创建交付物再选择。\n")
		} else {
			b.WriteString("可用交付物：\n")
			for _, d := range s.Deliverables {
				line := fmt.Sprintf("- %s（%s", d.ID, d.Status)
				if d.Title != "" {
					line += "，" + d.Title
				}
				line += "）"
				b.WriteString(line + "\n")
			}
		}
		return strings.TrimRight(b.String(), "\n")
	}
	d := s.Deliverable
	line := fmt.Sprintf("交付物：%s（%s）\n", d.Title, d.ID)
	if d.Summary != "" {
		line += fmt.Sprintf("摘要：%s\n", d.Summary)
	}
	line += fmt.Sprintf("状态：%s\n", d.Status)
	if d.Base != "" {
		line += fmt.Sprintf("基线：%s\n", d.Base)
	}
	if d.Target != "" {
		line += fmt.Sprintf("装配目标：%s\n", d.Target)
	}
	b.WriteString(line)
	fmt.Fprintf(&b, "沙箱目录：%s/\n", SandboxRoot(s.Codebase, d.ID))
	b.WriteString("交付物文件已同步到沙箱，需要内容时请读取文件；直接修改、新增或删除沙箱里的文件后，系统会列出变更，由用户确认写回交付物。生成的 HTML 等文件放在该目录下即可预览。\n")
	if len(s.Files) == 0 {
		b.WriteString("交付物内暂无文件。\n")
	}
	for _, file := range s.Files {
		line := fmt.Sprintf("- %s", s.FilePath(file.Path))
		if file.UpdatedAt != "" {
			line += fmt.Sprintf("（更新于 %s）", file.UpdatedAt)
		}
		b.WriteString(line + "\n")
	}
	if len(s.Omitted) > 0 {
		fmt.Fprintf(&b, "\n以下文件不是 UTF-8 文本，未同步到沙箱：%s\n", strings.Join(s.Omitted, "、"))
	}
	return strings.TrimRight(b.String(), "\n")
}

// Digest 是资料清单与文件内容的摘要，用于判断上下文是否需要重新注入。
func (s Snapshot) Digest() string {
	sum := sha256.Sum256([]byte(s.Render() + "\x00" + s.FilesDigest()))
	return hex.EncodeToString(sum[:])
}

// FilesDigest 是完整交付物文件内容的摘要，用于判断沙箱文件是否需要重新同步。
func (s Snapshot) FilesDigest() string {
	h := sha256.New()
	for _, file := range s.Files {
		fmt.Fprintf(h, "%s\x00%s\x00%s\x00", file.Path, file.UpdatedAt, file.Content)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Compose 把代码库资料上下文与用户消息拼成发给 Agent 的文本。
func Compose(snapshot *Snapshot, message string) string {
	if snapshot == nil {
		return message
	}
	return snapshot.Render() + "\n\n---\n\n[用户消息]\n" + message
}
