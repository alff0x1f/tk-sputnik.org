const me = 'Алексей Климов';
const clubGroup = 'Дела клуба';
const firstAid = ['Бинты и пластырь', 'Жгут', 'Обезболивающее', 'Антисептик', 'Термоодеяло'];
const taskSets = {
  hike: [
    {title:'Составить раскладку по питанию', before:7, info:'Узнать, у кого аллергия и кто не ест мясо.'},
    {title:'Собрать аптечку', before:3, items:firstAid},
    {title:'Купить продукты', before:2, info:'Список взять из раскладки.'},
    {title:'Собрать снаряжение', before:2, items:['Палатки', 'Горелки и газ', 'Котлы', 'Верёвка', 'Рации']}
  ],
  competition: [
    {title:'Написать положение', before:21, items:['Программа', 'Классы дистанций', 'Условия допуска', 'Взносы']},
    {title:'Найти судей', before:14},
    {title:'Собрать аптечку', before:3, items:firstAid},
    {title:'Подготовить дистанцию', before:2},
    {title:'Зарядить и проверить рации', before:1}
  ]
};
let tasks = [];
let taskTab = 'Все';

function makeTask({items = [], ...task}) {
  return {event:null, due:null, info:'', author:me, people:[], comments:[], done:false, ...task,
    items:items.map(item => typeof item === 'string' ? {text:item, by:null} : item)};
}

function sampleTasks() {
  const event = title => events.find(item => item.title === title);
  const before = (item, days) => new Date(item.date.getFullYear(), item.date.getMonth(), item.date.getDate() - days);
  const checked = (by, ...texts) => texts.map(text => ({text, by}));
  const taganay = event('Выход на Таганай');
  const race = event('Соревнования по лыжному туризму');
  const zyuratkul = event('Выход на Зюраткуль');
  return [
    {event:taganay, title:'Собрать аптечку', due:before(taganay, 3), author:'Марина Белова', people:['Ирина Зорина'],
      info:'Клубная аптечка лежит на складе, на верхней полке. Проверить сроки годности.',
      items:[...checked('Ирина Зорина', 'Бинты и пластырь', 'Жгут'), 'Обезболивающее', 'Антисептик', 'Термоодеяло'],
      comments:[{author:'Ирина Зорина', time:'Вчера', text:'Обезболивающее просрочено, куплю новое.'},
        {author:'Марина Белова', time:'3 ч', text:'Спасибо! Чек сохрани, вернём из общих денег.'}]},
    {event:taganay, title:'Купить продукты', due:before(taganay, 2), author:'Марина Белова',
      info:'Перекус и чай на пятерых. Закупаемся в одном магазине.',
      items:['Чай и сахар', 'Хлеб', 'Сыр и колбаса', 'Сухофрукты и орехи', 'Шоколад']},
    {event:taganay, title:'Собрать снаряжение', due:before(taganay, 2), author:'Марина Белова',
      people:['Павел Котов', me],
      items:[...checked('Павел Котов', 'Горелка и газ'), 'Котёл', 'Верёвка 30 м', 'Рации, 2 шт.']},
    {event:taganay, title:'Составить раскладку по питанию', author:'Марина Белова', people:['Елена Миронова'], done:true,
      comments:[{author:'Елена Миронова', time:'2 дня', text:'Готово: два перекуса и горячий чай на каждого.'}]},
    {event:taganay, title:'Договориться о машинах', author:'Марина Белова', people:['Антон Орлов'], done:true},
    {event:taganay, title:'Сообщить маршрут в МЧС', author:'Марина Белова', people:['Марина Белова'], done:true},
    {event:race, title:'Написать положение', due:before(race, 21), author:'Илья Волков', people:['Илья Волков', me],
      info:'За основу взять положение прошлого года.',
      items:[...checked('Илья Волков', 'Программа', 'Классы дистанций'), 'Условия допуска', 'Взносы'],
      comments:[{author:'Илья Волков', time:'5 ч', text:'Осталось согласовать взносы.'}]},
    {event:race, title:'Найти судей', due:before(race, 14), author:'Илья Волков', info:'Нужны трое: старт, этапы и финиш.'},
    {event:race, title:'Подготовить дистанцию', due:before(race, 2), author:'Илья Волков', people:['Сергей Новиков']},
    {event:zyuratkul, title:'Вернуть палатки на склад', due:offset(-3), author:'Марина Белова', people:['Антон Орлов'],
      info:'Перед сдачей высушить.'},
    {title:'Зашить палатку', due:offset(-1), people:['Антон Орлов'], info:'У зелёной «тройки» порван угол тента.',
      comments:[{author:'Антон Орлов', time:'Вчера', text:'Нужна капроновая нить. У кого есть?'}]},
    {title:'Прошить рации', author:'Илья Волков', info:'Шесть раций, нужен кабель. Частоты каналов — у Ильи.',
      items:['Рация 1', 'Рация 2', 'Рация 3', 'Рация 4', 'Рация 5', 'Рация 6']},
    {title:'Подготовить зал к лекции', due:weekDay(1, 3), author:'Елена Миронова', info:'Проектор, стулья и чай.'},
    {title:'Подписать чехлы на складе', people:['Сергей Новиков'], done:true}
  ].map(makeTask);
}

