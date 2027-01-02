import {addPhotos, countCharacters, deleteDraft, hasFiles, liftAboveKeyboard, newId, pastedPhotos, readDrafts, readPhotos, saveDraft,
  send} from './compose.js';
import {isPhoto, isSmiley, toMarkdown} from './to-markdown.js';

const root = document.querySelector('.topic-editor');
const title = document.getElementById('topic-title');
const titleLeft = document.getElementById('title-left');
const body = root.querySelector('.editor-body');
const text = document.getElementById('topic-text');
const frame = root.querySelector('.photo-frame');
const source = document.getElementById('topic-source');
const panel = root.querySelector('.editor-panel');
const linkPanel = root.querySelector('.link-panel');
const linkInput = linkPanel.querySelector('input');
const smileyPanel = root.querySelector('.field-smilies');
const publish = document.getElementById('publish');
const dropDraft = document.getElementById('drop-draft');
const picker = document.querySelector('.channel-picker');
const pickerButton = picker.querySelector('button');
const pickerList = picker.querySelector('div');
const draftStatus = document.querySelector('.draft-status');

const isMac = /Mac|iPhone|iPad/.test(navigator.platform);
const titleLimit = Number(root.dataset.titleLimit);
const textLimit = Number(root.dataset.textLimit);
const draftKey = `${root.dataset.user}/topic`;
const photoLimit = Number(root.dataset.photoLimit);
const draftDelay = 300;

// The photos of this page by their IDs. A removed photo stays, because the person can undo the change.
const photos = new Map();

// The images of the panel by their names.
const smileys = new Map([...root.querySelectorAll('[data-insert]:has(img)')]
  .map(button => [button.dataset.insert.slice(1, -1), button.firstElementChild]));

const tool = name => root.querySelector(`[data-tool="${name}"]`);

function setError(name, message) {
  document.getElementById(name + '-error').textContent = message;
}

function renameElement(node, tag) {
  const next = document.createElement(tag);
  next.append(...node.childNodes);
  if (tag === 'ol' && node.start > 1) next.start = node.start;
  node.replaceWith(next);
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
  if (bold) wrapContent(node, 'b');
  if (/font-style:\s*italic/i.test(style)) wrapContent(node, 'i');
  if (/text-decoration[^;]*line-through/i.test(style)) wrapContent(node, 's');
  unwrap(node);
}

function cleanImage(img) {
  const photo = photos.get(img.dataset.photo);
  if (photo) {
    for (const {name} of [...img.attributes]) img.removeAttribute(name);
    img.src = photo.url;
    img.alt = 'Фото';
    img.dataset.photo = photo.id;
    return;
  }
  const name = isSmiley(img) ? img.getAttribute('src').split('/').pop().replace('.gif', '') : '';
  if (smileys.has(name)) img.replaceWith(smileys.get(name).cloneNode());
  else img.remove();
}

const blockTags = 'p,h2,ul,ol,blockquote';
const isBlock = node => node.nodeType === Node.ELEMENT_NODE && node.matches(blockTags);

// A line break in HTML is a space, but the editor shows it. Between blocks, a space is nothing.
function cleanSpaces(fragment) {
  const walker = document.createTreeWalker(fragment, NodeFilter.SHOW_TEXT);
  const nodes = [];
  while (walker.nextNode()) nodes.push(walker.currentNode);
  for (const node of nodes) {
    if (/\n/.test(node.data)) node.data = node.data.replace(/[ \t\r]*\n\s*/g, ' ');
    const {previousSibling, nextSibling, parentNode} = node;
    const isBetween = parentNode.nodeName === 'UL' || parentNode.nodeName === 'OL' ||
      [previousSibling, nextSibling].some(next => next && isBlock(next));
    if (isBetween && !node.data.trim()) node.remove();
  }
}

