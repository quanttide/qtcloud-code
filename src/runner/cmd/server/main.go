// qtcloud-code runner：量潮编程云 MVP 的最小运行环境。
//
// 路由：
//
//	GET /preview/{app}/...   运行应用绑定代码库的当前草稿
//	GET /a/{app}/...         运行应用当前发布快照
//	GET /healthz             健康检查（公开）
//
// 内容来自 Provider 内部只读接口（QTCLOUD_CODE_PROVIDER_BASE_URL 与
// QTCLOUD_CODE_PROVIDER_TOKEN）；记录 API、manifest 校验与视图在后续 alpha 加入。
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-code-runner/internal/provider"
	"github.com/quanttide/qtcloud-code-runner/internal/static"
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
	source := provider.New(provider.Config{
		BaseURL: baseURL,
		Token:   os.Getenv("QTCLOUD_CODE_PROVIDER_TOKEN"),
		HTTPClient: &http.Client{
			Timeout: envDuration("QTCLOUD_CODE_PROVIDER_TIMEOUT_SECONDS", 30*time.Second),
		},
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}` + "\n"))
	})
	static.NewHandler(source).Register(mux)

	log.Printf("qtcloud-code-runner starting on %s (provider=%s)", addr, baseURL)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
