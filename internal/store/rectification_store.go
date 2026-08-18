package store

import (
	"database/sql"
	"strings"
	"time"

	"fire-equipment-inspection-ledger/internal/model"
)

// RectificationStore 整改单仓储。
type RectificationStore struct {
	db *sql.DB
}

func NewRectificationStore(db *sql.DB) *RectificationStore {
	return &RectificationStore{db: db}
}

type RectificationFilter struct {
	Status     string
	FacilityID int64
	Page       int
	PageSize   int
}

func (s *RectificationStore) Create(in model.RectificationInput, facilityID int64, operator string, auditFn func(tx *sql.Tx) error) (*model.Rectification, error) {
	now := time.Now()
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`INSERT INTO rectifications
		(inspection_id,facility_id,issue,deadline,assignee,status,complete_date,complete_note,recheck_date,recheck_by,recheck_conclusion,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		in.InspectionID, facilityID, in.Issue, in.Deadline, in.Assignee,
		model.RectStatusPending, "", "", "", "", "", now, now)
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

func (s *RectificationStore) GetByID(id int64) (*model.Rectification, error) {
	row := s.db.QueryRow(`SELECT id,inspection_id,facility_id,issue,deadline,assignee,status,
		complete_date,complete_note,recheck_date,recheck_by,recheck_conclusion,created_at,updated_at
		FROM rectifications WHERE id=?`, id)
	return scanRect(row)
}

func (s *RectificationStore) GetByInspectionID(inspectionID int64) (*model.Rectification, error) {
	row := s.db.QueryRow(`SELECT id,inspection_id,facility_id,issue,deadline,assignee,status,
		complete_date,complete_note,recheck_date,recheck_by,recheck_conclusion,created_at,updated_at
		FROM rectifications WHERE inspection_id=?`, inspectionID)
	r, err := scanRect(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	return r, err
}

func (s *RectificationStore) List(f RectificationFilter) (PageResult, error) {
	where := []string{"1=1"}
	args := []any{}
	if f.Status != "" {
		where = append(where, "status=?")
		args = append(args, f.Status)
	}
	if f.FacilityID > 0 {
		where = append(where, "facility_id=?")
		args = append(args, f.FacilityID)
	}
	whereSQL := strings.Join(where, " AND ")

	var total int64
	if err := s.db.QueryRow("SELECT COUNT(*) FROM rectifications WHERE "+whereSQL, args...).Scan(&total); err != nil {
		return PageResult{}, err
	}
	limit, offset := normalizePaging(f.Page, f.PageSize)
	rows, err := s.db.Query(`SELECT id,inspection_id,facility_id,issue,deadline,assignee,status,
		complete_date,complete_note,recheck_date,recheck_by,recheck_conclusion,created_at,updated_at
		FROM rectifications WHERE `+whereSQL+` ORDER BY id DESC LIMIT ? OFFSET ?`,
		append(args, limit, offset)...)
	if err != nil {
		return PageResult{}, err
	}
	defer rows.Close()

	items := []*model.Rectification{}
	for rows.Next() {
		r, err := scanRectRows(rows)
		if err != nil {
			return PageResult{}, err
		}
		items = append(items, r)
	}
	return PageResult{Total: total, Items: items, Page: f.Page, PageSize: f.PageSize}, nil
}

func (s *RectificationStore) UpdateStatus(id int64, status string) (*model.Rectification, error) {
	return s.UpdateWithAudit(id, status, "", nil)
}

// UpdateWithAudit 更新整改单状态，可在事务中追加审计日志。
func (s *RectificationStore) UpdateWithAudit(id int64, status string, operator string, auditFn func(tx *sql.Tx) error) (*model.Rectification, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE rectifications SET status=?, updated_at=? WHERE id=?`, status, time.Now(), id)
	if err != nil {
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

// Rectify 整改完成上报，状态：待整改/整改中 -> 待复检。
func (s *RectificationStore) Rectify(id int64, in model.RectifyInput, operator string, auditFn func(tx *sql.Tx) error) (*model.Rectification, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE rectifications SET
		status=?, complete_date=?, complete_note=?, updated_at=?
		WHERE id=? AND status IN (?,?)`,
		model.RectStatusRechecking, in.CompleteDate, in.CompleteNote, time.Now(), id,
		model.RectStatusPending, model.RectStatusOngoing)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, model.ErrState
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

// Recheck 复检：待复检 -> 已闭环（合格）或回退待整改（不合格）。
func (s *RectificationStore) Recheck(id int64, in model.RecheckInput, operator string, auditFn func(tx *sql.Tx) error) (*model.Rectification, error) {
	newStatus := model.RectStatusClosed
	if in.RecheckConclusion == model.RecheckFail {
		newStatus = model.RectStatusPending
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`UPDATE rectifications SET
		status=?, recheck_date=?, recheck_by=?, recheck_conclusion=?, updated_at=?
		WHERE id=? AND status=?`,
		newStatus, in.RecheckDate, in.RecheckBy, in.RecheckConclusion, time.Now(), id, model.RectStatusRechecking)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, model.ErrState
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

func scanRect(row *sql.Row) (*model.Rectification, error) {
	r := &model.Rectification{}
	err := row.Scan(&r.ID, &r.InspectionID, &r.FacilityID, &r.Issue, &r.Deadline,
		&r.Assignee, &r.Status, &r.CompleteDate, &r.CompleteNote, &r.RecheckDate,
		&r.RecheckBy, &r.RecheckConclusion, &r.CreatedAt, &r.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return r, nil
}

func scanRectRows(rows *sql.Rows) (*model.Rectification, error) {
	r := &model.Rectification{}
	err := rows.Scan(&r.ID, &r.InspectionID, &r.FacilityID, &r.Issue, &r.Deadline,
		&r.Assignee, &r.Status, &r.CompleteDate, &r.CompleteNote, &r.RecheckDate,
		&r.RecheckBy, &r.RecheckConclusion, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return r, nil
}
