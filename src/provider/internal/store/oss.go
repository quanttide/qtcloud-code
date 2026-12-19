package store

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// OSSStore 是阿里云 OSS 对象存储实现（生产 FC 用）。
type OSSStore struct {
	bucket *oss.Bucket
}

// NewOSS 构造 OSS 存储；桶名取 cfg.Path。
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

// Get 读对象正文；键不存在回 ErrNotFound。
func (s *OSSStore) Get(key string) ([]byte, error) {
	body, err := s.bucket.GetObject(key)
	if err != nil {
		if isOSSNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("store: get %s: %w", key, err)
	}
	defer body.Close()
	data, err := readAll(body)
	if err != nil {
		return nil, fmt.Errorf("store: read %s: %w", key, err)
	}
	return data, nil
}

// Put 整份写对象。
func (s *OSSStore) Put(key string, data []byte) error {
	if err := s.bucket.PutObject(key, bytes.NewReader(data)); err != nil {
		return fmt.Errorf("store: put %s: %w", key, err)
	}
	return nil
}

// Delete 删除对象；不存在时幂等返回 nil。
func (s *OSSStore) Delete(key string) error {
	if err := s.bucket.DeleteObject(key); err != nil && !isOSSNotFound(err) {
		return fmt.Errorf("store: delete %s: %w", key, err)
	}
	return nil
}

// List 列出前缀下的对象键（斜杠分隔、按字典序）；目录占位对象不计。
func (s *OSSStore) List(prefix string) ([]string, error) {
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

func readAll(body interface{ Read([]byte) (int, error) }) ([]byte, error) {
	var buf bytes.Buffer
	_, err := buf.ReadFrom(body)
	return buf.Bytes(), err
}
