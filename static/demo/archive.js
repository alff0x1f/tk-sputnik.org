// Topics of invented members from the old forum. The newest ones come first.
const oldTopics = [
  {author:'Илья Волков', channel:2, year:2016, time:'14 марта 2016', title:'Конспекты лекций по ориентированию',
   text:'Собрал конспекты за два сезона: азимут, легенда карты, движение без тропы.',
   replies:[['Елена Миронова','Спасибо! По ним удобно готовиться к зачёту.'],['Сергей Новиков','Добавил бы ещё раздел о магнитном склонении.']]},
  {author:'Марина Белова', channel:0, year:2015, time:'2 сентября 2015', title:'Нургуш за три дня: описание маршрута', pinned:true,
   text:'Подробное описание с местами для палаток, водой и временем на каждый переход.',
   replies:[['Павел Котов','Прошли по описанию, всё совпало.'],['Антон Орлов','Ручей у второй стоянки в августе пересыхает.'],['Марина Белова','Дополнила описание, спасибо.']]},
  {author:'Павел Котов', channel:1, year:2014, time:'20 ноября 2014', title:'Продам ботинки, 43 размер', archived:true,
   text:'Носил один сезон. Отдам за полцены.',
   replies:[['Сергей Новиков','Ещё продаёте?'],['Павел Котов','Уже забрали.']]},
  {author:'Ольга Ларина', channel:3, year:2014, time:'5 октября 2014', title:'Кто забыл термос в спортзале?',
   text:'Синий, с вмятиной на крышке. Лежит у вахтёра.', replies:[['Антон Орлов','Мой! Заберу завтра.']]},
  {author:'Сергей Новиков', channel:4, year:2013, time:'18 июня 2013', title:'В субботу на озеро, выезд в 9:00',
   text:'Едем спокойно, 40 км туда и обратно. Встреча у моста.',
   replies:[['Павел Котов','Буду.'],['Елена Миронова','Я тоже, опоздаю на десять минут.'],['Сергей Новиков','Съездили отлично, всем спасибо!']]},
  {author:'Антон Орлов', channel:1, year:2013, time:'3 февраля 2013', title:'Как починить молнию на палатке',
   text:'Бегунок расходится, но сама молния целая. Рассказываю, как поджать его плоскогубцами.',
   replies:[['Ирина Зорина','Помогло, палатка жива.'],['Илья Волков','Главное, не пережать.']]},
  {author:'Елена Миронова', channel:4, year:2012, time:'9 августа 2012', title:'Одолжите велонасос до пятницы', archived:true,
   text:'Мой сломался, а в субботу выезд.', replies:[['Антон Орлов','Возьми мой, я сегодня в клубе.']]},
  {author:'Ирина Зорина', channel:0, year:2012, time:'27 апреля 2012', title:'Ищу попутчиков на майские',
   text:'Куда угодно, лишь бы в горы.', replies:[]},
  {author:'Алексей Климов', channel:3, year:2011, time:'12 декабря 2011', title:'Во сколько завтра собрание?', archived:true,
   text:'Не могу найти объявление.', replies:[['Ольга Ларина','В семь вечера.']]},
  {author:'Андрей Соколов', channel:0, year:2011, time:'30 мая 2011', title:'Сплав по Юрюзани: отчёт и фотографии',
   text:'Четыре дня на воде, два дождя и одна перевёрнутая байдарка. Рассказываю по порядку.',
   replies:[['Марина Белова','Читала как роман.'],['Илья Волков','На третьем снимке я как раз ищу весло.']]},
  {author:'Павел Котов', channel:1, year:2010, time:'16 июля 2010', title:'Куплю рюкзак недорого',
   text:'Нужен рюкзак литров на 80.', replies:[]},
  {author:'Сергей Новиков', channel:4, year:2010, time:'11 апреля 2010', title:'Сегодня кто-нибудь катается?', archived:true,
   text:'Погода хорошая, выхожу через час.', replies:[]},
  {author:'Ольга Ларина', channel:2, year:2009, time:'8 ноября 2009', title:'Занятие в четверг отменяется', archived:true,
   text:'Зал занят. Встречаемся через неделю.', replies:[['Елена Миронова','Поняла.']]},
  {author:'Антон Орлов', channel:3, year:2009, time:'1 марта 2009', title:'Проверка, работает ли форум',
   text:'Раз, два, три.', replies:[]},
  {author:'Андрей Соколов', channel:1, year:2008, time:'22 сентября 2008', title:'Примус или газ: что брать зимой', closed:true,
   text:'Сравнил вес, расход и удобство в мороз до минус 25.',
   replies:[['Илья Волков','Зимой только бензин.'],['Марина Белова','Газ с подогревом баллона тоже работает.'],['Андрей Соколов','Добавил таблицу расхода.']]},
  {author:'Павел Котов', channel:3, year:2008, time:'4 июня 2008', title:'ыфвафыва', deleted:true,
   deletedBy:'Алексей Климов', deletedAt:'28 декабря', text:'тест', replies:[]},
  {author:'Ирина Зорина', channel:3, year:2007, time:'19 мая 2007', title:'Тема создана дважды по ошибке', deleted:true,
   deletedBy:'Алексей Климов', deletedAt:'28 декабря', text:'Смотрите соседнюю тему.', replies:[]}
].map(({year, text, replies, ...topic}, i) => ({...topic, text, type:'chat', likes:0, key:'topic-old-' + i, createdYear:year,
  html:`<p>${text}</p>`, replies:replies.map(([author, reply]) => ({author, text:reply, time:topic.time}))}));