const organizer = event => event.mine ? me : event.author;
const isMyTask = task => !!profile && task.people.includes(me);
const canManage = task => !!profile && (task.author === me || !!task.event && organizer(task.event) === me);
const canFinish = task => isMyTask(task) || canManage(task);
const personName = name => name === me && profile ? profile.displayName : name;
const taskFromKey = key => tasks[/^task-(\d+)$/.exec(key)?.[1]];
const eventTasks = event => tasks.filter(task => task.event === event);
const doneCount = list => list.filter(task => task.done).length;
const byDue = (a, b) => (a.due || Infinity) - (b.due || Infinity);

function clubPeople() {
  return [...new Set([me, ...events.flatMap(event => [event.author, ...event.going])])].filter(Boolean).sort();
}

function personAvatar(name) {
  return `<span class="avatar tone${clubPeople().indexOf(name) % 4}" title="${escapeText(personName(name))}">${escapeText(initials(personName(name)))}</span>`;
}

function dueLabel(task) {
  if (!task.due) return '';
  const days = dayDistance(offset(0), task.due);
  if (!task.done && days < 0) return `<b class="overdue">Просрочено · ${dayMonth(task.due)}</b>`;
  return `<span>${days === 0 ? 'Сегодня' : 'До ' + dayMonth(task.due)}</span>`;
}

function asMember(action) {
  if (profile) action();
  else openAccount(action);
}

// Actions rebuild the page and the dialog, so focus returns to the same control or to its task.
function updateTasks(task, back, key = document.activeElement?.dataset.focus) {
  fillTasks();
  if (filter === 'check' || taskFromKey(filter)) render();
  back?.();
  const scope = dialog.open ? $('#content') : feed;
  const next = scope.querySelector(`[data-focus="${key}"]`) ||
    scope.querySelector(`[data-focus="open-${tasks.indexOf(task)}"]`) || $('#tabs [aria-current=true]');
  next?.focus({preventScroll:true});
}

function takeTask(task, back) {
  asMember(() => {
    if (!task.people.includes(me)) task.people.push(me);
    updateTasks(task, back);
  });
}

function toggleDone(task, back) {
  asMember(() => {
    if (!canFinish(task)) return openTask(task);
    task.done = !task.done;
    updateTasks(task, back);
  });
}

function taskButton(label, focus, action, className = 'join') {
  const el = button(label, action);
  el.type = 'button';
  el.className = className;
  el.dataset.focus = focus;
  return el;
}

