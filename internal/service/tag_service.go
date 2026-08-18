package service

import (
	"time"

	"fire-equipment-inspection-ledger/internal/audit"
	"fire-equipment-inspection-ledger/internal/model"
	"fire-equipment-inspection-ledger/internal/store"
)

// TagService 设施标签业务服务：标签增删与审计。
type TagService struct {
	store      *store.TagStore
	facilities *store.FacilityStore
	audit      *audit.Writer
}

func NewTagService(s *store.TagStore, f *store.FacilityStore, a *audit.Writer) *TagService {
	return &TagService{store: s, facilities: f, audit: a}
}

// SetFacilityTags 覆盖设置设施标签。
func (svc *TagService) SetFacilityTags(facilityID int64, tags []string, operator string) error {
	if facilityID <= 0 {
		return model.ErrValidation
	}
	if _, err := svc.facilities.GetByID(facilityID); err != nil {
		return err
	}
	// 去重并去掉空名。
	seen := map[string]bool{}
	clean := []string{}
	for _, t := range tags {
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		clean = append(clean, t)
	}
	if err := svc.store.ReplaceForFacility(facilityID, clean, time.Now().Format(model.DateLayout)); err != nil {
		return err
	}
	return svc.audit.Record("facility", facilityID, "set_tags", operator, "更新设施标签",
		map[string]any{"tags": clean})
}

// GetFacilityTags 查询设施标签。
func (svc *TagService) GetFacilityTags(facilityID int64) ([]string, error) {
	if facilityID <= 0 {
		return nil, model.ErrValidation
	}
	tags, err := svc.store.ListByFacility(facilityID)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(tags))
	for _, t := range tags {
		names = append(names, t.Name)
	}
	return names, nil
}
