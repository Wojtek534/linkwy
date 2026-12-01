// @ts-check
// static/js/drawer.js — at phone width, opens the sidebar as a drawer over the page and closes it, holding the focus inside it while it is open.
// Written by: hand.
// Read by: static/js/app.js; templates/layouts/app.gohtml and templates/components/sidebar.gohtml name its hooks.

const PHONE = window.matchMedia("(width < 48rem)"); // the widths at which the sidebar is a drawer
const STATE = "data-drawer"; // on the shell, "open" while its drawer is open

/** @type {HTMLElement | null} the control that opened the drawer, which takes the focus back when it closes */
let openedFrom = null;

/**
 * the shell of the page and its sidebar, or null on a page that has none
 * @returns {{ shell: HTMLElement, sidebar: HTMLElement } | null}
 */
function frame() {
  const shell = document.querySelector("[data-shell]");
  const sidebar = shell?.querySelector(":scope > [data-sidebar]");
  return shell instanceof HTMLElement && sidebar instanceof HTMLElement ? { shell, sidebar } : null;
}

/**
 * opens the drawer or closes it: open, it is a dialog and everything beside it is out of reach
 * @param {boolean} open whether it is to be open
 * @returns {void}
 */
function setDrawer(open) {
  const parts = frame();
  if (parts === null) {
    return;
  }
  const { shell, sidebar } = parts;
  if (open) {
    shell.setAttribute(STATE, "open");
  } else {
    shell.removeAttribute(STATE);
  }
  for (const part of shell.children) {
    if (part !== sidebar && part instanceof HTMLElement && part.dataset.part !== "backdrop") {
      part.inert = open;
    }
  }
  if (open) {
    sidebar.setAttribute("role", "dialog");
    sidebar.setAttribute("aria-modal", "true");
  } else {
    sidebar.removeAttribute("role");
    sidebar.removeAttribute("aria-modal");
  }
  for (const button of shell.querySelectorAll("[data-drawer-open]")) {
    button.setAttribute("aria-expanded", String(open));
  }
}

/**
 * opens the drawer from a control and puts the focus in it: on the group the control names, or on its close button
 * @param {HTMLElement} from the control that was pressed
 * @param {Element | null} group the group of the sidebar to show first, where the control names one
 * @returns {void}
 */
function openDrawer(from, group) {
  const parts = frame();
  if (parts === null) {
    return;
  }
  openedFrom = from;
  setDrawer(true);
  const first = group?.querySelector("a[href]") ?? parts.sidebar.querySelector("[data-drawer-close]");
  if (group instanceof HTMLElement) {
    group.scrollIntoView({ block: "start" });
  }
  if (first instanceof HTMLElement) {
    first.focus();
  }
}

/**
 * closes the drawer and hands the focus back to the control that opened it
 * @returns {void}
 */
function closeDrawer() {
  setDrawer(false);
  if (openedFrom?.isConnected) {
    openedFrom.focus();
  }
  openedFrom = null;
}

/**
 * whether the page's drawer is open
 * @returns {boolean}
 */
function isOpen() {
  return frame()?.shell.getAttribute(STATE) === "open";
}

document.addEventListener("click", (event) => {
  const target = event.target instanceof Element ? event.target : null;
  if (target === null || !PHONE.matches) {
    return;
  }
  const open = target.closest("[data-drawer-open]");
  if (open instanceof HTMLElement) {
    openDrawer(open, null);
    return;
  }
  if (target.closest("[data-drawer-close]")) {
    closeDrawer();
    return;
  }
  // A link elsewhere on the page that leads to a group of the sidebar opens the drawer at that group.
  const link = target.closest('a[href^="#"]');
  const parts = frame();
  if (link instanceof HTMLAnchorElement && parts !== null && !parts.sidebar.contains(link)) {
    const named = document.getElementById(link.hash.slice(1));
    if (named !== null && parts.sidebar.contains(named)) {
      event.preventDefault();
      openDrawer(link, named === parts.sidebar ? null : named);
    }
  }
});

// Escape closes the drawer, unless a dropdown inside it is open: Escape is the dropdown's first.
document.addEventListener("keydown", (event) => {
  const target = event.target;
  if (event.key !== "Escape" || !isOpen() || (target instanceof Element && target.closest("details[open]"))) {
    return;
  }
  event.preventDefault();
  closeDrawer();
});

// A window that grows past a phone's width has no drawer: what was held out of reach is given back.
PHONE.addEventListener("change", () => {
  if (!PHONE.matches && isOpen()) {
    setDrawer(false);
    openedFrom = null;
  }
});
