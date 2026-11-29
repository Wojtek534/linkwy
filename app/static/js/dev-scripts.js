// @ts-check
// static/js/dev-scripts.js — proves on a development page that htmx and Alpine, with its six plugins, run under the page's content policy.
// Written by: hand.
// Read by: templates/pages/dev_scripts.gohtml.

import { mark } from "./dev-mark.js";

const SETTLE_MS = 800; // how long a collapse, a focus trap and an anchor take to settle before they are read
const PERSIST_KEY = "lw-dev-scripts-visits"; // where the persist plugin keeps the probe's count

/**
 * the element a check reads, by its `data-probe-…` attribute, or null where the page has none
 * @param {string} hook the attribute's name
 * @returns {HTMLElement | null}
 */
function probeElement(hook) {
  const element = document.querySelector(`[${hook}]`);
  return element instanceof HTMLElement ? element : null;
}

/**
 * the count the persist plugin has stored, or null where the browser holds none or refuses to say
 * @returns {number | null}
 */
function storedVisits() {
  try {
    const stored = localStorage.getItem(PERSIST_KEY);
    const count = stored === null ? null : Number(JSON.parse(stored));
    return count === null || Number.isNaN(count) ? null : count;
  } catch {
    return null;
  }
}

/** the page's Alpine component: each field and method is named by an attribute of the page */
class ScriptsProbe {
  open = false;
  trapped = false;
  seen = false;
  visits = Alpine.$persist(0).as(PERSIST_KEY);

  /**
   * runs when Alpine builds the component: lets the plugins take hold of the page, sets each to work, then reads what each did
   * @returns {void}
   */
  init() {
    mark("alpine", true);
    this.visits += 1;
    setTimeout(() => {
      const collapse = probeElement("data-probe-collapse");
      const hiddenAtRest = collapse?.hidden === true;
      this.open = true;
      this.trapped = true;
      setTimeout(() => {
        this.read(collapse, hiddenAtRest);
      }, SETTLE_MS);
    }, 0);
  }

  /**
   * called by the intersect plugin when its element comes into view
   * @returns {void}
   */
  markSeen() {
    this.seen = true;
  }

  /**
   * reads what each plugin left on the page and marks its row
   * @param {HTMLElement | null} collapse the element the collapse plugin opens
   * @param {boolean} hiddenAtRest whether the collapse plugin had it hidden before it was opened
   * @returns {void}
   */
  read(collapse, hiddenAtRest) {
    mark("persist", storedVisits() === this.visits);
    mark("collapse", hiddenAtRest && collapse !== null && collapse.offsetHeight > 0);
    mark("focus", document.activeElement === probeElement("data-probe-focus"));
    this.trapped = false;
    mark("intersect", this.seen);
    const anchored = probeElement("data-probe-anchor");
    mark("anchor", anchored !== null && anchored.style.left !== "");
    const list = probeElement("data-probe-sort");
    mark("sort", list !== null && Object.keys(list).some((key) => key.startsWith("Sortable")));
    mark("htmx", probeElement("data-probe-fragment") !== null);
    mark("htmx-config", !htmx.config.allowEval && !htmx.config.allowScriptTags && !htmx.config.includeIndicatorStyles);
    const policy = document.querySelector('[data-probe="policy"]');
    if (policy instanceof HTMLElement && policy.dataset.result === undefined) {
      mark("policy", true);
    }
    document.documentElement.dataset.probeDone = "true";
  }
}

// A refusal by the content policy is a failed check of its own: the page names what was refused.
document.addEventListener("securitypolicyviolation", (event) => {
  mark("policy", false, `${event.violatedDirective} refused ${event.blockedURI}`);
});

// Alpine starts after this module has run, and builds the component where the page names it.
document.addEventListener("alpine:init", () => {
  Alpine.data("scriptsProbe", () => new ScriptsProbe());
});

mark("module", true);
