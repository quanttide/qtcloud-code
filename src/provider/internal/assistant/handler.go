// Package assistant 提供代码库对话（Assistant）的 HTTP 处理器。
//
// 端点按「会话 → 消息 / 代码库变更」挂载：
//
//	POST   /assistant/sessions/{sessionId}/messages               发送消息（SSE），请求体 {message, codebase}
//	DELETE /assistant/sessions/{sessionId}                        释放会话对应的 Agent
//	GET    /assistant/sessions/{sessionId}/codebase/changes       列出沙箱与代码库文件的差异
//	POST   /assistant/sessions/{sessionId}/codebase/apply         把沙箱变更写回代码库草稿
//
// 旧「交付物」上下文（deliverable/changes、deliverable/apply 与请求体 deliverable）
// 迁移期冻结保留，验收后删除。
//
// 会话由调用方（qtcloud provider）的对话标识标识；本服务只保存会话对应的
// qtcloud-pi Agent 标识与代码库同步状态（对象键 assistant/sessions/<sessionId>.json），
// 不保存对话消息历史。所有 /assistant 请求须带 Authorization: Bearer <身份云服务令牌>。
package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/quanttide/qtcloud-code-provider/internal/auth"
	"github.com/quanttide/qtcloud-code-provider/internal/codecontext"
	"github.com/quanttide/qtcloud-code-provider/internal/manifest"
	"github.com/quanttide/qtcloud-code-provider/internal/pi"
	"github.com/quanttide/qtcloud-code-provider/internal/store"
)

const (
	maxMessageBytes = 1 << 20
	maxFileBytes    = 16 << 20
	sessionPrefix   = "assistant/sessions/"
)

var (
	sessionIDPattern   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
	slugPattern        = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	errSessionNotFound = errors.New("assistant: 会话不存在")
	errAssembled       = errors.New("assistant: 交付物已装配")
)

// sessionRecord 是落桶的会话状态：qtcloud-pi Agent 与代码库/交付物同步摘要。
type sessionRecord struct {
	SessionID     string   `json:"sessionId"`
	AgentID       string   `json:"agentId,omitempty"`
	ContextKey    string   `json:"contextKey,omitempty"`
	ContextDigest string   `json:"contextDigest,omitempty"`
	SyncKey       string   `json:"syncKey,omitempty"`
	SyncDigest    string   `json:"syncDigest,omitempty"`
	SyncFiles     []string `json:"syncFiles,omitempty"`
	CreatedAt     string   `json:"createdAt,omitempty"`
	UpdatedAt     string   `json:"updatedAt,omitempty"`
}

// DeliverableChange 是交付物文件相对沙箱的待确认变更。
type DeliverableChange struct {
	Action string `json:"action"`
	Path   string `json:"path"`
	Size   int    `json:"size,omitempty"`
}

