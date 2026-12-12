// @ts-check
// static/js/tabbar.js — keeps the places and notes open in the window as tabs over the main area: opens a page in the tab in front, or in a new tab on ⌘-click, Ctrl-click or New tab; closes a tab; draws the bar, and its list in the title bar at phone width, from what the browser keeps.
// Written by: hand.
// Read by: static/js/app.js; templates/components/tabbar.gohtml and titlebar.gohtml name its hooks.

import { keep, kept } from "./storage.js";

const TABS_KEY = "lw-tabs"; // the open tabs and the one in front, as JSON
const NEW_KEY = "lw-tab-new"; // for this window's next page only: "true" where it opens in a new tab
const DRAWING_NAME = /^[A-Za-z0-9._-]+$/; // what a drawing is named by: an icon that is anything else is an emoji
const MOST = 20; // the most tabs kept; past it the one opened longest ago goes, unless it is in front

/**
 * @typedef {{ href: string, title: string, icon: string, color: string }} Tab
 * @typedef {{ tabs: Tab[], front: number }} Tabs
 */

/**
 * the tabs the browser keeps, or none where it keeps nothing it can read
 * @returns {Tabs}
 */
function keptTabs() {
  try {
    const value = JSON.parse(kept(TABS_KEY) ?? "null");
    const tabs = Array.isArray(value?.tabs) ? value.tabs.filter(isTab) : [];
    const front = Number.isInteger(value?.front) ? value.front : 0;
    return { tabs, front: Math.min(Math.max(front, 0), Math.max(tabs.length - 1, 0)) };
  } catch {
    return { tabs: [], front: 0 };
  }
}

/**
 * whether a value read back is a tab: an address of this program and a title, with an icon and a colour that may be empty
 * @param {unknown} value the value
 * @returns {value is Tab}
 */
function isTab(value) {
  if (typeof value !== "object" || value === null) {
    return false;
  }
  const tab = /** @type {Record<string, unknown>} */ (value);
  return (
    typeof tab.href === "string" &&
    tab.href.startsWith("/") &&
    !tab.href.startsWith("//") &&
    typeof tab.title === "string" &&
    typeof tab.icon === "string" &&
    typeof tab.color === "string"
  );
}

/**
 * keeps the tabs in the browser
 * @param {Tabs} state the tabs
 * @returns {void}
 */
function keepTabs(state) {
  keep(TABS_KEY, JSON.stringify(state));
}

/**
 * whether this page was asked to open in a new tab; the ask holds for this one page only
 * @returns {boolean}
 */
function takeNewTab() {
  try {
    const asked = window.sessionStorage.getItem(NEW_KEY) === "true";
    window.sessionStorage.removeItem(NEW_KEY);
    return asked;
  } catch {
    return false;
  }
}

/**
 * asks for the next page of this window to open in a new tab
 * @returns {void}
 */
function askNewTab() {
  try {
    window.sessionStorage.setItem(NEW_KEY, "true");
  } catch {
    // A window that keeps nothing opens the page in the tab in front.
  }
}

/**
 * the page that is open as its tab: its address from the window, its title, icon and colour from the bar
 * @param {HTMLElement} bar the tab bar
 * @returns {Tab}
 */
function openPage(bar) {
  return {
    href: window.location.pathname + window.location.search,
    title: bar.dataset.tabTitle ?? document.title,
    icon: bar.dataset.tabIcon ?? "",
    color: bar.dataset.tabColor ?? "",
  };
}

/**
 * puts the open page in the tabs: in a new tab where it was asked for or none is open, else in the tab in front
 * @param {Tabs} state the tabs kept
 * @param {Tab} page the open page
 * @param {boolean} asNew whether it was asked to open in a new tab
 * @returns {Tabs}
 */
function place(state, page, asNew) {
  const tabs = [...state.tabs];
  let front = state.front;
  if (asNew || tabs.length === 0) {
    tabs.push(page);
    front = tabs.length - 1;
  } else {
    tabs[front] = page;
  }
  while (tabs.length > MOST) {
    const oldest = front === 0 ? 1 : 0;
    tabs.splice(oldest, 1);
    front -= oldest < front ? 1 : 0;
  }
  return { tabs, front };
}

