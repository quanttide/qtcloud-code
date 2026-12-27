// Package codebase 提供代码生产域（Codebase / Deliverable）的 HTTP 处理器。
//
// 领域边界：codebase 是生产单元，deliverable 是一次待装配的代码输出（文件树 +
// 装配目标 + 基线）。git 提交、分支、历史与构建发布归 qtcloud-devops；本服务不
// 依赖 git，base 与 target 只作为不透明字符串保存与返回。
//
// 端点：
//
//	GET    /metadata                                                                  结构清单
//	GET    /codebases                                                                 列出代码库
//	POST   /codebases                                                                 创建代码库
//	GET    /codebases/{codebase}                                                      读取代码库
//	PATCH  /codebases/{codebase}                                                      更新代码库
//	DELETE /codebases/{codebase}                                                      删除代码库及其交付物
//	GET    /codebases/{codebase}/contract                                             读取代码库契约
//	PUT    /codebases/{codebase}/contract                                             写入代码库契约（支持 If-Match）
//	DELETE /codebases/{codebase}/contract                                             删除代码库契约
//	GET    /codebases/{codebase}/deliverables                                         列出交付物
//	POST   /codebases/{codebase}/deliverables                                         创建交付物
//	GET    /codebases/{codebase}/deliverables/{deliverable}                           读取交付物
//	PATCH  /codebases/{codebase}/deliverables/{deliverable}                           更新交付物
//	DELETE /codebases/{codebase}/deliverables/{deliverable}                           删除交付物
//	POST   /codebases/{codebase}/deliverables/{deliverable}/submit                    提交装配
//	GET    /codebases/{codebase}/deliverables/{deliverable}/files                     列出文件
//	GET    /codebases/{codebase}/deliverables/{deliverable}/files/{path...}           读取文件
//	PUT    /codebases/{codebase}/deliverables/{deliverable}/files/{path...}           写入文件（支持 If-Match）
//	DELETE /codebases/{codebase}/deliverables/{deliverable}/files/{path...}           删除文件
//
// 对象键：codebases/<代码库>.json、
// codebases/<代码库>/deliverables/<交付物>.json 与
// codebases/<代码库>/deliverables/<交付物>/files/<路径>。
// 所有业务接口须带 X-Qtcloud-Code-Token 头；令牌来自 QTCLOUD_CODE_TOKEN。
package codebase

import (
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-code-provider/internal/store"
	"gopkg.in/yaml.v3"
)

const (
	maxFileBytes     = 16 << 20
	maxContractBytes = 1 << 20
	contractFileName = "contract.yaml"
	metadataKey      = "metadata.json"
	metadataSchema   = "qtcloud.code/1"
	metadataPathRule = "codebases/<代码库>/deliverables/<交付物>/files/<路径>"
	tokenHeader      = "X-Qtcloud-Code-Token"

	statusDraft     = "draft"
	statusSubmitted = "submitted"
	statusAssembled = "assembled"
	statusRejected  = "rejected"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Codebase 是接口返回的代码库对象。
type Codebase struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Target      string `json:"target"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// Deliverable 是一次待装配的代码输出。
type Deliverable struct {
	ID        string `json:"id"`
	Codebase  string `json:"codebase"`
	Title     string `json:"title"`
	Summary   string `json:"summary"`
	Base      string `json:"base"`
	Target    string `json:"target"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// File 是交付物内文件的元信息；正文通过 GET 单个文件读取。
type File struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	ETag      string `json:"etag"`
	UpdatedAt string `json:"updated_at"`
}

// Contract 是代码库契约的元信息；正文通过 GET 契约读取（YAML 原文）。
type Contract struct {
	Codebase  string `json:"codebase"`
	Size      int64  `json:"size"`
	ETag      string `json:"etag"`
	UpdatedAt string `json:"updated_at"`
}

type codebaseSummary struct {
	Name      string `json:"name"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updated_at"`
}

type codeMetadata struct {
	Schema    string            `json:"schema"`
	PathRule  string            `json:"path_rule"`
	Codebases []codebaseSummary `json:"codebases"`
}