// In the demo, every person who logs in is an admin.
const isAdmin = () => !!profile;
const isLive = topic => !topic.archived && !topic.deleted;
const canComment = topic => isLive(topic) && !topic.closed;
const lastYear = topic => topic.activity ? today.getFullYear() : Number(topic.time.match(/\d{4}$/)?.[0]) || today.getFullYear();
const topicCount = n => n + ' ' + {one:'тема', few:'темы', many:'тем'}[new Intl.PluralRules('ru').select(n)];

const statesKey = 'club:topic-states';
const stateFields = ['pinned', 'closed', 'archived', 'deleted', 'deletedBy', 'deletedAt'];
const stateOf = topic => Object.fromEntries(stateFields.map(field => [field, topic[field]]));
const stateId = topic => topic.key || topic.title;

function loadTopicStates() {
  const saved = readSession(statesKey) || {};
  for (const topic of topics) {
    const state = saved[stateId(topic)];
    if (state) for (const field of stateFields) topic[field] = state[field];
  }
}

function setTopicStates(changes) {
  const saved = readSession(statesKey) || {};
  for (const [topic, state] of changes) {
    Object.assign(topic, state);
    saved[stateId(topic)] = stateOf(topic);
  }
  sessionStorage.setItem(statesKey, JSON.stringify(saved));
  if (dialog.open) dialog.close();
  if (feed) render();
  else showTopicState();
  updateChannelCounts();
}

const notice = document.createElement('div');
notice.className = 'notice';
notice.setAttribute('role', 'status');
document.body.append(notice);
let noticeTimer;
function changeTopics(list, state, message) {
  const before = list.map(topic => [topic, stateOf(topic)]);
  picked?.clear();
  setTopicStates(list.map(topic => [topic, state]));
  clearTimeout(noticeTimer);
  notice.textContent = list.length > 1 ? message + ': ' + topicCount(list.length) : message;
  notice.append(button('Отменить', () => {
    notice.replaceChildren();
    setTopicStates(before);
  }));
  noticeTimer = setTimeout(() => notice.replaceChildren(), 10000);
}
const archiveTopics = list => changeTopics(list, {archived:true, pinned:false}, list.length > 1 ? 'Перенесено в архив' : 'Тема в архиве');
const unarchiveTopics = list => changeTopics(list, {archived:false}, list.length > 1 ? 'Возвращено из архива' : 'Тема возвращена из архива');
const restoreTopics = list => changeTopics(list, {deleted:false}, list.length > 1 ? 'Восстановлено' : 'Тема восстановлена');
const closeTopics = list => changeTopics(list, {closed:true}, list.length > 1 ? 'Закрыты комментарии' : 'Комментарии закрыты');
const openTopic = topic => changeTopics([topic], {closed:false}, 'Комментарии открыты');
const pinTopic = (topic, pinned) => changeTopics([topic], {pinned},
  pinned ? `Тема закреплена в канале «${channels[topic.channel]}»` : 'Тема откреплена');
