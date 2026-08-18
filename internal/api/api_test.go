package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"fire-equipment-inspection-ledger/internal/audit"
	"fire-equipment-inspection-ledger/internal/db"
	"fire-equipment-inspection-ledger/internal/service"
	"fire-equipment-inspection-ledger/internal/store"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "api.db"), slog.Default())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	logger := slog.Default()
	fs := store.NewFacilityStore(conn)
	is := store.NewInspectionStore(conn)
	rs := store.NewRectificationStore(conn)
	as := store.NewAuditStore(conn)
	ts := store.NewTagStore(conn)
	_ = ts.EnsureTable()
	aw := audit.NewWriter(conn)
	facSvc := service.NewFacilityService(fs, aw)
	insSvc := service.NewInspectionService(is, fs, aw)
	rectSvc := service.NewRectificationService(rs, is, aw)
	statsSvc := service.NewStatsService(conn)
	expSvc := service.NewExportService(fs, is, rs)
	tagSvc := service.NewTagService(ts, fs, aw)
	remSvc := service.NewReminderService(conn)
	h := NewHandler(logger, facSvc, insSvc, rectSvc, statsSvc, as, expSvc, tagSvc, remSvc)
	srv := httptest.NewServer(Router(h, logger, ""))
	t.Cleanup(srv.Close)
	return srv
}

func getJSON(t *testing.T, url string) Response {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	var r Response
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return r
}

func TestHealthz(t *testing.T) {
	srv := newTestServer(t)
	r := getJSON(t, srv.URL+"/healthz")
	if r.Code != 0 {
		t.Fatalf("expected code 0, got %d", r.Code)
	}
}

func TestFacilityValidationErrorCode(t *testing.T) {
	srv := newTestServer(t)
	res, err := http.Post(srv.URL+"/facilities", "application/json",
		jsonReader(t, `{"code":"","type":"灭火器","location":"L","status":"正常","install_date":"2023-01-01","inspect_due_date":"2024-01-01"}`))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer res.Body.Close()
	var r Response
	_ = json.NewDecoder(res.Body).Decode(&r)
	if r.Code != 40001 {
		t.Fatalf("expected 40001, got %d", r.Code)
	}
}

func TestNotFoundErrorCode(t *testing.T) {
	srv := newTestServer(t)
	res, err := http.Get(srv.URL + "/facilities/99999")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer res.Body.Close()
	var r Response
	_ = json.NewDecoder(res.Body).Decode(&r)
	if r.Code != 40401 {
		t.Fatalf("expected 40401, got %d", r.Code)
	}
}

func jsonReader(t *testing.T, s string) io.Reader {
	t.Helper()
	return strings.NewReader(s)
}
