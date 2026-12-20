package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"atad-project/internal/csvimport"
	"atad-project/internal/money"
	"atad-project/internal/store"
)

type transactionInput struct {
	Date        string        `json:"date"`
	Amount      *money.Amount `json:"amount"`
	Description string        `json:"description"`
	Category    string        `json:"category"`
}

func createTransaction(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in transactionInput
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			msg := "body must be a JSON object with date, amount and description"
			if errors.Is(err, money.ErrInvalid) {
				msg = err.Error()
			}
			writeError(w, http.StatusBadRequest, "validation", msg)
			return
		}
		tx, err := in.validate()
		if err != nil {
			writeError(w, http.StatusBadRequest, "validation", err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, st.Add(tx))
	}
}

func (in transactionInput) validate() (store.Transaction, error) {
	if _, err := time.Parse(time.DateOnly, in.Date); err != nil {
		return store.Transaction{}, errors.New("date must be a real date written YYYY-MM-DD")
	}
	if in.Amount == nil {
		return store.Transaction{}, errors.New("amount is required")
	}
	desc := strings.TrimSpace(in.Description)
	if desc == "" {
		return store.Transaction{}, errors.New("description is required")
	}
	return store.Transaction{Date: in.Date, Amount: *in.Amount, Description: desc, Category: strings.TrimSpace(in.Category)}, nil
}

func importTransactions(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			CSV *string `json:"csv"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.CSV == nil {
			writeError(w, http.StatusBadRequest, "validation", `body must be a JSON object with the file as a "csv" string`)
			return
		}
		rows, rejected := csvimport.Parse(*in.CSV)
		batch := make([]store.Transaction, len(rows))
		for i, row := range rows {
			batch[i] = store.Transaction{
				Date:        row.Date,
				Amount:      row.Amount,
				Description: row.Description,
				Category:    row.Category,
			}
		}
		imported := 0
		for i, added := range st.AddNew(batch) {
			if added.New {
				imported++
				continue
			}
			rejected = append(rejected, csvimport.Rejection{
				Line:   rows[i].Line,
				Reason: fmt.Sprintf("already imported as transaction %d", added.ID),
			})
		}
		slices.SortFunc(rejected, func(a, b csvimport.Rejection) int { return a.Line - b.Line })
		if rejected == nil {
			rejected = []csvimport.Rejection{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"imported": imported, "rejected": rejected})
	}
}

// listTransactions answers GET /transactions. Filters: from and to (dates,
// both included), category (exact) and q (text in the description, case
// ignored). Newest first; on the same date the lower id comes first.
func listTransactions(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		from, to := query.Get("from"), query.Get("to")
		for name, value := range map[string]string{"from": from, "to": to} {
			if value == "" {
				continue
			}
			if _, err := time.Parse(time.DateOnly, value); err != nil {
				writeError(w, http.StatusBadRequest, "validation", name+" must be a real date written YYYY-MM-DD")
				return
			}
		}
		if from != "" && to != "" && from > to {
			writeError(w, http.StatusBadRequest, "validation", "from must not be after to")
			return
		}
		category := query.Get("category")
		q := strings.ToLower(query.Get("q"))

		out := []store.Transaction{}
		for _, tx := range st.All() {
			if (from != "" && tx.Date < from) || (to != "" && tx.Date > to) {
				continue
			}
			if category != "" && tx.Category != category {
				continue
			}
			if q != "" && !strings.Contains(strings.ToLower(tx.Description), q) {
				continue
			}
			out = append(out, tx)
		}
		slices.SortFunc(out, func(a, b store.Transaction) int {
			if a.Date != b.Date {
				return strings.Compare(b.Date, a.Date)
			}
			return a.ID - b.ID
		})
		writeJSON(w, http.StatusOK, out)
	}
}
