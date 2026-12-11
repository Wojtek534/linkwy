// editor/test/live.test.ts — source, selection, safety and viewport cost of live Markdown.

import assert from "node:assert/strict";
import { test } from "node:test";
import { markdown } from "@codemirror/lang-markdown";
import { ensureSyntaxTree } from "@codemirror/language";
import { EditorSelection, EditorState } from "@codemirror/state";
import { GFM } from "@lezer/markdown";
import { hidden, liveMarkup } from "../src/live.ts";
import { safeAddress, taskTransaction } from "../src/live-widgets.ts";

const SOURCE = [
  "# Heading",
  "## Two",
  "### Three",
  "#### Four",
  "##### Five",
  "###### Six",
  "",
  "**bold**, *italic*, ~~struck~~ and `code`.",
  "",
  "[words](https://example.org)",
  "![alt](https://example.org/pixel.png)",
  "",
  "- bullet",
  "* bullet",
  "1. number",
  "- [ ] task",
  "- [x] done",
  "",
  "> quote",
  "",
  "```go",
  "func total() int { return 42 }",
  "```",
  "",
  "---",
  "",
  "| Item | Ready |",
  "| --- | --- |",
  "| One | Yes |",
  "",
  "Cursor here",
].join("\n");

function state(doc = SOURCE, selection = doc.length): EditorState {
  const value = EditorState.create({
    doc,
    selection: { anchor: selection },
    extensions: [markdown({ extensions: [GFM] }), EditorState.allowMultipleSelections.of(true)],
  });
  assert.ok(ensureSyntaxTree(value, value.doc.length, 1000));
  return value.update({}).state;
}

function concealed(value: EditorState): string[] {
  return hidden(value).map(({ from, to }) => value.sliceDoc(from, to));
}

test("every Table 4 row hides its marks off the cursor and keeps its source", () => {
  const value = state();
  assert.deepEqual(concealed(value), [
    "# ",
    "## ",
    "### ",
    "#### ",
    "##### ",
    "###### ",
    "**",
    "**",
    "*",
    "*",
    "~~",
    "~~",
    "`",
    "`",
    "[",
    "](https://example.org)",
    "![alt](https://example.org/pixel.png)",
    "-",
    "*",
    "- ",
    "[ ]",
    "- ",
    "[x]",
    "> ",
    "```go",
    "```",
    "---",
  ]);
  assert.equal(value.doc.toString(), SOURCE);
  for (let n = 1; n <= value.doc.lines; n++) {
    const row = value.doc.line(n);
    const current = value.update({ selection: { anchor: row.from } }).state;
    assert.ok(
      hidden(current).every((range) => range.to <= row.from || range.from >= row.to),
      `selected line ${n}`,
    );
    assert.equal(current.doc.toString(), SOURCE);
  }
});

test("a selection across lines and multiple cursors reveal every touched line", () => {
  const value = state();
  const current = value.update({
    selection: EditorSelection.create([
      EditorSelection.range(0, value.doc.line(8).to),
      EditorSelection.cursor(value.doc.line(16).from),
    ]),
  }).state;
  assert.ok(hidden(current).every((range) => range.from > value.doc.line(8).to));
  assert.ok(!concealed(current).includes("[ ]"));
});

test("a cursor anywhere in fenced code reveals both fences", () => {
  const value = state();
  for (const text of ["```go", "func total", "```\n\n---"]) {
    assert.ok(
      !concealed(value.update({ selection: { anchor: SOURCE.indexOf(text) } }).state).some((text) =>
        text.startsWith("```"),
      ),
    );
  }
});

test("checkbox transactions rewrite one byte, handle uppercase, and refuse obsolete marks", () => {
  const value = state();
  const from = SOURCE.indexOf("[ ]");
  const transaction = taskTransaction(value, from);
  assert.ok(transaction);
  const checked = value.update(transaction).state;
  assert.equal(checked.doc.toString(), SOURCE.replace("[ ]", "[x]"));
  const uncheck = taskTransaction(checked, from);
  assert.ok(uncheck);
  assert.equal(checked.update(uncheck).state.doc.toString(), SOURCE);
  assert.equal(taskTransaction(value, 0), null);
  const upper = state("- [X] Done");
  const lower = taskTransaction(upper, 2);
  assert.ok(lower);
  assert.equal(upper.update(lower).state.doc.toString(), "- [ ] Done");
});

