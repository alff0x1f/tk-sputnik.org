// The actions of admins on topics, and the notice with the undo. The page loads again after each action.
// This import also loads the page again when it comes from the memory of the browser.
import {plural} from './compose.js';

const noticeTime = 10000;
const answerTimeout = 30000;
const resultKey = 'topic-action';

const opposites = {pin: 'unpin', unpin: 'pin', close: 'open', open: 'close', archive: 'unarchive', unarchive: 'archive',
  delete: 'restore', restore: 'delete', move: 'move-back'};
const messages = {
  pin: channel => `Тема закреплена в канале «${channel}»`,
  unpin: () => 'Тема откреплена',
  close: () => 'Комментарии закрыты',
  open: () => 'Комментарии открыты',
  archive: () => 'Тема в архиве',
  unarchive: () => 'Тема возвращена из архива',
  delete: () => 'Тема удалена',
  restore: () => 'Тема восстановлена',
  move: channel => `Тема перенесена в канал «${channel}»`
};
const manyMessages = {
  close: () => 'Закрыты комментарии',
  archive: () => 'Перенесено в архив',
  unarchive: () => 'Возвращено из архива',
  delete: () => 'Удалено',
  move: channel => `Перенесено в канал «${channel}»`
};

const notices = document.querySelector('.notices');
const {address, user} = notices.dataset;
const menu = document.querySelector('.topic-menu');
const moveDialog = document.getElementById('move-dialog');
let busy = false;
let errorNotice;
let showTarget;

export const countTopics = n => `${n} ${plural(n, 'тема', 'темы', 'тем')}`;
const message = (action, channel) => count =>
  count === 1 ? messages[action](channel) : `${manyMessages[action](channel)}: ${countTopics(count)}`;

// The mode «Разобрать» can have a scope in place of the IDs. It is the fields for all topics of a list.
function topicsOf(element) {
  const {topics, scope} = element.closest('[data-topics]').dataset;
  return scope ? Object.fromEntries(new URLSearchParams(scope)) : {topics};
}

// A click from the keyboard has no count.
export const isKeyboard = event => event.detail === 0;

function showNotice(text, time, ...buttons) {
  const notice = document.createElement('p');
  notice.className = 'notice';
  notice.append(text, ...buttons);
  notices.append(notice);
  setTimeout(() => notice.remove(), time);
  return notice;
}

function showError(text) {
  const inDialog = document.querySelector('dialog[open] .form-error');
  if (inDialog) {
    inDialog.textContent = text;
    return;
  }
  errorNotice?.remove();
  errorNotice = showNotice(text, noticeTime);
}

async function send(fields) {
  let response;
  let text;
  try {
    response = await fetch(address, {method: 'POST', body: new URLSearchParams({user, ...fields}), signal: AbortSignal.timeout(answerTimeout)});
    text = await response.text();
  } catch {
    throw new Error('Нет связи с сервером. Попробуйте ещё раз.');
  }
  if (response.ok) return JSON.parse(text);
  if ([400, 409, 422].includes(response.status)) throw new Error(text.trim());
  if (response.status === 404) throw new Error('Действие недоступно. Возможно, вы вышли из аккаунта. Обновите страницу.');
  throw new Error('Сервер не ответил как нужно. Попробуйте ещё раз чуть позже.');
}

// The result waits in the tab for the next load of the page. It replaces the result of the action before.
async function run(fields, {message, canUndo = false, byKeyboard = false, button}) {
  if (busy) return;
  busy = true;
  button.disabled = true;
  document.querySelectorAll('dialog .form-error').forEach(error => { error.textContent = ''; });
  errorNotice?.remove();
  try {
    const changed = await send(fields);
    const result = {user, byKeyboard, text: changed.topics.length ? message?.(changed.topics.length) : 'Ничего не изменилось.'};
    if (canUndo && changed.topics.length) {
      result.undo = {action: opposites[fields.action], topics: changed.topics.join(' ')};
      if (fields.action === 'move') Object.assign(result.undo, {channel: fields.channel, old_channels: changed.old_channels.join(' ')});
    }
    try {
      sessionStorage.removeItem(resultKey);
      sessionStorage.setItem(resultKey, JSON.stringify(result));
    } catch {
      // The action is done, so the page must load again even when the browser does not keep the result.
    }
    location.reload();
  } catch (error) {
    busy = false;
    button.disabled = false;
    if (byKeyboard) button.focus();
    showError(error.message);
  }
}

