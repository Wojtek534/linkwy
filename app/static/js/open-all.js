// @ts-check
// static/js/open-all.js — opens the links of a workpod, reporting tabs the browser refuses.
// Written by: hand.
// Read by: static/js/app.js; the workpod heading and rows supply its hooks.

/**
 * opens each link synchronously during the user's click, with no opener available to the destination
 * @param {HTMLButtonElement} button the server's control and blocked-tab message
 * @returns {void}
 */
function openAll(button) {
  let blocked = false;
  for (const row of document.querySelectorAll('[data-library] [data-row][data-type="link"][data-address]')) {
    const address = row.getAttribute("data-address");
    if (!address) {
      continue;
    }
    let target;
    try {
      target = new URL(address);
    } catch {
      continue;
    }
    if (target.protocol !== "https:" && target.protocol !== "http:") {
      continue;
    }
    // Opening about:blank first lets us detect a refusal; noopener on window.open itself also returns null
    // for a successful tab. The blank page has no external content until its opener is removed.
    const tab = window.open("about:blank", "_blank");
    if (tab === null) {
      blocked = true;
      continue;
    }
    tab.opener = null;
    tab.location.replace(target.href);
  }
  if (blocked) {
    document.body.dispatchEvent(
      new CustomEvent("toast", {
        detail: { text: button.dataset.hookMessage ?? "", variant: "info" },
      }),
    );
  }
}

for (const button of document.querySelectorAll('button[data-hook="open-all"]')) {
  if (button instanceof HTMLButtonElement) {
    button.hidden = false;
    button.addEventListener("click", () => {
      button.closest("details")?.removeAttribute("open");
      openAll(button);
    });
  }
}
