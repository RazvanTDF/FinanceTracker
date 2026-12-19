package main

import (
	"net/http"
	"time"

	"atad-project/internal/report"
	"atad-project/internal/store"
)

func monthlyReport(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		month := r.URL.Query().Get("month")
		if _, err := time.Parse("2006-01", month); err != nil {
			writeError(w, http.StatusBadRequest, "validation", "month must be written YYYY-MM, e.g. 2026-10")
			return
		}
		writeJSON(w, http.StatusOK, report.ForMonth(st.All(), st.Budgets(), month))
	}
}
