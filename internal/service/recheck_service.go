package service

import (
	"fire-equipment-inspection-ledger/internal/audit"
	"fire-equipment-inspection-ledger/internal/model"
	"fire-equipment-inspection-ledger/internal/store"
)

// RecheckService 复检专项服务：复检结论判定与不合格回退的审计增强。
type RecheckService struct {
	store *store.RectificationStore
	audit *audit.Writer
}

func NewRecheckService(s *store.RectificationStore, a *audit.Writer) *RecheckService {
	return &RecheckService{store: s, audit: a}
}

// DetermineNextStatus 根据复检结论判定流转后的状态。
func (svc *RecheckService) DetermineNextStatus(conclusion string) (string, error) {
	switch conclusion {
	case model.RecheckPass:
		return model.RectStatusClosed, nil
	case model.RecheckFail:
		return model.RectStatusPending, nil
	default:
		return "", model.ErrValidation
	}
}

// RecordFailAudit 复检不合格时额外记录的升级审计。
func (svc *RecheckService) RecordFailAudit(id int64, operator string) error {
	return svc.audit.Record("rectification", id, "recheck_fail_reopen", operator,
		"复检不合格，整改单重新打开", map[string]any{"to": model.RectStatusPending})
}
