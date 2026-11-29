// @ts-check
// static/js/dialog.js — opens a dialog from the button that names it, and closes it from its own button or, a question, on a press outside.
// Written by: hand.
// Read by: static/js/app.js; templates/components/button.gohtml and dialog.gohtml name its hooks.

const INPUT = 'input:not([type="hidden"]), textarea, select'; // what a dialog's task is typed into

document.addEventListener("click", (event) => {
  const target = event.target;
  if (!(target instanceof Element)) {
    return;
  }
  // A dialog fills the screen with its backdrop: a press that lands on the dialog itself, not on what it holds,
  // is outside its window. It closes a question, never a task: what was typed is not lost to a stray press.
  if (target instanceof HTMLDialogElement && target.matches("[data-dialog]")) {
    if (target.querySelector(INPUT) === null) {
      target.close();
    }
    return;
  }
  const closer = target.closest("[data-dialog-close]");
  if (closer !== null) {
    const held = closer.closest("dialog");
    if (held instanceof HTMLDialogElement) {
      held.close();
    }
    return;
  }
  const opener = target.closest("[data-dialog-open]");
  const id = opener instanceof HTMLElement ? opener.dataset.dialogOpen : undefined;
  const dialog = id === undefined ? null : document.getElementById(id);
  if (dialog instanceof HTMLDialogElement && !dialog.open) {
    dialog.showModal();
  }
});
