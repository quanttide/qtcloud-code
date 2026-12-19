// Package store 提供对象存储抽象：按对象键读写与按前缀列举。
//
// 支持两种驱动：
//   - "file"：本地目录（开发环境）
//   - "oss"：阿里云 OSS（生产环境）
package store

import (
	"errors"
	"fmt"
	"strings"
)

// ErrNotFound 表示对象键不存在。
var ErrNotFound = errors.New("store: not found")

// ErrETagMismatch 表示乐观锁校验失败（If-Match 与当前对象 ETag 不符）。
var ErrETagMismatch = errors.New("store: etag mismatch")

// Store 是对象存储的统一接口。
type Store interface {
	// Get 读对象正文；键不存在回 ErrNotFound。
	Get(key string) ([]byte, error)
	// Put 整份写对象。
	Put(key string, data []byte) error
	// Delete 删除对象；不存在时幂等返回 nil。
	Delete(key string) error
	// List 列出前缀下的对象键（斜杠分隔、按字典序）。
	List(prefix string) ([]string, error)

	// GetObject 读对象正文；键不存在回 ErrNotFound。
	GetObject(key string) ([]byte, error)
	// StatObject 读对象元信息（大小、ETag、修改时间）；键不存在回 ErrNotFound。
	StatObject(key string) (Object, error)
	// PutObject 整份写对象；键以 / 结尾时写的是目录占位（0 字节）。
	PutObject(key string, data []byte) error
	// PutObjectIfMatch 按可选 If-Match 乐观锁写入对象并返回写入后的元信息。
	PutObjectIfMatch(key string, data []byte, ifMatch string) (Object, error)
	// DeleteObject 删除对象；不存在时幂等返回 nil。
	DeleteObject(key string) error
	// DeletePrefix 递归删除指定前缀下的全部对象；拒绝空前缀。
	DeletePrefix(prefix string) error
	// ListObjects 按前缀列举对象与子前缀；delimiter 为 "/" 时只列当前层。
	ListObjects(prefix, delimiter string) (Listing, error)
}

// Config 是存储配置。
type Config struct {
	Driver          string
	Path            string
	Endpoint        string
	AccessKeyID     string
	AccessKeySecret string
}

// New 按驱动构造存储。
func New(cfg Config) (Store, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Driver)) {
	case "", "file":
		return NewFile(cfg.Path)
	case "oss":
		return NewOSS(cfg)
	default:
		return nil, fmt.Errorf("store: 未知驱动 %q", cfg.Driver)
	}
}
