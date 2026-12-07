package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"atad-project/internal/rules"
	"atad-project/internal/store"
)

func putRules(st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Rules []rules.Rule `json:"rules"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Rules == nil {
			writeError(w, http.StatusBadRequest, "validation", `body must be {"rules":[{"match":"...","category":"..."}]}`)
			return
		}
		for i := range in.Rules {
			in.Rules[i].Match = strings.TrimSpace(in.Rules[i].Match)
			in.Rules[i].Category = strings.TrimSpace(in.Rules[i].Category)
			if in.Rules[i].Match == "" || in.Rules[i].Category == "" {
				writeError(w, http.StatusBadRequest, "validation", fmt.Sprintf("rule %d needs both match and category", i+1))
				return
			}
		}
		st.SetRules(in.Rules)
		writeJSON(w, http.StatusOK, map[string]any{"rules": in.Rules})
	}
}
