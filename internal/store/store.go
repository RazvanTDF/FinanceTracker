// Package store keeps transactions in memory. It is safe for concurrent use.
package store

import (
	"sync"

	"atad-project/internal/money"
	"atad-project/internal/rules"
)

type Transaction struct {
	ID          int          `json:"id"`
	Date        string       `json:"date"`
	Amount      money.Amount `json:"amount"`
	Description string       `json:"description"`
	Category    string       `json:"category"`
}

// Transactions are stored with the category the user gave, which may be
// empty. An empty category is filled in from the current rules each time the
// transaction is read, so changing the rules changes the old transactions too.
type Store struct {
	mu      sync.Mutex
	txs     []Transaction
	rules   []rules.Rule
	budgets map[string]money.Amount
	nextID  int
}

func New() *Store {
	return &Store{nextID: 1}
}

// Add assigns the next id to t, stores it and returns the stored copy.
func (s *Store) Add(t Transaction) Transaction {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.ID = s.nextID
	s.nextID++
	s.txs = append(s.txs, t)
	return s.categorised(t)
}

// All returns a copy of every transaction, in the order they were added.
func (s *Store) All() []Transaction {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Transaction, len(s.txs))
	for i, t := range s.txs {
		out[i] = s.categorised(t)
	}
	return out
}

func (s *Store) categorised(t Transaction) Transaction {
	if t.Category == "" {
		t.Category = rules.Categorise(s.rules, t.Description)
	}
	return t
}

// AddNew adds a batch of imported transactions but skips the ones the store
// already holds. Two transactions are the same when date, amount and
// description match. The n-th copy of a transaction in the batch is skipped
// only if the store already had at least n copies, so two identical coffees on
// the same day are both kept the first time and both skipped the second time.
// For each input it returns the id it got, or the id of the transaction it
// repeats, and whether it was new.
func (s *Store) AddNew(batch []Transaction) []Added {
	s.mu.Lock()
	defer s.mu.Unlock()
	known := map[key][]int{}
	for _, t := range s.txs {
		k := keyOf(t)
		known[k] = append(known[k], t.ID)
	}
	seen := map[key]int{}
	out := make([]Added, len(batch))
	for i, t := range batch {
		k := keyOf(t)
		n := seen[k]
		seen[k]++
		if n < len(known[k]) {
			out[i] = Added{ID: known[k][n]}
			continue
		}
		t.ID = s.nextID
		s.nextID++
		s.txs = append(s.txs, t)
		out[i] = Added{ID: t.ID, New: true}
	}
	return out
}

type Added struct {
	ID  int
	New bool
}

type key struct {
	date, description string
	amount            money.Amount
}

func keyOf(t Transaction) key {
	return key{date: t.Date, description: t.Description, amount: t.Amount}
}

// SetRules replaces all the rules, keeping the order they come in.
func (s *Store) SetRules(r []rules.Rule) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rules = append([]rules.Rule(nil), r...)
}

// SetBudget sets the monthly limit of one category, replacing an older one.
func (s *Store) SetBudget(category string, limit money.Amount) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.budgets == nil {
		s.budgets = map[string]money.Amount{}
	}
	s.budgets[category] = limit
}

// Budgets returns a copy of every monthly limit, by category.
func (s *Store) Budgets() map[string]money.Amount {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]money.Amount, len(s.budgets))
	for c, limit := range s.budgets {
		out[c] = limit
	}
	return out
}

// Reset discards every transaction, rule and budget and starts the ids from 1
// again.
func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.txs = nil
	s.rules = nil
	s.budgets = nil
	s.nextID = 1
}
