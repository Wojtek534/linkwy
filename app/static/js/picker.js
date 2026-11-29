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
function reveal(root) {
  for (const filter of root.querySelectorAll('[data-picker] [data-part="filter"][hidden]')) {
    if (filter instanceof HTMLElement) {
      filter.hidden = false;
    }
  }
}

document.addEventListener("input", (event) => {
  const filter = event.target;
  if (filter instanceof HTMLInputElement && filter.closest('[data-picker] [data-part="filter"]')) {
    narrow(filter);
  }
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
