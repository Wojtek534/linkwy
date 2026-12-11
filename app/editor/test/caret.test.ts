// editor/test/caret.test.ts — verifies the actual installed caret stylesheet without a browser's default colour.

import assert from "node:assert/strict";
import { test } from "node:test";
import { EditorState } from "@codemirror/state";
import { EditorView } from "@codemirror/view";
import { noteCaret } from "../src/caret.ts";

test("the editor installs accent carets for both themes and the drop position", () => {
  const state = EditorState.create({ extensions: [noteCaret()] });
  const rules = state
    .facet(EditorView.styleModule)
    .flatMap((module) => module?.rules ?? [])
    .join("\n");
  assert.match(rules, /caret-color: var\(--color-accent\)/);
  assert.match(rules, /\.cm-cursor.*\.cm-dropCursor.*border-left-color: var\(--color-accent\)/);
  assert.doesNotMatch(rules, /prefers-color-scheme|#000|black/);
});