function showResult() {
  const result = JSON.parse(sessionStorage.getItem(resultKey) || 'null');
  if (!result) return;
  const isFirst = !result.shownAt;
  result.shownAt ??= Date.now();
  const left = result.shownAt + noticeTime - Date.now();
  if (result.user !== user || left <= 0 || left > noticeTime) {
    sessionStorage.removeItem(resultKey);
    return;
  }
  sessionStorage.setItem(resultKey, JSON.stringify(result));
  setTimeout(() => { if (!busy) sessionStorage.removeItem(resultKey); }, left);
  let undo;
  if (result.undo) {
    undo = document.createElement('button');
    undo.type = 'button';
    undo.className = 'link-button';
    undo.textContent = 'Отменить';
    undo.addEventListener('click', event => run(result.undo, {byKeyboard: isKeyboard(event), button: undo}));
  }
  if (result.text) showNotice(result.text, left, ...(undo ? [undo] : []));
  // The reload takes the focus away.
  if (isFirst && result.byKeyboard) (undo || menu?.querySelector('summary') || document.getElementById('pick-page'))?.focus({preventScroll: true});
}

export function openDialog(dialog, opener) {
  // The dialog returns the focus to this place.
  opener.focus();
  dialog.querySelector('.form-error').textContent = '';
  if (dialog === moveDialog) showTarget();
  dialog.showModal();
  // Chrome gives the focus to the list that scrolls, and the arrow keys would not select a channel.
  (dialog.querySelector('input:checked') || dialog.querySelector('input:enabled'))?.focus();
}

export function act(action, button, byKeyboard) {
  const {channel} = button.closest('[data-topics]').dataset;
  run({action, ...topicsOf(button)}, {message: message(action, channel), canUndo: true, byKeyboard, button});
}

document.addEventListener('click', event => {
  const target = event.target;
  if (menu && !menu.contains(target)) menu.open = false;

  const opener = target.closest('[data-dialog]');
  if (opener) {
    if (menu) menu.open = false;
    openDialog(document.getElementById(opener.dataset.dialog), menu?.querySelector('summary') || opener);
    return;
  }
  if (target.closest('[data-close]')) target.closest('dialog')?.close();

  const button = target.closest('[data-action]');
  if (!button) return;
  const byKeyboard = isKeyboard(event);
  if (menu?.contains(button)) {
    menu.open = false;
    if (byKeyboard) menu.querySelector('summary').focus();
  }
  act(button.dataset.action, button, byKeyboard);
});

menu?.addEventListener('keydown', event => {
  if (event.key !== 'Escape' || !menu.open) return;
  menu.open = false;
  menu.querySelector('summary').focus();
});
menu?.addEventListener('focusout', event => {
  if (event.relatedTarget && !menu.contains(event.relatedTarget)) menu.open = false;
});

if (moveDialog) {
  const form = moveDialog.querySelector('form');
  const submit = form.querySelector('.button-primary');
  const picked = () => form.querySelector('input:checked');
  // In the mode «Разобрать», each channel has its warning, and the page knows the audiences of the selected topics.
  const warning = ({warning: text, audience}) => {
    const {audiences} = moveDialog.closest('[data-topics]').dataset;
    return audiences === undefined || audiences.split(' ').some(other => other !== audience) ? text : '';
  };
  showTarget = () => {
    submit.disabled = busy || !picked();
    form.querySelector('.move-warning').textContent = picked() ? warning(picked().dataset) : '';
    // The warning takes space from the list.
    picked()?.closest('label').scrollIntoView({block: 'nearest'});
  };
  let byKeyboard = false;
  form.addEventListener('change', showTarget);
  // Enter in a field also sends a click to this button.
  submit.addEventListener('click', event => { byKeyboard = isKeyboard(event); });
  form.addEventListener('submit', event => {
    event.preventDefault();
    const {value, dataset} = picked();
    run({action: 'move', ...topicsOf(moveDialog), channel: value},
      {message: message('move', dataset.name), canUndo: true, byKeyboard, button: submit});
  });
}

showResult();
