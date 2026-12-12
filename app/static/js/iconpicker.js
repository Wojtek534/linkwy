// @ts-check
// static/js/iconpicker.js — draws an icon picker in the colour its form's colour picker holds, shows the chosen icon or emoji in its fold and its preview, and keeps the icons last chosen in the browser.
// Written by: hand.
// Read by: static/js/app.js; templates/components/iconpicker.gohtml and colorpicker.gohtml name its hooks.

import { keep, kept } from "./storage.js";

const RECENT_KEY = "lw-icons-recent"; // the icons last chosen, the latest first, as JSON
const RECENT_MAX = 8;
/** what a drawing is named by: an icon that is anything else is an emoji */
const DRAWING_NAME = /^[A-Za-z0-9._-]+$/;

/**
 * the icons last chosen, the latest first: drawings' names and emoji
 * @returns {string[]}
 */
function readRecent() {
  try {
    const icons = JSON.parse(kept(RECENT_KEY) ?? "[]");
    return Array.isArray(icons)
      ? icons.filter((icon) => typeof icon === "string" && icon !== "" && icon.length <= 40).slice(0, RECENT_MAX)
      : [];
  } catch {
    return [];
  }
}

/**
 * keeps an icon as the latest chosen
 * @param {string} icon a drawing's name or an emoji
 * @returns {void}
 */
function keepRecent(icon) {
  if (icon === "") {
    return;
  }
  const recent = [icon, ...readRecent().filter((other) => other !== icon)].slice(0, RECENT_MAX);
  keep(RECENT_KEY, JSON.stringify(recent));
}

/**
 * the radio button of a drawing in a picker
 * @param {Element} picker the icon picker
 * @param {string} name the drawing's name
 * @returns {HTMLInputElement | null}
 */
function optionOf(picker, name) {
  const input = picker.querySelector(`[data-part="option"] > input[value="${CSS.escape(name)}"]`);
  return input instanceof HTMLInputElement ? input : null;
}

/**
 * the field a picker's emoji is typed into
 * @param {Element} picker the icon picker
 * @returns {HTMLInputElement | null}
 */
function emojiOf(picker) {
  const field = picker.querySelector('[data-part="emoji"] input');
  return field instanceof HTMLInputElement ? field : null;
}

/**
 * an emoji as an icon is printed: text in the icon's box
 * @param {string} emoji the emoji
 * @param {string} size the icon's size, or empty
 * @returns {HTMLElement}
 */
function drawEmoji(emoji, size) {
  const span = document.createElement("span");
  span.className = "lw-icon";
  if (size !== "") {
    span.dataset.size = size;
  }
  span.dataset.emoji = "";
  span.setAttribute("aria-hidden", "true");
  span.textContent = emoji;
  return span;
}

/**
 * a copy of a drawing at a size
 * @param {Element | null | undefined} drawing the drawing
 * @param {string} size the icon's size, or empty
 * @returns {Node[]}
 */
function copyOf(drawing, size) {
  if (!(drawing instanceof Element)) {
    return [];
  }
  const copy = /** @type {Element} */ (drawing.cloneNode(true));
  if (size === "") {
    copy.removeAttribute("data-size");
  } else {
    copy.setAttribute("data-size", size);
  }
  return [copy];
}

/**
 * shows what a picker holds — its emoji, its chosen drawing, or its kind's icon — in its fold and its preview
 * @param {Element} picker the icon picker
 * @returns {void}
 */
function show(picker) {
  const emoji = emojiOf(picker)?.value.trim() ?? "";
  const chosen = picker.querySelector('[data-part="option"] > input:checked');
  const value = chosen instanceof HTMLInputElement ? chosen.value : "";
  const fallback = picker.querySelector('template[data-part="fallback"]');
  const fallbackDrawing = fallback instanceof HTMLTemplateElement ? fallback.content.firstElementChild : null;
  const drawing = value === "" ? fallbackDrawing : chosen?.nextElementSibling?.querySelector("svg");
  /** @type {[string, string][]} */
  const places = [
    ['[data-part="preview-icon"]', "sm"],
    ['[data-part="now-icon"]', ""],
  ];
  for (const [selector, size] of places) {
    picker
      .querySelector(selector)
      ?.replaceChildren(...(emoji === "" ? copyOf(drawing, size) : [drawEmoji(emoji, size)]));
  }
  const name = picker.querySelector('[data-part="now-name"]');
  const from = picker.querySelector('[data-part="now-from"]');
  if (name === null || from === null) {
    return;
  }
  if (emoji !== "") {
    name.textContent = "Emoji";
    from.textContent = "In a drawing's place";
  } else if (value === "") {
    name.textContent = "None";
    from.textContent = "Its kind's icon";
  } else {
    name.textContent = chosen?.nextElementSibling?.querySelector('[data-part="label"]')?.textContent ?? value;
    from.textContent = `From the ${chosen instanceof HTMLElement ? (chosen.dataset.pack ?? "") : ""} pack`;
  }
}

