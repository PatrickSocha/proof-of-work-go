package pow

import (
	"testing"
	"time"
)

func TestMemoryStoreRedeem(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	ok, err := s.Redeem("tok", time.Minute)
	if err != nil || !ok {
		t.Fatalf("first redeem: ok=%v err=%v", ok, err)
	}
	ok, err = s.Redeem("tok", time.Minute)
	if err != nil || ok {
		t.Fatalf("second redeem should fail: ok=%v err=%v", ok, err)
	}
}

func TestMemoryStoreExpiry(t *testing.T) {
	s := NewMemoryStore()
	defer s.Close()
	if _, err := s.Redeem("tok", time.Nanosecond); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	// Redeem records "used" even if the entry expired; the store itself does
	// not re-allow tokens whose record expired — re-allowing is Verify's job
	// (it rejects the token anyway once the challenge TTL passed).
	if ok, _ := s.Redeem("tok", time.Minute); ok {
		t.Fatal("expired record should still block redemption")
	}
}

func TestVerifyWithMemoryStore(t *testing.T) {
	secret := []byte("s")
	store := NewMemoryStore()
	defer store.Close()
	ch, _ := NewChallenge(secret, 1, time.Minute)
	c := Solve(ch.Challenge, 1)
	sol := Solution{Token: ch.Token, Counter: c}
	if err := VerifyWithStore(secret, sol, 1, store); err != nil {
		t.Fatalf("first verify: %v", err)
	}
	if err := VerifyWithStore(secret, sol, 1, store); err != ErrAlreadyUsed {
		t.Fatalf("want ErrAlreadyUsed, got %v", err)
	}
}
