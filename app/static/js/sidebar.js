// @ts-check
// static/js/sidebar.js — opens and closes a tree's levels in the sidebar, folds the sidebar to its icons, and keeps both in the browser.
// Written by: hand.
// Read by: static/js/app.js; templates/components/sidebar.gohtml names its hooks.

import { keep, kept } from "./storage.js";

const SIDEBAR_OPEN_KEY = "lw-sidebar-open"; // the places whose levels the user opened, by id
const SIDEBAR_FOLDED_KEY = "lw-sidebar-folded"; // "true" where the user folded the sidebar

/**
 * the ids of the places whose levels the user opened
 * @returns {Set<string>}
 */
function openPlaces() {
  const value = kept(SIDEBAR_OPEN_KEY);
  return new Set(value === null || value === "" ? [] : value.split(","));
}

/**
 * opens or closes one place's level
 * @param {HTMLElement} twist the control that opens it
 * @param {boolean} open whether it is to be open
 * @returns {void}
 */
function setLevel(twist, open) {
  const level = document.getElementById(twist.getAttribute("aria-controls") ?? "");
  twist.setAttribute("aria-expanded", String(open));
  if (level instanceof HTMLElement) {
    level.hidden = !open;
  }
}

/**
 * folds a sidebar or unfolds it
 * @param {HTMLElement} sidebar the sidebar
 * @param {boolean} folded whether it is to be folded
 * @returns {void}
 */
function setFolded(sidebar, folded) {
  sidebar.toggleAttribute("data-folded", folded);
  const button = sidebar.querySelector("[data-sidebar-fold]");
  if (button instanceof HTMLElement) {
    button.setAttribute("aria-pressed", String(folded));
    const words = folded ? "Unfold the sidebar" : "Fold the sidebar";
    button.setAttribute("aria-label", words);
    button.title = words;
  }
}

// A level the user opened opens again; a level that holds the open page stays open, as the page printed it.
const opened = openPlaces();
for (const twist of document.querySelectorAll("[data-sidebar-twist]")) {
  if (twist instanceof HTMLElement && opened.has(twist.dataset.sidebarTwist ?? "")) {
    setLevel(twist, true);
  }
}
if (kept(SIDEBAR_FOLDED_KEY) === "true") {
  for (const sidebar of document.querySelectorAll("[data-sidebar]")) {
    if (sidebar instanceof HTMLElement) {
      setFolded(sidebar, true);
    }
  }
}

document.addEventListener("click", (event) => {
  const target = event.target instanceof Element ? event.target : null;
  const twist = target?.closest("[data-sidebar-twist]");
  if (twist instanceof HTMLElement) {
    const open = twist.getAttribute("aria-expanded") !== "true";
    setLevel(twist, open);
    const places = openPlaces();
    const id = twist.dataset.sidebarTwist ?? "";
    if (open) {
      places.add(id);
    } else {
      places.delete(id);
    }
    keep(SIDEBAR_OPEN_KEY, [...places].join(","));
    return;
  }
  const fold = target?.closest("[data-sidebar-fold]");
  const sidebar = fold?.closest("[data-sidebar]");
  if (sidebar instanceof HTMLElement) {
    const folded = !sidebar.hasAttribute("data-folded");
    setFolded(sidebar, folded);
    keep(SIDEBAR_FOLDED_KEY, String(folded));
  }
});