// Handler 是代码库与交付物端点的 HTTP 处理器。
type Handler struct {
	st    store.Store
	token string
	now   func() time.Time
}

// NewHandler 构造处理器。
func NewHandler(st store.Store, token string) *Handler {
	return &Handler{st: st, token: token, now: time.Now}
}

// Register 挂载代码库、交付物与文件路由。
func (h *Handler) Register(mux *http.ServeMux) {
	sub := http.NewServeMux()
	sub.HandleFunc("GET /metadata", h.getMetadata)
	sub.HandleFunc("GET /codebases", h.list)
	sub.HandleFunc("POST /codebases", h.create)
	sub.HandleFunc("GET /codebases/{codebase}", h.get)
	sub.HandleFunc("PATCH /codebases/{codebase}", h.patch)
	sub.HandleFunc("DELETE /codebases/{codebase}", h.delete)
	sub.HandleFunc("GET /codebases/{codebase}/contract", h.getContract)
	sub.HandleFunc("PUT /codebases/{codebase}/contract", h.putContract)
	sub.HandleFunc("DELETE /codebases/{codebase}/contract", h.deleteContract)
	sub.HandleFunc("GET /codebases/{codebase}/deliverables", h.listDeliverables)
	sub.HandleFunc("POST /codebases/{codebase}/deliverables", h.createDeliverable)
	sub.HandleFunc("GET /codebases/{codebase}/deliverables/{deliverable}", h.getDeliverable)
	sub.HandleFunc("PATCH /codebases/{codebase}/deliverables/{deliverable}", h.patchDeliverable)
	sub.HandleFunc("DELETE /codebases/{codebase}/deliverables/{deliverable}", h.deleteDeliverable)
	sub.HandleFunc("POST /codebases/{codebase}/deliverables/{deliverable}/submit", h.submitDeliverable)
	sub.HandleFunc("GET /codebases/{codebase}/deliverables/{deliverable}/files", h.listFiles)
	sub.HandleFunc("GET /codebases/{codebase}/deliverables/{deliverable}/files/{path...}", h.getFile)
	sub.HandleFunc("PUT /codebases/{codebase}/deliverables/{deliverable}/files/{path...}", h.putFile)
	sub.HandleFunc("DELETE /codebases/{codebase}/deliverables/{deliverable}/files/{path...}", h.deleteFile)

	mux.Handle("/metadata", h.requireToken(sub))
	mux.Handle("/codebases", h.requireToken(sub))
	mux.Handle("/codebases/", h.requireToken(sub))
}

func (h *Handler) requireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get(tokenHeader)
		want := h.token
		if want == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
			writeError(w, http.StatusForbidden, "forbidden", "代码库接口令牌无效")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func codebaseKey(name string) string {
	return "codebases/" + name + ".json"
}

func codebasePrefix(name string) string {
	return "codebases/" + name + "/"
}

func deliverablesPrefix(codebase string) string {
	return codebasePrefix(codebase) + "deliverables/"
}

func deliverableKey(codebase, deliverable string) string {
	return deliverablesPrefix(codebase) + deliverable + ".json"
}

func contractKey(codebase string) string {
	return codebasePrefix(codebase) + contractFileName
}

func deliverablePrefix(codebase, deliverable string) string {
	return deliverablesPrefix(codebase) + deliverable + "/"
}

func filesPrefix(codebase, deliverable string) string {
	return deliverablePrefix(codebase, deliverable) + "files/"
}

func fileKey(codebase, deliverable, path string) string {
	return filesPrefix(codebase, deliverable) + path
}

func validSlug(s string) bool {
	return slugPattern.MatchString(s)
}

