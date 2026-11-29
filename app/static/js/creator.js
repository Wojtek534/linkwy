// @ts-check
// static/js/creator.js — in the first run, ticks a group's templates from the group's box, shows the box as all, some or none, and keeps the count of what is chosen.
// Written by: hand.
// Read by: static/js/app.js; templates/components/creator.gohtml names its hooks.

const TEMPLATE_BOX = '[data-part="template"] input[type="checkbox"]'; // a template's box

/**
 * the count of a noun, the noun in the plural where the count is not one
 * @param {number} count how many
 * @param {string} noun what is counted
 * @returns {string}
 */
function countOf(count, noun) {
  return count === 1 ? `1 ${noun}` : `${count} ${noun}s`;
}

/**
 * brings a group's box, its count and the creator's total up to the templates ticked
 * @param {Element} creator the first run's form
 * @returns {void}
 */
function update(creator) {
  let templates = 0;
  let rules = 0;
  for (const group of creator.querySelectorAll('[data-part="group"]')) {
    const boxes = [...group.querySelectorAll(TEMPLATE_BOX)].filter((box) => box instanceof HTMLInputElement);
    const ticked = boxes.filter((box) => box instanceof HTMLInputElement && box.checked);
    const all = group.querySelector('[data-part="group-box"] input');
    if (all instanceof HTMLInputElement) {
      all.checked = ticked.length === boxes.length && boxes.length > 0;
      all.indeterminate = ticked.length > 0 && ticked.length < boxes.length;
      all.dataset.state = all.checked ? "all" : ticked.length > 0 ? "some" : "none";
    }
    const chosen = group.querySelector('[data-part="chosen"]');
    if (chosen !== null) {
      chosen.textContent = String(ticked.length);
    }
    templates += ticked.length;
    for (const box of ticked) {
      const row = box.closest('[data-part="template"]');
      rules += row instanceof HTMLElement ? Number(row.dataset.rules ?? "0") : 0;
    }
  }
  const total = creator.querySelector('[data-part="total"]');
  if (total instanceof HTMLElement) {
    total.textContent = `${countOf(templates, total.dataset.noun ?? "template")} and ${countOf(rules, "rule")} chosen`;
  }
}

// A group's box shows once the script can tick the group with it.
for (const creator of document.querySelectorAll("[data-creator]")) {
  for (const box of creator.querySelectorAll('[data-part="group-box"]')) {
    if (box instanceof HTMLElement) {
      box.hidden = false;
    }
  }
  update(creator);
}

document.addEventListener("change", (event) => {
  const box = event.target;
  const creator = box instanceof Element ? box.closest("[data-creator]") : null;
  if (!(box instanceof HTMLInputElement) || creator === null) {
    return;
  }
  if (box.closest('[data-part="group-box"]')) {
    for (const template of box.closest('[data-part="group"]')?.querySelectorAll(TEMPLATE_BOX) ?? []) {
      if (template instanceof HTMLInputElement) {
        template.checked = box.checked;
      }
    }
  }
  update(creator);
});