type codebaseRecord struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Target      string `json:"target"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type deliverableRecord struct {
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

// Handler 是 assistant 端点的 HTTP 处理器。
type Handler struct {
	st  store.Store
	pi  *pi.Client
	a   *auth.Authenticator
	now func() time.Time
}

// NewHandler 构造处理器。
func NewHandler(st store.Store, piClient *pi.Client, a *auth.Authenticator) *Handler {
	return &Handler{st: st, pi: piClient, a: a, now: time.Now}
}

// Register 挂载会话消息、会话删除与交付物变更/写回路由。
func (h *Handler) Register(mux *http.ServeMux) {
	sub := http.NewServeMux()
	sub.HandleFunc("POST /assistant/sessions/{sessionId}/messages", h.sendMessage)
	sub.HandleFunc("DELETE /assistant/sessions/{sessionId}", h.deleteSession)
	sub.HandleFunc("GET /assistant/sessions/{sessionId}/codebase/changes", h.getCodebaseChanges)
	sub.HandleFunc("POST /assistant/sessions/{sessionId}/codebase/apply", h.applyCodebaseChanges)
	sub.HandleFunc("GET /assistant/sessions/{sessionId}/deliverable/changes", h.getDeliverableChanges)
	sub.HandleFunc("POST /assistant/sessions/{sessionId}/deliverable/apply", h.applyDeliverableChanges)

	mux.Handle("/assistant/", h.a.Require(sub))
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

func validSlug(s string) bool {
	return slugPattern.MatchString(s)
}

func cleanRelativePath(raw string) (string, error) {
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

func sessionKey(sessionID string) string {
	return sessionPrefix + sessionID + ".json"
}

func codebaseKey(name string) string {
	return "codebases/" + name + ".json"
}

func deliverableKey(codebase, id string) string {
	return "codebases/" + codebase + "/deliverables/" + id + ".json"
}

func deliverablesPrefix(codebase string) string {
	return "codebases/" + codebase + "/deliverables/"
}

func fileKey(codebase, deliverable, path string) string {
	return codecontext.SandboxRoot(codebase, deliverable) + "/" + path
}

func codebaseFilesPrefix(codebase string) string {
	return "codebases/" + codebase + "/files/"
}

func codebaseFileKey(codebase, path string) string {
	return codebaseFilesPrefix(codebase) + path
}

func contextKey(codebase, deliverable string) string {
	key := "codebase:" + codebase
	if deliverable != "" {
		key += "/deliverable:" + deliverable
	}
	return key
}

func (h *Handler) loadSession(sessionID string) (*sessionRecord, error) {
	raw, err := h.st.GetObject(sessionKey(sessionID))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var rec sessionRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, fmt.Errorf("解析会话失败: %w", err)
	}
	if rec.SessionID == "" {
		rec.SessionID = sessionID
	}
	return &rec, nil
}

func (h *Handler) saveSession(rec *sessionRecord) error {
	now := h.now().UTC().Format(time.RFC3339)
	if rec.CreatedAt == "" {
		rec.CreatedAt = now
	}
	rec.UpdatedAt = now
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return h.st.PutObject(sessionKey(rec.SessionID), raw)
}

func (h *Handler) loadCodebase(name string) (*codebaseRecord, error) {
	raw, err := h.st.GetObject(codebaseKey(name))
	if err != nil {
		return nil, err
	}
	var cb codebaseRecord
	if err := json.Unmarshal(raw, &cb); err != nil {
		return nil, fmt.Errorf("解析代码库失败: %w", err)
	}
	return &cb, nil
}

func (h *Handler) loadDeliverable(codebase, id string) (*deliverableRecord, error) {
	raw, err := h.st.GetObject(deliverableKey(codebase, id))
	if err != nil {
		return nil, err
	}
	var d deliverableRecord
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("解析交付物失败: %w", err)
	}
	return &d, nil
}

func (h *Handler) listDeliverables(codebase string) ([]deliverableRecord, error) {
	prefix := deliverablesPrefix(codebase)
	listing, err := h.st.ListObjects(prefix, "/")
	if err != nil {
		return nil, err
	}
	out := make([]deliverableRecord, 0)
	for _, obj := range listing.Objects {
		if !strings.HasSuffix(obj.Key, ".json") {
			continue
		}
		id := strings.TrimSuffix(strings.TrimPrefix(obj.Key, prefix), ".json")
		if id == "" || strings.Contains(id, "/") || !validSlug(id) {
			continue
		}
		d, err := h.loadDeliverable(codebase, id)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return nil, err
		}
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt == out[j].CreatedAt {
			return out[i].ID < out[j].ID
		}
		return out[i].CreatedAt < out[j].CreatedAt
	})
	return out, nil
}

// snapshot 读取代码库（及可选交付物）文件，组装进入 Agent 的上下文快照。
// 未指定交付物时按 MVP 主模式同步代码库直接持有的文件（codebases/<codebase>/files/）。
func (h *Handler) snapshot(codebase, deliverable string) (*codecontext.Snapshot, error) {
	cb, err := h.loadCodebase(codebase)
	if err != nil {
		return nil, err
	}
	snap := &codecontext.Snapshot{
		Codebase:    cb.Name,
		Title:       cb.Title,
		Description: cb.Description,
		Target:      cb.Target,
	}
	if deliverable == "" {
		snap.CodebaseFiles = true
		files, omitted, err := h.readSnapshotFiles(codebaseFilesPrefix(codebase))
		if err != nil {
			return nil, err
		}
		snap.Files = files
		snap.Omitted = omitted
		return snap, nil
	}
	if strings.TrimSpace(deliverable) == "" || !validSlug(deliverable) {
		return nil, errors.New("交付物标识不合法")
	}
	d, err := h.loadDeliverable(codebase, deliverable)
	if err != nil {
		return nil, err
	}
	if d.Codebase != "" && d.Codebase != codebase {
		return nil, errors.New("交付物不属于该代码库")
	}
	snap.Deliverable = &codecontext.Deliverable{
		ID:      d.ID,
		Title:   d.Title,
		Summary: d.Summary,
		Base:    d.Base,
		Target:  d.Target,
		Status:  d.Status,
	}
	prefix := codecontext.SandboxRoot(codebase, d.ID) + "/"
	files, omitted, err := h.readSnapshotFiles(prefix)
	if err != nil {
		return nil, err
	}
	snap.Files = files
	snap.Omitted = omitted
	return snap, nil
}

func (h *Handler) readSnapshotFiles(prefix string) ([]codecontext.File, []string, error) {
	listing, err := h.st.ListObjects(prefix, "")
	if err != nil {
		return nil, nil, err
	}
	files := make([]codecontext.File, 0, len(listing.Objects))
	var omitted []string
	for _, obj := range listing.Objects {
		if strings.HasSuffix(obj.Key, "/") {
			continue
		}
		path, err := cleanRelativePath(strings.TrimPrefix(obj.Key, prefix))
		if err != nil {
			continue
		}
		raw, err := h.st.GetObject(obj.Key)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				continue
			}
			return nil, nil, err
		}
		if !utf8.Valid(raw) {
			omitted = append(omitted, path)
			continue
		}
		updatedAt := ""
		if !obj.UpdatedAt.IsZero() {
			updatedAt = obj.UpdatedAt.UTC().Format(time.RFC3339)
		}
		files = append(files, codecontext.File{
			Path:      path,
			UpdatedAt: updatedAt,
			Content:   string(raw),
		})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, omitted, nil
}

// createAgent 为会话创建新的 qtcloud-pi Agent，并清空上下文与同步状态。
func (h *Handler) createAgent(ctx context.Context, rec *sessionRecord) error {
	agentID, err := h.pi.CreateAgent(ctx)
	if err != nil {
		return err
	}
	rec.AgentID = agentID
	rec.ContextKey = ""
	rec.ContextDigest = ""
	rec.SyncKey = ""
	rec.SyncDigest = ""
	rec.SyncFiles = nil
	return nil
}

// prepareMessage 把交付物文件同步到 Agent 沙箱，并在快照变化时注入代码库资料清单。
func (h *Handler) prepareMessage(ctx context.Context, rec *sessionRecord, codebase, deliverable, message string) (string, error) {
	snap, err := h.snapshot(codebase, deliverable)
	if err != nil {
		return "", err
	}
	key := contextKey(codebase, deliverable)
	if err := h.syncFiles(ctx, rec, key, snap); err != nil {
		return "", err
	}
	digest := snap.Digest()
	if rec.ContextKey != key || rec.ContextDigest != digest {
		rec.ContextKey = key
		rec.ContextDigest = digest
		return codecontext.Compose(snap, message), nil
	}
	return message, nil
}

func (h *Handler) syncFiles(ctx context.Context, rec *sessionRecord, key string, snap *codecontext.Snapshot) error {
	desired := make(map[string]string, len(snap.Files))
	files := make([]string, 0, len(snap.Files))
	for _, file := range snap.Files {
		full := snap.FilePath(file.Path)
		desired[full] = file.Content
		files = append(files, full)
	}
	sort.Strings(files)
	digest := snap.FilesDigest()
	if rec.SyncKey == key && rec.SyncDigest == digest {
		return nil
	}
	if rec.SyncKey == key {
		for _, old := range rec.SyncFiles {
			if _, ok := desired[old]; ok {
				continue
			}
			if err := h.pi.DeleteFile(ctx, rec.AgentID, old); err != nil && !pi.IsNotFound(err) {
				return err
			}
		}
	}
	for _, full := range files {
		if err := h.pi.PutFile(ctx, rec.AgentID, full, desired[full]); err != nil {
			return err
		}
	}
	rec.SyncKey = key
	rec.SyncDigest = digest
	rec.SyncFiles = files
	return nil
}

func resetSessionAgent(rec *sessionRecord) {
	rec.AgentID = ""
	rec.ContextKey = ""
	rec.ContextDigest = ""
	rec.SyncKey = ""
	rec.SyncDigest = ""
	rec.SyncFiles = nil
}

func writePiFailure(w http.ResponseWriter, err error) {
	if pi.IsNotFound(err) {
		writeError(w, http.StatusNotFound, "not_found", "会话对应的 Agent 不存在或已过期")
		return
	}
	var piErr *pi.Error
	if errors.As(err, &piErr) {
		writeError(w, http.StatusBadGateway, "upstream_unavailable", "qtcloud-pi 调用失败: "+err.Error())
		return
	}
	writeError(w, http.StatusInternalServerError, "internal_error", "代码库操作失败: "+err.Error())
}

func (h *Handler) writeChangeFailure(w http.ResponseWriter, rec *sessionRecord, err error) {
	switch {
	case errors.Is(err, errSessionNotFound):
		writeError(w, http.StatusNotFound, "not_found", "会话不存在")
	case errors.Is(err, errAssembled):
		writeError(w, http.StatusConflict, "conflict", "已装配的交付物不可修改文件")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "代码库或交付物不存在")
	case pi.IsNotFound(err):
		if rec != nil && rec.AgentID != "" {
			resetSessionAgent(rec)
			if saveErr := h.saveSession(rec); saveErr != nil {
				writeError(w, http.StatusInternalServerError, "internal_error", "保存会话失败: "+saveErr.Error())
				return
			}
		}
		writeError(w, http.StatusNotFound, "not_found", "会话对应的 Agent 不存在或已过期")
	default:
		writePiFailure(w, err)
	}
}

func (h *Handler) sendMessage(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionId")
	if !sessionIDPattern.MatchString(sessionID) {
		writeError(w, http.StatusBadRequest, "invalid_request", "sessionId 不合法")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxMessageBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	if len(body) > maxMessageBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "请求体超过 1 MiB")
		return
	}
	var req struct {
		Message     string `json:"message"`
		Codebase    string `json:"codebase"`
		Deliverable string `json:"deliverable"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
		return
	}
	if strings.TrimSpace(req.Message) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "message 不能为空")
		return
	}
	codebase := strings.TrimSpace(req.Codebase)
	deliverable := strings.TrimSpace(req.Deliverable)
	if deliverable != "" && codebase == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "指定 deliverable 时须同时指定 codebase")
		return
	}
	if codebase != "" && !validSlug(codebase) {
		writeError(w, http.StatusBadRequest, "invalid_request", "codebase 须为代码库名称")
		return
	}
	if deliverable != "" && !validSlug(deliverable) {
		writeError(w, http.StatusBadRequest, "invalid_request", "deliverable 须为交付物标识")
		return
	}
	upstream, ok := h.beginSessionMessage(w, r, sessionID, req.Message, codebase, deliverable)
	if !ok {
		return
	}
	defer upstream.Body.Close()
	streamUpstream(w, upstream)
}