/**
 * draws the recently used of a picker: those it can draw, each a button that chooses it
 * @param {Element} picker the icon picker
 * @returns {void}
 */
function drawRecent(picker) {
  const row = picker.querySelector('[data-part="recent"]');
  const items = picker.querySelector('[data-part="recent-items"]');
  if (!(row instanceof HTMLElement) || items === null) {
    return;
  }
  const buttons = [];
  for (const icon of readRecent()) {
    const isDrawing = DRAWING_NAME.test(icon);
    const option = isDrawing ? optionOf(picker, icon) : null;
    if (isDrawing && option === null) {
      continue;
    }
    const button = document.createElement("button");
    button.type = "button";
    button.dataset.part = "recent-item";
    button.dataset.icon = icon;
    const words = option?.nextElementSibling?.querySelector('[data-part="label"]')?.textContent ?? icon;
    button.title = words;
    button.setAttribute("aria-label", words);
    button.append(
      ...(isDrawing ? copyOf(option?.nextElementSibling?.querySelector("svg"), "") : [drawEmoji(icon, "")]),
    );
    buttons.push(button);
  }
  items.replaceChildren(...buttons);
  row.hidden = buttons.length === 0;
}

document.addEventListener("change", (event) => {
  const input = event.target;
  if (!(input instanceof HTMLInputElement) || input.type !== "radio") {
    return;
  }
  const scope = input.form ?? document;
  // A colour chosen in a form colours its icon pickers and their previews.
  if (input.closest(".lw-colorpicker")) {
    for (const picker of scope.querySelectorAll("[data-iconpicker], [data-iconpicker] [data-part='preview']")) {
      if (picker instanceof HTMLElement) {
        picker.dataset.color = input.value;
      }
    }
    return;
  }
  // A drawing chosen takes the emoji's place; None leaves the kind's icon.
  const picker = input.closest("[data-iconpicker]");
  if (picker === null || input.closest('[data-part="option"]') === null) {
    return;
  }
  const emoji = emojiOf(picker);
  if (emoji !== null) {
    emoji.value = "";
  }
  keepRecent(input.value);
  show(picker);
});

// An emoji typed takes the drawing's place: None is chosen, so the form sends the emoji alone.
document.addEventListener("input", (event) => {
  const field = event.target;
  if (!(field instanceof HTMLInputElement) || field.closest('[data-iconpicker] [data-part="emoji"]') === null) {
    return;
  }
  const picker = field.closest("[data-iconpicker]");
  if (picker === null) {
    return;
  }
  if (field.value.trim() !== "") {
    const none = optionOf(picker, "");
    if (none !== null) {
      none.checked = true;
    }
  }
  show(picker);
});

// An emoji is kept as recently used once its form is sent, not at each sign typed.
document.addEventListener("submit", (event) => {
  if (!(event.target instanceof HTMLFormElement)) {
    return;
  }
  for (const picker of event.target.querySelectorAll("[data-iconpicker]")) {
    keepRecent(emojiOf(picker)?.value.trim() ?? "");
  }
});

// A recently used icon chooses its drawing, or types its emoji.
document.addEventListener("click", (event) => {
  const button = event.target instanceof Element ? event.target.closest('[data-part="recent-item"]') : null;
  const picker = button?.closest("[data-iconpicker]");
  if (!(button instanceof HTMLElement) || picker === null || picker === undefined) {
    return;
  }
  const icon = button.dataset.icon ?? "";
  const target = DRAWING_NAME.test(icon) ? optionOf(picker, icon) : emojiOf(picker);
  if (target === null) {
    return;
  }
  if (target.type === "radio") {
    target.checked = true;
    target.dispatchEvent(new Event("change", { bubbles: true }));
  } else {
    target.value = icon;
    target.dispatchEvent(new Event("input", { bubbles: true }));
  }
});

/**
 * draws the recently used of every picker on the page or in a part just swapped in
 * @param {ParentNode} root where to look
 * @returns {void}
 */
export function start(root) {
  for (const picker of root.querySelectorAll("[data-iconpicker]")) {
    drawRecent(picker);
  }
}

start(document);
document.body.addEventListener("htmx:afterSwap", (event) => {
  if (event.target instanceof Element) {
    start(event.target);
  }
});
