const commentLimit = 5000;
const day = 24 * 60 * 60000;
const emoji = ['😀','😄','😂','🤣','😊','😉','😍','😎','🤔','😅','😢','😭','😡','😱','🤯','🥳','🤗','🙄','😴','👍','👎','👏','🙏','💪',
  '👌','🤝','👋','❤️','🔥','🎉','⭐','✅','⛺','🏔️','🚴','🥾','🛶','⛷️','🧗','☀️','🌧️'];

// Only the punctuation that can end a sentence is cut off, so an address with brackets stays whole.
function trimAddress(address) {
  for (;;) {
    const unpaired = address.endsWith(')') && address.split(')').length > address.split('(').length;
    if (!unpaired && !/[.,;:!?'…]$/.test(address)) return address;
    address = address.slice(0, -1);
  }
}

function appendSmilies(node, text) {
  // The split puts the names of the smileys at the odd places.
  text.split(smileyPattern).forEach((part, i) => {
    if (i % 2 === 0) {
      node.append(part);
      return;
    }
    const img = document.createElement('img');
    img.src = smiliesPath + part + '.gif';
    img.alt = smilies[part];
    node.append(img);
  });
}

function appendCommentText(node, text) {
  let end = 0;
  for (const match of text.matchAll(/https?:\/\/[^\s<>"«»]+/gi)) {
    const address = trimAddress(match[0]);
    if (!URL.canParse(address)) continue;
    const link = document.createElement('a');
    link.href = link.textContent = address;
    link.target = '_blank';
    link.rel = 'noopener nofollow';
    appendSmilies(node, text.slice(end, match.index));
    node.append(link);
    end = match.index + address.length;
  }
  appendSmilies(node, text.slice(end));
}

const photoKey = id => 'photo:' + id;
const readPhoto = id => draftStore('readonly', store => store.get(photoKey(id)));

function savePhotos(photos) {
  return draftStore('readwrite', store =>
    photos.map(({id, blob}) => store.put({id, blob, saved:Date.now()}, photoKey(id))).at(-1));
}

function commentPhotos(photos) {
  const box = document.createElement('div');
  box.className = 'comment-photos';
  const tallest = photos.length > 1 ? 160 : 400;
  photos.forEach(async ({id, width, height}, i) => {
    const img = document.createElement('img');
    img.alt = 'Фото ' + (i + 1);
    const zoom = button('', () => show('Фото', img.outerHTML));
    zoom.className = 'zoom';
    zoom.setAttribute('aria-label', 'Увеличить фото ' + (i + 1));
    // The place for the photo is ready before the photo, so the page does not jump.
    zoom.style.width = Math.min(width, tallest * width / height) + 'px';
    zoom.style.aspectRatio = width / height;
    box.append(zoom);
    const photo = await readPhoto(id).catch(() => null);
    if (photo) {
      img.src = URL.createObjectURL(photo.blob);
      zoom.append(img);
    } else {
      const lost = document.createElement('small');
      lost.textContent = 'Фото не сохранилось';
      zoom.replaceWith(lost);
    }
  });
  return box;
}

document.addEventListener('DOMContentLoaded', () => {
  const thread = $('.thread');
  const {page, last, count} = thread.dataset;
  const total = Number(count);
  const started = Number(sessionStorage.getItem('club:1294:start')) || Date.now();
  sessionStorage.setItem('club:1294:start', started);
  const lastTime = started - 5 * 60000;
  const comments = readComments();

  function stamp(timestamp) {
    const date = new Date(timestamp);
    const time = date.toLocaleTimeString('ru-RU', {hour:'2-digit', minute:'2-digit'});
    if (date.toDateString() === new Date().toDateString()) return 'Сегодня, ' + time;
    if (date.toDateString() === offset(-1).toDateString()) return 'Вчера, ' + time;
    return dayMonth(date) + ', ' + time;
  }
  // The demo timeline leaves the original forum timestamps untouched.
  thread.querySelectorAll('time[data-position]').forEach(time => {
    const remaining = total - Number(time.dataset.position);
    const minutes = 15 * remaining + (remaining * 7) % 13;
    time.textContent = stamp(lastTime - minutes * 60000);
  });

  const readKey = 'club:1294:read';
  const readIds = new Set(readSession(readKey) || []);
  const unreadReplies = () => sampleReplies.filter(reply => reply.fresh && !readIds.has(reply.id));

  const nameOf = article => article.querySelector('.meta strong').textContent;

  function createArticle(comment) {
    const {id, to, text, sent} = comment;
    const author = authorName(comment);
    const article = document.createElement('article');
    article.id = id;
    article.toggleAttribute('data-mine', !!comment.mine);
    article.classList.toggle('fresh', !!comment.fresh);
    article.classList.toggle('new', unreadReplies().some(reply => reply.id === id));
    article.innerHTML = `
      <div class="meta">
        <span class="avatar">${escapeText(initials(author))}</span>
        <strong>${escapeText(author)}</strong>
        ${article.matches('.new') ? '<span class="new-dot" role="img" aria-label="Новый"></span>' : ''}
        <a class="post-date" href="?page=${comment.page}#${id}" title="Ссылка на сообщение"><time>${stamp(sent)}</time></a>
      </div>
      <div class="post-body"><div class="comment-text"></div></div>
      <button class="respond">Ответить</button>`;
    const body = article.querySelector('.comment-text');
    const target = to && document.getElementById(to);
    if (target) {
      const link = document.createElement('a');
      link.className = 'reply-to';
      link.href = '#' + to;
      link.textContent = nameOf(target);
      body.append(link, text ? ', ' : '');
    }
    appendCommentText(body, text);
    if (comment.photos?.length) body.after(commentPhotos(comment.photos));
    return article;
  }

  function groupOf(parent) {
    const article = document.getElementById(parent);
    if (!article) return null;
    if (article.nextElementSibling?.matches('.replies')) return article.nextElementSibling;
    const group = document.createElement('div');
    group.className = 'replies';
    group.dataset.parent = parent;
    group.setAttribute('role', 'group');
    group.setAttribute('aria-label', 'Ответы на комментарий ' + nameOf(article));
    article.after(group);
    return group;
  }

  function addComment(comment) {
    if (comment.page !== Number(page)) return;
    const article = createArticle(comment);
    if (!comment.parent) {
      $('.thread-foot').before(article);
      return;
    }
    const group = groupOf(comment.parent);
    const field = group?.querySelector('.comment-field');
    if (field) field.before(article);
    else group?.append(article);
  }

  const details = $('.thread-details');
  const people = details.querySelectorAll('div').length;

  function participantRow(author, messages, tone = '') {
    const row = document.createElement('div');
    row.dataset.local = '';
    row.innerHTML = `<span class="avatar ${tone}">${escapeText(initials(author))}</span>
      ${escapeText(author)} <small title="Сообщения">${messages}</small>`;
    return row;
  }

  function updateParticipants() {
    details.querySelectorAll('[data-local]').forEach(row => row.remove());
    const authors = Object.groupBy(sampleReplies, reply => reply.author);
    for (const [i, [author, {length}]] of Object.entries(authors).entries()) {
      const next = [...details.querySelectorAll('div')].find(row => Number(row.querySelector('small').textContent) < length);
      (next || $('#all-authors')).before(participantRow(author, length, 'tone' + i % 4));
    }
    if (comments.length) details.querySelector('h2').after(participantRow(authorName({mine:true}), comments.length));
    details.querySelector('h2 small').textContent = details.querySelectorAll('div').length;
  }

  function updateSummary() {
    updateParticipants();
    const n = total + sampleReplies.length + comments.length;
    const forms = {one:'комментарий', few:'комментария', many:'комментариев'};
    $('#message-count').textContent = n + ' ' + forms[new Intl.PluralRules('ru').select(n)];
    const latest = comments.findLast(comment => !comment.parent);
    if (latest) $('.to-end').href = '?page=' + last + '#' + latest.id;
  }

  // Each group of replies has one field, and the key of the bottom field is empty.
  const draftPrefix = 'comment:1294:';
  const draftRange = IDBKeyRange.bound(draftPrefix, draftPrefix + '\uffff');
  const fields = new Map();
  let activeField = null;
  // A text typed before the drafts are here would replace the saved draft.
  let draftsLoaded = false;

  const bar = document.createElement('div');
  bar.className = 'comment-bar';
  thread.append(bar);
  const newRow = document.createElement('div');
  newRow.className = 'new-replies';
  const newButton = button('', openNextNew);
  newRow.append(newButton);
  bar.append(newRow);

  function showNewCount() {
    const n = unreadReplies().length;
    const focused = document.activeElement === newButton;
    newRow.hidden = !n;
    newButton.innerHTML = `${n} ${new Intl.PluralRules('ru').select(n) === 'one' ? 'новый' : 'новых'}${icon('down')}`;
    if (!n && focused) bar.querySelector('.field-line').focus({preventScroll:true});
  }

  // The reply that the button opened last. On another page it comes from the address.
  let openedNew = sampleReplies.findIndex(reply => '#' + reply.id === location.hash);

  function openNextNew() {
    const isNext = (reply, i) => openedNew < 0 ? reply.page >= Number(page) : i > openedNew;
    const left = unreadReplies();
    const next = left.find(reply => isNext(reply, sampleReplies.indexOf(reply))) || left[0];
    openedNew = sampleReplies.indexOf(next);
    if (next.page !== Number(page)) {
      location.assign('?page=' + next.page + '#' + next.id);
      return;
    }
    location.hash = next.id;
    document.getElementById(next.id).scrollIntoView();
  }

  function markRead(article) {
    readIds.add(article.id);
    sessionStorage.setItem(readKey, JSON.stringify([...readIds]));
    article.classList.remove('new');
    article.querySelector('.new-dot').remove();
    showNewCount();
  }

  // The page head and the bottom field cover a part of the window, and their height changes.
  function isOnScreen(article) {
    const top = Math.max(0, $('.comments-head').getBoundingClientRect().bottom);
    const bottom = bar.hidden ? innerHeight : Math.min(innerHeight, bar.getBoundingClientRect().top);
    const box = article.getBoundingClientRect();
    const seen = Math.min(box.bottom, bottom) - Math.max(box.top, top);
    return !document.hidden && !dialog.open && seen >= Math.min(box.height, bottom - top) / 2;
  }

  function watchNew() {
    const seenSince = new Map();
    const timer = setInterval(() => {
      const left = thread.querySelectorAll('article.new');
      if (!left.length) clearInterval(timer);
      for (const article of left) {
        if (!isOnScreen(article)) seenSince.delete(article);
        else if (!seenSince.has(article)) seenSince.set(article, performance.now());
        else if (performance.now() - seenSince.get(article) >= 2000) markRead(article);
      }
    }, 200);
    document.addEventListener('visibilitychange', () => seenSince.clear());
  }

  function createField(parent) {
    const label = parent ? 'Ваш ответ' : 'Комментарий';
    const hint = parent ? 'Написать ответ…' : 'Написать комментарий…';
    const root = document.createElement('div');
    root.className = 'comment-field';
    root.innerHTML = `
      <button type="button" class="field-line"><span class="avatar"></span><span class="field-hint"></span></button>
      <form hidden>
        <div class="field-to" hidden>Ответ для <b></b><button type="button" aria-label="Убрать имя" title="Убрать имя">${icon('close')}</button></div>
        <textarea rows="2" maxlength="${commentLimit}" aria-label="${label}" placeholder="${hint}"></textarea>
        <ul class="field-photos" hidden></ul>
        <p class="field-error" role="alert"></p>
        <div class="field-smilies" role="group" aria-label="Смайлики" hidden>
          ${emoji.map(character => `<button type="button" data-insert="${character}">${character}</button>`).join('')}
          ${Object.entries(smilies).map(([name, code]) => `<button type="button" data-insert=":${name}:" title="${code}"><img src="${smiliesPath}${name}.gif" alt="${code}"></button>`).join('')}
        </div>
        <div class="field-tools">
          <button type="button" data-tool="photo" aria-label="Фото" title="Фото">${icon('photo')}</button>
          <button type="button" data-tool="smiley" aria-label="Смайлики" title="Смайлики" aria-expanded="false">${icon('smiley')}</button>
          <button class="primary" title="${modifier}Enter">Отправить</button>
        </div>
        <input type="file" accept="${photoTypes.join()}" multiple hidden>
      </form>`;
    const line = root.querySelector('.field-line');
    const form = root.querySelector('form');
    const text = form.querySelector('textarea');
    const addressee = form.querySelector('.field-to');
    const submit = form.querySelector('.primary');
    const photoList = form.querySelector('.field-photos');
    const smileyPanel = form.querySelector('.field-smilies');
    const smileyTool = form.querySelector('[data-tool=smiley]');
    const files = form.querySelector('input[type=file]');
    const key = draftPrefix + parent;
    // Each photo is {id, width, height, blob, url}.
    let photos = [];
    let adding = Promise.resolve();
    let addingCount = 0;
    let to = null;
    let dirty = false;
    let sending = false;
    let saving = null;

    const isEmpty = () => !text.value.trim() && !photos.length;
    const photoSizes = () => photos.map(({id, width, height}) => ({id, width, height}));

    function setError(message) {
      form.querySelector('.field-error').textContent = message;
    }

    function fitText() {
      if (CSS.supports('field-sizing', 'content')) return;
      const top = scrollY;
      text.style.height = 'auto';
      text.style.height = text.scrollHeight + 'px';
      scrollTo(scrollX, top);
    }

    function refresh() {
      line.querySelector('.avatar').innerHTML = profile ? escapeText(initials(profile.displayName)) : icon('members');
      const preview = line.querySelector('.field-hint');
      if (isEmpty()) {
        preview.textContent = hint;
      } else {
        const mark = document.createElement('b');
        mark.textContent = 'Черновик';
        preview.replaceChildren(mark, smileyCodes(text.value.trim()).slice(0, 200) || 'Фото');
      }
      const target = to && document.getElementById(to);
      addressee.hidden = !target;
      if (target) addressee.querySelector('b').textContent = nameOf(target);
      submit.disabled = sending || addingCount > 0 || isEmpty();
      text.readOnly = sending || !draftsLoaded;
      form.querySelector('[data-tool=photo]').disabled = !draftsLoaded;
      fitText();
    }

    function place() {
      if (!parent) {
        if (!root.isConnected) bar.append(root);
        return;
      }
      if (form.hidden && isEmpty()) {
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
        const draft = isEmpty() ? null : {key, text:text.value, to, photos:photoSizes(), saved:Date.now()};
        try {
          await draftStore('readwrite', store => draft ? store.put(draft, key) : store.delete(key));
        } catch {
          if (draft) setError('Не удалось сохранить черновик. Текст пропадёт, если закрыть страницу.');
        }
      }
      saving = null;
    }

    function changed() {
      dirty = true;
      saving ??= writeDraft();
      refresh();
    }

    function showPhotos() {
      photoList.hidden = !photos.length;
      photoList.replaceChildren(...photos.map((photo, i) => {
        const item = document.createElement('li');
        const img = document.createElement('img');
        img.src = photo.url;
        img.alt = 'Фото ' + (i + 1);
        const remove = button(icon('close'), () => {
          if (sending) return;
          photos = photos.filter(other => other !== photo);
          URL.revokeObjectURL(photo.url);
          setError('');
          showPhotos();
          changed();
          text.focus();
        });
        remove.type = 'button';
        remove.title = 'Удалить фото';
        remove.setAttribute('aria-label', 'Удалить фото ' + (i + 1));
        item.append(img, remove);
        return item;
      }));
    }

    async function addPhotos(selected) {
      const wrong = [];
      const extra = [];
      const unsaved = [];
      setError('');
      for (const file of selected) {
        if (!photoTypes.includes(file.type)) {
          wrong.push(file.name);
          continue;
        }
        if (photos.length >= photoLimit) {
          extra.push(file.name);
          continue;
        }
        let photo;
        try {
          photo = {id:newId(), ...await shrinkPhoto(file)};
        } catch {
          wrong.push(file.name);
          continue;
        }
        try {
          await savePhotos([photo]);
        } catch {
          unsaved.push(file.name);
          continue;
        }
        photos.push({...photo, url:URL.createObjectURL(photo.blob)});
        showPhotos();
        changed();
        // The field leaves the page if the person closes it before the first photo is ready.
        if (!root.isConnected) place();
      }
      setError([
        wrong.length ? `Не удалось добавить: ${wrong.join(', ')}. Нужны фото JPEG, PNG или WebP.` : '',
        extra.length ? `В комментарии может быть до ${photoLimit} фото. Не добавлены: ${extra.join(', ')}.` : '',
        unsaved.length ? `Не хватает места в браузере. Не добавлены: ${unsaved.join(', ')}.` : ''
      ].filter(Boolean).join(' '));
    }

    function toggleSmilies(open) {
      smileyPanel.hidden = !open;
      smileyTool.setAttribute('aria-expanded', open);
    }

    function insertText(value) {
      text.focus();
      if (text.readOnly) return;
      if (text.value.length - (text.selectionEnd - text.selectionStart) + value.length > commentLimit) {
        setError(`В комментарии может быть до ${commentLimit} знаков.`);
        return;
      }
      // The command is old, but only it lets the person undo the change.
      if (document.execCommand('insertText', false, value)) return;
      text.setRangeText(value, text.selectionStart, text.selectionEnd, 'end');
      changed();
    }

    async function restore(draft) {
      const saved = await Promise.all((draft.photos || []).map(async photo =>
        ({...photo, blob:(await readPhoto(photo.id).catch(() => null))?.blob})));
      if (saving || sending || addingCount || !isEmpty()) return;
      photos = saved.filter(photo => photo.blob).map(photo => ({...photo, url:URL.createObjectURL(photo.blob)}));
      if (photos.length < saved.length) setError('Часть фото из черновика не сохранилась. Добавьте их снова.');
      showPhotos();
      text.value = draft.text;
      to ??= document.getElementById(draft.to) ? draft.to : null;
      place();
      refresh();
      if (activeField === field) text.setSelectionRange(text.value.length, text.value.length);
    }

    function expand() {
      activeField = field;
      bar.hidden = !!parent;
      line.hidden = true;
      form.hidden = false;
      place();
      refresh();
      text.focus({preventScroll:true});
      text.setSelectionRange(text.value.length, text.value.length);
      root.scrollIntoView({block:'nearest'});
    }

    function setAddressee(id) {
      if (to === id) return;
      to = id;
      if (isEmpty()) refresh();
      else changed();
    }

    function close(focus = false) {
      const opener = document.getElementById(to || parent)?.querySelector('.respond');
      activeField = null;
      bar.hidden = false;
      form.hidden = true;
      toggleSmilies(false);
      line.hidden = false;
      place();
      refresh();
      if (focus) (root.isConnected ? line : opener)?.focus({preventScroll:true});
    }

    async function send() {
      if (sending || addingCount || isEmpty()) return;
      setError('');
      const comment = {id:'comment-' + newId(), mine:true, text:text.value.trim(), photos:photoSizes(), sent:Date.now(),
        page:parent ? Number(page) : Number(last), ...(parent && {parent}), ...(to && {to})};
      sending = true;
      refresh();
      try {
        // Another tab with the same draft can have deleted the photos.
        if (photos.length) await savePhotos(photos);
        sessionStorage.setItem(commentsKey, JSON.stringify([...comments, comment]));
      } catch {
        sending = false;
        refresh();
        setError('Не хватает места в браузере. Комментарий не отправлен.');
        return;
      }
      comments.push(comment);
      holdComment(comment);
      text.value = '';
      for (const {url} of photos) URL.revokeObjectURL(url);
      photos = [];
      showPhotos();
      to = null;
      changed();
      // The draft must not come back on the page that opens next.
      await saving;
      sending = false;
      if (activeField === field) close();
      else place();
      addComment(comment);
      updateSummary();
      if (parent) {
        document.getElementById(comment.id).querySelector('.respond').focus({preventScroll:true});
      } else if (page === last) {
        location.hash = comment.id;
      } else {
        location.assign('?page=' + last + '#' + comment.id);
      }
    }

    line.onclick = () => openField(field);
    addressee.querySelector('button').onclick = () => {
      setAddressee(null);
      text.focus();
    };
    text.oninput = () => {
      setError('');
      changed();
    };
    form.onsubmit = event => {
      event.preventDefault();
      send();
    };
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
        send();
      }
    });
    // A press on the tools must not take the cursor from the text.
    form.addEventListener('mousedown', event => {
      if (event.target.closest('button')) event.preventDefault();
    });
    form.querySelector('[data-tool=photo]').onclick = () => files.click();
    smileyTool.onclick = () => toggleSmilies(smileyPanel.hidden);
    smileyPanel.onclick = event => {
      const value = event.target.closest('[data-insert]')?.dataset.insert;
      if (value) insertText(value);
    };
    files.onchange = () => {
      const selected = [...files.files];
      files.value = '';
      addingCount++;
      refresh();
      adding = adding.then(() => addPhotos(selected)).finally(() => {
        addingCount--;
        refresh();
      });
    };

    const field = {root, refresh, restore, expand, setAddressee, close};
    refresh();
    place();
    return field;
  }

  function fieldOf(parent) {
    if (!fields.has(parent)) fields.set(parent, createField(parent));
    return fields.get(parent);
  }

  function openField(field, prepare) {
    if (!profile) {
      openAccount(() => openField(field, prepare));
      return;
    }
    if (activeField !== field) activeField?.close();
    prepare?.();
    field.expand();
  }

  thread.addEventListener('click', event => {
    const article = event.target.closest('.respond')?.closest('article');
    if (!article) return;
    const parent = article.closest('.replies')?.dataset.parent;
    const field = fieldOf(parent || article.id);
    openField(field, () => field.setAddressee(parent ? article.id : null));
  });

  // A selection of text can start in the field and end outside it.
  let pressedInside = false;
  document.addEventListener('pointerdown', event => {
    pressedInside = !!activeField?.root.contains(event.target);
  }, true);
  document.addEventListener('click', event => {
    if (!activeField || event.detail && pressedInside) return;
    if (activeField.root.contains(event.target) || event.target.closest('dialog')) return;
    activeField.close();
  }, true);

  document.addEventListener('profile-change', () => {
    if (!profile) activeField?.close();
    const name = authorName({mine:true});
    thread.querySelectorAll('article[data-mine]').forEach(article => {
      article.querySelector('.avatar').textContent = initials(name);
      article.querySelector('.meta strong').textContent = name;
    });
    thread.querySelectorAll('.reply-to').forEach(link => {
      link.textContent = nameOf(document.getElementById(link.hash.slice(1)));
    });
    fields.forEach(field => field.refresh());
    updateSummary();
  });

  addEventListener('pageshow', event => { if (event.persisted) location.reload(); });
  // The keyboard of iOS covers the bottom of the page and does not change its height.
  if (window.visualViewport) {
    const lift = () => {
      const covered = innerHeight - visualViewport.height - visualViewport.offsetTop;
      bar.style.bottom = visualViewport.scale === 1 ? Math.max(0, covered) + 'px' : '';
    };
    visualViewport.addEventListener('resize', lift);
    visualViewport.addEventListener('scroll', lift);
  }

  // The time of a photo in use must stay fresh, because the locks are free while the next page loads.
  function keepPhotos() {
    for (const {id} of comments.flatMap(comment => comment.photos)) {
      draftStore('readwrite', store => {
        const request = store.get(photoKey(id));
        request.onsuccess = () => {
          const photo = request.result;
          if (photo && Date.now() - photo.saved > day / 24) store.put({...photo, saved:Date.now()}, photoKey(id));
        };
        return request;
      }).catch(() => {});
    }
  }

  // The comments of a closed tab are lost, so their photos and the drafts of their groups have no owner.
  async function findUnused() {
    const {held, pending} = await navigator.locks.query();
    const locks = new Set([...held, ...pending].map(lock => lock.name));
    const isOld = ({saved}) => Date.now() - saved > day;
    const drafts = await draftStore('readonly', store => store.getAll(draftRange));
    const lost = drafts.filter(draft => {
      const parent = draft.key.slice(draftPrefix.length);
      return parent.startsWith('comment-') && isOld(draft) && !locks.has(lockName(parent));
    });
    const used = new Set(drafts.filter(draft => !lost.includes(draft)).flatMap(draft => draft.photos || []).map(photo => photo.id));
    const photos = await draftStore('readonly', store => store.getAll(IDBKeyRange.bound(photoKey(''), photoKey('\uffff'))));
    return [...lost.map(draft => draft.key),
      ...photos.filter(photo => isOld(photo) && !used.has(photo.id) && !locks.has(lockName(photo.id))).map(photo => photoKey(photo.id))];
  }

  async function deleteUnused() {
    if (!navigator.locks) return;
    const first = await findUnused();
    if (!first.length) return;
    // A tab that opens its next page has no locks for a moment, so only the second look decides.
    await new Promise(resolve => { setTimeout(resolve, 10000); });
    const second = await findUnused();
    for (const key of first.filter(item => second.includes(item))) await draftStore('readwrite', store => store.delete(key));
  }

  for (const reply of sampleReplies) addComment({...reply, sent:lastTime - reply.minutes * 60000});
  comments.forEach(addComment);
  fieldOf('');
  showNewCount();
  watchNew();
  updateSummary();
  // The comments above the target of the address were not there when the browser scrolled to it.
  if (location.hash && performance.getEntriesByType('navigation')[0]?.type === 'navigate') location.replace(location.href);

  async function loadDrafts() {
    try {
      const drafts = await draftStore('readonly', store => store.getAll(draftRange));
      await Promise.all(drafts.map(draft => {
        const parent = draft.key.slice(draftPrefix.length);
        return (!parent || document.getElementById(parent)) && fieldOf(parent).restore(draft);
      }));
    } catch {
      // Without the database a person can still write, and a failed save shows its own message.
    }
    draftsLoaded = true;
    fields.forEach(field => field.refresh());
  }

  loadDrafts();
  keepPhotos();
  deleteUnused().catch(() => {});
});