function deleteTopics(list) {
  show(list.length > 1 ? `Удалить ${topicCount(list.length)}?` : 'Удалить тему?', `
    ${list.length > 1 ? '' : `<p>«${escapeText(list[0].title)}»</p>`}
    <p>Участники и гости больше не увидят ${list.length > 1 ? 'эти темы' : 'эту тему'}. Администратор сможет восстановить ${list.length > 1 ? 'их' : 'её'} из списка удалённых.</p>
    <div class="row"><button class="danger" id="delete-topics">Удалить</button><button id="keep-topics">Отмена</button></div>`);
  $('#keep-topics').onclick = () => dialog.close();
  $('#delete-topics').onclick = () => changeTopics(list,
    {deleted:true, deletedBy:profile.displayName, deletedAt:'сегодня'}, list.length > 1 ? 'Удалено' : 'Тема удалена');
}

function topicActions(topic) {
  if (topic.deleted) return [button(icon('undo') + 'Восстановить', () => restoreTopics([topic]))];
  const remove = button(icon('trash') + 'Удалить', () => deleteTopics([topic]));
  if (topic.archived) return [button(icon('undo') + 'Вернуть из архива', () => unarchiveTopics([topic])), remove];
  const archive = button(icon('archive') + 'В архив', () => archiveTopics([topic]));
  archive.className = 'next-group';
  return [
    button(icon('pin') + (topic.pinned ? 'Открепить' : 'Закрепить в канале'), () => pinTopic(topic, !topic.pinned)),
    topic.closed ? button(icon('unlock') + 'Открыть комментарии', () => openTopic(topic))
      : button(icon('lock') + 'Закрыть комментарии', () => closeTopics([topic])),
    archive, remove
  ];
}

function topicMenu(topic) {
  const menu = document.createElement('details');
  menu.className = 'topic-menu';
  menu.innerHTML = `<summary aria-label="Действия с темой" title="Действия с темой">${icon('dots')}</summary><div></div>`;
  menu.lastElementChild.append(...topicActions(topic));
  return menu;
}
document.addEventListener('click', event => {
  document.querySelectorAll('.topic-menu[open]').forEach(menu => { if (!menu.contains(event.target)) menu.open = false; });
});
document.addEventListener('keydown', event => {
  const menu = event.key === 'Escape' && $('.topic-menu[open]');
  if (!menu) return;
  menu.open = false;
  menu.firstElementChild.focus();
});

function topicNote(topic) {
  const note = document.createElement('p');
  note.className = 'archive-note';
  note.innerHTML = icon(topic.deleted ? 'trash' : 'archive') + `<span>${topic.deleted
    ? 'Тема удалена. Её видят только администраторы.' : 'Тема в архиве. Её можно читать, но новые комментарии закрыты.'}</span>`;
  return note;
}

function closedNote() {
  const note = document.createElement('p');
  note.className = 'closed-note';
  note.innerHTML = icon('lock') + 'Комментарии закрыты';
  return note;
}

// The pin has a meaning only in the list of one channel, where the topic is above the others.
function topicMarks(topic) {
  const mark = (key, label) => `<span class="topic-mark" role="img" aria-label="${label}" title="${label}">${icon(key)}</span>`;
  return (topic.pinned && typeof filter === 'number' ? mark('pin', 'Закреплена') : '') +
    (topic.closed ? mark('lock', 'Комментарии закрыты') : '');
}

function missingPage() {
  const page = document.createElement('div');
  page.className = 'missing';
  page.innerHTML = '<h2>Страница не найдена</h2><p>Возможно, тему удалили или в адресе ошибка.</p>';
  page.append(button('К обсуждениям', () => select('chat')));
  return page;
}

