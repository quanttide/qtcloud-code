// qtcloud-code provider：量潮编程云服务端（代码生产域 API）。
//
// 领域定位：本服务生产待装配的代码交付物（deliverable），git 的提交、分支、
// 历史与发布由 qtcloud-devops 管理；本服务不依赖 git，也不解析 commit。
//
// 存储驱动：
//   - file（默认）：QTCLOUD_CODE_STORE_PATH 指定本地目录
//   - oss：QTCLOUD_CODE_STORE_PATH 指定桶名，凭据走 QTCLOUD_CODE_OSS_*
//
// 对象键：codebases/<代码库>.json、
// codebases/<代码库>/deliverables/<交付物>.json 与
// codebases/<代码库>/deliverables/<交付物>/files/<路径>。
//
// 业务接口须带 X-Qtcloud-Code-Token 头，令牌来自 QTCLOUD_CODE_TOKEN；
// 未配置令牌时不挂载业务路由（失败关闭）。
package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/quanttide/qtcloud-code-provider/internal/codebase"
	"github.com/quanttide/qtcloud-code-provider/internal/store"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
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
	if token := os.Getenv("QTCLOUD_CODE_TOKEN"); token != "" {
		codebase.NewHandler(st, token).Register(mux)
	} else {
		log.Printf("qtcloud-code-provider: QTCLOUD_CODE_TOKEN 未配置，业务接口未启用")
	}

	log.Printf("qtcloud-code-provider starting on %s (store driver=%s path=%s)", addr, driver, path)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
