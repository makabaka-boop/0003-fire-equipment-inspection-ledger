package store

import (
	"database/sql"
	"log/slog"
	"path/filepath"
	"testing"

	"fire-equipment-inspection-ledger/internal/db"
	"fire-equipment-inspection-ledger/internal/model"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	conn, err := db.Open(path, slog.Default())
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func TestFacilityCRUDAndUniqueConflict(t *testing.T) {
	conn := newTestDB(t)
	s := NewFacilityStore(conn)

	in := model.FacilityInput{
		Code: "U-001", Type: "灭火器", Location: "A区", Status: "正常",
		InstallDate: "2023-01-01", InspectDueDate: "2024-01-01",
	}
	f, err := s.Create(in, "tester", nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if f.ID == 0 {
		t.Fatal("expected id")
	}
	// 唯一冲突。
	if _, err := s.Create(in, "tester", nil); err != model.ErrConflict {
		t.Fatalf("expected unique conflict, got %v", err)
	}
	// 查询。
	got, err := s.GetByID(f.ID)
	if err != nil || got.Code != "U-001" {
		t.Fatalf("get: %v %v", got, err)
	}
	// 软删除。
	if err := s.SoftDelete(f.ID, "tester", nil); err != nil {
		t.Fatalf("soft delete: %v", err)
	}
	deleted, err := s.GetByID(f.ID)
	if err != nil {
		t.Fatalf("get after soft delete: %v", err)
	}
	if deleted.DeletedAt == nil {
		t.Fatal("expected deleted_at to be set")
	}
	// 列表默认过滤软删除记录。
	res, _ := s.List(FacilityFilter{Page: 1, PageSize: 100})
	for _, it := range res.Items.([]*model.Facility) {
		if it.ID == f.ID {
			t.Fatal("soft-deleted facility should be filtered out of list")
		}
	}
}

func TestFacilityListFilterAndPagination(t *testing.T) {
	conn := newTestDB(t)
	s := NewFacilityStore(conn)
	// 种子已有 5 条设施。
	res, err := s.List(FacilityFilter{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if res.Total < 5 {
		t.Fatalf("expected >=5 facilities, got %d", res.Total)
	}
	filtered, err := s.List(FacilityFilter{Type: "灭火器", Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("filtered list: %v", err)
	}
	if filtered.Total < 1 {
		t.Fatal("expected at least one 灭火器")
	}
}

func TestRectificationRecheckFlow(t *testing.T) {
	conn := newTestDB(t)
	rs := NewRectificationStore(conn)
	is := NewInspectionStore(conn)
	fs := NewFacilityStore(conn)

	f, _ := fs.Create(model.FacilityInput{Code: "R-001", Type: "烟感", Location: "B区", Status: "正常", InstallDate: "2023-01-01", InspectDueDate: "2024-01-01"}, "t", nil)
	ins, _ := is.Create(model.InspectionInput{FacilityID: f.ID, Inspector: "x", InspectDate: "2024-01-01", Conclusion: "异常", Finding: "f"}, "x", nil)
	r, err := rs.Create(model.RectificationInput{InspectionID: ins.ID, Issue: "i", Deadline: "2024-06-01", Assignee: "a"}, f.ID, "x", nil)
	if err != nil {
		t.Fatalf("create rect: %v", err)
	}
	if r.Status != model.RectStatusPending {
		t.Fatalf("expected pending, got %s", r.Status)
	}
	if _, err := rs.Rectify(r.ID, model.RectifyInput{CompleteDate: "2024-01-02"}, "x", nil); err != nil {
		t.Fatalf("rectify: %v", err)
	}
	rc, err := rs.Recheck(r.ID, model.RecheckInput{RecheckDate: "2024-01-03", RecheckBy: "b", RecheckConclusion: model.RecheckPass}, "x", nil)
	if err != nil {
		t.Fatalf("recheck: %v", err)
	}
	if rc.Status != model.RectStatusClosed {
		t.Fatalf("expected closed, got %s", rc.Status)
	}
}
