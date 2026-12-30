// Titles, people and comments are illustrative. Every video plays one of the two archive clips.
const videoKinds = ['Лекции', 'Точки', 'Походы и выезды'];
const videoLabels = {'Лекция':'Лекции', 'Точка':'Точки', 'Поход':'Походы и выезды', 'Выезд':'Походы и выезды'};
const videos = [
  {title:'Эльбрус с севера: как мы ходили и что сделали бы иначе', author:'Андрей Соколов', year:2014,
   kind:'Точки', label:'Точка', region:'Кавказ', cover:'summit', duration:'1:12:40', likes:48,
   text:`Рассказ о восхождении с северной стороны: подъезд, акклиматизация, погода и день штурма.
Показываем нитку маршрута по дням и честно разбираем ошибки. Вышли поздно, взяли мало газа и потеряли день на спуске за продуктами.
В конце — ответы на вопросы: сколько стоит поездка, что взять из клубного снаряжения и как готовиться зимой.`,
   why:{author:'Ирина Зорина', text:'Лучший рассказ об акклиматизации, который я слышала в клубе. Посмотрите до того, как планировать первую большую гору.'},
   comments:[
     {author:'Илья Волков', time:'2 дня назад', text:'Спасибо за расчёт газа. Мы в прошлом году ошиблись точно так же.'},
     {author:'Марина Белова', time:'5 дней назад', text:'Можно выложить список снаряжения отдельно?'},
     {author:'Андрей Соколов', time:'4 дня назад', text:'Марина, список добавлю в тему на форуме.'}
   ]},
  {title:'Как развести костёр в сырую погоду', author:'Илья Волков', year:2013,
   kind:'Лекции', label:'Лекция', region:'Южный Урал', cover:'fire', duration:'24:15', likes:63,
   text:`Занятие школы туризма у реки. Всё вокруг мокрое, из инструментов — нож и пила.
Где искать сухие дрова, как сделать стружку и сохранить растопку в рюкзаке. Разбираем три типа костра и показываем, как убрать место после себя.`,
   why:{author:'Павел Котов', text:'После этого занятия я развожу костёр под дождём с одной спички. Почти всегда.'},
   comments:[
     {author:'Елена Миронова', time:'неделю назад', text:'Береста в пакете теперь всегда лежит в клапане рюкзака.'},
     {author:'Сергей Новиков', time:'2 недели назад', text:'Хорошо показано, как укладывать дрова на снег.'}
   ]},
  {title:'На лыжах по зимнему лесу: поход выходного дня', author:'Ольга Ларина', year:2008,
   kind:'Походы и выезды', label:'Поход', region:'Южный Урал', cover:'ski', duration:'18:32', likes:21,
   text:`Два дня на лыжах с ночёвкой в шатре. Тропим по очереди, снега выше колена.
Запись из старого архива клуба, поэтому качество скромное. Зато видно, как мы ходили в 2008 году.`,
   why:{author:'Антон Орлов', text:'Редкие кадры старого состава. Узнайте всех участников!'},
   comments:[{author:'Ирина Зорина', time:'3 дня назад', text:'В красной куртке, кажется, Лёша. Кто идёт вторым?'}]},
  {title:'Лавины: как читать склон и прогноз', author:'Елена Миронова', year:2015,
   kind:'Лекции', label:'Лекция', region:'Кавказ', cover:'ice', duration:'1:34:08', likes:72,
   text:`Почему сходят лавины, какие склоны опасны и что меняется после снегопада и ветра.
Учимся читать прогноз и принимать решение всей группой. Во второй части разбираем поиск с датчиком, щупом и лопатой.
Лекция не заменяет практику. Перед выходом в горы пройдите занятие с инструктором.`,
   why:{author:'Илья Волков', text:'Обязательно для всех, кто идёт в горы зимой. Самое важное — вторая половина, про решения в группе.'},
   comments:[
     {author:'Алексей Климов', time:'вчера', text:'Когда будет практика с датчиками?'},
     {author:'Елена Миронова', time:'вчера', text:'Ждём снега. Дату напишу в календаре клуба.'}
   ]},
  {title:'Крым на велосипеде: горы, море и 600 километров', author:'Марина Белова', year:2013,
   kind:'Точки', label:'Точка', region:'Крым', cover:'pass', duration:'56:21', likes:37,
   text:`Две недели по горным дорогам и вдоль моря. Рассказываем, где брали воду, как искали стоянки и почему изменили маршрут на пятый день.
Есть профиль высот, расходы на человека и список поломок.`,
   why:{author:'Сергей Новиков', text:'Подробно про воду и стоянки. По этому рассказу легко собрать свой маршрут.'},
   comments:[{author:'Павел Котов', time:'месяц назад', text:'Какие покрышки ставили?'},
     {author:'Марина Белова', time:'месяц назад', text:'Обычные полуслики. Два прокола на всю группу.'}]},
  {title:'Осенние скалы: выезд на выходные', author:'Антон Орлов', year:2012,
   kind:'Походы и выезды', label:'Выезд', region:'Южный Урал', cover:'ridge', duration:'12:47', likes:29,
   text:`Короткий фильм о клубном выезде: палатки, скалы, чай из термоса и последние тёплые дни.
Тренировались ставить верхнюю страховку и просто гуляли.`,
   why:{author:'Ольга Ларина', text:'Покажите тем, кто думает, что для первого выезда нужен опыт.'},
   comments:[]},
  {title:'Велорюкзак: что взять и как закрепить', author:'Сергей Новиков', year:2014,
   kind:'Лекции', label:'Лекция', region:'Кавказ', cover:'rest', duration:'41:53', likes:44,
   text:`Собираем велосипед для похода на неделю. Как распределить вес, что положить сверху и чем закрепить коврик.
Сравниваем штаны, рюкзак и сумки на раму. В конце взвешиваем всё, что взяли зря.`,
   why:{author:'Марина Белова', text:'После лекции я убрала из багажа четыре килограмма. На перевале это очень заметно.'},
   comments:[{author:'Ирина Зорина', time:'2 недели назад', text:'Про стяжки вместо резинок — очень полезно.'}]},
  {title:'Переправа с велосипедами на одной лодке', author:'Павел Котов', year:2011,
   kind:'Походы и выезды', label:'Поход', region:'Башкирия', cover:'raft', duration:'9:06', likes:55,
   text:`Моста нет, лодка одна, велосипедов шесть. Показываем, как мы их уложили и сколько рейсов сделали.
Все доплыли, утонула одна кружка.`,
   why:{author:'Андрей Соколов', text:'Девять минут чистого веселья. И хороший пример, как вязать груз.'},
   comments:[{author:'Елена Миронова', time:'4 дня назад', text:'Кружку жалко.'},
     {author:'Антон Орлов', time:'6 дней назад', text:'Это моя кружка. До сих пор помню.'}]},
  {title:'Большая вода: как оценить порог с берега', author:'Алексей Климов', year:2012,
   kind:'Лекции', label:'Лекция', region:'Алтай', cover:'rapids', duration:'1:03:29', likes:33,
   text:`Что смотреть на просмотре порога: линия движения, бочки, прижимы и места для страховки.
Разбираем пять видео прохождений, два из них неудачные. Обсуждаем, когда лучше обнести порог по берегу.`,
   why:{author:'Елена Миронова', text:'Разбор неудачных прохождений учит лучше любого учебника.'},
   comments:[{author:'Илья Волков', time:'3 недели назад', text:'Пример с прижимом на 38-й минуте стоит пересмотреть дважды.'}]},
  {title:'Зимой на велосипеде из Иглино', author:'Ирина Зорина', year:2010,
   kind:'Точки', label:'Точка', region:'Башкирия', cover:'snow', duration:'33:18', likes:26,
   text:`Минус пятнадцать, короткий день и ночёвка в лесу. Рассказ о первом зимнем велопоходе.
Что замерзает первым, как пить на ходу и почему мы взяли две пары перчаток.`,
   why:{author:'Сергей Новиков', text:'Честно о том, что было тяжело. После этого рассказа понятно, хотите ли вы так же.'},
   comments:[{author:'Марина Белова', time:'неделю назад', text:'Термос внутри рюкзака, а не снаружи. Запомнила!'}]},
  {title:'Таганай в инее: два дня на хребте', author:'Илья Волков', year:2014,
   kind:'Походы и выезды', label:'Поход', region:'Южный Урал', cover:'rocks', duration:'15:44', likes:40,
   text:`Первый иней, ветер и ни одного человека на тропе. Идём от приюта к скалам и возвращаемся в темноте.
На карте в описании темы отмечены родники и места для палаток.`,
   why:{author:'Алексей Климов', text:'Красиво снято. И хорошо видно, какая погода там бывает в октябре.'},
   comments:[{author:'Ольга Ларина', time:'месяц назад', text:'Сколько времени заняло возвращение?'},
     {author:'Илья Волков', time:'месяц назад', text:'Три часа с фонарями.'}]},
  {title:'Первый поход: маршрут, еда и вещи на два дня', author:'Ольга Ларина', year:2015,
   kind:'Лекции', label:'Лекция', region:'Южный Урал', cover:'winter', duration:'48:12', likes:81,
   text:`Вводная лекция для новичков. Как выбрать маршрут по силам, посчитать еду и не взять лишнего.
Показываем собранный рюкзак и объясняем, какие вещи можно получить на складе клуба.`,
   why:{author:'Андрей Соколов', text:'Начните с этого видео, если вы в клубе недавно. Оно отвечает на половину вопросов из чата.'},
   comments:[{author:'Павел Котов', time:'5 дней назад', text:'Отправляю ссылку всем новым участникам.'}]}
].map((item, i) => ({...item, key:'video-' + (i + 1), clip:i % 2 ? 'sledClip' : 'skiClip'}));

