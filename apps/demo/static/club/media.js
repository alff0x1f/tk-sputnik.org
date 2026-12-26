// Albums and descriptions illustrate how the existing forum archive could be organised.
const albums = [
  {title:'Высокогорье Кавказа', year:2014, kind:'Горы', photos:['valley','ice','summit']},
  {title:'На велосипеде через перевал', year:2013, kind:'Велопоходы', photos:['pass','bike','rest']},
  {title:'Большая вода', year:2012, kind:'Сплавы', photos:['river','rapids','raft']},
  {title:'Скалы Южного Урала', year:2012, kind:'Горы', photos:['ridge','rocks','hill']},
  {title:'По зимней тропе', year:2011, kind:'Зима', photos:['snow','pine','winter']},
  {title:'Лесными дорогами', year:2010, kind:'Велопоходы', photos:['trail','path','forest']}
];
const videos = [
  {title:'На лыжах по зимнему лесу', year:2008, kind:'Из архива', cover:'ski', duration:'0:07',
   text:'Короткий фрагмент лыжного похода из архива форума.'},
  {title:'Как читать карту маршрута', year:2014, kind:'Лекции', cover:'map',
   text:'На примере похода выходного дня разбираем условные обозначения, рельеф и контрольные точки.'},
  {title:'Велопоход по Южному Уралу', year:2013, kind:'Отчёты', cover:'trail',
   text:'Участники показывают фотографии с маршрута и рассказывают, почему пришлось менять нитку похода.'},
  {title:'Зимние забавы клуба', year:2009, kind:'Из архива', cover:'sled', duration:'0:08',
   text:'Зимняя встреча клуба. Фрагмент из архива форума.'},
  {title:'Вечер у костра', year:2012, kind:'Отчёты', cover:'fire',
   text:'Дневник похода по Уралу. Последняя стоянка у реки и рассказы участников.'},
  {title:'Перевалы и ледники Кавказа', year:2011, kind:'Лекции', cover:'ice',
   text:'Обзор горных маршрутов клуба и фотографии перевалов из нескольких экспедиций.'}
];

function mediaUrl(id) {
  return $('#media-files').content.querySelector('[data-id="' + id + '"]').src;
}

function renderMedia(section) {
  const photos = section === 'photo';
  const items = photos ? albums : videos;
  const tabs = $('#tabs');
  const kinds = [...new Set(items.map(item => item.kind))];
  if (tab === 'Свежее') tab = 'Все';
  for (const kind of ['Все', ...kinds]) {
    tabs.append(button(kind, () => { tab = kind; render(); }, tab === kind));
  }
  const grid = document.createElement('div');
  grid.className = 'collection ' + section;
  const search = query.value.trim().toLowerCase();
  for (const item of items) {
    if (tab !== 'Все' && tab !== item.kind) continue;
    if (![item.title,item.kind,item.year,item.text].join(' ').toLowerCase().includes(search)) continue;
    const cover = photos ? item.photos[0] : item.cover;
    const label = photos ? icon('photo') + item.photos.length : item.duration || 'Только описание';
    const card = button(`
      <span class="cover">
        <img src="${mediaUrl(cover)}" alt="">
        <span class="badge">${label}</span>
        ${item.duration ? '<span class="play">▶</span>' : ''}
      </span>
      <strong>${item.title}</strong>
      <small>${item.kind} · ${item.year}</small>
    `, () => photos ? openAlbum(item) : openVideo(item));
    grid.append(card);
  }
  if (grid.childElementCount) feed.append(grid);
  else feed.textContent = 'Ничего не найдено. Попробуйте другую тему или год.';
}

function openAlbum(album) {
  show(album.title, `<div class="viewer">
    <img alt="">
    <div class="row">
      <button aria-label="Предыдущее фото">${icon('left')}</button>
      <span aria-live="polite"></span>
      <button aria-label="Следующее фото">${icon('right')}</button>
    </div>
    <div class="strip"></div>
  </div>`);
  const viewer = $('.viewer');
  const photos = album.photos;
  let index = 0;
  function display(i) {
    index = (i + photos.length) % photos.length;
    const image = viewer.querySelector('img');
    image.src = mediaUrl(photos[index]);
    image.alt = album.title + ', фото ' + (index + 1);
    viewer.querySelector('.row span').textContent = (index + 1) + ' из ' + photos.length;
    viewer.querySelectorAll('.strip button').forEach((el,j) => el.setAttribute('aria-current', j === index));
  }
  photos.forEach((id,i) => {
    $('.strip').append(button(`<img src="${mediaUrl(id)}" alt="Фото ${i+1}">`, () => display(i)));
  });
  const [prev,next] = viewer.querySelectorAll('.row button');
  prev.onclick = () => display(index-1);
  next.onclick = () => display(index+1);
  dialog.onkeydown = event => {
    if (event.key === 'ArrowLeft') prev.click();
    if (event.key === 'ArrowRight') next.click();
  };
  dialog.addEventListener('close', () => { dialog.onkeydown = null; }, {once:true});
  display(0);
}

function openVideo(item) {
  const poster = mediaUrl(item.cover);
  const player = item.duration
    ? `<video controls playsinline autoplay poster="${poster}" src="${mediaUrl(item.cover+'Clip')}"></video>`
    : `<img src="${poster}" alt="">`;
  show(item.title, `<div class="screen">${player}</div><p>${item.text}</p>
    <small>${item.kind} · ${item.year} · ${item.duration ? 'Без звука' : 'В демо доступно только описание'}</small>`);
  const video = dialog.querySelector('video');
  if (video) dialog.addEventListener('close', () => video.pause(), {once:true});
}
