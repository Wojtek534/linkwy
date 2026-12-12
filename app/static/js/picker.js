// @ts-check
// static/js/picker.js — shows a picker's filter and hides the options that do not match what is typed in it.
// Written by: hand.
// Read by: static/js/app.js; templates/components/picker.gohtml names its hooks.

/**
 * shows only the options whose words hold the filter's text, and says so when none does
 * @param {HTMLInputElement} filter the picker's filter
 * @returns {void}
 */
function narrow(filter) {
  const picker = filter.closest("[data-picker]");
  if (picker === null) {
    return;
  }
  const text = filter.value.trim().toLocaleLowerCase();
  let shown = 0;
  for (const option of picker.querySelectorAll('[data-part="option"]')) {
    if (!(option instanceof HTMLElement)) {
      continue;
    }
    const words = option.querySelector("label")?.textContent?.toLocaleLowerCase() ?? "";
    option.hidden = text !== "" && !words.includes(text);
    shown += option.hidden ? 0 : 1;
  }
  const none = picker.querySelector('[data-part="nomatch"]');
  if (none instanceof HTMLElement) {
    none.hidden = shown > 0;
  }
}

/**
 * shows the filter of every picker on the page or in a part just swapped in
 * @param {ParentNode} root where to look
 * @returns {void}
 */
export function reveal(root) {
  for (const picker of root.querySelectorAll("[data-batch]")) {
    updateSubmit(picker);
  }
  for (const filter of root.querySelectorAll('[data-picker] [data-part="filter"][hidden]')) {
    if (filter instanceof HTMLElement) {
      filter.hidden = false;
    }
  }
}

/** @param {Element} picker */
function updateSubmit(picker) {
  const group = picker.querySelector('[data-part="batch"]');
  const label = picker.querySelector('button[type="submit"] [data-part="label"]');
  const all = picker.querySelector("[data-pick-all]");
  const status = group?.querySelector('[role="status"]');
  const submit = picker.querySelector('button[type="submit"]');
  if (!(group instanceof HTMLElement && submit instanceof HTMLButtonElement && all instanceof HTMLButtonElement && status && label)) return;
  const count = picker.querySelectorAll('input[type="checkbox"]:checked').length;
  const visible = picker.querySelectorAll('[data-part="option"]:not([hidden])').length;
  group.hidden = false;
  status.textContent = visible === 1 ? "1 workpod" : visible + " workpods";
  all.disabled = visible === 0;
  const filtered = picker.querySelector('[data-part="option"][hidden]');
  const selected = visible > 0 && !picker.querySelector('[data-part="option"]:not([hidden]) input:not(:checked)');
  all.textContent = selected ? (filtered ? "Clear visible" : "Clear all") : (filtered ? "Select visible" : "Select all");
  submit.disabled = count === 0;
  label.textContent = count > 1 ? "Add " + count + " workpods" : "Add workpod";
}

document.addEventListener("click", (event) => {
  const picker = event.target instanceof Element ? event.target.closest("[data-pick-all]")?.closest("[data-batch]") : null;
  if (!picker) return;
  const boxes = picker.querySelectorAll('[data-part="option"]:not([hidden]) input[type="checkbox"]');
  const checked = Array.from(boxes).some((box) => box instanceof HTMLInputElement && !box.checked);
  for (const box of boxes) {
    if (box instanceof HTMLInputElement) box.checked = checked;
  }
  updateSubmit(picker);
});

document.addEventListener("input", (event) => {
  const filter = event.target;
  if (!(filter instanceof HTMLInputElement)) return;
  const picker = filter.closest("[data-picker]");
  if (!picker) return;
  if (filter.closest('[data-part="filter"]')) narrow(filter);
  if (picker.matches("[data-batch]")) updateSubmit(picker);
});

// Enter in the filter narrows the list and sends nothing: the picker is sent by its own button.
document.addEventListener("keydown", (event) => {
  const filter = event.target;
  if (
    event.key === "Enter" &&
    filter instanceof HTMLInputElement &&
    filter.closest('[data-picker] [data-part="filter"]')
  ) {
    event.preventDefault();
  }
});

reveal(document);
document.body.addEventListener("htmx:afterSwap", (event) => {
  if (event.target instanceof Element) {
    reveal(event.target);
  }
});
