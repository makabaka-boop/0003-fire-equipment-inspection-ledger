package service

import (
	"database/sql"
	"errors"

	"fire-equipment-inspection-ledger/internal/audit"
	"fire-equipment-inspection-ledger/internal/model"
	"fire-equipment-inspection-ledger/internal/store"
)

// InspectionService 巡检记录业务服务：日期/结论校验、异常审计、设施巡检日回写。
type InspectionService struct {
	store      *store.InspectionStore
	facilities *store.FacilityStore
	audit      *audit.Writer
}

func NewInspectionService(s *store.InspectionStore, f *store.FacilityStore, a *audit.Writer) *InspectionService {
	return &InspectionService{store: s, facilities: f, audit: a}
}

// Create 创建巡检记录：仅结论为异常时写审计日志。
func (svc *InspectionService) Create(in model.InspectionInput, operator string) (*model.Inspection, error) {
	if err := in.Validate(); err != nil {
		return nil, wrapValidation(err)
	}
	fac, err := svc.facilities.GetByID(in.FacilityID)
	if err != nil {
		return nil, err
	}
	if fac.DeletedAt != nil {
		return nil, model.ErrNotFound
	}
	return svc.store.Create(in, operator, func(tx *sql.Tx) error {
		if in.Conclusion == model.ConclusionIssue {
			snapshot := map[string]any{
				"facility_id":  in.FacilityID,
				"inspect_date": in.InspectDate,
				"conclusion":   in.Conclusion,
				"finding":      in.Finding,
			}
			return audit.RecordInTx(tx, "inspection", 0, "inspection_issue", operator, "异常巡检", snapshot)
		}
		return nil
	})
}

// List 分页检索巡检记录。
func (svc *InspectionService) List(f store.InspectionFilter) (store.PageResult, error) {
	return svc.store.List(f)
}

// Get 查询单个巡检记录。
func (svc *InspectionService) Get(id int64) (*model.Inspection, error) {
	return svc.store.GetByID(id)
}

// Update 更新巡检记录。
func (svc *InspectionService) Update(id int64, in model.InspectionInput, operator string) (*model.Inspection, error) {
	if err := in.Validate(); err != nil {
		return nil, wrapValidation(err)
	}
	if _, err := svc.facilities.GetByID(in.FacilityID); err != nil {
		return nil, err
	}
	return svc.store.Update(id, in)
}

// wrapValidation 将字段校验错误包装为参数校验错误。
func wrapValidation(err error) error {
	return errors.Join(model.ErrValidation, err)
}
