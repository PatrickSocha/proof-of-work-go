# Proof of Work in Go with JS helper for web forms.

It seems we can't have anything nice these days, so here's a little POW library 
in Go with a little JS that you can use with various memory store options.

<center>
    <img width="640" height="640" alt="image" src="https://github.com/user-attachments/assets/348ceca6-5730-4ec5-b6b0-a6796aa4fd74" />
</center>


Server issues an HMAC-signed challenge; the browser brute-forces a counter
until `SHA256(challenge:counter)` has `difficulty` leading zero hex chars;
the server re-hashes to verify. Stateless by default - just a shared secret.
Pass an optional `Store` to make each challenge single-use.

Go 1.21+, stdlib only in the core package.

```go
import "https://github.com/PatrickSocha/proof-of-work-go"
```

## Server

```go
var secret = []byte(os.Getenv("POW_SECRET")) // keep it long and random
var difficulty = pow.Medium // used for both minting and verification

func handleChallenge(w http.ResponseWriter, r *http.Request) {
    ch, _ := pow.NewChallenge(secret, difficulty, 5*time.Minute)
    json.NewEncoder(w).Encode(ch) // {challenge, token, difficulty}
}

func handleSubmit(w http.ResponseWriter, r *http.Request) {
    sol := pow.Solution{
        Token:   r.FormValue("pow_token"),
        Counter: parseUint(r.FormValue("pow_counter")),
    }
    if err := pow.Verify(secret, sol, difficulty); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    w.Write([]byte("accepted\n"))
}
```

Verify is stateless: no database, no session, works across restarts and load
balancers. A valid token *can be replayed* until it expires, so add a store to
prevent that.

## Single-use challenges

`pow.MemoryStore` (single process only) ships with the package:

```go
store := pow.NewMemoryStore()
defer store.Close()
pow.VerifyWithStore(secret, sol, difficulty, store) // ErrAlreadyUsed on replay
```

For multiple instances, implement the one-method `Store` interface with any
atomic backend, e.g. Redis `SET NX EX`:

```go
type Store interface {
    // Redeem records that token was used; ok=false if already used.
    // Must be atomic: two concurrent submits can't both win.
    Redeem(token string, ttl time.Duration) (ok bool, err error)
}
```

## Browser

Serve `pow.js` at the site root (zero dependencies, WebCrypto):

```html
<form id="f" action="/submit" method="post">
  <input type="hidden" name="pow_token">
  <input type="hidden" name="pow_counter">
  <input name="message"><button>Submit</button>
</form>
<script src="pow.js"></script>
<script>
fetch("/challenge").then(r => r.json()).then(ch => {
  document.querySelector('[name="pow_token"]').value = ch.token;
  attachPow(document.getElementById("f"), ch.challenge, ch.difficulty);
});
</script>
```

Or solve directly: `const counter = await pow.solve(challenge, difficulty);`

## Difficulty

Each step multiplies the work by 16. Presets: `Easy` (4, ~65k hashes, under a
second), `Medium` (5, ~1M, a few seconds), `Painful` (6, ~16M, about a minute).

## Notes

- A runnable example (HTML + JS + Go server) is in `example/main.go`:
  `go run ./example`
- The challenge HMAC only protects integrity; anyone with the secret can forge
  challenges.
- This deters casual automated spam, not GPU farms 🥲
