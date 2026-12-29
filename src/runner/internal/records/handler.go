// Package records 提供应用 manifest 的 schema 接口与记录 CRUD API。
//
// 路由：
//
//	GET   /api/{app}/schema                         返回 manifest（结构声明）
//	GET   /api/{app}/records/{entity}               查询记录（limit/offset/字段精确过滤）
//	POST  /api/{app}/records/{entity}               创建记录
//	GET   /api/{app}/records/{entity}/{id}          读取单条记录
//	PATCH /api/{app}/records/{entity}/{id}          部分更新记录
//	DELETE /api/{app}/records/{entity}/{id}         删除记录（204）
//
// 记录按应用隔离，存储布局 applications/<app>/records/<entity>/<id>.json；
// 草稿预览与发布快照读写同一份记录。manifest 默认读取当前发布快照，没有发布时回退草稿，
// 也可用查询参数 source=draft|published 指定。
package records

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/quanttide/qtcloud-code-runner/internal/contentsource"
	"github.com/quanttide/qtcloud-code-runner/internal/manifest"
	"github.com/quanttide/qtcloud-code-runner/internal/store"
)

const (
	maxManifestBytes = 1 << 20
	maxBodyBytes     = 1 << 20
	defaultLimit     = 50
	maxLimit         = 200
)

var (
	appSlugPattern    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	entitySlugPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	recordIDPattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	reservedKeys      = map[string]bool{"id": true, "created_at": true, "updated_at": true}
)

type detail struct {
	Path    string `json:"path,omitempty"`
	Message string `json:"message"`
}

type apiError struct {
	status  int
	code    string
	message string
	details []detail
}

// Handler 是 schema 与记录 API 的处理器。
type Handler struct {
	source contentsource.Source
	store  store.RecordStore
	now    func() time.Time
}

// NewHandler 构造处理器。
func NewHandler(source contentsource.Source, st store.RecordStore) *Handler {
	return &Handler{source: source, store: st, now: time.Now}
}

// Register 挂载 schema 与记录路由。
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/{app}/schema", h.schema)
	mux.HandleFunc("GET /api/{app}/records/{entity}", h.listRecords)
	mux.HandleFunc("POST /api/{app}/records/{entity}", h.createRecord)
	mux.HandleFunc("GET /api/{app}/records/{entity}/{id}", h.getRecord)
	mux.HandleFunc("PATCH /api/{app}/records/{entity}/{id}", h.patchRecord)
	mux.HandleFunc("DELETE /api/{app}/records/{entity}/{id}", h.deleteRecord)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAPIError(w http.ResponseWriter, err *apiError) {
	body := map[string]any{"code": err.code, "message": err.message}
	if len(err.details) > 0 {
		body["details"] = err.details
	}
	writeJSON(w, err.status, map[string]any{"error": body})
}

func sourceFromRequest(r *http.Request) (string, *apiError) {
	raw := strings.TrimSpace(r.URL.Query().Get("source"))
	switch raw {
	case "":
		return "", nil
	case contentsource.SourceDraft, contentsource.SourcePublished:
		return raw, nil
	default:
		return "", &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "source 只支持 draft / published"}
	}
}