// cleanFilePath 校验交付物内路径：按 / 分段，拒绝空段、.、.. 与反斜杠。
func cleanFilePath(raw string) (string, error) {
	if raw == "" || strings.Contains(raw, "\\") {
		return "", errors.New("文件路径不合法")
	}
	segments := strings.Split(raw, "/")
	for _, seg := range segments {
		if seg == "" || seg == "." || seg == ".." {
			return "", errors.New("文件路径不合法")
		}
	}
	return strings.Join(segments, "/"), nil
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("cb-%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func newDeliverableID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("dl-%d", time.Now().UnixNano())
	}
	return "dl-" + hex.EncodeToString(b[:])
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

func (h *Handler) load(name string) (*Codebase, error) {
	raw, err := h.st.GetObject(codebaseKey(name))
	if err != nil {
		return nil, err
	}
	var cb Codebase
	if err := json.Unmarshal(raw, &cb); err != nil {
		return nil, fmt.Errorf("解析代码库: %w", err)
	}
	return &cb, nil
}

func (h *Handler) allCodebases() ([]Codebase, error) {
	listing, err := h.st.ListObjects("codebases/", "/")
	if err != nil {
		return nil, err
	}
	out := make([]Codebase, 0)
	for _, obj := range listing.Objects {
		if !strings.HasSuffix(obj.Key, ".json") {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(obj.Key, "codebases/"), ".json")
		if name == "" || strings.Contains(name, "/") {
			continue
		}
		cb, err := h.load(name)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return nil, err
		}
		out = append(out, *cb)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// syncMetadata 重写桶根 metadata.json：只登记 qtcloud-code 自己的代码库。
func (h *Handler) syncMetadata() error {
	list, err := h.allCodebases()
	if err != nil {
		return err
	}
	md := codeMetadata{
		Schema:    metadataSchema,
		PathRule:  metadataPathRule,
		Codebases: make([]codebaseSummary, 0, len(list)),
	}
	for _, cb := range list {
		md.Codebases = append(md.Codebases, codebaseSummary{
			Name:      cb.Name,
			Title:     cb.Title,
			UpdatedAt: cb.UpdatedAt,
		})
	}
	raw, err := json.MarshalIndent(md, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(metadataKey, raw)
}

func (h *Handler) getMetadata(w http.ResponseWriter, _ *http.Request) {
	list, err := h.allCodebases()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取结构清单失败: "+err.Error())
		return
	}
	md := codeMetadata{
		Schema:    metadataSchema,
		PathRule:  metadataPathRule,
		Codebases: make([]codebaseSummary, 0, len(list)),
	}
	for _, cb := range list {
		md.Codebases = append(md.Codebases, codebaseSummary{
			Name:      cb.Name,
			Title:     cb.Title,
			UpdatedAt: cb.UpdatedAt,
		})
	}
	writeJSON(w, http.StatusOK, md)
}

func (h *Handler) list(w http.ResponseWriter, _ *http.Request) {
	list, err := h.allCodebases()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "列出代码库失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"codebases": list})
}

type createRequest struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Target      string `json:"target"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if !validSlug(req.Name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "name 须匹配 ^[a-z0-9][a-z0-9-]*$")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "title 必填")
		return
	}
	if _, err := h.load(req.Name); err == nil {
		writeError(w, http.StatusConflict, "conflict", "代码库已存在")
		return
	} else if !errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusInternalServerError, "internal_error", "检查代码库失败: "+err.Error())
		return
	}

	now := h.now().UTC().Format(time.RFC3339)
	cb := Codebase{
		ID:          newUUID(),
		Name:        req.Name,
		Title:       req.Title,
		Description: req.Description,
		Target:      req.Target,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	raw, err := json.MarshalIndent(cb, "", "  ")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "序列化代码库失败")
		return
	}
	if err := h.st.PutObject(codebaseKey(req.Name), raw); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存代码库失败: "+err.Error())
		return
	}
	_ = h.syncMetadata()
	writeJSON(w, http.StatusCreated, cb)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("codebase")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "代码库名称不合法")
		return
	}
	cb, err := h.load(name)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "代码库不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取代码库失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cb)
}

type patchCodebaseRequest struct {
	Name        *string `json:"name"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Target      *string `json:"target"`
}

func (h *Handler) patch(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("codebase")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "代码库名称不合法")
		return
	}
	cb, err := h.load(name)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "代码库不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取代码库失败: "+err.Error())
		return
	}
	var req patchCodebaseRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if req.Name != nil && *req.Name != cb.Name {
		writeError(w, http.StatusBadRequest, "invalid_request", "代码库 name 不可改")
		return
	}
	if req.Title == nil && req.Description == nil && req.Target == nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "至少提供 title、description 或 target")
		return
	}
	if req.Title != nil {
		if strings.TrimSpace(*req.Title) == "" {
			writeError(w, http.StatusBadRequest, "invalid_request", "title 不能为空")
			return
		}
		cb.Title = *req.Title
	}
	if req.Description != nil {
		cb.Description = *req.Description
	}
	if req.Target != nil {
		cb.Target = *req.Target
	}
	cb.UpdatedAt = h.now().UTC().Format(time.RFC3339)
	raw, err := json.MarshalIndent(cb, "", "  ")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "序列化代码库失败")
		return
	}
	if err := h.st.PutObject(codebaseKey(name), raw); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存代码库失败: "+err.Error())
		return
	}
	_ = h.syncMetadata()
	writeJSON(w, http.StatusOK, cb)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("codebase")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "代码库名称不合法")
		return
	}
	if _, err := h.load(name); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "代码库不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取代码库失败: "+err.Error())
		return
	}
	if err := h.st.DeletePrefix(codebasePrefix(name)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除代码库内容失败: "+err.Error())
		return
	}
	if err := h.st.DeleteObject(codebaseKey(name)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除代码库失败: "+err.Error())
		return
	}
	_ = h.syncMetadata()
	w.WriteHeader(http.StatusNoContent)
}

