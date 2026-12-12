// editor/src/editor.ts — mounts Markdown and CSS editors in shadow roots so styles use constructed stylesheets under the app's policy.

import { defaultKeymap, history, historyKeymap } from "@codemirror/commands";
import { css } from "@codemirror/lang-css";
import { markdown } from "@codemirror/lang-markdown";
import { Compartment } from "@codemirror/state";
import { highlightActiveLine, keymap } from "@codemirror/view";
import { GFM } from "@lezer/markdown";
import { basicSetup, EditorView } from "codemirror";
import { keep, kept } from "../../static/js/storage.js";
import { blockMenu } from "./blocks.ts";
import { noteCaret } from "./caret.ts";
import { livePreview } from "./live.ts";

/** Replaces each fallback textarea only after its CodeMirror editor has been constructed successfully. */
export function mountEditors(root: ParentNode = document): void {
  for (const frame of root.querySelectorAll("[data-editor]")) {
    const source = frame.querySelector("textarea");
    if (
      !(frame instanceof HTMLElement) ||
      !(source instanceof HTMLTextAreaElement) ||
      frame.dataset.enhanced !== undefined
    ) {
      continue;
    }
    const host = document.createElement("div");
    const shadow = host.attachShadow({ mode: "open" });
    frame.append(host);
    try {
      const isCss = frame.dataset.language === "css";
      const mode = new Compartment();
      const note = frame.closest("[data-note]");
      const controls = note?.querySelector("[data-editor-switch]");
      const setMode = (value: string): void => {
        const choice = value === "live" ? "live" : "source";
        frame.dataset.editorMode = choice;
        view.dom.dataset.editorMode = choice;
        view.dispatch({ effects: mode.reconfigure(choice === "live" ? livePreview() : []) });
        for (const button of controls?.querySelectorAll("[data-editor-choice]") ?? []) {
          button.setAttribute(
            "aria-checked",
            String(button instanceof HTMLElement && button.dataset.editorChoice === choice),
          );
        }
      };
      const initialMode = kept("lw-note-editor") === "live" ? "live" : "source";
      const view = new EditorView({
        doc: source.value,
        parent: shadow,
        extensions: [
          isCss
            ? basicSetup
            : [history(), keymap.of([...defaultKeymap, ...historyKeymap]), noteCaret(), highlightActiveLine()],
          isCss ? css() : markdown({ extensions: [GFM] }),
          isCss ? [] : blockMenu(),
          isCss ? [] : mode.of(initialMode === "live" ? livePreview() : []),
          EditorView.editable.of(!frame.hasAttribute("data-readonly")),
          EditorView.domEventHandlers({
            beforeinput(event, view) {
              if (
                event.inputType !== "insertText" ||
                event.data === null ||
                event.isComposing ||
                view.state.selection.main.empty
              ) {
                return false;
              }
              // Chromium otherwise preserves selected formatting with a native inline style,
              // which the app's policy refuses. A transaction keeps the edit and undo history in CodeMirror.
              event.preventDefault();
              view.dispatch({
                ...view.state.replaceSelection(event.data),
                userEvent: "input.type",
                scrollIntoView: true,
              });
              return true;
            },
          }),
          EditorView.lineWrapping,
          EditorView.contentAttributes.of({
            "aria-label": frame.querySelector("label")?.textContent ?? "Markdown",
            spellcheck: frame.dataset.language === "css" ? "false" : "true",
            "aria-readonly": String(frame.hasAttribute("data-readonly")),
          }),
          isCss ? [] : liveTheme,
          EditorView.theme({
            "&": {
              minHeight: "24rem",
              color: "var(--editor-content)",
              backgroundColor: "var(--editor-surface)",
              border: "1px solid var(--editor-line)",
              borderRadius: "var(--radius-lg)",
              fontSize: "var(--font-size-sm)",
            },
            "&.cm-focused": { outline: "1px solid var(--color-focus)" },
            ".cm-scroller": { fontFamily: "var(--font-monospace)", lineHeight: "var(--line-height-code)" },
            ".cm-content": { padding: "var(--space-4)", caretColor: "var(--color-accent)" },
            ".cm-gutters": {
              backgroundColor: "var(--editor-surface)",
              color: "var(--color-content-muted)",
              borderColor: "var(--editor-line)",
            },
            ".cm-activeLine, .cm-activeLineGutter": { backgroundColor: "var(--color-surface-hover)" },
            ".cm-selectionBackground, &.cm-focused .cm-selectionBackground": {
              backgroundColor: "var(--color-accent-subtle)",
            },
          }),
          EditorView.updateListener.of((update) => {
            if (update.docChanged) {
              source.value = update.state.doc.toString();
              source.dispatchEvent(new Event("input", { bubbles: true }));
            }
          }),
        ],
      });
      if (!isCss) {
        setMode(initialMode);
        if (controls instanceof HTMLElement) {
          for (const option of controls.querySelectorAll("[data-editor-option]")) {
            if (option instanceof HTMLElement) {
              option.hidden = false;
            }
          }
        }
        frame.addEventListener("editor-mode", (event) => {
          if (event instanceof CustomEvent && (event.detail === "live" || event.detail === "source")) {
            setMode(event.detail);
            keep("lw-note-editor", event.detail);
          }
        });
      }
      source.hidden = true;
      frame.dataset.enhanced = "";
    } catch (error) {
      host.remove();
      console.error("editor: could not initialize; the textarea remains available", error);
    }
  }
}

