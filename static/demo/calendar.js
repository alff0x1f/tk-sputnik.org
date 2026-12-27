const maxLanes = 3;

const dayDistance = (from, to) => Math.round((to - from) / 864e5);
const isoDate = date => [date.getFullYear(), date.getMonth() + 1, date.getDate()]
  .map(part => String(part).padStart(2, '0')).join('-');

function showMonth(date) {
  monthOffset = (date.getFullYear() - today.getFullYear()) * 12 + date.getMonth() - today.getMonth();
  calendar();
}

function renderMonth() {
  const first = new Date(today.getFullYear(), today.getMonth() + monthOffset, 1);
  const last = new Date(first.getFullYear(), first.getMonth() + 1, 0);

  const bar = document.createElement('div');
  bar.className = 'month-bar';
  const move = (label, key, step) => {
    const el = button(icon(key), () => {
      monthOffset += step;
      calendar();
      render();
      feed.querySelector(`[aria-label="${label}"]`).focus();
    });
    el.setAttribute('aria-label', label);
    return el;
  };
  const title = document.createElement('h2');
  title.textContent = format(first, {month:'long'}) + ' ' + first.getFullYear();
  title.setAttribute('aria-live', 'polite');
  const now = button('Сегодня', () => { monthOffset = 0; calendar(); render(); });
  now.className = 'now';
  const legend = document.createElement('div');
  legend.className = 'legend';
  legend.innerHTML = Object.keys(eventTypes).map(typeMark).join('');
  bar.append(move('Показать предыдущий месяц', 'left', -1), move('Показать следующий месяц', 'right', 1), title, now, legend);
  feed.append(bar);

  const grid = document.createElement('div');
  grid.className = 'month-grid';
  grid.innerHTML = '<div class="week-days">' +
    ['Пн','Вт','Ср','Чт','Пт','Сб','Вс'].map(day => `<small>${day}</small>`).join('') + '</div>';
  const monday = new Date(first);
  monday.setDate(1 - (first.getDay() + 6) % 7);
  for (; monday <= last; monday.setDate(monday.getDate() + 7)) grid.append(renderWeek(new Date(monday), first));
  feed.append(grid);

  const list = document.createElement('div');
  list.className = 'month-list';
  feed.append(list);
  renderAgenda(events.filter(event => event.date <= last && lastDay(event) >= first).sort(byDate),
    'В этом месяце событий нет.', list);
}

function renderWeek(monday, month) {
  const week = document.createElement('div');
  week.className = 'week';
  const hidden = Array(7).fill(0);
  const days = hidden.map((_, i) => new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + i));
  days.forEach((date, i) => {
    const past = date < offset(0);
    const cell = past ? document.createElement('span') : button('', () => eventForm(date));
    cell.className = 'day';
    cell.style.gridColumn = i + 1;
    cell.classList.toggle('outside', date.getMonth() !== month.getMonth());
    cell.classList.toggle('today', dayDistance(offset(0), date) === 0);
    cell.innerHTML = `<b>${date.getDate()}</b>${past ? '' : icon('plus')}`;
    if (!past) cell.setAttribute('aria-label', 'Добавить событие, ' + dayMonth(date));
    week.append(cell);
  });

  const lanes = [];
  for (const event of events.filter(e => e.date <= days[6] && lastDay(e) >= monday).sort(byDate)) {
    const from = Math.max(0, dayDistance(monday, event.date));
    const to = Math.min(6, dayDistance(monday, lastDay(event)));
    let lane = lanes.findIndex(end => end < from);
    if (lane < 0) lane = lanes.length;
    lanes[lane] = to;
    if (lane >= maxLanes) {
      for (let i = from; i <= to; i++) hidden[i]++;
      continue;
    }
    const bar = button(`${event.time && !event.end ? `<time>${event.time}</time>` : ''}<span>${escapeText(event.title)}</span>`,
      () => eventDetails(event));
    bar.className = 'event-bar';
    bar.dataset.type = event.type;
    bar.classList.toggle('past', lastDay(event) < offset(0));
    bar.classList.toggle('continues-left', event.date < monday);
    bar.classList.toggle('continues-right', lastDay(event) > days[6]);
    bar.style.gridArea = `${lane + 2} / ${from + 1} / auto / ${to + 2}`;
    bar.title = `${eventTypes[event.type]}: ${event.title}`;
    week.append(bar);
  }
  hidden.forEach((count, i) => {
    if (!count) return;
    const more = button('Ещё ' + count, () => {
      show(dayMonth(days[i]), '');
      renderAgenda(events.filter(event => covers(event, days[i])).sort(byDate), '', $('#content'));
    });
    more.className = 'more';
    more.style.gridArea = `${maxLanes + 2} / ${i + 1}`;
    week.append(more);
  });
  return week;
}

