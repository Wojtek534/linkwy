// @ts-check
// static/js/toast.js — shows a toast for each toast event an answer sends, and takes every toast away after a while.
// Written by: hand.
// Read by: static/js/app.js; templates/components/toast.gohtml names its hooks.

const SHOWN_MS = 6000; // how long a toast stays
const SHOWN_WITH_ACTION_MS = 6000; // how long one with an action stays: there is something to decide
const VARIANTS = ["info", "success"]; // the kinds a toast can be: none is a failure, which is said in its place

/**
 * the text of a named property of an event's detail, or nothing where the detail has no such text
 * @param {unknown} detail what the event carries
 * @param {string} name the property's name
 * @returns {string}
 */
function textOf(detail, name) {
  if (typeof detail !== "object" || detail === null || !(name in detail)) {
    return "";
  }
  const value = Object.entries(detail).find(([key]) => key === name)?.[1];
  return typeof value === "string" ? value : "";
}

/**
 * takes a toast away after its time, unless the pointer or the focus is on it; its button takes it away at once
 * @param {HTMLElement} toast the toast, already in the page
 * @returns {void}
 */
function schedule(toast) {
  const action = toast.querySelector('[data-part="action"]');
  const shown = action instanceof HTMLElement && !action.hidden ? SHOWN_WITH_ACTION_MS : SHOWN_MS;
  let timer = setTimeout(() => {
    toast.remove();
  }, shown);
  let pointerHeld = false;
  let focusHeld = false;
  const update = () => {
    clearTimeout(timer);
    if (!pointerHeld && !focusHeld) {
      timer = setTimeout(() => {
        toast.remove();
      }, shown);
    }
  };
  toast.addEventListener("pointerenter", () => {
    pointerHeld = true;
    update();
  });
  toast.addEventListener("pointerleave", () => {
    pointerHeld = false;
    update();
  });
  toast.addEventListener("focusin", () => {
    focusHeld = true;
    update();
  });
  toast.addEventListener("focusout", (event) => {
    if (event.relatedTarget instanceof Node && toast.contains(event.relatedTarget)) {
      return;
    }
    focusHeld = false;
    update();
  });
  const close = toast.querySelector('[data-part="close"]');
  if (close instanceof HTMLElement) {
    close.addEventListener("click", () => {
      clearTimeout(timer);
      toast.remove();
    });
  }
}

/**
 * adds a toast to the page's region from what a toast event carries; an event with no words adds none
 * @param {unknown} detail what the event carries: text, variant, and an action's label and address
 * @returns {void}
 */
function show(detail) {
  const region = document.querySelector("[data-toasts]");
  const pattern = region?.querySelector("template[data-toast-template]");
  const text = textOf(detail, "text");
  if (!(region instanceof HTMLElement) || !(pattern instanceof HTMLTemplateElement) || text === "") {
    return;
  }
  const toast = pattern.content.firstElementChild?.cloneNode(true);
  if (!(toast instanceof HTMLElement)) {
    return;
  }
  const variant = textOf(detail, "variant");
  toast.dataset.variant = VARIANTS.includes(variant) ? variant : "info";
  const words = toast.querySelector('[data-part="text"]');
  if (words instanceof HTMLElement) {
    words.textContent = text;
  }
  const action = toast.querySelector('[data-part="action"]');
  const label = toast.querySelector('[data-part="action"] [data-part="label"]');
  const actionLabel = textOf(detail, "actionLabel");
  const actionUrl = textOf(detail, "actionUrl");
  // An action is sent only to this program: an address that leads elsewhere is left out with its button.
  if (
    action instanceof HTMLFormElement &&
    label instanceof HTMLElement &&
    actionLabel !== "" &&
    actionUrl.startsWith("/") &&
    !actionUrl.startsWith("//")
  ) {
    action.action = actionUrl;
    action.hidden = false;
    label.textContent = actionLabel;
  }
  region.append(toast);
  schedule(toast);
}

// htmx sends the event an answer names to the page's body, with what the answer says of it.
document.body.addEventListener("toast", (event) => {
  show(event instanceof CustomEvent ? event.detail : null);
});

// The toasts the page was printed with go away in their time too.
for (const toast of document.querySelectorAll("[data-toasts] > [data-toast]")) {
  if (toast instanceof HTMLElement) {
    schedule(toast);
  }
}
