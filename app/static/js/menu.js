// @ts-check
// static/js/menu.js — gives a menu its keys: the arrows move between its entries, Home and End reach its ends.
// Written by: hand.
// Read by: static/js/app.js; templates/components/menu.gohtml names its hook.

const MENU = "[data-menu]"; // a menu's list
const ITEM = '[role="menuitem"], [role="menuitemradio"]'; // an entry of a menu's list

/**
 * the menu a key was pressed in: the one that holds the focus, or the one the focused button has just opened
 * @param {EventTarget | null} origin where the key was pressed
 * @returns {Element | null}
 */
function menuOf(origin) {
  if (!(origin instanceof Element)) {
    return null;
  }
  return origin.closest(MENU) ?? origin.closest("details[open]")?.querySelector(MENU) ?? null;
}

document.addEventListener("keydown", (event) => {
  const menu = menuOf(event.target);
  if (menu === null) {
    return;
  }
  const items = [];
  for (const item of menu.querySelectorAll(ITEM)) {
    if (item instanceof HTMLElement && !item.closest("[hidden]")) {
      items.push(item);
    }
  }
  const current = items.findIndex((item) => item === document.activeElement);
  let next = -1;
  if (event.key === "ArrowDown") {
    next = (current + 1) % items.length;
  } else if (event.key === "ArrowUp") {
    next = (current <= 0 ? items.length : current) - 1;
  } else if (event.key === "Home") {
    next = 0;
  } else if (event.key === "End") {
    next = items.length - 1;
  }
  const target = items[next];
  if (target !== undefined) {
    event.preventDefault();
    target.focus();
  }
});
