// Package rules decides the category of a transaction from its description.
package rules

import "strings"

const Uncategorised = "uncategorised"

type Rule struct {
	Match    string `json:"match"`
	Category string `json:"category"`
}

// Categorise returns the category of the first rule whose match appears in
// the description, ignoring case. Rules are tried in the order the user gave
// them. If none matches, the result is "uncategorised".
func Categorise(rules []Rule, description string) string {
	desc := strings.ToLower(description)
	for _, r := range rules {
		if strings.Contains(desc, strings.ToLower(r.Match)) {
			return r.Category
		}
	}
	return Uncategorised
}
