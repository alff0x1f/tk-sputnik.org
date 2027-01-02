// The mode «Выбрать темы»: the filters and the selection of many topics.
import {plural} from './compose.js';
import {act, countTopics, isKeyboard, openDialog} from './topic-actions.js';

const filters = document.querySelector('.sort-filters');
const focusKey = 'sort-filter';
const filterValues = () => new URLSearchParams(new FormData(filters)).toString();
const shownFilters = filterValues();

// A new filter loads the page again, and the keyboard must stay at the same filter.
filters.addEventListener('change', event => {
  try {
    sessionStorage.setItem(focusKey, event.target.name);
  } catch {
    // Without the memory of the tab, only the focus is lost.
  }
  // If the new page does not load, the old list stays below the new filter.
  clearSelection();
  filters.requestSubmit();
});
try {
  const name = sessionStorage.getItem(focusKey);
  sessionStorage.removeItem(focusKey);
  if (name) filters.elements[name]?.focus({preventScroll: true});
} catch {
  // See above.
}

// The forms of the word are for a question: «Удалить 1 тему?»
const askTopics = n => `${n} ${plural(n, 'тему', 'темы', 'тем')}`;
const questions = {
  close: {text: n => `Закрыть комментарии в ${n} ${plural(n, 'теме', 'темах', 'темах')}?`, button: 'Закрыть'},
  archive: {text: n => `Перенести в архив ${askTopics(n)}?`, button: 'Перенести'},
  unarchive: {text: n => `Вернуть из архива ${askTopics(n)}?`, button: 'Вернуть'},
  delete: {text: n => `Удалить ${askTopics(n)}?`, button: 'Удалить'}
};

const root = document.querySelector('.sorting');
const boxes = [...root.querySelectorAll('.topic > input')];
const pageBox = document.getElementById('pick-page');
const allButton = document.getElementById('pick-all');
const confirmDialog = document.getElementById('confirm-dialog');
const buttons = root.querySelectorAll('.sort-actions .button');
// All topics of the list are selected, also on the other pages.
let isAll = false;
let count = 0;

// The other script takes the topics for an action from the attributes of the root.
function showSelection() {
  const picked = boxes.filter(box => box.checked);
  count = isAll ? Number(allButton.dataset.count) : picked.length;
  root.dataset.topics = picked.map(box => box.value).join(' ');
  if (isAll) root.dataset.scope = allButton.dataset.scope;
  else delete root.dataset.scope;
  const audiences = new Set(picked.map(box => box.dataset.audience));
  // The topics of the other pages can have any audience, and no channel has this one.
  if (isAll && root.hasAttribute('data-all-channels')) audiences.add('unknown');
  root.dataset.audiences = [...audiences].join(' ');

  root.querySelector('.sort-picked').textContent = count ? `Выбрано: ${countTopics(count)}` : 'Выберите темы';
  buttons.forEach(button => { button.disabled = !count; });
  document.getElementById('move-heading').textContent = `Перенести ${askTopics(count)} в канал`;
  if (!pageBox) return;
  pageBox.checked = picked.length === boxes.length;
  pageBox.indeterminate = picked.length > 0 && !pageBox.checked;
  if (allButton) allButton.hidden = isAll || !pageBox.checked || filterValues() !== shownFilters;
}

function clearSelection() {
  boxes.forEach(box => { box.checked = false; });
  isAll = false;
  showSelection();
}

root.addEventListener('change', event => {
  if (event.target === pageBox) boxes.forEach(box => { box.checked = pageBox.checked; });
  else if (!boxes.includes(event.target)) return;
  isAll = false;
  showSelection();
});

allButton?.addEventListener('click', () => {
  isAll = true;
  // The button disappears, and the keyboard must stay near it.
  pageBox.focus({preventScroll: true});
  showSelection();
});

function ask(action, opener) {
  const {text, button} = questions[action];
  const submit = confirmDialog.querySelector('[data-action]');
  const isDelete = action === 'delete';
  confirmDialog.querySelector('h2').textContent = text(count);
  confirmDialog.querySelector('.confirm-scope').hidden = !isAll;
  confirmDialog.querySelector('.confirm-delete').hidden = !isDelete;
  confirmDialog.querySelector('.confirm-delete').textContent = count === 1
    ? 'Участники и гости больше не увидят эту тему. Администратор сможет восстановить её из списка удалённых.'
    : 'Участники и гости больше не увидят эти темы. Администратор сможет восстановить их из списка удалённых.';
  submit.dataset.action = action;
  submit.textContent = button;
  submit.classList.toggle('button-danger', isDelete);
  submit.classList.toggle('button-primary', !isDelete);
  openDialog(confirmDialog, opener);
}

root.addEventListener('click', event => {
  const button = event.target.closest('[data-sort]');
  if (!button) return;
  const action = button.dataset.sort;
  if (isAll || action === 'delete') ask(action, button);
  else act(action, button, isKeyboard(event));
});

// The browser can keep the checkboxes after a reload.
clearSelection();
