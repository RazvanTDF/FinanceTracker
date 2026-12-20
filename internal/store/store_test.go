package store

import (
	"sync"
	"testing"

	"atad-project/internal/rules"
)

func TestIDsStartAtOneAndIncrease(t *testing.T) {
	s := New()
	for want := 1; want <= 3; want++ {
		if got := s.Add(Transaction{Description: "x"}).ID; got != want {
			t.Fatalf("id = %d; want %d", got, want)
		}
	}
}

func TestResetClearsAndRestartsIDs(t *testing.T) {
	s := New()
	s.Add(Transaction{})
	s.Add(Transaction{})
	s.Reset()
	if n := len(s.All()); n != 0 {
		t.Fatalf("%d transactions after reset; want 0", n)
	}
	if id := s.Add(Transaction{}).ID; id != 1 {
		t.Errorf("first id after reset = %d; want 1", id)
	}
}

func TestAllReturnsACopy(t *testing.T) {
	s := New()
	s.Add(Transaction{Description: "coffee"})
	s.All()[0].Description = "changed"
	if got := s.All()[0].Description; got != "coffee" {
		t.Errorf("store was changed through All(): %q", got)
	}
}

func TestConcurrentAddsGetUniqueIDs(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Add(Transaction{})
		}()
	}
	wg.Wait()
	seen := map[int]bool{}
	for _, tx := range s.All() {
		if seen[tx.ID] {
			t.Fatalf("id %d given twice", tx.ID)
		}
		seen[tx.ID] = true
	}
	if len(seen) != 100 {
		t.Errorf("%d transactions; want 100", len(seen))
	}
}

func TestEmptyCategoryFollowsTheRules(t *testing.T) {
	s := New()
	s.Add(Transaction{Description: "LIDL"})
	s.Add(Transaction{Description: "LIDL", Category: "gift"})
	if got := s.All()[0].Category; got != rules.Uncategorised {
		t.Errorf("before rules: %q; want %q", got, rules.Uncategorised)
	}
	s.SetRules([]rules.Rule{{Match: "lidl", Category: "groceries"}})
	all := s.All()
	if all[0].Category != "groceries" || all[1].Category != "gift" {
		t.Errorf("after rules: %q and %q; want groceries and gift", all[0].Category, all[1].Category)
	}
}

func TestAddNewSkipsWhatIsAlreadyThere(t *testing.T) {
	coffee := Transaction{Date: "2026-10-01", Amount: -300, Description: "coffee"}
	tea := Transaction{Date: "2026-10-01", Amount: -200, Description: "tea"}
	s := New()

	first := s.AddNew([]Transaction{coffee, coffee, tea})
	for _, a := range first {
		if !a.New {
			t.Fatalf("first import: %+v; want everything new, both coffees included", first)
		}
	}

	again := s.AddNew([]Transaction{coffee, coffee, tea})
	want := []Added{{ID: 1}, {ID: 2}, {ID: 3}}
	for i := range want {
		if again[i] != want[i] {
			t.Fatalf("same batch again: %+v; want %+v", again, want)
		}
	}

	third := s.AddNew([]Transaction{coffee, coffee, coffee})
	if third[0].New || third[1].New || !third[2].New || third[2].ID != 4 {
		t.Errorf("a third coffee is new: %+v", third)
	}
	if n := len(s.All()); n != 4 {
		t.Errorf("%d transactions stored; want 4", n)
	}
}
