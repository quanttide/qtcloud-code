package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// tokenRefreshSkew 是提前刷新令牌的余量，避免请求发出后恰好过期。
const tokenRefreshSkew = 30 * time.Second

// tokenSource 为 Provider 客户端提供身份云服务令牌。
//
// 配置了客户端凭据（TokenURL + ClientID + ClientSecret）时按 OAuth 2.0
// client_credentials 换取短期服务令牌（scope code:provider）并缓存，过期前自动续换；
// 只配了 Token 时直接使用静态令牌。两者都不可用时返回空令牌（请求将被 Provider
// 拒绝，便于本地联调时暴露配置缺失）。
type tokenSource struct {
	staticToken  string
	tokenURL     string
	clientID     string
	clientSecret string
	httpClient   *http.Client
	now          func() time.Time

	mu        sync.Mutex
	token     string
	expiresAt time.Time
}

func newTokenSource(cfg Config, httpClient *http.Client) *tokenSource {
	now := cfg.now
	if now == nil {
		now = time.Now
	}
	return &tokenSource{
		staticToken:  strings.TrimSpace(cfg.Token),
		tokenURL:     strings.TrimSpace(cfg.TokenURL),
		clientID:     strings.TrimSpace(cfg.ClientID),
		clientSecret: strings.TrimSpace(cfg.ClientSecret),
		httpClient:   httpClient,
		now:          now,
	}
}

func (s *tokenSource) usesClientCredentials() bool {
	return s.tokenURL != "" && s.clientID != "" && s.clientSecret != ""
}

// Token 返回当前可用的服务令牌；配置了客户端凭据时按需换取并缓存。
func (s *tokenSource) Token(ctx context.Context) (string, error) {
	if !s.usesClientCredentials() {
		return s.staticToken, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token != "" && s.now().Add(tokenRefreshSkew).Before(s.expiresAt) {
		return s.token, nil
	}
	return s.mintLocked(ctx)
}

// Invalidate 丢弃缓存的令牌，下次调用 Token 时重新换取。
func (s *tokenSource) Invalidate() {
	if !s.usesClientCredentials() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = ""
	s.expiresAt = time.Time{}
}

// mintLocked 调用 token 端点换取客户端凭证令牌（调用方须持有 s.mu）。
func (s *tokenSource) mintLocked(ctx context.Context) (string, error) {
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", s.clientID)
	form.Set("client_secret", s.clientSecret)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("provider: 构造令牌请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("provider: 换取服务令牌失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		msg := strings.TrimSpace(string(snippet))
		if msg == "" {
			msg = http.StatusText(resp.StatusCode)
		}
		return "", fmt.Errorf("provider: 换取服务令牌失败: 状态 %d: %s", resp.StatusCode, msg)
	}
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return "", fmt.Errorf("provider: 解析令牌响应失败: %w", err)
	}
	if out.AccessToken == "" {
		return "", fmt.Errorf("provider: 令牌响应缺少 access_token")
	}
	ttl := time.Duration(out.ExpiresIn) * time.Second
	if ttl <= 0 {
		// 端点未给 expires_in 时保守缓存 5 分钟。
		ttl = 5 * time.Minute
	}
	s.token = out.AccessToken
	s.expiresAt = s.now().Add(ttl)
	return s.token, nil
}