// loadManifest 读取 app.yaml 并校验；未指定 source 时优先当前发布快照，没有再回退草稿。
func (h *Handler) loadManifest(ctx context.Context, app, requested string) (*manifest.Manifest, *apiError) {
	candidates := []string{requested}
	if requested == "" {
		candidates = []string{contentsource.SourcePublished, contentsource.SourceDraft}
	}
	var missing bool
	for _, from := range candidates {
		rc, _, err := h.source.Open(ctx, app, from, "app.yaml")
		if err != nil {
			if errors.Is(err, contentsource.ErrNotFound) {
				missing = true
				continue
			}
			return nil, &apiError{status: http.StatusBadGateway, code: "upstream_unavailable", message: "读取 manifest 失败: " + err.Error()}
		}
		data, readErr := io.ReadAll(io.LimitReader(rc, maxManifestBytes+1))
		_ = rc.Close()
		if readErr != nil {
			return nil, &apiError{status: http.StatusBadGateway, code: "upstream_unavailable", message: "读取 manifest 失败: " + readErr.Error()}
		}
		if len(data) > maxManifestBytes {
			return nil, &apiError{status: http.StatusUnprocessableEntity, code: "invalid_manifest", message: "app.yaml 超过 1 MiB",
				details: []detail{{Message: "app.yaml 超过 1 MiB"}}}
		}
		m, issues := manifest.Parse(data)
		if len(issues) > 0 {
			details := make([]detail, 0, len(issues))
			for _, issue := range issues {
				details = append(details, detail{Path: issue.Path, Message: issue.Message})
			}
			return nil, &apiError{status: http.StatusUnprocessableEntity, code: "invalid_manifest", message: "app.yaml 不合法", details: details}
		}
		return m, nil
	}
	if missing && requested == contentsource.SourcePublished {
		return nil, &apiError{status: http.StatusNotFound, code: "not_found", message: "发布快照不存在或缺少 app.yaml"}
	}
	return nil, &apiError{status: http.StatusUnprocessableEntity, code: "invalid_manifest", message: "app.yaml 不存在",
		details: []detail{{Message: "app.yaml 不存在"}}}
}

func (h *Handler) schema(w http.ResponseWriter, r *http.Request) {
	app := r.PathValue("app")
	if !appSlugPattern.MatchString(app) {
		writeAPIError(w, &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "应用名称不合法"})
		return
	}
	source, apiErr := sourceFromRequest(r)
	if apiErr != nil {
		writeAPIError(w, apiErr)
		return
	}
	m, apiErr := h.loadManifest(r.Context(), app, source)
	if apiErr != nil {
		writeAPIError(w, apiErr)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (h *Handler) resolveRecordTarget(w http.ResponseWriter, r *http.Request) (string, string, manifest.Entity, bool) {
	app := r.PathValue("app")
	if !appSlugPattern.MatchString(app) {
		writeAPIError(w, &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "应用名称不合法"})
		return "", "", manifest.Entity{}, false
	}
	entitySlug := r.PathValue("entity")
	if !entitySlugPattern.MatchString(entitySlug) {
		writeAPIError(w, &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "实体名称不合法"})
		return "", "", manifest.Entity{}, false
	}
	source, apiErr := sourceFromRequest(r)
	if apiErr != nil {
		writeAPIError(w, apiErr)
		return "", "", manifest.Entity{}, false
	}
	m, apiErr := h.loadManifest(r.Context(), app, source)
	if apiErr != nil {
		writeAPIError(w, apiErr)
		return "", "", manifest.Entity{}, false
	}
	entity, ok := m.Entities[entitySlug]
	if !ok {
		writeAPIError(w, &apiError{status: http.StatusNotFound, code: "not_found", message: "实体不存在"})
		return "", "", manifest.Entity{}, false
	}
	return app, entitySlug, entity, true
}

func decodeObject(r *http.Request) (map[string]any, *apiError) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes+1))
	if err != nil {
		return nil, &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "读取请求体失败"}
	}
	if len(body) > maxBodyBytes {
		return nil, &apiError{status: http.StatusRequestEntityTooLarge, code: "payload_too_large", message: "请求体超过 1 MiB"}
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "请求体不能为空"}
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		return nil, &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "请求体不是合法 JSON"}
	}
	obj, ok := raw.(map[string]any)
	if !ok {
		return nil, &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "请求体须为 JSON 对象"}
	}
	return obj, nil
}