function taskRow(task, back) {
  const id = tasks.indexOf(task);
  const row = document.createElement('div');
  row.className = 'task';
  row.classList.toggle('done', task.done);
  const check = taskButton(icon('tick'), 'check-' + id, () => toggleDone(task, back), 'task-check');
  check.setAttribute('role', 'checkbox');
  check.setAttribute('aria-checked', task.done);
  check.setAttribute('aria-label', 'Готово: ' + task.title);
  if (profile && !canFinish(task)) {
    check.disabled = true;
    check.title = 'Отметить может исполнитель, автор задачи или организатор события';
  }
  const checked = task.items.filter(item => item.by).length;
  const details = [
    dueLabel(task),
    task.items.length ? `<span aria-label="Отмечено пунктов: ${checked} из ${task.items.length}">${icon('check')}${checked}/${task.items.length}</span>` : '',
    task.comments.length ? `<span aria-label="Комментариев: ${task.comments.length}">${icon('chat')}${task.comments.length}</span>` : ''
  ].join('');
  row.append(check, taskButton(`<strong>${escapeText(task.title)}</strong>${details ? `<small>${details}</small>` : ''}`,
    'open-' + id, () => openTask(task), 'open-task'));
  if (task.people.length) {
    row.insertAdjacentHTML('beforeend', `<span class="task-people" role="img"
      aria-label="Исполнители: ${escapeText(task.people.map(personName).join(', '))}">${task.people.map(personAvatar).join('')}</span>`);
  } else if (!task.done) {
    const take = taskButton('Возьмусь', 'take-' + id, () => takeTask(task, back));
    take.setAttribute('aria-label', 'Возьмусь: ' + task.title);
    row.append(take);
  }
  return row;
}

function renderTasks() {
  const search = query.value.trim().toLowerCase();
  const found = tasks.filter(task => [task.title, task.info, task.event?.title || clubGroup]
    .join(' ').toLowerCase().includes(search));
  const tabs = {
    'Все': found.filter(task => !task.done),
    'Мои': found.filter(task => !task.done && isMyTask(task)),
    'Свободные': found.filter(task => !task.done && !task.people.length),
    'Готовые': found.filter(task => task.done)
  };
  for (const [label, items] of Object.entries(tabs)) {
    $('#tabs').append(button(`${label} <small>${items.length}</small>`, () => {
      tab = taskTab = label;
      render();
    }, tab === label));
  }
  if (tab === 'Мои' && !profile) {
    feed.innerHTML = '<p class="tasks-empty">Войдите, чтобы увидеть свои задачи.</p>';
    feed.append(taskButton('Войти', 'login', () => openAccount(), 'primary'));
    return;
  }

  const overview = tab === 'Все' && !search;
  const upcoming = upcomingEvents();
  const past = events.filter(event => !upcoming.includes(event)).sort((a, b) => byDate(b, a));
  for (const event of [...upcoming, ...past, null]) {
    const all = eventTasks(event);
    const items = tabs[tab].filter(task => task.event === event).sort(byDue);
    const isPast = past.includes(event);
    const needsSet = event && !all.length && taskSets[event.type];
    if (!items.length && !(overview && !isPast && (!event || all.length || needsSet))) continue;
    feed.append(taskGroup(event, {all, items, isPast, overview}));
  }
  if (!feed.children.length) {
    feed.innerHTML = `<p class="tasks-empty">${search ? 'Задачи не найдены.' : {
      'Мои':'У вас нет открытых задач. Посмотрите вкладку «Свободные».',
      'Свободные':'Свободных задач нет.',
      'Готовые':'Готовых задач пока нет.'
    }[tab]}</p>`;
  }
}

function taskGroup(event, {all, items, isPast, overview}) {
  const group = document.createElement('section');
  group.className = 'task-group';
  const head = document.createElement('div');
  head.className = 'task-head';
  const title = document.createElement('h2');
  if (event) title.append(button(escapeText(event.title), () => eventDetails(event)));
  else title.textContent = clubGroup;
  head.append(title);
  if (event) head.insertAdjacentHTML('beforeend',
    `<small>${typeMark(event.type)} ${eventDates(event)}${isPast ? ' · <b class="overdue">Событие прошло</b>' : ''}</small>`);
  if (all.length) head.insertAdjacentHTML('beforeend', `<small class="progress">Готово ${doneCount(all)} из ${all.length}</small>`);
  group.append(head, ...items.map(task => taskRow(task)));
  if (!overview) return group;
  if (!all.length && event) {
    const offer = taskButton(icon('plus') + 'Добавить набор', 'set-' + events.indexOf(event), () => taskSetForm(event));
    offer.setAttribute('aria-label', 'Добавить набор задач: ' + event.title);
    head.append(offer);
    return group;
  }
  if (!items.length) group.insertAdjacentHTML('beforeend', '<p class="tasks-empty">Все задачи готовы.</p>');
  if (!isPast) {
    const add = taskButton(icon('plus') + 'Добавить задачу', 'add-' + events.indexOf(event), () => taskForm({event}), 'add-task');
    add.setAttribute('aria-label', 'Добавить задачу: ' + (event?.title || clubGroup));
    group.append(add);
  }
  return group;
}

