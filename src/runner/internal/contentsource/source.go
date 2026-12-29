// Package contentsource 定义 Runner 的应用内容来源接口。
//
// MVP 实现从 Provider 内部只读内容接口读取绑定代码库草稿或发布快照；
// 将来切换 Gitea ref（方案 B）时只替换实现，不动路由与内容交付协议。
package contentsource

import (
	"context"
	"errors"
	"io"
	"time"
)

const (
	// SourceDraft 表示绑定代码库的当前草稿。
	SourceDraft = "draft"
	// SourcePublished 表示应用当前发布快照。
	SourcePublished = "published"
)

// ErrNotFound 表示应用内容中不存在指定文件。
var ErrNotFound = errors.New("contentsource: not found")

// Meta 是一个内容文件的元信息。
type Meta struct {
	Name string
	Size int64
	ETag string
	// Modified 为零值表示上游未提供修改时间。
	Modified time.Time
}

// Source 按应用、来源（draft / published）与相对路径打开文件内容。
// 文件不存在返回 ErrNotFound；其他错误视为上游不可用。
type Source interface {
	Open(ctx context.Context, app, from, path string) (io.ReadCloser, Meta, error)
}
