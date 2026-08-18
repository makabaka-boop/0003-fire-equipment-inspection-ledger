package store

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"fire-equipment-inspection-ledger/internal/model"
)

// FacilityStore 设施仓储，纯 SQL，不含业务规则。
type FacilityStore struct {
	db *sql.DB
}

func NewFacilityStore(db *sql.DB) *FacilityStore {
	return &FacilityStore{db: db}
}

type FacilityFilter struct {
	Type           string
	Location       string
	Status         string
	InspectDueFrom string
	InspectDueTo   string
	Page           int
	PageSize       int
}

type PageResult struct {
	Total    int64 `json:"total"`
	Items    any   `json:"items"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

func (s *FacilityStore) Create(in model.FacilityInput, operator string, auditFn func(tx *sql.Tx) error) (*model.Facility, error) {
	now := time.Now()
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`INSERT INTO facilities
		(code,type,location,status,install_date,inspect_due_date,last_inspect_date,next_inspect_date,note,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		in.Code, in.Type, in.Location, in.Status, in.InstallDate, in.InspectDueDate,
		in.LastInspectDate, in.NextInspectDate, in.Note, now, now)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, model.ErrConflict
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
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

func (s *FacilityStore) GetByID(id int64) (*model.Facility, error) {
	row := s.db.QueryRow(`SELECT id,code,type,location,status,install_date,inspect_due_date,
		last_inspect_date,next_inspect_date,note,created_at,updated_at,deleted_at
		FROM facilities WHERE id=?`, id)
	return scanFacility(row)
}

func (s *FacilityStore) GetByCode(code string) (*model.Facility, error) {
	row := s.db.QueryRow(`SELECT id,code,type,location,status,install_date,inspect_due_date,
		last_inspect_date,next_inspect_date,note,created_at,updated_at,deleted_at
		FROM facilities WHERE code=? AND deleted_at IS NULL`, code)
	f, err := scanFacility(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return f, err
}

func (s *FacilityStore) List(f FacilityFilter) (PageResult, error) {
	where := []string{"deleted_at IS NULL"}
	args := []any{}
	if f.Type != "" {
		where = append(where, "type=?")
		args = append(args, f.Type)
	}
	if f.Location != "" {
		where = append(where, "location=?")
		args = append(args, f.Location)
	}
	if f.Status != "" {
		where = append(where, "status=?")
		args = append(args, f.Status)
	}
	if f.InspectDueFrom != "" {
		where = append(where, "inspect_due_date>=?")
		args = append(args, f.InspectDueFrom)
	}
	if f.InspectDueTo != "" {
		where = append(where, "inspect_due_date<=?")
		args = append(args, f.InspectDueTo)
	}
	whereSQL := strings.Join(where, " AND ")

	var total int64
	if err := s.db.QueryRow("SELECT COUNT(*) FROM facilities WHERE "+whereSQL, args...).Scan(&total); err != nil {
		return PageResult{}, err
	}
	limit, offset := normalizePaging(f.Page, f.PageSize)
	rows, err := s.db.Query(`SELECT id,code,type,location,status,install_date,inspect_due_date,
		last_inspect_date,next_inspect_date,note,created_at,updated_at,deleted_at
		FROM facilities WHERE `+whereSQL+` ORDER BY id DESC LIMIT ? OFFSET ?`,
		append(args, limit, offset)...)
	if err != nil {
		return PageResult{}, err
	}
	defer rows.Close()

	items := []*model.Facility{}
	for rows.Next() {
		f, err := scanFacilityRow(rows)
		if err != nil {
			return PageResult{}, err
		}
		items = append(items, f)
	}
	return PageResult{Total: total, Items: items, Page: f.Page, PageSize: f.PageSize}, nil
}

func (s *FacilityStore) Update(id int64, in model.FacilityInput, operator string, auditFn func(tx *sql.Tx) error) (*model.Facility, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	now := time.Now()
	res, err := tx.Exec(`UPDATE facilities SET
		code=?,type=?,location=?,status=?,install_date=?,inspect_due_date=?,
		last_inspect_date=?,next_inspect_date=?,note=?,updated_at=?
		WHERE id=? AND deleted_at IS NULL`,
		in.Code, in.Type, in.Location, in.Status, in.InstallDate, in.InspectDueDate,
		in.LastInspectDate, in.NextInspectDate, in.Note, now, id)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, model.ErrConflict
		}
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, model.ErrNotFound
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

func (s *FacilityStore) SoftDelete(id int64, operator string, auditFn func(tx *sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now()
	res, err := tx.Exec(`UPDATE facilities SET deleted_at=?, updated_at=? WHERE id=? AND deleted_at IS NULL`, now, now, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	if auditFn != nil {
		if err := auditFn(tx); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func scanFacility(row *sql.Row) (*model.Facility, error) {
	f := &model.Facility{}
	var deletedAt sql.NullTime
	err := row.Scan(&f.ID, &f.Code, &f.Type, &f.Location, &f.Status, &f.InstallDate,
		&f.InspectDueDate, &f.LastInspectDate, &f.NextInspectDate, &f.Note,
		&f.CreatedAt, &f.UpdatedAt, &deletedAt)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if deletedAt.Valid {
		f.DeletedAt = &deletedAt.Time
	}
	return f, nil
}

func scanFacilityRow(rows *sql.Rows) (*model.Facility, error) {
	f := &model.Facility{}
	var deletedAt sql.NullTime
	err := rows.Scan(&f.ID, &f.Code, &f.Type, &f.Location, &f.Status, &f.InstallDate,
		&f.InspectDueDate, &f.LastInspectDate, &f.NextInspectDate, &f.Note,
		&f.CreatedAt, &f.UpdatedAt, &deletedAt)
	if err != nil {
		return nil, err
	}
	if deletedAt.Valid {
		f.DeletedAt = &deletedAt.Time
	}
	return f, nil
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "UNIQUE constraint failed") || strings.Contains(s, "constraint failed")
}

func normalizePaging(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return pageSize, (page - 1) * pageSize
}

var _ = fmt.Sprintf
