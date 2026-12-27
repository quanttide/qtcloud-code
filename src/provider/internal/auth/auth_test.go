package auth

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testKey(t *testing.T) (*rsa.PrivateKey, string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return priv, string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func signToken(t *testing.T, key *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	header, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	payload, _ := json.Marshal(claims)
	unsigned := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	sum := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func serviceClaims(scope string) map[string]any {
	now := time.Now()
	return map[string]any{
		"iss":   DefaultServiceIssuer,
		"sub":   "qtcloud-provider",
		"aud":   DefaultServiceAudience,
		"scope": scope,
		"iat":   now.Unix(),
		"exp":   now.Add(15 * time.Minute).Unix(),
	}
}

func bearer(claims map[string]any, key *rsa.PrivateKey, t *testing.T) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/codebases", nil)
	r.Header.Set("Authorization", "Bearer "+signToken(t, key, claims))
	return r
}

func TestServiceTokenAccepted(t *testing.T) {
	priv, pemText := testKey(t)
	a, err := New(Config{PublicKeyPEM: pemText})
	if err != nil {
		t.Fatal(err)
	}
	if status, _, _ := a.Authenticate(bearer(serviceClaims(ScopeProvider), priv, t)); status != 0 {
		t.Fatalf("合法服务 token 应通过，得到 %d", status)
	}
}

func TestServiceTokenRejected(t *testing.T) {
	priv, pemText := testKey(t)
	a, err := New(Config{PublicKeyPEM: pemText})
	if err != nil {
		t.Fatal(err)
	}

	expired := serviceClaims(ScopeProvider)
	expired["exp"] = time.Now().Add(-time.Minute).Unix()
	if status, code, _ := a.Authenticate(bearer(expired, priv, t)); status != http.StatusUnauthorized || code != "token_expired" {
		t.Errorf("过期 token status=%d code=%s，期望 401 token_expired", status, code)
	}

	wrongAud := serviceClaims(ScopeProvider)
	wrongAud["aud"] = "qtcloud-work"
	if status, code, _ := a.Authenticate(bearer(wrongAud, priv, t)); status != http.StatusUnauthorized || code != "unauthorized" {
		t.Errorf("错误 audience status=%d code=%s，期望 401 unauthorized", status, code)
	}

	if status, code, _ := a.Authenticate(bearer(serviceClaims("work:provider"), priv, t)); status != http.StatusForbidden || code != "forbidden" {
		t.Errorf("缺 scope status=%d code=%s，期望 403 forbidden", status, code)
	}

	if status, _, _ := a.Authenticate(httptest.NewRequest(http.MethodGet, "/codebases", nil)); status != http.StatusUnauthorized {
		t.Errorf("无凭据 status=%d，期望 401", status)
	}

	// 旧的静态令牌头不再被接受
	r := httptest.NewRequest(http.MethodGet, "/codebases", nil)
	r.Header.Set("X-Qtcloud-Code-Token", "anything")
	if status, _, _ := a.Authenticate(r); status != http.StatusUnauthorized {
		t.Errorf("静态令牌头 status=%d，期望 401", status)
	}
}

func TestUnconfiguredReturnsNil(t *testing.T) {
	a, err := New(Config{})
	if err != nil {
		t.Fatal(err)
	}
	if a != nil {
		t.Fatalf("未配置公钥或 JWKS 应返回 nil，得到 %#v", a)
	}
}
