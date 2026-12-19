package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"atad-project/internal/money"
	"atad-project/internal/store"
)

func putBudget(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Category     string        `json:"category"`
			MonthlyLimit *money.Amount `json:"monthly_limit"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			msg := `body must be {"category":"...","monthly_limit":"200.00"}`
			if errors.Is(err, money.ErrInvalid) {
				msg = "monthly_limit must be a decimal like \"200.00\""
			}
			writeError(w, http.StatusBadRequest, "validation", msg)
			return
		}
		in.Category = strings.TrimSpace(in.Category)
		switch {
		case in.Category == "":
			writeError(w, http.StatusBadRequest, "validation", "category is required")
			return
		case in.MonthlyLimit == nil:
			writeError(w, http.StatusBadRequest, "validation", "monthly_limit is required")
			return
		case *in.MonthlyLimit < 0:
			writeError(w, http.StatusBadRequest, "validation", "monthly_limit cannot be negative")
			return
		}
		st.SetBudget(in.Category, *in.MonthlyLimit)
		writeJSON(w, http.StatusOK, in)
	}
}
