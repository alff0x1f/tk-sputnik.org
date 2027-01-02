const $ = selector => document.querySelector(selector);
const paths = {
  home: 'M3 10 12 3l9 7v10H15v-7H9v7H3Z',
  chat: 'M20 11a8.5 8.5 0 0 1-12 8L3 21l1.5-5A8.5 8.5 0 1 1 20 11Z',
  articles: 'M5 3h14v18H5zM9 8h6M9 12h6M9 16h4',
  calendar: 'M5 5h14q2 0 2 2v12q0 2-2 2H5q-2 0-2-2V7q0-2 2-2ZM3 10h18M8 3v4m8-4v4',
  photo: 'M5 3h14q2 0 2 2v14q0 2-2 2H5q-2 0-2-2V5q0-2 2-2ZM3 17l6-6 10 10M14 16l4-4 3 3M15 8a1 1 0 1 0 2 0 1 1 0 1 0-2 0',
  video: 'M5 4h14q3 0 3 3v10q0 3-3 3H5q-3 0-3-3V7q0-3 3-3ZM10 9l5 3-5 3Z',
  members: 'M15 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M12.5 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0ZM16 3.3a4 4 0 0 1 0 7.4M22 21v-2a4 4 0 0 0-4-4',
  check: 'M20 12v6q0 3-3 3H6q-3 0-3-3V7q0-3 3-3h8M8 11l4 4 9-11',
  box: 'M3 7l9-5 9 5v10l-9 5-9-5ZM3 7l9 5 9-5M12 12v10M8 4.5l9 5',
  channels: 'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
  tick: 'M5 12l5 5L20 6',
  hash: 'M10 4 6 20M18 4l-4 16M4 9h17M3 15h17',
  bookmark: 'M5 21V5q0-2 2-2h10q2 0 2 2v16l-7-5Z',
  search: 'M17 10a7 7 0 1 1-14 0 7 7 0 1 1 14 0Zm-2 5 6 6',
  plus: 'M4 12h16M12 4v16', left:'M15 6l-6 6 6 6', right:'M9 6l6 6-6 6',
  menu:'M3 6h18M3 12h18M3 18h18', close:'M5 5l14 14M19 5 5 19',
  like:'M7 11v10H3V11ZM7 11l4-8q3 0 3 3v4h5q2.5 0 2 2.5l-1.5 6.5q-.5 2-2.5 2H7',
  share:'M13 5l8 7-8 7v-4q-7 0-10 4 1-9 10-10Z',
  heart:'M12 21C9 18 2 14 2 8a5 5 0 0 1 10-1A5 5 0 0 1 22 8c0 6-7 10-10 13Z',
  down:'M6 9l6 6 6-6',
  bold:'M7 4h6a4 4 0 0 1 0 8H7ZM7 12h7a4 4 0 0 1 0 8H7Z',
  italic:'M10 4h8M6 20h8M14 4l-4 16',
  underline:'M6 4v7a6 6 0 0 0 12 0V4M5 21h14',
  strike:'M4 12h16M17 7q-1-3-5-3-5 0-5 4 0 2 2 4M7 16q1 4 5 4 5 0 5-4',
  heading:'M6 4v16M18 4v16M6 12h12',
  bullets:'M9 6h12M9 12h12M9 18h12M4 6h.01M4 12h.01M4 18h.01',
  numbers:'M10 6h11M10 12h11M10 18h11M4 4l1.5-1v6M4 15q3-2 3 0 0 1-3 4h3',
  quote:'M4 6v12M9 7h11M9 12h11M9 17h7',
  link:'M10 14a4 4 0 0 0 6 0l3-3a4 4 0 0 0-6-6l-1 1M14 10a4 4 0 0 0-6 0l-3 3a4 4 0 0 0 6 6l1-1',
  smiley:'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0ZM8 14q4 5 8 0M9 9h.01M15 9h.01',
  reply:'M5 4v7q0 4 4 4h10M15 11l4 4-4 4',
  exit:'M10 4H5v16h5M15 8l4 4-4 4M19 12H9',
  undo:'M8 5 4 9l4 4M4 9h10a5 5 0 0 1 0 10H9',
  redo:'M16 5l4 4-4 4M20 9H10a5 5 0 0 0 0 10h5',
  archive:'M3 4h18v5H3zM5 9v11h14V9M10 13h4',
  trash:'M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5M14 11v5',
  dots:'M5 12h.01M12 12h.01M19 12h.01',
  pin:'M9 3h6l-1 7 4 4H6l4-4zM12 14v7',
  lock:'M6 11h12v9H6zM8.5 11V8a3.5 3.5 0 0 1 7 0v3',
  unlock:'M6 11h12v9H6zM8.5 11V8a3.5 3.5 0 0 1 6.8-1.2'
};
const icon = key => `<svg aria-hidden="true" viewBox="0 0 24 24"><path d="${paths[key]}"/></svg>`;
document.querySelectorAll('[data-icon]').forEach(i => i.outerHTML = icon(i.dataset.icon));

const sections = {home:'Главная', chat:'Обсуждения', articles:'Статьи', calendar:'Календарь', photo:'Фотоархив',
  video:'Видео', members:'Члены клуба', check:'Задачи', box:'Склад', saved:'Сохранённое'};
