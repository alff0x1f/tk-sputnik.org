document.addEventListener('DOMContentLoaded', () => {
  const thread = $('.thread');
  const {page, last, count} = thread.dataset;
  const total = Number(count);
  const started = Number(sessionStorage.getItem('club:1294:start')) || Date.now();
  sessionStorage.setItem('club:1294:start', started);
  const lastTime = started - 5 * 60000;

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

  function compose(source) {
    const quote = source && {
      author:source.querySelector('.meta strong').textContent,
      text:source.querySelector('.post-body').innerText.trim().slice(0, 320),
      link:'?page=' + page + '#' + source.id
    };
    show(quote ? 'Ответ для ' + quote.author : 'Ответ в тему', `
      <form class="composer">
        ${quote ? '<blockquote>' + escapeText(quote.text) + '</blockquote>' : ''}
        <textarea required maxlength="5000" aria-label="Ваш ответ" placeholder="Напишите ответ…"></textarea>
        <small>Демо. Ответ увидите только вы в этой вкладке.</small>
        <button class="primary">Ответить</button>
      </form>`);
    const field = $('.composer textarea');
    field.focus();
    $('.composer').onsubmit = event => {
      event.preventDefault();
      const text = field.value.trim();
      if (!text) return;
      const reply = {text, quote, author:profile?.displayName || 'Вы', sent:Date.now()};
      demoReplies.push(reply);
      sessionStorage.setItem('club:1294:replies', JSON.stringify(demoReplies));
      dialog.close();
      if (page === last) {
        appendReply(reply, demoReplies.length);
        updateSummary();
      }
      location.assign('?page=' + last + '#reply-' + demoReplies.length);
    };
  }

  function appendReply(reply, index) {
    const article = document.createElement('article');
    article.id = 'reply-' + index;
    const {author, text, quote, sent} = reply;
    article.innerHTML = `
      <div class="meta">
        <span class="avatar">${escapeText(initials(author))}</span>
        <strong>${escapeText(author)}</strong><time>${stamp(sent)}</time>
        <a href="?page=${last}#reply-${index}" title="Ссылка на сообщение">#${total + index}</a>
      </div>
      <div class="post-body"><p>${escapeText(text)}</p></div>
      <button class="respond">Ответить</button>`;
    if (quote) {
      const block = document.createElement('blockquote');
      const link = document.createElement('a');
      link.textContent = quote.author;
      if (/^\?page=\d+#(post|reply)-\d+$/.test(quote.link)) link.href = quote.link;
      block.append(link, document.createElement('br'), quote.text);
      article.querySelector('.post-body').prepend(block);
    }
    $('.thread-foot').before(article);
  }

  function updateParticipants() {
    const details = $('.thread-details');
    const people = [...details.querySelectorAll('div:not([data-local])')];
    details.querySelectorAll('[data-local]').forEach(row => row.remove());
    const counts = new Map();
    for (const reply of demoReplies) {
      counts.set(reply.author, (counts.get(reply.author) || 0) + 1);
    }
    for (const [author, count] of counts) {
      const row = document.createElement('div');
      row.dataset.local = '';
      row.innerHTML = `<span class="avatar">${escapeText(initials(author))}</span>
        ${escapeText(author)} <small>${count}</small>`;
      details.querySelector('h2').after(row);
    }
    details.querySelector('h2 small').textContent = people.length + counts.size;
  }

  function updateSummary() {
    updateParticipants();
    const n = total + demoReplies.length;
    const forms = {one:'сообщение', few:'сообщения', many:'сообщений'};
    $('#message-count').textContent = n + ' ' + forms[new Intl.PluralRules('ru').select(n)];
    $('#recent').textContent = 'Последний ответ · ' + stamp(demoReplies.at(-1)?.sent ?? lastTime);
    if (demoReplies.length && $('.to-end')) {
      $('.to-end').href = '?page=' + last + '#reply-' + demoReplies.length;
    }
  }

  $('#compose').onclick = () => compose();
  thread.addEventListener('click', event => {
    if (event.target.closest('.respond')) compose(event.target.closest('article'));
  });
  if (page === last) {
    demoReplies.forEach((reply, i) => appendReply(reply, i + 1));
    if (location.hash.startsWith('#reply-')) document.getElementById(location.hash.slice(1))?.scrollIntoView();
  }
  updateSummary();
});