// contractTarget 校验路径参数并加载代码库；失败时已写入错误响应，返回 false。
func (h *Handler) contractTarget(w http.ResponseWriter, r *http.Request) (string, bool) {
	name := r.PathValue("codebase")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "代码库名称不合法")
		return "", false
	}
	if _, err := h.load(name); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "代码库不存在")
			return "", false
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取代码库失败: "+err.Error())
		return "", false
	}
	return name, true
}

func (h *Handler) getContract(w http.ResponseWriter, r *http.Request) {
	name, ok := h.contractTarget(w, r)
	if !ok {
		return
	}
	obj, err := h.st.StatObject(contractKey(name))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "契约不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取契约元信息失败: "+err.Error())
		return
	}
	data, err := h.st.GetObject(contractKey(name))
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

func (h *Handler) putContract(w http.ResponseWriter, r *http.Request) {
	name, ok := h.contractTarget(w, r)
	if !ok {
		return
	}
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
	obj, err := h.st.PutObjectIfMatch(contractKey(name), body, ifMatch)
	if err != nil {
		if errors.Is(err, store.ErrETagMismatch) {
			writeError(w, http.StatusConflict, "etag_mismatch", "If-Match 与当前契约 ETag 不符")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "写入契约失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, Contract{
		Codebase:  name,
		Size:      obj.Size,
		ETag:      obj.ETag,
		UpdatedAt: obj.UpdatedAt.UTC().Format(time.RFC3339),
	})
}

func (h *Handler) deleteContract(w http.ResponseWriter, r *http.Request) {
	name, ok := h.contractTarget(w, r)
	if !ok {
		return
	}
	if err := h.st.DeleteObject(contractKey(name)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除契约失败: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) loadDeliverable(codebase, id string) (*Deliverable, error) {
	raw, err := h.st.GetObject(deliverableKey(codebase, id))
	if err != nil {
		return nil, err
	}
	var d Deliverable
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("解析交付物: %w", err)
	}
	return &d, nil
}

func (h *Handler) listDeliverables(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("codebase")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "代码库名称不合法")
		return
	}
	if _, err := h.load(name); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "代码库不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取代码库失败: "+err.Error())
		return
	}
	prefix := deliverablesPrefix(name)
	listing, err := h.st.ListObjects(prefix, "/")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "列出交付物失败: "+err.Error())
		return
	}
	out := make([]Deliverable, 0)
	for _, obj := range listing.Objects {
		if !strings.HasSuffix(obj.Key, ".json") {
			continue
		}
		rest := strings.TrimSuffix(strings.TrimPrefix(obj.Key, prefix), ".json")
		if rest == "" || strings.Contains(rest, "/") {
			continue
		}
		d, err := h.loadDeliverable(name, rest)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			writeError(w, http.StatusInternalServerError, "internal_error", "读取交付物失败: "+err.Error())
			return
		}
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt == out[j].CreatedAt {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt < out[j].CreatedAt
	})
	writeJSON(w, http.StatusOK, map[string]any{"deliverables": out})
}

