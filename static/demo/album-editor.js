const albumPhotoLimit = 200;
const largeSide = 1600;
const smallSide = 480;

let albumEditor = null;
let newAlbumCount = 0;

const exifDate = /^(\d{4}):(\d\d):(\d\d) \d\d:\d\d:\d\d/;

// Reads the camera time from the Exif block of a JPEG file, as «2012:06:10 14:05:00». Any damage means no date.
async function photoTime(file) {
  const read = async (from, size) => new DataView(await file.slice(from, from + size).arrayBuffer());
  try {
    if ((await read(0, 2)).getUint16(0) !== 0xffd8) return '';
    for (let from = 2; from < file.size;) {
      const head = await read(from, 4);
      const marker = head.getUint16(0);
      if (marker === 0xffff) {
        from++;
        continue;
      }
      // The picture itself starts here, and the blocks before it are over.
      if (marker >> 8 !== 0xff || marker === 0xffda) return '';
      const size = head.getUint16(2);
      if (marker === 0xffe1) {
        const block = await read(from + 4, size - 2);
        if (block.getUint32(0) === 0x45786966) return exifTime(new DataView(block.buffer, 6));
      }
      from += size + 2;
    }
  } catch { /* The block is damaged. */ }
  return '';
}

function exifTime(tiff) {
  const little = tiff.getUint16(0) === 0x4949;
  const find = (directory, tag) => {
    const count = tiff.getUint16(directory, little);
    for (let i = 0; i < count; i++) {
      const entry = directory + 2 + i * 12;
      if (tiff.getUint16(entry, little) === tag) return tiff.getUint32(entry + 8, little);
    }
    return 0;
  };
  const details = find(tiff.getUint32(4, little), 0x8769);
  const place = details && find(details, 0x9003);
  if (!place) return '';
  const time = String.fromCharCode(...Array.from({length:19}, (_, i) => tiff.getUint8(place + i)));
  const [, year, month, day] = exifDate.exec(time) || [];
  const date = new Date(Date.UTC(year, month - 1, day));
  // A camera without a set clock writes zeros.
  const real = Number(year) > 0 && date.getUTCMonth() === month - 1 && date.getUTCDate() === Number(day);
  return real ? time : '';
}

const timeDate = time => time.slice(0, 10).replaceAll(':', '-');

function photoDates(first, last) {
  const [from, to] = [first, last].map(date => new Date(date + 'T00:00'));
  const year = date => ' ' + date.getFullYear();
  if (first === last) return dayMonth(to) + year(to);
  if (first.slice(0, 7) === last.slice(0, 7)) return from.getDate() + '–' + dayMonth(to) + year(to);
  return dayMonth(from) + (first.slice(0, 4) === last.slice(0, 4) ? '' : year(from)) + ' – ' + dayMonth(to) + year(to);
}

function photoCopy(source, side) {
  const scale = Math.min(1, side / Math.max(source.width, source.height));
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(1, Math.round(source.width * scale));
  canvas.height = Math.max(1, Math.round(source.height * scale));
  const context = canvas.getContext('2d');
  // JPEG has no transparency, and without this it becomes black.
  context.fillStyle = 'white';
  context.fillRect(0, 0, canvas.width, canvas.height);
  context.imageSmoothingQuality = 'high';
  context.drawImage(source, 0, 0, canvas.width, canvas.height);
  return canvas;
}

async function jpegBlob(canvas) {
  const blob = await new Promise(resolve => canvas.toBlob(resolve, 'image/jpeg', .85));
  if (!blob) throw new Error('Cannot encode the photo');
  return blob;
}

// A new file from a canvas has the correct rotation and no metadata.
async function photoCopies(file) {
  const bitmap = await createImageBitmap(file);
  const canvas = photoCopy(bitmap, largeSide);
  bitmap.close();
  const {width, height} = canvas;
  const large = await jpegBlob(canvas);
  const small = await jpegBlob(photoCopy(canvas, smallSide));
  return {width, height, large, small};
}

