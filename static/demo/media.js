// Albums and descriptions illustrate how the existing forum archive could be organised.
const albums = [
  {title:'Высокогорье Кавказа', year:2014, kind:'Горы', photos:['valley','ice','summit']},
  {title:'На велосипеде через перевал', year:2013, kind:'Велопоходы', photos:['pass','bike','rest']},
  {title:'Большая вода', year:2012, kind:'Сплавы', photos:['river','rapids','raft']},
  {title:'Скалы Южного Урала', year:2012, kind:'Горы', photos:['ridge','rocks','hill']},
  {title:'По зимней тропе', year:2011, kind:'Зима', photos:['snow','pine','winter']},
  {title:'Лесными дорогами', year:2010, kind:'Велопоходы', photos:['trail','path','forest']}
];

function mediaUrl(id) {
  return $('#media-files').content.querySelector('[data-id="' + id + '"]').src;
}

function renderPhotos() {
  if (tab === 'Свежее') tab = 'Все';
  for (const kind of ['Все', ...new Set(albums.map(album => album.kind))]) {
    $('#tabs').append(button(kind, () => { tab = kind; render(); }, tab === kind));
  }
  const grid = document.createElement('div');
  grid.className = 'collection';
  const search = query.value.trim().toLowerCase();
  for (const album of albums) {
    if (tab !== 'Все' && tab !== album.kind) continue;
    if (![album.title,album.kind,album.year].join(' ').toLowerCase().includes(search)) continue;
    grid.append(button(`
      <span class="cover">
        <img src="${mediaUrl(album.photos[0])}" alt="">
        <span class="badge">${icon('photo')}${album.photos.length}</span>
      </span>
      <strong>${album.title}</strong>
      <small>${album.kind} · ${album.year}</small>
    `, () => openAlbum(album)));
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
