package api

import (
	"log/slog"
	"net/http"
	"strconv"

	"fire-equipment-inspection-ledger/internal/model"
	"fire-equipment-inspection-ledger/internal/service"
	"fire-equipment-inspection-ledger/internal/store"
)

// Handler 聚合所有业务服务并实现 HTTP 处理器。
type Handler struct {
	logger         *slog.Logger
	facilities     *service.FacilityService
	inspections    *service.InspectionService
	rectifications *service.RectificationService
	stats          *service.StatsService
	audits         *store.AuditStore
	exports        *service.ExportService
	tags           *service.TagService
	reminders      *service.ReminderService
}

func NewHandler(
	logger *slog.Logger,
	facilities *service.FacilityService,
	inspections *service.InspectionService,
	rectifications *service.RectificationService,
	stats *service.StatsService,
	audits *store.AuditStore,
	exports *service.ExportService,
	tags *service.TagService,
	reminders *service.ReminderService,
) *Handler {
	return &Handler{
		logger:         logger,
		facilities:     facilities,
		inspections:    inspections,
		rectifications: rectifications,
		stats:          stats,
		audits:         audits,
		exports:        exports,
		tags:           tags,
		reminders:      reminders,
	}
}

func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	writeOK(w, map[string]string{"status": "ok"}, newRequestID())
}

// --- 设施 ---

func (h *Handler) CreateFacility(w http.ResponseWriter, r *http.Request) {
	var in model.FacilityInput
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	f, err := h.facilities.Create(in, operatorFrom(r))
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, f, newRequestID())
}

func (h *Handler) ListFacilities(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.FacilityFilter{
		Type:           q.Get("type"),
		Location:       q.Get("location"),
		Status:         q.Get("status"),
		InspectDueFrom: q.Get("inspect_due_from"),
		InspectDueTo:   q.Get("inspect_due_to"),
		Page:           parseInt(q.Get("page"), 1),
		PageSize:       parseInt(q.Get("page_size"), 10),
	}
	res, err := h.facilities.List(f)
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, res, newRequestID())
}

func (h *Handler) GetFacility(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	f, err := h.facilities.Get(id)
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, f, newRequestID())
}

func (h *Handler) UpdateFacility(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var in model.FacilityInput
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	f, err := h.facilities.Update(id, in, operatorFrom(r))
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, f, newRequestID())
}

func (h *Handler) DeleteFacility(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	if err := h.facilities.SoftDelete(id, operatorFrom(r)); err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, map[string]bool{"deleted": true}, newRequestID())
}

// --- 巡检 ---

func (h *Handler) CreateInspection(w http.ResponseWriter, r *http.Request) {
	var in model.InspectionInput
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	ins, err := h.inspections.Create(in, operatorFrom(r))
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, ins, newRequestID())
}

func (h *Handler) ListInspections(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.InspectionFilter{
		FacilityID: parseInt64(q.Get("facility_id"), 0),
		DateFrom:   q.Get("date_from"),
		DateTo:     q.Get("date_to"),
		Conclusion: q.Get("conclusion"),
		Page:       parseInt(q.Get("page"), 1),
		PageSize:   parseInt(q.Get("page_size"), 10),
	}
	res, err := h.inspections.List(f)
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, res, newRequestID())
}

func (h *Handler) GetInspection(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	ins, err := h.inspections.Get(id)
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, ins, newRequestID())
}

func (h *Handler) UpdateInspection(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var in model.InspectionInput
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	ins, err := h.inspections.Update(id, in, operatorFrom(r))
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, ins, newRequestID())
}

// --- 整改单 ---

func (h *Handler) CreateRectification(w http.ResponseWriter, r *http.Request) {
	var in model.RectificationInput
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	rect, err := h.rectifications.Create(in, operatorFrom(r))
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, rect, newRequestID())
}

func (h *Handler) ListRectifications(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.RectificationFilter{
		Status:     q.Get("status"),
		FacilityID: parseInt64(q.Get("facility_id"), 0),
		Page:       parseInt(q.Get("page"), 1),
		PageSize:   parseInt(q.Get("page_size"), 10),
	}
	res, err := h.rectifications.List(f)
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, res, newRequestID())
}

func (h *Handler) GetRectification(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	rect, err := h.rectifications.Get(id)
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, rect, newRequestID())
}

func (h *Handler) UpdateRectification(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var in struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	rect, err := h.rectifications.Update(id, in.Status, operatorFrom(r))
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, rect, newRequestID())
}

func (h *Handler) Rectify(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var in model.RectifyInput
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	rect, err := h.rectifications.Rectify(id, in, operatorFrom(r))
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, rect, newRequestID())
}

func (h *Handler) Recheck(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var in model.RecheckInput
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	rect, err := h.rectifications.Recheck(id, in, operatorFrom(r))
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, rect, newRequestID())
}

// --- 审计 ---

func (h *Handler) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.AuditFilter{
		ResourceType: q.Get("resource_type"),
		ResourceID:   parseInt64(q.Get("resource_id"), 0),
		Action:       q.Get("action"),
		Operator:     q.Get("operator"),
		DateFrom:     q.Get("date_from"),
		DateTo:       q.Get("date_to"),
		Page:         parseInt(q.Get("page"), 1),
		PageSize:     parseInt(q.Get("page_size"), 10),
	}
	res, err := h.audits.List(f)
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, res, newRequestID())
}

// --- 统计 ---

func (h *Handler) StatsOverview(w http.ResponseWriter, r *http.Request) {
	o, err := h.stats.Overview()
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, o, newRequestID())
}

// --- 标签 ---

func (h *Handler) SetTags(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	var in struct {
		Tags []string `json:"tags"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	if err := h.tags.SetFacilityTags(id, in.Tags, operatorFrom(r)); err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, map[string]any{"facility_id": id, "tags": in.Tags}, newRequestID())
}

func (h *Handler) GetTags(w http.ResponseWriter, r *http.Request) {
	id := pathID(r)
	tags, err := h.tags.GetFacilityTags(id)
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, map[string]any{"facility_id": id, "tags": tags}, newRequestID())
}

// --- 提醒 ---

func (h *Handler) ListReminders(w http.ResponseWriter, r *http.Request) {
	rs, err := h.reminders.List()
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	writeOK(w, map[string]any{"items": rs, "total": len(rs)}, newRequestID())
}

// --- 辅助 ---

func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

func parseInt(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func parseInt64(s string, def int64) int64 {
	if s == "" {
		return def
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return def
	}
	return n
}

// operatorFrom 从请求头读取操作人，缺省为 anonymous。
func operatorFrom(r *http.Request) string {
	op := r.Header.Get("X-Operator")
	if op == "" {
		return "anonymous"
	}
	return op
}
