// editor/src/live-widgets.ts — source-preserving bullets, tasks, rules and picture links for live Markdown.

import type { EditorState, TransactionSpec } from "@codemirror/state";
import { EditorView, WidgetType } from "@codemirror/view";

/** A task's one-character edit; an obsolete widget never rewrites unrelated source. */
export function taskTransaction(state: EditorState, from: number): TransactionSpec | null {
  const mark = state.sliceDoc(from, from + 3);
  if (!/^\[[ xX]\]$/.test(mark)) {
    return null;
  }
  return { changes: { from: from + 1, to: from + 2, insert: mark === "[ ]" ? "x" : " " }, userEvent: "input" };
}

/** A real checkbox whose change goes through CodeMirror's history and ordinary save listener. */
export class CheckboxWidget extends WidgetType {
  readonly from: number;
  readonly checked: boolean;
  constructor(from: number, checked: boolean) {
    super();
    this.from = from;
    this.checked = checked;
  }
  override eq(other: CheckboxWidget): boolean {
    return this.from === other.from && this.checked === other.checked;
  }
  override toDOM(view: EditorView): HTMLElement {
    const box = document.createElement("input");
    box.type = "checkbox";
    box.checked = this.checked;
    box.className = "cm-live-task";
    box.setAttribute("aria-label", `Mark task as ${this.checked ? "incomplete" : "complete"}`);
    box.disabled = !view.state.facet(EditorView.editable);
    box.addEventListener("mousedown", (event) => event.preventDefault());
    box.addEventListener("click", () => {
      const transaction = taskTransaction(view.state, this.from);
      if (transaction && view.state.facet(EditorView.editable)) {
        view.dispatch(transaction);
      }
    });
    return box;
  }
  override ignoreEvent(): boolean {
    return true;
  }
}

/** A list mark or a horizontal rule, drawn without putting markup into the source. */
export class MarkWidget extends WidgetType {
  readonly kind: "bullet" | "rule";
  constructor(kind: "bullet" | "rule") {
    super();
    this.kind = kind;
  }
  override eq(other: MarkWidget): boolean {
    return this.kind === other.kind;
  }
  override toDOM(): HTMLElement {
    const mark = document.createElement("span");
    mark.className = `cm-live-${this.kind}`;
    mark.setAttribute("aria-hidden", "true");
    mark.textContent = this.kind === "bullet" ? "•" : "";
    return mark;
  }
}

/** Only web and mail addresses may be opened; relative links resolve against the app's page. */
export function safeAddress(address: string, base: string): string | null {
  try {
    const url = new URL(address, base);
    return ["http:", "https:", "mailto:"].includes(url.protocol) ? url.href : null;
  } catch {
    return null;
  }
}

/** An external image is a named link with a picture symbol; its bytes are never requested. */
export class PictureWidget extends WidgetType {
  readonly label: string;
  readonly address: string;
  constructor(label: string, address: string) {
    super();
    this.label = label;
    this.address = address;
  }
  override eq(other: PictureWidget): boolean {
    return this.label === other.label && this.address === other.address;
  }
  override toDOM(view: EditorView): HTMLElement {
    const link = document.createElement("a");
    link.className = "cm-live-link cm-live-picture";
    const root = view.dom.getRootNode();
    const template =
      root instanceof ShadowRoot ? root.host.parentElement?.querySelector("template[data-editor-picture]") : null;
    if (template instanceof HTMLTemplateElement) {
      link.append(template.content.cloneNode(true));
    }
    link.append(document.createTextNode(this.label || "Picture"));
    const href = safeAddress(this.address, document.baseURI);
    if (href) {
      link.href = href;
    }
    link.dataset.liveLink = this.address;
    link.title = "Ctrl+click or ⌘+click to open picture";
    link.rel = "noopener noreferrer";
    link.target = "_blank";
    return link;
  }
  override ignoreEvent(): boolean {
    return false;
  }
}