const videoFromKey = key => videos.find(item => item.key === key);

function videoAvatar(name) {
  const people = [...new Set(videos.map(item => item.author).filter(Boolean))];
  return `<span class="avatar tone${Math.max(0, people.indexOf(name)) % 4}" aria-hidden="true">${escapeText(initials(name))}</span>`;
}

function videoPicture(item) {
  return item.cover ? `<img src="${mediaUrl(item.cover)}" alt=""><span class="duration">${item.duration}</span>`
    : `<span class="no-cover">${icon('video')}</span>`;
}

function videoCover(item) {
  return `<span class="thumb">${videoPicture(item)}</span>`;
}

function videoLink(item, className, html) {
  const link = document.createElement('a');
  link.className = className;
  link.href = '#' + item.key;
  link.innerHTML = html;
  return link;
}

const searchText = value => value.toLowerCase().replaceAll('ё', 'е');

// The Back button returns to the list with the same filter, search and scroll position.
function rememberList(card, key) {
  card.addEventListener('click', () => {
    history.replaceState({key, tab, search:query.value, scroll:window.scrollY}, '');
  });
}

function renderVideos() {
  if (tab === 'Свежее') tab = 'Все';
  for (const kind of ['Все', ...videoKinds]) {
    $('#tabs').append(button(kind, () => { tab = kind; render(); }, tab === kind));
  }
  const search = searchText(query.value.trim());
  const grid = document.createElement('div');
  grid.className = 'video-grid';
  for (const item of videos) {
    if (tab !== 'Все' && tab !== item.kind) continue;
    if (!searchText([item.title, authorName(item), item.label, item.kind, item.year, item.region, item.text].join(' ')).includes(search)) continue;
    const card = videoLink(item, 'video-card', `${videoCover(item)}
      ${videoAvatar(authorName(item))}
      <span class="video-info"><strong>${escapeText(item.title)}</strong>
        <small>${escapeText(authorName(item))}</small><small>${item.label} · ${item.year}</small></span>`);
    rememberList(card, 'video');
    grid.append(card);
  }
  if (grid.childElementCount) feed.append(grid);
  else feed.textContent = 'Ничего не найдено. Попробуйте другую тему или год.';
}