func validateValue(field manifest.Field, v any) (any, string) {
	switch field.Type {
	case "string", "text":
		s, ok := v.(string)
		if !ok {
			return nil, "类型不符：应为字符串"
		}
		return s, ""
	case "number":
		switch n := v.(type) {
		case json.Number:
			if _, err := n.Float64(); err != nil {
				return nil, "类型不符：应为数字"
			}
			return n, ""
		case float64:
			return n, ""
		default:
			return nil, "类型不符：应为数字"
		}
	case "boolean":
		b, ok := v.(bool)
		if !ok {
			return nil, "类型不符：应为布尔值"
		}
		return b, ""
	case "date":
		s, ok := v.(string)
		if !ok {
			return nil, "类型不符：应为日期字符串 YYYY-MM-DD"
		}
		if _, err := time.Parse("2006-01-02", s); err != nil {
			return nil, "日期格式应为 YYYY-MM-DD"
		}
		return s, ""
	case "datetime":
		s, ok := v.(string)
		if !ok {
			return nil, "类型不符：应为时间字符串"
		}
		if _, err := time.Parse(time.RFC3339, s); err != nil {
			return nil, "时间格式应为 RFC3339"
		}
		return s, ""
	case "reference":
		s, ok := v.(string)
		if !ok {
			return nil, "类型不符：应为引用 ID 字符串"
		}
		if strings.TrimSpace(s) == "" {
			return nil, "引用不能为空"
		}
		return s, ""
	default:
		return nil, "不支持的字段类型: " + field.Type
	}
}

func requiredBlank(field manifest.Field, value any) bool {
	if !field.Required {
		return false
	}
	switch field.Type {
	case "string", "text":
		s, ok := value.(string)
		return ok && strings.TrimSpace(s) == ""
	default:
		return false
	}
}

func sortedFieldNames(fields map[string]manifest.Field) []string {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// validateRecordFields 校验创建/更新字段并返回可落盘的字段集合。
func (h *Handler) validateRecordFields(ctx context.Context, app string, entity manifest.Entity, input, existing map[string]any, partial bool) (map[string]any, *apiError) {
	var details []detail
	add := func(path, message string) {
		details = append(details, detail{Path: path, Message: message})
	}
	provided := make(map[string]any, len(input))
	for key, value := range input {
		if reservedKeys[key] {
			continue
		}
		provided[key] = value
	}
	for _, name := range sortedKeys(provided) {
		if _, ok := entity.Fields[name]; !ok {
			add(name, "未知字段")
		}
	}

	result := make(map[string]any)
	if partial {
		for key, value := range existing {
			if reservedKeys[key] {
				continue
			}
			if _, ok := entity.Fields[key]; ok {
				result[key] = value
			}
		}
		for _, name := range sortedKeys(provided) {
			field, ok := entity.Fields[name]
			if !ok {
				continue
			}
			value := provided[name]
			if value == nil {
				add(name, "不能为 null")
				continue
			}
			normalized, msg := validateValue(field, value)
			if msg != "" {
				add(name, msg)
				continue
			}
			if requiredBlank(field, normalized) {
				add(name, "必填缺失")
				continue
			}
			result[name] = normalized
		}
	} else {
		for _, name := range sortedFieldNames(entity.Fields) {
			field := entity.Fields[name]
			value, present := provided[name]
			if !present {
				if field.Required {
					add(name, "必填缺失")
				}
				continue
			}
			if value == nil {
				if field.Required {
					add(name, "必填缺失")
				} else {
					add(name, "不能为 null")
				}
				continue
			}
			normalized, msg := validateValue(field, value)
			if msg != "" {
				add(name, msg)
				continue
			}
			if requiredBlank(field, normalized) {
				add(name, "必填缺失")
				continue
			}
			result[name] = normalized
		}
	}
	if len(details) > 0 {
		sort.SliceStable(details, func(i, j int) bool { return details[i].Path < details[j].Path })
		return nil, &apiError{status: http.StatusBadRequest, code: "invalid_record", message: "记录字段校验失败", details: details}
	}

	var refDetails []detail
	for _, name := range sortedKeys(provided) {
		field, ok := entity.Fields[name]
		if !ok || field.Type != "reference" {
			continue
		}
		value, ok := result[name]
		if !ok {
			continue
		}
		targetID, ok := value.(string)
		if !ok || targetID == "" {
			continue
		}
		if _, err := h.store.GetRecord(app, field.Target, targetID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				refDetails = append(refDetails, detail{Path: name, Message: fmt.Sprintf("引用目标不存在：%s/%s", field.Target, targetID)})
				continue
			}
			return nil, &apiError{status: http.StatusInternalServerError, code: "internal_error", message: "校验引用失败: " + err.Error()}
		}
	}
	if len(refDetails) > 0 {
		sort.SliceStable(refDetails, func(i, j int) bool { return refDetails[i].Path < refDetails[j].Path })
		return nil, &apiError{status: http.StatusBadRequest, code: "invalid_record", message: "记录字段校验失败", details: refDetails}
	}
	return result, nil
}

