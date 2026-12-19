// A complete, single-file proof-of-work web form backed by an in-memory store.
//
// Everything is here: the HTML page (including the JavaScript that solves the
// challenge in the browser) and the Go server. The only external piece is the
// pow library; no database or Redis server is needed.
//
// Run:
//
//	go run ./example
//	# then open http://localhost:8080
//
// The built-in pow.MemoryStore makes each challenge single-use for a single
// process; for multiple instances behind a load balancer, use a shared store
// (Redis, a database, ...) via the one-method pow.Store interface.
package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/PatrickSocha/proof-of-work-go"
)

var secret = []byte("change-me-to-a-long-random-secret")

// difficulty for both minting and verification.
var difficulty = pow.Medium

func main() {
	store := pow.NewMemoryStore()
	defer store.Close()
	log.Print("single-use mode: each challenge can be redeemed once")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(page))
	})

	http.HandleFunc("/challenge", func(w http.ResponseWriter, r *http.Request) {
		ch, err := pow.NewChallenge(secret, difficulty, 5*time.Minute)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ch) // {challenge, token, difficulty}
	})

	http.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		counter, _ := strconv.ParseUint(r.FormValue("pow_counter"), 10, 64)
		sol := pow.Solution{Token: r.FormValue("pow_token"), Counter: counter}

		if err := pow.VerifyWithStore(secret, sol, difficulty, store); err != nil {
			code := http.StatusBadRequest
			if errors.Is(err, pow.ErrAlreadyUsed) {
				code = http.StatusConflict
			}
			http.Error(w, "rejected: "+err.Error(), code)
			return
		}
		w.Write([]byte("accepted: proof of work verified\n"))
	})

	log.Println("listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// page is the entire front end: a form plus the JS that solves the challenge on
// submit. The solver brute-forces a counter until SHA256(challenge:counter) has
// `difficulty` leading zero hex characters.
const page = `<!doctype html>
<meta charset="utf-8">
<title>proof of work demo</title>
<style>
  body { font-family: system-ui, sans-serif; max-width: 32rem; margin: 4rem auto; }
  input[type=text] { width: 100%; padding: .5rem; font-size: 1rem; }
  button { margin-top: 1rem; padding: .5rem 1rem; font-size: 1rem; }
  #status { margin-top: 1rem; color: #666; }
</style>

<h1>Proof of work</h1>
<form id="form" action="/submit" method="post">
  <input type="hidden" name="pow_token">
  <input type="hidden" name="pow_counter">
  <input type="text" name="message" placeholder="type something" autofocus>
  <button>Submit</button>
</form>
<p id="status"></p>

<script>
// SHA-256 via WebCrypto, returned as lowercase hex.
async function sha256Hex(text) {
  const buf = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(text));
  return [...new Uint8Array(buf)].map(b => b.toString(16).padStart(2, "0")).join("");
}

// Find the smallest counter such that SHA256(challenge + ":" + counter) begins
// with <difficulty> zero hex characters. Yields to the UI every 5000 tries.
async function solve(challenge, difficulty) {
  for (let counter = 0; ; counter++) {
    const hex = await sha256Hex(challenge + ":" + counter);
    let ok = true;
    for (let i = 0; i < difficulty; i++) if (hex[i] !== "0") { ok = false; break; }
    if (ok) return counter;
    if (counter % 5000 === 4999) await new Promise(r => setTimeout(r, 0));
  }
}

const form = document.getElementById("form");
const status = document.getElementById("status");

// Fetch a challenge up front so the token is ready when the user submits.
let challenge = null;
fetch("/challenge").then(r => r.json()).then(ch => {
  challenge = ch;
  form.querySelector('[name="pow_token"]').value = ch.token;
});

form.addEventListener("submit", async (e) => {
  if (form.dataset.solved === "1") return; // already solved; let it post
  e.preventDefault();

  if (!challenge) { status.textContent = "still loading challenge…"; return; }

  status.textContent = "solving proof of work…";
  const started = performance.now();
  const counter = await solve(challenge.challenge, challenge.difficulty);
  status.textContent = "solved in " + Math.round(performance.now() - started) + " ms";

  form.querySelector('[name="pow_counter"]').value = counter;
  form.dataset.solved = "1";
  form.requestSubmit ? form.requestSubmit() : form.submit();
});
</script>`
