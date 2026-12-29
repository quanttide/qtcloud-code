package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// OSSStore 是阿里云 OSS 记录存储实现（生产 FC 用）。
type OSSStore struct {
	bucket *oss.Bucket
}

// NewOSS 构造 OSS 记录存储；桶名取 cfg.Path。
func NewOSS(cfg Config) (*OSSStore, error) {
	if strings.TrimSpace(cfg.Path) == "" {
		return nil, errors.New("store: oss 驱动需要桶名（QTCLOUD_CODE_STORE_PATH）")
	}
	if cfg.AccessKeyID == "" || cfg.AccessKeySecret == "" {
		return nil, errors.New("store: oss 驱动需要 QTCLOUD_CODE_OSS_ACCESS_KEY_ID 与 QTCLOUD_CODE_OSS_ACCESS_KEY_SECRET")
	}
	endpoint := cfg.Endpoint
	if endpoint == "" {
		endpoint = "oss-cn-hangzhou.aliyuncs.com"
	}
	client, err := oss.New(endpoint, cfg.AccessKeyID, cfg.AccessKeySecret, oss.UseCname(false))
	if err != nil {
		return nil, fmt.Errorf("store: init oss client: %w", err)
	}
	bucket, err := client.Bucket(cfg.Path)
	if err != nil {
		return nil, fmt.Errorf("store: use bucket %s: %w", cfg.Path, err)
	}
	return &OSSStore{bucket: bucket}, nil
}

func isOSSNotFound(err error) bool {
	var se oss.ServiceError
	return errors.As(err, &se) && (se.Code == "NoSuchKey" || se.Code == "NoSuchBucket")
}

func ossEntityPrefix(app, entity string) (string, error) {
	if err := validateEntity(app, entity); err != nil {
		return "", err
	}
	return "applications/" + app + "/records/" + entity + "/", nil
}

func ossRecordKey(app, entity, id string) (string, error) {
	if err := validateRecordID(id); err != nil {
		return "", err
	}
	prefix, err := ossEntityPrefix(app, entity)
	if err != nil {
		return "", err
	}
	return prefix + id + ".json", nil
}

func (s *OSSStore) getObject(key string) ([]byte, error) {
	body, err := s.bucket.GetObject(key)
	if err != nil {
		if isOSSNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("store: get %s: %w", key, err)
	}
	defer body.Close()
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, fmt.Errorf("store: read %s: %w", key, err)
	}
	return data, nil
}

func (s *OSSStore) listKeys(prefix string) ([]string, error) {
	keys := make([]string, 0)
	marker := ""
	for {
		res, err := s.bucket.ListObjects(oss.Prefix(prefix), oss.Marker(marker), oss.MaxKeys(200))
		if err != nil {
			return nil, fmt.Errorf("store: list %s: %w", prefix, err)
		}
		for _, obj := range res.Objects {
			if strings.HasSuffix(obj.Key, "/") {
				continue
			}
			keys = append(keys, obj.Key)
		}
		if !res.IsTruncated {
			break
		}
		marker = res.NextMarker
	}
	sort.Strings(keys)
	return keys, nil
}

// ListRecords 列出应用某实体的全部记录，按记录 id 升序。
func (s *OSSStore) ListRecords(app, entity string) ([]Record, error) {
	prefix, err := ossEntityPrefix(app, entity)
	if err != nil {
		return nil, err
	}
	keys, err := s.listKeys(prefix)
	if err != nil {
		return nil, err
	}
	records := make([]Record, 0, len(keys))
	for _, key := range keys {
		if !strings.HasSuffix(key, ".json") {
			continue
		}
		data, err := s.getObject(key)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				continue
			}
			return nil, err
		}
		var rec Record
		if err := json.Unmarshal(data, &rec); err != nil {
			return nil, fmt.Errorf("store: 解析记录 %s: %w", key, err)
		}
		if rec == nil {
			continue
		}
		records = append(records, rec)
	}
	return records, nil
}

// GetRecord 读取单条记录；不存在返回 ErrNotFound。
func (s *OSSStore) GetRecord(app, entity, id string) (Record, error) {
	key, err := ossRecordKey(app, entity, id)
	if err != nil {
		return nil, err
	}
	data, err := s.getObject(key)
	if err != nil {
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

// PutRecord 写入整条记录。
func (s *OSSStore) PutRecord(app, entity, id string, rec Record) error {
	key, err := ossRecordKey(app, entity, id)
	if err != nil {
		return err
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	if err := s.bucket.PutObject(key, bytes.NewReader(raw)); err != nil {
		return fmt.Errorf("store: put %s: %w", key, err)
	}
	return nil
}

// DeleteRecord 删除记录；不存在返回 ErrNotFound。
func (s *OSSStore) DeleteRecord(app, entity, id string) error {
	key, err := ossRecordKey(app, entity, id)
	if err != nil {
		return err
	}
	exists, err := s.bucket.IsObjectExist(key)
	if err != nil {
		return fmt.Errorf("store: stat %s: %w", key, err)
	}
	if !exists {
		return ErrNotFound
	}
	if err := s.bucket.DeleteObject(key); err != nil {
		if isOSSNotFound(err) {
			return ErrNotFound
		}
		return fmt.Errorf("store: delete %s: %w", key, err)
	}
	return nil
}
