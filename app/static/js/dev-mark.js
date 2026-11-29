// @ts-check
// static/js/dev-mark.js — writes one check's result on the development page that lists the checks.
// Written by: hand.
// Read by: static/js/dev-scripts.js.

/**
 * marks the row of a check as passed or failed, with a word a reader sees and an attribute a test reads
 * @param {string} name the check's name, as its row carries it in `data-probe`
 * @param {boolean} passed whether the check passed
 * @param {string} [detail] what failed, where there is more to say
 * @returns {void}
 */
export function mark(name, passed, detail) {
  const row = document.querySelector(`[data-probe="${name}"]`);
  if (!(row instanceof HTMLElement)) {
    return;
  }
  row.dataset.result = passed ? "ok" : "failed";
  const state = row.querySelector("[data-probe-state]");
  if (state instanceof HTMLElement) {
    state.textContent = detail === undefined ? (passed ? "works" : "failed") : `failed: ${detail}`;
  }
}