/**
 * a tab's icon: a copy of the bar's drawing of that name, or an emoji written as text; none where the bar holds no such drawing
 * @param {HTMLElement} bar the tab bar
 * @param {string} icon a drawing's name or an emoji
 * @returns {HTMLElement | null}
 */
function drawIcon(bar, icon) {
  if (icon === "") {
    return null;
  }
  if (!DRAWING_NAME.test(icon)) {
    const box = document.createElement("span");
    box.dataset.part = "icon";
    const emoji = document.createElement("span");
    emoji.className = "lw-icon";
    emoji.dataset.size = "sm";
    emoji.dataset.emoji = "";
    emoji.setAttribute("aria-hidden", "true");
    emoji.textContent = icon;
    box.append(emoji);
    return box;
  }
  const icons = bar.querySelector('template[data-part="icons"]');
  const drawing =
    icons instanceof HTMLTemplateElement
      ? icons.content.querySelector(`[data-part="icon"][data-icon="${CSS.escape(icon)}"]`)?.cloneNode(true)
      : null;
  if (!(drawing instanceof HTMLElement)) {
    return null;
  }
  drawing.removeAttribute("data-icon");
  return drawing;
}

/**
 * one tab drawn from the bar's template, with the icon copied from the bar's drawings
 * @param {HTMLElement} bar the tab bar
 * @param {Tab} tab the tab
 * @param {number} index its place among the tabs
 * @param {boolean} front whether it is the tab in front
 * @returns {Node | null}
 */
function drawTab(bar, tab, index, front) {
  const template = bar.querySelector('template[data-part="template"]');
  const item = template instanceof HTMLTemplateElement ? template.content.firstElementChild?.cloneNode(true) : null;
  if (!(item instanceof HTMLElement)) {
    return null;
  }
  item.dataset.index = String(index);
  const link = item.querySelector('[data-part="link"]');
  const label = item.querySelector('[data-part="label"]');
  const close = item.querySelector('[data-part="close"]');
  if (!(link instanceof HTMLAnchorElement) || label === null || close === null) {
    return null;
  }
  link.href = tab.href;
  label.textContent = tab.title;
  close.setAttribute("aria-label", `Close ${tab.title}`);
  if (front) {
    link.setAttribute("aria-current", "page");
  }
  const drawing = drawIcon(bar, tab.icon);
  if (drawing !== null) {
    if (tab.color !== "") {
      drawing.dataset.color = tab.color;
    }
    link.prepend(drawing);
  }
  return item;
}

/**
 * draws the tabs in the bar and in the title bar's list, brings the tab in front into view and shows the bar
 * @param {HTMLElement} bar the tab bar
 * @param {Tabs} state the tabs
 * @returns {void}
 */
function draw(bar, state) {
  const items = () =>
    state.tabs.map((tab, index) => drawTab(bar, tab, index, index === state.front)).filter((item) => item !== null);
  bar.querySelector('[data-part="tabs"]')?.replaceChildren(...items());
  bar.hidden = false;
  const menu = document.querySelector(`[data-tabbar-menu="${CSS.escape(bar.id)}"]`);
  if (menu instanceof HTMLElement) {
    menu.querySelector('[data-part="tabs"]')?.replaceChildren(...items());
    const count = menu.querySelector("[data-tabbar-count]");
    if (count !== null) {
      count.textContent = String(state.tabs.length);
    }
    menu.hidden = state.tabs.length < 2;
  }
  const row = bar.querySelector('[data-part="tabs"]');
  const front = row?.querySelector('[aria-current="page"]');
  if (row instanceof HTMLElement && front instanceof HTMLElement && row.scrollWidth > row.clientWidth) {
    row.scrollLeft = front.offsetLeft - (row.clientWidth - front.offsetWidth) / 2;
  }
}

/**
 * whether a press on a link opens a page of this program the bar can hold: same origin, the same window, not a fragment or a download
 * @param {HTMLAnchorElement} link the link
 * @returns {boolean}
 */