func newRecordID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("rec-%d", time.Now().UnixNano())
	}
	return "rec-" + hex.EncodeToString(b[:])
}

func recordIDFromPath(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("id")
	if !recordIDPattern.MatchString(id) {
		writeAPIError(w, &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "记录 ID 不合法"})
		return "", false
	}
	return id, true
}

func (h *Handler) createRecord(w http.ResponseWriter, r *http.Request) {
	app, entitySlug, entity, ok := h.resolveRecordTarget(w, r)
	if !ok {
		return
	}
	input, apiErr := decodeObject(r)
	if apiErr != nil {
		writeAPIError(w, apiErr)
		return
	}
	fields, apiErr := h.validateRecordFields(r.Context(), app, entity, input, nil, false)
	if apiErr != nil {
		writeAPIError(w, apiErr)
		return
	}
	now := h.now().UTC().Format(time.RFC3339)
	id := newRecordID()
	rec := store.Record{"id": id, "created_at": now, "updated_at": now}
	for key, value := range fields {
		rec[key] = value
	}
	if err := h.store.PutRecord(app, entitySlug, id, rec); err != nil {
		writeAPIError(w, &apiError{status: http.StatusInternalServerError, code: "internal_error", message: "保存记录失败: " + err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}

func (h *Handler) getRecord(w http.ResponseWriter, r *http.Request) {
	app, entitySlug, _, ok := h.resolveRecordTarget(w, r)
	if !ok {
		return
	}
	id, ok := recordIDFromPath(w, r)
	if !ok {
		return
	}
	rec, err := h.store.GetRecord(app, entitySlug, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeAPIError(w, &apiError{status: http.StatusNotFound, code: "not_found", message: "记录不存在"})
			return
		}
		writeAPIError(w, &apiError{status: http.StatusInternalServerError, code: "internal_error", message: "读取记录失败: " + err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (h *Handler) patchRecord(w http.ResponseWriter, r *http.Request) {
	app, entitySlug, entity, ok := h.resolveRecordTarget(w, r)
	if !ok {
		return
	}
	id, ok := recordIDFromPath(w, r)
	if !ok {
		return
	}
	existing, err := h.store.GetRecord(app, entitySlug, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeAPIError(w, &apiError{status: http.StatusNotFound, code: "not_found", message: "记录不存在"})
			return
		}
		writeAPIError(w, &apiError{status: http.StatusInternalServerError, code: "internal_error", message: "读取记录失败: " + err.Error()})
		return
	}
	input, apiErr := decodeObject(r)
	if apiErr != nil {
		writeAPIError(w, apiErr)
		return
	}
	fields, apiErr := h.validateRecordFields(r.Context(), app, entity, input, existing, true)
	if apiErr != nil {
		writeAPIError(w, apiErr)
		return
	}
	now := h.now().UTC().Format(time.RFC3339)
	rec := store.Record{"id": id, "created_at": existing["created_at"], "updated_at": now}
	if rec["created_at"] == nil {
		rec["created_at"] = now
	}
	for key, value := range fields {
		rec[key] = value
	}
	if err := h.store.PutRecord(app, entitySlug, id, rec); err != nil {
		writeAPIError(w, &apiError{status: http.StatusInternalServerError, code: "internal_error", message: "保存记录失败: " + err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (h *Handler) deleteRecord(w http.ResponseWriter, r *http.Request) {
	app, entitySlug, _, ok := h.resolveRecordTarget(w, r)
	if !ok {
		return
	}
	id, ok := recordIDFromPath(w, r)
	if !ok {
		return
	}
	if err := h.store.DeleteRecord(app, entitySlug, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeAPIError(w, &apiError{status: http.StatusNotFound, code: "not_found", message: "记录不存在"})
			return
		}
		writeAPIError(w, &apiError{status: http.StatusInternalServerError, code: "internal_error", message: "删除记录失败: " + err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listRecords(w http.ResponseWriter, r *http.Request) {
	app, entitySlug, entity, ok := h.resolveRecordTarget(w, r)
	if !ok {
		return
	}
	limit, offset, filters, apiErr := parseListQuery(r, entity)
	if apiErr != nil {
		writeAPIError(w, apiErr)
		return
	}
	records, err := h.store.ListRecords(app, entitySlug)
	if err != nil {
		writeAPIError(w, &apiError{status: http.StatusInternalServerError, code: "internal_error", message: "列出记录失败: " + err.Error()})
		return
	}
	sort.SliceStable(records, func(i, j int) bool { return recordLess(records[i], records[j]) })
	filtered := make([]store.Record, 0, len(records))
	for _, rec := range records {
		if matchesFilters(rec, entity, filters) {
			filtered = append(filtered, rec)
		}
	}
	total := len(filtered)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	page := filtered[offset:end]
	if page == nil {
		page = []store.Record{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": page, "total": total})
}

func parseListQuery(r *http.Request, entity manifest.Entity) (int, int, map[string]string, *apiError) {
	query := r.URL.Query()
	limit := defaultLimit
	if raw := query.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return 0, 0, nil, &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "limit 须为正整数"}
		}
		if n > maxLimit {
			n = maxLimit
		}
		limit = n
	}
	offset := 0
	if raw := query.Get("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return 0, 0, nil, &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "offset 须为非负整数"}
		}
		offset = n
	}
	filters := make(map[string]string)
	for key, values := range query {
		if key == "limit" || key == "offset" || key == "source" {
			continue
		}
		if _, ok := entity.Fields[key]; !ok {
			return 0, 0, nil, &apiError{status: http.StatusBadRequest, code: "invalid_request", message: "未知过滤字段: " + key}
		}
		if len(values) > 0 {
			filters[key] = values[0]
		}
	}
	return limit, offset, filters, nil
}

func recordLess(a, b store.Record) bool {
	aTime, _ := a["created_at"].(string)
	bTime, _ := b["created_at"].(string)
	if aTime != bTime {
		return aTime < bTime
	}
	aID, _ := a["id"].(string)
	bID, _ := b["id"].(string)
	return aID < bID
}

func matchesFilters(rec store.Record, entity manifest.Entity, filters map[string]string) bool {
	for name, want := range filters {
		field := entity.Fields[name]
		stored, ok := rec[name]
		if !ok {
			return false
		}
		switch field.Type {
		case "number":
			got, ok := toFloat(stored)
			if !ok {
				return false
			}
			expected, err := strconv.ParseFloat(want, 64)
			if err != nil || got != expected {
				return false
			}
		case "boolean":
			got, ok := stored.(bool)
			if !ok {
				return false
			}
			var expected bool
			switch strings.ToLower(want) {
			case "true":
				expected = true
			case "false":
				expected = false
			default:
				return false
			}
			if got != expected {
				return false
			}
		default:
			got, ok := stored.(string)
			if !ok || got != want {
				return false
			}
		}
	}
	return true
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}
