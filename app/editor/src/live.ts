// editor/src/live.ts — decorates visible Markdown while preserving every source byte and selected line.

import { syntaxTree } from "@codemirror/language";
import type { EditorState, Extension, Range as StateRange } from "@codemirror/state";
import type { DecorationSet, ViewUpdate } from "@codemirror/view";
import { Decoration, type EditorView, ViewPlugin } from "@codemirror/view";
import type { SyntaxNode } from "@lezer/common";
import { CheckboxWidget, MarkWidget, PictureWidget, safeAddress } from "./live-widgets.ts";

const INLINE_CLASSES = new Map([
  ["StrongEmphasis", "strong"],
  ["Emphasis", "em"],
  ["Strikethrough", "strike"],
  ["InlineCode", "code"],
]); // Lezer node names are external identifiers.

/** A source interval concealed by Live, never deleted from the document. */
export interface Range {
  from: number;
  to: number;
}

/** Whether a selection touches any line of an interval, including nonempty and multiple selections. */
function active(state: EditorState, from: number, to: number): boolean {
  const start = state.doc.lineAt(from).from;
  const end = state.doc.lineAt(to).to;
  return state.selection.ranges.some((selection) => selection.from <= end && selection.to >= start);
}

/** Visible Markdown markup and hidden source intervals from one parser walk. */
export function liveMarkup(
  state: EditorState,
  visible: readonly Range[],
): { hidden: Range[]; decorations: DecorationSet } {
  const concealed: Range[] = [];
  const decorations: StateRange<Decoration>[] = [];
  const seen = new Set<string>();
  const line = (from: number, className: string): void => {
    const pos = state.doc.lineAt(from).from;
    const key = pos + className;
    if (!seen.has(key)) {
      seen.add(key);
      decorations.push(Decoration.line({ class: className }).range(pos));
    }
  };
  const hide = (from: number, to: number, widget?: CheckboxWidget | MarkWidget | PictureWidget): void => {
    const key = `hide:${from}:${to}`;
    if (from >= to || seen.has(key)) {
      return;
    }
    seen.add(key);
    concealed.push({ from, to });
    decorations.push(Decoration.replace(widget ? { widget } : {}).range(from, to));
  };
  const mark = (from: number, to: number, className: string): void => {
    const key = `${className}:${from}:${to}`;
    if (from < to && !seen.has(key)) {
      seen.add(key);
      decorations.push(Decoration.mark({ class: className }).range(from, to));
    }
  };
  const children = (node: SyntaxNode): SyntaxNode[] => {
    const nodes: SyntaxNode[] = [];
    for (let child = node.firstChild; child; child = child.nextSibling) {
      nodes.push(child);
    }
    return nodes;
  };
  for (const range of visible) {
    syntaxTree(state).iterate({
      from: range.from,
      to: range.to,
      enter(ref) {
        const node = ref.node;
        const parts = children(node);
        const selected = active(state, node.from, node.to);
        if (/^(ATXHeading[1-6]|SetextHeading[12])$/.test(node.name)) {
          const heading = `cm-live-h${node.name.slice(-1)}`;
          if (node.name.startsWith("Setext")) {
            const first = state.doc.lineAt(Math.max(node.from, range.from)).number;
            const last = Math.min(state.doc.lineAt(node.to).number - 1, state.doc.lineAt(range.to).number);
            for (let n = first; n <= last; n++) {
              line(state.doc.line(n).from, heading);
            }
          } else {
            line(node.from, heading);
          }
          if (!selected) {
            for (const part of parts.filter((part) => part.name === "HeaderMark")) {
              hide(part.from, part.to + (state.sliceDoc(part.to, part.to + 1) === " " ? 1 : 0));
              if (node.name.startsWith("Setext")) {
                line(part.from, "cm-live-fence");
              }
            }
          }
        } else if (["StrongEmphasis", "Emphasis", "Strikethrough", "InlineCode"].includes(node.name)) {
          mark(node.from, node.to, `cm-live-${INLINE_CLASSES.get(node.name)}`);
          if (!selected) {
            for (const part of parts.filter((part) => /^(EmphasisMark|StrikethroughMark|CodeMark)$/.test(part.name))) {
              hide(part.from, part.to);
            }
          }
        } else if (node.name === "Link" || node.name === "Image") {
          const url = parts.find((part) => part.name === "URL");
          const marks = parts.filter((part) => part.name === "LinkMark");
          const open = marks[0],
            close = marks[1];
          if (
            !selected &&
            url &&
            open &&
            close &&
            state.doc.lineAt(node.from).number === state.doc.lineAt(node.to).number
          ) {
            const address = state.sliceDoc(url.from, url.to).replace(/^<|>$/g, "");
            if (node.name === "Image") {
              hide(node.from, node.to, new PictureWidget(state.sliceDoc(open.to, close.from), address));
              return false;
            }
            const linkKey = `link:${node.from}:${node.to}`;
            if (open.to === close.from || seen.has(linkKey)) {
              return undefined;
            }
            seen.add(linkKey);
            hide(node.from, open.to);
            hide(close.from, node.to);
            const attributes: Record<string, string> = {
              "data-live-link": address,
              title: "Ctrl+click or ⌘+click to open link",
              target: "_blank",
              rel: "noopener noreferrer",
            };
            if (safeAddress(address, "https://relative.invalid/")) {
              attributes.href = address;
            }
            decorations.push(
              Decoration.mark({ tagName: "a", class: "cm-live-link", attributes }).range(open.to, close.from),
            );
          }
        } else if (node.name === "ListMark" && !active(state, node.from, node.from)) {
          const item = node.parent;
          const task = item?.getChild("Task")?.getChild("TaskMarker");
          const text = state.sliceDoc(node.from, node.to);
          if (task) {
            hide(node.from, task.from);
          } else if (/^[-+*]$/.test(text)) {
            hide(node.from, node.to, new MarkWidget("bullet"));
          }
        } else if (node.name === "TaskMarker" && !active(state, node.from, node.from)) {
          hide(
            node.from,
            node.to,
            new CheckboxWidget(node.from, state.sliceDoc(node.from + 1, node.from + 2).toLowerCase() === "x"),
          );
        } else if (node.name === "QuoteMark") {
          line(node.from, "cm-live-quote");
          if (!active(state, node.from, node.from)) {
            hide(node.from, node.to + (state.sliceDoc(node.to, node.to + 1) === " " ? 1 : 0));
          }
        } else if (node.name === "FencedCode" || node.name === "Table") {
          const first = state.doc.lineAt(Math.max(node.from, range.from));
          const last = state.doc.lineAt(Math.min(node.to, range.to));
          for (let n = first.number; n <= last.number; n++) {
            line(state.doc.line(n).from, node.name === "Table" ? "cm-live-table" : "cm-live-block");
          }
          if (node.name === "FencedCode") {
            const firstLine = state.doc.lineAt(node.from).number;
            const lastLine = state.doc.lineAt(node.to).number;
            const endsWithFence = parts.filter((part) => part.name === "CodeMark").length > 1;
            const start = !selected && lastLine > firstLine ? firstLine + 1 : firstLine;
            const end = !selected && endsWithFence && lastLine > start ? lastLine - 1 : lastLine;
            line(state.doc.line(start).from, "cm-live-block-start");
            line(state.doc.line(end).from, "cm-live-block-end");
          }
          if (node.name === "FencedCode" && !selected) {
            for (const part of parts.filter((part) => part.name === "CodeMark")) {
              const fence = state.doc.lineAt(part.from);
              hide(fence.from, fence.to);
              line(fence.from, "cm-live-fence");
            }
          }
          return false;
        } else if (node.name === "HorizontalRule" && !selected) {
          hide(node.from, node.to, new MarkWidget("rule"));
        }
        return undefined;
      },
    });
  }
  return { hidden: concealed.sort((a, b) => a.from - b.from), decorations: Decoration.set(decorations, true) };
}

