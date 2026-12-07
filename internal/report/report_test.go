package report

import (
	"encoding/json"
	"testing"

	"atad-project/internal/money"
	"atad-project/internal/store"
)

func tx(date, amount, category string) store.Transaction {
	a, err := money.Parse(amount)
	if err != nil {
		panic(err)
	}
	return store.Transaction{Date: date, Amount: a, Description: "x", Category: category}
}

func TestForMonth(t *testing.T) {
	txs := []store.Transaction{
		tx("2026-10-01", "-0.10", "food"),
		tx("2026-10-15", "-0.20", "food"),
		tx("2026-10-20", "2500.00", "salary"),
		tx("2026-10-31", "-40.00", "transport"),
		tx("2026-11-01", "-99.00", "food"),
		tx("2025-10-05", "-99.00", "food"),
	}
	r := ForMonth(txs, "2026-10")
	if r.TotalOut.String() != "-40.30" || r.TotalIn.String() != "2500.00" {
		t.Errorf("total_out = %s, total_in = %s; want -40.30 and 2500.00", r.TotalOut, r.TotalIn)
	}
	want := map[string]string{"food": "-0.30", "salary": "2500.00", "transport": "-40.00"}
	if len(r.ByCategory) != len(want) {
		t.Fatalf("by_category = %v", r.ByCategory)
	}
	for c, sum := range want {
		if r.ByCategory[c].String() != sum {
			t.Errorf("by_category[%s] = %s; want %s", c, r.ByCategory[c], sum)
		}
	}
}

func TestEmptyMonth(t *testing.T) {
	out, _ := json.Marshal(ForMonth(nil, "2026-10"))
	want := `{"month":"2026-10","total_in":"0.00","total_out":"0.00","by_category":{},"over_budget":[]}`
	if string(out) != want {
		t.Errorf("got  %s\nwant %s", out, want)
	}
}
