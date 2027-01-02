const aboutForm = $('#about-form');
const mailForm = $('#mail-form');
const passwordForm = $('#password-form');
const avatarFile = $('#avatar-file');
const photoTypes = avatarFile.accept.split(',');
// The chosen photo waits here until the person saves the block.
let newAvatar = '';

function showErrors(form, errors) {
  for (const box of form.querySelectorAll('.field-error')) {
    const names = box.dataset.for.split(' ');
    box.textContent = names.map(name => errors[name]).find(Boolean) || '';
    for (const name of names) form.elements[name]?.setAttribute('aria-invalid', !!errors[name]);
  }
  form.querySelector('[aria-invalid=true]')?.focus();
  return Object.keys(errors).length > 0;
}

function showAvatar() {
  $('#avatar-preview').innerHTML = `<span class="avatar">${escapeText(initials(profile.nickname))}${photoHtml(newAvatar)}</span>`;
  $('#choose-avatar').textContent = newAvatar ? 'Заменить фото' : 'Загрузить фото';
  $('#remove-avatar').hidden = !newAvatar;
}

function showSettings() {
  $('#guest').hidden = !!profile;
  $('#settings').hidden = !profile;
  for (const form of [aboutForm, mailForm, passwordForm]) {
    form.reset();
    showErrors(form, {});
    form.querySelector('.saved').textContent = '';
  }
  hidePasswords();
  if (!profile) return;
  const {nickname, name, city, birthday, birthYear, about, email, notifications, avatar} = profile;
  $('#nickname').textContent = nickname;
  $('#registered').textContent = 'На сайте с ' + longDate(findPerson(nickname).registered);
  $('#public-link').href = memberUrl(nickname);
  newAvatar = avatar;
  showAvatar();
  const fields = aboutForm.elements;
  fields.name.value = name || '';
  fields.city.value = city || '';
  fields.day.value = birthday?.[0] ?? '';
  fields.month.value = birthday?.[1] ?? '';
  fields.year.value = birthYear ?? '';
  fields.about.value = about || '';
  mailForm.elements.email.value = email;
  mailForm.elements.notifications.checked = notifications;
  passwordForm.elements.username.value = nickname;
}

function birthdayErrors(day, month, year) {
  if (!day && !month && !year) return {};
  if (!day) return {day:'Укажите день и месяц.'};
  if (!month) return {month:'Укажите день и месяц.'};
  if (year && (!/^\d{4}$/.test(year) || year < 1900)) return {year:'Проверьте год.'};
  // A leap year, because 29 February is a correct day without a year.
  const date = new Date(Number(year) || 2000, month - 1, day);
  if (!/^\d+$/.test(day) || date.getMonth() !== month - 1 || date.getDate() !== Number(day)) return {day:'Такой даты нет.'};
  return year && date > new Date() ? {year:'Эта дата ещё не наступила.'} : {};
}

function save(form, changes) {
  const saved = storeProfile({...profile, ...changes});
  if (saved) showAccount();
  form.querySelector('.saved').textContent = saved ? 'Сохранено' : 'Не удалось сохранить: в браузере нет места.';
  return saved;
}

aboutForm.onsubmit = event => {
  event.preventDefault();
  const {name, city, day, month, year, about} = Object.fromEntries(
    [...new FormData(aboutForm)].map(([key, value]) => [key, value.trim()]));
  if (showErrors(aboutForm, birthdayErrors(day, month, year))) return;
  const saved = save(aboutForm, {name, city, about, avatar:newAvatar,
    birthday:day ? [Number(day), Number(month)] : null, birthYear:year ? Number(year) : null});
  if (saved) return;
  newAvatar = profile.avatar;
  showAvatar();
};

mailForm.onsubmit = event => {
  event.preventDefault();
  const {email, notifications} = mailForm.elements;
  if (showErrors(mailForm, email.validity.valid ? {} : {email:'Проверьте адрес: он должен быть похож на name@example.org.'})) return;
  save(mailForm, {email:email.value.trim(), notifications:notifications.checked});
};

passwordForm.onsubmit = event => {
  event.preventDefault();
  const {current, next} = passwordForm.elements;
  const errors = {};
  const length = [...next.value].length;
  if (!current.value) errors.current = 'Введите текущий пароль.';
  if (length < 8) errors.next = 'Пароль слишком короткий. Нужно не меньше 8 символов.';
  if (length > 128) errors.next = 'Пароль слишком длинный. Можно не больше 128 символов.';
  if (showErrors(passwordForm, errors)) return;
  current.value = next.value = '';
  hidePasswords();
  passwordForm.querySelector('.saved').textContent = 'Пароль изменён';
};

for (const form of [aboutForm, mailForm, passwordForm]) {
  form.addEventListener('input', () => { form.querySelector('.saved').textContent = ''; });
}

function showPassword(toggle, visible) {
  const input = toggle.previousElementSibling;
  input.type = visible ? 'text' : 'password';
  toggle.textContent = visible ? 'Скрыть' : 'Показать';
  toggle.setAttribute('aria-label', toggle.textContent + ': ' + input.labels[0].textContent.toLowerCase());
}
function hidePasswords() {
  passwordForm.querySelectorAll('.password button').forEach(toggle => showPassword(toggle, false));
}
passwordForm.querySelectorAll('.password button').forEach(toggle => {
  toggle.onclick = () => showPassword(toggle, toggle.previousElementSibling.type === 'password');
});

$('#choose-avatar').onclick = () => avatarFile.click();
$('#remove-avatar').onclick = () => {
  newAvatar = '';
  showAvatar();
  aboutForm.querySelector('.saved').textContent = '';
  $('#choose-avatar').focus();
};
avatarFile.onchange = async () => {
  const [file] = avatarFile.files;
  // The same file can be chosen again.
  avatarFile.value = '';
  if (!file) return;
  const error = aboutForm.querySelector('[data-for=avatar]');
  error.textContent = '';
  try {
    if (!photoTypes.includes(file.type)) throw new Error('wrong type');
    const square = await cropPhoto(file);
    if (!square) return;
    newAvatar = square;
    showAvatar();
  } catch {
    error.textContent = 'Не удалось открыть фото. Выберите JPEG, PNG или WebP.';
  }
};

$('#guest-enter').onclick = () => openAccount();
document.addEventListener('profile-change', showSettings);
showSettings();
