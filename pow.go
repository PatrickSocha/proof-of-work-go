// Package pow implements a minimal proof-of-work challenge/response scheme for
// web forms. The server issues an HMAC-signed, time-limited challenge; the
// browser brute-forces a counter until SHA256(challenge:counter) has enough
// leading zero hex characters; the server re-hashes to verify.
//
// Verification is stateless by default: it needs only the shared secret. An
// optional Store can be supplied to make each challenge single-use.
package pow

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrMalformed is returned when a challenge or solution cannot be parsed.
	ErrMalformed = errors.New("pow: malformed input")
	// ErrExpired is returned when the challenge's timestamp is too old.
	ErrExpired = errors.New("pow: challenge expired")
	// ErrBadSignature is returned when the challenge HMAC does not verify.
	ErrBadSignature = errors.New("pow: bad challenge signature")
	// ErrUnsolved is returned when the submitted counter does not meet difficulty.
	ErrUnsolved = errors.New("pow: proof of work not satisfied")
	// ErrAlreadyUsed is returned when a single-use token was redeemed twice.
	ErrAlreadyUsed = errors.New("pow: challenge already used")
)

type Difficulty int

// Difficulty presets: the number of leading zero hex characters required in
// the SHA256 digest. Each increment roughly multiplies the work by 16.
const (
	// Difficulty is the number of leading zero hex characters required in the
	// SHA256 digest. Each increment roughly multiplies the work by 16.
	// Easy: ~65k hashes, under a second in a browser.
	Easy Difficulty = 4
	// Medium: ~1M hashes, a few seconds in a browser.
	Medium Difficulty = 5
	// Painful: ~16M hashes, about a minute in a browser.
	Painful Difficulty = 6
)

// Challenge is what the server hands to the browser. Challenge is the string
// the browser hashes (as "challenge:counter"); Token is the signed envelope the
// browser echoes back unchanged.
type Challenge struct {
	Challenge  string `json:"challenge"`  // string the browser must hash
	Token      string `json:"token"`      // signed envelope, echoed back
	Difficulty int    `json:"difficulty"` // leading zero hex chars required
}

// Solution is what the browser submits back.
type Solution struct {
	Token   string `json:"token"`
	Counter uint64 `json:"counter"`
}

// Format returns the string the browser must hash: "challenge:counter".
func Format(challenge string, counter uint64) string {
	return challenge + ":" + strconv.FormatUint(counter, 10)
}

// Hash returns the lowercase hex SHA256 of "challenge:counter".
func Hash(challenge string, counter uint64) string {
	sum := sha256.Sum256([]byte(Format(challenge, counter)))
	return hex.EncodeToString(sum[:])
}

// Solved reports whether the hash of challenge:counter has at least `difficulty`
// leading zero hex characters.
func Solved(challenge string, counter uint64, difficulty Difficulty) bool {
	h := Hash(challenge, counter)
	for i := 0; i < int(difficulty); i++ {
		if i >= len(h) || h[i] != '0' {
			return false
		}
	}
	return true
}

// Solve brute-forces a counter for the given challenge. Useful for tests and
// for CLI clients; browsers do the same loop in JavaScript.
func Solve(challenge string, difficulty Difficulty) uint64 {
	for c := uint64(0); ; c++ {
		if Solved(challenge, c, difficulty) {
			return c
		}
	}
}

// Store tracks redeemed challenges so each token can be used only once. It is
// optional: if you never pass a Store, Verify behaves statelessly (TTL only).
type Store interface {
	// Redeem atomically records that token was used. It returns ok=false if the
	// token was already redeemed. ttl is how long the record must be kept (at
	// least the challenge's remaining lifetime).
	Redeem(token string, ttl time.Duration) (ok bool, err error)
}

// NewChallenge creates a fresh challenge signed with secret. ttl bounds how
// long the challenge stays valid.
func NewChallenge(secret []byte, difficulty Difficulty, ttl time.Duration) (Challenge, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return Challenge{}, err
	}
	exp := time.Now().Add(ttl).Unix()
	payload := hex.EncodeToString(raw) + "." + strconv.FormatInt(exp, 10)
	sig := sign(secret, payload)
	return Challenge{
		Challenge:  payload,
		Token:      payload + "." + sig,
		Difficulty: int(difficulty),
	}, nil
}

// Verify checks a solution against the secret. It returns nil if the proof is
// valid, otherwise one of the package errors. It is stateless: a valid token
// may be redeemed more than once until it expires. Use VerifyWithStore to make
// each challenge single-use.
func Verify(secret []byte, sol Solution, difficulty Difficulty) error {
	return VerifyWithStore(secret, sol, difficulty, nil)
}

// VerifyWithStore is like Verify but, when store is non-nil, also enforces that
// each challenge is redeemed at most once and returns ErrAlreadyUsed otherwise.
func VerifyWithStore(secret []byte, sol Solution, difficulty Difficulty, store Store) error {
	parts := strings.Split(sol.Token, ".")
	if len(parts) != 3 {
		return ErrMalformed
	}
	payload := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(parts[2]), []byte(sign(secret, payload))) {
		return ErrBadSignature
	}
	exp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return ErrMalformed
	}
	if time.Now().Unix() > exp {
		return ErrExpired
	}
	if !Solved(payload, sol.Counter, difficulty) {
		return ErrUnsolved
	}
	if store != nil {
		remaining := time.Duration(exp-time.Now().Unix()) * time.Second
		ok, err := store.Redeem(payload, remaining)
		if err != nil {
			return err
		}
		if !ok {
			return ErrAlreadyUsed
		}
	}
	return nil
}

func sign(secret []byte, payload string) string {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte(payload))
	return hex.EncodeToString(m.Sum(nil))
}

// String renders a challenge for logs/debugging.
func (c Challenge) String() string {
	return fmt.Sprintf("pow.Challenge{difficulty:%d}", c.Difficulty)
}
