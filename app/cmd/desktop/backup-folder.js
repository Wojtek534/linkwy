// @ts-check
// cmd/desktop/backup-folder.js — connects the trusted desktop window to its backup folder picker.
// Written by: hand.
// Read by: cmd/desktop/backup_folder.go, injected only into the native window.

const REQUEST_TIMEOUT_MS = 10000; // JT23: only request acceptance waits here; the OS dialog has its own lifetime

/**
 * enables the native picker only on the app's own origin; the access token stays inside this closure
 * @param {string} origin the process's loopback origin
 * @param {string} token the process's private native access token
 * @returns {void}
 */
export function setupBackupFolderPicker(origin, token) {
  if (location.origin !== origin) {
    return;
  }

  /** reveals the native action and hides the browser fallback wherever the transfer page is rendered
   * @returns {void}
   */
  function activate() {
    for (const button of document.querySelectorAll('button[data-hook="backup-folder"]')) {
      if (!(button instanceof HTMLButtonElement)) {
        continue;
      }
      const field = button.closest("section")?.querySelector('input[name="dir"]:not([type="hidden"])');
      const form = field?.closest("form");
      if (form instanceof HTMLFormElement) {
        form.hidden = true;
      }
      button.hidden = false;
    }
  }

  document.addEventListener("click", async (event) => {
    const button = event.target instanceof Element ? event.target.closest('button[data-hook="backup-folder"]') : null;
    if (!(button instanceof HTMLButtonElement)) {
      return;
    }
    button.parentElement?.querySelector("[data-native-picker-error]")?.remove();
    button.disabled = true;
    try {
      const response = await fetch("/desktop/backup-folder", {
        method: "POST",
        headers: { "X-Linkwy-Native": token },
        credentials: "same-origin",
        redirect: "error",
        signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS),
      });
      if (!response.ok) {
        showError(button);
      }
    } catch {
      showError(button);
    } finally {
      button.disabled = false;
    }
  });
  activate();
  document.addEventListener("htmx:afterSettle", activate);
}

/** says a failed native request beside the action, without exposing transport details
 * @param {HTMLButtonElement} button the action that could not open the picker
 * @returns {void}
 */
function showError(button) {
  const message = document.createElement("p");
  message.dataset.nativePickerError = "";
  message.setAttribute("role", "alert");
  message.textContent = button.dataset.hookMessage ?? "";
  button.parentElement?.append(message);
}
