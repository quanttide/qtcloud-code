// Package authtest 提供测试用的身份云服务令牌鉴别器与已签名令牌。
package authtest

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-code-provider/internal/auth"
)

// New 返回一个按静态公钥验签的鉴别器与合法服务令牌（iss、aud、scope 取默认值）。
func New(t testing.TB) (*auth.Authenticator, string) {
	t.Helper()
	priv, pemText := testKey(t)
	a, err := auth.New(auth.Config{PublicKeyPEM: pemText})
	if err != nil {
		t.Fatalf("auth: %v", err)
	}
	now := time.Now()
	claims := map[string]any{
		"iss":   auth.DefaultServiceIssuer,
		"sub":   "qtcloud-provider",
		"aud":   auth.DefaultServiceAudience,
		"scope": auth.ScopeProvider,
		"iat":   now.Unix(),
		"exp":   now.Add(15 * time.Minute).Unix(),
	}
	return a, signToken(t, priv, claims)
}

// Sign 用临时密钥签一份自定义 claims 的令牌，仅用于构造非法令牌测试。
func Sign(t testing.TB, claims map[string]any) string {
	t.Helper()
	priv, _ := testKey(t)
	return signToken(t, priv, claims)
}

func testKey(t testing.TB) (*rsa.PrivateKey, string) {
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

func signToken(t testing.TB, key *rsa.PrivateKey, claims map[string]any) string {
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