function renderAgenda(items, empty, target) {
  let day = '';
  let group;
  for (const event of items) {
    const key = isoDate(event.date);
    if (key !== day) {
      day = key;
      group = document.createElement('section');
      group.className = 'agenda-day';
      group.dataset.date = key;
      group.setAttribute('aria-label', dayMonth(event.date));
      group.innerHTML = `<span class="date">${event.date.getDate()}<small>${format(event.date, {weekday:'short'})}</small></span><div></div>`;
      target.append(group);
    }
    const row = document.createElement('div');
    row.className = 'agenda-event';
    row.dataset.type = event.type;
    const past = lastDay(event) < offset(0);
    row.classList.toggle('past', past);
    const count = event.going.length + Number(!!event.joined);
    const open = button(`<span>${typeMark(event.type)}<strong>${escapeText(event.title)}</strong>
      <small>${event.end ? eventDates(event) + ' · ' : ''}${escapeText(eventWhere(event))}</small>
      <small>${count ? (past ? 'Участвовали: ' : 'Идут: ') + count : 'Пока никто не отметился'}</small></span>`, () => eventDetails(event));
    open.className = 'open-event';
    row.append(open);
    if (!past && target.id !== 'content') {
      const join = button(event.joined ? icon('tick') + 'Вы идёте' : 'Пойду', () => {
        toggleGoing(event);
        const next = document.querySelector(`[data-join="${events.indexOf(event)}"]`);
        next?.focus({preventScroll:true});
      });
      join.className = 'join';
      join.dataset.join = events.indexOf(event);
      join.setAttribute('aria-pressed', !!event.joined);
      join.setAttribute('aria-label', (event.joined ? 'Вы идёте' : 'Пойду') + ': ' + event.title);
      row.append(join);
    }
    group.lastElementChild.append(row);
  }
  if (!items.length) target.append(empty);
}

function eventForm(date) {
  show('Новое событие', `<form id="event-form">
    <label for="event-title">Название</label>
    <input id="event-title" name="title" required maxlength="80" pattern=".*\\S.*" placeholder="Например, выход на Таганай" autocomplete="off">
    <fieldset><legend>Тип</legend>${Object.keys(eventTypes).map((type, i) =>
      `<label><input type="radio" name="type" value="${type}"${i ? '' : ' checked'}>${typeMark(type)}</label>`).join('')}</fieldset>
    <div class="fields">
      <div><label for="event-start">Начало</label><input id="event-start" name="start" type="date" required></div>
      <div><label for="event-end">Конец (если нужен)</label><input id="event-end" name="end" type="date"></div>
      <div><label for="event-time">Время</label><input id="event-time" name="time" type="time"></div>
      <div><label for="event-place">Место встречи</label><input id="event-place" name="place" required maxlength="80" pattern=".*\\S.*" autocomplete="off"></div>
    </div>
    <label for="event-info">Описание</label>
    <textarea id="event-info" name="info" maxlength="1000" placeholder="План, что взять с собой, как связаться"></textarea>
    <p class="note">Деморежим. Событие видно только вам до обновления страницы.</p>
    <button class="primary">Добавить событие</button></form>`);
  const form = $('#event-form');
  const {title, type, start, end, time, place, info} = form.elements;
  start.min = isoDate(today);
  start.value = isoDate(date || today);
  const limitEnd = () => { end.min = start.value; };
  start.onchange = limitEnd;
  limitEnd();
  title.focus();
  form.onsubmit = submit => {
    submit.preventDefault();
    const day = value => new Date(value + 'T00:00');
    const event = {mine:true, joined:true, going:[], type:type.value, title:title.value.trim(),
      date:day(start.value), end:end.value > start.value ? day(end.value) : undefined,
      time:time.value, place:place.value.trim(), info:info.value.trim()};
    events.push(event);
    dialog.close();
    showMonth(event.date);
    refreshEvents();
  };
}
