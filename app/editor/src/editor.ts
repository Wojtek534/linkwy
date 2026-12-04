// editor/src/editor.ts — mounts Markdown editors in shadow roots so styles use constructed stylesheets under the app's policy.

import { markdown } from "@codemirror/lang-markdown";
import { basicSetup, EditorView } from "codemirror";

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
      new EditorView({
        doc: source.value,
        parent: shadow,
        extensions: [
          basicSetup,
          markdown(),
          EditorView.lineWrapping,
          EditorView.contentAttributes.of({
            "aria-label": frame.querySelector("label")?.textContent ?? "Markdown",
            spellcheck: "true",
          }),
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
      source.hidden = true;
      frame.dataset.enhanced = "";
    } catch (error) {
      host.remove();
      console.error("editor: could not initialize; the textarea remains available", error);
    }
  }
}

mountEditors();
