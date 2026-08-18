package service

import (
	"database/sql"

	"fire-equipment-inspection-ledger/internal/audit"
	"fire-equipment-inspection-ledger/internal/model"
	"fire-equipment-inspection-ledger/internal/store"
)

// FacilityService 设施业务服务：校验、审计快照、事务编排。
type FacilityService struct {
	store *store.FacilityStore
	audit *audit.Writer
}

func NewFacilityService(s *store.FacilityStore, a *audit.Writer) *FacilityService {
	return &FacilityService{store: s, audit: a}
}

func (svc *FacilityService) Get(id int64) (*model.Facility, error) {
	return svc.store.GetByID(id)
}

func (svc *FacilityService) List(f store.FacilityFilter) (store.PageResult, error) {
	return svc.store.List(f)
}

func (svc *FacilityService) Create(in model.FacilityInput, operator string) (*model.Facility, error) {
	if err := in.Validate(); err != nil {
		return nil, wrapValidation(err)
	}
	if err := in.ValidateStatus(); err != nil {
		return nil, wrapValidation(err)
	}
	return svc.store.Create(in, operator, func(tx *sql.Tx) error {
		return recordAudit(tx, "facility", 0, "create", operator, "新建设施", in)
	})
}

func (svc *FacilityService) Update(id int64, in model.FacilityInput, operator string) (*model.Facility, error) {
	if err := in.Validate(); err != nil {
		return nil, wrapValidation(err)
	}
	if err := in.ValidateStatus(); err != nil {
		return nil, wrapValidation(err)
	}
	return svc.store.Update(id, in, operator, func(tx *sql.Tx) error {
		return recordAudit(tx, "facility", id, "update", operator, "更新设施", in)
	})
}

func (svc *FacilityService) SoftDelete(id int64, operator string) error {
	return svc.store.SoftDelete(id, operator, func(tx *sql.Tx) error {
		return recordAudit(tx, "facility", id, "delete", operator, "软删除设施", map[string]any{"action": "soft_delete"})
	})
}

func recordAudit(tx *sql.Tx, resourceType string, resourceID int64, action, operator, reason string, snapshot any) error {
	return audit.RecordInTx(tx, resourceType, resourceID, action, operator, reason, snapshot)
}
