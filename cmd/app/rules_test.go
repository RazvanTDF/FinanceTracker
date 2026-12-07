package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"atad-project/internal/store"
)

func put(t *testing.T, h http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, path, strings.NewReader(body)))
	return rec
}

func TestRulesCategoriseNewTransactions(t *testing.T) {
	h := newMux(store.New())
	if rec := put(t, h, "/rules", `{"rules":[{"match":"coffee","category":"food"}]}`); rec.Code != http.StatusOK {
		t.Fatalf("status = %d; want 200: %s", rec.Code, rec.Body)
	}
	rec := post(t, h, "/transactions", `{"date":"2026-10-01","amount":"-3.00","description":"Coffee shop"}`)
	if !strings.Contains(rec.Body.String(), `"category":"food"`) {
		t.Errorf("not categorised by the rule: %s", rec.Body)
	}
	rec = post(t, h, "/transactions", `{"date":"2026-10-01","amount":"-3.00","description":"Coffee","category":"gift"}`)
	if !strings.Contains(rec.Body.String(), `"category":"gift"`) {
		t.Errorf("the category the user gave was replaced: %s", rec.Body)
	}
}

func TestChangingRulesChangesTheReport(t *testing.T) {
	h := newMux(store.New())
	post(t, h, "/transactions/import", `{"csv":"2026-10-01,-0.10,coffee\n2026-10-02,-0.20,tea"}`)
	put(t, h, "/rules", `{"rules":[{"match":"coffee","category":"food"},{"match":"tea","category":"food"}]}`)
	rec := get(t, h, "/reports/monthly?month=2026-10")
	if !strings.Contains(rec.Body.String(), `"by_category":{"food":"-0.30"}`) {
		t.Errorf("imported transactions were not categorised by the new rules: %s", rec.Body)
	}
}

func TestResetClearsRules(t *testing.T) {
	h := newMux(store.New())
	put(t, h, "/rules", `{"rules":[{"match":"coffee","category":"food"}]}`)
	post(t, h, "/reset", "")
	rec := post(t, h, "/transactions", `{"date":"2026-10-01","amount":"-3.00","description":"coffee"}`)
	if !strings.Contains(rec.Body.String(), `"category":"uncategorised"`) {
		t.Errorf("rules survived /reset: %s", rec.Body)
	}
}

func TestPutRulesRejectsBadInput(t *testing.T) {
	for _, body := range []string{
		`{}`,
		`not json`,
		`{"rules":[{"match":"","category":"food"}]}`,
		`{"rules":[{"match":"coffee"}]}`,
	} {
		if rec := put(t, newMux(store.New()), "/rules", body); rec.Code != http.StatusBadRequest {
			t.Errorf("body %s: status %d; want 400", body, rec.Code)
		}
	}
}
