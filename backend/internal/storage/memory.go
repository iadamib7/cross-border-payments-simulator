package storage

import (
	"errors"
	"sort"
	"sync"

	"crossborder/backend/internal/domain"
)

type MemoryStore struct {
	mu           sync.RWMutex
	institutions map[string]domain.Institution
	accounts     map[string]domain.Account
	transfers    map[string]domain.Transfer
	entries      []domain.LedgerEntry
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		institutions: map[string]domain.Institution{},
		accounts:     map[string]domain.Account{},
		transfers:    map[string]domain.Transfer{},
		entries:      []domain.LedgerEntry{},
	}
}

func (s *MemoryStore) UpsertInstitution(i domain.Institution) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.institutions[i.ID] = i
}

func (s *MemoryStore) UpsertAccount(a domain.Account) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.accounts[a.ID] = a
}

func (s *MemoryStore) GetAccount(id string) (domain.Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.accounts[id]
	if !ok {
		return domain.Account{}, errors.New("account not found")
	}
	copyBalances := map[string]float64{}
	for k, v := range a.Balances {
		copyBalances[k] = v
	}
	a.Balances = copyBalances
	return a, nil
}

func (s *MemoryStore) ListAccounts() []domain.Account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Account, 0, len(s.accounts))
	for _, a := range s.accounts {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Owner < out[j].Owner })
	return out
}

func (s *MemoryStore) ListInstitutions() []domain.Institution {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Institution, 0, len(s.institutions))
	for _, i := range s.institutions {
		out = append(out, i)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *MemoryStore) SaveTransfer(t domain.Transfer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.transfers[t.ID] = t
}

func (s *MemoryStore) UpdateTransfer(t domain.Transfer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.transfers[t.ID]; !ok {
		return errors.New("transfer not found")
	}
	s.transfers[t.ID] = t
	return nil
}

func (s *MemoryStore) ListTransfers() []domain.Transfer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Transfer, 0, len(s.transfers))
	for _, t := range s.transfers {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out
}

func (s *MemoryStore) AppendEntry(e domain.LedgerEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append(s.entries, e)
}

func (s *MemoryStore) ListEntries() []domain.LedgerEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := append([]domain.LedgerEntry{}, s.entries...)
	sort.Slice(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out
}

func (s *MemoryStore) ApplyBalanceDelta(accountID, currency string, delta float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.accounts[accountID]
	if !ok {
		return errors.New("account not found")
	}
	if a.Balances == nil {
		a.Balances = map[string]float64{}
	}
	next := a.Balances[currency] + delta
	if next < 0 {
		return errors.New("insufficient funds")
	}
	a.Balances[currency] = next
	s.accounts[accountID] = a
	return nil
}