test("escaped marks, indented code, table cells and HTML are never interpreted as live HTML", () => {
  const value = state(
    "\\*word\\*\n\n    **code**\n\n<script>alert(1)</script>\n\n| **cell** |\n| --- |\n| x |\n\ncursor",
  );
  assert.deepEqual(hidden(value), []);
});

test("live link openings reject executable and local schemes", () => {
  for (const address of ["javascript:alert(1)", "data:text/html,hi", "file:///etc/passwd", "java\nscript:alert(1)"]) {
    assert.equal(safeAddress(address, "https://example.org/"), null);
  }
  assert.equal(safeAddress("/page", "https://example.org/"), "https://example.org/page");
  assert.equal(safeAddress("mailto:me@example.org", "https://example.org/"), "mailto:me@example.org");
});

test("50,000 bytes decorate in under 50 ms, with a viewport-limited walk", (t) => {
  const text = "## Heading\n\n**bold** and [link](https://example.org).\n\n- [ ] Task\n\n".repeat(800).slice(0, 50000);
  const value = state(text);
  hidden(value); // warm the runtime; parsing has its own incremental budget
  const start = performance.now();
  const ranges = hidden(value);
  const elapsed = performance.now() - start;
  assert.ok(elapsed < 50, `${elapsed.toFixed(2)} ms`);
  assert.ok(ranges.length > 1000);
  const visible = hidden(value, [{ from: 0, to: 200 }]);
  assert.ok(visible.length < 50);
  t.diagnostic(`50,000 bytes: ${elapsed.toFixed(2)} ms; ${ranges.length} ranges, ${visible.length} in first 200 bytes`);
});

test("an empty link label leaves editable source and other formatting intact", () => {
  const value = state("[](https://example.org)\n\n**bold**\n\ncursor");
  assert.deepEqual(concealed(value), ["**", "**"]);
});

test("disjoint visible ranges both decorate their bold text", () => {
  const value = state("**one**\n\nnot visible\n\n**two**\n\ncursor");
  const ranges = [value.doc.line(1), value.doc.line(5)];
  assert.deepEqual(hidden(value, ranges), hidden(value));
});

test("Setext headings hide their underline off the selection and preserve it on either heading line", () => {
  for (const underline of ["---", "==="]) {
    const source = `sssx\n${underline}\n\ncursor`;
    const value = state(source);
    assert.deepEqual(concealed(value), [underline]);
    const classes: string[] = [];
    liveMarkup(value, [{ from: 0, to: value.doc.length }]).decorations.between(
      0,
      value.doc.length,
      (_from, _to, mark) => {
        if (typeof mark.spec.class === "string") {
          classes.push(mark.spec.class);
        }
      },
    );
    assert.ok(classes.includes(underline === "---" ? "cm-live-h2" : "cm-live-h1"));
    assert.ok(classes.includes("cm-live-fence"));
    assert.ok(!classes.includes("cm-live-rule"));
    for (const anchor of [0, source.indexOf(underline)]) {
      assert.deepEqual(hidden(value.update({ selection: { anchor } }).state), []);
    }
    assert.equal(value.doc.toString(), source);
  }
  assert.deepEqual(concealed(state("sssx\n\n---\n\ncursor")), ["---"]);
});

test("multiline Setext headings style the visible continuation at either level", () => {
  for (const underline of ["---", "==="]) {
    const value = state(`First\nSecond\nThird\n${underline}\n\ncursor`);
    for (const range of [{ from: 0, to: value.doc.length }, value.doc.line(2)]) {
      const starts: number[] = [];
      const heading = underline === "---" ? "cm-live-h2" : "cm-live-h1";
      liveMarkup(value, [range]).decorations.between(0, value.doc.length, (from, _to, mark) => {
        if (mark.spec.class === heading) {
          starts.push(from);
        }
      });
      assert.deepEqual(starts, range.from ? [6] : [0, 6, 13]);
    }
  }
});