const channelInfo = [
  {name:'Походы', description:'Маршруты, поиск попутчиков и сборы перед выходом.'},
  {name:'Снаряжение', description:'Выбор, ремонт и обмен снаряжением.'},
  {name:'Школа туризма', description:'Лекции, тренировки и вопросы инструкторам.'},
  {name:'Жизнь клуба', description:'Клубные встречи, дела на складе и история «Спутника».'},
  {name:'Велотуризм', description:'Совместные выезды, разведка дорог и веломаршруты.'}
];
const channels = channelInfo.map(channel => channel.name);
function channelMark(id, tile = false) {
  return `<span class="channel-mark${tile ? ' avatar' : ''}" data-channel="${id}">${icon('hash')}</span>`;
}
const menuChannels = new Set(channels.map((_, i) => i));
const posts = [
  {author:'Андрей Соколов', channel:0, time:'35 мин', type:'photo', likes:24,
   title:'Горы в объективе клуба',
   text:'Разобрал фотографии из старого форума. Добавил в архив первые три кадра. Кто узнаёт хребет на втором снимке?',
   replies:[{author:'Марина Белова',text:'Кажется, это Таганай. Поищу трек у себя.'},{author:'Илья Волков',text:'А первый кадр с северной стороны Эльбруса?'}]},
  {author:'Марина Белова', channel:0, time:'2 ч', type:'chat', likes:12, source:'Telegram',
   unread:2, activity:'8 мин', title:'Попутчики на Таганай',
   text:'Идём от Центральной усадьбы до Двуглавой сопки. В машине ещё два места. Кто с нами?',
   replies:[{author:'Павел Котов',text:'Я с вами! Могу взять горелку.'},{author:'Антон Орлов',text:'Во сколько выезжаем?'},{author:'Марина Белова',text:'В шесть утра.'}]},
  {author:'Илья Волков', channel:1, time:'4 ч', type:'chat', likes:7,
   unread:1, activity:'42 мин', title:'Какую палатку взять на зимний выход?',
   text:'Нас четверо, идём на две ночи. У кого есть опыт с клубным шатром?',
   replies:[{author:'Андрей Соколов',text:'Брали его в феврале. Могу показать, как ставить.'}]},
  {author:'Ольга Ларина', channel:2, time:'Вчера', type:'video', likes:15,
   title:'Узлы для навесной переправы',
   text:'Запись занятия школы туризма. В каталоге пока только описание занятия.',
   replies:[]},
  {author:'Антон Орлов', channel:3, time:'Вчера', type:'chat', likes:9, source:'VK',
   activity:'3 ч', title:'Куда делись старые отчёты?',
   text:'Нашли подборку отчётов о велопоходах по Южному Уралу за 2011 год. Собираем подписи к снимкам.',
   replies:[{author:'Ирина Зорина',text:'У меня остались путевые дневники.'}]}
];
posts.push(
  {author:'Елена Миронова', channel:2, time:'Вчера', type:'chat', likes:5,
   unread:1, activity:'5 ч', title:'Вопросы к лекции о лавинах', text:'Что хотите разобрать на примерах? Оставляйте вопросы здесь.',
   replies:[{author:'Илья Волков',text:'Как читать лавинный прогноз перед выходом?'}]},
  {author:'Алексей Климов', channel:3, time:'Вчера', type:'chat', likes:3,
   title:'Кто поможет разобрать склад в субботу?', text:'Ищем ещё двух человек на утро. Нужно сверить списки и подписать чехлы.', replies:[]},
  {author:'Павел Котов', channel:4, time:'2 дня', type:'chat', likes:6,
   title:'Кто едет на весеннюю разведку?', text:'Планируем проверить грунтовки вдоль реки. Собираем группу.',
   replies:[]},
  {author:'Ирина Зорина', channel:0, time:'3 дня', type:'chat', likes:4,
   activity:'2 дня', title:'Маршруты выходного дня', text:'Предлагаю собрать короткие маршруты с подъездом на электричке.',
   replies:[{author:'Павел Котов',text:'Добавлю трек от станции до озера.'}]},
  {author:'Ольга Ларина', channel:1, time:'4 дня', type:'chat', likes:2,
   title:'Потерялись треккинговые палки', text:'После тренировки в зале осталась одна пара с синей лентой. Чья?', replies:[]},
  {author:'Сергей Новиков', channel:4, time:'6 дней', createdYear:2012, type:'chat', likes:8,
   title:'Веломаршрут вдоль реки Миасс', text:'Собираю трек от города до водохранилища.',
   replies:[{author:'Елена Миронова', text:'Проверили северный берег. Мост у посёлка уже открыли.'}]}
);
function readSession(key) {
  try {
    return JSON.parse(sessionStorage.getItem(key));
  } catch {
    return null;
  }
}

// Replies of invented members in the order of the topic. The minutes count back from the last forum comment.
const sampleReplies = [
  {id:'sample-1', parent:'post-23811', page:1, author:'Ольга Власова', minutes:1300,
   text:'Сколько времени закладывать на эти 45 км с грузом? Хочу понять, успеем ли до темноты.'},
  {id:'sample-2', parent:'post-23811', to:'sample-1', page:1, author:'Тимофей Виноградов', minutes:1180,
   text:'с рюкзаками и остановками считайте часа четыре.'},
  {id:'sample-3', parent:'post-24982', page:1, author:'Алиса Зимина', minutes:50, fresh:true,
   text:'Красиво! До смотровой можно доехать на велосипеде или лучше дойти пешком?'},
  {id:'sample-4', parent:'post-25520', page:3, author:'Степан Жуков', minutes:700,
   text:'Если ночевать у реки, питьевую воду лучше взять с собой.'},
  {id:'sample-5', parent:'post-25544', page:3, author:'Юлия Лебедева', minutes:30, fresh:true,
   text:'Спасибо за координаты! Сохраню точку в навигатор.'},
  {id:'sample-6', parent:'post-26144', page:5, author:'Ксения Воробьёва', minutes:190,
   text:'И в мягких пакетах он весит меньше, чем в банках.'},
  {id:'sample-7', parent:'post-26411', page:5, author:'Ирина Богданова', minutes:12, fresh:true,
   text:'После похода осмотрите ещё и одежду: клещи часто остаются на ней.'}
];

const commentsKey = 'club:1294:comments';
function readComments() {
  const saved = readSession(commentsKey);
  return Array.isArray(saved) ? saved.filter(comment => typeof comment?.text === 'string' && Array.isArray(comment.photos)) : [];
}

const demoTopic = {
  url:document.body.dataset.topicUrl, author:'Uralla', channel:4, type:'chat',
  title:'12 июня. Нугуш, Куперля, Пятилистник. Вокруг вдхр.',
  text:'Хочется проехать вокруг Нугушского вдхр. с заездом, зафотом и заныром в Куперле и Пятилистнике.',
  time:'Вчера', likes:0,
  unread:sessionStorage.getItem('club:1294:start') ? 0 : 12,
  saved:sessionStorage.getItem('club:1294:saved') === 'true'
};
function fillDemoTopic() {
  const comments = readComments();
  demoTopic.activity = comments.length ? 'сейчас' : '5 мин';
  demoTopic.replies = [...sampleReplies, {author:'Emileous', text:'Трек, остался у кого-нибудь? Приложите, плиз.'},
    ...comments.map(({text}) => ({mine:true, text:smileyCodes(text) || 'Фото'}))];
  demoTopic.replyCount = 101 + sampleReplies.length + comments.length;
}