function fillTasks() {
  const open = tasks.filter(task => !task.done).sort(byDue);
  const mine = open.filter(isMyTask);
  const list = mine.length ? mine : open.filter(task => !task.people.length);
  $('#count').textContent = (mine.length ? 'Мои · ' : 'Свободные · ') + list.length;
  $('#checks').replaceChildren(...list.slice(0, 3).map(task =>
    button(`<span>${escapeText(task.title)}<small>${escapeText(task.event?.title || clubGroup)}</small>
      <small>${dueLabel(task)}</small></span>`, () => openTask(task))));
  $('#checks').append(button('Все задачи' + icon('right'), () => select('check')));
}

function renderEventTasks(event, target) {
  const list = eventTasks(event);
  const past = lastDay(event) < offset(0);
  if (past && !list.length) return;
  const back = () => eventDetails(event);
  target.innerHTML = `<strong>Задачи${list.length ? ` · ${doneCount(list)} из ${list.length}` : ''}</strong>`;
  target.append(...list.sort((a, b) => a.done - b.done || byDue(a, b)).map(task => taskRow(task, back)));
  if (past) return;
  const actions = document.createElement('div');
  actions.className = 'task-actions';
  if (!list.length && taskSets[event.type]) {
    actions.append(taskButton(icon('plus') + 'Добавить набор', 'set', () => taskSetForm(event, back), 'add-task'));
  }
  actions.append(taskButton(icon('plus') + 'Добавить задачу', 'add', () => taskForm({event, back}), 'add-task'));
  target.append(actions);
}

function openTask(task) {
  dialog.close();
  select('task-' + tasks.indexOf(task));
}

function renderTask(task) {
  const unchecked = task.items.filter(item => !item.by).length;
  const page = document.createElement('div');
  page.className = 'task-page';
  page.innerHTML = `<div class="task-title">
      <h2>${escapeText(task.title)}</h2>
      ${task.info ? `<p>${escapeText(task.info)}</p>` : ''}
    </div>
    <aside aria-label="О задаче">
      <div class="task-actions" id="task-actions"></div>
      <dl><dt>К чему относится</dt><dd id="task-event"></dd>
        <dt>Срок</dt><dd>${dueLabel(task) || 'Без срока'}</dd>
        <dt>Автор</dt><dd>${escapeText(personName(task.author))}</dd></dl>
      <div class="going"><strong>Исполнители</strong><div id="task-people"></div></div>
    </aside>
    <div class="task-body">
      <section id="task-items"></section>
      <section id="task-comments"><h3>Комментарии${task.comments.length ? ' · ' + task.comments.length : ''}</h3>
        ${task.comments.map(({author, time, text}) => `<div class="task-comment">${personAvatar(author)}
          <div><strong>${escapeText(personName(author))}</strong> <time>· ${time}</time><p>${escapeText(text)}</p></div></div>`).join('')}
        <form id="task-comment"><textarea required maxlength="1000" placeholder="Ваш комментарий" aria-label="Ваш комментарий"></textarea>
          <button class="primary" data-focus="comment">Отправить</button></form>
      </section>
    </div>`;
  feed.append(taskButton(icon('left') + 'Все задачи', 'back', () => select('check'), 'task-back'), page);

  if (task.event) {
    $('#task-event').append(button(escapeText(task.event.title), () => eventDetails(task.event)));
    $('#task-event').insertAdjacentHTML('beforeend', `<small>${eventDates(task.event)}</small>`);
  } else {
    $('#task-event').textContent = clubGroup;
  }
  renderPeople(task);
  renderItems(task);

  const actions = $('#task-actions');
  if (task.done) actions.insertAdjacentHTML('beforeend', `<strong class="task-ready">${icon('tick')}Готово</strong>`);
  if (canFinish(task)) actions.append(taskButton(task.done ? 'Вернуть в работу' : 'Готово', 'done',
    () => toggleDone(task), task.done ? 'join' : 'primary'));
  if (!task.done) {
    if (isMyTask(task)) actions.append(taskButton('Отказаться', 'take', () => {
      task.people = task.people.filter(name => name !== me);
      updateTasks(task);
    }));
    else actions.append(taskButton('Возьмусь', 'take', () => takeTask(task), canFinish(task) ? 'join' : 'primary'));
  }
  if (canManage(task)) actions.append(taskButton('Изменить', 'edit', () => taskForm({task})));
  if (unchecked && !task.done && canFinish(task)) {
    actions.insertAdjacentHTML('beforeend', `<small>Не отмечено: ${unchecked}</small>`);
  }

  const form = $('#task-comment');
  const field = form.querySelector('textarea');
  field.value = task.draft || '';
  field.oninput = () => { task.draft = field.value; };
  form.onsubmit = event => {
    event.preventDefault();
    const text = field.value.trim();
    if (!text) return;
    asMember(() => {
      task.comments.push({author:me, time:'только что', text});
      task.draft = '';
      updateTasks(task);
    });
  };
}

