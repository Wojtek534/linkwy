// @ts-check
// static/js/clipboard.js — copies a clipboard component's value with one press, and says that it did, or that it could not.
// Written by: hand.
// Read by: static/js/app.js; templates/components/clipboard.gohtml names its hooks.

const CLIPBOARD_SHOWN_MS = 2000; // how long the word that it copied stays

document.addEventListener("click", (event) => {
  const button = event.target instanceof Element ? event.target.closest("[data-clipboard-value]") : null;
  const done = button?.closest("[data-clipboard]")?.querySelector('[data-part="done"]');
  if (!(button instanceof HTMLElement) || !(done instanceof HTMLElement)) {
    return;
  }
  const say = (/** @type {string} */ words) => {
    done.textContent = words;
    setTimeout(() => {
      done.textContent = "";
    }, CLIPBOARD_SHOWN_MS);
  };
  navigator.clipboard.writeText(button.dataset.clipboardValue ?? "").then(
    () => {
      say("Copied");
    },
    () => {
      say("Could not copy: select it and copy it by hand");
    },
  );
});
