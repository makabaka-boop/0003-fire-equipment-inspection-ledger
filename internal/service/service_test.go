package service

import (
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"fire-equipment-inspection-ledger/internal/audit"
	"fire-equipment-inspection-ledger/internal/db"
	"fire-equipment-inspection-ledger/internal/model"
	"fire-equipment-inspection-ledger/internal/store"
)

func today() string  { return time.Now().Format("2006-01-02") }
func future() string { return time.Now().AddDate(1, 0, 0).Format("2006-01-02") }

func newTestSvc(t *testing.T) (*FacilityService, *InspectionService, *RectificationService) {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "svc.db"), slog.Default())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	fs := store.NewFacilityStore(conn)
	is := store.NewInspectionStore(conn)
	rs := store.NewRectificationStore(conn)
	aw := audit.NewWriter(conn)
	return NewFacilityService(fs, aw), NewInspectionService(is, fs, aw), NewRectificationService(rs, is, aw)
}

func TestOnlyAbnormalInspectionCanCreateRectification(t *testing.T) {
	fs, is, rs := newTestSvc(t)
	f, err := fs.Create(model.FacilityInput{Code: "S-1", Type: "灭火器", Location: "L", Status: "正常", InstallDate: "2023-01-01", InspectDueDate: "2024-01-01"}, "op")
	if err != nil {
		t.Fatalf("facility: %v", err)
	}
	normal, err := is.Create(model.InspectionInput{FacilityID: f.ID, Inspector: "i", InspectDate: today(), Conclusion: "正常"}, "op")
	if err != nil {
		t.Fatalf("inspection: %v", err)
	}
	if _, err := rs.Create(model.RectificationInput{InspectionID: normal.ID, Issue: "x", Deadline: future(), Assignee: "a"}, "op"); err != model.ErrState {
		t.Fatalf("expected state conflict for normal inspection, got %v", err)
	}
	abn, err := is.Create(model.InspectionInput{FacilityID: f.ID, Inspector: "i", InspectDate: today(), Conclusion: "异常", Finding: "f"}, "op")
	if err != nil {
		t.Fatalf("abnormal inspection: %v", err)
	}
	if _, err := rs.Create(model.RectificationInput{InspectionID: abn.ID, Issue: "x", Deadline: future(), Assignee: "a"}, "op"); err != nil {
		t.Fatalf("expected success for abnormal, got %v", err)
	}
}

func TestSoftDeleteFacility(t *testing.T) {
	fs, _, _ := newTestSvc(t)
	f, _ := fs.Create(model.FacilityInput{Code: "S-2", Type: "消火栓", Location: "L", Status: "正常", InstallDate: "2023-01-01", InspectDueDate: "2024-01-01"}, "op")
	if err := fs.SoftDelete(f.ID, "op"); err != nil {
		t.Fatalf("soft delete: %v", err)
	}
	res, _ := fs.List(store.FacilityFilter{Page: 1, PageSize: 100})
	for _, it := range res.Items.([]*model.Facility) {
		if it.ID == f.ID {
			t.Fatal("soft-deleted facility should be filtered out")
		}
	}
}

func TestRecheckFailShouldReturnToPending(t *testing.T) {
	fs, is, rs := newTestSvc(t)
	f, err := fs.Create(model.FacilityInput{Code: "S-RF", Type: "灭火器", Location: "L", Status: "正常", InstallDate: "2023-01-01", InspectDueDate: "2024-01-01"}, "op")
	if err != nil {
		t.Fatalf("facility: %v", err)
	}
	abn, err := is.Create(model.InspectionInput{FacilityID: f.ID, Inspector: "i", InspectDate: today(), Conclusion: "异常", Finding: "f"}, "op")
	if err != nil {
		t.Fatalf("inspection: %v", err)
	}
	rect, err := rs.Create(model.RectificationInput{InspectionID: abn.ID, Issue: "x", Deadline: future(), Assignee: "a"}, "op")
	if err != nil {
		t.Fatalf("create rect: %v", err)
	}
	if _, err := rs.Rectify(rect.ID, model.RectifyInput{CompleteDate: today()}, "op"); err != nil {
		t.Fatalf("rectify: %v", err)
	}
	got, err := rs.Recheck(rect.ID, model.RecheckInput{RecheckDate: today(), RecheckBy: "b", RecheckConclusion: model.RecheckFail}, "op")
	if err != nil {
		t.Fatalf("recheck: %v", err)
	}
	if got.Status != model.RectStatusPending {
		t.Fatalf("复检不合格应回到待整改，期望 %q，实际 %q", model.RectStatusPending, got.Status)
	}
}

func TestStatsOverviewCounts(t *testing.T) {
	conn, err := db.Open(filepath.Join(t.TempDir(), "stats.db"), slog.Default())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer conn.Close()
	ss := NewStatsService(conn)
	o, err := ss.Overview()
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if o.Closed < 1 {
		t.Fatalf("seed should contain closed rectification, got %d", o.Closed)
	}
	if o.DueSoon < 0 || o.PendingInspect < 0 {
		t.Fatalf("counts should be non-negative: %+v", o)
	}
}
