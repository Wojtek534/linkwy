// editor/test/blocks.test.ts — menu source bytes and tree-defined block moves, independent of the DOM.

import assert from "node:assert/strict";
import { test } from "node:test";
import { CompletionContext } from "@codemirror/autocomplete";
import { markdown } from "@codemirror/lang-markdown";
import { ensureSyntaxTree } from "@codemirror/language";
import { EditorState } from "@codemirror/state";
import { GFM } from "@lezer/markdown";
import { type BlockKind, blockAt, blockCompletions, insertBlock, moveBlock } from "../src/blocks.ts";

function state(doc: string, anchor = 0): EditorState {
  const value = EditorState.create({ doc, selection: { anchor }, extensions: [markdown({ extensions: [GFM] })] });
  assert.ok(ensureSyntaxTree(value, value.doc.length, 1000));
  return value;
}

const FORMS: [BlockKind, string][] = [
  ["h1", "# "],
  ["h2", "## "],
  ["h3", "### "],
  ["bullet", "- "],
  ["number", "1. "],
  ["task", "- [ ] "],
  ["quote", "> "],
  ["code", "```\n\n```"],
  ["divider", "\n---\n"],
  ["table", "| Heading | Heading |\n| --- | --- |\n|  |  |"],
];

test("every menu item inserts exact Markdown above and below, with the cursor in editable content", () => {
  for (const [kind, markdown] of FORMS) {
    for (const where of ["above", "below"] as const) {
      const value = state("Keep **these** bytes.");
      const next = value.update(insertBlock(value, kind, where)).state;
      assert.equal(
        next.doc.toString(),
        where === "above" ? `${markdown}\nKeep **these** bytes.` : `Keep **these** bytes.\n${markdown}`,
        `${kind} ${where}`,
      );
      assert.ok(next.selection.main.empty);
      if (kind === "code") {
        assert.equal(next.doc.lineAt(next.selection.main.head).text, "");
      }
      if (kind === "table") {
        assert.equal(next.doc.lineAt(next.selection.main.head).text, "|  |  |");
      }
    }
  }
});

test("formatting changes a marked line once, keeps content and indentation, and handles Setext headings", () => {
  for (const source of ["# Title", "## Title", "- Title", "1. Title", "- [ ] Title", "> Title"]) {
    for (const [kind, prefix] of FORMS.slice(0, 7)) {
      const value = state(source);
      assert.equal(value.update(insertBlock(value, kind, "replace")).state.doc.toString(), `${prefix}Title`);
    }
  }
  const indented = state("  - [x] Title");
  assert.equal(indented.update(insertBlock(indented, "h2", "replace")).state.doc.toString(), "  ## Title");
  const multiline = state("First\nSecond\nThird\n---\n\nKeep");
  assert.equal(
    multiline.update(insertBlock(multiline, "h2", "replace")).state.doc.toString(),
    "## First\nSecond\nThird\n\nKeep",
  );
  const setext = state("Title\n---\n\nKeep");
  assert.equal(setext.update(insertBlock(setext, "h2", "replace")).state.doc.toString(), "## Title\n\nKeep");
});

test("divider insertion never turns the preceding text into a Setext heading", () => {
  const value = state("Title");
  const next = value.update(insertBlock(value, "divider", "below")).state;
  assert.equal(next.doc.toString(), "Title\n\n---\n");
  assert.equal(blockAt(next, 0)?.name, "Paragraph");
  assert.equal(blockAt(next, 7)?.name, "HorizontalRule");
});

test("slash completions start only at a line start or after horizontal whitespace", () => {
  for (const doc of ["/", "/hea", "words /code", "\t/ta"]) {
    const result = blockCompletions(new CompletionContext(state(doc, doc.length), doc.length, false));
    assert.ok(result, doc);
    assert.equal(result.from, doc.indexOf("/") + 1);
    assert.equal(result.options.length, 10);
  }
  for (const doc of ["words/", "https://", "`/", "normal words"]) {
    assert.equal(blockCompletions(new CompletionContext(state(doc, doc.length), doc.length, false)), null, doc);
  }
  assert.equal(blockCompletions(new CompletionContext(state(""), 0, true))?.options.length, 10);
});