// The locks tell the other tabs which comments and photos are still in use.
const lockName = id => 'club-demo:' + id;
let commentsLeft;
let leaveComments;
function holdComment({id, photos}) {
  for (const name of [id, ...photos.map(photo => photo.id)]) {
    navigator.locks?.request(lockName(name), {mode:'shared'}, () => commentsLeft);
  }
}
function holdComments() {
  commentsLeft = new Promise(resolve => { leaveComments = resolve; });
  readComments().forEach(holdComment);
}
holdComments();
// A page with a lock cannot stay in memory for the Back button.
addEventListener('pagehide', () => leaveComments());
posts.splice(4, 0, demoTopic);
const newTopicFromKey = key => [...posts, ...oldTopics].find(post => post.key && post.key === key);
function toggleSaved(post) {
  post.saved = !post.saved;
  if (post === demoTopic) sessionStorage.setItem('club:1294:saved', post.saved);
}
// Keep forum activity separate from the chronological club feed.
const topics = [demoTopic, ...posts.filter(post => post.type === 'chat' && post !== demoTopic), ...oldTopics];
const dialog = $('dialog');
loadTopicStates();
function show(title, html) {
  $('#heading').textContent = title;
  $('#content').innerHTML = html;
  dialog.querySelector('.topic-menu')?.remove();
  dialog.showModal();
}
$('#close').onclick = () => dialog.close();
function escapeText(value) {
  const node = document.createElement('span');
  node.textContent = value;
  return node.innerHTML;
}
function button(label, action, selected = false) {
  const el = document.createElement('button');
  el.innerHTML = label;
  el.onclick = action;
  if (selected) el.setAttribute('aria-current','true');
  return el;
}
const accounts = document.querySelectorAll('.account');
const profileKey = 'club:profile';
function readProfile() {
  const saved = readSession(profileKey);
  return saved?.nickname ? saved : null;
}
let profile = readProfile();

// The browser can refuse to save a large photo, and then the old profile stays.
function storeProfile(next) {
  try {
    if (next) sessionStorage.setItem(profileKey, JSON.stringify(next));
    else sessionStorage.removeItem(profileKey);
  } catch {
    return false;
  }
  profile = next;
  return true;
}

function initials(name) {
  return name.trim().split(/\s+/).slice(0, 2).map(word => Array.from(word)[0]).join('').toUpperCase();
}

// The security policy of the site allows blob: images, but not data: images.
const avatarUrls = new Map();
function avatarUrl(data) {
  if (!avatarUrls.has(data)) {
    const bytes = Uint8Array.from(atob(data.split(',')[1]), char => char.charCodeAt(0));
    avatarUrls.set(data, URL.createObjectURL(new Blob([bytes], {type:'image/jpeg'})));
  }
  return avatarUrls.get(data);
}

const photoHtml = data => data ? `<img src="${avatarUrl(data)}" alt="">` : '';
function avatarContent(name) {
  return escapeText(initials(name)) + photoHtml(profile?.nickname === name && profile.avatar);
}
function avatarHtml(name, tone = '', attributes = '') {
  return `<span class="avatar ${tone}" ${attributes}>${avatarContent(name)}</span>`;
}

function findPerson(nickname) {
  const person = people.find(person => person.nickname === nickname);
  return person && profile?.nickname === nickname ? {...person, ...profile} : person;
}
const memberUrl = nickname => `${$('.brand').getAttribute('href')}members/${nickname}/`;
function memberLink(name, html = escapeText(name), attributes = '') {
  return findPerson(name) ? `<a href="${memberUrl(name)}" ${attributes}>${html}</a>` : html;
}
// The name next to the avatar has the same link, so the keyboard and screen readers skip this one.
const avatarLink = (name, tone) => memberLink(name, avatarHtml(name, tone), 'tabindex="-1" aria-hidden="true"');

const accountMenu = document.createElement('div');
accountMenu.className = 'account-menu';
accountMenu.popover = 'auto';
accountMenu.innerHTML = `<a href="${$('.brand').getAttribute('href')}profile/">${icon('members')}Профиль</a>
  <button>${icon('exit')}Выйти</button>`;
document.body.append(accountMenu);
if ($('.settings-page')) accountMenu.querySelector('a').setAttribute('aria-current', 'page');
accountMenu.querySelector('button').onclick = () => {
  accountMenu.hidePopover();
  storeProfile(null);
  updateAccount();
};
accountMenu.addEventListener('beforetoggle', event => {
  if (event.newState !== 'open') return;
  const visible = [...accounts].find(account => account.getClientRects().length);
  const box = visible.getBoundingClientRect();
  const {clientWidth, clientHeight} = document.documentElement;
  const below = box.top < clientHeight / 2;
  Object.assign(accountMenu.style, below
    ? {top:box.bottom + 8 + 'px', right:clientWidth - box.right + 'px', bottom:'auto', left:'auto'}
    : {bottom:clientHeight - box.top + 8 + 'px', left:box.left + 'px', top:'auto', right:'auto'});
});
addEventListener('scroll', () => accountMenu.hidePopover(), {passive:true});
addEventListener('resize', () => accountMenu.hidePopover());

function showAccount() {
  for (const account of accounts) {
    account.innerHTML = profile
      ? `${avatarHtml(profile.nickname)}<span class="account-name">${escapeText(profile.nickname)}</span>`
      : 'Войти';
    account.classList.toggle('member', !!profile);
    account.title = profile ? 'Аккаунт · ' + profile.nickname : 'Войти';
    account.setAttribute('aria-label', account.title);
    account.popoverTargetElement = profile ? accountMenu : null;
    if (profile) account.removeAttribute('aria-haspopup');
    else account.setAttribute('aria-haspopup', 'dialog');
  }
}
if (profile) showAccount();