// Adds the state to an open topic. The page of the sample topic comes from the server, so it is not redrawn.
function showTopicState(topic = demoTopic) {
  const thread = $('.thread');
  thread.querySelectorAll('.archive-note,.closed-note,.topic-menu,.missing').forEach(el => el.remove());
  thread.classList.toggle('read-only', !canComment(topic));
  const missing = !!topic.deleted && !isAdmin();
  thread.classList.toggle('gone', missing);
  if (missing) {
    thread.querySelector('header').after(missingPage());
    return;
  }
  const publication = thread.querySelector('.publication');
  if (!isLive(topic)) publication.before(topicNote(topic));
  else if (topic.closed) publication.append(closedNote());
  if (isAdmin()) publication.querySelector('.meta').append(topicMenu(topic));
}

// The set exists only while an admin sorts the topics.
let picked = null;
const pickFilters = {year:'', replies:''};
function stopPicking() {
  picked = null;
  pickFilters.year = pickFilters.replies = '';
}

function topicRow(post) {
  const row = document.createElement(picked ? 'label' : 'div');
  row.className = 'topic';
  const mark = channelMark(post.channel) + channels[post.channel];
  if (picked) {
    const category = document.createElement('span');
    category.className = 'category';
    category.innerHTML = mark;
    row.append(...topicCells(post, category));
    // A button inside the label would not change the checkbox.
    const title = document.createElement('span');
    title.className = 'topic-title';
    title.innerHTML = topicMarks(post) + escapeText(post.title);
    row.querySelector('.topic-title').replaceWith(title);
    const check = document.createElement('input');
    check.type = 'checkbox';
    check.checked = picked.has(post);
    check.setAttribute('aria-label', post.title);
    check.onchange = () => {
      if (check.checked) picked.add(post);
      else picked.delete(post);
      showPicked();
    };
    row.prepend(check);
    return row;
  }
  const category = button(mark, () => select(post.channel));
  category.className = 'category';
  const cells = topicCells(post, category);
  if (post.deleted) {
    cells[1].innerHTML = `<div>Удалено ${escapeText(post.deletedAt)} · ${escapeText(post.deletedBy)}</div>`;
    cells[1].append(...topicActions(post));
    row.append(...cells);
    return row;
  }
  const save = button(icon('bookmark'), () => {
    toggleSaved(post);
    save.setAttribute('aria-pressed', post.saved);
  });
  save.className = 'save-topic';
  save.setAttribute('aria-label', 'Сохранить тему «' + post.title + '»');
  save.setAttribute('aria-pressed', !!post.saved);
  row.append(...cells, save);
  return row;
}

function showPicked() {
  const bar = $('.pick-bar');
  bar.querySelector('span').textContent = picked.size ? 'Выбрано: ' + topicCount(picked.size) : 'Выберите темы';
  bar.querySelectorAll('[data-act]').forEach(act => { act.disabled = !picked.size; });
  const boxes = [...feed.querySelectorAll('.topic input')];
  const all = $('#pick-all');
  all.checked = boxes.length > 0 && boxes.every(box => box.checked);
  all.indeterminate = !all.checked && picked.size > 0;
}

function pickTools(shown) {
  const tools = document.createElement('div');
  tools.className = 'pick-tools';
  tools.innerHTML = `<label><input type="checkbox" id="pick-all">Все в списке · ${shown.length}</label>
    <select data-filter="year" aria-label="Последнее сообщение">
      <option value="">Любой год</option><option value="2010">До 2010 года</option>
      <option value="2013">До 2013 года</option><option value="2016">До 2016 года</option>
    </select>
    <select data-filter="replies" aria-label="Число ответов">
      <option value="">Любое число ответов</option><option value="0">Без ответов</option><option value="1">Не больше одного ответа</option>
    </select>`;
  for (const field of tools.querySelectorAll('select')) {
    field.value = pickFilters[field.dataset.filter];
    field.onchange = () => {
      pickFilters[field.dataset.filter] = field.value;
      render();
      feed.querySelector(`[data-filter=${field.dataset.filter}]`).focus();
    };
  }
  tools.querySelector('#pick-all').onchange = event => {
    for (const post of shown) {
      if (event.target.checked) picked.add(post);
      else picked.delete(post);
    }
    feed.querySelectorAll('.topic input').forEach(box => { box.checked = event.target.checked; });
    showPicked();
  };
  return tools;
}

