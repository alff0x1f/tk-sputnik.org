import {addPhotos, countCharacters, deleteDraft, hasFiles, liftAboveKeyboard, newId, pastedPhotos, plural, readDrafts, readPhotos, requestLogin,
  saveDraft, send} from './compose.js';

const bar = document.querySelector('.comment-bar');
const thread = document.querySelector('.thread');
const template = document.getElementById('comment-field');
const {address, topic, user} = bar.dataset;
const isMember = user !== '0';
const textLimit = Number(bar.dataset.textLimit);
const photoLimit = Number(bar.dataset.photoLimit);
const modifier = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘' : 'Ctrl+';

const newCommentKey = 'new-comment';

const articleOf = id => document.getElementById('post-' + id);
const idOf = article => article.id.slice('post-'.length);
const nameOf = article => article.querySelector('.post-head strong').textContent;

// Each group of replies has one field, and the parent of the bottom field is empty.
const draftPrefix = `${user}/comment/${topic}/`;
const fields = new Map();
let activeField = null;
// A text typed before the drafts are here would replace the saved draft.
let draftsLoaded = false;

function groupOf(parent) {
  const found = document.getElementById('replies-' + parent);
  if (found) return found;
  const article = articleOf(parent);
  if (!article) return null;
  const group = document.createElement('div');
  group.className = 'replies';
  group.id = 'replies-' + parent;
  group.dataset.parent = parent;
  group.setAttribute('role', 'group');
  group.setAttribute('aria-label', 'Ответы на комментарий ' + nameOf(article));
  article.after(group);
  return group;
}

function countNewReply() {
  const heading = thread.querySelector('.list-head h2');
  const count = parseInt(heading.textContent, 10) + 1;
  heading.textContent = `${count} ${plural(count, 'комментарий', 'комментария', 'комментариев')}`;
}

// A new fragment does not load a page that is already open.
function openPage(target) {
  const next = new URL(target, location.href);
  if (next.pathname + next.search !== location.pathname + location.search) {
    location.assign(next);
    return;
  }
  // After a reload, the browser goes to the old place and not to the fragment.
  sessionStorage.setItem(newCommentKey, next.hash);
  history.replaceState(null, '', next);
  location.reload();
}

function showNewComment() {
  const target = sessionStorage.getItem(newCommentKey);
  if (!target) return;
  sessionStorage.removeItem(newCommentKey);
  history.scrollRestoration = 'manual';
  document.querySelector(target)?.scrollIntoView();
}