function updateAccount() {
  showAccount();
  dialog.close();
  document.dispatchEvent(new Event('profile-change'));
  if (feed) {
    fillTasks();
    render();
  }
}

function openAccount(after) {
  show('Вход в клуб', $('#sign-in').innerHTML);
  $('#enter').onclick = () => {
    const {nickname, name, city, birthday, birthYear, about} = findPerson($('#content strong').textContent);
    storeProfile({nickname, name, city, birthday, birthYear, about, avatar:'', email:'klimov@example.org', notifications:true});
    updateAccount();
    after?.();
  };
}
for (const account of accounts) {
  account.onclick = () => {
    if (!profile) openAccount();
  };
}

// The Back button can show an old copy of this page, without the changes from the next pages.
addEventListener('pageshow', event => {
  if (!event.persisted) return;
  holdComments();
  profile = readProfile();
  loadTopicStates();
  if (feed) fillDemoTopic();
  updateAccount();
});

let filter = 'home';
let tab = 'Свежее';
const feed = $('#feed');
if (feed) fillDemoTopic();
const query = $('#query');
function authorName(message) {
  return message.mine ? profile?.nickname || 'Вы' : nicknames.get(message.author) || message.author;
}

function matchesSearch(post) {
  const values = [authorName(post), post.title, post.text, channels[post.channel], post.source,
    ...post.replies.flatMap(reply => [authorName(reply), reply.text])];
  return values.join(' ').toLowerCase().includes(query.value.trim().toLowerCase());
}

function renderChannels() {
  const search = query.value.trim().toLowerCase();
  const matches = channelInfo.map(({name, description}, id) => {
    const threads = topics.filter(post => post.channel === id && isLive(post));
    return {id, name, description, latest: threads[0], count: threads.length,
      unread: threads.filter(post => post.unread).length};
  }).filter(item => (item.name + ' ' + item.description).toLowerCase().includes(search));

  const groups = [
    ['Все', matches],
    ['В меню', matches.filter(item => menuChannels.has(item.id))],
    ['С непрочитанными', matches.filter(item => item.unread)]
  ];
  for (const [label, items] of groups) {
    $('#tabs').append(button(label + ' <small>' + items.length + '</small>', () => {
      tab = label;
      render();
    }, tab === label));
    if (tab !== label) continue;
    for (const {id,name,description,latest,count,unread} of items) {
      const row = document.createElement('div');
      row.className = 'channel-row';
      const open = button(`
        ${channelMark(id, true)}
        <span>
          <strong>${name}</strong>
          <span class="channel-description">${description}</span>
          <small>Темы · ${count}${unread ? ' <b>Непрочитанные · ' + unread + '</b>' : ''}</small>
        </span>`, () => select(id));
      open.className = 'channel-link';
      row.append(open);
      if (latest) {
        const last = button(`<span>${escapeText(latest.title)}</span>
          <small>${escapeText(authorName(latest.replies.at(-1) || latest))} · ${latest.activity || latest.time}</small>`,
          () => discussion(latest));
        last.className = 'latest-topic';
        row.append(last);
      }
      const pinned = menuChannels.has(id);
      const toggle = button(pinned ? icon('tick') + 'В меню' : icon('plus') + 'В меню', () => {
        if (pinned) menuChannels.delete(id);
        else menuChannels.add(id);
        render();
        const next = feed.querySelector('[data-pin="' + id + '"]') || $('#tabs [aria-current=true]');
        next.focus({preventScroll:true});
      });
      toggle.dataset.pin = id;
      toggle.title = (pinned ? 'Убрать из меню' : 'Добавить в меню') + ' · ' + name;
      toggle.setAttribute('aria-label', toggle.title);
      toggle.setAttribute('aria-pressed', pinned);
      row.append(toggle);
      feed.append(row);
    }
    if (!items.length) feed.textContent = search ? 'Каналы не найдены.' :
      label === 'В меню' ? 'Выберите каналы на вкладке «Все», чтобы добавить их в меню.' : 'Все темы прочитаны.';
  }
}

function authorAvatar(name) {
  return avatarHtml(name, 'tone' + posts.findIndex(post => authorName(post) === name) % 5, `title="${escapeText(name).replaceAll('"', '&quot;')}"`);
}

function newReplies(count) {
  const one = count % 10 === 1 && count % 100 !== 11;
  return `<span class="unread" role="img" aria-label="Новых ответов: ${count}" title="Новых ответов: ${count}">${count}<span class="unread-word"> ${one ? 'новый' : 'новых'}</span></span>`;
}

function topicCells(post, category) {
  const reply = post.replies.at(-1);
  const count = post.replyCount ?? post.replies.length;
  const about = document.createElement('div');
  about.className = 'topic-about';
  const title = button(`${topicMarks(post)}${escapeText(post.title)}${post.unread ? '&ensp;' + newReplies(post.unread) : ''}`, () => discussion(post));
  title.className = 'topic-title';
  const author = document.createElement('div');
  author.className = 'topic-author';
  author.innerHTML = `${authorAvatar(authorName(post))}<b>${escapeText(authorName(post))}</b><span aria-hidden="true">›</span>`;
  author.append(category);
  // A new reply lifts an old topic to the top, where it looks like a new one.
  if (post.createdYear < new Date().getFullYear()) {
    const created = document.createElement('time');
    created.textContent = post.createdYear;
    author.append(created);
  }
  about.append(title, author);
  const last = document.createElement('div');
  last.className = 'topic-last';
  last.innerHTML = reply ? `<div>${icon('reply')}${authorAvatar(authorName(reply))}<b>${escapeText(authorName(reply))}</b>
      <time>${(post.activity || post.time).toLowerCase()}</time>
      <span class="reply-count" role="img" aria-label="Ответов: ${count}">${icon('chat')}${count}</span></div>
    <p>${escapeText(reply.text)}</p>` : `<div>Пока нет ответов · ${post.time.toLowerCase()}</div>`;
  return [about, last];
}

