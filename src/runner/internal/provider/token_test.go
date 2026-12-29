package provider

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/quanttide/qtcloud-code-runner/internal/contentsource"
)

func TestClientCredentialsTokenFlow(t *testing.T) {
	var mu sync.Mutex
	tokenCalls := 0
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)

	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/oauth/token" {
			http.NotFound(w, r)
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("解析表单: %v", err)
		}
		if r.Form.Get("grant_type") != "client_credentials" ||
			r.Form.Get("client_id") != "cid" ||
			r.Form.Get("client_secret") != "csecret" {
			http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
			return
		}
		mu.Lock()
		tokenCalls++
		n := tokenCalls
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"minted-` + string(rune('0'+n)) + `","token_type":"Bearer","expires_in":900}`))
	}))
	defer auth.Close()

	var seenAuth []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seenAuth = append(seenAuth, r.Header.Get("Authorization"))
		mu.Unlock()
		_, _ = w.Write([]byte("hello"))
	}))
	defer api.Close()

	c := New(Config{
		BaseURL:      api.URL,
		TokenURL:     auth.URL + "/oauth/token",
		ClientID:     "cid",
		ClientSecret: "csecret",
		now:          func() time.Time { return now },
	})
	if !c.UsesClientCredentials() {
		t.Fatal("应使用客户端凭据")
	}

	for i := 0; i < 2; i++ {
		rc, _, err := c.Open(context.Background(), "app", contentsource.SourceDraft, "index.html")
		if err != nil {
			t.Fatalf("Open #%d: %v", i, err)
		}
		_, _ = io.ReadAll(rc)
		rc.Close()
	}
	mu.Lock()
	if tokenCalls != 1 {
		t.Errorf("缓存应复用令牌，token 端点调用 = %d", tokenCalls)
	}
	if len(seenAuth) != 2 || seenAuth[0] != "Bearer minted-1" || seenAuth[1] != "Bearer minted-1" {
		t.Errorf("Authorization = %v", seenAuth)
	}
	mu.Unlock()

	// 过期前 30 秒内应重新换取。
	now = now.Add(15*time.Minute - 10*time.Second)
	rc, _, err := c.Open(context.Background(), "app", contentsource.SourceDraft, "index.html")
	if err != nil {
		t.Fatalf("Open after expiry: %v", err)
	}
	_, _ = io.ReadAll(rc)
	rc.Close()
	mu.Lock()
	if tokenCalls != 2 {
		t.Errorf("过期后应重新换取，token 端点调用 = %d", tokenCalls)
	}
	if seenAuth[len(seenAuth)-1] != "Bearer minted-2" {
		t.Errorf("刷新后 Authorization = %v", seenAuth)
	}
	mu.Unlock()
}

func TestClientCredentialsRetryOnUnauthorized(t *testing.T) {
	var mu sync.Mutex
	tokenCalls := 0
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		tokenCalls++
		n := tokenCalls
		mu.Unlock()
		_, _ = w.Write([]byte(`{"access_token":"t` + string(rune('0'+n)) + `","expires_in":900}`))
	}))
	defer auth.Close()

	var auths []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		auths = append(auths, r.Header.Get("Authorization"))
		mu.Unlock()
		if r.Header.Get("Authorization") == "Bearer t1" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer api.Close()

	c := New(Config{
		BaseURL:      api.URL,
		TokenURL:     auth.URL,
		ClientID:     "cid",
		ClientSecret: "csecret",
	})
	rc, _, err := c.Open(context.Background(), "app", contentsource.SourceDraft, "index.html")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	body, _ := io.ReadAll(rc)
	rc.Close()
	if string(body) != "ok" {
		t.Fatalf("正文 = %q", body)
	}
	mu.Lock()
	if tokenCalls != 2 || len(auths) != 2 || auths[0] != "Bearer t1" || auths[1] != "Bearer t2" {
		t.Errorf("tokenCalls=%d auths=%v", tokenCalls, auths)
	}
	mu.Unlock()
}

func TestClientCredentialsMintErrors(t *testing.T) {
	auth := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
	}))
	defer auth.Close()

	c := New(Config{
		BaseURL:      "http://example.invalid",
		TokenURL:     auth.URL,
		ClientID:     "cid",
		ClientSecret: "bad",
	})
	_, _, err := c.Open(context.Background(), "app", contentsource.SourceDraft, "index.html")
	if err == nil || !strings.Contains(err.Error(), "换取服务令牌失败") {
		t.Fatalf("应报告换取令牌失败: %v", err)
	}
	if strings.Contains(err.Error(), "bad") || strings.Contains(err.Error(), "csecret") {
		t.Fatalf("错误信息不应泄露凭据: %v", err)
	}
}

func TestStaticTokenUsedWhenNoClientCredentials(t *testing.T) {
	var gotAuth string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("x"))
	}))
	defer api.Close()

	c := New(Config{BaseURL: api.URL, Token: "static", TokenURL: "http://example.invalid"})
	if c.UsesClientCredentials() {
		t.Fatal("缺客户端凭据时不应走 client_credentials")
	}
	rc, _, err := c.Open(context.Background(), "app", contentsource.SourceDraft, "index.html")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	rc.Close()
	if gotAuth != "Bearer static" {
		t.Fatalf("Authorization = %q", gotAuth)
	}
}
