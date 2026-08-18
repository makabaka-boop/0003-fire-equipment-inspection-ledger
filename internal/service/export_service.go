package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"fire-equipment-inspection-ledger/internal/model"
	"fire-equipment-inspection-ledger/internal/store"
)

// ExportService 台账导出：CSV 与 JSON。
type ExportService struct {
	facilities     *store.FacilityStore
	inspections    *store.InspectionStore
	rectifications *store.RectificationStore
}

func NewExportService(f *store.FacilityStore, i *store.InspectionStore, r *store.RectificationStore) *ExportService {
	return &ExportService{facilities: f, inspections: i, rectifications: r}
}

// ExportFacilities 导出设施台账。
func (svc *ExportService) ExportFacilities(f store.FacilityFilter, format string) ([]byte, string, error) {
	res, err := svc.facilities.List(f)
	if err != nil {
		return nil, "", err
	}
	items, _ := res.Items.([]*model.Facility)
	if format == "csv" {
		var b strings.Builder
		b.WriteString("id,code,type,location,status,install_date,inspect_due_date\n")
		for _, it := range items {
			fmt.Fprintf(&b, "%d,%s,%s,%s,%s,%s,%s\n",
				it.ID, csvEscape(it.Code), csvEscape(it.Type), csvEscape(it.Location),
				csvEscape(it.Status), it.InstallDate, it.InspectDueDate)
		}
		return []byte(b.String()), "text/csv", nil
	}
	b, err := json.MarshalIndent(items, "", "  ")
	return b, "application/json", err
}

// ExportInspections 导出巡检记录。
func (svc *ExportService) ExportInspections(f store.InspectionFilter, format string) ([]byte, string, error) {
	res, err := svc.inspections.List(f)
	if err != nil {
		return nil, "", err
	}
	items, _ := res.Items.([]*model.Inspection)
	if format == "csv" {
		var b strings.Builder
		b.WriteString("id,facility_id,inspector,inspect_date,conclusion,finding\n")
		for _, it := range items {
			fmt.Fprintf(&b, "%d,%d,%s,%s,%s,%s\n",
				it.ID, it.FacilityID, csvEscape(it.Inspector), it.InspectDate,
				csvEscape(it.Conclusion), csvEscape(it.Finding))
		}
		return []byte(b.String()), "text/csv", nil
	}
	b, err := json.MarshalIndent(items, "", "  ")
	return b, "application/json", err
}

// ExportRectifications 导出整改单。
func (svc *ExportService) ExportRectifications(f store.RectificationFilter, format string) ([]byte, string, error) {
	res, err := svc.rectifications.List(f)
	if err != nil {
		return nil, "", err
	}
	items, _ := res.Items.([]*model.Rectification)
	if format == "csv" {
		var b strings.Builder
		b.WriteString("id,inspection_id,facility_id,issue,deadline,assignee,status,recheck_conclusion\n")
		for _, it := range items {
			fmt.Fprintf(&b, "%d,%d,%d,%s,%s,%s,%s,%s\n",
				it.ID, it.InspectionID, it.FacilityID, csvEscape(it.Issue), it.Deadline,
				csvEscape(it.Assignee), csvEscape(it.Status), csvEscape(it.RecheckConclusion))
		}
		return []byte(b.String()), "text/csv", nil
	}
	b, err := json.MarshalIndent(items, "", "  ")
	return b, "application/json", err
}

func csvEscape(s string) string {
	if strings.ContainsAny(s, ",\"\n") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}
