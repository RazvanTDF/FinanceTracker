package main

import (
	"net/http"
	"strings"
	"testing"

	"atad-project/internal/store"
)

func TestBudgetShowsInReport(t *testing.T) {
	h := newMux(store.New())
	post(t, h, "/transactions/import", `{"csv":"date,amount,description,category\n2026-10-01,-0.10,coffee,food\n2026-10-01,-0.20,tea,food"}`)
	rec := put(t, h, "/budgets", `{"category":"food","monthly_limit":"0.25"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"monthly_limit":"0.25"`) {
		t.Fatalf("status %d, body %s; want 200 with the budget", rec.Code, rec.Body)
	}
	if body := get(t, h, "/reports/monthly?month=2026-10").Body.String(); !strings.Contains(body, `"over_budget":["food"]`) {
		t.Errorf("food should be over budget: %s", body)
	}

	put(t, h, "/budgets", `{"category":"food","monthly_limit":"0.30"}`)
	if body := get(t, h, "/reports/monthly?month=2026-10").Body.String(); !strings.Contains(body, `"over_budget":[]`) {
		t.Errorf("spending exactly the limit is not over budget: %s", body)
	}
}

func TestResetClearsBudgets(t *testing.T) {
	h := newMux(store.New())
	put(t, h, "/budgets", `{"category":"food","monthly_limit":"0.00"}`)
	post(t, h, "/reset", "")
	post(t, h, "/transactions", `{"date":"2026-10-01","amount":"-1.00","description":"x","category":"food"}`)
	if body := get(t, h, "/reports/monthly?month=2026-10").Body.String(); !strings.Contains(body, `"over_budget":[]`) {
		t.Errorf("budget survived /reset: %s", body)
	}
}

func TestPutBudgetRejectsBadInput(t *testing.T) {
	for _, body := range []string{
		`not json`,
		`{"monthly_limit":"10.00"}`,
		`{"category":"food"}`,
		`{"category":"food","monthly_limit":10}`,
		`{"category":"food","monthly_limit":"-10.00"}`,
	} {
		if rec := put(t, newMux(store.New()), "/budgets", body); rec.Code != http.StatusBadRequest {
			t.Errorf("body %s: status %d; want 400", body, rec.Code)
		}
	}
}
