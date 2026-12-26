// Demo roster and dues from the original members page. Schools are illustrative.
const seasons = ['Весна 2024', 'Осень 2024', 'Весна 2025', 'Осень 2025', 'Весна 2026'];
const dues = {'+':'Оплачено', '?':'Ожидается', '-':'Не участвовал'};
const members = [
  ['Алексей Костров', 'Инструктор', 'Горная школа', '+++++'],
  ['Марина Белых', 'Участник', 'Велошкола', '+++++'],
  ['Иван Петров', 'Участник', 'Пешая школа', '++++?'],
  ['Сергей Ильин', 'Участник', 'Лыжная школа', '+++++'],
  ['Дмитрий Морозов', 'Председатель клуба', 'Горная школа', '+++++'],
  ['Екатерина Соколова', 'Завхоз', 'Велошкола', '+++++'],
  ['Кирилл Шестаков', 'Участник', 'Пешая школа', '--+++'],
  ['Нина Кузнецова', 'Участник', 'Лыжная школа', '+++++'],
  ['Антон Макаров', 'Участник', 'Горная школа', '+?++?'],
  ['Ольга Власова', 'Инструктор', 'Велошкола', '+++++'],
  ['Павел Горин', 'Участник', 'Пешая школа', '+++++'],
  ['Татьяна Рогова', 'На паузе с осени 2025', 'Лыжная школа', '+++--'],
  ['Денис Хомяков', 'Участник', 'Горная школа', '+++++'],
  ['Виктор Зайцев', 'Участник', 'Велошкола', '++++?'],
  ['Анна Новикова', 'Участник', 'Пешая школа', '+++++'],
  ['Роман Гришин', 'Участник', 'Лыжная школа', '+++++'],
  ['Лев Королёв', 'Участник', 'Горная школа', '----+'],
  ['Светлана Волкова', 'Участник', 'Велошкола', '++?+?'],
  ['Максим Титов', 'Участник', 'Пешая школа', '+++++'],
  ['Юлия Лебедева', 'Участник', 'Лыжная школа', '+++++'],
  ['Андрей Смирнов', 'Участник', 'Горная школа', '++++?'],
  ['Григорий Фомин', 'Инструктор', 'Лыжная школа', '+++++'],
  ['Наталья Павлова', 'Участник', 'Пешая школа', '+++++'],
  ['Егор Рыбаков', 'Участник', 'Лыжная школа', '+++++'],
  ['Ксения Воробьёва', 'Участник', 'Горная школа', '+++++'],
  ['Тимофей Виноградов', 'Участник', 'Велошкола', '-++++'],
  ['Ирина Богданова', 'Медик клуба', 'Пешая школа', '+++++'],
  ['Михаил Савельев', 'Участник', 'Лыжная школа', '+++++'],
  ['Валерия Прохорова', 'Участник', 'Горная школа', '+++++'],
  ['Фёдор Егоров', 'Участник', 'Велошкола', '+++++'],
  ['Алиса Зимина', 'Участник', 'Пешая школа', '----+'],
  ['Степан Жуков', 'Участник', 'Лыжная школа', '+++++'],
].map(([name, role, school, history], i) => ({name, role, school, history, tone:i % 4}))
  .sort((a,b) => a.name.split(' ')[1].localeCompare(b.name.split(' ')[1], 'ru'));

function memberIdentity(person) {
  return `<span class="avatar tone${person.tone}">${initials(person.name)}</span>
    <span class="member-name">${person.name}<small>${person.role}</small></span>`;
}

function memberDetails(person) {
  const periods = seasons.map((season, i) =>
    `<div class="dues-period"><span>${season}</span><span>${dues[person.history[i]]}</span></div>`
  );
  show('Профиль участника', `
    <div class="identity">${memberIdentity(person)}</div>
    <p>${person.school}</p>
    <h2>Членские взносы</h2>
    ${periods.reverse().join('')}
    <small>Демонстрационные данные</small>`);
}

function renderMembers() {
  const normalize = value => value.toLowerCase().replaceAll('ё','е');
  const search = normalize(query.value.trim());
  const school = $('#school').value;
  const matches = members.filter(person =>
    (!school || school === person.school) &&
    normalize([person.name, person.role, person.school].join(' ')).includes(search)
  );
  const groups = {
    'Все': matches,
    'Инструкторы': matches.filter(person => person.role === 'Инструктор'),
    'Взносы': matches
  };
  for (const [label, group] of Object.entries(groups)) {
    const count = label === 'Взносы' ? '' : ` <small>${group.length}</small>`;
    $('#tabs').append(button(label + count, () => { tab = label; render(); }, label === tab));
  }
  if (!groups[tab].length) {
    feed.textContent = 'Никого не нашли. Попробуйте другое имя или выберите все школы.';
    return;
  }
  const payments = tab === 'Взносы';
  const list = document.createElement('div');
  list.className = 'member-list';
  if (payments) {
    list.classList.add('payments');
    list.innerHTML = `<div class="member-row periods"><b>Участник</b>
      ${[...seasons].reverse().map(season => '<span>' + season + '</span>').join('')}</div>`;
    const legend = document.createElement('p');
    legend.className = 'note';
    legend.textContent = 'Демо · ✓ Оплачено · ○ Ожидается · — Не участвовал';
    feed.append(legend);
  }
  for (const person of groups[tab]) {
    const details = payments ? [...person.history].reverse().map(value =>
      `<span class="dues-mark" title="${dues[value]}" aria-label="${dues[value]}">
        ${{'+':'✓','?':'○','-':'—'}[value]}</span>`
    ).join('') : `<span class="school-name">${person.school}</span>${icon('right')}`;
    const row = button(`<span class="identity">${memberIdentity(person)}</span>${details}`,
      () => memberDetails(person));
    row.className = 'member-row';
    list.append(row);
  }
  feed.append(list);
}
