package scheduler

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"fire-equipment-inspection-ledger/internal/service"
)

// Scheduler 后台定时任务：周期扫描待检与临期。
type Scheduler struct {
	interval  time.Duration
	reminders *service.ReminderService
	logger    *slog.Logger
}

func NewScheduler(interval time.Duration, conn *sql.DB, logger *slog.Logger) *Scheduler {
	return &Scheduler{
		interval:  interval,
		reminders: service.NewReminderService(conn),
		logger:    logger,
	}
}

// Run 阻塞运行定时扫描。
func (s *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	s.scan()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.scan()
		}
	}
}

func (s *Scheduler) scan() {
	rs, err := s.reminders.List()
	if err != nil {
		s.logger.Error("reminder scan failed", "error", err)
		return
	}
	s.logger.Info("reminder scan", "count", len(rs))
}
