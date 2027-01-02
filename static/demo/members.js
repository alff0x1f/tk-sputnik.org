const clubMembers = () => people.filter(person => person.school).map(({nickname}) => findPerson(nickname));
const surname = ({name, nickname}) => name?.split(' ').at(-1) || nickname;

function memberIdentity({nickname, name, role, tone}) {
  return `${avatarHtml(nickname, 'tone' + tone)}
    <span class="member-name">${escapeText(profile && name || nickname)}${profile ? `<small>${role}</small>` : ''}</span>`;
}

function renderMembers() {
  const normalize = value => value.toLowerCase().replaceAll('ё','е');
  const search = normalize(query.value.trim());
  const school = $('#school').value;
  const matches = clubMembers().filter(person => profile
    ? (!school || school === person.school) &&
      normalize([person.name, person.nickname, person.role, person.school].join(' ')).includes(search)
    : normalize(person.nickname).includes(search)
  ).sort((a, b) => profile ? surname(a).localeCompare(surname(b), 'ru') : a.nickname.localeCompare(b.nickname));
  const groups = {'Все': matches};
  if (profile) {
    groups['Инструкторы'] = matches.filter(person => person.role === 'Инструктор');
    groups['Взносы'] = matches;
  }
  if (!groups[tab]) tab = 'Все';
  for (const [label, group] of Object.entries(groups)) {
    const count = label === 'Взносы' ? '' : ` <small>${group.length}</small>`;
    $('#tabs').append(button(label + count, () => { tab = label; render(); }, label === tab));
  }
  if (!groups[tab].length) {
    feed.textContent = profile ? 'Никого не нашли. Попробуйте другое имя или выберите все школы.' : 'Никого не нашли. Попробуйте другой никнейм.';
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
    legend.className = 'dues-legend';
    legend.innerHTML = Object.keys(dues).map(value => duesStatus(value)).join('') +
      '<small>Демонстрационные данные</small>';
    feed.append(legend);
  }
  for (const person of groups[tab]) {
    const details = payments ? [...person.history].reverse().map((value, i) =>
      duesStatus(value, seasons.at(-1 - i))
    ).join('') : `<span class="school-name">${profile ? person.school : ''}</span>${icon('right')}`;
    const row = document.createElement('a');
    row.href = memberUrl(person.nickname);
    row.innerHTML = `<span class="identity">${memberIdentity(person)}</span>${details}`;
    row.className = 'member-row';
    list.append(row);
  }
  feed.append(list);
}
