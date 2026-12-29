// qtcloud-code runner：量潮编程云 MVP 的最小运行环境。
//
// 路由：
//
//	GET /preview/{app}/...   运行应用绑定代码库的当前草稿
//	GET /a/{app}/...         运行应用当前发布快照
//	GET /api/{app}/schema    返回 app.yaml manifest
//	*   /api/{app}/records/...  记录 CRUD（按应用隔离）
//	GET /preview|a/{app}/__sdk.js         薄 JS SDK
//	GET /preview|a/{app}/__views/{view}   标准表单/表格视图页面
//	GET /healthz             健康检查（公开）
//
// 内容来自 Provider 内部只读接口（QTCLOUD_CODE_PROVIDER_BASE_URL，凭据取
// QTCLOUD_CODE_AUTH_CLIENT_ID/SECRET 按 client_credentials 换取短期服务令牌，
// 或 QTCLOUD_CODE_PROVIDER_TOKEN 静态令牌）；记录落在 QTCLOUD_CODE_STORE_PATH。
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-code-runner/internal/provider"
	"github.com/quanttide/qtcloud-code-runner/internal/records"
	"github.com/quanttide/qtcloud-code-runner/internal/static"
	"github.com/quanttide/qtcloud-code-runner/internal/store"
	"github.com/quanttide/qtcloud-code-runner/internal/views"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	seconds, err := strconv.Atoi(v)
	if err != nil || seconds <= 0 {
		return fallback
	}
	return time.Duration(seconds) * time.Second
}

func main() {
	addr := env("LISTEN_ADDR", ":8090")
	baseURL := strings.TrimSpace(os.Getenv("QTCLOUD_CODE_PROVIDER_BASE_URL"))
	if baseURL == "" {
		log.Fatalf("QTCLOUD_CODE_PROVIDER_BASE_URL 未配置")
	}
	tokenURL := strings.TrimSpace(os.Getenv("QTCLOUD_CODE_AUTH_TOKEN_URL"))
	if tokenURL == "" {
		issuer := env("QTCLOUD_CODE_AUTH_ISSUER", "https://api.quanttide.com/qtcloud-auth")
		tokenURL = strings.TrimRight(issuer, "/") + "/oauth/token"
	}
	source := provider.New(provider.Config{
		BaseURL:      baseURL,
		Token:        os.Getenv("QTCLOUD_CODE_PROVIDER_TOKEN"),
		TokenURL:     tokenURL,
		ClientID:     os.Getenv("QTCLOUD_CODE_AUTH_CLIENT_ID"),
		ClientSecret: os.Getenv("QTCLOUD_CODE_AUTH_CLIENT_SECRET"),
		HTTPClient: &http.Client{
			Timeout: envDuration("QTCLOUD_CODE_PROVIDER_TIMEOUT_SECONDS", 30*time.Second),
		},
	})
	authMode := "static-token"
	if source.UsesClientCredentials() {
		authMode = "client-credentials"
	}
	driver := env("QTCLOUD_CODE_STORE_DRIVER", "file")
	dataPath := os.Getenv("QTCLOUD_CODE_STORE_PATH")
	if dataPath == "" && strings.EqualFold(driver, "file") {
		dataPath = "data"
	}
	recordStore, err := store.New(store.Config{
		Driver:          driver,
		Path:            dataPath,
		Endpoint:        env("QTCLOUD_CODE_OSS_ENDPOINT", "oss-cn-hangzhou.aliyuncs.com"),
		AccessKeyID:     os.Getenv("QTCLOUD_CODE_OSS_ACCESS_KEY_ID"),
		AccessKeySecret: os.Getenv("QTCLOUD_CODE_OSS_ACCESS_KEY_SECRET"),
	})
	if err != nil {
		log.Fatalf("store: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}` + "\n"))
	})
	static.NewHandler(source).Register(mux)
	records.NewHandler(source, recordStore).Register(mux)
	views.NewHandler(source).Register(mux)

	log.Printf("qtcloud-code-runner starting on %s (provider=%s auth=%s store=%s:%s)", addr, baseURL, authMode, driver, dataPath)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
