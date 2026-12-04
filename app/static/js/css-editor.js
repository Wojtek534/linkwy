// @ts-check
// static/js/css-editor.js — saves a stylesheet with its version, keeping refused edits until corrected.
// Written by: hand.
// Read by: static/js/app.js; templates/components/note.gohtml names its hooks.

import { refreshAppearance } from "./appearance.js";

const SAVE_DELAY_MS = 1000; // coalesce typing before saving the stylesheet
const SAVE_TIMEOUT_MS = 10000; // leave a failed request retryable instead of blocking navigation forever

/**
 * checks a save response at the boundary, returning its version or its field errors
 * @param {unknown} value decoded JSON
 * @returns {{version: string} | {error: string}}
 */
function readSave(value) {
  if (typeof value !== "object" || value === null) {
    return { error: "The stylesheet could not be saved. Try again before leaving." };
  }
  if ("version" in value && typeof value.version === "string" && value.version !== "") {
    return { version: value.version };
  }
  if ("errors" in value && typeof value.errors === "object" && value.errors !== null) {
    const message = Object.values(value.errors)
      .filter((item) => typeof item === "string")
      .join(" ");
    if (message !== "") {
      return { error: message };
    }
  }
  return { error: "The stylesheet could not be saved. Try again before leaving." };
}

/**
 * attaches serialized autosaves only when the stylesheet has an editable save form
 * @param {HTMLElement} note the stylesheet's Note component
 * @returns {void}
 */
function autosaveStylesheet(note) {
  const formNode = note.querySelector("form[data-note-save]");
  const sourceNode = note.querySelector('textarea[name="content"]');
  const versionNode = note.querySelector('input[name="version"]');
  const markerNode = note.querySelector('[data-part="saved"]');
  if (
    !(formNode instanceof HTMLFormElement) ||
    !(sourceNode instanceof HTMLTextAreaElement) ||
    sourceNode.readOnly ||
    !(versionNode instanceof HTMLInputElement) ||
    !(markerNode instanceof HTMLElement)
  ) {
    return;
  }
  const form = formNode;
  const source = sourceNode;
  const version = versionNode;
  const marker = markerNode;
  let saved = source.value;
  let rejected = form.querySelector('[data-part="error"]') !== null;
  let conflict = false;
  let timer = 0;
  /** @type {Promise<boolean> | null} */
  let pending = null;
  /** @type {WeakSet<HTMLFormElement>} */
  const allowedForms = new WeakSet();
  const dirty = () => rejected || source.value !== saved;

  /** @param {string} state @param {string} text @returns {void} */
  function status(state, text) {
    marker.dataset.state = state;
    const label = marker.querySelector("span:last-child");
    if (label !== null) {
      label.textContent = text;
    }
  }

  /** @param {string} message @returns {void} */
  function showError(message) {
    let notice = form.querySelector('[data-part="error"]');
    if (notice === null) {
      notice = document.createElement("p");
      notice.setAttribute("data-part", "error");
      notice.setAttribute("role", "alert");
      form.prepend(notice);
    }
    notice.textContent = message;
    rejected = true;
    status("failed", "Not saved");
  }

  /** @returns {Promise<boolean>} */
  async function send() {
    const next = source.value;
    status("saving", "Saving…");
    try {
      const response = await fetch(form.action, {
        method: "POST",
        body: new FormData(form),
        credentials: "same-origin",
        headers: { accept: "application/json" },
        signal: AbortSignal.timeout(SAVE_TIMEOUT_MS),
      });
      /** @type {unknown} */
      const value = await response.json();
      const result = readSave(value);
      if (!response.ok || "error" in result) {
        conflict = response.status === 409;
        showError("error" in result ? result.error : "The stylesheet could not be saved.");
        return false;
      }
      version.value = result.version;
      saved = next;
      rejected = false;
      form.querySelector('[data-part="error"]')?.remove();
      status("saved", "Saved");
      await refreshAppearance();
      return true;
    } catch {
      showError("The stylesheet could not be saved. Try again before leaving.");
      return false;
    }
  }

  /** @returns {Promise<boolean>} */
  async function flush() {
    clearTimeout(timer);
    if (conflict) {
      return false;
    }
    while (dirty() || pending !== null) {
      if (pending === null) {
        pending = send();
      }
      const current = pending;
      const ok = await current;
      if (pending === current) {
        pending = null;
      }
      if (!ok) {
        return false;
      }
    }
    return true;
  }

  /** @param {HTMLElement | HTMLFormElement} action @param {MouseEvent | null} click @returns {Promise<void>} */
  async function proceed(action, click) {
    if (!(await flush()) || !action.isConnected) {
      return;
    }
    if (action instanceof HTMLFormElement) {
      if (action !== form) {
        allowedForms.add(action);
        action.requestSubmit();
      }
    } else {
      action.dispatchEvent(
        new MouseEvent("click", {
          bubbles: true,
          cancelable: true,
          ctrlKey: click?.ctrlKey ?? false,
          metaKey: click?.metaKey ?? false,
          shiftKey: click?.shiftKey ?? false,
          altKey: click?.altKey ?? false,
          button: click?.button ?? 0,
        }),
      );
    }
  }

  note.dataset.autosave = "";
  if (rejected) {
    status("failed", "Not saved");
  }
  note.addEventListener("input", () => {
    clearTimeout(timer);
    if (!conflict) {
      status("saving", "Unsaved changes");
      timer = window.setTimeout(() => {
        flush().catch(() => showError("The stylesheet could not be saved."));
      }, SAVE_DELAY_MS);
    }
  });
  document.addEventListener(
    "submit",
    (event) => {
      const submitted = event.target;
      if (!(submitted instanceof HTMLFormElement) || allowedForms.has(submitted)) {
        return;
      }
      event.preventDefault();
      proceed(submitted, null).catch(() => showError("Save before leaving this page."));
    },
    true,
  );
  document.addEventListener(
    "click",
    (event) => {
      const target = event.target;
      if (
        !(target instanceof Element) ||
        event.defaultPrevented ||
        event.button !== 0 ||
        (!dirty() && pending === null)
      ) {
        return;
      }
      const link = target.closest("a[href]");
      const close = target.closest("[data-tabbar] [data-part='close'], [data-tabbar-menu] [data-part='close']");
      const activeClose = close?.closest("[data-part='tab']")?.querySelector('[aria-current="page"]');
      const action = activeClose ? close : link;
      if (!(action instanceof HTMLElement)) {
        return;
      }
      if (
        link instanceof HTMLAnchorElement &&
        (link.target === "_blank" || link.hasAttribute("download") || link.getAttribute("href")?.startsWith("#"))
      ) {
        return;
      }
      event.preventDefault();
      proceed(action, event).catch(() => showError("Save before leaving this page."));
    },
    true,
  );
  window.addEventListener("beforeunload", (event) => {
    if (dirty() || pending !== null) {
      event.preventDefault();
      event.returnValue = "";
    }
  });
  window.addEventListener("pagehide", () => {
    if (dirty() && pending === null && !conflict) {
      fetch(form.action, {
        method: "POST",
        body: new FormData(form),
        credentials: "same-origin",
        keepalive: true,
        headers: { accept: "application/json" },
        signal: AbortSignal.timeout(SAVE_TIMEOUT_MS),
      }).catch(() => {
        /* The unload warning already asked whether to leave unsaved changes. */
      });
    }
  });
}

for (const note of document.querySelectorAll("[data-note][data-stylesheet]")) {
  if (note instanceof HTMLElement) {
    autosaveStylesheet(note);
  }
}
