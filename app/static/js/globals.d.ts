// static/js/globals.d.ts — the globals the vendored scripts put on a page, as far as the app's modules use them.
// Written by: hand.
// Read by: static/js/dev-scripts.js, static/js/library.js, and the compiler that checks the app's modules.

/** what `$persist` hands back: the value, kept in the browser's storage under a key */
interface AlpinePersisted<T> {
  as(key: string): T;
}

/** Alpine, in its build for a strict content policy (static/vendor/alpine-csp.min.js) */
interface AlpineGlobal {
  data(name: string, factory: () => object): void;
  $persist<T>(value: T): AlpinePersisted<T>;
}

/** htmx (static/vendor/htmx.min.js) */
interface HtmxGlobal {
  config: { allowEval: boolean; allowScriptTags: boolean; includeIndicatorStyles: boolean };
  ajax(verb: string, path: string, context: { target: Element; swap: string }): Promise<void>;
}

declare const Alpine: AlpineGlobal;
declare const htmx: HtmxGlobal;
