// @ts-check
// static/js/note-display.js — previews the four note display choices before the account saves them.
// Written by: hand.
// Read by: static/js/app.js.

/**
 * Each control copies a fixed word to the sample alone; leaving the page discards the preview.
 * @returns {void}
 */
function mountNoteDisplay() {
  const section = document.getElementById("appearance-notes");
  const sample = section?.querySelector(".lw-markdown");
  if (!(section instanceof HTMLElement) || !(sample instanceof HTMLElement)) {
    return;
  }
  const choices = ["width", "spacing", "headings", "code"];
  /** @returns {void} */
  const update = () => {
    for (const choice of choices) {
      const control = section.querySelector(`[name="note_${choice}"]`);
      if (control instanceof HTMLSelectElement) {
        sample.setAttribute(`data-note-${choice}`, control.value);
      }
    }
  };
  section.addEventListener("change", update);
  update();
}

mountNoteDisplay();
