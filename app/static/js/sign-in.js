// @ts-check
// static/js/sign-in.js — restores the submit button when the server's retry delay ends.
// Written by: hand.
// Read by: templates/pages/sign-in.gohtml.

import "./clipboard.js";

const notice = document.querySelector("[data-sign-in-delay]");
const submit = document.querySelector("main form button[type=submit]");
if (notice instanceof HTMLElement && submit instanceof HTMLButtonElement) {
  setTimeout(() => {
    submit.disabled = false;
    notice.textContent = "You can try again now.";
  }, Number(notice.dataset.signInDelay) * 1000);
}
