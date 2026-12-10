// @ts-check
// cmd/desktop/backup-folder.js — connects the trusted desktop window to its backup folder picker.
// Written by: hand.
// Read by: cmd/desktop/backup_folder.go, injected only into the native window.

const REQUEST_TIMEOUT_MS = 10000; // JT23: only request acceptance waits here; the OS dialog has its own lifetime

/**
 * enables the native picker only on the app's own origin; the access token stays inside this closure
 * @param {string} origin the process's loopback origin
 * @param {string} platform the native operating system
 * @param {string} token the process's private native access token
 * @returns {void}
 */
export function setupBackupFolderPicker(origin, token, platform) {
  if (location.origin !== origin) {
    return;
  }

  /** reveals the native action and hides the browser fallback wherever the transfer page is rendered
   * @returns {void}
   */
  function activate() {
    document.documentElement.dataset.desktop = platform;
    const bar = document.querySelector(".lw-titlebar");
    const creatorBrand = document.querySelector(".lw-creator > [data-part=brand]");
    const captionBrand = bar?.querySelector("[data-part=brand]");
    if (bar?.hasAttribute("data-native-caption") && creatorBrand && captionBrand) {
      captionBrand.replaceWith(creatorBrand);
    }
    if (platform === "windows" && bar && !bar.querySelector("[data-caption]")) {
      /** @type {[string, string, string][]} */
      const captions = [
        ["minimize", "Minimize", "−"],
        ["maximize", "Maximize or restore", "□"],
        ["close", "Close", "×"],
      ];
      for (const [action, label, glyph] of captions) {
        const button = document.createElement("button");
        button.dataset.caption = action;
        button.textContent = glyph;
        button.type = "button";
        button.className = "lw-button";
        button.setAttribute("aria-label", label);
        button.addEventListener("click", () => void native(`/desktop/window?action=${action}`).catch(reportFailure));
        bar.append(button);
      }
    }
    for (const field of document.querySelectorAll('input[name="desktop-login"],input[name="desktop-updates"]')) {
      if (field instanceof HTMLInputElement) {
        field.disabled = false;
      }
    }
    const data = document.querySelector('[data-hook="desktop-data"]');
    if (data instanceof HTMLElement) {
      data.hidden = false;
    }
    for (const button of document.querySelectorAll('button[data-hook="backup-folder"]')) {
      if (!(button instanceof HTMLButtonElement)) {
        continue;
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
  /** @param {string} path */
  async function native(path) {
    const response = await fetch(path, {
      method: "POST",
      headers: { "X-Linkwy-Native": token },
      credentials: "same-origin",
      redirect: "error",
      signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS),
    });
    if (!response.ok) {
      throw new Error("Native action failed");
    }
  }
  function reportFailure() {
    document.body.dispatchEvent(
      new CustomEvent("toast", { detail: { text: "Linkwy could not complete that action.", variant: "info" } }),
    );
  }
  document.addEventListener("change", async (event) => {
    const field = event.target;
    if (!(field instanceof HTMLInputElement) || !["desktop-login", "desktop-updates"].includes(field.name)) {
      return;
    }
    field.disabled = true;
    try {
      await native(`/desktop/services?set=${field.name.slice(8)}&value=${field.checked}`);
    } catch {
      field.checked = !field.checked;
      reportFailure();
    } finally {
      field.disabled = false;
    }
  });
  document.addEventListener(
    "click",
    (event) => {
      if (!(event.target instanceof Element)) {
        return;
      }
      const link = event.target.closest("a[href]");
      if (link instanceof HTMLAnchorElement && ["http:", "https:"].includes(link.protocol) && link.origin !== origin) {
        event.preventDefault();
        event.stopImmediatePropagation();
        void native(`/desktop/open?url=${encodeURIComponent(link.href)}`).catch(reportFailure);
      } else if (event.target.closest('[data-hook="open-all"]')) {
        event.preventDefault();
        event.stopImmediatePropagation();
        for (const row of document.querySelectorAll('[data-library] [data-row][data-type="link"][data-address]')) {
          const address = row.getAttribute("data-address");
          if (address) {
            void native(`/desktop/open?url=${encodeURIComponent(address)}`).catch(reportFailure);
          }
        }
      } else if (event.target.closest('[data-hook="desktop-data"]')) {
        void native("/desktop/data").catch(reportFailure);
      }
    },
    true,
  );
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