function renderTopics() {
  const scoped = topics.filter(post => isLive(post) && (filter === 'chat' || post.channel === filter) && matchesSearch(post));
  if (filter !== 'chat') scoped.sort((a, b) => Number(!!b.pinned) - Number(!!a.pinned));
  const groups = [
    ['Все темы', scoped],
    ['Непрочитанные', scoped.filter(post => post.unread)],
    ['Без ответов', scoped.filter(post => !post.replies.length)]
  ];
  for (const [label, items] of groups) {
    $('#tabs').append(button(label + ' <small>' + items.length + '</small>', () => {
      tab = label;
      render();
    }, tab === label));
    if (tab !== label) continue;
    topicList(items, label === 'Непрочитанные' ? 'Все темы прочитаны.' : label === 'Без ответов' ? 'Тем без ответов нет.' : 'Тем пока нет.');
  }
  if (isAdmin() && !picked && scoped.length) $('#tabs').append(pickButton());
  archiveLinks(filter === 'chat' ? undefined : filter);
  endOfList();
}

function updateChannelCounts() {
  document.querySelectorAll('#channels small').forEach((el, i) => {
    el.parentElement.hidden = !menuChannels.has(i);
    el.textContent = topics.filter(topic => topic.channel === i && isLive(topic)).length;
  });
}

function render() {
  // A new login redraws the page, but must not touch the text in the editor.
  if (filter === 'new-topic' && topicEditor) {
    showEditorAuthor();
    return;
  }
  const video = videoFromKey(filter);
  const watching = video && feed.querySelector('.watch');
  // A new login must not stop the video or clear the comment field.
  if (watching?.dataset.key === filter) {
    renderVideoPeople(watching, video);
    return;
  }
  if (!isAdmin()) stopPicking();
  const archive = archiveFromKey(filter);
  const newTopic = newTopicFromKey(filter);
  const article = filter === 'new-topic' || !!newTopic;
  $('main').classList.toggle('thread', article);
  $('main').classList.toggle('writing', filter === 'new-topic');
  $('main').classList.remove('read-only', 'gone');
  document.querySelector('main>.missing')?.remove();
  $('#new').hidden = !!archive;
  $('#crumbs').hidden = !article;
  $('#crumbs').replaceChildren();
  const task = taskFromKey(filter);
  $('h1').textContent = filter === 'channels' ? 'Все каналы' : archive ? (archive.deleted ? 'Удалённые темы' : 'Архив') : task ? sections.check : video ? sections.video : sections[filter] || channels[filter];
  $('#tabs').replaceChildren();
  if (filter === 'home') {
    for (const name of ['Свежее','Обсуждения','Из чатов']) {
      $('#tabs').append(button(name, () => { tab = name; render(); }, tab === name));
    }
  }
  feed.replaceChildren();
  updateChannelCounts();
  const forum = filter === 'channels' || !!archive || filter === 'chat' || typeof filter === 'number';
  $('.layout').classList.toggle('forum', forum);
  const schedule = filter === 'calendar';
  $('.layout').classList.toggle('schedule', schedule);
  const todo = filter === 'check' || !!task;
  $('.layout').classList.toggle('todo', todo);
  $('#new span').textContent = schedule ? 'Добавить событие' : filter === 'video' || video ? 'Добавить видео' : todo ? 'Новая задача' : forum ? 'Новая тема' : 'Создать';
  $('#new').setAttribute('aria-label', schedule ? 'Добавить событие' : filter === 'video' || video ? 'Добавить видео' : todo ? 'Новая задача' : 'Создать тему');
  const media = filter === 'photo' || filter === 'video' || !!video;
  const directory = filter === 'members';
  $('.layout').classList.toggle('media', media || directory);
  $('.layout').classList.toggle('videos', filter === 'video' || !!video);
  $('#school').hidden = !directory || !profile;
  if (directory) {
    query.placeholder = query.ariaLabel = profile ? 'Поиск по имени, роли или школе' : 'Поиск по никнейму';
    renderMembers();
    return;
  }
  if (schedule) {
    renderMonth();
    return;
  }
  if (task) {
    renderTask(task);
    return;
  }
  if (todo) {
    query.placeholder = query.ariaLabel = 'Поиск по задачам и событиям';
    renderTasks();
    return;
  }
  if (filter === 'new-topic') {
    openTopicEditor(history.state?.from);
    return;
  }
  if (newTopic) {
    renderNewTopic(newTopic);
    return;
  }
  query.placeholder = query.ariaLabel = filter === 'video' ? 'Поиск по названию, автору, региону или году' : media ? 'Поиск по названию, теме или году' : 'Поиск по ленте';
  if (video) {
    renderVideo(video);
    return;
  }
  if (media) {
    if (filter === 'video') renderVideos();
    else renderPhotos();
    return;
  }
  if (filter === 'channels') {
    query.placeholder = query.ariaLabel = 'Поиск по названию и описанию канала';
    renderChannels();
    return;
  }
  if (forum) {
    query.placeholder = query.ariaLabel = 'Поиск по темам, ответам и авторам';
    if (archive) renderArchive(archive);
    else renderTopics();
    return;
  }
  for (const post of filter === 'saved' ? [...posts, ...oldTopics] : posts) {
    if (post.deleted || post.archived && filter !== 'saved') continue;
    if (filter === 'saved' ? !post.saved : filter !== 'home' && filter !== post.channel && filter !== post.type) continue;
    if (tab === 'Обсуждения' && post.type !== 'chat' || tab === 'Из чатов' && !post.source) continue;
    const author = authorName(post);
    if (!matchesSearch(post)) continue;
    const article = document.createElement('article');
    article.innerHTML = `
      <div class="meta">${avatarLink(author, 'tone' + posts.indexOf(post) % 5)}
        <div><strong>${memberLink(author)}</strong><time> · ${post.time}</time>
        <div class="sub"><button>${channelMark(post.channel)}${channels[post.channel]}</button>${post.source ? ' · Из чата ' + post.source : ''}</div></div>
      </div>
      <h2>${escapeText(post.title)}</h2><p>${escapeText(post.text)}</p>`;
    article.querySelector('.sub button').onclick = () => select(post.channel);
    if (post.type === 'chat') {
      const title = button('', () => discussion(post));
      title.textContent = post.title;
      article.querySelector('h2').replaceChildren(title);
    }
    if (post.type === 'photo') {
      const gallery = $('#gallery').content.firstElementChild.cloneNode(true);
      for (const img of [...gallery.children]) {
        const open = button('', () => show(img.alt, img.outerHTML));
        img.replaceWith(open);
        open.append(img);
      }
      article.append(gallery);
    }
    const actions = document.createElement('footer');
    const like = button('', () => { post.liked = !post.liked; refresh(); });
    const reply = button(icon('chat') + (post.replyCount ?? post.replies.length), () => discussion(post));
    const save = button(icon('bookmark'), () => {
      toggleSaved(post);
      if (filter === 'saved') render(); else refresh();
    });
    function refresh() {
      like.innerHTML = icon('heart') + (post.likes + Number(!!post.liked));
      like.setAttribute('aria-pressed', !!post.liked);
      save.setAttribute('aria-pressed', !!post.saved);
    }
    refresh();
    like.setAttribute('aria-label','Нравится');
    reply.setAttribute('aria-label','Ответы');
    save.setAttribute('aria-label','Сохранить');
    actions.append(like,reply,save);
    article.append(actions);
    feed.append(article);
  }
  if (!feed.children.length) feed.textContent = filter === 'saved' && !query.value ? 'Сохраняйте записи с помощью значка закладки.' : 'Записей не найдено.';
}
function discussion(post) {
  if (post.url) {
    // The Back button can show this page again without a new load.
    post.unread = 0;
    render();
    location.assign(post.url);
    return;
  }
  if (post.key) {
    select(post.key);
    return;
  }
  if (post.unread) {
    post.unread = 0;
    render();
  }
  show(post.title, `<small>${memberLink(authorName(post))} · ${channelMark(post.channel)}${channels[post.channel]}${post.source ? ' · ' + post.source : ''}</small>
    <p>${escapeText(post.text)}</p>
    ${post.replies.map(r => '<p class="reply"><strong>'+memberLink(authorName(r))+'</strong><br>'+escapeText(r.text)+'</p>').join('')}
    ${canComment(post) ? `<form><textarea required placeholder="Ваш ответ" aria-label="Ваш ответ"></textarea>
    <button class="primary">Ответить</button></form>` : ''}`);
  if (!isLive(post)) $('#content').prepend(topicNote(post));
  else if (post.closed) $('#content').append(closedNote());
  if (isAdmin()) {
    $('#close').before(topicMenu(post));
  }
  if (!canComment(post)) return;
  dialog.querySelector('form').onsubmit = e => {
    e.preventDefault();
    const text = dialog.querySelector('textarea').value.trim();
    if (!text) return;
    post.replies.push({mine:true, text});
    post.activity = 'сейчас';
    if (post.type === 'chat') {
      topics.splice(topics.indexOf(post), 1);
      topics.unshift(post);
    }
    render();
    discussion(post);
    dialog.querySelector('textarea').focus();
  };
}

