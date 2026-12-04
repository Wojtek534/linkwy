// @ts-check
// static/js/snippets.js — submits snippet switches and reloads the accepted order and move controls after a drag.
// Written by: hand.
// Read by: static/js/app.js; the Appearance handler assembles its forms from existing components.

/**
 * finds only an Appearance snippet switch's form, leaving every other switch alone
 * @param {Element} input a possible switch
 * @returns {HTMLFormElement | null}
 */
function snippetForm(input) {
  if (!(input instanceof HTMLInputElement) || !input.matches('[data-part="control"][role="switch"]')) {
    return null;
  }
  const form = input.form;
  if (!(form instanceof HTMLFormElement)) {
    return null;
  }
  const path = new URL(form.action, location.href).pathname;
  return path.startsWith("/settings/appearance/snippets/") && path.endsWith("/toggle") ? form : null;
}

for (const input of document.querySelectorAll('[data-part="control"][role="switch"]')) {
  const form = snippetForm(input);
  const submit = form?.querySelector('button[type="submit"]');
  if (submit instanceof HTMLButtonElement) {
    submit.hidden = true;
  }
}

document.addEventListener("change", (event) => {
  const input = event.target;
  if (input instanceof Element) {
    snippetForm(input)?.requestSubmit();
  }
});

// Dragging optimistically moves rows in a form with hx-swap="none". Reload after either acceptance or
// rejection to restore the persisted grouping, switches and keyboard move controls together.
document.addEventListener("htmx:afterRequest", (event) => {
  const form = event.target;
  if (
    !(form instanceof HTMLFormElement) ||
    !form.matches("[data-sortable-form]") ||
    new URL(form.action, location.href).pathname !== "/settings/appearance/snippets/order"
  ) {
    return;
  }
  location.reload();
});
