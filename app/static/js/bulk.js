// @ts-check
// static/js/bulk.js — sends the rows ticked in a page's list with an action on them.
// Written by: hand.
// Read by: static/js/app.js; templates/components/menu.gohtml and templates/components/row.gohtml name its hooks.

/**
 * a hidden field of a form
 * @param {string} name the field's name
 * @param {string} value its value
 * @returns {HTMLInputElement}
 */
function hidden(name, value) {
  const field = document.createElement("input");
  field.type = "hidden";
  field.name = name;
  field.value = value;
  return field;
}

// An action on the ticked rows is a form that holds none of them: as it is sent, each ticked row's id joins it,
// with the address to come back to. With no row ticked nothing is sent.
document.addEventListener("submit", (event) => {
  const form = event.target;
  if (!(form instanceof HTMLFormElement) || form.dataset.bulk === undefined) {
    return;
  }
  const ticked = document.querySelectorAll('[data-library] [data-row] input[name="item"]:checked');
  if (ticked.length === 0) {
    event.preventDefault();
    return;
  }
  for (const box of ticked) {
    if (box instanceof HTMLInputElement) {
      form.append(hidden("item", box.value));
    }
  }
  form.append(hidden("back", `${location.pathname}${location.search}`));
});
