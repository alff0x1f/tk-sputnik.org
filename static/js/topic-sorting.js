// The mode «Разобрать»: the filters and the selection of many topics.
const filters = document.querySelector('.sort-filters');
const focusKey = 'sort-filter';

// A new filter loads the page again, and the keyboard must stay at the same filter.
filters.addEventListener('change', event => {
  try {
    sessionStorage.setItem(focusKey, event.target.name);
  } catch {
    // Without the memory of the tab, only the focus is lost.
  }
  filters.requestSubmit();
});
try {
  const name = sessionStorage.getItem(focusKey);
  sessionStorage.removeItem(focusKey);
  if (name) filters.elements[name]?.focus({preventScroll: true});
} catch {
  // See above.
}
