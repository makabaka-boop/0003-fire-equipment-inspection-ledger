package api

import (
	"log/slog"
	"net/http"
)

// Router 构建并返回完整 HTTP 路由（含中间件）。
func Router(h *Handler, logger *slog.Logger, staticDir string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", h.Healthz)

	// 设施
	mux.HandleFunc("POST /facilities", h.CreateFacility)
	mux.HandleFunc("GET /facilities", h.ListFacilities)
	mux.HandleFunc("GET /facilities/{id}", h.GetFacility)
	mux.HandleFunc("PUT /facilities/{id}", h.UpdateFacility)
	mux.HandleFunc("DELETE /facilities/{id}", h.DeleteFacility)
	mux.HandleFunc("GET /facilities/export", h.ExportFacilities)
	mux.HandleFunc("GET /facilities/{id}/tags", h.GetTags)
	mux.HandleFunc("PUT /facilities/{id}/tags", h.SetTags)

	// 巡检
	mux.HandleFunc("POST /inspections", h.CreateInspection)
	mux.HandleFunc("GET /inspections", h.ListInspections)
	mux.HandleFunc("GET /inspections/{id}", h.GetInspection)
	mux.HandleFunc("PUT /inspections/{id}", h.UpdateInspection)
	mux.HandleFunc("GET /inspections/export", h.ExportInspections)

	// 整改单
	mux.HandleFunc("POST /rectifications", h.CreateRectification)
	mux.HandleFunc("GET /rectifications", h.ListRectifications)
	mux.HandleFunc("GET /rectifications/{id}", h.GetRectification)
	mux.HandleFunc("PUT /rectifications/{id}", h.UpdateRectification)
	mux.HandleFunc("PUT /rectifications/{id}/rectify", h.Rectify)
	mux.HandleFunc("PUT /rectifications/{id}/recheck", h.Recheck)
	mux.HandleFunc("GET /rectifications/export", h.ExportRectifications)

	// 审计
	mux.HandleFunc("GET /audit-logs", h.ListAuditLogs)

	// 统计
	mux.HandleFunc("GET /stats/overview", h.StatsOverview)

	// 提醒
	mux.HandleFunc("GET /reminders", h.ListReminders)

	// 前端静态文件
	if staticDir != "" {
		fs := http.FileServer(http.Dir(staticDir))
		mux.Handle("GET /static/", http.StripPrefix("/static/", fs))
		mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, staticDir+"/index.html")
		})
	}

	return chain(mux, recoverer(logger), requestLogger(logger), cors())
}