function createField(parent) {
  const root = template.content.firstElementChild.cloneNode(true);
  const hint = parent ? 'Написать ответ…' : 'Написать комментарий…';
  const line = root.querySelector('.field-line');
  const form = root.querySelector('form');
  const text = form.querySelector('textarea');
  const addressee = form.querySelector('.field-to');
  const error = form.querySelector('.field-error');
  const submit = form.querySelector('.button-primary');
  const smileyPanel = form.querySelector('.field-smilies');
  const smileyTool = form.querySelector('[data-tool=smiley]');
  const photoList = form.querySelector('.field-photos');
  const photoItem = photoList.querySelector('template');
  const files = form.querySelector('[type=file]');
  const draftKey = draftPrefix + parent;
  let photos = [];
  // The selected files that are not ready yet.
  let adding = Promise.resolve();
  let addingCount = 0;
  let to = null;
  // The key stays the same only while the message is the same.
  let sendKey = null;
  let dirty = false;
  let sending = false;
  let saving = null;

  text.placeholder = hint;
  text.setAttribute('aria-label', parent ? 'Ваш ответ' : 'Комментарий');
  submit.title = modifier + 'Enter';

  const isEmpty = () => !text.value.trim() && !photos.length;

  function setError(message) {
    error.textContent = message;
  }

  function fitText() {
    if (CSS.supports('field-sizing', 'content')) return;
    const top = scrollY;
    text.style.height = 'auto';
    text.style.height = text.scrollHeight + 'px';
    scrollTo(scrollX, top);
  }

  function refresh() {
    const preview = line.querySelector('.field-hint');
    if (isEmpty()) {
      preview.textContent = hint;
    } else {
      const mark = document.createElement('b');
      mark.textContent = sending ? 'Отправляем' : error.textContent ? 'Не отправлен' : 'Черновик';
      preview.replaceChildren(mark, text.value.trim().slice(0, 200) || 'Фото');
    }
    const target = to && articleOf(to);
    addressee.hidden = !target;
    if (target) addressee.querySelector('b').textContent = nameOf(target);
    submit.disabled = sending || addingCount > 0 || isEmpty();
    form.querySelector('[data-tool=photo]').disabled = sending || !draftsLoaded;
    submit.textContent = sending ? 'Отправляем…' : 'Отправить';
    text.readOnly = sending || !draftsLoaded;
    fitText();
  }

  function place() {
    if (!parent) {
      if (!root.isConnected) bar.append(root);
    } else if (form.hidden && isEmpty()) {
      const group = root.parentElement;
      root.remove();
      if (group && !group.children.length) group.remove();
    } else if (!root.isConnected) {
      groupOf(parent)?.append(root);
    }
  }

  // A reload can come right after a letter, so the save does not wait. A new change waits for the save before it.
  async function writeDraft() {
    while (dirty) {
      dirty = false;
      const isDraft = !isEmpty();
      try {
        await (isDraft ? saveDraft({key: draftKey, text: text.value, to, sendKey}, photos) : deleteDraft(draftKey));
      } catch {
        if (isDraft) setError('Не удалось сохранить черновик. Сообщение пропадёт, если закрыть страницу.');
      }
    }
    saving = null;
  }

  function save() {
    dirty = true;
    saving ??= writeDraft();
    refresh();
    return saving;
  }

  function changed() {
    sendKey = null;
    save();
  }

  function showPhotos() {
    photoList.hidden = !photos.length;
    photoList.replaceChildren(photoItem, ...photos.map((photo, i) => {
      const item = photoItem.content.firstElementChild.cloneNode(true);
      const remove = item.querySelector('button');
      item.querySelector('img').src = photo.url;
      item.querySelector('img').alt = 'Фото ' + (i + 1);
      remove.setAttribute('aria-label', 'Убрать фото ' + (i + 1));
      remove.addEventListener('click', () => {
        if (sending) return;
        photos = photos.filter(other => other !== photo);
        URL.revokeObjectURL(photo.url);
        setError('');
        showPhotos();
        changed();
        text.focus();
      });
      return item;
    }));
  }

  function addFiles(selected) {
    if (sending || !draftsLoaded) return;
    setError('');
    addingCount++;
    refresh();
    adding = adding.then(async () => {
      const message = await addPhotos(selected, {limit: photoLimit, place: 'комментарии', count: () => photos.length, add(photo) {
        photos.push(photo);
        showPhotos();
        changed();
        // The field leaves the page if the person closes it before the first photo is ready.
        place();
      }});
      addingCount--;
      setError(message);
      refresh();
    });
  }

  function toggleSmilies(open) {
    smileyPanel.hidden = !open;
    smileyTool.setAttribute('aria-expanded', open);
  }

  function insertText(value) {
    text.focus();
    if (text.readOnly) return;
    // The command is old, but only it lets the person undo the change.
    if (document.execCommand('insertText', false, value)) return;
    text.setRangeText(value, text.selectionStart, text.selectionEnd, 'end');
    changed();
  }

  async function restore(draft) {
    if (saving || sending || !isEmpty()) return;
    const stored = await readPhotos(draft);
    if (saving || sending || !isEmpty()) return;
    photos = stored;
    showPhotos();
    if (photos.length < (draft.photos || []).length) setError('Часть фото из черновика не сохранилась. Добавьте их снова.');
    text.value = draft.text;
    to ??= articleOf(draft.to) ? draft.to : null;
    sendKey = draft.sendKey;
    place();
    refresh();
  }

  function expand() {
    activeField = field;
    bar.hidden = !!parent;
    line.hidden = true;
    form.hidden = false;
    place();
    refresh();
    text.focus({preventScroll: true});
    text.setSelectionRange(text.value.length, text.value.length);
    root.scrollIntoView({block: 'nearest'});
  }

  function setAddressee(id) {
    if (sending || to === id) return;
    to = id;
    if (isEmpty()) refresh();
    else changed();
  }

  function close(focus = false) {
    const opener = articleOf(to || parent)?.querySelector('.respond');
    activeField = null;
    bar.hidden = false;
    form.hidden = true;
    toggleSmilies(false);
    line.hidden = false;
    place();
    refresh();
    if (focus) (root.isConnected ? line : opener)?.focus({preventScroll: true});
  }

  async function submitText() {
    if (sending || addingCount > 0 || isEmpty()) return;
    const extra = countCharacters(text.value.trim()) - textLimit;
    if (extra > 0) {
      setError(`Комментарий слишком длинный. Лишних знаков: ${extra}.`);
      return;
    }
    setError('');
    sending = true;
    sendKey ??= newId();
    // If the page closes before the answer, the saved key prevents a second copy.
    await save();
    let answer;
    try {
      answer = await send(address, {key: sendKey, user, text: text.value, parent, reply_to: to}, {photos});
    } catch (failure) {
      sending = false;
      setError(failure.message);
      refresh();
      return;
    }
    text.value = '';
    to = null;
    for (const {url} of photos) URL.revokeObjectURL(url);
    photos = [];
    showPhotos();
    changed();
    // The draft must not come back on the page that opens next.
    await saving;
    sending = false;
    const isOpen = activeField === field;
    if (!parent) {
      openPage(answer.address);
      return;
    }
    root.before(document.createRange().createContextualFragment(answer.text));
    countNewReply();
    const sent = root.previousElementSibling;
    if (isOpen) close();
    else place();
    if (isOpen) sent.querySelector('.respond').focus({preventScroll: true});
  }

  line.addEventListener('click', () => openField(field));
  addressee.querySelector('button').addEventListener('click', () => {
    setAddressee(null);
    text.focus();
  });
  text.addEventListener('input', () => {
    setError('');
    changed();
  });
  form.addEventListener('submit', event => {
    event.preventDefault();
    submitText();
  });
  form.addEventListener('keydown', event => {
    if (event.isComposing) return;
    if (event.key === 'Escape') {
      event.preventDefault();
      if (smileyPanel.hidden) {
        close(true);
        return;
      }
      toggleSmilies(false);
      text.focus();
    } else if (event.key === 'Enter' && (event.ctrlKey || event.metaKey)) {
      event.preventDefault();
      submitText();
    }
  });
  // A press on the tools must not take the cursor from the text.
  form.addEventListener('mousedown', event => {
    if (event.target.closest('button')) event.preventDefault();
  });
  form.querySelector('[data-tool=photo]').addEventListener('click', () => files.click());
  files.addEventListener('change', () => {
    addFiles([...files.files]);
    files.value = '';
  });
  text.addEventListener('paste', event => {
    const pasted = pastedPhotos(event.clipboardData);
    if (!pasted.length) return;
    event.preventDefault();
    addFiles(pasted);
  });
  form.addEventListener('dragover', event => {
    if (hasFiles(event)) event.preventDefault();
  });
  form.addEventListener('drop', event => {
    if (!hasFiles(event)) return;
    event.preventDefault();
    addFiles([...event.dataTransfer.files]);
  });
  smileyTool.addEventListener('click', () => toggleSmilies(smileyPanel.hidden));
  smileyPanel.addEventListener('click', event => {
    const value = event.target.closest('[data-insert]')?.dataset.insert;
    if (value) insertText(value);
  });

  const field = {root, parent, refresh, restore, expand, setAddressee, close};
  refresh();
  place();
  return field;
}

