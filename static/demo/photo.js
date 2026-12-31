// Real club trips. The facts come from the articles of the old site; the likes and comments are invented.
// The cover has the numbers of one large and two small photos.
// Each photo is [width, height, caption] of its large file. The files are numbered in the order of the album.
const albums = [
  {folder:'iremel', cover:[11, 7, 14], title:'На Иремель — наш велоолимп', place:'Белорецк – Иремель – Кропачево',
   dates:'10–12 июня 2012', kind:'Велопоходы', author:'Артур', likes:34,
   members:['Татьяна', 'Михалыч', 'Артур'],
   text:'Втроём за три дня доехали от Белорецка до Кропачева. На второй день подняли на вершину Иремеля первый найнер: по курумнику его несли за спиной. Иремель прозвали ВелоОлимпом, ведь туда должен вознести свой вел каждый велобог. Фото — Татьяна.',
   report:[
     'Белорецк-Тирлян-Махмутово-Байсакалово- Аваляк- Иремель- Тюлюк-Первуха-Юрюзань- Катав-Ивановск - Орловка- Аратское-Кропачево.',
     'Состав группы: Татьяна, Михалыч, Артур.',
     'Заброска поездом Белорецк. Уфа провожала нас грозой, ливнем, в общем я снова пропустил погоду "чтобы промокнуть до нитки и потом сушиться дома попивая горячий чай". Я и Таня добирались до вокзала на машинах. Михалыч доблестно прорывался сквозь ливень и реки на дорогах.*крут как всегда*. На вокзале собрали велы, пока ждали, когда подадут поезд к платформе. Погрузились в поезд. С соседями по купе повезло: спокойные попались. Поезд тронулся. Легкий перекус, и вперед… спать) Утром нас уже ждал Белорецк.'],
   comments:[
     {author:'Павел Котов', time:'3 дня назад', text:'Каменная река на снимках как настоящая. Сколько времени через неё шли?'},
     {author:'Марина Белова', time:'2 дня назад', text:'Велосипед над головой на вершине — лучший кадр сезона!'}],
   days:[
     {title:'День 1', photos:[
       [1200, 800], [1200, 800], [800, 1200], [1200, 800], [1200, 800], [1200, 800]]},
     {title:'День 2. Иремель', photos:[
       [1200, 800], [1200, 800], [800, 1200], [1200, 800], [1200, 800], [1200, 800], [1200, 800], [1200, 800],
       [1600, 638]]},
     {title:'День 3', photos:[
       [1200, 800], [1200, 800]]}]},
  {folder:'vorobinye', cover:[8, 1, 12], title:'Лыжный ПВД на Воробьиные горы', place:'Аша – Воробьиные горы – Миньяр',
   dates:'Середина декабря 2011', kind:'Зима', author:'Макс (Drive)', likes:27,
   members:['Ильнур (Oposum)', 'Рустик (ARM)', 'Рустик (Smit)', 'Руслан (Fess)', 'Вадим (Encarcelado)', 'Аня (Annika)',
     'Юля (Люк)', 'Макс (Drive)'],
   text:'Двухдневный лыжный поход, восемь участников. В первый день прошли одиннадцать с половиной километров и заночевали на Воробьиных горах в зимней палатке с печкой. На второй день нужно было пройти около тридцати, чтобы успеть на электричку в Миньяре. Фотограф — Руслан (Fess).',
   report:[
     'Хочу рассказать Вам, дорогие друзья, о своих впечатлениях в непростом, но довольно интересном лыжном походе. Началось всё как обычно, с дискуссий на форуме, с заранее подготовленной нашим руководителем, Ильнуром , ниткой маршрута. Я, Макс, как и другие новички, лишь наблюдал за тем, как опытные туристы со стажем – обсуждали возможный двухдневный маршрут по незнакомой для меня местности. Его сложности прохождения. Необходимость уложиться по времени. Итак, приступим.',
     'Середина декабря две тысячи одиннадцатого года. Субботним ранним утром, в половине шестого - мы отправились с первой электричкой - в сторону Аши. Два с половиной часа дороги пролетели почти незаметно. Наша команда состояла из восьми человек – двух девушек, и шести парней. Помимо нас, в «туристическом вагоне» ехало ещё около десяти весёлых сноубордистов. Мы пили чай, беседовали на различные темы…'],
   comments:[
     {author:'Ольга Ларина', time:'неделю назад', text:'Какой иней! После таких фото хочется достать лыжи.'}],
   days:[
     {photos:[
       [1600, 1065], [1600, 1065], [1600, 1065], [1600, 1065], [1600, 1065], [1600, 1065], [1600, 1065],
       [1600, 1065], [1600, 1065], [1600, 1065], [1600, 1065], [1600, 1065], [1600, 1065], [1600, 1065], [1600, 1065]]}]},
  {folder:'snezhinka', cover:[4, 8, 14], title:'Снежинка 2011', place:'Станция 1753 км, недалеко от Миньяра',
   dates:'13 февраля 2011', kind:'Зима', author:'Uralla', likes:41,
   members:[],
   text:'Ежегодный лыжный праздник клуба для всех возрастов. Несмотря на 30-градусный мороз, на поляну Голодный приехали более 100 человек. Их ждали тёплые палатки, лыжни от 5 до 15 км, катание на ватрушках, соревнования и детский праздник с Дедом Морозом.',
   report:[
     'Лыжи, несколько бутербродов и термос — это почти все что нужно, чтобы провести один день в зимнем лесу среди громадных заснеженных елок, между которыми только зайцы да лоси за всю зиму оставляют свои следы. Не все городские жители догадываются о том, какая красота скрывается в диких зимних лесах, какое там царит спокойствие, и какое глубокое душевное удовлетворение может принести прогулка в таком лесу вдали от города. И не всем это доступно, потому что нужно уметь не замерзнуть, не заблудиться, уметь прокладывать свою лыжню. А тем, кто знает и умеет, порой не хватает компании или небольшого толчка, чтобы забросить на один воскресный день домашние заботы и сесть в электричку.',
     'В былые года такая традиция поддерживалась на официальном уровне. Каждые выходные февраля специальная электричка с названием «Снежинка» везла любителей активного отдыха без остановок до станции Биянки и каждый мог гулять в лесу до вечера, кататься с гор, жечь костры. Теперь эта традиция утрачена. Люди меньше катаются на лыжах, у многих слово «лыжи» уже ассоциируется со словом «горные». Нет, существуют еще обычные деревянные лесные лыжи! Чтобы напомнить об этом, а так же подарить мир зимней сказки подрастающему поколению, туристический клуб Спутник взялся за проведение «Снежинки» - ежегодного всевозрастного лыжного праздника на станции 1753км, следующая остановка за Биянками недалеко от города Миньяр.'],
   comments:[
     {author:'Елена Миронова', time:'неделю назад', text:'Давайте повторим этой зимой!'},
     {author:'Антон Орлов', time:'5 дней назад', text:'Щенок главный участник праздника.'},
     {author:'Ирина Зорина', time:'4 дня назад', text:'Гуманоиды в лесу — это сильно. Кто был в костюмах?'}],
   days:[
     {photos:[
       [800, 530], [530, 800], [800, 533], [800, 530], [800, 530], [530, 800], [530, 800], [800, 530], [800, 533],
       [800, 533], [800, 533], [800, 600], [1000, 667], [1000, 667], [1000, 667]]}]},
  {folder:'pamir', cover:[12, 10, 4], title:'Памирский Тракт', place:'Таджикистан – Киргизстан',
   dates:'1–19 мая 2010', kind:'Велопоходы', author:'Uralla', likes:58,
   members:['Тихомиров Алексей', 'Безруков Андрей', 'Мурсалимов Тимур', 'Штинов Владимир'],
   text:'Велосипедный поход III категории сложности по Памиру и Памиро-Алаю, 810 км. Маршрут пересекает много перевалов, среди них Акбайтал (4655 м) — самый высокий автомобильный перевал бывшего СССР. Самым сложным препятствием оказался перевал Кокбай: он был покрыт снегом, который днём проваливался до пояса.',
   report:[
     'Велосипедный поход III категории сложности по Восточному и Западному Памиру и Памиро-Алаю.',
     'Основной целью маршрута, было проехать на велосипедах по основной высокогороной части Памирского тракта. При этом маршрут был построен таким образом что проходил вблизи пиков Энгельса и Маркса, находящихся поотдаль от самого тракта. К тому же сам тракт проходит вблизи пика Ленина, и в хорошую погоду его можно увидеть с озера каракуль. Еще одной из целей было ознакомление с бытом жителей горной части Таджикистана. Маршрут пересекает большое количество перевалов, включаю самый высокий автомобильные перевал бывшего СССР Акбайтал(4655 м). Окончание маршрута находиться в Киргизстане.'],
   comments:[
     {author:'Сергей Новиков', time:'3 дня назад', text:'Парусная регата на велосипедах — отличная идея.'},
     {author:'Илья Волков', time:'вчера', text:'Спасибо за перевалы! Кокбай в мае выглядит серьёзно.'}],
   days:[
     {title:'День 1. Поршнев – Занудж', photos:[
       [1600, 1075, 'Цветущие деревья'], [1600, 1075, 'Остатки асфальта']]},
     {title:'День 2. Занудж – река Кокбай', photos:[
       [1075, 1600, 'Дорога'], [1600, 1075, 'Яки'], [1600, 1075, 'Проводы на перевал']]},
     {title:'День 3. Подъём на Кокбай', photos:[
       [1600, 1075, 'Брод'], [1600, 1075, 'Подъём']]},
     {title:'День 4. Перевал Кокбай', photos:[
       [1600, 1075, 'Вершина перевала'], [1600, 1075, 'Сушка']]},
     {title:'День 5. Кокбай – Джелонди', photos:[
       [1600, 1075, 'Рассвет'], [1600, 1075, 'Открывающаяся вершина']]},
     {title:'День 8. Рабат-Акбайтал – Кара-Куль', photos:[
       [1600, 1075, 'Перевал Акбайтал'], [1600, 1075, 'Парусная регата']]},
     {title:'День 9. Кара-Куль – Сары-Таш', photos:[
       [1600, 1075, 'Кара-Куль'], [1600, 1075, 'Долина смерти']]},
     {title:'День 10. Сары-Таш – Гульча', photos:[
       [1600, 1075, 'Спуск с перевала Талдык'], [1600, 1075, 'Алайский хребет'], [1600, 1075, 'Лошади']]}]},
  {folder:'krym', cover:[4, 5, 13], title:'ВелоУфимская пятерка в Крымской тройке', place:'Крым',
   dates:'26 апреля – 9 мая 2010', kind:'Велопоходы', author:'Павел Gourry', likes:46,
   members:['Руслан', 'Паша', 'Полина', 'Марат', 'Аня'],
   text:'Впятером на велосипедах через Крым: от Новоалексеевки по Арабатской стрелке к Феодосии и Судаку, затем через Караби-Яйлу, Демерджи и Ай-Петри к Севастополю. По дороге осмотрели Генуэзскую крепость, Чуфут-Кале и Херсонес. Фото — Полина Оптимистка.',
   report:[
     'Солнечный Крым встретил нас адским дубаком. Не знаю, что случилось на гостеприимной украинской земле, но возникло ощущение, что топить в вагоне перестали. Одновременно, начиная с границы начало ощутимо потряхивать. Правда, уже на обратном пути вылезла четкая зависимость – на путях УЗ (национальный ЖД оператор) потряхивает непрерывно и понемногу, а на путях РЖД – изредка, но зато от души, с русским размахом.',
     'Вообще, 141/142 поезд, которым мы ехали, проезжает кучу интересных мест. В частности это плотина Саратовской ГЭС, по которой поезд едет две минуты; огромное на вид Цимлянское водохранилище, другой берег которого еле виден на горизонте, и, разумеется, статуя «Родина-мать» в Волгограде. Из-за своих грандиозных размеров она даже из поездов видна в течении нескольких минут, причем далеко не в виде силуэта где-то вдалеке.',
     'Поезд немного опаздывает, мы нервничаем, от нас заражается и проводница. Шутка ли – из вверенного ей вагона за время двухминутной стоянки должны выгрузиться четверо велосипедистов с рюкзаками. А машинист может и попробовать сократить стоянку, чтобы нагнать расписание. Она вместе с проводницей следующего вагона готовит красный флажок, мы же – напрочь закупориваем своими велосипедами тамбур, чтобы быть готовыми вылезти очень быстро. Женщина, также выходящая в Новоалексеевке, смотрит на наши приготовления и решает не рисковать жизнью и выходить через соседний вагон, где едет только Марат.'],
   comments:[
     {author:'Андрей Соколов', time:'неделю назад', text:'Хорошо видно, где на Караби приходилось идти пешком.'},
     {author:'Марина Белова', time:'5 дней назад', text:'Лошади под Пчелиным — моя любимая фотография.'}],
   days:[
     {title:'День 2. Арабатская стрелка', photos:[
       [1600, 1067], [1600, 1067]]},
     {title:'День 3. Коктебель и Меганом', photos:[
       [1600, 1067], [1600, 1200]]},
     {title:'День 4. Судак', photos:[
       [1600, 1067], [1600, 1067]]},
     {title:'День 5. Дорога к Пчелиному', photos:[
       [1600, 1067], [1600, 1067]]},
     {title:'День 6. Караби-Яйла', photos:[
       [1600, 1067], [1600, 1067]]},
     {title:'День 7. Демерджи-Яйла', photos:[
       [912, 249, 'Долина привидений']]},
     {title:'День 9. Ай-Петри', photos:[
       [1600, 1067], [1600, 1067]]},
     {title:'День 10. Чуфут-Кале', photos:[
       [1600, 1067], [1600, 1067]]},
     {title:'День 11. Эски-Кермен и Балаклава', photos:[
       [1600, 1067], [1600, 1200]]},
     {title:'День 12. Севастополь', photos:[
       [1600, 1067], [1600, 1067]]}]},
  {folder:'abhazia', cover:[1, 8, 10], title:'Новогодняя Абхазия. Абаалдеть...', place:'Адлер – Новый Афон',
   dates:'29 декабря 2008 – 7 января 2009', kind:'Велопоходы', author:'Таня muscka', likes:39,
   members:['Timmy', 'Vovachka', 'vixenka', 'Оптимистка', 'Ирина Степанова', 'Марсель', 'baclazhan', 'muska', 'Алина',
     'Паша', 'IDDQD', 'Никитос', 'Дженифер'],
   text:'Новый год решили провести там, где нет снега, есть дороги и не требуется загранпаспорт. Небольшая группа выросла до 13 человек. Проехали вдоль моря через Гагры и Пицунду до Нового Афона, а по дороге на Рицу попали в снегопад и повернули назад.',
   report:[
     'В новый год мы решили провести там где нет снега, есть дороги и не требуются загранпаспорт. Выбирать особо было не из чего, самый мягкий климат зимой в Абхазии. Страна отвечала и остальным нашим требованиям: отсутствие виз и загранпаспортов при въезде. Собрав небольшую группу, прикинув примерный маршрут, купив билеты, мы решили, что заявлять поход не будем, все-таки новый год, каникулы и все такое. Время отправки приближалось, и неожиданно наша группа выросла, (ребята не смогли поехать в лыжный поход из-за отсутствия снега), а потом и вовсе стала огромной 13 человек.',
     'Билет Уфа-Адлер кому-то обошелся 2600, кому-то 2400—2200 в зависимости от сроков покупки. Прибывали мы в 6 утра 31 декабря, дорога заняла примерно 50 часов. 2 дня в поезде мы пели песни, праздновали Пашин день рожденье, встречали друзей в Ростове, спали, ели и опять спали.'],
   comments:[
     {author:'Павел Котов', time:'2 недели назад', text:'Воздушные шары на багажнике — теперь моя новогодняя традиция.'}],
   days:[
     {title:'31 декабря. Адлер и граница', photos:[
       [1024, 684], [1024, 683], [1024, 683], [1024, 683]]},
     {title:'1 января. Гагры', photos:[
       [1024, 683], [683, 1024], [1024, 683], [1024, 683]]},
     {title:'2 января. Дорога на Рицу', photos:[
       [1024, 683], [1024, 683], [683, 1024]]},
     {title:'3 января. Возвращение в Пицунду', photos:[
       [683, 1024], [1024, 683]]},
     {title:'5 января. Новоафонская пещера и Анакопийская крепость', photos:[
       [1024, 683], [1024, 683], [1024, 683]]},
     {title:'6 января. Новый Афон', photos:[
       [683, 1024], [683, 1024], [1024, 683]]}]}
].map((album, i) => ({...album, key:'album-' + (i + 1), photos:album.days.flatMap(day => day.photos)}));