// Only the formats of the toolbar pass. Everything that enters the editor goes through this function.
function sanitizeText(html) {
  const fragment = DOMPurify.sanitize(html, {
    ALLOWED_TAGS: ['b', 'strong', 'i', 'em', 's', 'strike', 'del', 'span', 'a', 'img', 'br', 'p', 'div', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6',
      'ul', 'ol', 'li', 'blockquote', 'table', 'thead', 'tbody', 'tfoot', 'tr', 'td', 'th'],
    ALLOWED_ATTR: ['href', 'src', 'style', 'start', 'data-photo'],
    // DOMPurify checks each other attribute as an address.
    ADD_URI_SAFE_ATTR: ['data-photo', 'start'],
    ALLOWED_URI_REGEXP: /^(?:https?:|mailto:|blob:|\/static\/img\/smilies\/)/i,
    ALLOW_DATA_ATTR: false,
    ALLOW_ARIA_ATTR: false,
    FORBID_CONTENTS: ['script', 'style', 'title', 'template', 'noscript', 'svg', 'math', 'iframe', 'audio', 'video'],
    RETURN_DOM_FRAGMENT: true
  });
  const each = (selector, action) => fragment.querySelectorAll(selector).forEach(action);
  each('span,b,strong', applyInlineStyle);
  each('[style]', node => node.removeAttribute('style'));
  each('img', cleanImage);
  each('a', link => { if (!/^(https?|mailto):/i.test(link.getAttribute('href') || '')) unwrap(link); });
  each('strong', node => renameElement(node, 'b'));
  each('em', node => renameElement(node, 'i'));
  each('strike,del', node => renameElement(node, 's'));
  each('h1,h3,h4,h5,h6', node => renameElement(node, 'h2'));
  // A table becomes one line per row.
  each('tr', row => {
    const line = document.createElement('p');
    line.textContent = [...row.children].map(cell => cell.textContent.replace(/\s+/g, ' ').trim()).join(' ');
    row.replaceWith(line);
  });
  each('table,thead,tbody,tfoot', unwrap);
  each('div', node => {
    if (node.querySelector('div,' + blockTags)) unwrap(node);
    else renameElement(node, 'p');
  });
  cleanSpaces(fragment);
  // Between blocks, loose text needs a paragraph of its own.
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

const parse = html => Object.assign(document.createElement('template'), {innerHTML: html}).content;

// The server keeps an empty line as a space, and puts a nested list into its item. Squire has the list beside the item.
function fromServer(html) {
  const content = parse(html);
  content.querySelectorAll('p,li').forEach(block => {
    if (!block.children.length && block.textContent === '\u00a0') block.replaceChildren(document.createElement('br'));
  });
  // A person can write an address of a photo that is not there.
  content.querySelectorAll('img[data-photo]').forEach(img => {
    if (!photos.has(img.dataset.photo)) img.replaceWith(`![](photo:${img.dataset.photo})`);
  });
  for (const item of [...content.querySelectorAll('li')].reverse()) {
    while (item.lastElementChild?.matches('ul,ol') && item.lastElementChild === item.lastChild) item.after(item.lastChild);
    if (!item.childNodes.length) item.remove();
  }
  const holder = document.createElement('div');
  holder.append(content);
  return holder.innerHTML;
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

function leave() {
  let isFromSite = false;
  try {
    isFromSite = new URL(document.referrer).origin === location.origin;
  } catch { /* There is no page before this one. */ }
  if (isFromSite && history.length > 1) history.back();
  else location.assign('/topics/');
}

async function start() {
  let editor = null;
  let mode = 'visual';
  let channel = picker.dataset.selected === '0' ? '' : picker.dataset.selected;
  // The key stays the same only while the topic is the same.
  let sendKey = null;
  let dirty = false;
  let busy = false;
  let timer = 0;
  let saving = Promise.resolve();
  let lastHtml = '';
  let linkRange = null;
  let selectedPhoto = null;
  let adding = Promise.resolve();
  let addingCount = 0;

  if (title.contentEditable !== 'plaintext-only') title.contentEditable = 'true';

  const titleText = () => title.textContent.replace(/\s+/g, ' ').trim();
  const markdown = () => mode === 'source' ? source.value : toMarkdown(parse(editor.getHTML()), smileys);
  const isTextEmpty = () => mode === 'source' ? !source.value.trim()
    : !text.textContent.replace(/[\u200b\ufeff]/g, '').trim() && !text.querySelector('img');
  const isEmpty = () => !titleText() && isTextEmpty();

  // The photos that the text has now, in both modes.
  function usedPhotos() {
    const ids = mode === 'source' ? [...source.value.matchAll(/photo:([0-9a-f]{32})/g)].map(([, id]) => id)
      : [...text.querySelectorAll('img[data-photo]')].map(img => img.dataset.photo);
    return [...new Set(ids)].map(id => photos.get(id)).filter(Boolean);
  }

  function changed() {
    sendKey = null;
    saveSoon();
  }

  function saveSoon() {
    dirty = true;
    dropDraft.hidden = isEmpty();
    draftStatus.textContent = 'Сохраняем…';
    clearTimeout(timer);
    timer = setTimeout(save, draftDelay);
  }

  // The address of a photo is correct only until the page closes.
  function savedHtml() {
    const holder = document.createElement('div');
    holder.append(parse(editor.getHTML()));
    holder.querySelectorAll('img[data-photo]').forEach(img => img.removeAttribute('src'));
    return holder.innerHTML;
  }

  function save() {
    clearTimeout(timer);
    dirty = false;
    const empty = isEmpty();
    const draft = {key: draftKey, channel, title: title.textContent, mode, sendKey,
      ...mode === 'source' ? {source: source.value} : {html: savedHtml()}};
    saving = (empty ? deleteDraft(draftKey) : saveDraft(draft, usedPhotos())).then(
      () => { if (!dirty) draftStatus.textContent = empty ? '' : 'Черновик сохранён'; },
      () => { if (!dirty) draftStatus.textContent = 'Не удалось сохранить черновик'; });
    return saving;
  }

  function showChannel() {
    const option = [...pickerList.children].find(item => item.value === channel);
    if (!option) channel = '';
    for (const item of pickerList.children) item.setAttribute('aria-pressed', item === option);
    if (option) pickerButton.firstElementChild.replaceWith(option.querySelector('.channel-picked').cloneNode(true));
  }

  function toggleChannels(open) {
    pickerList.hidden = !open;
    pickerButton.setAttribute('aria-expanded', open);
  }

  pickerButton.addEventListener('click', () => toggleChannels(pickerList.hidden));
  pickerList.addEventListener('click', event => {
    const option = event.target.closest('button');
    if (!option) return;
    channel = option.value;
    setError('channel', '');
    showChannel();
    toggleChannels(false);
    pickerButton.focus();
    // After a new load of the page, the address is more important than the draft.
    history.replaceState(history.state, '', `${location.pathname}?channel=${channel}`);
    if (editor) changed();
  });
  document.addEventListener('click', event => {
    if (!picker.contains(event.target)) toggleChannels(false);
  });
  picker.addEventListener('focusout', event => {
    if (event.relatedTarget && !picker.contains(event.relatedTarget)) toggleChannels(false);
  });
  picker.addEventListener('keydown', event => {
    if (event.key !== 'Escape' || pickerList.hidden) return;
    toggleChannels(false);
    pickerButton.focus();
  });

  function showTitle() {
    title.classList.toggle('is-blank', !title.textContent);
    const left = titleLimit - countCharacters(titleText());
    titleLeft.hidden = left > 20;
    titleLeft.textContent = left < 0 ? 'Лишних знаков: ' + -left : 'Осталось знаков: ' + left;
    titleLeft.classList.toggle('is-over', left < 0);
  }

  title.addEventListener('input', () => {
    // A browser can leave a line break in an empty field, and it hides the hint.
    if (!title.textContent.trim()) title.replaceChildren();
    setError('title', '');
    showTitle();
    if (editor) changed();
  });
  title.addEventListener('keydown', event => {
    if (event.key !== 'Enter' || event.isComposing) return;
    event.preventDefault();
    focusText();
  });
  title.addEventListener('paste', event => {
    event.preventDefault();
    document.execCommand('insertText', false, event.clipboardData.getData('text/plain').replace(/\s+/g, ' '));
  });
  title.addEventListener('drop', event => event.preventDefault());

  document.getElementById('cancel-topic').addEventListener('click', async () => {
    if (dirty) await save();
    leave();
  });

  if (!window.Squire || !window.DOMPurify) {
    setError('text', 'Не удалось загрузить редактор. Обновите страницу.');
    return;
  }

  let draft = null;
  let draftFailed = false;
  try {
    draft = (await readDrafts(draftKey)).find(({key}) => key === draftKey);
    if (draft) for (const photo of await readPhotos(draft)) photos.set(photo.id, photo);
  } catch {
    draftFailed = true;
  }

  // The browser offers more formats than the editor has. This listener must come before the one of Squire.
  text.addEventListener('beforeinput', event => {
    if (!/^format(?!Bold|Italic|StrikeThrough|Remove)/.test(event.inputType)) return;
    event.preventDefault();
    event.stopImmediatePropagation();
  }, true);
  editor = new Squire(text, {blockTag: 'P', sanitizeToDOMFragment: sanitizeText});
  // The photos always have the full width, so the resize handles are not needed.
  editor._imageResizer.destroy();
  const splitBlock = editor.splitBlock;
  editor.splitBlock = function (isBreak, range) {
    splitBlock.call(editor, isBreak, range);
    if (isBreak) showLastBreak();
    return editor;
  };
  const control = isMac ? 'Meta-' : 'Ctrl-';
  for (const key of ['u', 'd', 'Shift-5', 'Shift-6']) editor.setKeyHandler(control + key, (_, event) => event.preventDefault());
  editor.setKeyHandler(control + 'k', (_, event) => {
    event.preventDefault();
    openLink();
  });
  for (const [name, key] of Object.entries({bold: 'B', italic: 'I', link: 'K', undo: 'Z', redo: isMac ? '⇧Z' : 'Shift+Z'})) {
    tool(name).title += ` · ${isMac ? '⌘' : 'Ctrl+'}${key}`;
  }

  // A browser does not show a line break at the end of a block, so it needs one more.
  function showLastBreak() {
    const {startContainer, startOffset} = editor.getSelection();
    const added = startContainer.childNodes[startOffset - 1];
    const block = added?.parentElement.closest('p,h2,li');
    if (added?.nodeName !== 'BR' || !block || !text.contains(block)) return;
    const rest = document.createRange();
    rest.setStartAfter(added);
    rest.setEnd(block, block.childNodes.length);
    if (!rest.toString() && !rest.cloneContents().querySelector('img,br')) added.after(document.createElement('br'));
  }

  function focusText() {
    if (mode === 'source') source.focus();
    else editor?.focus();
  }

  function showBlank() {
    const only = text.children.length === 1 && text.firstElementChild.matches('p');
    body.classList.toggle('is-blank', only && !text.textContent.replace(/\u200b/g, '') && !text.querySelector('img'));
  }

  // Squire moves the caret itself, so the browser does not scroll to it.
  function showCaret() {
    if (!text.contains(document.activeElement)) return;
    const {bottom} = editor.getCursorPosition();
    const limit = panel.getBoundingClientRect().top - 12;
    if (bottom > limit) scrollBy(0, bottom - limit);
  }

  function inBlock(selector) {
    const blocks = [];
    editor.forEachBlock(block => { blocks.push(block); }, false);
    return blocks.length > 0 && blocks.every(block => {
      const found = block.closest(selector);
      return !!found && found !== text && text.contains(found);
    });
  }

  let canUndo = false;
  let canRedo = false;

  function showTools() {
    const isVisual = mode === 'visual';
    const active = {
      bold: editor.hasFormat('B'), italic: editor.hasFormat('I'), strike: editor.hasFormat('S'), heading: inBlock('h2'),
      bullets: inBlock('ul'), numbers: inBlock('ol'), quote: inBlock('blockquote'), link: editor.hasFormat('A')
    };
    for (const [name, on] of Object.entries(active)) {
      tool(name).disabled = !isVisual;
      tool(name).setAttribute('aria-pressed', isVisual && on);
    }
    if (inBlock('li')) tool('heading').disabled = true;
    tool('undo').disabled = !isVisual || !canUndo;
    tool('redo').disabled = !isVisual || !canRedo;
    tool('photo').disabled = false;
    tool('smiley').disabled = false;
    tool('source').disabled = false;
    tool('source').setAttribute('aria-pressed', !isVisual);
  }

  function showMode() {
    body.hidden = mode === 'source';
    hidePhotoFrame();
    source.hidden = mode === 'visual';
    togglePanel(null);
    showBlank();
    showTools();
  }

  for (const type of ['pathChange', 'select', 'cursor']) editor.addEventListener(type, showTools);
  editor.addEventListener('undoStateChange', ({detail}) => {
    ({canUndo, canRedo} = detail);
    showTools();
  });
  editor.addEventListener('input', () => {
    showBlank();
    // Squire also reports its own cleanup after a click, and the photo is still there.
    if (selectedPhoto?.isConnected) placePhotoFrame();
    else hidePhotoFrame();
    const html = editor.getHTML();
    if (html === lastHtml) return;
    lastHtml = html;
    setError('text', '');
    changed();
    requestAnimationFrame(showCaret);
  });
  source.addEventListener('input', () => {
    setError('text', '');
    fitSource();
    changed();
  });

  function fitSource() {
    if (CSS.supports('field-sizing', 'content')) return;
    const top = scrollY;
    source.style.height = 'auto';
    source.style.height = source.scrollHeight + 2 + 'px';
    scrollTo(scrollX, top);
  }

  function setHtml(html) {
    editor.setHTML(html);
    lastHtml = editor.getHTML();
    canUndo = canRedo = false;
  }

  function setBusy(on) {
    busy = on;
    root.inert = picker.inert = on;
  }

  async function toggleSource() {
    setError('text', '');
    if (mode === 'visual') {
      source.value = markdown();
      mode = 'source';
      showMode();
      fitSource();
      source.setSelectionRange(0, 0);
      source.focus({preventScroll: true});
      saveSoon();
      return;
    }
    setBusy(true);
    try {
      const answer = await send(root.dataset.address + '/preview', {text: source.value}, {action: 'показать'});
      setHtml(fromServer(answer.text));
      mode = 'visual';
    } catch (failure) {
      setError('text', failure.message);
      return;
    } finally {
      setBusy(false);
      focusText();
    }
    showMode();
    editor.focus();
    saveSoon();
  }

  function toggleHeading() {
    const [from, to] = inBlock('h2') ? ['h2', 'p'] : ['p', 'h2'];
    editor.modifyBlocks(fragment => {
      fragment.querySelectorAll(from).forEach(block => {
        if (!block.closest('li') && ![...block.querySelectorAll('img')].some(isPhoto)) renameElement(block, to);
      });
      return fragment;
    });
  }

  const toggle = (tag, add, remove) => () => editor[editor.hasFormat(tag) ? remove : add]();
  const actions = {
    bold: toggle('B', 'bold', 'removeBold'),
    italic: toggle('I', 'italic', 'removeItalic'),
    strike: toggle('S', 'strikethrough', 'removeStrikethrough'),
    heading: toggleHeading,
    bullets: () => inBlock('ul') ? editor.removeList() : editor.makeUnorderedList(),
    numbers: () => inBlock('ol') ? editor.removeList() : editor.makeOrderedList(),
    quote: () => inBlock('blockquote') ? editor.removeQuote() : editor.increaseQuoteLevel(),
    undo: () => editor.undo(),
    redo: () => editor.redo()
  };

  function togglePanel(wanted, open) {
    for (const [item, name] of [[linkPanel, 'link'], [smileyPanel, 'smiley']]) {
      item.hidden = item !== wanted || !open;
      tool(name).setAttribute('aria-expanded', !item.hidden);
    }
  }

  // A press on the panel must not take the selection from the text.
  panel.addEventListener('mousedown', event => {
    if (event.target.closest('button')) event.preventDefault();
  });
  panel.querySelector('.tools').addEventListener('click', event => {
    const name = event.target.closest('[data-tool]')?.dataset.tool;
    if (name === 'link') {
      if (linkPanel.hidden) openLink();
      else togglePanel(null);
    } else if (name === 'smiley') {
      togglePanel(smileyPanel, smileyPanel.hidden);
    } else if (name === 'photo') {
      files.click();
    } else if (name === 'source') {
      toggleSource();
    } else if (name) {
      actions[name]();
      editor.focus();
      showTools();
    }
  });
  panel.addEventListener('keydown', event => {
    if (event.key !== 'Escape' || linkPanel.hidden && smileyPanel.hidden) return;
    togglePanel(null);
    focusText();
  });

  function openLink() {
    linkRange = editor.getSelection().cloneRange();
    const node = linkRange.startContainer;
    const link = (node.nodeType === Node.TEXT_NODE ? node.parentElement : node).closest('a');
    if (link && text.contains(link)) linkRange.selectNodeContents(link);
    linkPanel.querySelector('.field-error').textContent = '';
    linkInput.value = link?.getAttribute('href') || '';
    document.getElementById('unlink').hidden = !link;
    togglePanel(linkPanel, true);
    linkInput.focus();
  }

  linkPanel.addEventListener('submit', event => {
    event.preventDefault();
    const url = normalizeLink(linkInput.value);
    if (!url) {
      linkPanel.querySelector('.field-error').textContent = 'Введите адрес сайта или почты.';
      linkInput.focus();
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
  });
  document.getElementById('unlink').addEventListener('click', () => {
    togglePanel(null);
    editor.setSelection(linkRange);
    editor.removeLink();
    editor.focus();
  });

  function insertSource(value) {
    source.focus();
    // The command is old, but only it lets the person undo the change.
    if (document.execCommand('insertText', false, value)) return;
    source.setRangeText(value, source.selectionStart, source.selectionEnd, 'end');
    changed();
  }

  smileyPanel.addEventListener('click', event => {
    const button = event.target.closest('[data-insert]');
    if (!button) return;
    const image = button.querySelector('img');
    if (mode === 'source') {
      insertSource(button.dataset.insert);
    } else if (image) {
      editor.saveUndoState();
      editor.insertElement(image.cloneNode());
      editor.focus();
    } else {
      editor.insertPlainText(button.dataset.insert);
      editor.focus();
    }
  });

  function insertPhoto(photo) {
    photos.set(photo.id, photo);
    if (mode === 'source') {
      insertSource(`![](photo:${photo.id})\n\n`);
      return;
    }
    const line = document.createElement('p');
    const img = document.createElement('img');
    img.src = photo.url;
    img.alt = 'Фото';
    img.dataset.photo = photo.id;
    line.append(img);
    editor.saveUndoState();
    editor.insertElement(line);
  }

  function addFiles(selected) {
    setError('text', '');
    addingCount++;
    publish.disabled = true;
    tool('source').disabled = true;
    adding = adding.then(async () => {
      const message = await addPhotos(selected, {limit: photoLimit, place: 'теме', count: () => usedPhotos().length, add: insertPhoto});
      addingCount--;
      if (addingCount === 0) {
        publish.disabled = false;
        showTools();
      }
      setError('text', message);
    });
  }

  const files = panel.querySelector('[type=file]');
  files.addEventListener('change', () => {
    addFiles([...files.files]);
    files.value = '';
  });
  for (const field of [text, source]) {
    field.addEventListener('paste', event => {
      const pasted = pastedPhotos(event.clipboardData);
      if (!pasted.length) return;
      event.preventDefault();
      event.stopImmediatePropagation();
      addFiles(pasted);
    }, true);
  }
  root.addEventListener('dragover', event => {
    if (!hasFiles(event)) return;
    event.preventDefault();
    body.classList.add('is-target');
  });
  root.addEventListener('dragleave', event => {
    if (!root.contains(event.relatedTarget)) body.classList.remove('is-target');
  });
  root.addEventListener('drop', event => {
    body.classList.remove('is-target');
    if (!hasFiles(event)) return;
    event.preventDefault();
    event.stopImmediatePropagation();
    const point = document.caretPositionFromPoint?.(event.clientX, event.clientY);
    const range = point ? document.createRange() : document.caretRangeFromPoint?.(event.clientX, event.clientY);
    if (point) range.setStart(point.offsetNode, point.offset);
    if (range && range.startContainer !== text && text.contains(range.startContainer)) editor.setSelection(range);
    addFiles([...event.dataTransfer.files]);
  }, true);

  function hidePhotoFrame() {
    selectedPhoto = null;
    frame.hidden = true;
  }

  function placePhotoFrame() {
    if (!selectedPhoto) return;
    const box = selectedPhoto.getBoundingClientRect();
    const base = body.getBoundingClientRect();
    frame.style.left = box.left - base.left + 'px';
    frame.style.top = box.top - base.top + 'px';
    frame.style.width = box.width + 'px';
    frame.style.height = box.height + 'px';
  }

  function removePhoto() {
    const block = selectedPhoto.closest('p,li') || selectedPhoto;
    const next = block.nextElementSibling || block.previousElementSibling;
    editor.saveUndoState();
    if (block.matches('li') || block.querySelectorAll('img').length > 1 || block.textContent.trim()) selectedPhoto.remove();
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
    if (!isPhoto(event.target)) {
      hidePhotoFrame();
      return;
    }
    selectedPhoto = event.target;
    const range = document.createRange();
    range.selectNode(selectedPhoto);
    editor.setSelection(range);
    placePhotoFrame();
    frame.hidden = false;
  });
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
  frame.querySelector('button').addEventListener('click', removePhoto);
  addEventListener('resize', placePhotoFrame);
  // The empty space below the text belongs to the text too.
  body.addEventListener('click', event => {
    if (event.target !== body) return;
    editor.moveCursorToEnd();
    editor.focus();
  });

  addEventListener('pagehide', () => { if (dirty) save(); });
  document.addEventListener('visibilitychange', () => { if (document.hidden && dirty) save(); });
  liftAboveKeyboard(panel);

  const dropDialog = document.getElementById('drop-dialog');
  dropDraft.addEventListener('click', () => {
    dropDialog.returnValue = '';
    dropDialog.showModal();
  });
  dropDialog.addEventListener('close', async () => {
    if (dropDialog.returnValue !== 'drop') return;
    clearTimeout(timer);
    await saving;
    dirty = false;
    await deleteDraft(draftKey).catch(() => {});
    leave();
  });

  function findError(name, content) {
    if (!channel) return ['channel', 'Выберите канал для темы.', pickerButton];
    if (!name) return ['title', 'Напишите заголовок.', title];
    if (countCharacters(name) > titleLimit) return ['title', `Сократите заголовок до ${titleLimit} знаков.`, title];
    if (isTextEmpty()) return ['text', 'Напишите текст темы или добавьте фото.'];
    const extra = countCharacters(content.trim()) - textLimit;
    if (extra > 0) return ['text', `Текст слишком длинный. Лишних знаков: ${extra}.`];
    const extraPhotos = usedPhotos().length - photoLimit;
    if (extraPhotos > 0) return ['text', `В теме может быть до ${photoLimit} фото. Лишних фото: ${extraPhotos}.`];
    return null;
  }

  async function publishTopic() {
    if (busy || addingCount > 0) return;
    const name = titleText();
    const content = markdown();
    for (const field of ['channel', 'title', 'text']) setError(field, '');
    const error = findError(name, content);
    if (error) {
      const [field, message, target] = error;
      setError(field, message);
      if (target) target.focus();
      else focusText();
      return;
    }
    setBusy(true);
    publish.textContent = 'Публикуем…';
    sendKey ??= newId();
    // If the page closes before the answer, the saved key prevents a second copy.
    await save();
    const sentAt = Date.now();
    let answer;
    try {
      answer = await send(root.dataset.address, {key: sendKey, user: root.dataset.user, channel, title: name, text: content}, {photos: usedPhotos()});
    } catch (failure) {
      setBusy(false);
      publish.textContent = 'Опубликовать';
      setError('text', failure.message);
      publish.focus();
      return;
    }
    dirty = false;
    await deleteDraft(draftKey, sentAt).catch(() => {});
    // The topic takes the place of the editor in the history, so Back does not open an empty editor.
    location.replace(answer.address);
  }

  publish.addEventListener('click', publishTopic);
  root.addEventListener('keydown', event => {
    if (event.key !== 'Enter' || !(event.ctrlKey || event.metaKey) || event.isComposing) return;
    event.preventDefault();
    event.stopPropagation();
    publishTopic();
  }, true);

  // A title typed while the draft was loading is newer.
  const typed = !!title.textContent;
  if (draft) {
    if (!typed) title.textContent = draft.title;
    channel ||= draft.channel;
    mode = draft.mode;
    sendKey = draft.sendKey;
    if (mode === 'source') source.value = draft.source;
    else setHtml(draft.html);
    draftStatus.textContent = 'Черновик сохранён';
    dropDraft.hidden = false;
    if (photos.size < (draft.photos || []).length) setError('text', 'Часть фото из черновика не сохранилась. Добавьте их снова.');
  } else if (draftFailed) {
    draftStatus.textContent = 'Не удалось сохранить черновик';
  }
  lastHtml = editor.getHTML();
  showChannel();
  if (draft && draft.channel !== channel) sendKey = null;
  showTitle();
  showMode();
  if (mode === 'source') fitSource();
  publish.disabled = false;
  if (typed) changed();
  if (!titleText()) {
    title.focus();
  } else {
    if (mode === 'visual') editor.moveCursorToEnd();
    focusText();
  }
}

start();
