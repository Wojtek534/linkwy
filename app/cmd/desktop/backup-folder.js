// @ts-check
// cmd/desktop/backup-folder.js — connects the trusted desktop window to its backup folder picker.
// Written by: hand.
// Read by: cmd/desktop/backup_folder.go, injected only into the native window.

/**
 * enables the native picker only on the app's own origin; the access token stays inside this closure
 * @param {string} origin the process's loopback origin
 * @param {string} token the process's private native access token
 * @returns {void}
 */
function setupBackupFolderPicker(origin, token) {
  if (location.origin !== origin) return;

  function activate() {
    const section = document.getElementById("backup-folder");
    const button = section?.querySelector('button[data-hook="backup-folder"]');
    if (!(button instanceof HTMLButtonElement) || button.dataset.nativeReady) return;
    const field = section?.querySelector('input[name="dir"]:not([type="hidden"])');
    const form = field?.closest("form");
    if (form instanceof HTMLFormElement) form.hidden = true;
    button.hidden = false;
    button.dataset.nativeReady = "true";
    button.addEventListener("click", async () => {
      button.disabled = true;
      try {
        const response = await fetch("/desktop/backup-folder", {
          method: "POST",
          headers: { "X-Linkwy-Native": token },
          credentials: "same-origin",
          redirect: "error",
        });
        if (!response.ok) throw new Error("The backup folder picker could not open.");
      } catch (error) {
        console.error("backup-folder: the picker request failed", error);
        const message = document.createElement("p");
        message.setAttribute("role", "alert");
        message.textContent = button.dataset.hookMessage ?? "";
        button.parentElement?.append(message);
      } finally {
        button.disabled = false;
      }
    });
  }

  activate();
  document.addEventListener("htmx:afterSettle", activate);
}