function restoreList(key) {
  const saved = history.state;
  select(key);
  if (!saved?.tab) return;
  tab = saved.tab;
  query.value = saved.search;
  render();
  window.scrollTo(0, saved.scroll);
}

function videoForm() {
  asMember(() => {
    show('Добавить видео', `<form id="video-form">
      <label for="video-url">Ссылка на видео</label>
      <input id="video-url" name="url" required inputmode="url" placeholder="YouTube, VK Видео или RuTube" autocomplete="off">
      <label for="video-title">Название</label>
      <input id="video-title" name="title" required maxlength="100" pattern=".*\\S.*" placeholder="Например, сплав по реке Белой" autocomplete="off">
      <div class="fields">
        <div><label for="video-kind">Тип</label><select id="video-kind" name="kind">
          ${Object.keys(videoLabels).map(label => `<option>${label}</option>`).join('')}</select></div>
        <div><label for="video-year">Год</label><input id="video-year" name="year" type="number" required min="1950" max="${today.getFullYear()}" value="${today.getFullYear()}"></div>
      </div>
      <label for="video-region">Регион (если нужен)</label>
      <input id="video-region" name="region" maxlength="60" placeholder="Например, Южный Урал" autocomplete="off">
      <label for="video-info">Описание</label>
      <textarea id="video-info" name="info" maxlength="2000" placeholder="О чём видео, кто участвовал"></textarea>
      <label for="video-why">Почему стоит посмотреть</label>
      <input id="video-why" name="why" maxlength="300" placeholder="Одно-два предложения для других участников" autocomplete="off">
      <p class="note">Деморежим. Видео видно только вам до обновления страницы.</p>
      <button class="primary">Добавить видео</button></form>`);
    const form = $('#video-form');
    const {url, title, kind, year, region, info, why} = form.elements;
    url.oninput = () => url.setCustomValidity('');
    url.focus();
    form.onsubmit = event => {
      event.preventDefault();
      const link = normalizeLink(url.value);
      if (!/^https?:/i.test(link)) {
        url.setCustomValidity('Введите адрес страницы с видео.');
        url.reportValidity();
        return;
      }
      const item = {mine:true, key:'video-' + (videos.length + 1), url:link, title:title.value.trim(),
        kind:videoLabels[kind.value], label:kind.value, year:Number(year.value), region:region.value.trim(),
        text:info.value.trim(), why:why.value.trim() && {mine:true, text:why.value.trim()}, likes:0, comments:[]};
      videos.unshift(item);
      dialog.close();
      select(item.key);
    };
  });
}