function renderPeople(task) {
  const target = $('#task-people');
  const manage = canManage(task) && !task.done;
  if (!task.people.length) target.innerHTML = '<span class="note">Пока никто не взялся</span>';
  for (const name of task.people) {
    const person = document.createElement('div');
    person.className = 'identity';
    person.innerHTML = `${personAvatar(name)}<span>${escapeText(personName(name))}</span>`;
    if (manage && name !== me) {
      const remove = taskButton(icon('close'), 'remove', () => {
        task.people = task.people.filter(other => other !== name);
        updateTasks(task);
      }, 'remove-person');
      remove.setAttribute('aria-label', 'Снять с задачи: ' + name);
      person.append(remove);
    }
    target.append(person);
  }
  if (!manage) return;
  const free = clubPeople().filter(name => name !== me && !task.people.includes(name));
  if (!free.length) return;
  const team = task.event ? [organizer(task.event), ...task.event.going] : [];
  const options = names => names.map(name => `<option>${escapeText(name)}</option>`).join('');
  const going = free.filter(name => team.includes(name));
  const others = free.filter(name => !team.includes(name));
  const form = document.createElement('form');
  form.className = 'assign';
  form.innerHTML = `<select required aria-label="Назначить участника"><option value="">Участник</option>
    ${going.length ? `<optgroup label="Идут на событие">${options(going)}</optgroup><optgroup label="Остальные">${options(others)}</optgroup>` : options(others)}
    </select><button class="join" data-focus="assign">Назначить</button>`;
  form.onsubmit = event => {
    event.preventDefault();
    task.people.push(form.elements[0].value);
    updateTasks(task);
  };
  target.append(form);
}

function renderItems(task) {
  const target = $('#task-items');
  if (task.done && !task.items.length) return;
  target.innerHTML = `<h3>Список${task.items.length
    ? ` · ${task.items.filter(item => item.by).length} из ${task.items.length}` : ''}</h3>`;
  task.items.forEach((item, i) => {
    const label = document.createElement('label');
    label.innerHTML = `<input type="checkbox" data-focus="item-${i}"${item.by ? ' checked' : ''}${task.done ? ' disabled' : ''}>
      <span>${escapeText(item.text)}</span>${item.by ? personAvatar(item.by) : ''}`;
    label.firstElementChild.onchange = () => asMember(() => {
      item.by = item.by ? null : me;
      updateTasks(task);
    });
    target.append(label);
  });
  if (task.done) return;
  const form = document.createElement('form');
  form.className = 'assign';
  form.innerHTML = `<input required maxlength="120" pattern=".*\\S.*" placeholder="Новый пункт списка" aria-label="Новый пункт списка"
    data-focus="new-item" autocomplete="off"><button class="join">Добавить</button>`;
  form.onsubmit = event => {
    event.preventDefault();
    const text = form.elements[0].value.trim();
    form.elements[0].focus();
    asMember(() => {
      task.items.push({text, by:null});
      updateTasks(task);
    });
  };
  target.append(form);
}

