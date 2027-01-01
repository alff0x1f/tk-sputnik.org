const titleLimit = 120;
const photoLimit = 10;
const photoSide = 1600;
const photoTypes = ['image/jpeg', 'image/png', 'image/webp'];
const smiliesPath = '/static/demo/smilies/';
const smilies = {smile:':)', biggrin:':D', wink:';)', tease:':P', blush:':oops:', dirol:'8)',
  lol:':lol:', rofl:':ROFL:', pardon:':pardon:', wacko:'%)', drinks:':beer:'};

let topicEditor = null;
let newTopicCount = 0;
// The photos of the open editor: id → {blob, url}.
let photos = new Map();

function loadScript(src) {
  return new Promise((resolve, reject) => {
    const script = document.createElement('script');
    script.src = src;
    script.onload = resolve;
    script.onerror = () => {
      script.remove();
      reject(new Error('Cannot load ' + src));
    };
    document.head.append(script);
  });
}

async function loadEditorLibraries() {
  if (!window.DOMPurify) await loadScript('/static/vendor/dompurify/purify.min.js');
  if (!window.Squire) await loadScript('/static/vendor/squire/squire.js');
}

// The draft is in IndexedDB because localStorage is too small for photos.
let draftDatabase = null;
let draftWork = Promise.resolve();

function openDraftDatabase() {
  draftDatabase ??= new Promise((resolve, reject) => {
    const request = indexedDB.open('club-demo', 1);
    request.onupgradeneeded = () => request.result.createObjectStore('drafts');
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => {
      draftDatabase = null;
      reject(request.error);
    };
  });
  return draftDatabase;
}

// Each step waits for the one before it, so an old save never comes after a delete.
function draftStore(mode, action) {
  const step = draftWork.then(async () => {
    const database = await openDraftDatabase();
    return new Promise((resolve, reject) => {
      const transaction = database.transaction('drafts', mode);
      const request = action(transaction.objectStore('drafts'));
      transaction.oncomplete = () => resolve(request.result);
      transaction.onerror = transaction.onabort = () => reject(transaction.error);
    });
  });
  draftWork = step.catch(() => {});
  return step;
}

const readDraft = () => draftStore('readonly', store => store.get('topic'));
const writeDraft = draft => draftStore('readwrite', store => store.put(draft, 'topic'));
const deleteDraft = () => draftStore('readwrite', store => store.delete('topic'));

function renameElement(node, tag) {
  const next = document.createElement(tag);
  next.append(...node.childNodes);
  node.replaceWith(next);
  return next;
}

const unwrap = node => node.replaceWith(...node.childNodes);

function wrapContent(node, tag) {
  const inner = document.createElement(tag);
  inner.append(...node.childNodes);
  node.append(inner);
}

// Word and Google Docs keep the formats in styles, and Google Docs puts the full text into <b> with a normal weight.
function applyInlineStyle(node) {
  const style = node.getAttribute('style') || '';
  const weight = /font-weight:\s*(\w+)/i.exec(style)?.[1];
  const bold = weight === 'bold' || Number(weight) >= 600;
  if (node.matches('b,strong')) {
    if (weight && !bold) unwrap(node);
    return;
  }
  if (!node.matches('span')) return;
  if (bold) wrapContent(node, 'b');
  if (/font-style:\s*italic/i.test(style)) wrapContent(node, 'i');
  if (/text-decoration[^;]*underline/i.test(style)) wrapContent(node, 'u');
  if (/text-decoration[^;]*line-through/i.test(style)) wrapContent(node, 's');
  unwrap(node);
}

function cleanImage(img) {
  const photo = photos.get(img.dataset.photo);
  const source = photo ? photo.url : img.getAttribute('src') || '';
  const name = source.startsWith(smiliesPath) ? source.slice(smiliesPath.length, -4) : '';
  if (!photo && !Object.hasOwn(smilies, name)) {
    img.remove();
    return;
  }
  for (const {name:attribute} of [...img.attributes]) img.removeAttribute(attribute);
  img.src = source;
  img.alt = photo ? 'Фото' : smilies[name];
  if (photo) img.dataset.photo = photo.id;
}