// beginSessionMessage 解析会话、组装代码库上下文并通过 qtcloud-pi 发起对话，
// 返回尚未读取的上游 SSE 响应；错误响应直接写回 w。Agent 过期时重建并重试一次。
func (h *Handler) beginSessionMessage(w http.ResponseWriter, r *http.Request, sessionID, message, codebase, deliverable string) (*http.Response, bool) {
	if codebase != "" {
		if _, err := h.loadCodebase(codebase); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusNotFound, "not_found", "代码库不存在")
				return nil, false
			}
			writeError(w, http.StatusInternalServerError, "internal_error", "读取代码库失败: "+err.Error())
			return nil, false
		}
	}
	if deliverable != "" {
		if _, err := h.loadDeliverable(codebase, deliverable); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusNotFound, "not_found", "交付物不存在")
				return nil, false
			}
			writeError(w, http.StatusInternalServerError, "internal_error", "读取交付物失败: "+err.Error())
			return nil, false
		}
	}

	rec, err := h.loadSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取会话失败: "+err.Error())
		return nil, false
	}
	if rec == nil {
		rec = &sessionRecord{SessionID: sessionID}
	}
	createdAt := rec.CreatedAt

	var upstream *http.Response
	for attempt := 0; ; attempt++ {
		if rec.AgentID == "" {
			if err := h.createAgent(r.Context(), rec); err != nil {
				if pi.IsNotFound(err) && attempt == 0 {
					continue
				}
				writePiFailure(w, err)
				return nil, false
			}
		}
		payload := message
		if codebase != "" {
			composed, prepErr := h.prepareMessage(r.Context(), rec, codebase, deliverable, message)
			if prepErr != nil {
				if pi.IsNotFound(prepErr) && attempt == 0 {
					rec = &sessionRecord{SessionID: sessionID, CreatedAt: createdAt}
					continue
				}
				if errors.Is(prepErr, store.ErrNotFound) {
					writeError(w, http.StatusNotFound, "not_found", "代码库或交付物不存在")
					return nil, false
				}
				writePiFailure(w, prepErr)
				return nil, false
			}
			payload = composed
		}
		resp, chatErr := h.pi.Chat(r.Context(), rec.AgentID, payload)
		if chatErr != nil {
			if pi.IsNotFound(chatErr) && attempt == 0 {
				rec = &sessionRecord{SessionID: sessionID, CreatedAt: createdAt}
				continue
			}
			writePiFailure(w, chatErr)
			return nil, false
		}
		upstream = resp
		break
	}

	if err := h.saveSession(rec); err != nil {
		upstream.Body.Close()
		writeError(w, http.StatusInternalServerError, "internal_error", "保存会话失败: "+err.Error())
		return nil, false
	}
	return upstream, true
}