const today = new Date();
function offset(days) {
  return new Date(today.getFullYear(),today.getMonth(),today.getDate()+days);
}
const eventTypes = {hike:'Поход', training:'Тренировка', competition:'Соревнование', lecture:'Лекция', meeting:'Встреча', other:'Другое'};
const typeMark = type => `<span class="event-type" data-type="${type}">${eventTypes[type]}</span>`;
function weekDay(week, day) {
  return offset(week * 7 + day - 1 - (today.getDay() + 6) % 7);
}
const events = [
  {type:'hike', date:weekDay(-2,6), end:weekDay(-2,7), title:'Выход на Зюраткуль', time:'06:30', place:'Парковка у клуба', author:'Марина Белова', going:['Павел Котов','Антон Орлов','Елена Миронова'], info:'Поднимаемся на хребет и ночуем в приюте.'},
  {type:'training', date:weekDay(-1,2), title:'Тренировка на скалодроме', time:'19:00', place:'Скалодром', author:'Илья Волков', going:['Ольга Ларина','Сергей Новиков'], info:'Повторяем страховку и работу в связке.'},
  {type:'lecture', date:weekDay(-1,4), title:'Первая помощь в походе', time:'19:00', place:'Лекторий клуба', author:'Ирина Зорина', going:['Павел Котов','Елена Миронова'], info:'Разберём состав аптечки и частые травмы.'},
  {type:'training', date:weekDay(0,2), title:'Тренировка на скалодроме', time:'19:00', place:'Скалодром', author:'Илья Волков', going:['Ольга Ларина','Сергей Новиков'], info:'Повторяем страховку и работу в связке.'},
  {type:'other', date:weekDay(0,6), title:'Разбор склада', time:'11:00', place:'Склад клуба', author:'Алексей Климов', going:['Антон Орлов'], info:'Сверяем списки и подписываем чехлы.'},
  {type:'training', date:weekDay(1,2), title:'Тренировка по узлам', time:'18:30', place:'Зал клуба', author:'Ольга Ларина', going:['Сергей Новиков','Елена Миронова'], info:'Практикуемся в парах. Репшнуры выдадим на месте.'},
  {type:'lecture', date:weekDay(1,3), title:'Вечерняя лекция о лавинах', time:'19:00', place:'Лекторий клуба', author:'Елена Миронова', going:['Илья Волков','Марина Белова','Павел Котов'], info:'Разберём фотографии склонов и обсудим выбор маршрута зимой.'},
  {type:'hike', date:weekDay(1,6), title:'Выход на Таганай', time:'07:00', place:'Центральная усадьба', author:'Марина Белова', going:['Павел Котов','Антон Орлов','Илья Волков','Ирина Зорина'], info:'Идём на Двуглавую сопку и возвращаемся к вечеру. Длина маршрута 14 км.'},
  {type:'meeting', date:weekDay(1,6), title:'Встреча новичков', time:'12:00', place:'Лекторий клуба', author:'Ольга Ларина', going:['Елена Миронова'], info:'Расскажем о клубе и ответим на вопросы.'},
  {type:'other', date:weekDay(1,6), title:'Ремонт снаряжения', time:'15:00', place:'Склад клуба', author:'Алексей Климов', going:[], info:'Чиним палатки и горелки.'},
  {type:'meeting', date:weekDay(1,6), title:'Вечер песен', time:'19:00', place:'Зал клуба', author:'Антон Орлов', going:['Ирина Зорина','Сергей Новиков'], info:'Берите гитары и чай.'},
  {type:'hike', date:weekDay(2,5), end:weekDay(3,2), title:'Поход по хребту Нургуш', time:'20:00', place:'Железнодорожный вокзал', author:'Илья Волков', going:['Андрей Соколов','Марина Белова'], info:'Пять дней с палатками. Нужен опыт хотя бы одного похода с ночёвкой.'},
  {type:'training', date:weekDay(2,2), title:'Тренировка на скалодроме', time:'19:00', place:'Скалодром', author:'Илья Волков', going:['Ольга Ларина'], info:'Повторяем страховку и работу в связке.'},
  {type:'meeting', date:weekDay(3,4), title:'Разбор походов сезона', time:'19:00', place:'Лекторий клуба', author:'Андрей Соколов', going:['Ирина Зорина','Ольга Ларина'], info:'Посмотрим фотографии и выберем маршруты на следующий сезон.'},
  {type:'competition', date:weekDay(4,6), end:weekDay(4,7), title:'Соревнования по лыжному туризму', time:'10:00', place:'Лыжная база', author:'Илья Волков', going:['Сергей Новиков','Ольга Ларина','Андрей Соколов'], info:'Личная дистанция в субботу, командная в воскресенье.'}
];
const lastDay = event => event.end || event.date;
const covers = (event, date) => event.date <= date && lastDay(event) >= date;
const byDate = (a, b) => a.date - b.date || lastDay(b) - lastDay(a) || (a.time || '').localeCompare(b.time || '');
const upcomingEvents = () => events.filter(event => lastDay(event) >= offset(0)).sort(byDate);
const eventWhere = event => [event.time, event.place].filter(Boolean).join(' · ');
const format = (date, options) => date.toLocaleDateString('ru-RU', options);
const dayMonth = date => format(date,{day:'numeric', month:'long'});
const longDate = value => format(new Date(value + 'T00:00'), {day:'numeric', month:'long', year:'numeric'});
const eventDates = event => dayMonth(event.date) + (event.end ? ' – ' + dayMonth(event.end) : '');
function refreshEvents() {
  fillEvents();
  calendar();
  if (feed && filter === 'calendar') render();
}
function toggleGoing(event) {
  event.joined = !event.joined;
  refreshEvents();
}
function eventDetails(event) {
  const past = lastDay(event) < offset(0);
  const going = [...(event.joined ? [authorName({mine:true})] : []), ...event.going];
  show(event.title, `${typeMark(event.type)}<br><strong>${eventDates(event)}</strong><br>${escapeText(eventWhere(event))}
    ${event.info ? `<p>${escapeText(event.info)}</p>` : ''}
    <p class="note">Организатор: ${escapeText(event.mine ? authorName(event) : event.author)}</p>
    <div class="going"><strong>${past ? 'Участвовали' : 'Идут'} · ${going.length}</strong>
      ${going.map((name, i) => `<span class="identity">${avatarHtml(name, 'tone' + i % 4)}${escapeText(name)}</span>`).join('')}
    </div>
    <div id="event-tasks"></div>
    ${past ? '' : `<div class="row">${event.joined ? '<strong>Вы идёте</strong><button id="going">Отменить</button>' : '<button class="primary" id="going">Пойду</button>'}</div>`}`);
  renderEventTasks(event, $('#event-tasks'));
  if (past) return;
  $('#going').onclick = () => {
    toggleGoing(event);
    eventDetails(event);
    $('#going').focus();
  };
}
const hike = events.find(event => event.title === 'Выход на Таганай');
function fillEvents() {
  if (feed) {
    $('#feature').innerHTML = `<div>${icon('calendar')}${dayMonth(hike.date)} · ${eventWhere(hike)}</div>
      <h2>${hike.title}</h2><button>${hike.joined ? 'Вы идёте' : 'О походе'} ${icon('right')}</button>`;
    $('#feature button').onclick = () => eventDetails(hike);
  }
  $('#events').replaceChildren();
  $('#mobileEvents')?.replaceChildren();
  for (const event of upcomingEvents().slice(0,3)) {
    const label = `<span class="date">${event.date.getDate()}<small>${format(event.date,{month:'short'}).replace('.','')}</small></span>
      <span>${escapeText(event.title)}<small>${event.joined ? 'Вы идёте · ' : ''}${escapeText(eventWhere(event))}</small></span>`;
    $('#events').append(button(label, () => eventDetails(event)));
    if (event !== hike) $('#mobileEvents')?.append(button(label, () => eventDetails(event)));
  }
}
let monthOffset = 0;
function calendar() {
  const start = new Date(today.getFullYear(),today.getMonth()+monthOffset,1);
  $('#month').textContent = format(start,{month:'long'}) + ' ' + start.getFullYear();
  const days = $('#days');
  days.innerHTML = 'Пн Вт Ср Чт Пт Сб Вс'.split(' ').map(d => '<small>'+d+'</small>').join('');
  for (let i=0; i<(start.getDay()+6)%7; i++) days.append(document.createElement('span'));
  for (let d = new Date(start); d.getMonth() === start.getMonth(); d.setDate(d.getDate()+1)) {
    const event = events.find(e => covers(e, d));
    const cell = event ? button(d.getDate(), () => eventDetails(event)) : document.createElement('span');
    cell.textContent = d.getDate();
    if (event) cell.title = event.title;
    if (d.toDateString() === today.toDateString()) cell.className = 'today';
    days.append(cell);
  }
}
$('#prev').onclick = () => { monthOffset--; calendar(); };
$('#next').onclick = () => { monthOffset++; calendar(); };
function closeMenu() {
  $('#side').classList.remove('open');
  $('#menu').setAttribute('aria-expanded',false);
}
$('#menu').onclick = () => $('#menu').setAttribute('aria-expanded',$('#side').classList.toggle('open'));
document.addEventListener('keydown', e => { if(e.key === 'Escape') closeMenu(); });
document.addEventListener('click', e => { if(!e.target.closest('#side,#menu')) closeMenu(); });
function select(key) {
  closeMenu();
  stopPicking();
  if (key === 'articles') {
    location.assign($('.brand').href + 'articles/');
    return;
  }
  if (key === 'box') {
    show('Склад', '<p>Свободно сейчас</p>' + [['Палатки','3 из 5'],['Горелки','4 из 6'],['Ледорубы','8 из 10']].map(([name,n]) => `<p class="row reply">${name}<strong>${n}</strong></p>`).join(''));
    return;
  }
  const forum = key === 'chat' || typeof key === 'number';
  const article = key === 'new-topic' || !!newTopicFromKey(key);
  const archive = archiveFromKey(key);
  const hash = article || archive ? '#' + key : forum ? (key === 'chat' ? '#forum' : '#forum-' + key) :
    key === 'check' ? '#tasks' : typeof key === 'string' && /^(task|video)-/.test(key) ? '#' + key :
    ['channels','calendar','photo','video','members','saved'].includes(key) ? '#' + key : '';
  if (!feed) {
    location.assign($('.brand').href + hash);
    return;
  }
  if (location.hash !== hash) history.pushState(key === 'new-topic' ? {key, from:filter} : {key}, '', location.pathname + location.search + hash);
  if (key !== 'new-topic') closeTopicEditor();
  const previous = taskFromKey(filter);
  filter = key;
  tab = forum ? 'Все темы' : key === 'check' ? taskTab : key === 'channels' ? 'Все' : 'Свежее';
  query.value = '';
  if (key === 'members') {
    tab = 'Все';
    $('#school').value = '';
  }
  query.hidden = !hash || key === 'saved' || key === 'calendar' || article || !!taskFromKey(key) || !!videoFromKey(key);
  $('#feature').hidden = $('#mobileEvents').hidden = key !== 'home';
  const current = archive ? String(archive.channel ?? 'chat') : article ? 'chat' : taskFromKey(key) ? 'check' : videoFromKey(key) ? 'video' : String(key);
  document.querySelectorAll('#side button').forEach(b => b.setAttribute('aria-current', b.dataset.key === current));
  render();
  window.scrollTo(0,0);
  if (key === 'check' && previous) feed.querySelector(`[data-focus="open-${tasks.indexOf(previous)}"]`)?.focus();
}
function navigation(container,key,label,image) {
  const item = button((image ? icon(image) : channelMark(key)) + label, () => select(key));
  item.dataset.key = key;
  $(container).append(item);
}
for (const [key,label] of Object.entries(sections)) {
  if (key !== 'saved') navigation('#sections',key,label,key);
}
navigation('#channels','channels','Все каналы','channels');
channels.forEach((name,i) => navigation('#channels',i,name+'<small></small>'));
$('#saved').dataset.key = 'saved';
$('#saved').onclick = () => select('saved');
function initFeed() {
  $('#school').onchange = render;
  $('#find').onclick = () => {
    query.hidden = !query.hidden;
    $('#feature').hidden = $('#mobileEvents').hidden = !query.hidden || filter !== 'home';
    query.value = '';
    render();
    if (!query.hidden) query.focus();
  };
  query.oninput = render;
  $('#new').onclick = () => {
    if (filter === 'calendar') return eventForm();
    if (filter === 'video' || videoFromKey(filter)) return videoForm();
    if (filter === 'check' || taskFromKey(filter)) return taskForm({});
    select('new-topic');
  };
}
fillEvents();
calendar();
function restoreSection() {
  if (dialog.open) dialog.close();
  const section = location.hash.slice(1);
  if (section === 'forum') return select('chat');
  if (section === 'new-topic' || newTopicFromKey(section)) return select(section);
  // New topics live until a reload, but their addresses stay in the browser history.
  if (section.startsWith('topic-new-')) {
    history.replaceState({key:'chat'}, '', '#forum');
    return select('chat');
  }
  if (section === 'tasks' || section.startsWith('task-')) return select(taskFromKey(section) ? section : 'check');
  if (videoFromKey(section)) return select(section);
  if (section.startsWith('video-')) history.replaceState({key:'video'}, '', '#video');
  if (section === 'video' || section.startsWith('video-')) return restoreVideos();
  if (archiveFromKey(section)) return select(section);
  const category = channels.findIndex((_, i) => section === 'forum-' + i);
  if (category >= 0) return select(category);
  select(['channels','calendar','photo','video','members','saved'].includes(section) ? section : history.state?.key ?? 'home');
}
if (feed) {
  tasks = sampleTasks();
  fillTasks();
  initFeed();
  window.addEventListener('popstate', restoreSection);
  restoreSection();
} else if ($('.settings-page')) {
  updateChannelCounts();
} else if ($('.member-page')) {
  updateChannelCounts();
  $('#sections [data-key="members"]').setAttribute('aria-current', 'true');
} else if ($('.articles')) {
  updateChannelCounts();
  $('#sections [data-key="articles"]').setAttribute('aria-current', 'true');
} else {
  updateChannelCounts();
  $('#sections [data-key="chat"]').setAttribute('aria-current', 'true');
  const topicChannel = $('.thread header nav a:last-child');
  topicChannel.insertAdjacentHTML('afterbegin', channelMark(demoTopic.channel));
  showTopicState();
  document.addEventListener('profile-change', () => showTopicState());
  const authors = $('#all-authors');
  if (authors) authors.onclick = () => {
    const expand = authors.getAttribute('aria-expanded') === 'false';
    authors.setAttribute('aria-expanded', expand);
    authors.textContent = expand ? 'Свернуть' : 'Показать всех';
  };
  document.querySelectorAll('.post-body img[src="/static/demo/5-listnik.jpg"]').forEach(img => {
    if (img.closest('a')) return;
    const zoom = button('', () => show(img.alt || 'Вложение', img.outerHTML));
    zoom.className = 'zoom';
    zoom.setAttribute('aria-label', 'Увеличить фото ' + img.alt);
    img.replaceWith(zoom);
    zoom.append(img);
  });
}
