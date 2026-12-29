// Package store 提供 Runner 的记录存储接口与本地文件实现。
//
// 记录按应用隔离，布局：
//
//	<数据根目录>/applications/<app>/records/<entity>/<record-id>.json
//
// MVP 使用 file 驱动；后续可加 OSS 实现，接口不变。
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// ErrNotFound 表示记录不存在。
var ErrNotFound = errors.New("store: not found")

var componentPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Record 是一条记录的扁平 JSON 对象（id + 字段 + created_at + updated_at）。
type Record map[string]any

// RecordStore 是记录持久化接口。
type RecordStore interface {
	ListRecords(app, entity string) ([]Record, error)
	GetRecord(app, entity, id string) (Record, error)
	PutRecord(app, entity, id string, rec Record) error
	DeleteRecord(app, entity, id string) error
}

// Config 是记录存储配置。
type Config struct {
	Driver          string
	Path            string
	Endpoint        string
	AccessKeyID     string
	AccessKeySecret string
}

// New 按驱动构造记录存储（file 为本地目录，oss 为阿里云 OSS 桶）。
func New(cfg Config) (RecordStore, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.Driver)) {
	case "", "file":
		if strings.TrimSpace(cfg.Path) == "" {
			cfg.Path = "data"
		}
		return NewFile(cfg.Path)
	case "oss":
		return NewOSS(cfg)
	default:
		return nil, fmt.Errorf("store: 未知驱动 %q", cfg.Driver)
	}
}

func validateComponent(value string) error {
	if !componentPattern.MatchString(value) {
		return errors.New("store: 非法路径组件")
	}
	return nil
}

func validateEntity(app, entity string) error {
	if err := validateComponent(app); err != nil {
		return err
	}
	return validateComponent(entity)
}

func validateRecordID(id string) error {
	if !componentPattern.MatchString(id) {
		return errors.New("store: 非法记录标识")
	}
	return nil
}

// FileStore 把记录映射到本地目录。
type FileStore struct {
	mu   sync.RWMutex
	root string
}

// NewFile 打开（必要时创建）记录数据根目录。
func NewFile(root string) (*FileStore, error) {
	if root == "" {
		return nil, errors.New("store: 数据目录为空")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &FileStore{root: root}, nil
}

func (s *FileStore) entityDir(app, entity string) (string, error) {
	if err := validateEntity(app, entity); err != nil {
		return "", err
	}
	return filepath.Join(s.root, "applications", app, "records", entity), nil
}

func (s *FileStore) recordPath(app, entity, id string) (string, error) {
	if err := validateRecordID(id); err != nil {
		return "", err
	}
	dir, err := s.entityDir(app, entity)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, id+".json"), nil
}

// ListRecords 列出应用某实体的全部记录，按记录 id 升序。
func (s *FileStore) ListRecords(app, entity string) ([]Record, error) {
	dir, err := s.entityDir(app, entity)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Record{}, nil
		}
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	records := make([]Record, 0, len(names))
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, err
		}
		var rec Record
		if err := json.Unmarshal(data, &rec); err != nil {
			return nil, fmt.Errorf("store: 解析记录 %s: %w", name, err)
		}
		if rec == nil {
			continue
		}
		records = append(records, rec)
	}
	return records, nil
}

// GetRecord 读取单条记录；不存在返回 ErrNotFound。
func (s *FileStore) GetRecord(app, entity, id string) (Record, error) {
	path, err := s.recordPath(app, entity, id)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var rec Record
	if err := json.Unmarshal(data, &rec); err != nil {
		return nil, fmt.Errorf("store: 解析记录 %s: %w", id, err)
	}
	if rec == nil {
		return nil, ErrNotFound
	}
	return rec, nil
}

// PutRecord 写入整条记录（原子替换）。
func (s *FileStore) PutRecord(app, entity, id string, rec Record) error {
	path, err := s.recordPath(app, entity, id)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".record-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// DeleteRecord 删除记录；不存在返回 ErrNotFound。
func (s *FileStore) DeleteRecord(app, entity, id string) error {
	path, err := s.recordPath(app, entity, id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	return nil
}
