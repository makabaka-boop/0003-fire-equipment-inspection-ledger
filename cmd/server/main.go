package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fire-equipment-inspection-ledger/internal/api"
	"fire-equipment-inspection-ledger/internal/audit"
	"fire-equipment-inspection-ledger/internal/config"
	"fire-equipment-inspection-ledger/internal/db"
	"fire-equipment-inspection-ledger/internal/logging"
	"fire-equipment-inspection-ledger/internal/scheduler"
	"fire-equipment-inspection-ledger/internal/service"
	"fire-equipment-inspection-ledger/internal/store"
)

func main() {
	logger := logging.New()
	cfg := config.Load()

	conn, err := db.Open(cfg.DBPath, logger)
	if err != nil {
		logger.Error("open database failed", "error", err)
		os.Exit(1)
	}
	defer conn.Close()

	// 仓储装配。
	facilityStore := store.NewFacilityStore(conn)
	inspectionStore := store.NewInspectionStore(conn)
	rectificationStore := store.NewRectificationStore(conn)
	auditStore := store.NewAuditStore(conn)
	tagStore := store.NewTagStore(conn)
	if err := tagStore.EnsureTable(); err != nil {
		logger.Error("ensure tags table failed", "error", err)
		os.Exit(1)
	}

	// 审计与业务服务装配。
	auditWriter := audit.NewWriter(conn)
	facilityService := service.NewFacilityService(facilityStore, auditWriter)
	inspectionService := service.NewInspectionService(inspectionStore, facilityStore, auditWriter)
	rectificationService := service.NewRectificationService(rectificationStore, inspectionStore, auditWriter)
	statsService := service.NewStatsService(conn)
	exportService := service.NewExportService(facilityStore, inspectionStore, rectificationStore)
	tagService := service.NewTagService(tagStore, facilityStore, auditWriter)
	reminderService := service.NewReminderService(conn)

	handler := api.NewHandler(logger, facilityService, inspectionService, rectificationService,
		statsService, auditStore, exportService, tagService, reminderService)

	router := api.Router(handler, logger, cfg.StaticDir)
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// 后台定时扫描任务。
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sched := scheduler.NewScheduler(6*time.Hour, conn, logger)
	go sched.Run(ctx)

	go func() {
		logger.Info("server starting", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// 优雅退出。
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down")
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown error", "error", err)
	}
}
