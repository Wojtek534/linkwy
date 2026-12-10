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
