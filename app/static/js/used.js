// @ts-check
// static/js/used.js — tells the app that a link was opened, so its list can show what was used last.
// Written by: hand.
// Read by: static/js/app.js; templates/components/link.gohtml and templates/components/pane.gohtml name its hooks.

const USED_TIMEOUT_MS = 5000; // how long the telling may take; the link has opened by then either way

// A press on a link that names where to tell it, with any button that opens it: the telling never holds the
// link back, and a telling that fails is left — the list is then a press behind, and nothing else is.
document.addEventListener("click", async (event) => {
  const link = event.target instanceof Element ? event.target.closest("[data-used]") : null;
  if (!(link instanceof HTMLElement) || link.dataset.used === undefined) {
    return;
  }
  try {
    await fetch(link.dataset.used, {
      method: "POST",
      headers: { "X-Csrf-Token": link.dataset.usedToken ?? "" },
      keepalive: true,
      signal: AbortSignal.timeout(USED_TIMEOUT_MS),
    });
  } catch {
    // The link opened; that its opening was not recorded changes nothing its user sees now.
  }
});