// streamUpstream 把上游 SSE 响应逐块透传给客户端。
func streamUpstream(w http.ResponseWriter, upstream *http.Response) {
	contentType := upstream.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "text/event-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 32*1024)
	for {
		n, readErr := upstream.Body.Read(buf)
		if n > 0 {
			if _, writeErr := w.Write(buf[:n]); writeErr != nil {
				break
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if readErr != nil {
			break
		}
	}
}

func (h *Handler) deleteSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionId")
	if !sessionIDPattern.MatchString(sessionID) {
		writeError(w, http.StatusBadRequest, "invalid_request", "sessionId 不合法")
		return
	}
	rec, err := h.loadSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取会话失败: "+err.Error())
		return
	}
	if rec == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if rec.AgentID != "" {
		if err := h.pi.DeleteAgent(r.Context(), rec.AgentID); err != nil {
			writePiFailure(w, err)
			return
		}
	}
	if err := h.st.DeleteObject(sessionKey(sessionID)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "删除会话失败: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) sandboxRoot(codebase, deliverable string) string {
	if deliverable != "" {
		return codecontext.SandboxRoot(codebase, deliverable)
	}
	return codecontext.CodebaseSandboxRoot(codebase)
}

func (h *Handler) storedFileKey(codebase, deliverable, path string) string {
	if deliverable != "" {
		return fileKey(codebase, deliverable, path)
	}
	return codebaseFileKey(codebase, path)
}

// computeChanges 对比 Agent 沙箱内的文件与代码库（或交付物）当前文件，列出待确认变更。
func (h *Handler) computeChanges(ctx context.Context, rec *sessionRecord, codebase, deliverable string) ([]DeliverableChange, error) {
	if deliverable != "" {
		if _, err := h.loadDeliverable(codebase, deliverable); err != nil {
			return nil, err
		}
	} else if _, err := h.loadCodebase(codebase); err != nil {
		return nil, err
	}
	if rec == nil || rec.AgentID == "" {
		return nil, errSessionNotFound
	}
	root := h.sandboxRoot(codebase, deliverable)
	prefix := root + "/"
	files, err := h.pi.ListFiles(ctx, rec.AgentID, prefix)
	if err != nil {
		return nil, err
	}
	present := make(map[string]bool, len(files))
	changes := make([]DeliverableChange, 0)
	for _, full := range files {
		if !strings.HasPrefix(full, prefix) {
			continue
		}
		path, err := cleanRelativePath(strings.TrimPrefix(full, prefix))
		if err != nil {
			continue
		}
		present[full] = true
		content, err := h.pi.GetFile(ctx, rec.AgentID, full)
		if err != nil {
			return nil, err
		}
		existing, err := h.st.GetObject(h.storedFileKey(codebase, deliverable, path))
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				changes = append(changes, DeliverableChange{Action: "create", Path: path, Size: len(content)})
				continue
			}
			return nil, err
		}
		if string(existing) != content {
			changes = append(changes, DeliverableChange{Action: "update", Path: path, Size: len(content)})
		}
	}
	if rec.SyncKey == contextKey(codebase, deliverable) {
		for _, old := range rec.SyncFiles {
			if present[old] {
				continue
			}
			if !strings.HasPrefix(old, prefix) {
				continue
			}
			path, err := cleanRelativePath(strings.TrimPrefix(old, prefix))
			if err != nil {
				continue
			}
			if _, err := h.st.StatObject(h.storedFileKey(codebase, deliverable, path)); err != nil {
				if errors.Is(err, store.ErrNotFound) {
					continue
				}
				return nil, err
			}
			changes = append(changes, DeliverableChange{Action: "delete", Path: path})
		}
	}
	sort.Slice(changes, func(i, j int) bool {
		if changes[i].Path == changes[j].Path {
			return changes[i].Action < changes[j].Action
		}
		return changes[i].Path < changes[j].Path
	})
	return changes, nil
}

