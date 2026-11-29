// @ts-check
// static/js/library.js — opens an item in the detail pane from its row at desktop width, closes the pane, and ticks every row from the list's head.
// Written by: hand.
// Read by: static/js/app.js; templates/components/library.gohtml, row.gohtml and pane.gohtml name its hooks.

const DESKTOP = "(width >= 48rem)"; // the widths at which a row opens the pane; below, it opens the item's page
const ROW = "[data-row]"; // a link's or a note's row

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

// The box in a list's head ticks or clears every row of the list.
document.addEventListener("change", (event) => {
  const box = event.target;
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
