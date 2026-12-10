// @ts-check
// static/js/divider.js — sizes a region by pointer or keys and restores the browser's kept dimensions.
// Written by: hand.
// Read by: static/js/app.js; templates/components/divider.gohtml and layouts/app.gohtml.

import { keep, keptWidth } from "./storage.js";

const KEY_STEP = 16; // pixels moved by one arrow press, Reading's divider contract
const PAGE_MIN = 360; // pixels reserved for the workbench's page
const DESKTOP = "(width >= 48rem)"; // the workbench has dividers at desktop width alone

for (const handle of document.querySelectorAll("[data-divider]")) {
  if (!(handle instanceof HTMLElement)) {
    continue;
  }
  const region = document.getElementById(handle.dataset.controls ?? "");
  const frame = handle.closest("[data-shell], [data-divider-frame]");
  const property = handle.dataset.property ?? "";
  const key = handle.dataset.key ?? "";
  const low = Number(handle.dataset.min);
  const high = Number(handle.dataset.max);
  const start = Number(handle.dataset.start);
  if (
    !(region instanceof HTMLElement) ||
    !(frame instanceof HTMLElement) ||
    !property.startsWith("--") ||
    !key ||
    !Number.isFinite(low) ||
    !Number.isFinite(high) ||
    !Number.isFinite(start) ||
    low > high
  ) {
    continue;
  }
  const sizedRegion = region;
  const sizedFrame = frame;
  const isDown = handle.dataset.divider === "down";
  const isReverse = handle.hasAttribute("data-reverse");
  const isShell = frame.hasAttribute("data-shell");
  let requested = keptWidth(key, start, low, high);
  let pointer = -1;
  let origin = 0;
  let initial = 0;

  /** the current bounds, preserving space for the page and the other panel @returns {[number, number]} */
  function bounds() {
    if (!isShell) {
      return [low, high];
    }
    const side = sizedFrame.querySelector("[data-sidebar]");
    const pane = sizedFrame.querySelector(":scope > [data-pane]");
    const sideWidth = side?.getBoundingClientRect().width ?? 0;
    const paneMinimum = pane instanceof HTMLElement && !pane.hidden ? 280 : 0;
    const available =
      key === "lw-pane-width"
        ? Math.min(innerWidth / 2, innerWidth - sideWidth - PAGE_MIN)
        : Math.max(low, innerWidth - PAGE_MIN - paneMinimum);
    const upper = Math.max(0, Math.min(high, available));
    return [Math.min(low, upper), upper];
  }

  /** the measured size, including a temporary narrowing @returns {number} */
  function size() {
    return Math.round(isDown ? sizedRegion.getBoundingClientRect().height : sizedRegion.getBoundingClientRect().width);
  }

  /** restores the desired size without writing a temporary narrowing to storage @returns {void} */
  function draw() {
    sizedFrame.style.setProperty(property, `${requested}px`);
    const [minimum, maximum] = bounds();
    const value = size();
    handle.setAttribute("aria-valuemin", String(minimum));
    handle.setAttribute("aria-valuemax", String(Math.floor(maximum)));
    handle.setAttribute("aria-valuenow", String(value));
    handle.setAttribute("aria-valuetext", `${value} pixels`);
    const label = handle.querySelector('[data-part="value"]');
    if (label !== null) {
      label.textContent = `${value} px`;
    }
  }

  /** keeps only a deliberate resize @param {number} value the requested size @returns {void} */
  function resize(value) {
    const [minimum, maximum] = bounds();
    requested = Math.max(low, Math.round(Math.max(minimum, Math.min(maximum, value))));
    keep(key, String(requested));
    draw();
  }

  /** restores the preferred default even while CSS must draw it narrower @returns {void} */
  function reset() {
    requested = start;
    keep(key, String(start));
    draw();
  }

  handle.addEventListener("keydown", (event) => {
    const decrease = isDown ? "ArrowUp" : "ArrowLeft";
    const increase = isDown ? "ArrowDown" : "ArrowRight";
    const [minimum, maximum] = bounds();
    let next = size();
    if (event.key === "Home") {
      next = minimum;
    } else if (event.key === "End") {
      next = maximum;
    } else if (event.key === "Enter") {
      event.preventDefault();
      reset();
      return;
    } else if (event.key === decrease) {
      next += isReverse ? KEY_STEP : -KEY_STEP;
    } else if (event.key === increase) {
      next += isReverse ? -KEY_STEP : KEY_STEP;
    } else {
      return;
    }
    event.preventDefault();
    resize(next);
  });
  handle.addEventListener("dblclick", reset);
  handle.addEventListener("pointerdown", (event) => {
    if (event.button !== 0 || (isShell && !matchMedia(DESKTOP).matches)) {
      return;
    }
    event.preventDefault();
    handle.focus();
    pointer = event.pointerId;
    origin = isDown ? event.clientY : event.clientX;
    initial = size();
    handle.setPointerCapture(pointer);
    handle.setAttribute("data-dragging", "");
  });
  handle.addEventListener("pointermove", (event) => {
    if (pointer !== event.pointerId) {
      return;
    }
    const delta = (isDown ? event.clientY : event.clientX) - origin;
    resize(initial + delta * (isReverse ? -1 : 1));
  });
  handle.addEventListener("pointerup", (event) => {
    if (pointer === event.pointerId) {
      handle.releasePointerCapture(pointer);
    }
  });
  handle.addEventListener("lostpointercapture", () => {
    pointer = -1;
    handle.removeAttribute("data-dragging");
  });
  handle.addEventListener("pointercancel", () => {
    pointer = -1;
    handle.removeAttribute("data-dragging");
  });
  window.addEventListener("storage", (event) => {
    if (event.key === key || event.key === null) {
      requested = keptWidth(key, start, low, high);
      draw();
    }
  });
  const observer = new ResizeObserver(draw);
  observer.observe(region);
  // A pane opening or a sidebar folding changes the usable limits without a window resize.
  const changes = new MutationObserver(draw);
  changes.observe(frame, { subtree: true, attributes: true, attributeFilter: ["hidden", "data-folded"] });
  window.addEventListener("resize", draw);
  draw();
}
