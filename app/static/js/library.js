// @ts-check
// static/js/library.js — sets a list's display mode, and with Details whether a row opens its item in the detail pane, keeping both in the browser; shows the pane's column only while an item stands in it; opens an item in the pane from its row at desktop width, and closes the pane.
// Written by: hand.
// Read by: static/js/app.js; templates/components/library.gohtml, librarybar.gohtml, row.gohtml and pane.gohtml name its hooks, and templates/layouts/app.gohtml the pane's column.

import { keep, kept } from "./storage.js";

const DESKTOP = "(width >= 48rem)"; // the widths at which a row opens the pane; below, it opens the item's page
const ROW = "[data-row]"; // a link's or a note's row
const MODES = ["headlines", "list", "cards"]; // the display modes a list has
const MODE_KEY = "lw-library-mode-"; // before a source's name: the display mode the user chose for that source
const TAB_KEY = "lw-pane-tab"; // the last item view chosen in the pane
const PANE_KEY = "lw-pane-shown"; // "false" where the user turned Details off: a row then opens its item's page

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
 * whether a row opens its item in the detail pane: Details is on until its user turns it off
 * @returns {boolean}
 */
function opensInPane() {
  return kept(PANE_KEY) !== "false";
}

/**
 * turns Details on or off, says so on every button that does, and keeps the choice
 * @param {boolean} on whether a row is to open its item in the pane
 * @returns {void}
 */
function setDetails(on) {
  for (const button of document.querySelectorAll("[data-pane-toggle]")) {
    button.setAttribute("aria-pressed", String(on));
  }
  keep(PANE_KEY, String(on));
}

/**
 * shows the detail pane's column or hides it: it stands only while an item stands in it
 * @param {HTMLElement} column the column
 * @param {boolean} shown whether it is to be shown
 * @returns {void}
 */
function showPane(column, shown) {
  column.hidden = !shown;
}

// A list opens in the mode its user chose for its source, and Details as its user left it; the pane's column
// stays shut, since nothing is open in it yet.
for (const list of document.querySelectorAll("[data-library][data-source]")) {
  const mode = list instanceof HTMLElement ? kept(MODE_KEY + list.dataset.source) : null;
  if (list instanceof HTMLElement && mode !== null && MODES.includes(mode)) {
    setMode(list, mode);
  }
}
setDetails(opensInPane());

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
  setPaneAddress(null);
  region.replaceChildren();
  document.dispatchEvent(new Event("pane-closed"));
  const column = paneColumn(region);
  if (column !== region) {
    showPane(column, false);
  }
  markCurrent(list ?? null, null);
  if (current instanceof HTMLElement) {
    current.focus();
  }
}

/**
 * swaps the pane's tab and keeps a successful choice, returning focus to that tab
 * @param {HTMLAnchorElement} tab the requested view
 * @param {HTMLElement} region the pane's region
 * @returns {Promise<void>}
 */
async function switchPaneTab(tab, region) {
  const current = new URL(tab.href).searchParams.get("tab") === "read" ? "read" : "details";
  if (current === "read" && document.querySelector("[data-note-preview]")) {
    keep(TAB_KEY, current);
    document.dispatchEvent(new Event("pane-read"));
    return;
  }
  try {
    await htmx.ajax("GET", tab.href, { target: region, swap: "innerHTML" });
    keep(TAB_KEY, current);
    document.dispatchEvent(new Event("pane-tab"));
    const selected = region.querySelector('[data-pane-tabs] [aria-current="page"]');
    if (selected instanceof HTMLElement) {
      selected.focus();
    }
  } catch {
    tab.focus(); // The current view stays available when the request fails.
  }
}

// A press on a row, outside its own controls, opens the item in the pane and shows the pane's column; a press
// with a key held, at phone width or with Details off, follows the name to the item's page. A pane that does not
// load is shut again, so its row is not left marked beside an empty column.
document.addEventListener("click", async (event) => {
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
  // Details turned off shuts the pane, where an item stands in it.
  const toggle = target.closest("[data-pane-toggle]");
  const pane = toggle instanceof HTMLElement ? document.getElementById(toggle.dataset.paneToggle ?? "") : null;
  if (pane !== null) {
    const on = !opensInPane();
    setDetails(on);
    const open = pane.matches("[data-pane-region]") ? pane : pane.querySelector("[data-pane-region]");
    if (!on && open instanceof HTMLElement && open.childElementCount > 0) {
      closePane(open);
    }
    return;
  }
  const tab = target.closest("[data-pane-tabs] a");
  const tabRegion = tab?.closest("[data-pane-region]");
  if (
    tab instanceof HTMLAnchorElement &&
    tabRegion instanceof HTMLElement &&
    !event.metaKey &&
    !event.ctrlKey &&
    !event.shiftKey &&
    !event.altKey
  ) {
    event.preventDefault();
    await switchPaneTab(tab, tabRegion);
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
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || (!opensInPane() && event.isTrusted)) {
    return;
  }
  const into = paneRegion(row);
  if (into === null) {
    return;
  }
  event.preventDefault();
  markCurrent(row.closest("[data-library]"), row);
  showPane(paneColumn(into), true);
  try {
    const paneUrl = new URL(row.dataset.pane, location.origin);
    paneUrl.searchParams.set("tab", kept(TAB_KEY) === "read" ? "read" : "details");
    await htmx.ajax("GET", `${paneUrl.pathname}${paneUrl.search}`, { target: into, swap: "innerHTML" });
  } catch {
    closePane(into);
    return;
  }
  setPaneAddress(row.dataset.id ?? null);
  const title = into.querySelector("[data-pane-item]");
  if (title instanceof HTMLElement) {
    title.dataset.focusOrigin = event.detail === 0 ? "keyboard" : "pointer";
    title.focus({ preventScroll: true });
  }
});

// Escape closes the pane the focus is in, unless a dropdown or a dialog inside it is open: Escape is theirs first.
document.addEventListener("keydown", (event) => {
  const target = event.target;
  if (event.defaultPrevented || event.key !== "Escape" || !(target instanceof Element) || target.closest("details[open], dialog[open]")) {
    return;
  }
  const region = target.closest("[data-pane-region]");
  if (region instanceof HTMLElement && region.childElementCount > 0) {
    event.preventDefault();
    closePane(region);
  }
});

// A mode chosen in a list's bar is the list's from then on, for its source.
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
});

/**
 * @param {string | null} id the open row, or null when closed
 * @returns {void}
 */
function setPaneAddress(id) {
  const url = new URL(location.href);
  if (id) url.searchParams.set("item", id);
  else url.searchParams.delete("item");
  url.searchParams.sort();
  history.replaceState(history.state, "", url);
  document.dispatchEvent(new Event("pane-address"));
}

window.addEventListener("load", () => {
  const id = new URL(location.href).searchParams.get("item");
  if (!id || !document.querySelector("[data-library][data-pane-target]")) return;
  const row = document.querySelector(`[data-library] [data-row][data-id="${CSS.escape(id)}"]`);
  if (!(row instanceof HTMLElement)) {
    setPaneAddress(null);
    return;
  }
  if (!paneRegion(row)) {
    const link = row.querySelector('[data-part="name"]');
    if (link instanceof HTMLAnchorElement) location.replace(link.href);
    return;
  }
  row.click();
});
