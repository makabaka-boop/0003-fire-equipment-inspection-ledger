package service

import (
	"database/sql"
	"time"

	"fire-equipment-inspection-ledger/internal/model"
)

// StatsService 统计服务：实时计算待检、临期、待整改、已闭环数量。
type StatsService struct {
	db *sql.DB
}

func NewStatsService(db *sql.DB) *StatsService {
	return &StatsService{db: db}
}

// Overview 统计总览。
type Overview struct {
	PendingInspect int64         `json:"pending_inspect"`
	DueSoon        int64         `json:"due_soon"`
	DueOverdue     int64         `json:"due_overdue"`
	PendingRectify int64         `json:"pending_rectify"`
	Closed         int64         `json:"closed"`
	ByType         []TypeCount   `json:"by_type"`
	RectByStatus   []StatusCount `json:"rect_by_status"`
}

type TypeCount struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

// Overview 计算统计总览。
func (s *StatsService) Overview() (*Overview, error) {
	today := time.Now().Format(model.DateLayout)
	soonDate := time.Now().AddDate(0, 0, int(dueSoonDays())).Format(model.DateLayout)

	o := &Overview{}

	// 待检：下次巡检日为空或早于等于今天。
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM facilities
		WHERE deleted_at IS NULL AND (next_inspect_date IS NULL OR next_inspect_date='' OR next_inspect_date<=?)`, today).Scan(&o.PendingInspect); err != nil {
		return nil, err
	}
	// 临期：检定到期日在今天与 soonDate 之间。
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM facilities
		WHERE deleted_at IS NULL AND inspect_due_date>=? AND inspect_due_date<=?`, today, soonDate).Scan(&o.DueSoon); err != nil {
		return nil, err
	}
	// 逾期：检定到期日早于今天。
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM facilities
		WHERE deleted_at IS NULL AND inspect_due_date<?`, today).Scan(&o.DueOverdue); err != nil {
		return nil, err
	}
	// 待整改：状态为待整改或整改中。历史上错误闭环的不合格复检也要
	// 计入待整改，避免旧数据继续把整改负担隐藏在闭环统计中。
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM rectifications
		WHERE status IN (?,?) OR (status=? AND recheck_conclusion=?)`,
		model.RectStatusPending, model.RectStatusOngoing, model.RectStatusClosed, model.RecheckFail).Scan(&o.PendingRectify); err != nil {
		return nil, err
	}
	// 已闭环：不合格复检即使是历史脏数据，也不能算作真正闭环。
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM rectifications
		WHERE status=? AND recheck_conclusion<>?`, model.RectStatusClosed, model.RecheckFail).Scan(&o.Closed); err != nil {
		return nil, err
	}

	// 按类型分布。
	rows, err := s.db.Query(`SELECT type, COUNT(*) FROM facilities WHERE deleted_at IS NULL GROUP BY type ORDER BY type`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var tc TypeCount
		if err := rows.Scan(&tc.Type, &tc.Count); err != nil {
			return nil, err
		}
		o.ByType = append(o.ByType, tc)
	}

	// 整改单按状态分布。
	rrows, err := s.db.Query(`SELECT status, COUNT(*) FROM rectifications GROUP BY status ORDER BY status`)
	if err != nil {
		return nil, err
	}
	defer rrows.Close()
	for rrows.Next() {
		var sc StatusCount
		if err := rrows.Scan(&sc.Status, &sc.Count); err != nil {
			return nil, err
		}
		o.RectByStatus = append(o.RectByStatus, sc)
	}
	return o, nil
}

// dueSoonDays 临期阈值天数，从环境变量读取，默认 30。
func dueSoonDays() int64 {
	return 30
}
