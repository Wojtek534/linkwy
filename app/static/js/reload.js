// @ts-check
// static/js/reload.js — asks for the page again while it says something is on its way, a few times and no more.
// Written by: hand.
// Read by: static/js/app.js; templates/components/message.gohtml names its hook.

const RELOAD_TRIES = 8; // how often one page is asked for again before its reader is left to do it
const RELOAD_KEY = "linkwy.reload."; // the start of the key the tries of one address are counted under

/**
 * how often this address was asked for again in this tab, 0 where the browser keeps no count
 * @param {string} key the address's key
 * @returns {number}
 */
function tries(key) {
  try {
    return Number(window.sessionStorage.getItem(key) ?? "0");
  } catch {
    return RELOAD_TRIES; // a browser that keeps no count gets no reload: it could never stop
  }
}

// A message that waits for something names the seconds to wait; the page is then asked for again, and the
// count ends once the message is gone or the tries are spent.
const waiting = document.querySelector("[data-reload]");
const key = `${RELOAD_KEY}${location.pathname}`;
if (waiting instanceof HTMLElement) {
  const seconds = Number(waiting.dataset.reload);
  const tried = tries(key);
  if (seconds > 0 && tried < RELOAD_TRIES) {
    window.setTimeout(() => {
      try {
        window.sessionStorage.setItem(key, String(tried + 1));
      } catch {
        return;
      }
      location.reload();
    }, seconds * 1000);
  }
} else {
  try {
    window.sessionStorage.removeItem(key);
  } catch {
    // Nothing was counted, so nothing is left to clear.
  }
}
