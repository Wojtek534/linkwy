// @ts-check
// static/js/choice.js — makes a combobox search its choices and lets an autocomplete's suggestion be taken, by pointer or by keys.
// Written by: hand.
// Read by: static/js/app.js; templates/components/combobox.gohtml and autocomplete.gohtml name its hooks.

const OPTION = '[role="option"]'; // an entry of a list of choices
const SELECTED = "aria-selected"; // marks the entry the arrow keys stand on, which Enter takes

/**
 * the entries of a list that are shown, in their order
 * @param {HTMLElement} list the list of choices
 * @returns {HTMLElement[]}
 */
function shownOptions(list) {
  const shown = [];
  for (const option of list.querySelectorAll(OPTION)) {
    if (option instanceof HTMLElement && !option.hidden) {
      shown.push(option);
    }
  }
  return shown;
}

/**
 * moves the mark to one entry, or takes it off every entry, and tells the input which entry is marked
 * @param {HTMLInputElement} input the field the list belongs to
 * @param {HTMLElement} list the list of choices
 * @param {HTMLElement | null} marked the entry to mark
 * @returns {void}
 */
function mark(input, list, marked) {
  for (const option of list.querySelectorAll(OPTION)) {
    option.setAttribute(SELECTED, String(option === marked));
  }
  if (marked === null) {
    input.removeAttribute("aria-activedescendant");
    return;
  }
  input.setAttribute("aria-activedescendant", marked.id);
  marked.scrollIntoView({ block: "nearest" });
}

/**
 * opens or closes a list, and says so on its input; a closed list has no marked entry
 * @param {HTMLInputElement} input the field the list belongs to
 * @param {HTMLElement} list the list of choices
 * @param {boolean} open whether the list is shown
 * @returns {void}
 */
function setOpen(input, list, open) {
  list.hidden = !open;
  input.setAttribute("aria-expanded", String(open));
  if (!open) {
    mark(input, list, null);
  }
}

/**
 * moves the mark one entry down or up, around the ends, and opens the list where it was closed
 * @param {HTMLInputElement} input the field the list belongs to
 * @param {HTMLElement} list the list of choices
 * @param {1 | -1} direction down or up
 * @returns {void}
 */
function step(input, list, direction) {
  const options = shownOptions(list);
  if (options.length === 0) {
    return;
  }
  const current = options.findIndex((option) => option.getAttribute(SELECTED) === "true");
  const start = direction === 1 ? -1 : options.length;
  const next = options[((current === -1 ? start : current) + direction + options.length) % options.length];
  setOpen(input, list, true);
  mark(input, list, next ?? null);
}

/**
 * gives every entry of a list an id, which the input names when the entry is marked
 * @param {HTMLElement} list the list of choices
 * @returns {void}
 */
function nameOptions(list) {
  let index = 0;
  for (const option of list.querySelectorAll(OPTION)) {
    option.id = `${list.id}-${index}`;
    option.setAttribute(SELECTED, "false");
    index += 1;
  }
}

/**
 * wires the keys of an input and the presses on its list: the arrows move the mark, Enter and a press take an entry, Escape and leaving close the list
 * @param {HTMLInputElement} input the field the list belongs to
 * @param {HTMLElement} list the list of choices
 * @param {(option: HTMLElement) => void} take what happens to the entry that is taken
 * @returns {void}
 */
function wire(input, list, take) {
  input.addEventListener("keydown", (event) => {
    if (event.key === "ArrowDown" || event.key === "ArrowUp") {
      event.preventDefault();
      step(input, list, event.key === "ArrowDown" ? 1 : -1);
    } else if (event.key === "Enter" && !list.hidden) {
      const marked = list.querySelector(`${OPTION}[${SELECTED}="true"]`);
      if (marked instanceof HTMLElement) {
        event.preventDefault(); // the entry is taken; the form is not sent
        take(marked);
      }
    } else if (event.key === "Escape" && !list.hidden) {
      event.preventDefault();
      setOpen(input, list, false);
    }
  });
  // The press is caught before the input loses its focus, so the list is still there to take from.
  list.addEventListener("pointerdown", (event) => {
    event.preventDefault();
    const option = event.target instanceof Element ? event.target.closest(OPTION) : null;
    if (option instanceof HTMLElement) {
      take(option);
    }
  });
  input.addEventListener("blur", () => {
    setOpen(input, list, false);
  });
}

/**
 * the words of the choice a select holds, or nothing where it holds the empty one
 * @param {HTMLSelectElement} select the select a combobox stands over
 * @returns {string}
 */
function chosenLabel(select) {
  const chosen = select.selectedOptions[0];
  return chosen === undefined || chosen.value === "" ? "" : (chosen.textContent ?? "").trim();
}