function taskForm(options) {
  asMember(() => showTaskForm(options));
}

function showTaskForm({task, event = task?.event, back}) {
  const choices = upcomingEvents();
  if (event && !choices.includes(event)) choices.unshift(event);
  show(task ? 'Изменить задачу' : 'Новая задача', `<form id="task-form">
    <label for="task-title">Название</label>
    <input id="task-title" name="title" required maxlength="80" pattern=".*\\S.*" placeholder="Например, купить газ" autocomplete="off">
    <label for="task-for">К чему относится</label>
    <select id="task-for" name="event"><option value="">${clubGroup}</option>
      ${choices.map(item => `<option value="${events.indexOf(item)}">${escapeText(item.title)} · ${dayMonth(item.date)}</option>`).join('')}</select>
    <label for="task-due">Срок (если нужен)</label>
    <input id="task-due" name="due" type="date">
    <label for="task-info">Описание</label>
    <textarea id="task-info" name="info" maxlength="1000" placeholder="Что важно знать, ссылка на таблицу"></textarea>
    <label for="task-list">Список, каждый пункт с новой строки</label>
    <textarea id="task-list" name="items" maxlength="2000" placeholder="Бинты&#10;Жгут"></textarea>
    <p class="note">Деморежим. Изменения видны только вам до обновления страницы.</p>
    <button class="primary">${task ? 'Сохранить' : 'Добавить задачу'}</button></form>`);
  const form = $('#task-form');
  const {title, event:target, due, info, items} = form.elements;
  target.value = event ? events.indexOf(event) : '';
  if (task) {
    title.value = task.title;
    due.value = task.due ? isoDate(task.due) : '';
    info.value = task.info;
    items.value = task.items.map(item => item.text).join('\n');
  } else {
    due.min = isoDate(today);
  }
  title.focus();
  form.onsubmit = submit => {
    submit.preventDefault();
    const old = [...task?.items || []];
    const values = {
      title:title.value.trim(), info:info.value.trim(),
      event:target.value ? events[target.value] : null,
      due:due.value ? new Date(due.value + 'T00:00') : null,
      items:items.value.split('\n').map(line => line.trim()).filter(Boolean).map(text => {
        const known = old.findIndex(item => item.text === text);
        return known < 0 ? {text, by:null} : old.splice(known, 1)[0];
      })
    };
    const saved = task ? Object.assign(task, values) : makeTask(values);
    if (!task) tasks.push(saved);
    dialog.close();
    if (!task && !back) {
      taskTab = 'Все';
      select('check');
    }
    updateTasks(saved, back, null);
  };
}

function taskSetForm(event, back) {
  asMember(() => {
    const set = taskSets[event.type];
    const due = days => new Date(Math.max(offset(0),
      new Date(event.date.getFullYear(), event.date.getMonth(), event.date.getDate() - days)));
    show('Набор задач', `<strong>${escapeText(event.title)}</strong><br><small>${eventDates(event)}</small>
      <form id="set-form">${set.map(({title, before, items}, i) => `<label><input type="checkbox" value="${i}" checked>
        <span>${title}<small>До ${dayMonth(due(before))}${items ? ' · пунктов в списке: ' + items.length : ''}</small></span></label>`).join('')}
      <button class="primary">Добавить выбранные</button></form>`);
    const form = $('#set-form');
    const selected = () => set.filter((_, i) => form.elements[i].checked);
    form.onchange = () => { form.querySelector('button').disabled = !selected().length; };
    form.onsubmit = submit => {
      submit.preventDefault();
      const added = selected().map(({before, ...task}) => makeTask({...task, event, due:due(before)}));
      tasks.push(...added);
      dialog.close();
      updateTasks(added[0], back, null);
    };
  });
}