function opensInApp(link) {
  const target = new URL(link.href, window.location.href);
  return (
    target.origin === window.location.origin &&
    link.target === "" &&
    !link.hasAttribute("download") &&
    !(target.pathname === window.location.pathname && target.search === window.location.search && target.hash !== "")
  );
}

/**
 * Open the tab menu without following the link or bringing a background tab forward.
 * @param {HTMLElement} bar
 * @param {(command: string, index: number) => void} run
 */
function tabActions(bar, run) {
  const menu = bar.querySelector("[data-tab-actions]");
  if (!(menu instanceof HTMLElement) || typeof menu.showPopover !== "function") return;
  const buttons = [...menu.querySelectorAll("button")];
  /** @type {HTMLElement | null} */
  let tab = null;

  /** @param {MouseEvent | KeyboardEvent} event */
  const show = (event) => {
    const item = event.target instanceof Element ? event.target.closest("[data-part='tab']") : null;
    if (!(item instanceof HTMLElement)) return;
    event.preventDefault();
    tab = item;
    const rect = item.getBoundingClientRect();
    const pointer = event instanceof MouseEvent && event.button !== 0;
    const x = pointer ? event.clientX : rect.left;
    const y = pointer ? event.clientY : rect.bottom;
    menu.showPopover();
    menu.style.left = `${Math.max(4, Math.min(x, innerWidth - menu.offsetWidth - 4))}px`;
    menu.style.top = `${Math.max(4, Math.min(y, innerHeight - menu.offsetHeight - 4))}px`;
    buttons[0]?.focus({ preventScroll: true });
  };
  // An auto popover can dismiss on the pointerup of the same right-click.
  /** @param {Event} event */
  const dismissOutside = (event) => {
    if (menu.matches(":popover-open") && event.target instanceof Node && !menu.contains(event.target)) {
      menu.hidePopover();
    }
  };
  document.addEventListener("pointerdown", dismissOutside);
  document.addEventListener("focusin", dismissOutside);
  window.addEventListener("blur", () => menu.hidePopover());
  bar.addEventListener("contextmenu", show);
  bar.addEventListener("keydown", (event) => {
    if (event.key === "ContextMenu" || (event.shiftKey && event.key === "F10")) show(event);
  });
  menu.addEventListener("keydown", (event) => {
    if (event.key === "Escape" || event.key === "Tab") {
      menu.hidePopover();
      tab?.querySelector("a")?.focus();
      return;
    }
  });
  menu.addEventListener("click", (event) => {
    const button = event.target instanceof Element ? event.target.closest("button") : null;
    if (!tab?.isConnected || !button?.dataset.command) return;
    menu.hidePopover();
    run(button.dataset.command, Number(tab.dataset.index));
  });
}

