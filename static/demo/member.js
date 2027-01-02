const nickname = location.pathname.split('/').at(-2);

function showMember() {
  const person = findPerson(nickname);
  const own = profile?.nickname === nickname;
  const facts = [['На сайте с', longDate(person.registered)]];
  if (profile) {
    if (person.birthday) {
      const [day, month] = person.birthday;
      facts.unshift(['День рождения', dayMonth(new Date(2000, month - 1, day))]);
    }
    if (person.city) facts.unshift(['Город', person.city]);
  }
  document.title = nickname + ' · Спутник';
  $('#member').innerHTML = `
    <div class="member-head">
      ${avatarHtml(nickname, 'tone' + person.tone)}
      <div>
        <h2>${escapeText(nickname)}</h2>
        ${profile && person.name ? `<p>${escapeText(person.name)}</p>` : ''}
        ${profile && person.school ? `<p class="note">${person.role} · ${person.school}</p>` : ''}
      </div>
      ${own ? `<a class="edit" href="${$('.brand').getAttribute('href')}profile/">Изменить</a>` : ''}
    </div>
    ${profile && person.about ? `<p class="member-about">${escapeText(person.about)}</p>` : ''}
    <dl>${facts.map(([term, value]) => `<dt>${term}</dt><dd>${escapeText(value)}</dd>`).join('')}</dl>
    ${profile && person.school ? `<section><h2>Членские взносы</h2>
      ${seasons.map((season, i) => `<div class="dues-period"><span>${season}</span>${duesStatus(person.history[i])}</div>`).reverse().join('')}
      <small>Демонстрационные данные</small></section>` : ''}
    ${profile ? '' : `<div class="member-guest"><p>Войдите, чтобы увидеть больше.</p><button class="primary">Войти</button></div>`}`;
  const enter = $('.member-guest button');
  if (enter) enter.onclick = () => openAccount();
}

document.addEventListener('profile-change', showMember);
showMember();
