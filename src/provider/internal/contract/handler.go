// Package contract 提供编程云的系统级契约 API（全服务共用一份 YAML 正本）。
//
// 端点（须带 X-Qtcloud-Code-Token 头；令牌来自 QTCLOUD_CODE_TOKEN）：
//
//	GET    /contract   读取契约（YAML 原文，带 ETag 与 Last-Modified）
//	PUT    /contract   写入契约（YAML 原文，支持 If-Match 乐观锁）
//	DELETE /contract   删除契约（幂等）
//
// 契约正本存对象键 contract.yaml（桶根），与 qtcloud-devops provider 的
// GET /contract 同款：每次请求从存储读取，不把契约编进二进制。
package contract

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-code-provider/internal/store"
	"gopkg.in/yaml.v3"
)

const (
	maxContractBytes = 1 << 20
	contractKey      = "contract.yaml"
	tokenHeader      = "X-Qtcloud-Code-Token"
)

// Contract 是契约的元信息；正文通过 GET /contract 读取（YAML 原文）。
type Contract struct {
	Size      int64  `json:"size"`
	ETag      string `json:"etag"`
	UpdatedAt string `json:"updated_at"`
}

// Handler 是系统级契约端点的 HTTP 处理器。
type Handler struct {
	st    store.Store
	token string
}

// NewHandler 构造处理器。
func NewHandler(st store.Store, token string) *Handler {
	return &Handler{st: st, token: token}
}

// Register 挂载契约路由。
func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("/contract", h.requireToken(http.HandlerFunc(h.dispatch)))
}

func (h *Handler) requireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get(tokenHeader)
		want := h.token
		if want == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			writeError(w, http.StatusForbidden, "forbidden", "系统接口令牌无效")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) dispatch(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.get(w, r)
	case http.MethodPut:
		h.put(w, r)
	case http.MethodDelete:
		h.delete(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "契约接口支持 GET、PUT、DELETE")
	}
}

func (h *Handler) get(w http.ResponseWriter, _ *http.Request) {
	obj, err := h.st.StatObject(contractKey)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "契约不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取契约元信息失败: "+err.Error())
		return
	}
	data, err := h.st.GetObject(contractKey)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "契约不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取契约失败: "+err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
	if obj.ETag != "" {
		w.Header().Set("ETag", `"`+obj.ETag+`"`)
	}
	if !obj.UpdatedAt.IsZero() {
		w.Header().Set("Last-Modified", obj.UpdatedAt.UTC().Format(http.TimeFormat))
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (h *Handler) put(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxContractBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "契约正文超过 1 MiB 上限")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	if len(bytes.TrimSpace(body)) == 0 {
		writeError(w, http.StatusBadRequest, "invalid_request", "契约正文为空")
		return
	}
	var doc any
	if err := yaml.Unmarshal(body, &doc); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "契约不是合法 YAML")
		return
	}
	ifMatch := strings.TrimSpace(r.Header.Get("If-Match"))
	obj, err := h.st.PutObjectIfMatch(contractKey, body, ifMatch)
	if err != nil {
		if errors.Is(err, store.ErrETagMismatch) {
			writeError(w, http.StatusConflict, "etag_mismatch", "If-Match 与当前契约 ETag 不符")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "写入契约失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, Contract{
		Size:      obj.Size,
		ETag:      obj.ETag,
		UpdatedAt: obj.UpdatedAt.UTC().Format(time.RFC3339),
	})
}

func (h *Handler) delete(w http.ResponseWriter, _ *http.Request) {
	if err := h.st.DeleteObject(contractKey); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除契约失败: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	})
}
