// editor/src/blocks.ts — Markdown block insertion, completion, movement and margin controls.

import {
  autocompletion,
  type CompletionContext,
  type CompletionResult,
  completionKeymap,
  startCompletion,
} from "@codemirror/autocomplete";
import { moveLineDown, moveLineUp } from "@codemirror/commands";
import { ensureSyntaxTree, syntaxTree } from "@codemirror/language";
import { type EditorState, type Extension, Prec, StateEffect, type TransactionSpec } from "@codemirror/state";
import {
  Decoration,
  type DecorationSet,
  EditorView,
  keymap,
  ViewPlugin,
  type ViewUpdate,
  WidgetType,
} from "@codemirror/view";

/** A whole Markdown node, including the indentation of its first and last lines. */
export interface Block {
  from: number;
  to: number;
  name: string;
}

const ITEMS = [
  { label: "Heading 1", kind: "h1" },
  { label: "Heading 2", kind: "h2" },
  { label: "Heading 3", kind: "h3" },
  { label: "Bulleted list", kind: "bullet" },
  { label: "Numbered list", kind: "number" },
  { label: "Task", kind: "task" },
  { label: "Quote", kind: "quote" },
  { label: "Code block", kind: "code" },
  { label: "Divider", kind: "divider" },
  { label: "Table", kind: "table" },
] as const;

/** The Markdown forms offered by the block menu. */
export type BlockKind = (typeof ITEMS)[number]["kind"];

/** Finds a list item with its sub-items, or the enclosing top-level Markdown block. */
export function blockAt(state: EditorState, pos: number): Block | null {
  const tree = ensureSyntaxTree(state, state.doc.length, 100) ?? syntaxTree(state);
  const line = state.doc.lineAt(pos);
  const content = line.from + (line.text.match(/^[ \t]*/)?.[0].length ?? 0);
  let node = tree.resolveInner(line.text.trim() ? Math.max(pos, content) : pos, 1);
  if (node.name === "Document" && pos > 0 && state.doc.lineAt(pos).text.trim()) {
    node = tree.resolveInner(pos, -1);
  }
  let whole = null;
  for (let current = node; current.parent; current = current.parent) {
    if (current.name === "ListItem") {
      whole = current;
      break;
    }
    whole = current;
  }
  if (!whole || whole.name === "Document") {
    return null;
  }
  return {
    from: state.doc.lineAt(whole.from).from,
    to: state.doc.lineAt(whole.to).to,
    name: whole.name,
  };
}

