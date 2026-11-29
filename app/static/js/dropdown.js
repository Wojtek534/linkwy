// @ts-check
// static/js/dropdown.js — closes a dropdown on a press elsewhere and on Escape; it opens and closes without this file.
// Written by: hand.
// Read by: static/js/app.js; templates/components/dropdown.gohtml names its hook.

const OPEN_DROPDOWN = "details[data-dropdown][open]"; // a dropdown whose panel is shown

// A press outside an open dropdown closes it.
document.addEventListener("click", (event) => {
  for (const dropdown of document.querySelectorAll(OPEN_DROPDOWN)) {
    if (!(event.target instanceof Node && dropdown.contains(event.target))) {
      dropdown.removeAttribute("open");
    }
  }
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
