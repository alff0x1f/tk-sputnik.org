const commentLimit = 5000;

// Only the punctuation that can end a sentence is cut off, so an address with brackets stays whole.
function trimAddress(address) {
  for (;;) {
    const unpaired = address.endsWith(')') && address.split(')').length > address.split('(').length;
    if (!unpaired && !/[.,;:!?'…]$/.test(address)) return address;
    address = address.slice(0, -1);
  }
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
    node.append(text.slice(end, match.index), link);
    end = match.index + address.length;
  }
  node.append(text.slice(end));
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

  const nameOf = article => article.querySelector('.meta strong').textContent;

  function createArticle(comment) {
    const {id, to, text, sent} = comment;
    const author = authorName(comment);
    const article = document.createElement('article');
    article.id = id;
    article.toggleAttribute('data-mine', !!comment.mine);
    article.innerHTML = `
      <div class="meta">
        <span class="avatar">${escapeText(initials(author))}</span>
        <strong>${escapeText(author)}</strong>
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

  const bar = document.createElement('div');
  bar.className = 'comment-bar';
  thread.append(bar);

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
        <p class="field-error" role="alert"></p>
        <div class="field-tools"><button class="primary" title="${modifier}Enter">Отправить</button></div>
      </form>`;
    const line = root.querySelector('.field-line');
    const form = root.querySelector('form');
    const text = form.querySelector('textarea');
    const addressee = form.querySelector('.field-to');
    const submit = form.querySelector('.primary');
    const key = draftPrefix + parent;
    let to = null;
    let dirty = false;
    let sending = false;
    let saving = null;

    const isEmpty = () => !text.value.trim();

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
        preview.replaceChildren(mark, text.value.trim().slice(0, 200));
      }
      const target = to && document.getElementById(to);
      addressee.hidden = !target;
      if (target) addressee.querySelector('b').textContent = nameOf(target);
      submit.disabled = sending || isEmpty();
      fitText();
    }

    function place() {
      if (!parent) {
        bar.append(root);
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
        const draft = isEmpty() ? null : {key, text:text.value, to, saved:Date.now()};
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

    function restore(draft) {
      if (saving || sending || !isEmpty()) return;
      text.value = draft.text;
      to ??= document.getElementById(draft.to) ? draft.to : null;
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
      line.hidden = false;
      place();
      refresh();
      if (focus) (root.isConnected ? line : opener)?.focus({preventScroll:true});
    }

    async function send() {
      if (sending || isEmpty()) return;
      setError('');
      const comment = {id:'comment-' + newId(), mine:true, text:text.value.trim(), sent:Date.now(),
        page:parent ? Number(page) : Number(last), ...(parent && {parent}), ...(to && {to})};
      sending = true;
      refresh();
      try {
        sessionStorage.setItem(commentsKey, JSON.stringify([...comments, comment]));
      } catch {
        sending = false;
        refresh();
        setError('Не хватает места в браузере. Комментарий не отправлен.');
        return;
      }
      comments.push(comment);
      text.value = '';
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
        close(true);
      } else if (event.key === 'Enter' && (event.ctrlKey || event.metaKey)) {
        event.preventDefault();
        send();
      }
    });
    // A press on the tools must not take the cursor from the text.
    form.querySelector('.field-tools').addEventListener('mousedown', event => {
      if (event.target.closest('button')) event.preventDefault();
    });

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

  for (const reply of sampleReplies) addComment({...reply, sent:lastTime - reply.minutes * 60000});
  comments.forEach(addComment);
  fieldOf('');
  updateSummary();
  // The comments above the target of the address were not there when the browser scrolled to it.
  if (location.hash && performance.getEntriesByType('navigation')[0]?.type === 'navigate') location.replace(location.href);

  draftStore('readonly', store => store.getAll(draftRange)).then(drafts => {
    for (const draft of drafts) {
      const parent = draft.key.slice(draftPrefix.length);
      if (!parent || document.getElementById(parent)) fieldOf(parent).restore(draft);
    }
  }).catch(() => {});
});
