// Minimal browser proof-of-work client. No dependencies.
// Usage:
//   const counter = await pow.solve(challenge, difficulty);
//   // then submit `counter` together with the challenge's token.

const pow = (() => {
  // SHA-256 via WebCrypto, returns lowercase hex.
  async function sha256Hex(text) {
    const buf = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(text));
    return [...new Uint8Array(buf)].map(b => b.toString(16).padStart(2, "0")).join("");
  }

  function hasLeadingZeros(hex, difficulty) {
    for (let i = 0; i < difficulty; i++) if (hex[i] !== "0") return false;
    return true;
  }

  // Brute-force a counter for "challenge:counter" until the SHA-256 digest has
  // `difficulty` leading zero hex characters. Yields to the UI every 5000 tries.
  async function solve(token, difficulty) {
    for (let counter = 0; ; counter++) {
      const hex = await sha256Hex(token + ":" + counter);
      if (hasLeadingZeros(hex, difficulty)) return counter;
      if (counter % 5000 === 4999) await new Promise(r => setTimeout(r, 0));
    }
  }

  return { sha256Hex, solve };
})();

// Optional: attach to a form with <input name="pow_token"> and
// <input name="pow_counter"> fields, solving on submit.
function attachPow(form, token, difficulty) {
  form.addEventListener("submit", async (e) => {
    if (form.dataset.powDone === "1") return; // already solved, let it through
    e.preventDefault();
    const counter = await pow.solve(token, difficulty);
    form.querySelector('[name="pow_counter"]').value = counter;
    form.dataset.powDone = "1";
    form.requestSubmit ? form.requestSubmit() : form.submit();
  });
}

if (typeof module !== "undefined") module.exports = { pow, attachPow };
