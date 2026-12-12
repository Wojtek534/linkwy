// @ts-check
// static/js/sortable.js — lets a pointer drag an item of a drag order by its handle, and sends the new order through the order's form.
// Written by: hand.
// Read by: static/js/app.js; templates/components/sortable.gohtml and table.gohtml name its hooks.

const SORTABLE_ITEM = "[data-sortable-item]"; // a thing of a drag order: a list's item or a table's row

/** @type {HTMLElement | null} */
let dragged = null; // the item a pointer is dragging
/** @type {string} */
let orderBefore = ""; // the order before the drag, as the items' ids

/**
 * the ids of a drag order's items, in their order
 * @param {Element} order the element that holds the items
 * @returns {string[]}
 */
function idsOf(order) {
  const ids = [];
  for (const item of order.querySelectorAll(`:scope > ${SORTABLE_ITEM}`)) {
    if (item instanceof HTMLElement && item.dataset.id !== undefined) {
      ids.push(item.dataset.orderId ?? item.dataset.id);
    }
  }
  return ids;
}

/**
 * sends a drag order's new order: its form is filled with the ids in their order and sent, by htmx where the
 * page has it
 * @param {HTMLElement} order the element that holds the items
 * @returns {void}
 */
function send(order) {
  const form = document.getElementById(order.dataset.sortable ?? "");
  if (!(form instanceof HTMLFormElement)) {
    return;
  }
  for (const old of form.querySelectorAll('input[name="order"]')) {
    old.remove();
  }
  for (const id of idsOf(order)) {
    const input = document.createElement("input");
    input.type = "hidden";
    input.name = "order";
    input.value = id;
    form.append(input);
  }
  form.requestSubmit();
}

// A pointer takes an item by its handle only, so that a press on the item's words or its menu stays theirs.
document.addEventListener("pointerdown", (event) => {
  const handle = event.target instanceof Element ? event.target.closest('[data-part="handle"]') : null;
  const item = handle?.closest(SORTABLE_ITEM);
  if (item instanceof HTMLElement) {
    item.draggable = true;
  }
});

document.addEventListener("dragstart", (event) => {
  const item = event.target instanceof HTMLElement ? event.target.closest(SORTABLE_ITEM) : null;
  const order = item?.parentElement;
  if (
    !(item instanceof HTMLElement) ||
    !item.draggable ||
    !(order instanceof HTMLElement) ||
    !order.matches("[data-sortable]")
  ) {
    return;
  }
  dragged = item;
  orderBefore = idsOf(order).join(",");
  item.dataset.dragging = "";
  if (event.dataTransfer !== null) {
    event.dataTransfer.effectAllowed = "move";
    event.dataTransfer.setData("text/plain", item.dataset.id ?? "");
  }
});

// Over another item of the same order, the dragged one moves before it or after it, by the pointer's half.
document.addEventListener("dragover", (event) => {
  if (dragged === null || !(event.target instanceof Element)) {
    return;
  }
  const over = event.target.closest(SORTABLE_ITEM);
  if (!(over instanceof HTMLElement) || over.parentElement !== dragged.parentElement) {
    return;
  }
  event.preventDefault();
  if (over === dragged) {
    return;
  }
  const box = over.getBoundingClientRect();
  const sameRow = Math.abs(dragged.getBoundingClientRect().top - box.top) < 1;
  const before = sameRow ? event.clientX < box.left + box.width / 2 : event.clientY < box.top + box.height / 2;
  over.parentElement?.insertBefore(dragged, before ? over : over.nextElementSibling);
});

document.addEventListener("drop", (event) => {
  if (dragged !== null) {
    event.preventDefault();
  }
});

// The drag ends where it was dropped: an order that changed is sent.
document.addEventListener("dragend", () => {
  const item = dragged;
  dragged = null;
  if (item === null) {
    return;
  }
  delete item.dataset.dragging;
  item.draggable = false;
  const order = item.parentElement;
  if (order instanceof HTMLElement && idsOf(order).join(",") !== orderBefore) {
    send(order);
  }
});

// A collapsed section must submit the whole order, including entries behind Show more.
/**
 * @param {HTMLElement} order
 * @param {boolean} active
 */
function revealOrder(order, active) {
  const more = order.nextElementSibling;
  const extra = more?.querySelector("ul");
  if (!(more instanceof HTMLDetailsElement) || !extra) return;
  more.hidden = active;
  if (active) {
    order.dataset.limit = String(order.children.length);
    order.append(...extra.children);
  } else {
    extra.append(...[...order.children].slice(Number(order.dataset.limit)));
  }
}

document.addEventListener("click", (event) => {
  const button = event.target instanceof Element ? event.target.closest("button[data-arrange-sidebar], button[data-step]") : null;
  const section = button?.closest(".lw-sidebar section");
  const order = section?.querySelector("ul[data-sortable]");
  if (!(button instanceof HTMLButtonElement) || !(order instanceof HTMLElement)) return;
  if (button.hasAttribute("data-arrange-sidebar")) {
    const active = order.toggleAttribute("data-arranging");
    button.setAttribute("aria-pressed", String(active));
    revealOrder(order, active);
    const group = button.dataset.arrangeSidebar?.toLowerCase();
    button.title = active ? `Done arranging ${group}` : `Arrange ${group}`;
    button.setAttribute("aria-label", button.title);
    return;
  }
  const item = button.closest(SORTABLE_ITEM);
  if (!item) return;
  const up = button.dataset.step === "up";
  const next = up ? item.previousElementSibling : item.nextElementSibling;
  if (!next?.matches(SORTABLE_ITEM)) return;
  order.insertBefore(item, up ? next : next.nextElementSibling);
  button.focus();
  send(order);
});
