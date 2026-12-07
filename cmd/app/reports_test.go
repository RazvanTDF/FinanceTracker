package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"atad-project/internal/store"
)

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// The test from the project description: import two expenses and a broken
// row, then the October total must be exactly -0.30.
func TestImportThenMonthlyReport(t *testing.T) {
	h := newMux(store.New())
	post(t, h, "/transactions/import",
		`{"csv":"date,amount,description\n2026-10-01,-0.10,coffee\n2026-10-01,-0.20,tea\n2026-13-45,xx,broken"}`)
	rec := get(t, h, "/reports/monthly?month=2026-10")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d; want 200: %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"total_out":"-0.30"`) {
		t.Errorf("total_out is not exactly -0.30: %s", rec.Body)
	}
}

func TestMonthlyReportRejectsBadMonth(t *testing.T) {
	for _, month := range []string{"", "2026-13", "2026-1", "10-2026", "2026-10-01"} {
		rec := get(t, newMux(store.New()), "/reports/monthly?month="+month)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("month %q: status %d; want 400", month, rec.Code)
		}
	}
}