const bar = document.querySelector("nav[data-tabbar]");
if (bar instanceof HTMLElement) {
  const current = new URL(location.href);
  const highlight = current.searchParams.get("highlight");
  if (highlight) {
    const row = document.querySelector(`tr[data-id="${CSS.escape(highlight)}"], tr:has(a[href^="/rule/${CSS.escape(highlight)}/"])`);
    if (row instanceof HTMLElement) {
      row.dataset.highlight = "true";
      row.scrollIntoView({ block: "center" });
    }
  }
  current.searchParams.delete("result");
  current.searchParams.delete("highlight");
  current.searchParams.sort();
  history.replaceState(history.state, "", current);
  const previous = keptTabs();
  const prior = previous.tabs[previous.front];
  const origin = prior ? new URL(prior.href, location.origin).searchParams : null;
  const page = openPage(bar);
  const asNew = takeNewTab();
  const back = origin?.get("back");
  const source = back?.startsWith("/") && !back.startsWith("//") ? new URL(back, location.origin) : null;
  source?.searchParams.sort();
  if (!asNew && origin?.get("add") === "1" && source?.href === location.href) {
    const index = previous.tabs.map((tab) => tab.href).lastIndexOf(back ?? "");
    if (index >= 0 && index !== previous.front) {
      previous.tabs.splice(previous.front, 1);
      previous.front = index > previous.front ? index - 1 : index;
    }
  }
  let state = place(previous, page, asNew);
  document.addEventListener("pane-address", () => {
    state = place(state, openPage(bar), false);
    keepTabs(state);
    draw(bar, state);
  });
  keepTabs(state);
  draw(bar, state);

  /** @param {number} index */
  const closeTab = (index, all = false) => {
    const wasFront = all || index === state.front;
    const tabs = all ? [] : state.tabs.filter((_, at) => at !== index);
    const front = wasFront ? Math.min(index, tabs.length - 1) : state.front - (index < state.front ? 1 : 0);
    state = { tabs, front: Math.max(front, 0) };
    keepTabs(state);
    const opens = tabs[state.front];
    if (!wasFront) {
      draw(bar, state);
    } else if (opens !== undefined) {
      window.location.assign(opens.href);
    } else {
      askNewTab();
      window.location.assign(bar.querySelector("[data-part='new']")?.getAttribute("href") ?? "/");
    }
  };

  tabActions(bar, (command, index) => {
    const tab = state.tabs[index];
    if (!tab) return;
    if (command === "duplicate") {
      askNewTab();
      window.location.assign(tab.href);
    } else {
      closeTab(index, command === "all");
    }
  });

  // A press on a tab brings it to the front; on Close, the tab goes, and where it was in front the tab beside
  // it opens — with no tab left, All items opens in a new one. New tab opens its page in a new tab.
  document.addEventListener("click", (event) => {
    const target = event.target;
    if (!(target instanceof Element) || event.defaultPrevented) {
      return;
    }
    const item = target.closest("[data-tabbar] [data-part='tab'], [data-tabbar-menu] [data-part='tab']");
    const index = item instanceof HTMLElement ? Number(item.dataset.index) : Number.NaN;
    if (target.closest("[data-part='close']") && Number.isInteger(index)) {
      event.preventDefault();
      closeTab(index);
      return;
    }
    if (Number.isInteger(index) && target.closest("[data-part='link']")) {
      state = { ...state, front: index };
      keepTabs(state);
      return;
    }
    const shortcut = target.closest("[data-sidebar-tab]");
    if (shortcut) {
      const place = shortcut.parentElement?.querySelector("a[href]");
      if (place instanceof HTMLAnchorElement && opensInApp(place)) {
        askNewTab();
        window.location.assign(place.href);
      }
      return;
    }
    if (target.closest("[data-tabbar] [data-part='new']")) {
      askNewTab();
      return;
    }
    // ⌘-click on a Mac, Ctrl-click elsewhere, opens a page of the app in a new tab of this window.
    const link = target.closest("a[href]");
    if (link instanceof HTMLAnchorElement && opensInApp(link)) {
      const url = new URL(link.href);
      if (/^\/note\/[\da-f-]{36}$/.test(url.pathname) && url.searchParams.get("view") === "edit" && !event.shiftKey && !event.altKey) {
        event.preventDefault();
        askNewTab();
        window.location.assign(link.href);
        return;
      }
      if (link.closest('[data-part="add"]') && url.searchParams.get("add") === "1") {
        // Create through POST so the redirect opens the editor and GET stays read-only.
        const note = document.querySelector("form[data-new-note]");
        if (url.pathname === "/note/new" && note instanceof HTMLFormElement) {
          event.preventDefault();
          for (const name of ["catalog", "tag"]) {
            const field = note.elements.namedItem(name);
            if (field instanceof HTMLInputElement) field.value = url.searchParams.get(name) ?? "";
          }
          askNewTab();
          note.requestSubmit();
          return;
        }
        url.searchParams.set("back", location.pathname + location.search);
        link.href = url.href;
        askNewTab();
        return;
      }
    }
    if (
      link instanceof HTMLAnchorElement &&
      (event.metaKey || event.ctrlKey) &&
      !event.shiftKey &&
      !event.altKey &&
      opensInApp(link)
    ) {
      event.preventDefault();
      askNewTab();
      window.location.assign(link.href);
    }
  });
}
