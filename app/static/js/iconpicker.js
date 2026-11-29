// @ts-check
// static/js/iconpicker.js — draws an icon picker in the colour its form's colour picker holds, and shows the chosen icon in its preview.
// Written by: hand.
// Read by: static/js/app.js; templates/components/iconpicker.gohtml and colorpicker.gohtml name its hooks.

document.addEventListener("change", (event) => {
  const input = event.target;
  if (!(input instanceof HTMLInputElement) || input.type !== "radio") {
    return;
  }
  const scope = input.form ?? document;
  // A colour chosen in a form colours its icon pickers and their previews.
  if (input.closest(".lw-colorpicker")) {
    for (const picker of scope.querySelectorAll("[data-iconpicker], [data-iconpicker] [data-part='preview']")) {
      if (picker instanceof HTMLElement) {
        picker.dataset.color = input.value;
      }
    }
    return;
  }
  // An icon chosen shows in the preview; None shows the fallback.
  const picker = input.closest("[data-iconpicker]");
  const preview = picker?.querySelector('[data-part="preview-icon"]');
  if (!(preview instanceof HTMLElement)) {
    return;
  }
  const fallback = picker?.querySelector('template[data-part="fallback"]');
  const drawing =
    input.value === ""
      ? fallback instanceof HTMLTemplateElement
        ? fallback.content.firstElementChild
        : null
      : input.nextElementSibling?.querySelector("svg");
  preview.replaceChildren(...(drawing instanceof Element ? [drawing.cloneNode(true)] : []));
});
