// @ts-check
// static/js/note-save.js — serializes note autosaves, refuses stale versions, and flushes before navigation.
// Written by: hand.
// Read by: static/js/app.js; templates/components/note.gohtml names its hooks.

const NOTE_SAVE_DELAY = 1000;

/**
 * the errors returned by a save, checked at the response boundary
 * @param {unknown} value the decoded response
 * @returns {string}
 */
function saveError(value) {
  if (
    typeof value !== "object" ||
    value === null ||
    !("errors" in value) ||
    typeof value.errors !== "object" ||
    value.errors === null
  ) {
    return "The note could not be saved. Try again before leaving.";
  }
  return Object.values(value.errors)
    .filter((item) => typeof item === "string")
    .join(" ");
}

/**
 * enables autosave only on an existing, complete note formNode
 * @param {HTMLElement} note the editing note
 * @returns {void}
 */
function autosave(note) {
  const formNode = note.querySelector("form[data-note-save]");
  const titleNode = note.querySelector('input[name="title"]');
  const sourceNode = note.querySelector('textarea[name="content"]');
  const versionNode = note.querySelector('input[name="version"]');
  const markerNode = note.querySelector('[data-part="saved"]');
  if (
    !(formNode instanceof HTMLFormElement) ||
    !(titleNode instanceof HTMLInputElement) ||
    !(sourceNode instanceof HTMLTextAreaElement) ||
    !(versionNode instanceof HTMLInputElement) ||
    !(markerNode instanceof HTMLElement)
  ) {
    return;
  }
  const form = formNode;
  const title = titleNode;
  const source = sourceNode;
  const version = versionNode;
  const marker = markerNode;
  let savedTitle = title.value;
  let savedContent = source.value;
  let rejected = form.querySelector('[data-part="error"]') !== null;
  let conflict = false;
  let timer = 0;
  /** @type {Promise<boolean> | null} */
  let pending = null;
  const dirty = () => rejected || title.value !== savedTitle || source.value !== savedContent;
  /** @type {WeakSet<HTMLFormElement>} */
  const allowedForms = new WeakSet();

  /** @param {string} state @param {string} text */
  function status(state, text) {
    marker.dataset.state = state;
    const label = marker.querySelector("span:last-child");
    if (label !== null) {
      label.textContent = text;
    }
  }

  /** @param {string} message */
  function error(message) {
    let notice = form.querySelector("[data-note-save-error]");
    if (notice === null) {
      notice = document.createElement("p");
      notice.setAttribute("data-part", "error");
      notice.setAttribute("data-note-save-error", "");
      notice.setAttribute("role", "alert");
      form.prepend(notice);
    }
    notice.textContent = message;
    status("failed", "Not saved");
  }

  /** @returns {Promise<boolean>} */
  async function send() {
    const nextTitle = title.value;
    const nextContent = source.value;
    const previousVersion = Number(version.value);
    if (!Number.isSafeInteger(previousVersion) || previousVersion < 1) {
      error("Reload this note before saving.");
      return false;
    }
    status("saving", "Saving…");
    try {
      const response = await fetch(form.action, {
        method: "POST",
        body: new FormData(form),
        credentials: "same-origin",
        headers: { accept: "application/json" },
      });
      /** @type {unknown} */
      const result = await response.json();
      if (!response.ok) {
        conflict = response.status === 409;
        error(saveError(result));
        return false;
      }
      if (
        typeof result !== "object" ||
        result === null ||
        !("version" in result) ||
        result.version !== previousVersion + 1
      ) {
        throw new Error("The save response had no valid version.");
      }
      version.value = String(result.version);
      savedTitle = nextTitle;
      savedContent = nextContent;
      rejected = false;
      form.querySelector("[data-note-save-error]")?.remove();
      status("saved", "Saved");
      return true;
    } catch (failure) {
      error("The note could not be saved. Try again before leaving.");
      console.error("note-save: saving failed", failure);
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

  note.dataset.autosave = "";
  if (rejected) {
    status("failed", "Not saved");
  }
  note.addEventListener("input", () => {
    clearTimeout(timer);
    if (!conflict) {
      status("saving", "Unsaved changes");
      timer = window.setTimeout(() => {
        void flush();
      }, NOTE_SAVE_DELAY);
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
      void flush().then((ok) => {
        if (ok && submitted !== form) {
          allowedForms.add(submitted);
          submitted.requestSubmit();
        }
      });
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
      // Let the same action reach the tab bar after saving, rather than replacing it with a direct navigation.
      void flush().then((ok) => {
        if (ok && action.isConnected) {
          action.dispatchEvent(
            new MouseEvent("click", {
              bubbles: true,
              cancelable: true,
              ctrlKey: event.ctrlKey,
              metaKey: event.metaKey,
              shiftKey: event.shiftKey,
              altKey: event.altKey,
              button: event.button,
            }),
          );
        }
      });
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
      void fetch(form.action, {
        method: "POST",
        body: new FormData(form),
        credentials: "same-origin",
        keepalive: true,
        headers: { accept: "application/json" },
      }).catch(() => {
        /* The unload warning already preserves the user's choice. */
      });
    }
  });
}

for (const note of document.querySelectorAll('[data-note][data-view="editing"]')) {
  if (note instanceof HTMLElement) {
    autosave(note);
  }
}

export {};