test("an obsolete slash completion cannot remove the text that replaced its trigger", () => {
  const result = blockCompletions(new CompletionContext(state("words /ta", 9), 9, false));
  assert.ok(result);
  assert.equal(typeof result.validFor, "function");
  if (typeof result.validFor === "function") {
    assert.equal(result.validFor("ta", 7, 9, state("words /ta")), true);
    assert.equal(result.validFor("ta", 7, 9, state("words Xta")), false);
  }
});

const BLOCKS: [string, string][] = [
  ["Paragraph", "A paragraph\ncontinued **exactly**."],
  ["ATXHeading2", "## Heading"],
  ["SetextHeading2", "Heading\n---"],
  ["ListItem", "- Parent\n  continuation\n  - Child\n    - Grandchild"],
  ["ListItem", "1. Number\n   continuation\n   - Child"],
  ["ListItem", "- [ ] Task\n  continued"],
  ["Blockquote", "> Quote\n> continued\n>\n> paragraph"],
  ["FencedCode", "```go\nfirst\n\nlast\n```"],
  ["CodeBlock", "    first\n    last"],
  ["Table", "| A | B |\n| --- | --- |\n| x | y |"],
  ["HorizontalRule", "---"],
];

test("the Markdown tree finds every whole block, including list sub-items and blank code lines", () => {
  for (const [name, text] of BLOCKS) {
    const source = `Before\n\n${text}\n\nAfter`;
    const value = state(source);
    const block = blockAt(value, source.indexOf(text) + text.indexOf("\n") + 1);
    assert.ok(block, name);
    assert.equal(block.name, name);
    assert.equal(value.sliceDoc(block.from, block.to), text, name);
  }
  const nested = state("- Parent\n  - Child\n    - Grandchild\n- Sibling");
  const child = blockAt(nested, nested.doc.toString().indexOf("Child"));
  assert.ok(child);
  assert.equal(nested.sliceDoc(child.from, child.to), "  - Child\n    - Grandchild");
  assert.equal(blockAt(state("\n\n"), 1), null);
  assert.equal(blockAt(state(""), 0), null);
});

test("drop boundaries move each whole block in both directions and retain all other bytes", () => {
  for (const [name, text] of BLOCKS) {
    const source = `Before\n\n${text}\n\nAfter`;
    const value = state(source, source.indexOf(text) + 1);
    const block = blockAt(value, value.selection.main.head);
    assert.ok(block, name);
    const down = moveBlock(value, block.from, value.doc.length);
    assert.ok(down, name);
    const moved = value.update(down).state;
    assert.equal(moved.doc.toString(), `Before\n\nAfter\n\n${text}`, name);
    assert.equal(moved.selection.main.head, moved.doc.toString().indexOf(text) + 1);
    const up = moveBlock(value, block.from, 0);
    assert.ok(up, name);
    assert.equal(value.update(up).state.doc.toString(), `${text}\n\nBefore\n\nAfter`, name);
  }
});

test("adjacent list items keep their original marks and their children when moved", () => {
  const source = "- Parent\n  - Child\n- [x] Next\n1. Number";
  const value = state(source, 2);
  const down = moveBlock(value, 0, source.indexOf("1."));
  assert.ok(down);
  assert.equal(value.update(down).state.doc.toString(), "- [x] Next\n- Parent\n  - Child\n1. Number");
});

test("moves over several blocks preserve whitespace, unicode, final newline and reject self-drops", () => {
  for (const ending of ["", "\n"]) {
    const value = state(`First é\n \nSecond 🙂\n\n## Last${ending}`);
    const moved = moveBlock(value, 0, value.doc.length);
    assert.ok(moved);
    assert.equal(value.update(moved).state.doc.toString(), `Second 🙂\n\n## Last\n \nFirst é${ending}`);
    const last = value.doc.toString().indexOf("##");
    const up = moveBlock(value, last, 0);
    assert.ok(up);
    assert.equal(value.update(up).state.doc.toString(), `## Last\n\nFirst é\n \nSecond 🙂${ending}`);
    assert.equal(moveBlock(value, 0, 3), null);
    assert.equal(moveBlock(value, 0, -1), null);
  }
});
