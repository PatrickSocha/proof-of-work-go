package pow

import (
	"testing"
	"time"
)

func TestSolveAndVerify(t *testing.T) {
	secret := []byte("test-secret")
	ch, err := NewChallenge(secret, Easy, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	counter := Solve(ch.Challenge, Easy)
	if !Solved(ch.Challenge, counter, Easy) {
		t.Fatal("solver produced an unsolved counter")
	}
	if err := Verify(secret, Solution{Token: ch.Token, Counter: counter}, Easy); err != nil {
		t.Fatalf("verify: %v", err)
	}
}

func TestVerifyRejectsBadCounter(t *testing.T) {
	secret := []byte("s")
	ch, _ := NewChallenge(secret, Easy, time.Minute)
	bad := Solution{Token: ch.Token, Counter: ^uint64(0)} // almost certainly unsolved
	if err := Verify(secret, bad, Easy); err != ErrUnsolved {
		t.Fatalf("want ErrUnsolved, got %v", err)
	}
}

func TestVerifyRejectsTamperedToken(t *testing.T) {
	secret := []byte("s")
	ch, _ := NewChallenge(secret, Easy, time.Minute)
	// Flip the first signature hex char to a different digit (guaranteed change).
	sig := ch.Token[len(ch.Token)-1]
	repl := byte('0')
	if sig == '0' {
		repl = '1'
	}
	tampered := ch.Token[:len(ch.Token)-1] + string(repl)
	if err := Verify(secret, Solution{Token: tampered, Counter: 0}, Easy); err != ErrBadSignature {
		t.Fatalf("want ErrBadSignature, got %v", err)
	}
}

func TestVerifyRejectsExpired(t *testing.T) {
	secret := []byte("s")
	ch, _ := NewChallenge(secret, 1, -time.Second) // already expired
	c := Solve(ch.Challenge, 1)
	if err := Verify(secret, Solution{Token: ch.Token, Counter: c}, 1); err != ErrExpired {
		t.Fatalf("want ErrExpired, got %v", err)
	}
}

func TestJSReferenceSolution(t *testing.T) {
	// Cross-implementation vector: the JS client in pow.js produces counter 2510
	// for this challenge at difficulty 3. If this test fails, Go and JS disagree.
	const challenge = "00000000000000000000000000000000.9999999999"
	const want = 2510
	if got := Solve(challenge, 3); got != want {
		t.Fatalf("Solve = %d, JS client yields %d", got, want)
	}
	if !Solved(challenge, want, 3) {
		t.Fatal("reference solution does not satisfy difficulty")
	}
}
