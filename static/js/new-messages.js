// The server marks the new messages. This script finds out which of them the member saw, and tells the server.
import {openPage, plural, showOpened} from './compose.js';

const row = document.querySelector('.new-messages');
const button = row.querySelector('button');
const {address, user} = row.dataset;
const bar = document.querySelector('.comment-bar');
const thread = document.querySelector('.thread');

const seenTime = 2000;
const checkInterval = 200;
const groupTime = 1000;
const retryTime = 10000;
// The server permits forms up to 64 KB.
const groupSize = 500;

// The new messages of the topic in its order, from the last page that came from the server.
let messages = [];
const seen = new Set();
// The server does not know yet about these. They stay here if the page closes before the answer.
const pendingKey = `seen ${user} ${address}`;
const pending = new Set(JSON.parse(sessionStorage.getItem(pendingKey) || '[]'));
// The message that the button opened last. On another page it comes from the address.
let opened = null;
let timer;

const articleOf = id => document.getElementById('post-' + id);
const unseen = () => messages.filter(({id}) => !seen.has(id));

function readMessages(root) {
  const list = root.querySelector('.new-messages')?.dataset.messages || '';
  messages = list.split(' ').filter(Boolean).map(item => {
    const [id, group, page] = item.split(':').map(Number);
    return {id, group, page};
  });
  for (const id of [...seen, ...pending]) markSeen(id);
  showCount();
}

function showCount() {
  const count = unseen().length;
  const isFocused = document.activeElement === button;
  row.hidden = count === 0;
  button.querySelector('span').textContent = `${count} ${plural(count, 'новый', 'новых', 'новых')}`;
  if (!count && isFocused) bar.querySelector('.field-line')?.focus({preventScroll: true});
}

function savePending() {
  if (pending.size) sessionStorage.setItem(pendingKey, JSON.stringify([...pending]));
  else sessionStorage.removeItem(pendingKey);
}

async function report() {
  clearTimeout(timer);
  timer = undefined;
  const ids = [...pending].slice(0, groupSize);
  if (!ids.length) return;
  let isDone = false;
  try {
    // The request goes on after the page closes.
    const response = await fetch(address, {method: 'POST', body: new URLSearchParams({user, ids: ids.join(' ')}), keepalive: true});
    // The same request cannot become correct later.
    isDone = response.ok || response.status >= 400 && response.status < 500;
  } catch { /* The next try sends them again. */ }
  if (isDone) ids.forEach(id => pending.delete(id));
  savePending();
  if (pending.size) plan(isDone ? 0 : retryTime);
}

function plan(delay) {
  timer ??= setTimeout(report, delay);
}

function markSeen(id) {
  seen.add(id);
  const article = articleOf(id);
  article?.classList.replace('is-new', 'was-new');
  article?.querySelector('.new-dot')?.remove();
}

// The line of the page numbers and the field cover a part of the window, and their height changes.
function isOnScreen(article) {
  const top = Math.max(0, document.querySelector('.list-head').getBoundingClientRect().bottom);
  const bottom = bar.hidden ? innerHeight : Math.min(innerHeight, bar.getBoundingClientRect().top);
  const box = article.getBoundingClientRect();
  const visible = Math.min(box.bottom, bottom) - Math.max(box.top, top);
  return visible > 0 && visible >= Math.min(box.height, bottom - top) / 2;
}

const seenSince = new Map();

function check() {
  if (document.hidden || document.querySelector('dialog[open]')) {
    seenSince.clear();
    return;
  }
  const now = performance.now();
  let isChanged = false;
  for (const article of thread.querySelectorAll('article.is-new')) {
    if (!isOnScreen(article)) {
      seenSince.delete(article);
    } else if (!seenSince.has(article)) {
      seenSince.set(article, now);
    } else if (now - seenSince.get(article) >= seenTime) {
      const id = Number(article.id.slice('post-'.length));
      markSeen(id);
      pending.add(id);
      isChanged = true;
    }
  }
  if (!isChanged) return;
  savePending();
  showCount();
  plan(groupTime);
}

function findNext() {
  const left = unseen();
  const currentPage = Number(document.querySelector('.page-numbers [aria-current]')?.textContent || 1);
  const isNext = ({id, group, page}) => opened ? group > opened.group || group === opened.group && id > opened.id : page >= currentPage;
  return left.find(isNext) || left[0];
}

function openNext() {
  opened = findNext();
  const article = articleOf(opened.id);
  if (article) {
    article.tabIndex = -1;
    article.focus({preventScroll: true});
    article.scrollIntoView();
    return;
  }
  const target = new URL(location.href);
  target.search = opened.page === 1 ? '' : '?page=' + opened.page;
  target.hash = 'post-' + opened.id;
  // A message that came after this page opened is not on it.
  openPage(target);
}

// A closed topic has no comment field, and then comments.js is not on the page.
if (!document.getElementById('comment-field')) showOpened();
readMessages(document);
opened = messages.find(({id}) => location.hash === '#post-' + id);
button.addEventListener('click', openNext);
document.addEventListener('page-load', event => readMessages(event.detail));
addEventListener('pagehide', report);
document.addEventListener('visibilitychange', () => { if (document.hidden) report(); });
setInterval(check, checkInterval);
if (pending.size) plan(0);
