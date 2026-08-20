package service

import (
	"database/sql"
	"errors"

	"fire-equipment-inspection-ledger/internal/audit"
	"fire-equipment-inspection-ledger/internal/model"
	"fire-equipment-inspection-ledger/internal/store"
)

// RectificationService 整改单业务服务：来源巡检校验、状态流转、复检规则与审计。
type RectificationService struct {
	store       *store.RectificationStore
	inspections *store.InspectionStore
	audit       *audit.Writer
	recheck     *RecheckService
}

func NewRectificationService(s *store.RectificationStore, i *store.InspectionStore, a *audit.Writer) *RectificationService {
	return &RectificationService{store: s, inspections: i, audit: a, recheck: NewRecheckService(s, a)}
}

// Create 由异常巡检创建整改单：巡检必须存在且结论为异常。
func (svc *RectificationService) Create(in model.RectificationInput, operator string) (*model.Rectification, error) {
	if err := in.Validate(); err != nil {
		return nil, wrapValidation(err)
	}
	ins, err := svc.inspections.GetByID(in.InspectionID)
	if err != nil {
		return nil, err
	}
	if ins.Conclusion != model.ConclusionIssue {
		return nil, model.ErrState
	}
	return svc.store.Create(in, ins.FacilityID, operator, func(tx *sql.Tx) error {
		return audit.RecordInTx(tx, "rectification", 0, "create", operator, "异常巡检创建整改单", map[string]any{
			"inspection_id": in.InspectionID,
			"facility_id":   ins.FacilityID,
			"issue":         in.Issue,
			"deadline":      in.Deadline,
		})
	})
}

// List 分页检索整改单。
func (svc *RectificationService) List(f store.RectificationFilter) (store.PageResult, error) {
	return svc.store.List(f)
}

// Get 查询单个整改单。
func (svc *RectificationService) Get(id int64) (*model.Rectification, error) {
	return svc.store.GetByID(id)
}

// Update 更新整改单基础字段与状态流转（待整改→整改中）。
func (svc *RectificationService) Update(id int64, status string, operator string) (*model.Rectification, error) {
	switch status {
	case model.RectStatusPending, model.RectStatusOngoing:
	default:
		return nil, model.ErrState
	}
	cur, err := svc.store.GetByID(id)
	if err != nil {
		return nil, err
	}
	return svc.store.UpdateWithAudit(id, status, operator, func(tx *sql.Tx) error {
		return audit.RecordInTx(tx, "rectification", id, "status_change", operator, "整改状态流转",
			map[string]any{"from": cur.Status, "to": status})
	})
}

// Rectify 整改完成上报：待整改/整改中 -> 待复检。
func (svc *RectificationService) Rectify(id int64, in model.RectifyInput, operator string) (*model.Rectification, error) {
	if in.CompleteDate == "" {
		return nil, wrapValidation(errors.New("整改完成时间不能为空"))
	}
	if err := model.ValidateDate(in.CompleteDate, "整改完成时间"); err != nil {
		return nil, wrapValidation(err)
	}
	cur, err := svc.store.GetByID(id)
	if err != nil {
		return nil, err
	}
	if !model.IsRectificationWorkStatus(cur.Status) {
		return nil, model.ErrState
	}
	return svc.store.Rectify(id, in, operator, func(tx *sql.Tx) error {
		return audit.RecordInTx(tx, "rectification", id, "rectify", operator, "整改完成上报",
			map[string]any{"complete_date": in.CompleteDate, "note": in.CompleteNote, "to": model.RectStatusRechecking})
	})
}

// Recheck 复检：结论必填，待复检 -> 已闭环（合格）或待整改（不合格）。
func (svc *RectificationService) Recheck(id int64, in model.RecheckInput, operator string) (*model.Rectification, error) {
	if err := in.Validate(); err != nil {
		return nil, wrapValidation(err)
	}
	nextStatus, err := svc.recheck.DetermineNextStatus(in.RecheckConclusion)
	if err != nil {
		return nil, wrapValidation(err)
	}
	cur, err := svc.store.GetByID(id)
	if err != nil {
		return nil, err
	}
	rect, err := svc.store.Recheck(id, in, operator, func(tx *sql.Tx) error {
		if !model.IsRectificationRecheckStatus(cur.Status) {
			return model.ErrState
		}
		if err := audit.RecordInTx(tx, "rectification", id, "recheck", operator, "复检",
			map[string]any{"from": cur.Status, "to": nextStatus, "recheck_date": in.RecheckDate,
				"recheck_by": in.RecheckBy, "conclusion": in.RecheckConclusion}); err != nil {
			return err
		}
		if svc.recheck.IsFailure(in.RecheckConclusion) {
			return svc.recheck.RecordFailAuditInTx(tx, id, operator)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rect, nil
}
