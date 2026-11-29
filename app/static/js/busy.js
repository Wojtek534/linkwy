// @ts-check
// static/js/busy.js — marks the button that sent a form as busy until the page it asked for arrives.
// Written by: hand.
// Read by: static/js/app.js.

// A form says which button sent it; that button shows its spinner and takes no second press.
document.addEventListener("submit", (event) => {
  const button = event.submitter;
  if (button instanceof HTMLButtonElement) {
    button.setAttribute("aria-busy", "true");
  }
});

// A page the browser brings back from its own store was left with its button busy: it is at rest again.
window.addEventListener("pageshow", () => {
  for (const button of document.querySelectorAll('form button[aria-busy="true"]')) {
    button.removeAttribute("aria-busy");
  }
});