// Only the formats of the toolbar pass. Everything that enters the editor goes through this function.
function sanitizeText(html) {
  const fragment = DOMPurify.sanitize(html, {
    ALLOWED_TAGS:['b','strong','i','em','u','s','strike','del','span','a','img','br','p','div','h1','h2','h3','h4','h5','h6',
      'ul','ol','li','blockquote','table','thead','tbody','tfoot','tr','td','th'],
    ALLOWED_ATTR:['href','src','style','data-photo'],
    // DOMPurify checks each other attribute as an address, and the photo id is not one.
    ADD_URI_SAFE_ATTR:['data-photo'],
    ALLOWED_URI_REGEXP:/^(?:https?:|mailto:|blob:|\/static\/demo\/smilies\/)/i,
    ALLOW_DATA_ATTR:false,
    ALLOW_ARIA_ATTR:false,
    FORBID_CONTENTS:['script','style','title','template','noscript','svg','math','iframe','audio','video'],
    RETURN_DOM_FRAGMENT:true
  });
  fragment.querySelectorAll('span,b,strong').forEach(applyInlineStyle);
  fragment.querySelectorAll('[style]').forEach(node => node.removeAttribute('style'));
  fragment.querySelectorAll('img').forEach(cleanImage);
  fragment.querySelectorAll('a').forEach(link => {
    if (!/^(https?|mailto):/i.test(link.getAttribute('href') || '')) unwrap(link);
  });
  fragment.querySelectorAll('strong').forEach(node => renameElement(node, 'b'));
  fragment.querySelectorAll('em').forEach(node => renameElement(node, 'i'));
  fragment.querySelectorAll('strike,del').forEach(node => renameElement(node, 's'));
  fragment.querySelectorAll('h1,h3,h4,h5,h6').forEach(node => renameElement(node, 'h2'));
  // A table becomes one line per row.
  fragment.querySelectorAll('tr').forEach(row => {
    const line = document.createElement('p');
    line.textContent = [...row.children].map(cell => cell.textContent.trim()).join(' ');
    row.replaceWith(line);
  });
  fragment.querySelectorAll('table,thead,tbody,tfoot').forEach(unwrap);
  fragment.querySelectorAll('div').forEach(node => {
    if (node.querySelector('p,div,h2,ul,ol,blockquote')) unwrap(node);
    else renameElement(node, 'p');
  });
  // Between blocks, loose text needs a paragraph of its own.
  const isBlock = node => node.nodeType === Node.ELEMENT_NODE && node.matches('p,h2,ul,ol,blockquote');
  if ([...fragment.childNodes].some(isBlock)) {
    let line = null;
    for (const node of [...fragment.childNodes]) {
      if (isBlock(node)) {
        line = null;
      } else if (line) {
        line.append(node);
      } else if (node.textContent.trim() || node.nodeName === 'IMG') {
        line = document.createElement('p');
        node.before(line);
        line.append(node);
      } else {
        node.remove();
      }
    }
  }
  return document.importNode(fragment, true);
}

function textFromHtml(html) {
  const {content} = Object.assign(document.createElement('template'), {innerHTML:html});
  content.querySelectorAll('img').forEach(img => img.replaceWith(img.dataset.photo ? '' : img.alt));
  content.querySelectorAll('br').forEach(br => br.replaceWith('\n'));
  content.querySelectorAll('p,h2,li').forEach(block => block.append('\n'));
  return content.textContent.replace(/[\u200b\ufeff]/g, '').replace(/\u00a0/g, ' ').replace(/\n{2,}/g, '\n').trim();
}

function normalizeLink(value) {
  let link = value.trim();
  if (!link || /\s/.test(link)) return '';
  if (/^[^\s@/:]+@[^\s@/]+\.[^\s@/]+$/.test(link)) link = 'mailto:' + link;
  else if (!/^[a-z][a-z\d+.-]*:(?!\d)/i.test(link)) link = 'https://' + link;
  try {
    const {protocol, hostname} = new URL(link);
    if (protocol === 'mailto:' || /^https?:$/.test(protocol) && (hostname.includes('.') || hostname === 'localhost')) return link;
  } catch { /* The caller shows the error. */ }
  return '';
}

