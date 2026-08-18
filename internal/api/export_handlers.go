package api

import (
	"net/http"

	"fire-equipment-inspection-ledger/internal/store"
)

// ExportFacilities 导出设施台账，支持 csv / json。
func (h *Handler) ExportFacilities(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.FacilityFilter{
		Type:           q.Get("type"),
		Location:       q.Get("location"),
		Status:         q.Get("status"),
		InspectDueFrom: q.Get("inspect_due_from"),
		InspectDueTo:   q.Get("inspect_due_to"),
		Page:           1,
		PageSize:       10000,
	}
	data, contentType, err := h.exports.ExportFacilities(f, q.Get("format"))
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	w.Header().Set("Content-Type", contentType+"; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="facilities.`+ext(q.Get("format"))+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// ExportInspections 导出巡检记录。
func (h *Handler) ExportInspections(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.InspectionFilter{
		FacilityID: parseInt64(q.Get("facility_id"), 0),
		DateFrom:   q.Get("date_from"),
		DateTo:     q.Get("date_to"),
		Conclusion: q.Get("conclusion"),
		Page:       1,
		PageSize:   10000,
	}
	data, contentType, err := h.exports.ExportInspections(f, q.Get("format"))
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	w.Header().Set("Content-Type", contentType+"; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="inspections.`+ext(q.Get("format"))+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// ExportRectifications 导出整改单。
func (h *Handler) ExportRectifications(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.RectificationFilter{
		Status:     q.Get("status"),
		FacilityID: parseInt64(q.Get("facility_id"), 0),
		Page:       1,
		PageSize:   10000,
	}
	data, contentType, err := h.exports.ExportRectifications(f, q.Get("format"))
	if err != nil {
		writeErr(w, err, newRequestID())
		return
	}
	w.Header().Set("Content-Type", contentType+"; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="rectifications.`+ext(q.Get("format"))+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func ext(format string) string {
	if format == "csv" {
		return "csv"
	}
	return "json"
}