type createDeliverableRequest struct {
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Base    string `json:"base"`
	Target  string `json:"target"`
}

func (h *Handler) createDeliverable(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("codebase")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "代码库名称不合法")
		return
	}
	cb, err := h.load(name)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "代码库不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取代码库失败: "+err.Error())
		return
	}
	var req createDeliverableRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "title 必填")
		return
	}
	target := req.Target
	if target == "" {
		target = cb.Target
	}
	now := h.now().UTC().Format(time.RFC3339)
	d := Deliverable{
		ID:        newDeliverableID(),
		Codebase:  name,
		Title:     req.Title,
		Summary:   req.Summary,
		Base:      req.Base,
		Target:    target,
		Status:    statusDraft,
		CreatedAt: now,
		UpdatedAt: now,
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "序列化交付物失败")
		return
	}
	if err := h.st.PutObject(deliverableKey(name, d.ID), raw); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存交付物失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

// deliverableTarget 校验路径参数并加载交付物；失败时已写入错误响应，返回 nil。
func (h *Handler) deliverableTarget(w http.ResponseWriter, r *http.Request) (*Deliverable, string) {
	name := r.PathValue("codebase")
	id := r.PathValue("deliverable")
	if !validSlug(name) {
		writeError(w, http.StatusBadRequest, "invalid_request", "代码库名称不合法")
		return nil, ""
	}
	if !validSlug(id) {
		writeError(w, http.StatusBadRequest, "invalid_request", "交付物标识不合法")
		return nil, ""
	}
	if _, err := h.load(name); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "代码库不存在")
			return nil, ""
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取代码库失败: "+err.Error())
		return nil, ""
	}
	d, err := h.loadDeliverable(name, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "交付物不存在")
			return nil, ""
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取交付物失败: "+err.Error())
		return nil, ""
	}
	return d, id
}

func (h *Handler) getDeliverable(w http.ResponseWriter, r *http.Request) {
	d, _ := h.deliverableTarget(w, r)
	if d == nil {
		return
	}
	writeJSON(w, http.StatusOK, d)
}

type patchDeliverableRequest struct {
	ID       *string `json:"id"`
	Codebase *string `json:"codebase"`
	Title    *string `json:"title"`
	Summary  *string `json:"summary"`
	Base     *string `json:"base"`
	Status   *string `json:"status"`
}

