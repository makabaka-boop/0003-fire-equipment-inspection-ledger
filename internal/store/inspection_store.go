package store

import (
	"database/sql"
	"strings"
	"time"

	"fire-equipment-inspection-ledger/internal/model"
)

// InspectionStore 巡检记录仓储。
type InspectionStore struct {
	db *sql.DB
}

func NewInspectionStore(db *sql.DB) *InspectionStore {
	return &InspectionStore{db: db}
}

type InspectionFilter struct {
	FacilityID int64
	DateFrom   string
	DateTo     string
	Conclusion string
	Page       int
	PageSize   int
}

func (s *InspectionStore) Create(in model.InspectionInput, operator string, auditFn func(tx *sql.Tx) error) (*model.Inspection, error) {
	now := time.Now()
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`INSERT INTO inspections
		(facility_id,inspector,inspect_date,conclusion,finding,created_at)
		VALUES (?,?,?,?,?,?)`,
		in.FacilityID, in.Inspector, in.InspectDate, in.Conclusion, in.Finding, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()

	// 更新设施最近巡检日
	if _, err := tx.Exec(`UPDATE facilities SET last_inspect_date=?, updated_at=? WHERE id=?`,
		in.InspectDate, now, in.FacilityID); err != nil {
		return nil, err
	}

	if auditFn != nil {
		if err := auditFn(tx); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetByID(id)
}

func (s *InspectionStore) GetByID(id int64) (*model.Inspection, error) {
	row := s.db.QueryRow(`SELECT id,facility_id,inspector,inspect_date,conclusion,finding,created_at
		FROM inspections WHERE id=?`, id)
	ins := &model.Inspection{}
	err := row.Scan(&ins.ID, &ins.FacilityID, &ins.Inspector, &ins.InspectDate,
		&ins.Conclusion, &ins.Finding, &ins.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return ins, nil
}

func (s *InspectionStore) List(f InspectionFilter) (PageResult, error) {
	where := []string{"1=1"}
	args := []any{}
	if f.FacilityID > 0 {
		where = append(where, "facility_id=?")
		args = append(args, f.FacilityID)
	}
	if f.DateFrom != "" {
		where = append(where, "inspect_date>=?")
		args = append(args, f.DateFrom)
	}
	if f.DateTo != "" {
		where = append(where, "inspect_date<=?")
		args = append(args, f.DateTo)
	}
	if f.Conclusion != "" {
		where = append(where, "conclusion=?")
		args = append(args, f.Conclusion)
	}
	whereSQL := strings.Join(where, " AND ")

	var total int64
	if err := s.db.QueryRow("SELECT COUNT(*) FROM inspections WHERE "+whereSQL, args...).Scan(&total); err != nil {
		return PageResult{}, err
	}
	limit, offset := normalizePaging(f.Page, f.PageSize)
	rows, err := s.db.Query(`SELECT id,facility_id,inspector,inspect_date,conclusion,finding,created_at
		FROM inspections WHERE `+whereSQL+` ORDER BY id DESC LIMIT ? OFFSET ?`,
		append(args, limit, offset)...)
	if err != nil {
		return PageResult{}, err
	}
	defer rows.Close()

	items := []*model.Inspection{}
	for rows.Next() {
		ins := &model.Inspection{}
		if err := rows.Scan(&ins.ID, &ins.FacilityID, &ins.Inspector, &ins.InspectDate,
			&ins.Conclusion, &ins.Finding, &ins.CreatedAt); err != nil {
			return PageResult{}, err
		}
		items = append(items, ins)
	}
	return PageResult{Total: total, Items: items, Page: f.Page, PageSize: f.PageSize}, nil
}

func (s *InspectionStore) Update(id int64, in model.InspectionInput) (*model.Inspection, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE inspections SET
		facility_id=?,inspector=?,inspect_date=?,conclusion=?,finding=?
		WHERE id=?`,
		in.FacilityID, in.Inspector, in.InspectDate, in.Conclusion, in.Finding, id)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, model.ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetByID(id)
}
