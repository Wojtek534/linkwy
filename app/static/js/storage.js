// @ts-check
// static/js/storage.js — reads and writes the few choices the browser keeps, and goes on without them where the browser refuses.
// Written by: hand.
// Read by: static/js/library.js, static/js/mode.js, static/js/sidebar.js and static/js/tabbar.js.

/**
 * the value the browser keeps under a key, or null where it keeps none or refuses to say
 * @param {string} key the key
 * @returns {string | null}
 */
export function kept(key) {
  try {
    return window.localStorage.getItem(key);
  } catch {
    return null;
  }
}

/**
 * keeps a value under a key, where the browser lets it
 * @param {string} key the key
 * @param {string} value the value
 * @returns {void}
 */
export function keep(key, value) {
  try {
    window.localStorage.setItem(key, value);
  } catch {
    // A browser that keeps nothing still shows the choice until the page closes.
  }
}

/**
 * a finite kept dimension inside its declared limits, or its default
 * @param {string} key the dimension's key
 * @param {number} start the default
 * @param {number} low the lower limit
 * @param {number} high the upper limit
 * @returns {number}
 */
export function keptWidth(key, start, low, high) {
  const raw = kept(key);
  const value = raw === null || raw.trim() === "" ? Number.NaN : Number(raw);
  return Number.isFinite(value) ? Math.max(low, Math.min(high, value)) : start;
}