async function shrinkPhoto(file) {
  const bitmap = await createImageBitmap(file);
  const scale = Math.min(1, photoSide / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(1, Math.round(bitmap.width * scale));
  canvas.height = Math.max(1, Math.round(bitmap.height * scale));
  canvas.getContext('2d').drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close();
  const blob = await new Promise(resolve => canvas.toBlob(resolve, file.type, .85));
  if (!blob) throw new Error('Cannot encode the photo');
  return blob;
}

function addPhoto(blob, id = Date.now().toString(36) + '-' + Math.random().toString(36).slice(2)) {
  photos.set(id, {id, blob, url:URL.createObjectURL(blob)});
  return id;
}

const channelLabel = id => id === null ? 'Выберите канал' : channelMark(id) + channels[id];
const modifier = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘' : 'Ctrl+';
const toolbarGroups = [
  [['bold', 'Жирный', 'B'], ['italic', 'Курсив', 'I'], ['underline', 'Подчёркнутый', 'U'], ['strike', 'Зачёркнутый']],
  [['heading', 'Подзаголовок'], ['bullets', 'Маркированный список'], ['numbers', 'Нумерованный список'], ['quote', 'Цитата']],
  [['link', 'Ссылка', 'K'], ['photo', 'Фото'], ['smiley', 'Смайлик']],
  [['undo', 'Отменить', 'Z'], ['redo', 'Повторить', modifier === '⌘' ? '⇧Z' : 'Shift+Z']]
];

function toolbarHtml() {
  return toolbarGroups.map(group => '<span>' + group.map(([name, label, key]) =>
    `<button type="button" data-tool="${name}" disabled aria-label="${label}" title="${label}${key ? ' · ' + modifier + key : ''}">${icon(name)}</button>`
  ).join('') + '</span>').join('');
}

function editorHtml() {
  return `<div class="topic-editor">
    <article class="publication">
      <p class="field-error" id="channel-error" role="alert"></p>
      <div class="meta"><span class="avatar"></span><strong></strong><time>сейчас</time></div>
      <h1 id="topic-title" contenteditable="plaintext-only" role="textbox" aria-label="Заголовок" aria-describedby="title-error"
        data-hint="Заголовок" class="blank" enterkeyhint="next"></h1>
      <small id="title-left" hidden></small>
      <p class="field-error" id="title-error" role="alert"></p>
      <div class="editor-body blank" data-hint="Расскажите подробнее…">
        <div class="post-body rich" id="topic-text" role="textbox" aria-multiline="true" aria-label="Текст темы" aria-describedby="text-error"></div>
        <div class="photo-frame" hidden><button type="button">Удалить</button></div>
      </div>
      <p class="field-error" id="text-error" role="alert"></p>
    </article>
    <div class="editor-panel">
      <p class="field-error" id="photo-error" role="alert"></p>
      <form class="link-panel" hidden novalidate>
        <input type="text" inputmode="url" aria-label="Адрес ссылки" placeholder="https://" autocomplete="off" autocapitalize="none" spellcheck="false">
        <button class="primary">Готово</button><button type="button" id="unlink">Убрать</button>
        <p class="field-error" role="alert"></p>
      </form>
      <div class="smiley-panel" role="group" aria-label="Смайлики" hidden>
        ${Object.entries(smilies).map(([name, code]) => `<button type="button" data-smiley="${name}" title="${code}"><img src="${smiliesPath}${name}.gif" alt="${code}"></button>`).join('')}
      </div>
      <div class="tools" role="group" aria-label="Форматирование">${toolbarHtml()}</div>
      <div class="editor-actions">
        <button type="button" id="drop-draft" hidden>Удалить черновик</button>
        <button type="button" id="cancel-topic">Отмена</button>
        <button type="button" class="primary" id="publish" disabled>Опубликовать</button>
      </div>
      <input type="file" accept="${photoTypes.join()}" multiple hidden>
    </div>
  </div>`;
}

// The keyboard of iOS covers the bottom of the page and does not change its height.
function liftPanel(panel, signal) {
  if (!window.visualViewport) return;
  const lift = () => {
    const covered = innerHeight - visualViewport.height - visualViewport.offsetTop;
    panel.style.bottom = visualViewport.scale === 1 ? Math.max(0, covered) + 'px' : '';
  };
  visualViewport.addEventListener('resize', lift, {signal});
  visualViewport.addEventListener('scroll', lift, {signal});
}

function showEditorAuthor() {
  const name = profile?.displayName || 'Вы';
  $('.topic-editor .avatar').textContent = initials(name);
  $('.topic-editor .meta strong').textContent = name;
}

function closeTopicEditor() {
  topicEditor?.close();
}

function leaveTopicEditor() {
  if (history.state?.from !== undefined) history.back();
  else select('chat');
}

async function openTopicEditor(from) {
  feed.innerHTML = editorHtml();
  $('#crumbs').innerHTML = `<a href="#forum">${icon('left')}Обсуждения</a><span>/</span>
    <div class="channel-picker"><button type="button" aria-expanded="false" aria-describedby="channel-error"></button><div hidden></div></div>
    <small id="draft-status" role="status"></small>`;
  photos = new Map();
  const ownPhotos = photos;
  const root = $('.topic-editor');
  const title = $('#topic-title');
  const body = $('.editor-body');
  const text = $('#topic-text');
  const frame = $('.photo-frame');
  const linkPanel = $('.link-panel');
  const smileyPanel = $('.smiley-panel');
  const files = root.querySelector('input[type=file]');
  const picker = $('.channel-picker button');
  const list = $('.channel-picker div');
  const tool = name => root.querySelector(`[data-tool="${name}"]`);
  const events = new AbortController();
  const {signal} = events;
  let editor = null;
  let channel = typeof from === 'number' ? from : null;
  let dirty = false;
  let published = false;
  let timer = 0;
  let selectedPhoto = null;
  let linkRange = null;

  const session = {close};
  topicEditor = session;
  const isOpen = () => topicEditor === session;
  if (title.contentEditable !== 'plaintext-only') title.contentEditable = 'true';
  showEditorAuthor();
  showChannel();

  function close() {
    if (!isOpen()) return;
    if (dirty) saveDraft();
    topicEditor = null;
    clearTimeout(timer);
    events.abort();
    editor?.destroy();
    feed.replaceChildren();
    if (!published) for (const {url} of ownPhotos.values()) URL.revokeObjectURL(url);
  }

  function setError(id, message) {
    $(id).textContent = message;
  }

  function titleText() {
    return title.textContent.replace(/\s+/g, ' ').trim();
  }

  function photoCount() {
    return text.querySelectorAll('img[data-photo]').length;
  }

  function isEmpty() {
    return !titleText() && !textFromHtml(editor.getHTML()) && !photoCount();
  }

  function showStatus(message) {
    if (isOpen()) $('#draft-status').textContent = message;
  }

  function changed() {
    if (!editor) return;
    dirty = true;
    $('#drop-draft').hidden = isEmpty();
    showStatus('Сохраняем…');
    clearTimeout(timer);
    timer = setTimeout(saveDraft, 1000);
  }

  function saveDraft() {
    clearTimeout(timer);
    dirty = false;
    const empty = isEmpty();
    const {content} = Object.assign(document.createElement('template'), {innerHTML:editor.getHTML()});
    const used = new Set();
    // Blob addresses die with the page. The photo id finds the photo again.
    content.querySelectorAll('img[data-photo]').forEach(img => {
      used.add(img.dataset.photo);
      img.removeAttribute('src');
    });
    const holder = document.createElement('div');
    holder.append(content);
    const draft = {channel, title:title.textContent, html:holder.innerHTML,
      photos:[...used].filter(id => ownPhotos.has(id)).map(id => ({id, blob:ownPhotos.get(id).blob}))};
    (empty ? deleteDraft() : writeDraft(draft)).then(
      () => { if (!dirty) showStatus(empty ? '' : 'Черновик сохранён'); },
      () => { if (!dirty) showStatus('Не удалось сохранить черновик'); });
  }

  function showChannel() {
    picker.innerHTML = channelLabel(channel) + icon('down');
    list.replaceChildren(...channelInfo.map(({name, description}, id) => {
      const option = button(`${channelMark(id, true)}<span><strong>${name}</strong><small>${description}</small></span>`, () => {
        channel = id;
        setError('#channel-error', '');
        showChannel();
        toggleChannels(false);
        picker.focus();
        if (editor) changed();
      }, id === channel);
      option.type = 'button';
      return option;
    }));
  }

  function toggleChannels(open) {
    list.hidden = !open;
    picker.setAttribute('aria-expanded', open);
  }

  picker.onclick = () => toggleChannels(list.hidden);
  document.addEventListener('click', event => {
    if (!event.target.closest('.channel-picker')) toggleChannels(false);
  }, {signal});
  $('.channel-picker').addEventListener('keydown', event => {
    if (event.key !== 'Escape' || list.hidden) return;
    toggleChannels(false);
    picker.focus();
  });

  function showTitle() {
    title.classList.toggle('blank', !title.textContent);
    const left = titleLimit - titleText().length;
    $('#title-left').hidden = left > 20;
    $('#title-left').textContent = left < 0 ? 'Лишних знаков: ' + -left : 'Осталось знаков: ' + left;
    $('#title-left').classList.toggle('over', left < 0);
  }

  title.addEventListener('input', () => {
    // A browser can leave a line break in an empty field, and it hides the hint.
    if (!title.textContent.trim()) title.replaceChildren();
    setError('#title-error', '');
    showTitle();
    changed();
  });
  title.addEventListener('keydown', event => {
    if (event.key !== 'Enter' || event.isComposing) return;
    event.preventDefault();
    editor?.focus();
  });
  title.addEventListener('paste', event => {
    event.preventDefault();
    document.execCommand('insertText', false, event.clipboardData.getData('text/plain').replace(/\s+/g, ' '));
  });
  title.addEventListener('drop', event => event.preventDefault());
  $('#cancel-topic').onclick = leaveTopicEditor;

  let draft = null;
  let draftFailed = false;
  try {
    [draft] = await Promise.all([
      readDraft().catch(() => { draftFailed = true; }),
      loadEditorLibraries()
    ]);
  } catch {
    if (isOpen()) setError('#text-error', 'Не удалось загрузить редактор. Обновите страницу.');
    return;
  }
  if (!isOpen()) return;

  // A title typed while the draft was loading is newer.
  const typed = !!title.textContent;
  for (const {id, blob} of draft?.photos || []) addPhoto(blob, id);
  editor = new Squire(text, {blockTag:'P', sanitizeToDOMFragment:sanitizeText});
  // The photos always have the full width, so the resize handles are not needed.
  editor._imageResizer.destroy();
  const control = modifier === '⌘' ? 'Meta-' : 'Ctrl-';
  for (const key of ['d', 'Shift-5', 'Shift-6']) editor.setKeyHandler(control + key, (_, event) => event.preventDefault());
  editor.setKeyHandler(control + 'k', (_, event) => {
    event.preventDefault();
    openLink();
  });

  if (draft) {
    if (!typed) title.textContent = draft.title;
    if (draft.channel !== null) channel = draft.channel;
    editor.setHTML(draft.html);
    showChannel();
    showStatus('Черновик сохранён');
    $('#drop-draft').hidden = false;
  } else if (draftFailed) {
    showStatus('Не удалось сохранить черновик');
  }
  showTitle();
  showBlank();
  root.querySelectorAll('[data-tool]').forEach(item => { item.disabled = false; });
  tool('undo').disabled = tool('redo').disabled = true;
  $('#publish').disabled = false;
  if (!titleText()) title.focus();
  else editor.moveCursorToEnd();

  function showBlank() {
    const only = text.children.length === 1 && text.firstElementChild.matches('p');
    body.classList.toggle('blank', only && !text.textContent.replace(/\u200b/g, '') && !text.querySelector('img'));
  }

  // Squire moves the caret itself, so the browser does not scroll to it.
  function showCaret() {
    if (!isOpen() || !text.contains(document.activeElement)) return;
    const {bottom} = editor.getCursorPosition();
    const limit = $('.editor-panel').getBoundingClientRect().top - 12;
    if (bottom > limit) scrollBy(0, bottom - limit);
  }

  function selectedBlocks() {
    const blocks = [];
    editor.forEachBlock(block => { blocks.push(block); }, false);
    return blocks;
  }

  function inBlock(selector) {
    const blocks = selectedBlocks();
    return blocks.length > 0 && blocks.every(block => {
      const found = block.closest(selector);
      return !!found && found !== text && text.contains(found);
    });
  }

  function showTools() {
    const active = {
      bold:editor.hasFormat('B'), italic:editor.hasFormat('I'), underline:editor.hasFormat('U'), strike:editor.hasFormat('S'),
      heading:inBlock('h2'), bullets:inBlock('ul'), numbers:inBlock('ol'), quote:inBlock('blockquote'), link:editor.hasFormat('A')
    };
    for (const [name, on] of Object.entries(active)) tool(name).setAttribute('aria-pressed', on);
    tool('heading').disabled = inBlock('li');
  }

  for (const type of ['pathChange', 'select', 'cursor']) editor.addEventListener(type, showTools);
  editor.addEventListener('undoStateChange', ({detail}) => {
    tool('undo').disabled = !detail.canUndo;
    tool('redo').disabled = !detail.canRedo;
  });
  editor.addEventListener('input', () => {
    setError('#text-error', '');
    // Squire also reports its own cleanup after a click, and the photo is still there.
    if (selectedPhoto?.isConnected) placePhotoFrame();
    else hidePhotoFrame();
    showBlank();
    const html = editor.getHTML();
    if (html === lastHtml) return;
    lastHtml = html;
    changed();
    requestAnimationFrame(showCaret);
  });
  let lastHtml = editor.getHTML();
  showTools();
  if (typed) changed();

  function toggleHeading() {
    const [source, target] = inBlock('h2') ? ['h2', 'p'] : ['p', 'h2'];
    editor.modifyBlocks(fragment => {
      fragment.querySelectorAll(source).forEach(block => {
        if (!block.closest('li') && !block.querySelector('img[data-photo]')) renameElement(block, target);
      });
      return fragment;
    });
  }

  const toggle = (tag, add, remove) => () => editor[editor.hasFormat(tag) ? remove : add]();
  const actions = {
    bold:toggle('B', 'bold', 'removeBold'),
    italic:toggle('I', 'italic', 'removeItalic'),
    underline:toggle('U', 'underline', 'removeUnderline'),
    strike:toggle('S', 'strikethrough', 'removeStrikethrough'),
    heading:toggleHeading,
    bullets:() => inBlock('ul') ? editor.removeList() : editor.makeUnorderedList(),
    numbers:() => inBlock('ol') ? editor.removeList() : editor.makeOrderedList(),
    quote:() => inBlock('blockquote') ? editor.removeQuote() : editor.increaseQuoteLevel(),
    undo:() => editor.undo(),
    redo:() => editor.redo()
  };

  function togglePanel(panel, open) {
    for (const [item, name] of [[linkPanel, 'link'], [smileyPanel, 'smiley']]) {
      item.hidden = item !== panel || !open;
      tool(name).setAttribute('aria-expanded', !item.hidden);
    }
  }

  // A press on the panel must not take the selection from the text.
  $('.editor-panel').addEventListener('mousedown', event => {
    if (event.target.closest('button')) event.preventDefault();
  });
  $('.tools').addEventListener('click', event => {
    const name = event.target.closest('[data-tool]')?.dataset.tool;
    if (!name) return;
    if (name === 'link') {
      if (linkPanel.hidden) openLink();
      else togglePanel(null);
    } else if (name === 'smiley') {
      togglePanel(smileyPanel, smileyPanel.hidden);
    } else if (name === 'photo') {
      files.click();
    } else {
      actions[name]();
      editor.focus();
      showTools();
    }
  });
  $('.editor-panel').addEventListener('keydown', event => {
    if (event.key !== 'Escape' || linkPanel.hidden && smileyPanel.hidden) return;
    togglePanel(null);
    editor.focus();
  });

  function openLink() {
    linkRange = editor.getSelection().cloneRange();
    const node = linkRange.startContainer;
    const link = (node.nodeType === Node.TEXT_NODE ? node.parentElement : node).closest('a');
    if (link && text.contains(link)) linkRange.selectNodeContents(link);
    linkPanel.querySelector('.field-error').textContent = '';
    linkPanel.querySelector('input').value = link?.getAttribute('href') || '';
    $('#unlink').hidden = !link;
    togglePanel(linkPanel, true);
    linkPanel.querySelector('input').focus();
  }

  linkPanel.onsubmit = event => {
    event.preventDefault();
    const url = normalizeLink(linkPanel.querySelector('input').value);
    if (!url) {
      linkPanel.querySelector('.field-error').textContent = 'Введите адрес сайта или почты.';
      linkPanel.querySelector('input').focus();
      return;
    }
    togglePanel(null);
    editor.setSelection(linkRange);
    editor.makeLink(url);
    // The next typed letter must not replace the link.
    const range = editor.getSelection();
    range.collapse(false);
    editor.setSelection(range);
    editor.focus();
  };
  $('#unlink').onclick = () => {
    togglePanel(null);
    editor.setSelection(linkRange);
    editor.removeLink();
    editor.focus();
  };
  smileyPanel.addEventListener('click', event => {
    const name = event.target.closest('[data-smiley]')?.dataset.smiley;
    if (!name) return;
    editor.saveUndoState();
    editor.insertImage(smiliesPath + name + '.gif', {alt:smilies[name]});
    editor.focus();
  });

  async function insertPhotos(selected) {
    const wrong = [];
    const extra = [];
    setError('#photo-error', '');
    for (const file of selected) {
      if (!photoTypes.includes(file.type)) {
        wrong.push(file.name);
        continue;
      }
      if (photoCount() >= photoLimit) {
        extra.push(file.name);
        continue;
      }
      let blob;
      try {
        blob = await shrinkPhoto(file);
      } catch {
        wrong.push(file.name);
        continue;
      }
      if (!isOpen()) return;
      const {id, url} = photos.get(addPhoto(blob));
      const line = document.createElement('p');
      const img = document.createElement('img');
      img.src = url;
      img.alt = 'Фото';
      img.dataset.photo = id;
      line.append(img);
      editor.saveUndoState();
      editor.insertElement(line);
    }
    if (!isOpen()) return;
    setError('#photo-error', [
      wrong.length ? `Не удалось добавить: ${wrong.join(', ')}. Нужны фото JPEG, PNG или WebP.` : '',
      extra.length ? `В теме может быть до ${photoLimit} фото. Не добавлены: ${extra.join(', ')}.` : ''
    ].filter(Boolean).join(' '));
  }

  files.onchange = () => {
    insertPhotos([...files.files]);
    files.value = '';
  };
  // Excel and Word also put a picture of the text on the clipboard. The text is more important.
  text.addEventListener('paste', event => {
    const pasted = [...event.clipboardData.files].filter(file => file.type.startsWith('image/'));
    if (!pasted.length) return;
    const html = new DOMParser().parseFromString(event.clipboardData.getData('text/html'), 'text/html');
    if (html.body.textContent.trim()) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    insertPhotos(pasted);
  }, true);

  const hasFiles = event => event.dataTransfer?.types.includes('Files');
  root.addEventListener('dragover', event => {
    if (!hasFiles(event)) return;
    event.preventDefault();
    body.classList.add('dropping');
  });
  root.addEventListener('dragleave', event => {
    if (!root.contains(event.relatedTarget)) body.classList.remove('dropping');
  });
  root.addEventListener('drop', event => {
    body.classList.remove('dropping');
    if (!hasFiles(event)) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    const point = document.caretPositionFromPoint?.(event.clientX, event.clientY);
    const range = point ? document.createRange() : document.caretRangeFromPoint?.(event.clientX, event.clientY);
    if (point) range.setStart(point.offsetNode, point.offset);
    if (range && range.startContainer !== text && text.contains(range.startContainer)) editor.setSelection(range);
    insertPhotos([...event.dataTransfer.files]);
  }, true);

  function hidePhotoFrame() {
    selectedPhoto = null;
    frame.hidden = true;
  }

  function removePhoto() {
    const block = selectedPhoto.closest('p') || selectedPhoto;
    const next = block.nextElementSibling || block.previousElementSibling;
    editor.saveUndoState();
    if (block.querySelectorAll('img').length > 1 || block.textContent.trim()) selectedPhoto.remove();
    else block.remove();
    if (!text.children.length) text.append(editor.createDefaultBlock());
    const range = document.createRange();
    range.setStart(next?.isConnected ? next : text.firstElementChild, 0);
    editor.setSelection(range);
    hidePhotoFrame();
    editor.focus();
  }

  text.addEventListener('click', event => {
    if (event.target.closest('a')) event.preventDefault();
    if (!event.target.matches('img[data-photo]')) return hidePhotoFrame();
    selectedPhoto = event.target;
    const range = document.createRange();
    range.selectNode(selectedPhoto);
    editor.setSelection(range);
    placePhotoFrame();
    frame.hidden = false;
  });

  function placePhotoFrame() {
    if (!selectedPhoto) return;
    const box = selectedPhoto.getBoundingClientRect();
    const base = body.getBoundingClientRect();
    frame.style.left = box.left - base.left + 'px';
    frame.style.top = box.top - base.top + 'px';
    frame.style.width = box.width + 'px';
    frame.style.height = box.height + 'px';
  }

  text.addEventListener('keydown', event => {
    if (!selectedPhoto) return;
    if (event.key === 'Backspace' || event.key === 'Delete') {
      event.preventDefault();
      event.stopImmediatePropagation();
      removePhoto();
    } else {
      hidePhotoFrame();
    }
  }, true);
  frame.querySelector('button').onclick = removePhoto;
  // The empty space below the text belongs to the text too.
  body.addEventListener('click', event => {
    if (event.target === body) editor.moveCursorToEnd();
  });

  addEventListener('resize', placePhotoFrame, {signal});
  addEventListener('pagehide', () => { if (dirty) saveDraft(); }, {signal});
  document.addEventListener('visibilitychange', () => { if (document.hidden && dirty) saveDraft(); }, {signal});
  liftPanel($('.editor-panel'), signal);

  $('#drop-draft').onclick = () => {
    show('Удалить черновик?', `<p>Заголовок, текст и фото пропадут.</p>
      <div class="editor-actions"><button type="button" id="keep-draft">Оставить</button><button type="button" class="primary" id="confirm-drop">Удалить</button></div>`);
    $('#keep-draft').onclick = () => dialog.close();
    $('#confirm-drop').onclick = () => {
      clearTimeout(timer);
      dirty = false;
      deleteDraft().catch(() => {});
      dialog.close();
      leaveTopicEditor();
    };
  };

  function publishedHtml() {
    const fragment = sanitizeText(editor.getHTML());
    const isGap = node => node && !node.textContent.trim() && !node.querySelector?.('img');
    while (isGap(fragment.firstChild)) fragment.firstChild.remove();
    while (isGap(fragment.lastChild)) fragment.lastChild.remove();
    // The topic is only in memory, so a link must not replace the page.
    fragment.querySelectorAll('a').forEach(link => {
      link.target = '_blank';
      link.rel = 'noopener nofollow';
    });
    const holder = document.createElement('div');
    holder.append(fragment);
    return holder.innerHTML;
  }

  $('#publish').onclick = () => {
    const name = titleText();
    const plain = textFromHtml(editor.getHTML());
    setError('#channel-error', channel === null ? 'Выберите канал для темы.' : '');
    setError('#title-error', !name ? 'Напишите заголовок.' :
      name.length > titleLimit ? `Сократите заголовок до ${titleLimit} знаков.` : '');
    setError('#text-error', plain || photoCount() ? '' : 'Напишите текст или добавьте фото.');
    if (channel === null) return picker.focus();
    if (!name || name.length > titleLimit) return title.focus();
    if (!plain && !photoCount()) return editor.focus();
    const topic = {key:'topic-new-' + ++newTopicCount, mine:true, time:'только что', channel, type:'chat',
      title:name, text:plain || 'Фото', html:publishedHtml(), replies:[], likes:0};
    posts.unshift(topic);
    topics.unshift(topic);
    published = true;
    dirty = false;
    clearTimeout(timer);
    deleteDraft().catch(() => {});
    // The topic takes the place of the editor in the history, so Back does not open an empty editor.
    history.replaceState({key:topic.key}, '', '#' + topic.key);
    select(topic.key);
  };
}

function commentCount(count) {
  const forms = {one:'комментарий', few:'комментария', many:'комментариев'};
  return count + ' ' + forms[new Intl.PluralRules('ru').select(count)];
}

function renderNewTopic(topic) {
  $('#crumbs').innerHTML = `<a href="#forum">${icon('left')}Обсуждения</a><span>/</span>
    <a href="#forum-${topic.channel}">${channelMark(topic.channel)}${channels[topic.channel]}</a>`;
  const meta = message => {
    const name = authorName(message);
    return `<div class="meta"><span class="avatar">${escapeText(initials(name))}</span>
      <strong>${escapeText(name)}</strong><time>${message.time}</time></div>`;
  };
  feed.innerHTML = `<article class="publication">${meta(topic)}
      <h1>${escapeText(topic.title)}</h1>
      <div class="post-body rich">${topic.html}</div>
      <button class="primary" id="compose">${icon('chat')}Комментировать</button>
    </article>
    <div class="comments-head"><h2>${commentCount(topic.replies.length)}</h2></div>
    ${topic.replies.map(reply => `<article>${meta(reply)}<div class="post-body"><p>${escapeText(reply.text)}</p></div></article>`).join('')}`;
  $('#compose').onclick = () => {
    show('Новый комментарий', `<form class="composer">
      <textarea required maxlength="5000" aria-label="Комментарий" placeholder="Напишите комментарий…"></textarea>
      <small>Комментарий виден только вам до обновления страницы.</small>
      <button class="primary">Отправить</button></form>`);
    $('.composer textarea').focus();
    $('.composer').onsubmit = event => {
      event.preventDefault();
      const text = $('.composer textarea').value.trim();
      if (!text) return;
      topic.replies.push({mine:true, text, time:'только что'});
      topic.activity = 'сейчас';
      topics.splice(topics.indexOf(topic), 1);
      topics.unshift(topic);
      dialog.close();
      render();
      feed.lastElementChild.scrollIntoView({block:'nearest'});
    };
  };
}
