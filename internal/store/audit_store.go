package store

import (
	"database/sql"
	"strings"

	"fire-equipment-inspection-ledger/internal/model"
)

// AuditStore 审计日志查询仓储。
type AuditStore struct {
	db *sql.DB
}

func NewAuditStore(db *sql.DB) *AuditStore {
	return &AuditStore{db: db}
}

type AuditFilter struct {
	ResourceType string
	ResourceID   int64
	Action       string
	Operator     string
	DateFrom     string
	DateTo       string
	Page         int
	PageSize     int
}

func (s *AuditStore) List(f AuditFilter) (PageResult, error) {
	where := []string{"1=1"}
	args := []any{}
	if f.ResourceType != "" {
		where = append(where, "resource_type=?")
		args = append(args, f.ResourceType)
	}
	if f.ResourceID > 0 {
		where = append(where, "resource_id=?")
		args = append(args, f.ResourceID)
	}
	if f.Action != "" {
		where = append(where, "action=?")
		args = append(args, f.Action)
	}
	if f.Operator != "" {
		where = append(where, "operator=?")
		args = append(args, f.Operator)
	}
	if f.DateFrom != "" {
		where = append(where, "date(created_at)>=?")
		args = append(args, f.DateFrom)
	}
	if f.DateTo != "" {
		where = append(where, "date(created_at)<=?")
		args = append(args, f.DateTo)
	}
	whereSQL := strings.Join(where, " AND ")

	var total int64
	if err := s.db.QueryRow("SELECT COUNT(*) FROM audit_logs WHERE "+whereSQL, args...).Scan(&total); err != nil {
		return PageResult{}, err
	}
	limit, offset := normalizePaging(f.Page, f.PageSize)
	rows, err := s.db.Query(`SELECT id,resource_type,resource_id,action,operator,reason,snapshot,created_at
		FROM audit_logs WHERE `+whereSQL+` ORDER BY id DESC LIMIT ? OFFSET ?`,
		append(args, limit, offset)...)
	if err != nil {
		return PageResult{}, err
	}
	defer rows.Close()

	items := []*model.AuditLog{}
	for rows.Next() {
		a := &model.AuditLog{}
		if err := rows.Scan(&a.ID, &a.ResourceType, &a.ResourceID, &a.Action, &a.Operator,
			&a.Reason, &a.Snapshot, &a.CreatedAt); err != nil {
			return PageResult{}, err
		}
		items = append(items, a)
	}
	return PageResult{Total: total, Items: items, Page: f.Page, PageSize: f.PageSize}, nil
}
