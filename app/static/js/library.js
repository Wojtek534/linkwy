// @ts-check
// static/js/library.js — sets a list's display mode and shows or hides the detail pane, keeping both in the browser; opens an item in the pane from its row at desktop width, closes the pane, and ticks every row from the list's head.
// Written by: hand.
// Read by: static/js/app.js; templates/components/library.gohtml, librarybar.gohtml, row.gohtml and pane.gohtml name its hooks, and templates/layouts/app.gohtml the pane's column.

import { keep, kept } from "./storage.js";

const DESKTOP = "(width >= 48rem)"; // the widths at which a row opens the pane; below, it opens the item's page
const ROW = "[data-row]"; // a link's or a note's row
const MODES = ["headlines", "list", "cards"]; // the display modes a list has
const MODE_KEY = "lw-library-mode-"; // before a source's name: the display mode the user chose for that source
const PANE_KEY = "lw-pane-shown"; // "true" where the user left the detail pane shown

/**
 * sets a list's display mode, and checks it in the bar that stands over the list
 * @param {HTMLElement} list the list
 * @param {string} mode the mode
 * @returns {void}
 */
function setMode(list, mode) {
  list.dataset.mode = mode;
  for (const option of document.querySelectorAll(`[data-library-bar="${list.id}"] [data-part="modes"] input`)) {
    if (option instanceof HTMLInputElement) {
      option.checked = option.value === mode;
    }
  }
}

/**
 * the column a pane's region stands in — what Details shows and hides — or the region itself where it has none
 * @param {HTMLElement} region the region
 * @returns {HTMLElement}
 */
function paneColumn(region) {
  const column = region.closest("[data-pane]");
  return column instanceof HTMLElement ? column : region;
}

/**
 * shows the detail pane's column or hides it, says so on the button that does, and keeps the choice
 * @param {HTMLElement} column the column
 * @param {boolean} shown whether it is to be shown
 * @returns {void}
 */
function showPane(column, shown) {
  column.hidden = !shown;
  for (const button of document.querySelectorAll(`[data-pane-toggle="${column.id}"]`)) {
    button.setAttribute("aria-pressed", String(shown));
  }
  keep(PANE_KEY, String(shown));
}

// A list opens in the mode its user chose for its source, and the pane's column as its user left it.
for (const list of document.querySelectorAll("[data-library][data-source]")) {
  const mode = list instanceof HTMLElement ? kept(MODE_KEY + list.dataset.source) : null;
  if (list instanceof HTMLElement && mode !== null && MODES.includes(mode)) {
    setMode(list, mode);
  }
}
for (const button of document.querySelectorAll("[data-pane-toggle]")) {
  const column = button instanceof HTMLElement ? document.getElementById(button.dataset.paneToggle ?? "") : null;
  if (column !== null && kept(PANE_KEY) === "true") {
    showPane(column, true);
  } else if (column !== null) {
    button.setAttribute("aria-pressed", String(!column.hidden));
  }
}

/**
 * the region a list shows its pane in, where the list has one and the window is wide enough
 * @param {Element} row a row of the list
 * @returns {HTMLElement | null}
 */
function paneRegion(row) {
  const list = row.closest("[data-library]");
  const selector = list instanceof HTMLElement ? list.dataset.paneTarget : undefined;
  if (selector === undefined || !window.matchMedia(DESKTOP).matches) {
    return null;
  }
  const region = document.querySelector(selector);
  return region instanceof HTMLElement ? region : null;
}

/**
 * marks one row of a list as the item open in the pane, or none
 * @param {Element | null} list the list
 * @param {Element | null} current the row to mark
 * @returns {void}
 */
function markCurrent(list, current) {
  if (list === null) {
    return;
  }
  for (const row of list.querySelectorAll(ROW)) {
    if (row === current) {
      row.setAttribute("aria-current", "true");
    } else {
      row.removeAttribute("aria-current");
    }
  }
}

/**
 * empties a pane's region, unmarks its row, and hands the focus back to the row's name
 * @param {HTMLElement} region the region the pane stands in
 * @returns {void}
 */
function closePane(region) {
  const list = document.querySelector(`[data-library][data-pane-target="#${region.id}"]`);
  const current = list?.querySelector(`${ROW}[aria-current="true"] [data-part="name"]`);
  region.replaceChildren();
  const column = paneColumn(region);
  if (column !== region) {
    showPane(column, false);
  }
  markCurrent(list ?? null, null);
  if (current instanceof HTMLElement) {
    current.focus();
  }
}

// A press on a row, outside its own controls, opens the item in the pane; a press with a key held, or at phone
// width, follows the name to the item's page.
document.addEventListener("click", (event) => {
  const target = event.target;
  if (!(target instanceof Element) || event.defaultPrevented) {
    return;
  }
  const close = target.closest("[data-pane-close]");
  const region = close?.closest("[data-pane-region]");
  if (region instanceof HTMLElement) {
    closePane(region);
    return;
  }
  const toggle = target.closest("[data-pane-toggle]");
  const column = toggle instanceof HTMLElement ? document.getElementById(toggle.dataset.paneToggle ?? "") : null;
  if (column !== null) {
    showPane(column, column.hidden !== false);
    return;
  }
  const row = target.closest(ROW);
  if (
    !(row instanceof HTMLElement) ||
    row.dataset.pane === undefined ||
    target.closest('input, button, summary, details, a:not([data-part="name"])')
  ) {
    return;
  }
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
    return;
  }
  const into = paneRegion(row);
  if (into === null) {
    return;
  }
  event.preventDefault();
  markCurrent(row.closest("[data-library]"), row);
  showPane(paneColumn(into), true);
  htmx.ajax("GET", row.dataset.pane, { target: into, swap: "innerHTML" }).then(() => {
    const title = into.querySelector('[data-part="title"]');
    if (title instanceof HTMLElement) {
      title.focus();
    }
  });
});

// Escape closes the pane the focus is in, unless a dropdown or a dialog inside it is open: Escape is theirs first.
document.addEventListener("keydown", (event) => {
  const target = event.target;
  if (event.key !== "Escape" || !(target instanceof Element) || target.closest("details[open], dialog[open]")) {
    return;
  }
  const region = target.closest("[data-pane-region]");
  if (region instanceof HTMLElement && region.childElementCount > 0) {
    event.preventDefault();
    closePane(region);
  }
});

// A mode chosen in a list's bar is the list's from then on, for its source. The box in a list's head ticks or
// clears every row of the list.
document.addEventListener("change", (event) => {
  const box = event.target;
  const bar = box instanceof HTMLInputElement ? box.closest("[data-library-bar]") : null;
  const barList = bar instanceof HTMLElement ? document.getElementById(bar.dataset.libraryBar ?? "") : null;
  if (box instanceof HTMLInputElement && barList !== null && MODES.includes(box.value)) {
    setMode(barList, box.value);
    if (barList.dataset.source !== undefined) {
      keep(MODE_KEY + barList.dataset.source, box.value);
    }
    return;
  }
  if (!(box instanceof HTMLInputElement) || !box.matches("[data-select-all]")) {
    return;
  }
  const list = box.closest("[data-library]");
  for (const row of list?.querySelectorAll(`${ROW} [data-part="select"] input`) ?? []) {
    if (row instanceof HTMLInputElement) {
      row.checked = box.checked;
    }
  }
});