function renderVideo(item) {
  const page = document.createElement('div');
  page.className = 'watch';
  page.dataset.key = item.key;
  page.innerHTML = `
    <div class="screen">
      <div class="player">${item.url ? `<a href="${escapeText(item.url).replaceAll('"', '&quot;')}" target="_blank" rel="noopener noreferrer" aria-label="Смотреть на другом сайте">` : '<button aria-label="Смотреть">'}
        ${videoPicture(item)}
        <span class="start"><svg aria-hidden="true" viewBox="0 0 24 24"><path d="M8 5v14l11-7Z"/></svg></span>
      ${item.url ? '</a>' : '</button>'}</div>
      <small class="clip-note">${item.url ? 'Видео откроется на сайте ' + escapeText(new URL(item.url).hostname.replace(/^www\./, '')) : 'Демо-ролик, без звука'}</small>
    </div>
    <div class="watch-main">
      <h2 class="watch-title">${escapeText(item.title)}</h2>
      <div class="watch-bar">
        <div class="watch-author"></div>
        <div class="watch-actions">
          <button class="pill" data-action="like" aria-label="Нравится"></button>
          <button class="pill" data-action="share" aria-live="polite"></button>
          <button class="pill" data-action="save"></button>
        </div>
      </div>
      <div class="about">
        <strong>${[item.year, item.label, escapeText(item.region)].filter(Boolean).join(' · ')}</strong>
        <p id="video-text">${escapeText(item.text)}</p>
        ${item.mine ? '' : `<a href="${demoTopic.url}" hidden>${icon('chat')}Обсуждение на форуме</a>`}
        <button aria-expanded="false" aria-controls="video-text">Ещё</button>
      </div>
      ${item.why ? '<section class="why"><h3>Почему стоит посмотреть</h3><div></div></section>' : ''}
      ${commentsHtml}
    </div>
    <aside class="next-videos" aria-label="Другие видео"><div class="chips"></div><div class="next-list"></div></aside>`;
  const find = selector => page.querySelector(selector);

  if (!item.url) find('.player button').onclick = () => {
    const video = document.createElement('video');
    Object.assign(video, {controls:true, autoplay:true, playsInline:true, poster:mediaUrl(item.cover), src:mediaUrl(item.clip)});
    find('.player').replaceChildren(video);
    video.focus();
  };

  const like = find('[data-action=like]');
  const share = find('[data-action=share]');
  const save = find('[data-action=save]');
  function refresh() {
    like.innerHTML = icon('like') + (item.likes + Number(!!item.liked));
    like.setAttribute('aria-pressed', !!item.liked);
    save.innerHTML = icon('bookmark') + (item.saved ? 'Сохранено' : 'Сохранить');
    save.setAttribute('aria-pressed', !!item.saved);
  }
  like.onclick = () => { item.liked = !item.liked; refresh(); };
  save.onclick = () => { item.saved = !item.saved; refresh(); };
  refresh();

  setUpShare(share, icon('share') + 'Поделиться', 'Ссылка на видео');

  const more = find('.about button');
  more.onclick = () => {
    const open = find('.about').classList.toggle('open');
    more.textContent = open ? 'Свернуть' : 'Ещё';
    more.setAttribute('aria-expanded', open);
    if (!item.mine) find('.about a').hidden = !open;
  };

  setUpComments(page, (text, reset) => {
    item.comments.unshift({mine:true, time:'только что', text});
    reset();
    renderVideoPeople(page, item);
  });

  const related = other => other.kind === item.kind || !!item.region && other.region === item.region;
  const others = videos.filter(other => other !== item).sort((a, b) => related(b) - related(a));
  function renderNext(label) {
    find('.chips').replaceChildren(...['Все', 'Похожие'].map(name => button(name, () => {
      renderNext(name);
      find('.chips [aria-current]').focus();
    }, name === label)));
    find('.next-list').replaceChildren(...others.filter(other => label === 'Все' || related(other)).map(other =>
      videoLink(other, 'next-card', `${videoCover(other)}<span class="video-info"><strong>${escapeText(other.title)}</strong>
        <small>${escapeText(authorName(other))}</small><small>${other.label} · ${other.year}</small></span>`)));
  }
  renderNext('Все');
  renderVideoPeople(page, item);
  feed.append(page);
  const text = find('.about p');
  more.hidden = item.mine && text.scrollHeight <= text.clientHeight;
}

function renderVideoPeople(page, item) {
  const author = authorName(item);
  page.querySelector('.watch-author').innerHTML = `${videoAvatar(author)}<span><strong>${escapeText(author)}</strong><small>Участник клуба</small></span>`;
  if (item.why) {
    const name = authorName(item.why);
    page.querySelector('.why div').innerHTML = `${videoAvatar(name)}<p><strong>${escapeText(name)}</strong>${escapeText(item.why.text)}</p>`;
  }
  renderComments(page, item);
}

function setUpShare(share, label, title) {
  let timer;
  share.reset = () => {
    clearTimeout(timer);
    share.innerHTML = label;
  };
  share.reset();
  share.onclick = async () => {
    try {
      await navigator.clipboard.writeText(location.href);
    } catch {
      show(title, `<input readonly aria-label="${title}">`);
      const field = $('#content input');
      field.value = location.href;
      field.select();
      return;
    }
    share.innerHTML = icon('tick') + 'Ссылка скопирована';
    clearTimeout(timer);
    timer = setTimeout(share.reset, 2000);
  };
}

const commentsHtml = `<section class="remarks">
  <h3></h3>
  <form><span class="me"></span>
    <textarea rows="1" required placeholder="Введите комментарий…" aria-label="Комментарий"></textarea>
    <div class="send" hidden><button type="button" class="pill">Отмена</button><button class="pill">Отправить</button></div>
  </form>
  <div class="remark-list"></div>
</section>`;

function setUpComments(page, add) {
  const form = page.querySelector('.remarks form');
  const field = form.querySelector('textarea');
  const send = form.querySelector('.send');
  function fit() {
    field.style.height = 'auto';
    field.style.height = field.scrollHeight + 'px';
  }
  function reset() {
    form.reset();
    fit();
    send.hidden = true;
  }
  field.onfocus = () => { send.hidden = false; };
  field.oninput = fit;
  send.querySelector('[type=button]').onclick = reset;
  form.onsubmit = event => {
    event.preventDefault();
    const text = field.value.trim();
    if (!text) return;
    add(text, reset);
  };
}

function renderComments(page, item) {
  const count = item.comments.length;
  const word = {one:'комментарий', few:'комментария'}[new Intl.PluralRules('ru').select(count)] || 'комментариев';
  page.querySelector('.remarks h3').textContent = count + ' ' + word;
  page.querySelector('.me').innerHTML = videoAvatar(authorName({mine:true}));
  page.querySelector('.remark-list').innerHTML = item.comments.map(comment => {
    const name = authorName(comment);
    return `<div class="remark">${videoAvatar(name)}<div><strong>${escapeText(name)}</strong> <time>${comment.time}</time>
      <p>${escapeText(comment.text)}</p></div></div>`;
  }).join('');
}
