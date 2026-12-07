package rules

import "testing"

func TestCategorise(t *testing.T) {
	rules := []Rule{
		{Match: "lidl", Category: "groceries"},
		{Match: "card purchase", Category: "shopping"},
		{Match: "uber", Category: "transport"},
	}
	cases := map[string]string{
		"LIDL BUCURESTI":              "groceries",
		"CARD PURCHASE 4291":          "shopping",
		"CARD PURCHASE LIDL":          "groceries",
		"Uber trip":                   "transport",
		"salary october":              Uncategorised,
		"":                            Uncategorised,
		"card purchase uber, at lidl": "groceries",
	}
	for desc, want := range cases {
		if got := Categorise(rules, desc); got != want {
			t.Errorf("Categorise(%q) = %q; want %q", desc, got, want)
		}
	}
}

func TestFirstRuleWins(t *testing.T) {
	a := []Rule{{Match: "shop", Category: "first"}, {Match: "shop", Category: "second"}}
	if got := Categorise(a, "shop"); got != "first" {
		t.Errorf("got %q; want the first rule", got)
	}
}

func TestNoRules(t *testing.T) {
	if got := Categorise(nil, "anything"); got != Uncategorised {
		t.Errorf("got %q; want %q", got, Uncategorised)
	}
}
