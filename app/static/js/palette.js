// @ts-check
// static/js/palette.js — opens the search palette with ⌘K or Ctrl+K and from the sidebar's search, walks its results by keys, and opens the one chosen.
// Written by: hand.
// Read by: static/js/app.js; templates/components/palette.gohtml and sidebar.gohtml name its hooks.

const RESULT = '[role="option"]'; // a result of the palette
const MAC = /Mac|iPhone|iPad/.test(navigator.userAgent); // the device writes the shortcut with ⌘

/**
 * opens a palette, empties nothing, and puts the focus in its field
 * @param {HTMLDialogElement} palette the palette
 * @returns {void}
 */
function openPalette(palette) {
  if (!palette.open) {
    palette.showModal();
  }
  const field = palette.querySelector('input[type="search"]');
  if (field instanceof HTMLInputElement) {
    field.focus();
    field.select();
  }
}

/**
 * marks one result as the one Enter opens, tells the field which, and brings it into view
 * @param {HTMLDialogElement} palette the palette
 * @param {Element | null} chosen the result to mark, or none
 * @returns {void}
 */
function choose(palette, chosen) {
  for (const result of palette.querySelectorAll(RESULT)) {
    result.setAttribute("aria-selected", String(result === chosen));
  }
  const field = palette.querySelector('input[type="search"]');
  if (field instanceof HTMLInputElement) {
    if (chosen === null) {
      field.removeAttribute("aria-activedescendant");
    } else {
      field.setAttribute("aria-activedescendant", chosen.id);
    }
  }
  chosen?.scrollIntoView({ block: "nearest" });
}

// The device's own shortcut is written beside the sidebar's search.
if (MAC) {
  for (const shortcut of document.querySelectorAll("[data-shortcut]")) {
    shortcut.textContent = "⌘K";
  }
}

document.addEventListener("keydown", (event) => {
  // ⌘K or Ctrl+K opens the page's palette from anywhere.
  if (event.key.toLowerCase() === "k" && (MAC ? event.metaKey : event.ctrlKey) && !event.altKey && !event.shiftKey) {
    const palette = document.querySelector("dialog[data-palette]");
    if (palette instanceof HTMLDialogElement) {
      event.preventDefault();
      openPalette(palette);
    }
    return;
  }
  const field = event.target;
  const palette = field instanceof Element ? field.closest("dialog[data-palette]") : null;
  if (!(palette instanceof HTMLDialogElement) || !(field instanceof HTMLInputElement)) {
    return;
  }
  if (event.key === "Escape") {
    event.preventDefault();
    palette.close();
    return;
  }
  const results = [...palette.querySelectorAll(RESULT)];
  const at = results.findIndex((result) => result.getAttribute("aria-selected") === "true");
  if (event.key === "ArrowDown" || event.key === "ArrowUp") {
    event.preventDefault();
    if (results.length > 0) {
      const step = event.key === "ArrowDown" ? 1 : -1;
      choose(palette, results[(at + step + results.length) % results.length] ?? null);
    }
  } else if (event.key === "Enter") {
    event.preventDefault();
    const chosen = results[at] ?? results[0];
    if (chosen instanceof HTMLAnchorElement) {
      chosen.click();
    }
  }
});

document.addEventListener("click", (event) => {
  const target = event.target;
  if (!(target instanceof Element)) {
    return;
  }
  // A press on the palette itself, outside its window, closes it.
  if (target instanceof HTMLDialogElement && target.matches("[data-palette]")) {
    target.close();
    return;
  }
  const opener = target.closest("[data-palette-open]");
  const palette = opener instanceof HTMLElement ? document.getElementById(opener.dataset.paletteOpen ?? "") : null;
  if (palette instanceof HTMLDialogElement) {
    openPalette(palette);
  }
});

// New results come with the first of them marked, so Enter opens it.
document.body.addEventListener("htmx:afterSwap", (event) => {
  const palette = event.target instanceof Element ? event.target.closest("dialog[data-palette]") : null;
  if (palette instanceof HTMLDialogElement) {
    choose(palette, palette.querySelector(RESULT));
  }
});

/** @type {WeakMap<HTMLInputElement, number>} */
const revisions = new WeakMap();
/** @type {WeakMap<XMLHttpRequest, {field: HTMLInputElement, revision: number}>} */
const requests = new WeakMap();

/** Sets the existing palette field's debounce before htmx processes it.
 * @returns {void}
 */
function preparePalettes() {
  for (const field of document.querySelectorAll('dialog[data-palette] input[type="search"]')) {
    if (field instanceof HTMLInputElement) {
      field.setAttribute("hx-trigger", "input changed delay:200ms, search");
    }
  }
}
preparePalettes();
document.body.addEventListener("htmx:afterSwap", preparePalettes);

/** Reads only the request facts this module needs from an htmx event.
 * @param {Event} event the htmx event
 * @returns {{xhr: XMLHttpRequest, elt: Element} | null} checked facts
 */
function requestOf(event) {
  if (!(event instanceof CustomEvent)) {
    return null;
  }
  /** @type {unknown} */
  const detail = event.detail;
  if (typeof detail !== "object" || detail === null || !("xhr" in detail) || !("elt" in detail)) {
    return null;
  }
  if (!(detail.xhr instanceof XMLHttpRequest) || !(detail.elt instanceof Element)) {
    return null;
  }
  return { xhr: detail.xhr, elt: detail.elt };
}

document.addEventListener("input", (event) => {
  const field = event.target;
  if (!(field instanceof HTMLInputElement) || !field.closest("dialog[data-palette]")) {
    return;
  }
  revisions.set(field, (revisions.get(field) ?? 0) + 1);
  field.removeAttribute("aria-activedescendant");
  const results = document.getElementById(field.getAttribute("aria-controls") ?? "");
  if (results) {
    const hint = document.createElement("p");
    hint.dataset.part = "hint";
    hint.setAttribute("role", "status");
    hint.textContent = field.value.trim() ? "Searching…" : "Type a word of a name, a description or an address.";
    results.replaceChildren(hint);
  }
});

document.body.addEventListener("htmx:beforeRequest", (event) => {
  const request = requestOf(event);
  const field = request?.elt;
  if (request && field instanceof HTMLInputElement && field.closest("dialog[data-palette]")) {
    requests.set(request.xhr, { field, revision: revisions.get(field) ?? 0 });
  }
});

// A response becomes stale as soon as the user types again, even before the next request has started.
document.body.addEventListener("htmx:beforeSwap", (event) => {
  const request = requestOf(event);
  const sent = request ? requests.get(request.xhr) : null;
  if (sent && sent.revision !== (revisions.get(sent.field) ?? 0)) {
    event.preventDefault();
  }
});

for (const button of document.querySelectorAll('[data-hook="shortcuts"]')) {
  const sheet = document.querySelector("[data-shortcut-sheet]");
  if (button instanceof HTMLButtonElement && sheet instanceof HTMLDialogElement) {
    button.hidden = false;
    button.addEventListener("click", () => sheet.showModal());
  }
}
