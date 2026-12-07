// Package report adds up the transactions of one month.
package report

import (
	"strings"

	"atad-project/internal/money"
	"atad-project/internal/store"
)

type Monthly struct {
	Month      string                  `json:"month"`
	TotalIn    money.Amount            `json:"total_in"`
	TotalOut   money.Amount            `json:"total_out"`
	ByCategory map[string]money.Amount `json:"by_category"`
	OverBudget []string                `json:"over_budget"`
}

// ForMonth builds the report for month, written YYYY-MM. Money coming in and
// money going out are added separately; by_category holds the net sum of each
// category.
func ForMonth(txs []store.Transaction, month string) Monthly {
	r := Monthly{Month: month, ByCategory: map[string]money.Amount{}, OverBudget: []string{}}
	for _, tx := range txs {
		if !strings.HasPrefix(tx.Date, month+"-") {
			continue
		}
		if tx.Amount < 0 {
			r.TotalOut += tx.Amount
		} else {
			r.TotalIn += tx.Amount
		}
		r.ByCategory[tx.Category] += tx.Amount
	}
	return r
}