func (h *Handler) getDeliverableChanges(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionId")
	if !sessionIDPattern.MatchString(sessionID) {
		writeError(w, http.StatusBadRequest, "invalid_request", "sessionId 不合法")
		return
	}
	codebase := strings.TrimSpace(r.URL.Query().Get("codebase"))
	deliverable := strings.TrimSpace(r.URL.Query().Get("deliverable"))
	if !validSlug(codebase) {
		writeError(w, http.StatusBadRequest, "invalid_request", "codebase 须为代码库名称")
		return
	}
	if !validSlug(deliverable) {
		writeError(w, http.StatusBadRequest, "invalid_request", "deliverable 须为交付物标识")
		return
	}
	h.deliverableChangesFor(w, r, sessionID, codebase, deliverable)
}

func (h *Handler) deliverableChangesFor(w http.ResponseWriter, r *http.Request, sessionID, codebase, deliverable string) {
	rec, err := h.loadSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取会话失败: "+err.Error())
		return
	}
	changes, err := h.computeChanges(r.Context(), rec, codebase, deliverable)
	if err != nil {
		h.writeChangeFailure(w, rec, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"codebase":    codebase,
		"deliverable": deliverable,
		"changes":     changes,
	})
}

func (h *Handler) getCodebaseChanges(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionId")
	if !sessionIDPattern.MatchString(sessionID) {
		writeError(w, http.StatusBadRequest, "invalid_request", "sessionId 不合法")
		return
	}
	codebase := strings.TrimSpace(r.URL.Query().Get("codebase"))
	if !validSlug(codebase) {
		writeError(w, http.StatusBadRequest, "invalid_request", "codebase 须为代码库名称")
		return
	}
	rec, err := h.loadSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取会话失败: "+err.Error())
		return
	}
	changes, err := h.computeChanges(r.Context(), rec, codebase, "")
	if err != nil {
		h.writeChangeFailure(w, rec, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"codebase": codebase,
		"changes":  changes,
	})
}

