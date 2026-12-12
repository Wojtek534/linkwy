// @ts-check
// static/js/dropdown.js — holds an open dropdown's panel to the window, and closes it on a press elsewhere, on Escape and when the page moves.
// Written by: hand.
// Read by: static/js/app.js; templates/components/dropdown.gohtml names its hooks, styles/components/dropdown.css the placed panel.

const OPEN_DROPDOWN = "details[data-dropdown][open]"; // a dropdown whose panel is shown
const GAP = 4; // the space between a trigger and its panel, and between a panel and the window's edge, in pixels

/**
 * places an open dropdown's panel by its trigger, held to the window: under the trigger, or over it where there
 * is no room under; from its start, or from its end where the dropdown asks or there is no room
 * @param {HTMLDetailsElement} dropdown the open dropdown
 * @returns {void}
 */
function place(dropdown) {
  const trigger = dropdown.querySelector("summary");
  const panel = dropdown.querySelector('[data-part="panel"]');
  if (!(trigger instanceof HTMLElement) || !(panel instanceof HTMLElement)) {
    return;
  }
  panel.dataset.placed = "";
  const at = trigger.getBoundingClientRect();
  if (dropdown.hasAttribute("data-select-menu")) {
    panel.style.width = `${at.width}px`;
    const available = Math.max(at.top, window.innerHeight - at.bottom) - 2 * GAP;
    panel.style.maxHeight = `${Math.min(available, 360)}px`;
  }
  const width = panel.offsetWidth;
  const height = panel.offsetHeight;
  const fromEnd = dropdown.dataset.align === "end" || at.left + width > window.innerWidth - GAP;
  const left = fromEnd ? at.right - width : at.left;
  const under = at.bottom + GAP;
  const top = under + height > window.innerHeight - GAP && at.top - GAP - height >= GAP ? at.top - GAP - height : under;
  panel.style.left = `${Math.max(GAP, Math.min(left, window.innerWidth - GAP - width))}px`;
  panel.style.top = `${top}px`;
}

/**
 * closes every open dropdown but the one given
 * @param {Element | null} kept the dropdown that stays open, if any
 * @returns {void}
 */
function closeOthers(kept) {
  for (const dropdown of document.querySelectorAll(OPEN_DROPDOWN)) {
    if (dropdown !== kept) {
      dropdown.removeAttribute("open");
    }
  }
}

// A dropdown that opens is placed, and is the only one open. The event does not rise, so it is caught on its way down.
document.addEventListener(
  "toggle",
  (event) => {
    const dropdown = event.target;
    if (dropdown instanceof HTMLDetailsElement && dropdown.matches(OPEN_DROPDOWN)) {
      closeOthers(dropdown);
      place(dropdown);
    }
  },
  true,
);

// A press outside an open dropdown closes it.
document.addEventListener("click", (event) => {
  const trigger = event.target instanceof Element ? event.target.closest("[data-dropdown] > summary") : null;
  const dropdown = trigger?.parentElement;
  if (dropdown instanceof HTMLDetailsElement && !event.defaultPrevented) {
    // Native toggle is queued: placing in that later event can expose the unplaced panel for one paint.
    event.preventDefault();
    dropdown.open = !dropdown.open;
    if (dropdown.open) {
      closeOthers(dropdown);
      place(dropdown);
    }
  }
  const inside = event.target instanceof Element ? event.target.closest(OPEN_DROPDOWN) : null;
  closeOthers(inside);
});

// A panel held to the window would be left behind by what moves under it: a scroll outside the panel, or a
// window that changes size, closes the dropdown.
document.addEventListener(
  "scroll",
  (event) => {
    const moved = event.target;
    const inside = moved instanceof Element ? moved.closest(OPEN_DROPDOWN) : null;
    closeOthers(inside);
  },
  true,
);
window.addEventListener("resize", () => {
  closeOthers(null);
});

// Escape closes the dropdown the focus is in, and hands the focus back to its button.
document.addEventListener("keydown", (event) => {
  const dropdown = event.target instanceof Element ? event.target.closest(OPEN_DROPDOWN) : null;
  if (event.key !== "Escape" || !(dropdown instanceof HTMLDetailsElement)) {
    return;
  }
  event.preventDefault();
  dropdown.open = false;
  const trigger = dropdown.querySelector("summary");
  if (trigger instanceof HTMLElement) {
    trigger.focus();
  }
});

// Keep the select as the submitted value and the fallback when scripting is unavailable.
/** @param {ParentNode} root */
export function startSelects(root) {
  for (const dropdown of root.querySelectorAll("[data-select-menu][hidden]")) {
    const field = dropdown.closest(".lw-select");
    const select = field?.querySelector("select");
    const trigger = dropdown.querySelector("summary");
    const caption = dropdown.querySelector("[data-selection]");
    const menu = dropdown.querySelector("[data-menu]");
    const check = dropdown.querySelector('[data-part="check"]');
    if (!(dropdown instanceof HTMLDetailsElement) || !select?.options.length || !trigger || !caption || !menu || !check) continue;

    const label = select.labels?.[0];
    const icon = dropdown.querySelector("template");
    const items = Array.from(select.options, (option, index) => {
      const item = document.createElement("button");
      item.type = "button";
      item.dataset.part = "item";
      item.setAttribute("role", "menuitemradio");
      if (icon && option.value) {
        const glyph = icon.content.cloneNode(true);
        if (option.dataset.color) {
          const tint = document.createElement("span");
          tint.dataset.part = "icon";
          tint.dataset.color = option.dataset.color;
          tint.append(glyph);
          item.append(tint);
        } else {
          item.append(glyph);
        }
      }
      item.appendChild(document.createElement("span")).textContent = option.label;
      item.disabled = option.disabled;
      item.addEventListener("click", () => {
        dropdown.open = false;
        trigger.focus();
        if (select.selectedIndex === index) return;
        select.selectedIndex = index;
        select.dispatchEvent(new Event("input", { bubbles: true }));
        select.dispatchEvent(new Event("change", { bubbles: true }));
      });
      menu.append(item);
      return item;
    });
    const sync = () => {
      caption.textContent = select.selectedOptions[0]?.label ?? "";
      trigger.setAttribute("aria-label", [label?.textContent, caption.textContent].join(", "));
      items.forEach((item, index) => {
        const selected = index === select.selectedIndex;
        item.setAttribute("aria-checked", String(selected));
        if (selected) item.append(check);
      });
    };
    // Keep native-style typing for long lists of names.
    let prefix = "";
    let lastKey = 0;
    dropdown.addEventListener("keydown", (event) => {
      if (event.key.length !== 1 || event.key === " " || event.metaKey || event.ctrlKey || event.altKey) return;
      event.preventDefault();
      prefix = (event.timeStamp - lastKey < 600 ? prefix : "") + event.key.toLocaleLowerCase();
      lastKey = event.timeStamp;
      dropdown.open = true;
      items.find((item) => item.textContent?.toLocaleLowerCase().startsWith(prefix))?.focus();
    });
    select.addEventListener("change", sync);
    select.form?.addEventListener("reset", () => requestAnimationFrame(sync));
    label?.addEventListener("click", (event) => {
      event.preventDefault();
      trigger.focus();
    });
    dropdown.addEventListener("toggle", () => {
      if (dropdown.open && !menu.contains(document.activeElement)) items[select.selectedIndex]?.focus();
    });
    sync();
    select.hidden = true;
    select.parentElement?.setAttribute("hidden", "");
    dropdown.hidden = false;
  }
}

startSelects(document);