// The draft has the record «album» with the text and the order, and a record of its own for each photo.
// They share the store with the topic draft, because a new store needs a new version of the database.
const photoKey = id => 'album-photo/' + id;
const photoKeys = () => IDBKeyRange.bound(photoKey(''), photoKey('\uffff'));

async function readAlbumDraft() {
  const draft = await draftStore('readonly', store => store.get('album'));
  const files = await draftStore('readonly', store => store.getAll(photoKeys()));
  return {draft, files};
}

const deleteAlbumDraft = () => draftStore('readwrite', store => {
  store.delete('album');
  return store.delete(photoKeys());
});

function albumEditorHtml() {
  return `<div class="album-editor">
    <div class="album-editor-top"><a class="album-back" href="#photo">${icon('left')}Все альбомы</a></div>
    <label for="album-title">Название</label>
    <input id="album-title" maxlength="${titleLimit}" placeholder="Например, на Иремель за три дня" autocomplete="off" aria-describedby="album-title-error">
    <p class="field-error" id="album-title-error" role="alert"></p>
    <div class="fields">
      <div><label for="album-place">Место</label>
        <input id="album-place" placeholder="Белорецк – Иремель – Кропачево" autocomplete="off"></div>
      <div><label for="album-dates">Даты</label>
        <input id="album-dates" placeholder="Возьмём из фотографий" autocomplete="off"></div>
      <div><label for="album-kind">Тип</label>
        <select id="album-kind">${albumKinds.map(kind => `<option>${kind}</option>`).join('')}</select></div>
      <div><label for="album-members">Участники</label>
        <input id="album-members" placeholder="Имена через запятую" autocomplete="off"></div>
    </div>
    <label for="album-text">Описание</label>
    <textarea id="album-text" rows="3" placeholder="Коротко о походе"></textarea>
    <button type="button" class="album-drop" aria-describedby="album-photo-error">${icon('photo')}<span><strong>Выберите фото или перетащите их сюда</strong>
      <small>JPEG, PNG или WebP, до ${albumPhotoLimit} фото. Разложим их по дням.</small></span></button>
    <p class="field-error" id="album-photo-error" role="alert"></p>
    <p class="note">В длинных разделах сначала видны первые ${visiblePhotos(Infinity, false)} фото. Поставьте лучшие в начало.</p>
    <div class="album-sections"></div>
    <button type="button" class="add-section">${icon('plus')}Раздел</button>
    <div class="editor-panel">
      <p class="field-error" id="album-draft-error" role="alert"></p>
      <div class="album-marks" role="group" aria-label="Выбранные фото" hidden>
        <div><strong role="status"></strong><button type="button" data-action="clear">Снять выбор</button></div>
        <label><span>Подпись</span><input maxlength="200" placeholder="Что на фото" autocomplete="off"></label>
        <div class="mark-actions">
          <button type="button" data-action="move">В другой раздел</button>
          <button type="button" data-action="earlier">${icon('left')}Раньше</button>
          <button type="button" data-action="later">Позже${icon('right')}</button>
          <button type="button" data-action="split">Начать новый раздел отсюда</button>
          <button type="button" data-action="cover"></button>
          <button type="button" data-action="delete">Удалить</button>
        </div>
      </div>
      <div class="album-rejected" role="alert" hidden></div>
      <div class="album-progress" hidden><progress aria-label="Обработка фото"></progress><span></span></div>
      <div class="editor-actions">
        <button type="button" id="drop-album" hidden>Удалить черновик</button>
        <small>Альбом виден только вам до обновления страницы. <span role="status"></span></small>
        <button type="button" class="primary" id="publish-album">Опубликовать</button>
      </div>
    </div>
    <input type="file" accept="${photoTypes.join()}" multiple hidden>
  </div>`;
}

function closeAlbumEditor() {
  albumEditor?.close();
}

function confirmDelete(heading, text, action) {
  show(heading, `<p>${text}</p>
    <div class="editor-actions"><button type="button">Оставить</button><button type="button" class="primary">Удалить</button></div>`);
  const [keep, remove] = $('#content').querySelectorAll('button');
  keep.onclick = () => dialog.close();
  remove.onclick = () => {
    dialog.close();
    action();
  };
}

