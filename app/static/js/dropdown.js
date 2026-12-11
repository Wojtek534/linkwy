// @ts-check
// static/js/dropdown.js — holds an open dropdown's panel to the window, and closes it on a press elsewhere, on Escape and when the page moves.
// Written by: hand.
// Read by: static/js/app.js; templates/components/dropdown.gohtml names its hooks, styles/components/dropdown.css the placed panel.

const OPEN_DROPDOWN = "details[data-dropdown][open]"; // a dropdown whose panel is shown
const GAP = 4; // the space between a trigger and its panel, and between a panel and the window's edge, in pixels

/**
 * places an open dropdown's panel by its trigger, held to the window: under the trigger, or over it where there
 * is no room under; from its start, or from its end where the dropdown asks or there is no room
 * @param {HTMLDetailsElement} dropdown the open dropdown
 * @returns {void}
 */
function place(dropdown) {
  const trigger = dropdown.querySelector("summary");
  const panel = dropdown.querySelector('[data-part="panel"]');
  if (!(trigger instanceof HTMLElement) || !(panel instanceof HTMLElement)) {
    return;
  }
  panel.dataset.placed = "";
  const at = trigger.getBoundingClientRect();
  const width = panel.offsetWidth;
  const height = panel.offsetHeight;
  const fromEnd = dropdown.dataset.align === "end" || at.left + width > window.innerWidth - GAP;
  const left = fromEnd ? at.right - width : at.left;
  const under = at.bottom + GAP;
  const top = under + height > window.innerHeight - GAP && at.top - GAP - height >= GAP ? at.top - GAP - height : under;
  panel.style.left = `${Math.max(GAP, Math.min(left, window.innerWidth - GAP - width))}px`;
  panel.style.top = `${top}px`;
}

/**
 * closes every open dropdown but the one given
 * @param {Element | null} kept the dropdown that stays open, if any
 * @returns {void}
 */
function closeOthers(kept) {
  for (const dropdown of document.querySelectorAll(OPEN_DROPDOWN)) {
    if (dropdown !== kept) {
      dropdown.removeAttribute("open");
    }
  }
}

// A dropdown that opens is placed, and is the only one open. The event does not rise, so it is caught on its way down.
document.addEventListener(
  "toggle",
  (event) => {
    const dropdown = event.target;
    if (dropdown instanceof HTMLDetailsElement && dropdown.matches(OPEN_DROPDOWN)) {
      closeOthers(dropdown);
      place(dropdown);
    }
  },
  true,
);

// A press outside an open dropdown closes it.
document.addEventListener("click", (event) => {
  const trigger = event.target instanceof Element ? event.target.closest("[data-dropdown] > summary") : null;
  const dropdown = trigger?.parentElement;
  if (dropdown instanceof HTMLDetailsElement && !event.defaultPrevented) {
    // Native toggle is queued: placing in that later event can expose the unplaced panel for one paint.
    event.preventDefault();
    dropdown.open = !dropdown.open;
    if (dropdown.open) {
      closeOthers(dropdown);
      place(dropdown);
    }
  }
  const inside = event.target instanceof Element ? event.target.closest(OPEN_DROPDOWN) : null;
  closeOthers(inside);
});

// A panel held to the window would be left behind by what moves under it: a scroll outside the panel, or a
// window that changes size, closes the dropdown.
document.addEventListener(
  "scroll",
  (event) => {
    const moved = event.target;
    const inside = moved instanceof Element ? moved.closest(OPEN_DROPDOWN) : null;
    closeOthers(inside);
  },
  true,
);
window.addEventListener("resize", () => {
  closeOthers(null);
});

// Escape closes the dropdown the focus is in, and hands the focus back to its button.
document.addEventListener("keydown", (event) => {
  const dropdown = event.target instanceof Element ? event.target.closest(OPEN_DROPDOWN) : null;
  if (event.key !== "Escape" || !(dropdown instanceof HTMLDetailsElement)) {
    return;
  }
  event.preventDefault();
  dropdown.open = false;
  const trigger = dropdown.querySelector("summary");
  if (trigger instanceof HTMLElement) {
    trigger.focus();
  }
});