func (h *Handler) patchDeliverable(w http.ResponseWriter, r *http.Request) {
	d, _ := h.deliverableTarget(w, r)
	if d == nil {
		return
	}
	var req patchDeliverableRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if req.ID != nil && *req.ID != d.ID {
		writeError(w, http.StatusBadRequest, "invalid_request", "交付物 id 不可改")
		return
	}
	if req.Codebase != nil && *req.Codebase != d.Codebase {
		writeError(w, http.StatusBadRequest, "invalid_request", "交付物 codebase 不可改")
		return
	}
	if req.Title == nil && req.Summary == nil && req.Base == nil && req.Status == nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "至少提供 title、summary、base 或 status")
		return
	}
	if req.Title != nil {
		if strings.TrimSpace(*req.Title) == "" {
			writeError(w, http.StatusBadRequest, "invalid_request", "title 不能为空")
			return
		}
		d.Title = *req.Title
	}
	if req.Summary != nil {
		d.Summary = *req.Summary
	}
	if req.Base != nil {
		d.Base = *req.Base
	}
	if req.Status != nil {
		if *req.Status != statusAssembled && *req.Status != statusRejected {
			writeError(w, http.StatusConflict, "conflict", "status 只能由 submitted 置为 assembled 或 rejected")
			return
		}
		if d.Status != statusSubmitted {
			writeError(w, http.StatusConflict, "conflict", "只有 submitted 状态的交付物可以置为 assembled 或 rejected")
			return
		}
		d.Status = *req.Status
	}
	d.UpdatedAt = h.now().UTC().Format(time.RFC3339)
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "序列化交付物失败")
		return
	}
	if err := h.st.PutObject(deliverableKey(d.Codebase, d.ID), raw); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存交付物失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (h *Handler) deleteDeliverable(w http.ResponseWriter, r *http.Request) {
	d, _ := h.deliverableTarget(w, r)
	if d == nil {
		return
	}
	if err := h.st.DeletePrefix(deliverablePrefix(d.Codebase, d.ID)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除交付物内容失败: "+err.Error())
		return
	}
	if err := h.st.DeleteObject(deliverableKey(d.Codebase, d.ID)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除交付物失败: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) submitDeliverable(w http.ResponseWriter, r *http.Request) {
	d, _ := h.deliverableTarget(w, r)
	if d == nil {
		return
	}
	switch d.Status {
	case statusSubmitted:
		writeJSON(w, http.StatusOK, d)
		return
	case statusDraft:
		d.Status = statusSubmitted
		d.UpdatedAt = h.now().UTC().Format(time.RFC3339)
	default:
		writeError(w, http.StatusConflict, "conflict", "只有 draft 状态的交付物可以提交")
		return
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "序列化交付物失败")
		return
	}
	if err := h.st.PutObject(deliverableKey(d.Codebase, d.ID), raw); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存交付物失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (h *Handler) listFiles(w http.ResponseWriter, r *http.Request) {
	d, _ := h.deliverableTarget(w, r)
	if d == nil {
		return
	}
	prefix := filesPrefix(d.Codebase, d.ID)
	listing, err := h.st.ListObjects(prefix, "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "列出文件失败: "+err.Error())
		return
	}
	files := make([]File, 0, len(listing.Objects))
	for _, obj := range listing.Objects {
		if strings.HasSuffix(obj.Key, "/") {
			continue
		}
		name := strings.TrimPrefix(obj.Key, prefix)
		if name == "" {
			continue
		}
		files = append(files, File{
			Name:      name,
			Size:      obj.Size,
			ETag:      obj.ETag,
			UpdatedAt: obj.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	writeJSON(w, http.StatusOK, map[string]any{"files": files})
}

func (h *Handler) getFile(w http.ResponseWriter, r *http.Request) {
	d, _ := h.deliverableTarget(w, r)
	if d == nil {
		return
	}
	path, err := cleanFilePath(r.PathValue("path"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	key := fileKey(d.Codebase, d.ID, path)
	obj, err := h.st.StatObject(key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "文件不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取文件元信息失败: "+err.Error())
		return
	}
	data, err := h.st.GetObject(key)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "文件不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取文件失败: "+err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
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

func (h *Handler) putFile(w http.ResponseWriter, r *http.Request) {
	d, _ := h.deliverableTarget(w, r)
	if d == nil {
		return
	}
	if d.Status == statusAssembled {
		writeError(w, http.StatusConflict, "conflict", "已装配的交付物不可修改文件")
		return
	}
	path, err := cleanFilePath(r.PathValue("path"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxFileBytes))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "文件正文超过 16 MiB 上限")
			return
		}
		writeError(w, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	ifMatch := strings.TrimSpace(r.Header.Get("If-Match"))
	obj, err := h.st.PutObjectIfMatch(fileKey(d.Codebase, d.ID, path), body, ifMatch)
	if err != nil {
		if errors.Is(err, store.ErrETagMismatch) {
			writeError(w, http.StatusConflict, "etag_mismatch", "If-Match 与当前文件 ETag 不符")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "写入文件失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, File{
		Name:      path,
		Size:      obj.Size,
		ETag:      obj.ETag,
		UpdatedAt: obj.UpdatedAt.UTC().Format(time.RFC3339),
	})
}

func (h *Handler) deleteFile(w http.ResponseWriter, r *http.Request) {
	d, _ := h.deliverableTarget(w, r)
	if d == nil {
		return
	}
	if d.Status == statusAssembled {
		writeError(w, http.StatusConflict, "conflict", "已装配的交付物不可修改文件")
		return
	}
	path, err := cleanFilePath(r.PathValue("path"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if err := h.st.DeleteObject(fileKey(d.Codebase, d.ID, path)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除文件失败: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
