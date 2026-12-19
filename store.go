package pow

import (
	"sync"
	"time"
)

// MemoryStore is a ready-to-use in-memory implementation of Store. It is
// intended for a single process; for multiple instances behind a load
// balancer, use a shared backend (Redis, a database, ...).
type MemoryStore struct {
	mu sync.Mutex
	// expiry is 0 for entries that never expire; the janitor prunes both.
	expiry map[string]time.Time
	once   sync.Once
	stop   chan struct{}
}

// NewMemoryStore returns a MemoryStore. A background janitor prunes expired
// entries ten times an hour. Call Close when you are done with it (or let
// the process exit; the janitor does not keep the program alive).
func NewMemoryStore() *MemoryStore {
	s := &MemoryStore{expiry: map[string]time.Time{}, stop: make(chan struct{})}
	s.startJanitor()
	return s
}

// Redeem implements Store. ok is false if token was redeemed already.
func (s *MemoryStore) Redeem(token string, ttl time.Duration) (bool, error) {
	if ttl < 0 {
		ttl = 0 // treat as no retention
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.expiry[token]; ok {
		return false, nil
	}
	var exp time.Time
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	s.expiry[token] = exp
	return true, nil
}

// Close stops the janitor goroutine.
func (s *MemoryStore) Close() error {
	select {
	case <-s.stop:
	default:
		close(s.stop)
	}
	return nil
}

func (s *MemoryStore) startJanitor() {
	s.once.Do(func() {
		go func() {
			t := time.NewTicker(6 * time.Minute)
			defer t.Stop()
			for {
				select {
				case <-s.stop:
					return
				case <-t.C:
					now := time.Now()
					s.mu.Lock()
					for tok, exp := range s.expiry {
						if tokenExpired(exp, now) {
							delete(s.expiry, tok)
						}
					}
					s.mu.Unlock()
				}
			}
		}()
	})
}

func tokenExpired(exp, now time.Time) bool {
	return !exp.IsZero() && now.After(exp)
}
