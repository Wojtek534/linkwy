// @ts-check
// static/js/mode.js — shows the interface in the mode the user chose — the device's, light or dark — sends it to the account.
// Written by: hand.
// Read by: static/js/app.js; templates/components/mode.gohtml names its hooks.

const DARK_DEVICE = window.matchMedia("(prefers-color-scheme: dark)"); // whether the device is set dark
const SAVE_TIMEOUT_MS = 5000; // how long sending a choice to the account may take
const MODES = ["system", "light", "dark"];

/**
 * the mode the user chose: the account's, which the page names, or on a page for nobody the system default
 * @returns {string}
 */
function chosenMode() {
  const account = document.documentElement.dataset.mode;
  if (account !== undefined && MODES.includes(account)) {
    return account;
  }
  return "system";
}

/**
 * sends a choice to the account, where the control names the address; a failed save is reported on the page
 * @param {HTMLElement} control the mode control
 * @param {string} mode system, light or dark
 * @returns {Promise<void>}
 */
async function saveMode(control, mode) {
  const address = control.dataset.modeSave;
  if (address === undefined) {
    return;
  }
  try {
    const response = await fetch(address, {
      method: "POST",
      headers: { "X-Csrf-Token": control.dataset.modeToken ?? "", accept: "application/json" },
      body: new URLSearchParams({ mode }),
      signal: AbortSignal.timeout(SAVE_TIMEOUT_MS),
    });
    if (!response.ok) throw new Error("Mode save failed");
  } catch {
    document.body.dispatchEvent(new CustomEvent("toast", {
      detail: { text: "Mode changed for this page only. Could not save it to your account." },
    }));
  }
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
  const control = option instanceof HTMLInputElement ? option.closest("[data-mode-control]") : null;
  if (option instanceof HTMLInputElement && control instanceof HTMLElement && MODES.includes(option.value)) {
    if (document.documentElement.dataset.mode !== undefined) {
      document.documentElement.dataset.mode = option.value;
    }
    applyMode(option.value);
    void saveMode(control, option.value);
  }
});