function marked(text: string, kind: BlockKind): { text: string; cursor: number } {
  const indent = text.match(/^[ \t]*/)?.[0] ?? "";
  const body = text.slice(indent.length).replace(/^(?:#{1,6}\s+|>\s*|(?:[-+*]|\d+[.)])\s+(?:\[[ xX]\]\s+)?)/, "");
  const prefixes = { h1: "# ", h2: "## ", h3: "### ", bullet: "- ", number: "1. ", task: "- [ ] ", quote: "> " };
  switch (kind) {
    case "h1":
    case "h2":
    case "h3":
    case "bullet":
    case "number":
    case "task":
    case "quote": {
      const prefix = prefixes[kind];
      return { text: indent + prefix + body, cursor: indent.length + prefix.length };
    }
    case "code":
      return { text: `${indent}\`\`\`\n${text}\n${indent}\`\`\``, cursor: indent.length + 4 };
    case "divider":
      return { text: `\n${indent}---${text.trim() ? `\n\n${text}` : "\n"}`, cursor: indent.length + 4 };
    case "table": {
      const table = "| Heading | Heading |\n| --- | --- |\n|  |  |";
      return { text: table + (text.trim() ? `\n\n${text}` : ""), cursor: table.indexOf("|  |") + 2 };
    }
    default: {
      const unknown: never = kind;
      throw new Error(`Unknown block kind: ${unknown}`);
    }
  }
}

/** Inserts above/below the cursor's line, or changes its existing Markdown mark in place. */
export function insertBlock(
  state: EditorState,
  kind: BlockKind,
  where: "above" | "below" | "replace",
): TransactionSpec {
  const line = state.doc.lineAt(state.selection.main.head);
  const value = marked(where === "replace" ? line.text : "", kind);
  let from = line.from;
  let to = line.to;
  let insert = value.text;
  let cursor = value.cursor;
  if (where === "above") {
    to = from;
    insert += "\n";
  } else if (where === "below") {
    from = to;
    insert = `\n${insert}`;
    cursor++;
  } else {
    const block = blockAt(state, line.from);
    if (block?.name.startsWith("SetextHeading") && block.from === line.from) {
      const underline = state.doc.lineAt(block.to);
      insert += state.sliceDoc(line.to, underline.from - 1);
      to = block.to;
    }
  }
  return {
    changes: { from, to, insert },
    selection: { anchor: from + cursor },
    userEvent: "input",
    scrollIntoView: true,
  };
}

/** Relocates one whole block before a line boundary (or to the document's end), preserving every byte. */
export function moveBlock(state: EditorState, from: number, to: number): TransactionSpec | null {
  const source = blockAt(state, from);
  if (!source || to < 0 || to > state.doc.length || (to >= source.from && to <= source.to)) {
    return null;
  }
  const text = state.sliceDoc(source.from, source.to);
  let start = source.from;
  let end = source.to;
  let insert: string;
  let anchor: number;
  if (to > source.to) {
    let last = state.doc.lineAt(to).number;
    if (to !== state.doc.length) {
      last--;
    }
    while (last > state.doc.lineAt(source.to).number && !state.doc.line(last).text.trim()) {
      last--;
    }
    end = state.doc.line(last).to;
    const tail = state.sliceDoc(source.to, end);
    const gap = tail.match(/^\n(?:[ \t]*\n)*/)?.[0] ?? "";
    const rest = tail.slice(gap.length);
    if (!rest) {
      return null;
    }
    insert = rest + gap + text;
    anchor = start + rest.length + gap.length;
  } else {
    start = state.doc.lineAt(to).from;
    const before = state.sliceDoc(start, source.from);
    const gap = before.match(/\n(?:[ \t]*\n)*$/)?.[0] ?? "";
    const rest = before.slice(0, before.length - gap.length);
    if (!rest) {
      return null;
    }
    insert = text + gap + rest;
    anchor = start;
  }
  const head = state.selection.main.head;
  const offset = head >= source.from && head <= source.to ? head - source.from : 0;
  return {
    changes: { from: start, to: end, insert },
    selection: { anchor: anchor + offset },
    userEvent: "move",
    scrollIntoView: true,
  };
}

/** The shared slash/explicit completion source; a slash embedded in a word is ordinary text. */
export function blockCompletions(context: CompletionContext): CompletionResult | null {
  if (!context.state.facet(EditorView.editable)) {
    return null;
  }
  const line = context.state.doc.lineAt(context.pos);
  const before = context.state.sliceDoc(line.from, context.pos);
  const slash = /(?:^|[ \t])\/([\w ]*)$/.exec(before);
  if (!slash && !context.explicit) {
    return null;
  }
  const slashFrom = slash ? context.pos - (slash[1]?.length ?? 0) - 1 : null;
  return {
    from: slashFrom === null ? context.pos : slashFrom + 1,
    validFor: (text, from, _to, state) =>
      /^[\w ]*$/.test(text) && (slashFrom === null || state.sliceDoc(from - 1, from) === "/"),
    options: ITEMS.map(({ label, kind }, index) => ({
      label,
      type: "keyword",
      boost: ITEMS.length - index,
      apply(view: EditorView, _completion: unknown, from: number, to: number): void {
        if (!view.state.facet(EditorView.editable)) {
          return;
        }
        if (slashFrom !== null && view.state.sliceDoc(from - 1, from) !== "/") {
          return;
        }
        const removeFrom = slashFrom === null ? from : from - 1;
        const stripped = view.state.update({
          changes: { from: removeFrom, to, insert: "" },
          selection: { anchor: removeFrom },
        });
        const formatted = stripped.state.update(insertBlock(stripped.state, kind, "replace"));
        view.dispatch({
          changes: stripped.changes.compose(formatted.changes),
          selection: formatted.selection,
          userEvent: "input.complete",
          scrollIntoView: true,
        });
        view.focus();
      },
    })),
  };
}

function moveByKey(view: EditorView, direction: -1 | 1): boolean {
  if (!view.state.facet(EditorView.editable)) {
    return false;
  }
  const source = blockAt(view.state, view.state.selection.main.head);
  if (!source) {
    return direction < 0 ? moveLineUp(view) : moveLineDown(view);
  }
  let line = view.state.doc.lineAt(direction < 0 ? source.from : source.to).number + direction;
  while (line > 0 && line <= view.state.doc.lines) {
    const target = blockAt(view.state, view.state.doc.line(line).from);
    if (target && (target.to < source.from || target.from > source.to)) {
      const to = direction < 0 ? target.from : Math.min(view.state.doc.length, target.to + 1);
      const change = moveBlock(view.state, source.from, to);
      if (change) {
        view.dispatch(change);
      }
      return true;
    }
    line += direction;
  }
  return true;
}

function addMenu(view: EditorView, pos: number, above: boolean): void {
  if (!view.state.facet(EditorView.editable)) {
    return;
  }
  const line = view.state.doc.lineAt(pos);
  const from = above ? line.from : line.to;
  view.dispatch({
    changes: { from, insert: "\n" },
    selection: { anchor: above ? from : from + 1 },
    userEvent: "input",
  });
  view.focus();
  startCompletion(view);
}

class Controls extends WidgetType {
  readonly pos: number;
  constructor(pos: number) {
    super();
    this.pos = pos;
  }
  override eq(other: Controls): boolean {
    return this.pos === other.pos;
  }
  override toDOM(view: EditorView): HTMLElement {
    const anchor = document.createElement("span");
    anchor.className = "cm-block-anchor";
    const controls = anchor.appendChild(document.createElement("span"));
    controls.className = "cm-block-controls";
    const add = controls.appendChild(document.createElement("button"));
    add.type = "button";
    add.textContent = "+";
    add.title = "Add block below · Alt/Option-click to add above";
    add.setAttribute("aria-label", add.title);
    add.addEventListener("mousedown", (event) => event.preventDefault());
    add.addEventListener("click", (event) => addMenu(view, this.pos, event.altKey));
    const handle = controls.appendChild(document.createElement("button"));
    handle.type = "button";
    handle.textContent = "⋮⋮";
    handle.draggable = true;
    handle.dataset.blockHandle = String(this.pos);
    handle.addEventListener("mousedown", () => {
      const plugin = view.plugin(marginPlugin);
      if (plugin) {
        // Keep the handle under the held pointer until the browser has started its native drag.
        plugin.pressed = true;
      }
    });
    handle.addEventListener("dragstart", (event) => {
      const plugin = view.plugin(marginPlugin);
      const block = blockAt(view.state, this.pos);
      if (!plugin || !block || !event.dataTransfer) {
        event.preventDefault();
        return;
      }
      plugin.drag = { from: this.pos, doc: view.state.doc };
      event.dataTransfer.setData("text/plain", view.state.sliceDoc(block.from, block.to));
      event.dataTransfer.effectAllowed = "move";
      event.stopPropagation();
    });
    handle.addEventListener("dragend", () => {
      const plugin = view.plugin(marginPlugin);
      if (plugin) {
        plugin.drag = null;
        plugin.pressed = false;
      }
      view.dispatch({ effects: dropLine.of(null) });
    });
    handle.title = "Drag block · Alt/Option+↑ or ↓ to move";
    handle.setAttribute("aria-label", handle.title);
    handle.addEventListener("keydown", (event) => {
      if (event.altKey && ["ArrowUp", "ArrowDown"].includes(event.key)) {
        event.preventDefault();
        view.dispatch({ selection: { anchor: this.pos } });
        moveByKey(view, event.key === "ArrowUp" ? -1 : 1);
        view.focus();
      }
    });
    return anchor;
  }
  override ignoreEvent(): boolean {
    return true;
  }
}

const hoverLine = StateEffect.define<number>();
const dropLine = StateEffect.define<{ pos: number; after: boolean } | null>();

class MarginControls {
  decorations: DecorationSet = Decoration.none;
  pos: number;
  pressed = false;
  readonly release = (): void => {
    this.pressed = false;
  };
  drag: { from: number; doc: EditorState["doc"] } | null = null;
  drop: { pos: number; after: boolean } | null = null;
  readonly view: EditorView;
  constructor(view: EditorView) {
    this.view = view;
    this.pos = view.state.selection.main.head;
    view.dom.ownerDocument.addEventListener("mouseup", this.release);
    this.draw();
  }
  destroy(): void {
    this.view.dom.ownerDocument.removeEventListener("mouseup", this.release);
  }
  update(update: ViewUpdate): void {
    if (update.docChanged || update.selectionSet) {
      this.pos = update.state.selection.main.head;
      this.drop = null;
    }
    for (const transaction of update.transactions) {
      for (const effect of transaction.effects) {
        if (effect.is(hoverLine)) {
          this.pos = effect.value;
        }
        if (effect.is(dropLine)) {
          this.drop = effect.value;
        }
      }
    }
    this.draw();
  }
  draw(): void {
    if (!this.view.state.facet(EditorView.editable)) {
      this.decorations = Decoration.none;
      return;
    }
    const pos = this.view.state.doc.lineAt(this.pos).from;
    const marks = [Decoration.widget({ widget: new Controls(pos), side: -1 }).range(pos)];
    if (this.drop) {
      marks.push(
        Decoration.line({ class: this.drop.after ? "cm-block-drop-after" : "cm-block-drop-before" }).range(
          this.drop.pos,
        ),
      );
    }
    this.decorations = Decoration.set(marks, true);
  }
  dragOver(event: DragEvent): boolean {
    if (!this.drag || this.drag.doc !== this.view.state.doc) {
      return false;
    }
    const pos = this.view.posAtCoords({ x: event.clientX, y: event.clientY });
    if (pos === null) {
      return false;
    }
    const block = blockAt(this.view.state, pos);
    if (!block) {
      return false;
    }
    const top = this.view.coordsAtPos(block.from);
    const bottom = this.view.coordsAtPos(block.to);
    if (!top || !bottom) {
      return false;
    }
    const after = event.clientY > (top.top + bottom.bottom) / 2;
    this.view.dispatch({
      effects: dropLine.of({ pos: this.view.state.doc.lineAt(after ? block.to : block.from).from, after }),
    });
    event.preventDefault();
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = "move";
    }
    return true;
  }
  finish(event: DragEvent): boolean {
    const source = this.drag;
    const target = this.drop;
    this.drag = null;
    this.drop = null;
    if (!source || !target || source.doc !== this.view.state.doc) {
      return false;
    }
    event.preventDefault();
    const line = this.view.state.doc.lineAt(target.pos);
    const to = target.after ? Math.min(this.view.state.doc.length, line.to + 1) : line.from;
    const change = moveBlock(this.view.state, source.from, to);
    this.view.dispatch({ ...change, effects: dropLine.of(null) });
    this.view.focus();
    return true;
  }
}

const marginPlugin = ViewPlugin.fromClass(MarginControls, {
  decorations: (plugin) => plugin.decorations,
  eventHandlers: {
    mousemove(event) {
      if (
        this.pressed ||
        this.drag ||
        (event.target instanceof Element && event.target.closest(".cm-block-controls"))
      ) {
        return;
      }
      const pos = this.view.posAtCoords({ x: event.clientX, y: event.clientY });
      if (pos !== null && this.view.state.doc.lineAt(pos).from !== this.view.state.doc.lineAt(this.pos).from) {
        this.view.dispatch({ effects: hoverLine.of(pos) });
      }
    },
    dragover(event) {
      return this.dragOver(event);
    },
    drop(event) {
      return this.finish(event);
    },
    dragend() {
      this.drag = null;
      this.view.dispatch({ effects: dropLine.of(null) });
    },
  },
});

/** Margin buttons and whole-block moves in both Markdown modes, with CodeMirror's own menu. */
export function blockMenu(): Extension {
  return [
    autocompletion({ override: [blockCompletions], activateOnTyping: true, icons: false, defaultKeymap: false }),
    Prec.highest(
      keymap.of([
        ...completionKeymap,
        { key: "Alt-ArrowUp", run: (view) => moveByKey(view, -1) },
        { key: "Alt-ArrowDown", run: (view) => moveByKey(view, 1) },
      ]),
    ),
    marginPlugin,
  ];
}
