// editor/src/caret.ts — keeps the drawn and native carets visible in every theme.

import type { Extension } from "@codemirror/state";
import { drawSelection, EditorView } from "@codemirror/view";

/** A blinking drawn caret and the browser fallback share the theme's accent. */
export function noteCaret(): Extension {
  return [
    drawSelection({ cursorBlinkRate: 1000 }),
    EditorView.theme({
      ".cm-content": { caretColor: "var(--color-accent)" },
      ".cm-cursor, .cm-dropCursor": { borderLeftColor: "var(--color-accent)" },
    }),
  ];
}
