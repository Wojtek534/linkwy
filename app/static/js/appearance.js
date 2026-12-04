// @ts-check
// static/js/appearance.js — on the desktop, asks every two seconds whether a theme's or a snippet's file changed, and loads the page's stylesheets again when one did.
// Written by: hand.
// Read by: static/js/app.js; templates/layouts/app.gohtml and templates/layouts/dev.gohtml name its hooks.

const WATCH_MS = 2000; // how often the page asks, while it is in view
const ASK_TIMEOUT_MS = 1500; // how long one asking may take, so two never overlap
const SHEET = "link[data-appearance]"; // a stylesheet of the account's look

/**
 * puts the stylesheets of the look in the place of the ones the page has, after the app's own and in their order
 * @param {string[]} links the stylesheets' addresses
 * @returns {void}
 */
function relink(links) {
  const old = [...document.head.querySelectorAll(SHEET)];
  const anchor = old.at(-1) ?? document.head.querySelector('link[rel="stylesheet"]');
  let last = anchor;
  for (const href of links) {
    const sheet = document.createElement("link");
    sheet.rel = "stylesheet";
    sheet.href = href;
    sheet.dataset.appearance = "";
    if (last === null) {
      document.head.append(sheet);
    } else {
      last.after(sheet);
    }
    last = sheet;
  }
  // The old ones go once the new ones stand, so the page is never without its look.
  for (const sheet of old) {
    sheet.remove();
  }
}

/**
 * asks for the look's stamp, and loads the stylesheets again where it moved
 * @param {string} address where the stamp is asked for
 * @returns {Promise<void>}
 */
async function ask(address) {
  if (document.visibilityState !== "visible") {
    return;
  }
  try {
    const response = await fetch(address, {
      headers: { accept: "application/json" },
      signal: AbortSignal.timeout(ASK_TIMEOUT_MS),
    });
    if (!response.ok) {
      return;
    }
    /** @type {unknown} */
    const answer = await response.json();
    if (typeof answer !== "object" || answer === null || !("stamp" in answer) || !("links" in answer)) {
      return;
    }
    const { stamp, links } = answer;
    if (
      typeof stamp !== "string" ||
      !Array.isArray(links) ||
      stamp === document.documentElement.dataset.appearanceStamp
    ) {
      return;
    }
    relink(links.filter((href) => typeof href === "string" && href.startsWith("/appearance/")));
    document.documentElement.dataset.appearanceStamp = stamp;
  } catch {
    // The next asking is two seconds away.
  }
}

const watch = document.documentElement.dataset.appearanceWatch;
if (watch !== undefined) {
  window.setInterval(() => {
    void ask(watch);
  }, WATCH_MS);
}

/** refreshes the account's stylesheets after an in-app stylesheet save, on either edition
 * @returns {Promise<void>}
 */
export async function refreshAppearance() {
  await ask("/appearance/stamp");
}
