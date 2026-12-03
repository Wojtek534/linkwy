// @ts-check
// static/js/tabs.js — brings the open tab into view in a row of tabs too wide for its screen.
// Written by: hand.
// Read by: static/js/app.js; templates/components/tabs.gohtml names it.

// A row wider than its screen scrolls sideways and opens at its start, where the open tab may not be: the row
// is scrolled so that tab stands in its middle, and the page itself does not move.
for (const row of document.querySelectorAll("[data-tabs]")) {
  const tab = row.querySelector('[aria-current="page"]');
  if (tab === null || row.scrollWidth <= row.clientWidth) {
    continue;
  }
  const rowBox = row.getBoundingClientRect();
  const tabBox = tab.getBoundingClientRect();
  if (tabBox.left < rowBox.left || tabBox.right > rowBox.right) {
    row.scrollLeft += tabBox.left - rowBox.left - (rowBox.width - tabBox.width) / 2;
  }
}
