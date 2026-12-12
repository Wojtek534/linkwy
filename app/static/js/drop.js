// @ts-check
// static/js/drop.js — files a dragged library row in a sidebar catalog through the bulk action.
// Written by: hand.
// Read by: static/js/app.js; templates/components/sidebar.gohtml names its hooks.

/** @type {string | null} */
let dragged = null;

// Only a row from this page can start a filing action; external text and URLs are ignored.
document.addEventListener("dragstart", (event) => {
  const row = event.target instanceof Element ? event.target.closest("[data-row][data-id][draggable=true]") : null;
  dragged = row instanceof HTMLElement ? (row.dataset.id ?? null) : null;
  if (dragged !== null && event.dataTransfer !== null) {
    event.dataTransfer.effectAllowed = "copy";
    event.dataTransfer.setData("text/plain", dragged);
  }
});

document.addEventListener("dragend", () => {
  dragged = null;
});

/**
 * the owned catalog destination under the pointer, if any
 * @param {EventTarget | null} target the pointer's target
 * @returns {string | null}
 */
function destination(target) {
  const link = target instanceof Element ? target.closest("a[data-drop-place]") : null;
  if (!(link instanceof HTMLAnchorElement)) {
    return null;
  }
  const match = /^\/library\/catalog\/([0-9a-f-]{36})$/.exec(link.pathname);
  return match?.[1] ?? null;
}

document.addEventListener("dragover", (event) => {
  if (dragged !== null && destination(event.target) !== null) {
    event.preventDefault();
  }
});

document.addEventListener("drop", (event) => {
  const catalog = destination(event.target);
  const csrf = document.querySelector('input[name="_csrf"]');
  const action = document.querySelector('form[data-bulk][action*="action=add-catalog"]');
  if (
    dragged === null ||
    catalog === null ||
    !(csrf instanceof HTMLInputElement) ||
    !(action instanceof HTMLFormElement)
  ) {
    return;
  }
  event.preventDefault();
  const form = document.createElement("form");
  form.method = "post";
  form.action = action.action;
  for (const [name, value] of [
    ["_csrf", csrf.value],
    ["item", dragged],
    ["catalog", catalog],
    ["back", `${location.pathname}${location.search}`],
  ]) {
    const field = document.createElement("input");
    field.type = "hidden";
    field.name = name ?? "";
    field.value = value ?? "";
    form.append(field);
  }
  dragged = null;
  document.body.append(form);
  form.requestSubmit();
});

export {};
