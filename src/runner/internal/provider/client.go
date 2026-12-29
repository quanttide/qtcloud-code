// Package provider 通过 Provider 内部只读内容接口读取应用草稿与发布快照。
//
// 接口：
//
//	GET {base}/internal/applications/{app}/files/{path...}?source=draft|published
//
// 请求带身份云服务令牌（Authorization: Bearer），只在本服务持有，不下发浏览器。
package provider

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-code-runner/internal/contentsource"
)

// Config 是 Provider 客户端配置。
type Config struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

// Client 是 contentsource.Source 的 Provider 实现。
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// New 构造 Provider 内容客户端。
func New(cfg Config) *Client {
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{
		baseURL:    strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		token:      strings.TrimSpace(cfg.Token),
		httpClient: client,
	}
}

// Open 从 Provider 内部只读接口打开文件，返回流式响应体与元信息。
func (c *Client) Open(ctx context.Context, app, from, path string) (io.ReadCloser, contentsource.Meta, error) {
	if c.baseURL == "" {
		return nil, contentsource.Meta{}, errors.New("provider: 未配置基址")
	}
	target := c.baseURL + "/internal/applications/" + url.PathEscape(app) +
		"/files/" + url.PathEscape(path) + "?source=" + url.QueryEscape(from)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, contentsource.Meta{}, fmt.Errorf("provider: 构造请求失败: %w", err)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, contentsource.Meta{}, fmt.Errorf("provider: 请求失败: %w", err)
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, contentsource.Meta{}, contentsource.ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		resp.Body.Close()
		msg := strings.TrimSpace(string(snippet))
		if msg == "" {
			msg = http.StatusText(resp.StatusCode)
		}
		return nil, contentsource.Meta{}, fmt.Errorf("provider: 状态 %d: %s", resp.StatusCode, msg)
	}
	meta := contentsource.Meta{
		Name: path,
		Size: resp.ContentLength,
		ETag: resp.Header.Get("ETag"),
	}
	if lm := resp.Header.Get("Last-Modified"); lm != "" {
		if t, err := http.ParseTime(lm); err == nil {
			meta.Modified = t
		}
	}
	return resp.Body, meta, nil
}