func (h *Handler) applyCodebaseChanges(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionId")
	if !sessionIDPattern.MatchString(sessionID) {
		writeError(w, http.StatusBadRequest, "invalid_request", "sessionId 不合法")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxMessageBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	if len(body) > maxMessageBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "请求体超过 1 MiB")
		return
	}
	var req struct {
		Codebase string `json:"codebase"`
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
			return
		}
	}
	codebase := strings.TrimSpace(req.Codebase)
	if !validSlug(codebase) {
		writeError(w, http.StatusBadRequest, "invalid_request", "codebase 须为代码库名称")
		return
	}
	if _, err := h.loadCodebase(codebase); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "代码库不存在")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "读取代码库失败: "+err.Error())
		return
	}
	h.applyCodebaseChangesFor(w, r, sessionID, codebase)
}

// applyCodebaseChangesFor 把会话沙箱内的代码库变更写回 codebases/<codebase>/files/ 草稿。
// 整批先校验再写入；app.yaml 不合法或缺失时整次写回失败并回 422 invalid_manifest。
func (h *Handler) applyCodebaseChangesFor(w http.ResponseWriter, r *http.Request, sessionID, codebase string) {
	rec, err := h.loadSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取会话失败: "+err.Error())
		return
	}
	changes, err := h.computeChanges(r.Context(), rec, codebase, "")
	if err != nil {
		h.writeChangeFailure(w, rec, err)
		return
	}
	root := codecontext.CodebaseSandboxRoot(codebase)
	items := make([]preparedChange, 0, len(changes))
	for _, change := range changes {
		if change.Action == "delete" {
			if change.Path == "app.yaml" {
				writeError(w, http.StatusUnprocessableEntity, "invalid_manifest", "不能删除 app.yaml")
				return
			}
			items = append(items, preparedChange{change: change})
			continue
		}
		content, err := h.pi.GetFile(r.Context(), rec.AgentID, root+"/"+change.Path)
		if err != nil {
			h.writeChangeFailure(w, rec, err)
			return
		}
		if len(content) > maxFileBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "文件正文超过 16 MiB 上限: "+change.Path)
			return
		}
		if change.Path == "app.yaml" {
			if _, err := manifest.Parse([]byte(content)); err != nil {
				writeError(w, http.StatusUnprocessableEntity, "invalid_manifest", err.Error())
				return
			}
		}
		items = append(items, preparedChange{change: change, content: []byte(content)})
	}
	for _, item := range items {
		key := codebaseFileKey(codebase, item.change.Path)
		if item.change.Action == "delete" {
			if err := h.st.DeleteObject(key); err != nil {
				writeError(w, http.StatusInternalServerError, "internal_error", "删除文件失败: "+err.Error())
				return
			}
			continue
		}
		if err := h.st.PutObject(key, item.content); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "写入文件失败: "+err.Error())
			return
		}
	}
	h.touchCodebaseUpdatedAt(codebase)
	rec.ContextKey = ""
	rec.ContextDigest = ""
	rec.SyncKey = ""
	rec.SyncDigest = ""
	rec.SyncFiles = nil
	if err := h.saveSession(rec); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存会话失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"codebase": codebase,
		"applied":  len(items),
		"changes":  changes,
	})
}

