// Package auth 校验 qtcloud-code provider 的调用方身份。
//
// 调用方用 qtcloud-auth 登记的服务账号换取短期服务 JWT，以 Authorization: Bearer 调用；
// 本服务本地验签（qtcloud-auth 的 JWKS 或静态公钥）、校验 iss、aud 与 scope
// （默认 code:provider），不认原始共享密钥。
package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/tokenverify"
)

// 默认约定。
const (
	// ScopeProvider 是服务账号访问本服务所需的 scope。
	ScopeProvider = "code:provider"
	// DefaultServiceIssuer 是 qtcloud-auth 的 iss。
	DefaultServiceIssuer = "https://api.quanttide.com/qtcloud-auth"
	// DefaultServiceAudience 是本服务的 audience。
	DefaultServiceAudience = "qtcloud-code"
)

// Config 是鉴权配置。
type Config struct {
	JWKSURL          string // qtcloud-auth JWKS 地址
	PublicKeyPEM     string // 静态 PEM 内容
	PublicKeyPEMFile string // 静态 PEM 文件
	ServiceIssuer    string // 服务 token 的 iss，默认 DefaultServiceIssuer
	ServiceAudience  string // 服务 token 的 aud，默认 DefaultServiceAudience
	ServiceScope     string // 要求的服务 scope，默认 ScopeProvider
}

// Authenticator 校验请求凭据。
type Authenticator struct {
	verifier *tokenverify.Verifier
	issuer   string
	audience string
	scope    string
}

// New 构造鉴别器。既没有身份云公钥也没有 JWKS 地址时返回 nil（调用方不挂载业务路由）。
func New(cfg Config) (*Authenticator, error) {
	issuer := strings.TrimSpace(cfg.ServiceIssuer)
	if issuer == "" {
		issuer = DefaultServiceIssuer
	}
	audience := strings.TrimSpace(cfg.ServiceAudience)
	if audience == "" {
		audience = DefaultServiceAudience
	}
	scope := strings.TrimSpace(cfg.ServiceScope)
	if scope == "" {
		scope = ScopeProvider
	}

	hasKeys := strings.TrimSpace(cfg.JWKSURL) != "" ||
		strings.TrimSpace(cfg.PublicKeyPEM) != "" ||
		strings.TrimSpace(cfg.PublicKeyPEMFile) != ""
	if !hasKeys {
		return nil, nil
	}

	verifier, err := tokenverify.New(tokenverify.Config{
		StaticPublicPEM:         cfg.PublicKeyPEM,
		StaticPublicPEMFile:     cfg.PublicKeyPEMFile,
		JWKSURL:                 cfg.JWKSURL,
		JWKSRefreshOnUnknownKey: true,
		JWKSStaleOnError:        true,
		JWKSMinRefreshInterval:  5 * time.Minute,
	})
	if err != nil {
		return nil, err
	}
	return &Authenticator{verifier: verifier, issuer: issuer, audience: audience, scope: scope}, nil
}

// Enabled 判断鉴权是否可用。
func (a *Authenticator) Enabled() bool {
	return a != nil && a.verifier != nil
}

// Authenticate 校验请求；通过时返回 0，否则返回 HTTP 状态、错误码与消息。
func (a *Authenticator) Authenticate(r *http.Request) (int, string, string) {
	if !a.Enabled() {
		return http.StatusServiceUnavailable, "service_unavailable", "服务未配置鉴权"
	}

	token := bearerToken(r)
	if token == "" {
		return http.StatusUnauthorized, "unauthorized", "缺少 Authorization Bearer 凭据"
	}
	claims, err := a.verifier.Verify(r.Context(), token)
	if err != nil {
		if errors.Is(err, tokenverify.ErrExpiredToken) {
			return http.StatusUnauthorized, "token_expired", "服务令牌已过期"
		}
		return http.StatusUnauthorized, "unauthorized", "服务令牌无效"
	}
	if claims.Issuer != a.issuer || !hasAudience(claims.Audience, a.audience) {
		return http.StatusUnauthorized, "unauthorized", "服务令牌签发方或 audience 不匹配"
	}
	if !hasScope(claims.Raw, a.scope) {
		return http.StatusForbidden, "forbidden", "服务令牌缺少 " + a.scope + " scope"
	}
	return 0, "", ""
}

// Require 包一层中间件：校验失败写统一错误体。
func (a *Authenticator) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status, code, message := a.Authenticate(r); status != 0 {
			writeError(w, status, code, message)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

func bearerToken(r *http.Request) string {
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(h) > 7 && strings.EqualFold(h[:7], "Bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func hasScope(raw map[string]any, want string) bool {
	if raw == nil {
		return false
	}
	switch v := raw["scope"].(type) {
	case string:
		return containsField(v, want)
	case []string:
		for _, s := range v {
			if containsField(s, want) {
				return true
			}
		}
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok && containsField(s, want) {
				return true
			}
		}
	}
	return false
}

func containsField(s, want string) bool {
	for _, field := range strings.Fields(s) {
		if field == want {
			return true
		}
	}
	return false
}

func hasAudience(aud []string, want string) bool {
	for _, value := range aud {
		if value == want {
			return true
		}
	}
	return false
}
