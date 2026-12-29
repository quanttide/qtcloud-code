// qtcloud-code provider：量潮编程云服务端（代码生产域 API 与代码对话）。
//
// 领域定位：本服务生产待装配的代码交付物（deliverable），git 的提交、分支、
// 历史与发布由 qtcloud-devops 管理；本服务不依赖 git，也不解析 commit。
//
// 存储驱动：
//   - file（默认）：QTCLOUD_CODE_STORE_PATH 指定本地目录
//   - oss：QTCLOUD_CODE_STORE_PATH 指定桶名，凭据走 QTCLOUD_CODE_OSS_*
//
// 对象键：codebases/<代码库>.json、
// codebases/<代码库>/deliverables/<交付物>.json、
// codebases/<代码库>/deliverables/<交付物>/files/<路径>；
// 系统级契约正本键：contract.yaml；会话状态键：assistant/sessions/<会话>.json。
//
// 代码库、契约与 assistant 接口须带 Authorization: Bearer <身份云服务令牌>，
// 校验配置见 internal/auth（QTCLOUD_CODE_AUTH_*）。未配置鉴权时不挂载这些路由（失败关闭）。
// assistant 接口需要 QTCLOUD_PI_BASE_URL 指向 qtcloud-pi，未配置时只挂载代码库与契约接口。
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-code-provider/internal/application"
	"github.com/quanttide/qtcloud-code-provider/internal/assistant"
	"github.com/quanttide/qtcloud-code-provider/internal/auth"
	"github.com/quanttide/qtcloud-code-provider/internal/codebase"
	"github.com/quanttide/qtcloud-code-provider/internal/contract"
	"github.com/quanttide/qtcloud-code-provider/internal/pi"
	"github.com/quanttide/qtcloud-code-provider/internal/store"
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
	addr := env("LISTEN_ADDR", ":8080")
	driver := env("QTCLOUD_CODE_STORE_DRIVER", "file")
	path := os.Getenv("QTCLOUD_CODE_STORE_PATH")
	if path == "" && strings.EqualFold(driver, "file") {
		path = "data"
	}
	st, err := store.New(store.Config{
		Driver:          driver,
		Path:            path,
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
		_, _ = w.Write([]byte(`{"status":"ok","driver":"` + driver + `"}` + "\n"))
	})
	authn, err := auth.New(auth.Config{
		JWKSURL:          os.Getenv("QTCLOUD_CODE_AUTH_JWKS_URL"),
		PublicKeyPEM:     os.Getenv("QTCLOUD_CODE_AUTH_PUBLIC_KEY"),
		PublicKeyPEMFile: os.Getenv("QTCLOUD_CODE_AUTH_PUBLIC_KEY_FILE"),
		ServiceIssuer:    os.Getenv("QTCLOUD_CODE_AUTH_ISSUER"),
		ServiceAudience:  os.Getenv("QTCLOUD_CODE_AUTH_AUDIENCE"),
		ServiceScope:     os.Getenv("QTCLOUD_CODE_AUTH_SCOPE"),
	})
	if err != nil {
		log.Fatalf("auth: %v", err)
	}
	if authn != nil {
		appHandler := application.NewHandler(st, authn, application.Config{
			RunnerBaseURL: os.Getenv("QTCLOUD_CODE_RUNNER_BASE_URL"),
		})
		codebaseHandler := codebase.NewHandler(st, authn)
		codebaseHandler.SetReferenceChecker(appHandler)
		codebaseHandler.Register(mux)
		appHandler.Register(mux)
		contract.NewHandler(st, authn).Register(mux)
		piClient := pi.NewClient(pi.Config{
			BaseURL:        env("QTCLOUD_PI_BASE_URL", ""),
			CreateTimeout:  envDuration("QTCLOUD_PI_CREATE_TIMEOUT_SECONDS", 180*time.Second),
			RequestTimeout: envDuration("QTCLOUD_PI_REQUEST_TIMEOUT_SECONDS", 30*time.Second),
		})
		if piClient != nil {
			assistant.NewHandler(st, piClient, authn).Register(mux)
		} else {
			log.Printf("qtcloud-code-provider: QTCLOUD_PI_BASE_URL 未配置，assistant 接口未启用")
		}
	} else {
		log.Printf("qtcloud-code-provider: 未配置 QTCLOUD_CODE_AUTH_*，代码库、契约与 assistant 接口未启用")
	}

	log.Printf("qtcloud-code-provider starting on %s (store driver=%s path=%s)", addr, driver, path)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
