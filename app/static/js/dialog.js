// @ts-check
// static/js/dialog.js — opens a dialog from the button that names it, and closes it from its own button or, a question, on a press outside.
// Written by: hand.
// Read by: static/js/app.js; templates/components/button.gohtml and dialog.gohtml name its hooks.

import { start as startIcons } from "./iconpicker.js";
import { startSelects } from "./dropdown.js";
import { reveal } from "./picker.js";

const INPUT = 'input:not([type="hidden"]), textarea, select:not([hidden]), [data-select-menu] > summary'; // what a dialog's task is typed into

document.addEventListener("click", (event) => {
  const target = event.target;
  if (!(target instanceof Element)) {
    return;
  }
  // A dialog fills the screen with its backdrop: a press that lands on the dialog itself, not on what it holds,
  // is outside its window. It closes a question, never a task: what was typed is not lost to a stray press.
  if (target instanceof HTMLDialogElement && target.matches("[data-dialog]")) {
    if (target.querySelector(INPUT) === null) {
      target.close();
    }
    return;
  }
  const closer = target.closest("[data-dialog-close]");
  if (closer !== null) {
    const held = closer.closest("dialog");
    if (held instanceof HTMLDialogElement) {
      held.close();
    }
    return;
  }
  const opener = target.closest("[data-dialog-open]");
  const id = opener instanceof HTMLElement ? opener.dataset.dialogOpen : undefined;
  const dialog = id === undefined ? null : document.getElementById(id);
  if (dialog instanceof HTMLDialogElement && !dialog.open) {
    dialog.showModal();
  }
});

// Resizing moves keyboard focus from the editor to the shared divider.
document.addEventListener("keydown", (event) => {
  if (event.key !== "Escape" || event.defaultPrevented || !(event.target instanceof Element)) return;
  if (!event.target.closest("[data-side-panel], #pane-divider") || event.target.closest("details[open]")) return;
  const task = document.querySelector("#pane > [data-side-panel][open]");
  if (task instanceof HTMLDialogElement) {
    event.preventDefault();
    task.close();
  }
});

// Short workspace tasks keep their normal addresses for direct visits and modified clicks.
const editPath = /^\/(?:link|tag|rule)\/[\da-f-]{36}\/edit$/;
const workPath = /^\/(?:workpod|workspace|catalog)\/(?:new|[\da-f-]{36}\/(?:edit|header\/(?:new|[\da-f-]{36}\/edit)))$/;
let requestNumber = 0;

/** @param {HTMLElement} form */
function focusTask(form) {
  const field = form.querySelector(INPUT);
  if (field instanceof HTMLElement) field.focus();
}

/** @param {HTMLDialogElement} dialog */
function prepareTask(dialog) {
  const pane = dialog.matches("[data-side-panel]") ? document.getElementById("pane") : null;
  const scroll = pane ?? dialog;
  const previous = scroll.scrollTop;
  (pane ?? document.body).append(dialog);
  const views = Array.from(dialog.children)
    .filter((node) => node instanceof HTMLElement)
    .filter((node) => node.matches("form, [data-task-view]"));
  const tabs = Array.from(dialog.querySelectorAll("a[data-part=tab]"));
  if (views[1]) {
    views[1].hidden = true;
  }
  tabs.forEach((tab, index) => {
    tab.addEventListener("click", (event) => {
      event.preventDefault();
      tabs.forEach((item) => item.removeAttribute("aria-current"));
      tab.setAttribute("aria-current", "page");
      views.forEach((form, i) => { form.hidden = i !== index; });
      scroll.scrollTop = 0;
      focusTask(views[index]);
    });
  });
  startSelects(dialog);
  reveal(dialog);
  startIcons(dialog);
  for (const form of views) {
    if (!(form instanceof HTMLFormElement) || form.matches("[data-picker]")) {
      continue;
    }
    // Match the server's UTF-8 limits while keeping invalid drafts in the dialog.
    const path = new URL(form.action).pathname;
    const tag = path.startsWith("/tag/");
    const nameLimit = tag ? 25 : path.startsWith("/catalog") ? 100 : 150;
    const limits = new Map([["name", nameLimit], ["title", 250], ["description", tag ? 150 : 2000], ["pattern", 500], ["address", 2000]]);
    form.addEventListener("input", ({ target }) => {
      if (target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) target.setCustomValidity("");
    });
    form.addEventListener("submit", (event) => {
      for (const field of form.elements) {
        if (!(field instanceof HTMLInputElement || field instanceof HTMLTextAreaElement)) continue;
        const limit = limits.get(field.name);
        if (!limit) continue;
        const missing = field.getAttribute("aria-required") === "true" && !field.value.trim();
        const long = new TextEncoder().encode(field.value).length > limit;
        field.setCustomValidity(missing ? "Fill in this field." : long ? `Use at most ${limit} bytes.` : "");
      }
      if (!form.reportValidity()) {
        event.preventDefault();
        event.stopPropagation();
      }
    });
  }
  if (pane) {
    pane.hidden = false;
    dialog.addEventListener("close", () => {
      if (!dialog.isConnected) return;
      dialog.remove();
      pane.hidden = !pane.querySelector("[data-pane-region]:not(:empty)");
      pane.scrollTop = previous;
    }, { once: true });
    dialog.show();
    pane.scrollTop = 0;
  } else {
    dialog.addEventListener("close", () => dialog.remove(), { once: true });
    dialog.showModal();
  }
  focusTask(views[0]);
}

/** @param {URL} url */
async function openTask(url) {
  const number = ++requestNumber;
  try {
    const response = await fetch(url, { headers: { "X-Linkwy-Dialog": "1" }, cache: "no-store" });
    if (!response.ok || response.redirected) throw new Error("Page required");
    const page = new DOMParser().parseFromString(await response.text(), "text/html");
    const dialog = page.querySelector("dialog#work-task");
    if (!(dialog instanceof HTMLDialogElement)) throw new Error("Missing dialog");
    if (number !== requestNumber) return;
    const current = document.getElementById("work-task");
    if (current instanceof HTMLDialogElement) {
      const closed = new Promise((resolve) => current.addEventListener("close", resolve, { once: true }));
      current.close();
      await closed;
      if (number !== requestNumber) return;
    }
    prepareTask(dialog);
  } catch {
    if (number === requestNumber) {
      document.getElementById("work-task")?.remove();
      location.assign(url.href);
    }
  }
}

document.addEventListener("click", (event) => {
  if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
  const link = event.target instanceof Element ? event.target.closest("a[href]") : null;
  if (!(link instanceof HTMLAnchorElement) || link.target || link.closest("dialog")) return;
  const url = new URL(link.href);
  const filing = /^\/document\/[\da-f-]{36}\/(?:catalogs|workpods)$/.test(url.pathname);
  const add = /^\/workspace\/[\da-f-]{36}$/.test(url.pathname) && url.searchParams.get("add_workpod") === "1";
  if (url.origin !== location.origin || !(filing || add || url.pathname === "/link/new" || editPath.test(url.pathname) || workPath.test(url.pathname))) return;
  event.preventDefault();
  const menu = link.closest("details[data-dropdown]");
  if (menu instanceof HTMLDetailsElement) {
    menu.open = false;
    menu.querySelector("summary")?.focus();
  }
  if (url.searchParams.get("add") === "1") url.searchParams.set("back", location.pathname + location.search);
  void openTask(url);
});