function fieldOf(parent) {
  if (!fields.has(parent)) fields.set(parent, createField(parent));
  return fields.get(parent);
}

function openField(field) {
  if (!isMember) {
    // The bottom field is on each page, so its address does not change.
    requestLogin(location.pathname + location.search + '#comment');
    return;
  }
  if (activeField !== field) activeField?.close();
  field.expand();
}

function answer(article) {
  const parent = article.closest('.replies')?.dataset.parent;
  if (!isMember) {
    const page = new URL(location.href);
    page.searchParams.set('page', article.closest('[data-page]').dataset.page);
    requestLogin(page.pathname + page.search + '#answer-' + idOf(article));
    return;
  }
  const field = fieldOf(parent || idOf(article));
  if (activeField !== field) activeField?.close();
  field.setAddressee(parent ? idOf(article) : null);
  field.expand();
}

thread.addEventListener('click', event => {
  const article = event.target.closest('.respond')?.closest('article');
  if (article) answer(article);
});

// A selection of text can start in the field and end outside it.
let pressedInside = false;
document.addEventListener('pointerdown', event => {
  pressedInside = !!activeField?.root.contains(event.target);
}, true);
document.addEventListener('click', event => {
  if (!activeField || event.detail && pressedInside) return;
  if (!activeField.root.contains(event.target)) activeField.close();
}, true);

async function loadDrafts() {
  if (!isMember) return;
  try {
    for (const draft of await readDrafts(draftPrefix)) {
      const parent = draft.key.slice(draftPrefix.length);
      if (!parent || articleOf(parent)) await fieldOf(parent).restore(draft);
    }
  } catch {
    // Without the database a person can still write, and a failed save shows its own message.
  }
}

// After a login, the address has the field that the person wanted.
function openWantedField() {
  const [, id] = /^#(?:comment|answer-(\d+))$/.exec(location.hash) || [null, null];
  if (!isMember || id === null) return;
  history.replaceState(history.state, '', location.pathname + location.search);
  const article = id && articleOf(id);
  if (article) answer(article);
  else openField(fieldOf(''));
}

liftAboveKeyboard(bar);
fieldOf('');
showNewComment();
await loadDrafts();
draftsLoaded = true;
fields.forEach(field => field.refresh());
openWantedField();
document.addEventListener('page-load', loadDrafts);