/** The ranges Live conceals, pure over the parsed state; tests may constrain the visible window. */
export function hidden(state: EditorState, visible: readonly Range[] = [{ from: 0, to: state.doc.length }]): Range[] {
  return liveMarkup(state, visible).hidden;
}

/** Live's viewport-only view plugin, rebuilt on parsing, typing, selection and scrolling. */
export function livePreview(): Extension {
  return ViewPlugin.fromClass(
    class {
      decorations: DecorationSet;
      constructor(view: EditorView) {
        this.decorations = liveMarkup(view.state, view.visibleRanges).decorations;
      }
      update(update: ViewUpdate): void {
        if (
          update.docChanged ||
          update.selectionSet ||
          update.viewportChanged ||
          syntaxTree(update.startState) !== syntaxTree(update.state)
        ) {
          this.decorations = liveMarkup(update.state, update.view.visibleRanges).decorations;
        }
      }
    },
    {
      decorations: (plugin) => plugin.decorations,
      eventHandlers: {
        mousedown(event) {
          if (
            (event.ctrlKey || event.metaKey) &&
            event.target instanceof Element &&
            event.target.closest("[data-live-link]")
          ) {
            // Keep the link under the pointer until click, rather than revealing its source on mousedown.
            event.preventDefault();
            return true;
          }
          return false;
        },
        click(event) {
          const target = event.target instanceof Element ? event.target.closest("[data-live-link]") : null;
          if (!(target instanceof HTMLElement)) {
            return false;
          }
          event.preventDefault();
          if (event.ctrlKey || event.metaKey) {
            const address = safeAddress(target.dataset.liveLink ?? "", document.baseURI);
            if (address) {
              window.open(address, "_blank", "noopener,noreferrer");
            }
          }
          return true;
        },
      },
    },
  );
}
