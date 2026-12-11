// @ts-check
// static/js/note.js — swaps a note between reading and editing with Ctrl+E, or ⌘E on a Mac, and writes that shortcut as the device does.
// Written by: hand.
// Read by: static/js/app.js; templates/components/note.gohtml names its hooks.

document.addEventListener("click", (event) => {
  const button = event.target instanceof Element ? event.target.closest("[data-editor-choice]") : null;
  if (!(button instanceof HTMLButtonElement)) {
    return;
  }
  const frame = button.closest("[data-note]")?.querySelector("[data-editor]");
  frame?.dispatchEvent(new CustomEvent("editor-mode", { detail: button.dataset.editorChoice }));
  const menu = button.closest("details");
  if (menu instanceof HTMLDetailsElement) {
    menu.open = false;
    menu.querySelector("summary")?.focus();
  }
});

const NOTE_MAC = /Mac|iPhone|iPad/.test(navigator.userAgent); // the device writes the shortcut with ⌘

if (NOTE_MAC) {
  for (const shortcut of document.querySelectorAll("[data-shortcut-edit]")) {
    shortcut.textContent = "⌘E";
  }
}

document.addEventListener("keydown", (event) => {
  if (
    event.key.toLowerCase() !== "e" ||
    !(NOTE_MAC ? event.metaKey : event.ctrlKey) ||
    event.altKey ||
    event.shiftKey
  ) {
    return;
  }
  const toggle = document.querySelector("[data-note-toggle]");
  if (toggle instanceof HTMLAnchorElement) {
    event.preventDefault();
    toggle.click();
  }
});

const PREVIEW_DELAY = 150; // coalesce typing before asking the existing Markdown renderer
const PREVIEW_NOTE = document.querySelector("[data-note][data-view=editing]:not([data-stylesheet])");
const PREVIEW_BUTTON = PREVIEW_NOTE?.querySelector("[data-note-preview]");
const PREVIEW_FORM = PREVIEW_NOTE?.querySelector("form[data-note-save]");
const PREVIEW_PANE = document.querySelector("[data-pane]");
const PREVIEW_REGION = PREVIEW_PANE?.querySelector("[data-pane-region]");
let previewTimer = 0;
let previewReading = false;
let previewFocusTab = false;

/** Cancels pending and running previews before a later edit or a closed pane can be overwritten.
 * @returns {void}
 */
function cancelPreview() {
  window.clearTimeout(previewTimer);
  PREVIEW_FORM?.dispatchEvent(new CustomEvent("htmx:abort", { bubbles: true, detail: {} }));
}

/** Updates only an open reading view; Details keeps its usual saved facts and pickers.
 * @param {boolean} immediate whether the preview was explicitly opened
 * @returns {void}
 */
function preview(immediate = false) {
  cancelPreview();
  if (!(PREVIEW_PANE instanceof HTMLElement) || PREVIEW_PANE.hidden || !PREVIEW_FORM) {
    return;
  }
  if (!immediate && !previewReading) {
    return;
  }
  previewTimer = window.setTimeout(
    () => {
      PREVIEW_FORM.dispatchEvent(new Event("note-preview", { bubbles: true }));
    },
    immediate ? 0 : PREVIEW_DELAY,
  );
}

PREVIEW_BUTTON?.addEventListener("click", () => {
  if (!(PREVIEW_PANE instanceof HTMLElement)) {
    return;
  }
  const open = PREVIEW_PANE.hidden;
  cancelPreview();
  PREVIEW_PANE.hidden = !open;
  PREVIEW_BUTTON.setAttribute("aria-pressed", String(open));
  if (open) {
    previewReading = true;
    preview(true);
  }
});
PREVIEW_NOTE?.addEventListener("input", () => {
  previewFocusTab = false;
  preview();
});
document.addEventListener("pane-read", () => {
  previewReading = true;
  previewFocusTab = true;
  preview(true);
});
document.body.addEventListener("htmx:afterSwap", (event) => {
  if (event.target === PREVIEW_REGION && previewFocusTab) {
    const tab = PREVIEW_REGION?.querySelector('[data-pane-tabs] [aria-current="page"]');
    if (tab instanceof HTMLElement) {
      tab.focus();
    }
    previewFocusTab = false;
  }
});
document.addEventListener("pane-tab", () => {
  previewReading = !!PREVIEW_REGION?.querySelector('[data-part="reading"]');
  preview();
});
document.addEventListener("pane-closed", () => {
  cancelPreview();
  PREVIEW_BUTTON?.setAttribute("aria-pressed", "false");
  if (PREVIEW_BUTTON instanceof HTMLElement) {
    PREVIEW_BUTTON.focus();
  }
});

// A failed preview stays visible as words; editing and saving continue independently.
document.body.addEventListener("htmx:responseError", previewFailed);
document.body.addEventListener("htmx:sendError", previewFailed);
document.body.addEventListener("htmx:timeout", previewFailed);

/** Keeps a failed preview visible while the next edit or open can retry it.
 * @param {Event} event the failed request
 * @returns {void}
 */
function previewFailed(event) {
  if (event.target !== PREVIEW_FORM || !PREVIEW_REGION) {
    return;
  }
  const message = document.createElement("p");
  message.setAttribute("role", "status");
  message.textContent = "Preview could not be updated. Edit the note or reopen Preview to try again.";
  PREVIEW_REGION.replaceChildren(message);
}