function pickBar(inArchive) {
  const bar = document.createElement('div');
  bar.className = 'pick-bar';
  const move = inArchive ? button(icon('undo') + 'Вернуть из архива', () => unarchiveTopics([...picked]))
    : button(icon('archive') + 'В архив', () => archiveTopics([...picked]));
  const remove = button(icon('trash') + 'Удалить', () => deleteTopics([...picked]));
  const close = button(icon('lock') + 'Закрыть', () => closeTopics([...picked]));
  close.title = 'Закрыть комментарии';
  move.dataset.act = remove.dataset.act = close.dataset.act = '';
  bar.append(document.createElement('span'), ...(inArchive ? [] : [close]), move, remove, button('Готово', () => {
    stopPicking();
    render();
  }));
  return bar;
}

function topicList(items, empty) {
  let shown = items;
  if (picked) {
    shown = items.filter(post => (!pickFilters.year || lastYear(post) < Number(pickFilters.year)) &&
      (!pickFilters.replies || (post.replyCount ?? post.replies.length) <= Number(pickFilters.replies)));
    // An action must not touch a topic that the admin does not see.
    picked = new Set([...picked].filter(post => shown.includes(post)));
    feed.append(pickTools(shown));
  }
  feed.append(...shown.map(topicRow));
  if (!shown.length) {
    const text = document.createElement('p');
    text.className = 'no-topics';
    text.textContent = query.value ? 'По запросу ничего не найдено.' : picked ? 'Нет тем с такими условиями.' : empty;
    feed.append(text);
  }
}

function endOfList(inArchive = false) {
  if (!picked) return;
  feed.append(pickBar(inArchive));
  showPicked();
}

function pickButton() {
  const start = button(icon('check') + 'Разобрать', () => {
    picked = new Set();
    render();
  });
  start.className = 'start-picking';
  return start;
}

// The channel is missing for the archive of all channels.
function archiveFromKey(key) {
  if (key === 'archive' || key === 'deleted') return {deleted:key === 'deleted'};
  const id = typeof key === 'string' && key.startsWith('archive-') ? Number(key.slice(8)) : NaN;
  return channels[id] ? {channel:id} : undefined;
}

function archiveLinks(channel) {
  const inChannel = topics.filter(post => channel === undefined || post.channel === channel);
  const found = inChannel.filter(post => post.archived && !post.deleted && matchesSearch(post)).length;
  const links = document.createElement('div');
  links.className = 'archive-links';
  if (found) {
    const search = query.value;
    links.append(button(`${icon('archive')}${search.trim() ? 'Найдено в архиве' : 'В архиве'}: ${topicCount(found)}${icon('right')}`, () => {
      select(channel === undefined ? 'archive' : 'archive-' + channel);
      if (!search.trim()) return;
      query.value = search;
      render();
    }));
  }
  const deleted = topics.filter(post => post.deleted).length;
  if (isAdmin() && deleted) links.append(button(`${icon('trash')}Удалённые: ${topicCount(deleted)}`, () => select('deleted')));
  if (links.children.length) feed.append(links);
}

function renderArchive({channel, deleted}) {
  if (deleted && !isAdmin()) {
    feed.append(missingPage());
    return;
  }
  const head = document.createElement('div');
  head.className = 'archive-head';
  head.append(button(icon('left') + (channel === undefined ? sections.chat : channels[channel]), () => select(channel ?? 'chat')));
  const about = document.createElement('p');
  about.textContent = deleted ? 'Эти темы видят только администраторы.'
    : 'Старые темы, которые мы убрали из общего списка. Их можно читать, но комментарии закрыты.';
  head.append(about);
  const items = topics.filter(post => (deleted ? post.deleted : post.archived && !post.deleted) &&
    (channel === undefined || post.channel === channel) && matchesSearch(post));
  if (!deleted && isAdmin() && !picked && items.length) head.append(pickButton());
  feed.append(head);
  topicList(items, deleted ? 'Удалённых тем нет.' : 'В архиве пока пусто.');
  endOfList(true);
}