async function openAlbumEditor() {
  const session = {close() { if (albumEditor === session) albumEditor = null; }};
  albumEditor = session;
  let saved = null;
  try {
    saved = await readAlbumDraft();
  } catch { /* The editor works without a draft and says so. */ }
  if (albumEditor === session) showAlbumEditor(session, saved);
}

function showAlbumEditor(session, saved) {
  feed.innerHTML = albumEditorHtml();
  const root = $('.album-editor');
  const find = selector => root.querySelector(selector);
  const fields = Object.fromEntries(['title', 'place', 'dates', 'kind', 'members', 'text'].map(name => [name, $('#album-' + name)]));
  const files = find('input[type=file]');
  const drop = find('.album-drop');
  const list = find('.album-sections');
  const publish = $('#publish-album');
  const events = new AbortController();
  const {signal} = events;
  // A section: {title, text, date, undated, photos}. The title is null until the author changes it.
  const sections = [];
  const marked = new Set();
  // The author selected these photos for the cover, the large one first.
  let cover = [];
  let datesChanged = false;
  let published = false;
  let pickSection = null;

  // The numbers of the photos that have a record in the draft.
  const stored = new Set(saved?.files.map(({id}) => id));
  let dirty = false;
  let refused = !saved;
  let timer = 0;

  session.close = close;
  const isOpen = () => albumEditor === session;
  const allPhotos = () => sections.flatMap(section => section.photos);

  function close() {
    if (!isOpen()) return;
    if (dirty) saveDraft();
    albumEditor = null;
    clearTimeout(timer);
    events.abort();
    document.documentElement.style.scrollPaddingBottom = '';
    if (!published) for (const photo of allPhotos()) URL.revokeObjectURL(photo.url);
    feed.replaceChildren();
  }

  function sectionTitle(section) {
    if (section.title !== null) return section.title;
    if (section.undated) return 'Без даты';
    const first = sections.map(({date}) => date).filter(Boolean).sort()[0];
    return 'День ' + (dayDistance(new Date(first), new Date(section.date)) + 1);
  }

  function fitText(area) {
    area.style.height = 'auto';
    area.style.height = area.scrollHeight + area.offsetHeight - area.clientHeight + 'px';
  }

  function addSection(values, index = sections.length) {
    const section = {title:null, text:'', date:'', undated:false, photos:[], ...values};
    const el = document.createElement('section');
    el.className = 'album-section';
    el.innerHTML = `<div class="section-head">
        <input class="section-title" placeholder="Название раздела" aria-label="Название раздела" autocomplete="off">
        <div class="section-menu"><button type="button" aria-label="Действия с разделом" aria-expanded="false">${icon('more')}</button>
          <div hidden><button type="button">Выше</button><button type="button">Ниже</button><button type="button">Удалить</button></div></div>
      </div>
      <textarea rows="1" maxlength="5000" placeholder="Текст раздела, если нужен" aria-label="Текст раздела"></textarea>
      <div class="section-photos"></div>
      <button type="button" class="add-photos">${icon('plus')}Фото</button>`;
    section.el = el;
    const [title, area] = [el.querySelector('input'), el.querySelector('textarea')];
    title.oninput = () => {
      section.title = title.value;
      changed();
    };
    area.value = section.text;
    area.oninput = () => {
      section.text = area.value;
      fitText(area);
      changed();
    };
    const [toggle, up, down, remove] = el.querySelectorAll('.section-menu button');
    toggle.onclick = () => {
      const open = toggle.getAttribute('aria-expanded') === 'false';
      closeMenus();
      toggle.setAttribute('aria-expanded', open);
      toggle.nextElementSibling.hidden = !open;
      if (open) [up, down, remove].find(item => !item.disabled).focus();
    };
    const move = step => {
      const from = sections.indexOf(section);
      sections.splice(from, 1);
      sections.splice(from + step, 0, section);
      closeMenus();
      arrange();
      toggle.focus();
      changed();
    };
    up.onclick = () => move(-1);
    down.onclick = () => move(1);
    remove.onclick = () => {
      closeMenus();
      toggle.focus();
      if (!section.photos.length && !section.text.trim()) return removeSection(section);
      confirmDelete('Удалить раздел?', 'Фото и текст раздела пропадут.', () => removeSection(section));
    };
    el.querySelector('.add-photos').onclick = () => pickFiles(section);
    sections.splice(index, 0, section);
    return section;
  }

  function closeMenus() {
    for (const toggle of root.querySelectorAll('.section-menu>[aria-expanded=true]')) {
      toggle.setAttribute('aria-expanded', false);
      toggle.nextElementSibling.hidden = true;
    }
  }

  function removeSection(section) {
    const index = sections.indexOf(section);
    if (index < 0) return;
    sections.splice(index, 1);
    section.photos.forEach(forgetPhoto);
    arrange();
    showMarks();
    (sections[index] || sections[index - 1])?.el.querySelector('.section-menu button').focus();
    if (!sections.length) find('.add-section').focus();
    changed();
  }

  function forgetPhoto(photo) {
    URL.revokeObjectURL(photo.url);
    marked.delete(photo);
    cover = cover.filter(item => item !== photo);
  }

  function setChildren(parent, children) {
    const stay = new Set(children);
    for (const child of [...parent.children]) if (!stay.has(child)) child.remove();
    children.forEach((child, i) => {
      if (parent.children[i] !== child) parent.insertBefore(child, parent.children[i] || null);
    });
  }

  // Makes the page show the current sections and photos. Elements that did not move stay as they are.
  function arrange() {
    const focused = document.activeElement;
    setChildren(list, sections.map(section => section.el));
    let number = 0;
    sections.forEach((section, i) => {
      const title = section.el.querySelector('.section-title');
      if (title.value !== sectionTitle(section)) title.value = sectionTitle(section);
      const [, up, down] = section.el.querySelectorAll('.section-menu button');
      up.disabled = i === 0;
      down.disabled = i === sections.length - 1;
      setChildren(section.el.querySelector('.section-photos'), section.photos.map(photo => photo.el));
      for (const photo of section.photos) {
        const label = 'Фото ' + ++number + (photo.caption ? '. ' + photo.caption : '');
        if (photo.image.alt !== label) photo.image.alt = label;
        const place = cover.indexOf(photo) + 1;
        photo.badge.textContent = place ? 'Обложка ' + place : '';
      }
    });
    // An element loses the focus when it moves.
    if (focused !== document.activeElement && root.contains(focused)) focused.focus({preventScroll:true});
    if (!datesChanged) {
      const dates = allPhotos().map(photo => photo.time).filter(Boolean).map(timeDate).sort();
      fields.dates.value = dates.length ? photoDates(dates[0], dates.at(-1)) : '';
    }
  }

  function isEmpty() {
    return !sections.length && fields.kind.value === albumKinds[0] &&
      !['title', 'place', 'dates', 'members', 'text'].some(name => fields[name].value.trim());
  }

  function changed() {
    dirty = true;
    $('#drop-album').hidden = isEmpty();
    showStatus('Сохраняем…');
    clearTimeout(timer);
    timer = setTimeout(saveDraft, 1000);
  }

  function showStatus(message) {
    find('.editor-actions [role=status]').textContent = message;
  }

  function showRefused() {
    showStatus('');
    $('#album-draft-error').textContent = refused ? 'Черновик не сохранён' : '';
  }

  function draftData() {
    return {
      ...Object.fromEntries(Object.entries(fields).map(([name, field]) => [name, field.value])),
      datesChanged, cover:cover.map(photo => photo.id),
      sections:sections.map(({title, text, date, undated, photos}) => ({title, text, date, undated,
        photos:photos.map(({id, width, height, time, caption}) => ({id, width, height, time, caption}))}))
    };
  }

  // Writes only the photos that have no record yet, and removes the records of the deleted photos.
  function saveDraft() {
    clearTimeout(timer);
    dirty = false;
    const empty = isEmpty();
    const data = draftData();
    const photos = allPhotos();
    const ids = new Set(photos.map(({id}) => id));
    let added = [];
    let removed = [];
    draftStore('readwrite', store => {
      added = photos.filter(({id}) => !stored.has(id));
      removed = [...stored].filter(id => !ids.has(id));
      for (const {id, small, large} of added) store.put({id, small, large}, photoKey(id));
      for (const id of removed) store.delete(photoKey(id));
      return empty ? store.delete('album') : store.put(data, 'album');
    }).then(() => {
      for (const {id} of added) stored.add(id);
      for (const id of removed) stored.delete(id);
      refused = false;
    }, () => {
      refused = true;
    }).then(() => {
      if (!isOpen()) return;
      showRefused();
      if (!refused) showStatus(dirty ? 'Сохраняем…' : empty ? '' : 'Черновик сохранён');
    });
  }

  function discardDraft() {
    clearTimeout(timer);
    dirty = false;
    deleteAlbumDraft().catch(() => {});
  }

  function restoreDraft({draft, files}) {
    const blobs = new Map(files.map(file => [file.id, file]));
    const photos = new Map();
    if (draft) {
      for (const [name, field] of Object.entries(fields)) field.value = draft[name];
      datesChanged = draft.datesChanged;
      for (const section of draft.sections) {
        const found = section.photos.filter(({id}) => blobs.has(id)).map(photo => createPhoto({...blobs.get(photo.id), ...photo}));
        for (const photo of found) photos.set(photo.id, photo);
        addSection({...section, photos:found});
      }
      cover = draft.cover.map(id => photos.get(id)).filter(Boolean);
      arrange();
      root.querySelectorAll('textarea').forEach(fitText);
      $('#drop-album').hidden = false;
      showStatus('Черновик сохранён');
    }
    // A photo without a place in the album must not take space in the browser.
    if (files.length > photos.size) saveDraft();
  }

  function createPhoto(values) {
    const photo = {...values, url:URL.createObjectURL(values.small)};
    photo.el = document.createElement('label');
    photo.el.className = 'shot';
    photo.el.draggable = true;
    photo.el.innerHTML = `<input type="checkbox"><img draggable="false"><span class="shot-mark">${icon('tick')}</span><small></small>`;
    [photo.box, photo.image, , photo.badge] = photo.el.children;
    photo.image.src = photo.url;
    photo.box.onchange = () => {
      if (photo.box.checked) marked.add(photo);
      else marked.delete(photo);
      showMarks();
      // The panel grows, and must not cover the photo.
      photo.el.scrollIntoView({block:'nearest'});
    };
    photo.el.ondragstart = event => {
      dragged = marked.has(photo) ? markedPhotos() : [photo];
      event.dataTransfer.effectAllowed = 'move';
      // Firefox starts no drag without data, and a text field must not accept it.
      event.dataTransfer.setData('application/x-club-photo', '');
      for (const {el} of dragged) el.classList.add('dragged');
    };
    photo.el.ondragend = () => {
      for (const {el} of dragged) el.classList.remove('dragged');
      dragged = [];
      showDropPlace();
    };
    return photo;
  }

  const panel = find('.editor-panel');
  const marks = find('.album-marks');
  const caption = marks.querySelector('input');
  const markAction = name => marks.querySelector(`[data-action=${name}]`);
  const markedPhotos = () => allPhotos().filter(photo => marked.has(photo));
  const sectionOf = photo => sections.find(section => section.photos.includes(photo));

  function showMarks() {
    const [photo] = marked;
    const single = marked.size === 1;
    marks.hidden = !marked.size;
    find('.editor-actions').hidden = !!marked.size;
    marks.querySelector('strong').textContent = 'Выбрано: ' + marked.size;
    caption.parentElement.hidden = markAction('split').hidden = markAction('cover').hidden = !single;
    if (single) {
      caption.value = photo.caption;
      const chosen = cover.includes(photo);
      markAction('cover').disabled = !chosen && cover.length === 3;
      markAction('cover').textContent = chosen ? 'Убрать с обложки' : cover.length === 3 ? 'На обложке уже 3 фото' : 'На обложку';
    }
    showScrollPadding();
  }

  // The browser scrolls to a focused field, and the panel must not cover it.
  function showScrollPadding() {
    if (isOpen()) document.documentElement.style.scrollPaddingBottom = panel.offsetHeight + 12 + 'px';
  }

  function clearMarks() {
    for (const photo of marked) photo.box.checked = false;
    marked.clear();
    showMarks();
  }

  // The photo that keeps the place of the focus after the marked ones leave.
  function nearMarked() {
    const photos = allPhotos();
    const last = photos.findLastIndex(photo => marked.has(photo));
    return photos[last + 1] || photos.findLast(photo => !marked.has(photo));
  }

  function focusPhoto(photo) {
    (photo ? photo.box : drop).focus({preventScroll:!!photo});
  }

  // Puts the photos before another photo of the section, or at its end.
  function movePhotos(moved, section, before) {
    for (const item of sections) item.photos = item.photos.filter(photo => !moved.includes(photo));
    section.photos.splice(before ? section.photos.indexOf(before) : section.photos.length, 0, ...moved);
    for (const photo of moved) photo.batch = null;
    arrange();
    changed();
  }

  function shiftMarked(step) {
    for (const {photos} of sections) {
      const order = photos.map((_, i) => i);
      if (step > 0) order.reverse();
      for (const i of order) {
        const other = photos[i + step];
        if (!marked.has(photos[i]) || !other || marked.has(other)) continue;
        photos[i].batch = null;
        [photos[i], photos[i + step]] = [other, photos[i]];
      }
    }
    arrange();
    if (marked.size === 1) [...marked][0].el.scrollIntoView({block:'nearest'});
    changed();
  }

  const markActions = {
    clear() {
      const [photo] = marked;
      clearMarks();
      focusPhoto(photo);
    },
    move() {
      show('В какой раздел?', '<div class="section-choice"></div>');
      $('.section-choice').append(...sections.map(section => {
        return button(`<span>${escapeText(sectionTitle(section).trim() || 'Без названия')}</span><small>${section.photos.length} фото</small>`, () => {
          const near = nearMarked();
          const moved = markedPhotos();
          dialog.close();
          movePhotos(moved, section);
          clearMarks();
          focusPhoto(near || moved[0]);
        });
      }));
    },
    earlier:() => shiftMarked(-1),
    later:() => shiftMarked(1),
    split() {
      const [photo] = marked;
      const section = sectionOf(photo);
      const next = addSection({title:''}, sections.indexOf(section) + 1);
      clearMarks();
      movePhotos(section.photos.slice(section.photos.indexOf(photo)), next);
      next.el.querySelector('.section-title').focus();
    },
    cover() {
      const [photo] = marked;
      cover = cover.includes(photo) ? cover.filter(item => item !== photo) : [...cover, photo];
      arrange();
      showMarks();
      changed();
    },
    delete() {
      confirmDelete(`Удалить ${marked.size} фото?`, 'Из альбома они пропадут вместе с подписями.', () => {
        const near = nearMarked();
        for (const photo of markedPhotos()) {
          const {photos} = sectionOf(photo);
          photos.splice(photos.indexOf(photo), 1);
          forgetPhoto(photo);
        }
        arrange();
        showMarks();
        focusPhoto(near);
        changed();
      });
    }
  };
  marks.addEventListener('click', event => markActions[event.target.closest('[data-action]')?.dataset.action]?.());
  caption.oninput = () => {
    const [photo] = marked;
    photo.caption = caption.value;
    arrange();
    changed();
  };

  let dragged = [];

  function dropPlace(event) {
    const section = sections.find(({el}) => el.contains(event.target));
    if (!section) return null;
    const index = section.photos.findIndex(({el}) => {
      const box = el.getBoundingClientRect();
      return event.clientY < box.top || event.clientY <= box.bottom && event.clientX < box.left + box.width / 2;
    });
    return {section, index:index < 0 ? section.photos.length : index};
  }

  function showDropPlace(place) {
    for (const el of list.querySelectorAll('.drop-before,.drop-after,.drop-here')) el.classList.remove('drop-before', 'drop-after', 'drop-here');
    if (!place) return;
    const {section, index} = place;
    if (section.photos[index]) section.photos[index].el.classList.add('drop-before');
    else if (index) section.photos[index - 1].el.classList.add('drop-after');
    else section.el.classList.add('drop-here');
  }

  list.addEventListener('dragover', event => {
    if (!dragged.length) return;
    event.preventDefault();
    showDropPlace(dropPlace(event));
  });
  list.addEventListener('dragleave', event => {
    if (!list.contains(event.relatedTarget)) showDropPlace();
  });
  list.addEventListener('drop', event => {
    const place = dragged.length && dropPlace(event);
    if (!place) return;
    event.preventDefault();
    const before = place.section.photos.slice(place.index).find(photo => !dragged.includes(photo));
    movePhotos(dragged, place.section, before);
  });

  function daySection(time) {
    const undated = sections.findIndex(section => section.undated);
    if (!time) return sections[undated] || addSection({undated:true});
    const date = timeDate(time);
    const same = sections.find(section => section.date === date);
    if (same) return same;
    const later = sections.findIndex(section => section.date > date);
    if (later >= 0) return addSection({date}, later);
    const last = sections.findLastIndex(section => section.date);
    return addSection({date}, undated > last ? undated : sections.length);
  }

  function placePhoto(photo, batch) {
    if (sections.includes(batch.section)) {
      batch.section.photos.push(photo);
      return;
    }
    const {photos} = daySection(photo.time);
    // The photo passes only the later photos of its own portion.
    let index = photos.length;
    while (index && photos[index - 1].batch === batch && photos[index - 1].time > photo.time) index--;
    photo.batch = batch;
    photos.splice(index, 0, photo);
  }

  const wrongType = 'Не JPEG, PNG или WebP';
  const wrongFile = 'Не удалось открыть';
  const tooMany = `В альбоме может быть до ${albumPhotoLimit} фото`;
  const queue = [];
  let rejected = new Map();
  let total = 0;
  let working = false;

  function pickFiles(section = null) {
    pickSection = section;
    files.click();
  }

  function addFiles(selected, section = null) {
    if (!selected.length) return;
    const batch = {section};
    queue.push(...selected.map(file => ({file, batch})));
    total += selected.length;
    $('#album-photo-error').textContent = '';
    if (!working) processFiles();
    showProgress();
  }

  function showProgress() {
    const progress = find('.album-progress');
    progress.hidden = !working;
    progress.firstElementChild.max = total;
    progress.firstElementChild.value = total - queue.length;
    progress.lastElementChild.textContent = `${total - queue.length} из ${total}`;
    publish.disabled = working;
  }

  async function processFiles() {
    working = true;
    rejected = new Map();
    showRejected();
    while (queue.length) {
      const {file, batch} = queue[0];
      const reason = await addFile(file, batch);
      if (!isOpen()) return;
      if (reason) rejected.set(reason, [...rejected.get(reason) || [], file.name]);
      queue.shift();
      showProgress();
    }
    working = false;
    total = 0;
    showProgress();
    showRejected();
  }

  async function addFile(file, batch) {
    if (!photoTypes.includes(file.type)) return wrongType;
    if (allPhotos().length >= albumPhotoLimit) return tooMany;
    let copies;
    let time;
    try {
      [copies, time] = [await photoCopies(file), await photoTime(file)];
    } catch {
      return wrongFile;
    }
    if (!isOpen()) return '';
    const id = Date.now().toString(36) + '-' + Math.random().toString(36).slice(2);
    placePhoto(createPhoto({...copies, id, time, caption:''}), batch);
    arrange();
    changed();
    // After a refusal each new photo would write all the photos before it again.
    if (!refused) saveDraft();
    return '';
  }

  function showRejected() {
    const box = find('.album-rejected');
    box.hidden = !rejected.size;
    box.innerHTML = [...rejected].map(([reason, names]) => `<p><strong>${reason}.</strong> Не добавлены: ${escapeText(names.join(', '))}</p>`).join('');
    if (!rejected.size) return;
    const hide = button(icon('close'), () => { box.hidden = true; });
    hide.type = 'button';
    hide.setAttribute('aria-label', 'Скрыть список');
    box.prepend(hide);
  }

  function publishAlbum() {
    const title = fields.title.value.replace(/\s+/g, ' ').trim();
    const used = sections.filter(section => section.photos.length || section.text.trim());
    const photos = used.flatMap(section => section.photos);
    $('#album-title-error').textContent = title ? '' : 'Напишите название.';
    $('#album-photo-error').textContent = photos.length ? '' : 'Добавьте хотя бы одно фото.';
    if (!title) return fields.title.focus();
    if (!photos.length) return drop.focus();
    asMember(() => {
      const days = used.map(section => ({title:sectionTitle(section).trim(), text:section.text.trim(),
        photos:section.photos.map(({width, height, caption}) => [width, height, caption.trim()])}));
      const album = {key:'album-new-' + ++newAlbumCount, title, place:fields.place.value.trim(), dates:fields.dates.value.trim(),
        kind:fields.kind.value, author:me, likes:0, comments:[], text:fields.text.value.trim(),
        members:fields.members.value.split(',').map(name => name.trim()).filter(Boolean),
        days, photos:days.flatMap(day => day.photos), cover:[...new Set([...cover, ...photos])].slice(0, 3).map(photo => photos.indexOf(photo) + 1),
        files:photos.map(photo => ({small:photo.url, large:URL.createObjectURL(photo.large)}))};
      albums.unshift(album);
      published = true;
      discardDraft();
      // The album takes the place of the editor in the history, so Back does not open the editor.
      history.replaceState({key:album.key}, '', '#' + album.key);
      select(album.key);
    });
  }

  for (const field of Object.values(fields)) field.addEventListener('input', changed);
  fields.title.addEventListener('input', () => { $('#album-title-error').textContent = ''; });
  fields.dates.addEventListener('input', () => { datesChanged = true; });
  fields.text.addEventListener('input', () => fitText(fields.text));
  addEventListener('resize', () => root.querySelectorAll('textarea').forEach(fitText), {signal});

  liftPanel(panel, signal);
  new ResizeObserver(showScrollPadding).observe(panel);

  drop.onclick = () => pickFiles();
  files.onchange = () => {
    addFiles([...files.files], pickSection);
    files.value = '';
  };
  find('.add-section').onclick = () => {
    const section = addSection({title:''});
    arrange();
    section.el.querySelector('.section-title').focus();
    changed();
  };
  publish.onclick = publishAlbum;
  $('#drop-album').onclick = () => confirmDelete('Удалить черновик?', 'Описание, тексты и фото пропадут.', () => {
    discardDraft();
    close();
    openAlbumEditor();
  });
  addEventListener('pagehide', () => { if (dirty) saveDraft(); }, {signal});
  document.addEventListener('visibilitychange', () => { if (document.hidden && dirty) saveDraft(); }, {signal});

  document.addEventListener('click', event => {
    if (!event.target.closest('.section-menu')) closeMenus();
  }, {signal});
  list.addEventListener('keydown', event => {
    const toggle = event.target.closest('.section-menu')?.firstElementChild;
    if (event.key !== 'Escape' || toggle?.getAttribute('aria-expanded') !== 'true') return;
    closeMenus();
    toggle.focus();
  });

  // A file that misses the page would open in place of the editor.
  const hasFiles = event => event.dataTransfer?.types.includes('Files');
  document.addEventListener('dragover', event => {
    if (!hasFiles(event)) return;
    event.preventDefault();
    if (dialog.open) event.dataTransfer.dropEffect = 'none';
    else drop.classList.add('dropping');
  }, {signal});
  document.addEventListener('dragleave', event => {
    if (!event.relatedTarget) drop.classList.remove('dropping');
  }, {signal});
  document.addEventListener('drop', event => {
    drop.classList.remove('dropping');
    if (!hasFiles(event)) return;
    event.preventDefault();
    if (!dialog.open) addFiles([...event.dataTransfer.files]);
  }, {signal});

  if (saved) restoreDraft(saved);
  else showRefused();
  if (!fields.title.value) fields.title.focus();
}
