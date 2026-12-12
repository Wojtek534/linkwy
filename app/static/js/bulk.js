// @ts-check
// static/js/bulk.js — sends the rows ticked in a page's list with an action on them.
// Written by: hand.
// Read by: static/js/app.js; templates/components/menu.gohtml and templates/components/row.gohtml name its hooks.

/**
 * a hidden field of a form
 * @param {string} name the field's name
 * @param {string} value its value
 * @returns {HTMLInputElement}
 */
function hidden(name, value) {
  const field = document.createElement("input");
  field.type = "hidden";
  field.name = name;
  field.value = value;
  return field;
}

let selection = "";

// Only an explicit Select all can replace the visible IDs with a snapshot.
document.addEventListener("submit", (event) => {
  const form = event.target;
  if (!(form instanceof HTMLFormElement) || form.dataset.bulk === undefined) return;
  const values = new URLSearchParams();
  if (selection) {
    values.set("selection", selection);
  } else {
    for (const box of document.querySelectorAll('[data-library] [data-row] input[name="item"]:checked')) {
      if (box instanceof HTMLInputElement) values.append("item", box.value);
    }
  }
  if (!values.size) {
    event.preventDefault();
    return;
  }
  values.set("back", location.pathname + location.search);
  const url = new URL(form.action);
  if (!["delete", "refetch"].includes(url.searchParams.get("action") ?? "")) {
    event.preventDefault();
    for (const [name, value] of values) url.searchParams.append(name, value);
    location.assign(url.href);
    return;
  }
  for (const old of form.querySelectorAll("[data-selection-field]")) old.remove();
  for (const [name, value] of values) {
    const field = hidden(name, value);
    field.dataset.selectionField = "";
    form.append(field);
  }
});

const actions = document.querySelector(".lw-heading details:has(form[data-bulk])");
const list = document.querySelector("[data-library]");
if (actions instanceof HTMLElement && list instanceof HTMLElement) {
  const boxes = [...list.querySelectorAll('input[name="item"]')].filter((box) => box instanceof HTMLInputElement);
  const all = list.querySelector("[data-select-all]");
  const bar = document.createElement("div");
  bar.className = "lw-selection";
  const count = document.createElement("span");
  count.setAttribute("role", "status");
  const clear = document.createElement("button");
  clear.type = "button";
  clear.className = "lw-button";
  clear.textContent = "Clear";
  const total = Number(list.dataset.total);
  const select = document.createElement("button");
  const whole = document.createElement("button");
  for (const button of [select, whole]) {
    button.className = "lw-button";
    button.type = "button";
  }
  select.textContent = "Select page";
  whole.textContent = "Select all " + total;
  let revision = 0;
  select.onclick = () => {
    for (const box of boxes) box.checked = true;
    update();
    clear.focus();
  };
  whole.onclick = async () => {
    const at = ++revision;
    whole.disabled = true;
    try {
      const response = await fetch(location.href, {
        headers: { "X-Linkwy-Selection": "all" }, cache: "no-store",
      });
      const result = await response.json();
      if (at !== revision) return;
      if (!response.ok || result.count !== total || typeof result.selection !== "string") {
        count.textContent = "List changed. Reload before selecting all.";
        return;
      }
      selection = result.selection;
      update();
      clear.focus();
    } catch {
      if (at === revision) count.textContent = "Could not select all. Only this page is selected.";
    } finally {
      whole.disabled = false;
    }
  };
  actions.before(bar);
  bar.append(select, count, whole, clear, actions);

  function update() {
    const n = boxes.filter((box) => box.checked).length;
    if (all instanceof HTMLInputElement) {
      all.checked = n === boxes.length && n > 0;
      all.indeterminate = n > 0 && n < boxes.length;
    }
    count.textContent = selection ? total + " selected across all pages" : n ? n + " selected on this page" : "";
    whole.hidden = !!selection || n !== boxes.length || total <= n;
    clear.hidden = n === 0;
    if (actions instanceof HTMLElement) actions.hidden = n === 0;
    select.hidden = n > 0 || !boxes.length;
  }
  clear.onclick = () => {
    revision++;
    selection = "";
    for (const box of boxes) box.checked = false;
    update();
    boxes[0]?.focus();
  };
  list.addEventListener("change", (event) => {
    revision++;
    selection = "";
    if (event.target === all && all instanceof HTMLInputElement) {
      for (const box of boxes) box.checked = all.checked;
    }
    update();
  });
  window.addEventListener("pageshow", (event) => {
    if (event.persisted) clear.click();
  });
  update();
}
