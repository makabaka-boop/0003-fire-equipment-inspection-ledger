package service

import (
	"database/sql"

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
	return model.RectificationStatusAfterRecheck(conclusion)
}

// IsFailure identifies the reopening branch without duplicating status rules.
func (svc *RecheckService) IsFailure(conclusion string) bool {
	return conclusion == model.RecheckFail
}

// RecordFailAudit 复检不合格时额外记录的升级审计。
func (svc *RecheckService) RecordFailAudit(id int64, operator string) error {
	return svc.audit.Record("rectification", id, "recheck_fail_reopen", operator,
		"复检不合格，整改单重新打开", map[string]any{"to": model.RectStatusPending})
}

// RecordFailAuditInTx keeps the reopening audit in the same transaction as
// the status update, so a failed write cannot leave a misleading audit trail.
func (svc *RecheckService) RecordFailAuditInTx(tx *sql.Tx, id int64, operator string) error {
	return audit.RecordInTx(tx, "rectification", id, "recheck_fail_reopen", operator,
		"复检不合格，整改单重新打开", map[string]any{"to": model.RectStatusPending})
}
