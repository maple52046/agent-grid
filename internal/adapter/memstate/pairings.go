package memstate

import (
	"sync"
	"time"

	"github.com/maple52046/agent-grid/internal/domain/account"
	"github.com/maple52046/agent-grid/internal/domain/problem"
)

// Pairings holds pairing-code requests; it implements accounts.PairingStore
// and is safe for concurrent use.
type Pairings struct {
	mu     sync.Mutex
	byID   map[string]*account.Pairing
	byCode map[string]string
}

// NewPairings returns an empty store.
func NewPairings() *Pairings {
	return &Pairings{byID: make(map[string]*account.Pairing), byCode: make(map[string]string)}
}

// PutPairing stores p.
func (s *Pairings) PutPairing(p account.Pairing) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := p
	s.byID[p.ID] = &cp
	s.byCode[p.UserCode] = p.ID
}

// PairingByID returns the pairing with id.
func (s *Pairings) PairingByID(id string) (account.Pairing, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.byID[id]; ok {
		return *p, true
	}
	return account.Pairing{}, false
}

// PairingByCode returns the pairing with the user code.
func (s *Pairings) PairingByCode(code string) (account.Pairing, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.byID[s.byCode[code]]; ok {
		return *p, true
	}
	return account.Pairing{}, false
}

// UpdatePairing applies fn to the pairing atomically.
func (s *Pairings) UpdatePairing(id string, fn func(*account.Pairing) error) (account.Pairing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.byID[id]
	if !ok {
		return account.Pairing{}, problem.NotFound("pairing")
	}
	next := *p
	if err := fn(&next); err != nil {
		return account.Pairing{}, err
	}
	*p = next
	return next, nil
}

// PrunePairings drops pairings that expired before before.
func (s *Pairings) PrunePairings(before time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, p := range s.byID {
		if p.ExpiresAt.Before(before) {
			delete(s.byCode, p.UserCode)
			delete(s.byID, id)
		}
	}
}