/**
 * puts the search over a combobox's select: the select keeps the value the form sends, the search and the list are what the user sees
 * @param {HTMLElement} root the combobox, carrying `data-combobox`
 * @returns {void}
 */
function enhanceCombobox(root) {
  const select = root.querySelector('select[data-part="control"]');
  const search = root.querySelector('input[data-part="search"]');
  const list = root.querySelector('[data-part="list"]');
  const empty = root.querySelector('[data-part="empty"]');
  if (
    root.dataset.enhanced === "true" ||
    !(select instanceof HTMLSelectElement) ||
    !(search instanceof HTMLInputElement) ||
    !(list instanceof HTMLElement)
  ) {
    return;
  }
  root.dataset.enhanced = "true";
  for (const option of select.options) {
    if (option.value !== "") {
      const entry = document.createElement("li");
      entry.setAttribute("role", "option");
      entry.dataset.value = option.value;
      entry.textContent = (option.textContent ?? "").trim();
      list.append(entry);
    }
  }
  nameOptions(list);

  // The search takes the select's place in every way a user or a screen reader meets it.
  search.id = `${select.id}-search`;
  const label = root.querySelector('label[data-part="label"]');
  if (label instanceof HTMLLabelElement) {
    label.htmlFor = search.id;
  }
  for (const name of ["aria-describedby", "aria-invalid", "aria-required"]) {
    const value = select.getAttribute(name);
    if (value !== null) {
      search.setAttribute(name, value);
    }
  }
  search.disabled = select.disabled;
  search.value = chosenLabel(select);
  if (select.autofocus) {
    search.autofocus = true;
  }
  select.hidden = true;
  search.hidden = false;
  if (search.autofocus) {
    search.focus();
  }

  /**
   * shows the entries that hold what was typed, and the note where none does
   * @param {string} typed what the search holds
   * @returns {void}
   */
  const narrow = (typed) => {
    const wanted = typed.trim().toLowerCase();
    let shown = 0;
    for (const option of list.querySelectorAll(OPTION)) {
      if (option instanceof HTMLElement) {
        option.hidden = !(option.textContent ?? "").toLowerCase().includes(wanted);
        shown += option.hidden ? 0 : 1;
      }
    }
    setOpen(search, list, shown > 0);
    if (empty instanceof HTMLElement) {
      empty.hidden = shown > 0;
    }
  };

  search.addEventListener("input", () => {
    narrow(search.value);
  });
  search.addEventListener("focus", () => {
    search.select();
    narrow("");
  });
  // Leaving with words that are no choice puts the choice's own words back; leaving it empty takes the empty choice, where there is one.
  search.addEventListener("blur", () => {
    if (search.value.trim() === "" && select.querySelector('option[value=""]') !== null) {
      select.value = "";
    }
    search.value = chosenLabel(select);
    if (empty instanceof HTMLElement) {
      empty.hidden = true;
    }
  });
  wire(search, list, (option) => {
    select.value = option.dataset.value ?? "";
    search.value = chosenLabel(select);
    setOpen(search, list, false);
    select.dispatchEvent(new Event("change", { bubbles: true }));
  });
}

/**
 * lets a suggestion of an autocomplete be taken: htmx fills the list, and this opens it and wires its keys
 * @param {HTMLElement} root the autocomplete, carrying `data-autocomplete`
 * @returns {void}
 */
function enhanceAutocomplete(root) {
  const input = root.querySelector('input[data-part="control"]');
  const list = root.querySelector('[data-part="list"]');
  if (root.dataset.enhanced === "true" || !(input instanceof HTMLInputElement) || !(list instanceof HTMLElement)) {
    return;
  }
  root.dataset.enhanced = "true";
  list.addEventListener("htmx:afterSwap", () => {
    nameOptions(list);
    setOpen(input, list, shownOptions(list).length > 0 && document.activeElement === input);
  });
  wire(input, list, (option) => {
    input.value = (option.textContent ?? "").trim();
    setOpen(input, list, false);
    input.dispatchEvent(new Event("change", { bubbles: true }));
  });
}

/**
 * makes every combobox and autocomplete under an element work; one that already works is passed over
 * @param {ParentNode} within the page, or the part of it htmx has just put in
 * @returns {void}
 */
function enhance(within) {
  for (const root of within.querySelectorAll("[data-combobox]")) {
    if (root instanceof HTMLElement) {
      enhanceCombobox(root);
    }
  }
  for (const root of within.querySelectorAll("[data-autocomplete]")) {
    if (root instanceof HTMLElement) {
      enhanceAutocomplete(root);
    }
  }
}

// What htmx puts into the page later is made to work as what the page came with.
document.addEventListener("htmx:load", (event) => {
  if (event.target instanceof Element && event.target.parentNode !== null) {
    enhance(event.target.parentNode);
  }
});

enhance(document);