/** Live and Source share the reading column; all rendered Markdown styling stays in the shadow sheet. */
const liveTheme = EditorView.theme({
  "&": { border: "0", borderRadius: "0", backgroundColor: "transparent", fontSize: "var(--font-size-base)" },
  ".cm-scroller": {
    "--block-gutter": "calc(2 * var(--space-6) + var(--space-1))",
    fontFamily: "var(--font-text)",
    lineHeight: "var(--note-leading)",
    marginLeft: "clamp(calc(-1 * var(--block-gutter)), calc(50% - 50cqi), 0px)",
  },
  // Borrow only the space actually available beside the centred note column.
  ".cm-content": { padding: "0", marginLeft: "var(--block-gutter)", minHeight: "24rem" },
  ".cm-block-anchor": { display: "inline-block", position: "relative", width: "0", height: "0" },
  ".cm-block-controls": {
    position: "absolute",
    right: "var(--space-1)",
    top: "-1em",
    display: "flex",
    backgroundColor: "var(--color-surface)",
    borderRadius: "var(--radius-sm)",
  },
  ".cm-block-controls button": {
    width: "var(--space-6)",
    height: "var(--space-6)",
    padding: "0",
    border: "0",
    borderRadius: "var(--radius-sm)",
    backgroundColor: "transparent",
    color: "var(--color-content-muted)",
    fontFamily: "var(--font-interface)",
    fontSize: "var(--font-size-base)",
    fontWeight: "400",
    flexShrink: "0",
    cursor: "pointer",
    lineHeight: "1",
  },
  ".cm-block-controls button:hover": { backgroundColor: "var(--color-surface-hover)", color: "var(--color-content)" },
  ".cm-block-controls button:active": { backgroundColor: "var(--color-surface-active)" },
  ".cm-block-controls button:focus-visible": { outline: "1px solid var(--color-focus)" },
  ".cm-block-controls [draggable]": { cursor: "grab" },
  ".cm-block-drop-before": { boxShadow: "0 -2px var(--color-accent)" },
  ".cm-block-drop-after": { boxShadow: "0 2px var(--color-accent)" },
  ".cm-tooltip.cm-tooltip-autocomplete": {
    backgroundColor: "var(--color-surface-raised)",
    color: "var(--color-content)",
    border: "1px solid var(--color-line)",
    borderRadius: "var(--radius-lg)",
    boxShadow: "var(--shadow-md)",
    fontFamily: "var(--font-text)",
    fontSize: "var(--font-size-sm)",
    maxWidth: "100%",
  },
  ".cm-tooltip.cm-tooltip-autocomplete > ul": { fontFamily: "var(--font-text)", maxHeight: "20rem" },
  ".cm-tooltip.cm-tooltip-autocomplete > ul > li": {
    padding: "var(--space-1) var(--space-3)",
    minHeight: "var(--space-6)",
  },
  ".cm-tooltip-autocomplete > ul > li:hover": { backgroundColor: "var(--color-surface-hover)" },
  ".cm-tooltip-autocomplete > ul > li[aria-selected]": {
    backgroundColor: "var(--color-accent-subtle)",
    color: "var(--color-content)",
    outline: "1px solid var(--color-focus)",
    outlineOffset: "-1px",
  },
  "&[data-editor-mode=source] .cm-scroller": {
    fontFamily: "var(--font-monospace)",
    fontSize: "var(--font-size-sm)",
    lineHeight: "var(--note-source-leading)",
  },
  ".cm-line": { padding: "0", overflowWrap: "anywhere" },
  ".cm-line + .cm-line": { marginTop: "var(--space-1)" },
  ".cm-live-h1, .cm-live-h2, .cm-live-h3, .cm-live-h4, .cm-live-h5, .cm-live-h6": {
    color: "var(--color-content)",
    fontWeight: "var(--font-weight-semibold)",
    lineHeight: "var(--line-height-heading)",
  },
  "&.cm-focused": { outline: "none" },
  ".cm-activeLine": { backgroundColor: "var(--color-surface-hover)" },
  ".cm-live-h1": { fontSize: "var(--note-h1)" },
  ".cm-live-h2": { fontSize: "var(--note-h2)" },
  ".cm-live-h3": { fontSize: "var(--note-h3)" },
  ".cm-live-h4, .cm-live-h5, .cm-live-h6": { fontSize: "var(--note-h4)" },
  ".cm-live-strong": { color: "var(--color-content)", fontWeight: "var(--font-weight-semibold)" },
  ".cm-live-em": { fontStyle: "italic" },
  ".cm-live-strike": { textDecoration: "line-through", color: "var(--color-content-muted)" },
  ".cm-live-code": {
    fontFamily: "var(--font-monospace)",
    fontSize: "0.875em",
    backgroundColor: "var(--color-surface-subtle)",
    border: "1px solid var(--color-line-subtle)",
    borderRadius: "var(--radius-sm)",
    padding: "0.0625rem 0.3125rem",
  },
  ".cm-live-link": {
    color: "var(--color-accent)",
    textDecoration: "underline",
    textUnderlineOffset: "3px",
    cursor: "pointer",
  },
  ".cm-live-link:hover": { color: "var(--color-accent-hover)", textDecorationThickness: "2px" },
  ".cm-live-link:focus-visible": { outline: "1px solid var(--color-focus)" },
  ".cm-live-picture": { display: "inline-flex", alignItems: "center", gap: "var(--space-1)" },
  ".cm-live-picture svg": { width: "1rem", height: "1rem", fill: "currentColor", flexShrink: "0" },
  ".cm-live-task": { accentColor: "var(--color-accent)", verticalAlign: "middle", cursor: "pointer" },
  ".cm-live-bullet": { display: "inline-block", width: "1em", textAlign: "center" },
  ".cm-live-rule": { display: "inline-block", width: "100%", borderTop: "1px solid var(--color-line-subtle)" },
  ".cm-live-quote": {
    borderLeft: "2px solid var(--color-line)",
    paddingLeft: "var(--space-4)",
    color: "var(--color-content-muted)",
  },
  ".cm-live-block, .cm-live-table": {
    fontFamily: "var(--font-monospace)",
    fontSize: "var(--font-size-sm)",
    lineHeight: "var(--note-source-leading)",
  },
  ".cm-line.cm-live-fence": { height: "0", minHeight: "0", lineHeight: "0", fontSize: "0", margin: "0" },
  ".cm-live-block.cm-live-block-start": {
    borderTop: "1px solid var(--note-code-edge)",
    borderTopLeftRadius: "var(--radius-lg)",
    borderTopRightRadius: "var(--radius-lg)",
    paddingTop: "var(--space-2)",
  },
  ".cm-live-block.cm-live-block-end": {
    borderBottom: "1px solid var(--note-code-edge)",
    borderBottomLeftRadius: "var(--radius-lg)",
    borderBottomRightRadius: "var(--radius-lg)",
    paddingBottom: "var(--space-2)",
  },
  ".cm-live-block": {
    backgroundColor: "var(--note-code-surface)",
    padding: "0 var(--space-3)",
    borderLeft: "1px solid var(--note-code-edge)",
    borderRight: "1px solid var(--note-code-edge)",
  },
});

mountEditors();
