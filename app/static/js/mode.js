// @ts-check
// static/js/mode.js — shows the interface in the mode the user chose — the device's, light or dark — and keeps the choice in the browser.
// Written by: hand.
// Read by: static/js/app.js; templates/components/mode.gohtml names its hooks.

import { keep, kept } from "./storage.js";

const MODE_KEY = "lw-mode"; // the mode the user chose: system, light or dark
const DARK_DEVICE = window.matchMedia("(prefers-color-scheme: dark)"); // whether the device is set dark

/**
 * the mode the user chose, or system where none was kept
 * @returns {string}
 */
function chosenMode() {
  const mode = kept(MODE_KEY);
  return mode === "light" || mode === "dark" ? mode : "system";
}

/**
 * sets the page's mode class from a choice, and marks the choice in every mode control
 * @param {string} mode system, light or dark
 * @returns {void}
 */
function applyMode(mode) {
  const dark = mode === "dark" || (mode === "system" && DARK_DEVICE.matches);
  document.documentElement.classList.toggle("theme-dark", dark);
  document.documentElement.classList.toggle("theme-light", !dark);
  for (const option of document.querySelectorAll("[data-mode-control] input")) {
    if (option instanceof HTMLInputElement) {
      option.checked = option.value === mode;
    }
  }
}

applyMode(chosenMode());

// A device that changes its mode changes the page's, where the user chose to follow it.
DARK_DEVICE.addEventListener("change", () => {
  if (chosenMode() === "system") {
    applyMode("system");
  }
});

document.addEventListener("change", (event) => {
  const option = event.target;
  if (option instanceof HTMLInputElement && option.closest("[data-mode-control]")) {
    keep(MODE_KEY, option.value);
    applyMode(option.value);
  }
});