func (h *Handler) touchCodebaseUpdatedAt(name string) {
	raw, err := h.st.GetObject(codebaseKey(name))
	if err != nil {
		return
	}
	var obj map[string]any
	if json.Unmarshal(raw, &obj) != nil {
		return
	}
	obj["updated_at"] = h.now().UTC().Format(time.RFC3339)
	if out, err := json.MarshalIndent(obj, "", "  "); err == nil {
		_ = h.st.PutObject(codebaseKey(name), out)
	}
}

type preparedChange struct {
	change  DeliverableChange
	content []byte
}

func (h *Handler) applyDeliverableChanges(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionId")
	if !sessionIDPattern.MatchString(sessionID) {
		writeError(w, http.StatusBadRequest, "invalid_request", "sessionId 不合法")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxMessageBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "读取请求体失败")
		return
	}
	var req struct {
		Codebase    string `json:"codebase"`
		Deliverable string `json:"deliverable"`
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid_request", "请求体不是合法 JSON")
			return
		}
	}
	codebase := strings.TrimSpace(req.Codebase)
	deliverable := strings.TrimSpace(req.Deliverable)
	if !validSlug(codebase) {
		writeError(w, http.StatusBadRequest, "invalid_request", "codebase 须为代码库名称")
		return
	}
	if !validSlug(deliverable) {
		writeError(w, http.StatusBadRequest, "invalid_request", "deliverable 须为交付物标识")
		return
	}
	h.applyDeliverableChangesFor(w, r, sessionID, codebase, deliverable)
}

