package codecontext

import (
	"strings"
	"testing"
)

func TestRenderCodebaseFiles(t *testing.T) {
	snap := Snapshot{
		Codebase:      "class-manager",
		Title:         "班级管理",
		CodebaseFiles: true,
		Files:         []File{{Path: "app.yaml", Content: "name: class-manager\n"}, {Path: "index.html", Content: "<h1>hi</h1>"}},
	}
	rendered := snap.Render()
	for _, want := range []string{"[代码库资料]", "班级管理", "沙箱目录：codebases/class-manager/files/", "codebases/class-manager/files/app.yaml", "codebases/class-manager/files/index.html", "app.yaml"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("Render 缺少 %q:\n%s", want, rendered)
		}
	}
	if strings.Contains(rendered, "<h1>hi</h1>") {
		t.Fatalf("Render 不应含文件正文: %s", rendered)
	}
	if snap.FilePath("index.html") != "codebases/class-manager/files/index.html" {
		t.Fatalf("FilePath = %q", snap.FilePath("index.html"))
	}
}

func TestRenderAndDigest(t *testing.T) {
	snap := Snapshot{
		Codebase:    "web",
		Title:       "网页生成",
		Description: "生成静态页",
		Target:      "devops/web",
		Deliverable: &Deliverable{ID: "dl-1", Title: "落地页", Base: "rev-1", Target: "devops/web", Status: "draft"},
		Files:       []File{{Path: "index.html", Content: "<h1>hi</h1>"}},
	}
	rendered := snap.Render()
	for _, want := range []string{"[代码库资料]", "网页生成", "代码库：网页生成（web）", "装配目标：devops/web", "交付物：落地页（dl-1）", "codebases/web/deliverables/dl-1/files/index.html"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("Render 缺少 %q:\n%s", want, rendered)
		}
	}
	if strings.Contains(rendered, "<h1>hi</h1>") {
		t.Fatalf("Render 不应含文件正文: %s", rendered)
	}
	if snap.Digest() == "" {
		t.Fatal("Digest 为空")
	}
	message := Compose(&snap, "生成页面")
	if !strings.Contains(message, "[用户消息]\n生成页面") {
		t.Fatalf("Compose = %q", message)
	}
}