const albumFromKey = key => albums.find(album => album.key === key);

function photoFile(album, number, small = false) {
  if (album.files) return album.files[number - 1][small ? 'small' : 'large'];
  return `/static/demo/albums/${album.folder}/${String(number).padStart(2, '0')}${small ? '-small' : ''}.jpg`;
}

const albumKinds = ['Велопоходы', 'Зима'];
const albumFacts = album => [escapeText(album.place), album.dates && `<span class="album-dates">${escapeText(album.dates)}</span>`]
  .filter(Boolean).join(' · ');

// Escapes the text and makes a link from each web address.
function linkedText(value) {
  return value.split(/(https?:\/\/[^\s<>"«»]+)/i).map((part, i) => {
    if (i % 2 === 0) return escapeText(part);
    let url = part.replace(/[.,;:!?…'’]+$/, '');
    // A closing bracket belongs to the address only with its opening one.
    while (url.endsWith(')') && url.split(')').length > url.split('(').length) url = url.slice(0, -1).replace(/[.,;:!?…'’]+$/, '');
    if (!/^https?:\/\/[\p{L}\d]/iu.test(url)) return escapeText(part);
    return `<a href="${escapeText(url)}" target="_blank" rel="noopener nofollow">${escapeText(url)}</a>${escapeText(part.slice(url.length))}`;
  }).join('');
}

function renderAlbums() {
  if (tab === 'Свежее') tab = 'Все';
  for (const kind of ['Все', ...albumKinds]) {
    $('#tabs').append(button(kind, () => { tab = kind; render(); }, tab === kind));
  }
  const search = searchText(query.value.trim());
  const grid = document.createElement('div');
  grid.className = 'album-grid';
  for (const album of albums) {
    if (tab !== 'Все' && tab !== album.kind) continue;
    const years = album.dates.match(/\d{4}/g) || [];
    if (!searchText([album.title, album.place, personName(album.author), ...years].join(' ')).includes(search)) continue;
    const card = document.createElement('a');
    card.className = 'album-card';
    card.href = '#' + album.key;
    card.innerHTML = `<span class="album-cover">${album.cover.map(number => `<img src="${photoFile(album, number, true)}" alt="">`).join('')}</span>
      <span class="album-kind" data-kind="${album.kind}">${album.kind}</span>
      <strong>${escapeText(album.title)}</strong>
      <small>${albumFacts(album)}</small>
      <small>${escapeText(personName(album.author))} · ${album.photos.length} фото</small>`;
    rememberList(card, 'photo');
    grid.append(card);
  }
  if (grid.childElementCount) feed.append(grid);
  else feed.textContent = 'Ничего не найдено. Попробуйте другую тему или год.';
}

function restoreAlbum(section) {
  const [key, number] = section.split('/');
  const album = albumFromKey(key);
  if (!album) {
    history.replaceState({key:'photo'}, '', '#photo');
    select('photo');
    return;
  }
  const photo = /^[1-9]\d*$/.test(number) && number <= album.photos.length;
  if (section !== key && !photo) history.replaceState({key}, '', '#' + key);
  if (filter !== key || !feed.querySelector('.album')) select(key);
  if (photo) openPhoto(album, Number(number));
  else viewer?.close();
}

// A long section shows its first photos. An album with one section has no other days to reach, so it shows more.
function visiblePhotos(count, single) {
  const [limit, first] = single ? [30, 24] : [10, 8];
  return count > limit ? first : count;
}

function renderAlbum(album) {
  const page = document.createElement('div');
  page.className = 'album';
  page.dataset.key = album.key;
  page.innerHTML = `
    <a class="album-back" href="#photo">${icon('left')}Все альбомы</a>
    <div class="album-text">
      <div class="album-author"></div>
      <h2>${escapeText(album.title)}</h2>
      <p class="album-facts">${albumFacts(album)}</p>
      ${album.text ? `<p>${linkedText(album.text)}</p>` : ''}
      ${album.members.length ? `<p class="album-members">Участники: ${escapeText(album.members.join(', '))}</p>` : ''}
      ${album.report ? `<button class="album-more">Читать отчёт${icon('right')}</button>` : ''}
    </div>
    <div class="album-photos"></div>
    <footer>
      <button aria-label="Нравится"></button>
      <button aria-label="Комментарии"></button>
      <button aria-live="polite"></button>
    </footer>
    <section class="album-comments">
      <h2 tabindex="-1"></h2>
      <div></div>
      <form><textarea required maxlength="1000" placeholder="Ваш комментарий" aria-label="Ваш комментарий"></textarea>
        <button class="primary">Отправить</button></form>
    </section>`;
  const find = selector => page.querySelector(selector);

  const [like, comments, share] = page.querySelectorAll('footer button');
  function refresh() {
    like.innerHTML = icon('heart') + (album.likes + Number(!!album.liked));
    like.setAttribute('aria-pressed', !!album.liked);
  }
  like.onclick = () => { album.liked = !album.liked; refresh(); };
  refresh();
  comments.onclick = () => find('.album-comments h2').focus();
  setUpShare(share, icon('link') + 'Скопировать ссылку', 'Ссылка на альбом');
  if (album.report) find('.album-more').onclick = () => show(album.title, `<div class="album-report">
    ${album.report.map(text => `<p>${escapeText(text)}</p>`).join('')}
    <p class="note">В демо доступно только начало статьи.</p></div>`);

  let number = 0;
  const single = album.days.filter(day => day.photos.length).length === 1;
  for (const day of album.days) {
    if (day.title) {
      const title = document.createElement('h3');
      title.textContent = day.title;
      find('.album-photos').append(title);
    }
    if (day.text) {
      const text = document.createElement('p');
      text.className = 'album-day-text';
      text.innerHTML = linkedText(day.text);
      find('.album-photos').append(text);
    }
    if (!day.photos.length) continue;
    const rows = document.createElement('div');
    rows.className = 'photo-rows';
    rows.append(...day.photos.map(photo => photoLink(album, photo, ++number)));
    find('.album-photos').append(rows);
    const visible = day.opened ? day.photos.length : visiblePhotos(day.photos.length, single);
    const hidden = [...rows.children].slice(visible);
    if (!hidden.length) continue;
    for (const link of hidden) link.hidden = true;
    const more = button(`Ещё ${hidden.length} фото${icon('down')}`, () => {
      rows.showAll();
      hidden[0].focus({preventScroll:true});
    });
    more.className = 'photos-more';
    rows.showAll = () => {
      day.opened = true;
      for (const link of hidden) link.hidden = false;
      more.remove();
    };
    rows.after(more);
  }

  const form = find('form');
  form.onsubmit = event => {
    event.preventDefault();
    const text = form.querySelector('textarea').value.trim();
    if (!text) return;
    asMember(() => {
      album.comments.push({author:me, time:'только что', text});
      form.reset();
      renderAlbumPeople(page, album);
    });
  };
  renderAlbumPeople(page, album);
  feed.append(page);
}

function albumAvatar(name) {
  const people = [...new Set(albums.flatMap(album => [album.author, ...album.comments.map(comment => comment.author)]))];
  return `<span class="avatar tone${people.indexOf(name) % 4}" aria-hidden="true">${escapeText(initials(personName(name).replace('(', '')))}</span>`;
}

function renderAlbumPeople(page, album) {
  page.querySelector('.album-author').innerHTML = `${albumAvatar(album.author)}
    <div><strong>${escapeText(personName(album.author))}</strong><br><small>${album.photos.length} фото</small></div>`;
  const count = album.comments.length;
  const word = {one:'комментарий', few:'комментария'}[new Intl.PluralRules('ru').select(count)] || 'комментариев';
  page.querySelector('.album-comments h2').textContent = count + ' ' + word;
  page.querySelectorAll('footer button')[1].innerHTML = icon('chat') + count;
  page.querySelector('.album-comments>div').innerHTML = album.comments.map(({author, time, text}) => `<div class="album-comment">${albumAvatar(author)}
    <div><strong>${escapeText(personName(author))}</strong> <time>${time}</time><p>${escapeText(text)}</p></div></div>`).join('');
}

function photoLink(album, [width, height, caption], number) {
  const link = document.createElement('a');
  link.href = `#${album.key}/${number}`;
  // The security policy blocks style attributes in HTML.
  link.style.setProperty('--ratio', width / height);
  const image = document.createElement('img');
  Object.assign(image, {loading:'lazy', width, height, alt:'Фото ' + number + (caption ? '. ' + caption : '')});
  image.src = photoFile(album, number, true);
  link.append(image);
  link.onclick = event => {
    if (event.metaKey || event.ctrlKey || event.shiftKey) return;
    event.preventDefault();
    history.pushState({key:album.key, overAlbum:true}, '', link.hash);
    openPhoto(album, number);
  };
  return link;
}

let viewer;
let shown;
const largePhotos = new Map();

function loadLargePhoto(album, number) {
  const file = photoFile(album, number);
  if (!largePhotos.has(file)) {
    const image = new Image();
    image.src = file;
    // The next view of a failed photo tries again.
    image.onerror = () => largePhotos.delete(file);
    largePhotos.set(file, image);
  }
  return largePhotos.get(file).decode();
}

function openPhoto(album, number) {
  viewer ??= createViewer();
  displayPhoto(album, number);
  if (!viewer.open) viewer.showModal();
}

async function displayPhoto(album, number) {
  const [width, height, caption = ''] = album.photos[number - 1];
  const find = selector => viewer.querySelector(selector);
  const image = find('.photo-stage img');
  const [previous, next] = viewer.querySelectorAll('.photo-move');
  shown = {album, number};
  image.src = photoFile(album, number, true);
  image.alt = 'Фото ' + number + (caption ? '. ' + caption : '');
  image.style.setProperty('--width', width + 'px');
  image.style.setProperty('--ratio', width / height);
  find('.photo-count').textContent = number + ' из ' + album.photos.length;
  find('.photo-caption').textContent = caption;
  find('.photo-share').reset();
  // A disabled button loses the focus, so it moves to the other arrow first.
  if (number === 1 && document.activeElement === previous) next.focus();
  if (number === album.photos.length && document.activeElement === next) previous.focus();
  previous.disabled = number === 1;
  next.disabled = number === album.photos.length;

  const current = () => shown.album === album && shown.number === number;
  try {
    await loadLargePhoto(album, number);
    if (current()) image.src = photoFile(album, number);
  } catch {
    // The small photo stays on the screen.
  }
  if (!current()) return;
  for (const near of [number + 1, number - 1]) {
    if (album.photos[near - 1]) loadLargePhoto(album, near).catch(() => {});
  }
}

function movePhoto(step) {
  const {album, number} = shown;
  if (!album.photos[number + step - 1]) return;
  history.replaceState(history.state, '', `#${album.key}/${number + step}`);
  displayPhoto(album, number + step);
}

function createViewer() {
  const el = document.createElement('dialog');
  el.className = 'photo-view';
  el.setAttribute('aria-label', 'Просмотр фото');
  el.innerHTML = `
    <div class="photo-top">
      <span class="photo-count" aria-live="polite"></span>
      <button class="photo-share" aria-live="polite"></button>
      <button class="photo-close" aria-label="Закрыть">${icon('close')}</button>
    </div>
    <button class="photo-move" aria-label="Предыдущее фото">${icon('left')}</button>
    <div class="photo-stage"><img alt="" draggable="false"></div>
    <button class="photo-move" aria-label="Следующее фото">${icon('right')}</button>
    <p class="photo-caption"></p>`;
  const [previous, next] = el.querySelectorAll('.photo-move');
  previous.onclick = () => movePhoto(-1);
  next.onclick = () => movePhoto(1);
  el.querySelector('.photo-close').onclick = () => el.close();
  setUpShare(el.querySelector('.photo-share'), icon('link') + 'Скопировать ссылку', 'Ссылка на фото');

  // The page listens too, because the focus can leave the buttons.
  document.addEventListener('keydown', event => {
    // The limit for address changes in Safari is easy to reach with a key held down.
    if (!el.open || dialog.open || event.repeat || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    if (event.key === 'ArrowLeft') movePhoto(-1);
    if (event.key === 'ArrowRight') movePhoto(1);
  });

  // Esc, the close button and the Back button all end here.
  el.onclose = () => {
    if (el.open) return;
    const {album, number} = shown;
    if (location.hash.startsWith(`#${album.key}/`)) {
      if (history.state?.overAlbum) history.back();
      else history.replaceState({key:album.key}, '', '#' + album.key);
    }
    const link = filter === album.key && feed.querySelectorAll('.photo-rows a')[number - 1];
    if (!link) return;
    if (link.hidden) link.parentElement.showAll();
    link.focus({preventScroll:true});
  };

  const touches = new Set();
  let swipe = null;
  el.addEventListener('pointerdown', event => {
    if (event.pointerType !== 'touch') return;
    touches.add(event.pointerId);
    const zoomed = window.visualViewport?.scale > 1.01;
    swipe = touches.size === 1 && !zoomed ? {x:event.clientX, y:event.clientY} : null;
  });
  el.addEventListener('pointerup', event => {
    touches.delete(event.pointerId);
    if (!swipe) return;
    const x = event.clientX - swipe.x;
    const y = event.clientY - swipe.y;
    swipe = null;
    if (Math.abs(x) > 50 && Math.abs(x) > 2 * Math.abs(y)) movePhoto(x < 0 ? 1 : -1);
  });
  el.addEventListener('pointercancel', event => {
    touches.delete(event.pointerId);
    swipe = null;
  });
  // One finger moves an enlarged photo and changes a photo of the usual size.
  window.visualViewport?.addEventListener('resize', () => {
    el.classList.toggle('zoomed', window.visualViewport.scale > 1.01);
  });
  document.body.append(el);
  return el;
}