// applyDeliverableChangesFor 把指定会话沙箱内的交付物变更写回交付物文件。
func (h *Handler) applyDeliverableChangesFor(w http.ResponseWriter, r *http.Request, sessionID, codebase, deliverable string) {
	d, err := h.loadDeliverable(codebase, deliverable)
	if err != nil {
		h.writeChangeFailure(w, nil, err)
		return
	}
	if d.Status == "assembled" {
		h.writeChangeFailure(w, nil, errAssembled)
		return
	}
	rec, err := h.loadSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "读取会话失败: "+err.Error())
		return
	}
	changes, err := h.computeChanges(r.Context(), rec, codebase, deliverable)
	if err != nil {
		h.writeChangeFailure(w, rec, err)
		return
	}
	root := codecontext.SandboxRoot(codebase, deliverable)
	items := make([]preparedChange, 0, len(changes))
	for _, change := range changes {
		if change.Action == "delete" {
			items = append(items, preparedChange{change: change})
			continue
		}
		content, err := h.pi.GetFile(r.Context(), rec.AgentID, root+"/"+change.Path)
		if err != nil {
			h.writeChangeFailure(w, rec, err)
			return
		}
		if len(content) > maxFileBytes {
			writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "文件正文超过 16 MiB 上限: "+change.Path)
			return
		}
		items = append(items, preparedChange{change: change, content: []byte(content)})
	}
	for _, item := range items {
		key := fileKey(codebase, deliverable, item.change.Path)
		if item.change.Action == "delete" {
			if err := h.st.DeleteObject(key); err != nil {
				writeError(w, http.StatusInternalServerError, "internal_error", "删除文件失败: "+err.Error())
				return
			}
			continue
		}
		if err := h.st.PutObject(key, item.content); err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "写入文件失败: "+err.Error())
			return
		}
	}
	// 变了文件，已提交的交付物退回 draft、清掉旧判定与自查结果
	if raw, err := h.st.GetObject(deliverableKey(codebase, deliverable)); err == nil {
		var obj map[string]any
		if json.Unmarshal(raw, &obj) == nil {
			if status, _ := obj["status"].(string); status == "submitted" {
				obj["status"] = "draft"
				obj["updated_at"] = h.now().UTC().Format(time.RFC3339)
				delete(obj, "check")
				_ = h.st.DeleteObject(deliverablesPrefix(codebase) + deliverable + "/verification.json")
				if out, err := json.MarshalIndent(obj, "", "  "); err == nil {
					_ = h.st.PutObject(deliverableKey(codebase, deliverable), out)
				}
			}
		}
	}
	rec.ContextKey = ""
	rec.ContextDigest = ""
	rec.SyncKey = ""
	rec.SyncDigest = ""
	rec.SyncFiles = nil
	if err := h.saveSession(rec); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "保存会话失败: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"codebase":    codebase,
		"deliverable": deliverable,
		"applied":     len(items),
		"changes":     changes,
	})
}
