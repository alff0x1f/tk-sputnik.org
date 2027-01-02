// Invented people of the demo. The server takes the addresses of the profiles from the nicknames in this file.
// People without a school are registered on the site, but are not members of the club.
const seasons = ['Весна 2024', 'Осень 2024', 'Весна 2025', 'Осень 2025', 'Весна 2026'];
const dues = {
  '+': {label:'Оплачено', style:'paid', path:'M5 12l5 5 9-10'},
  '?': {label:'Ожидается', style:'pending', path:'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 7v5l3 2'},
  '-': {label:'Не участвовал', style:'inactive', path:'M5 12h14'}
};

function duesStatus(value, season) {
  const {label, style, path} = dues[value];
  const mark = `<span class="dues-mark ${style}" aria-hidden="true">
    <svg viewBox="0 0 24 24"><path d="${path}"/></svg></span>`;
  if (!season) return `<span class="dues-label">${mark}${label}</span>`;
  return `<span class="dues-cell" role="img" title="${season} · ${label}" aria-label="${season} · ${label}">${mark}</span>`;
}

const people = [
  {nickname:'klimov', name:'Алексей Климов', role:'Участник', school:'Горная школа', history:'+++++', registered:'2011-10-04',
   city:'Уфа', birthday:[12, 6], birthYear:1986, about:'Помогаю на складе и чиню палатки. Летом хожу в горы, зимой на лыжах.'},
  {nickname:'kostrov', name:'Алексей Костров', role:'Инструктор', school:'Горная школа', history:'+++++', registered:'2007-05-21',
   city:'Уфа', birthday:[3, 2], about:'Вожу группы на Кавказ и Алтай. Веду занятия по технике на скалах.'},
  {nickname:'belka', name:'Марина Белых', role:'Участник', school:'Велошкола', history:'+++++', registered:'2013-04-17',
   city:'Стерлитамак', birthday:[28, 9], about:'Люблю длинные велопоходы и рассветы в палатке.'},
  {nickname:'petrov_i', name:'Иван Петров', role:'Участник', school:'Пешая школа', history:'++++?', registered:'2019-09-02'},
  {nickname:'ilyin', name:'Сергей Ильин', role:'Участник', school:'Лыжная школа', history:'+++++', registered:'2016-11-30',
   city:'Белорецк', about:'Катаюсь с ноября по апрель. Знаю все приюты на Таганае.'},
  {nickname:'moroz', name:'Дмитрий Морозов', role:'Председатель клуба', school:'Горная школа', history:'+++++', registered:'2007-05-12',
   city:'Уфа', birthday:[19, 1], about:'По делам клуба пишите в любое время. Если срочно, приходите в клуб в четверг.'},
  {nickname:'katya_s', name:'Екатерина Соколова', role:'Завхоз', school:'Велошкола', history:'+++++', registered:'2012-02-08',
   city:'Уфа', birthday:[7, 8], about:'Выдаю снаряжение по вторникам и четвергам с 18 до 20.'},
  {nickname:'shestakov', name:'Кирилл Шестаков', role:'Участник', school:'Пешая школа', history:'--+++', registered:'2024-12-15'},
  {nickname:'nina_k', name:'Нина Кузнецова', role:'Участник', school:'Лыжная школа', history:'+++++', registered:'2015-01-26',
   city:'Салават', birthday:[14, 12]},
  {nickname:'makar', name:'Антон Макаров', role:'Участник', school:'Горная школа', history:'+?++?', registered:'2018-06-09'},
  {nickname:'vlasova', name:'Ольга Власова', role:'Инструктор', school:'Велошкола', history:'+++++', registered:'2009-03-19',
   city:'Уфа', birthday:[5, 5], about:'Учу ездить в группе и чинить велосипед в дороге. Собираю маршруты без асфальта.'},
  {nickname:'gorin', name:'Павел Горин', role:'Участник', school:'Пешая школа', history:'+++++', registered:'2017-08-23'},
  {nickname:'rogova', name:'Татьяна Рогова', role:'На паузе с осени 2025', school:'Лыжная школа', history:'+++--', registered:'2014-10-11',
   city:'Казань', about:'Переехала, но на майские приезжаю.'},
  {nickname:'homyak', name:'Денис Хомяков', role:'Участник', school:'Горная школа', history:'+++++', registered:'2020-02-29'},
  {nickname:'zaycev', name:'Виктор Зайцев', role:'Участник', school:'Велошкола', history:'++++?', registered:'2018-04-05', city:'Уфа'},
  {nickname:'anna_n', name:'Анна Новикова', role:'Участник', school:'Пешая школа', history:'+++++', registered:'2021-07-18',
   birthday:[22, 3]},
  {nickname:'grishin', name:'Роман Гришин', role:'Участник', school:'Лыжная школа', history:'+++++', registered:'2016-12-01'},
  {nickname:'lev', name:'Лев Королёв', role:'Участник', school:'Горная школа', history:'----+', registered:'2026-02-14',
   city:'Уфа', birthday:[30, 7], about:'Новичок. Ищу первый поход на два-три дня.'},
  {nickname:'volkova', name:'Светлана Волкова', role:'Участник', school:'Велошкола', history:'++?+?', registered:'2019-05-27'},
  {nickname:'titov', name:'Максим Титов', role:'Участник', school:'Пешая школа', history:'+++++', registered:'2013-09-09', city:'Ишимбай'},
  {nickname:'lebed', name:'Юлия Лебедева', role:'Участник', school:'Лыжная школа', history:'+++++', registered:'2017-01-13',
   city:'Уфа', birthday:[11, 10], about:'Фотографирую в походах. Снимки отдаю в архив клуба.'},
  {nickname:'smirnov', name:'Андрей Смирнов', role:'Участник', school:'Горная школа', history:'++++?', registered:'2015-06-06'},
  {nickname:'fomin', name:'Григорий Фомин', role:'Инструктор', school:'Лыжная школа', history:'+++++', registered:'2008-01-20',
   city:'Белорецк', birthday:[2, 11], about:'Лыжные походы, лавинная безопасность, ночёвки в снегу.'},
  {nickname:'natasha_p', name:'Наталья Павлова', role:'Участник', school:'Пешая школа', history:'+++++', registered:'2018-03-31'},
  {nickname:'rybak', name:'Егор Рыбаков', role:'Участник', school:'Лыжная школа', history:'+++++', registered:'2020-11-22', city:'Кумертау'},
  {nickname:'vorobey', name:'Ксения Воробьёва', role:'Участник', school:'Горная школа', history:'+++++', registered:'2016-05-15',
   city:'Уфа', birthday:[25, 4], about:'Считаю раскладку и сушу еду для похода.'},
  {nickname:'timofey_v', name:'Тимофей Виноградов', role:'Участник', school:'Велошкола', history:'-++++', registered:'2024-08-03',
   birthday:[9, 9]},
  {nickname:'irina_b', name:'Ирина Богданова', role:'Медик клуба', school:'Пешая школа', history:'+++++', registered:'2010-09-28',
   city:'Уфа', birthday:[16, 2], about:'Врач. Помогу собрать аптечку и проведу занятие по первой помощи.'},
  {nickname:'saveliev', name:'Михаил Савельев', role:'Участник', school:'Лыжная школа', history:'+++++', registered:'2014-12-07'},
  {nickname:'lera_p', name:'Валерия Прохорова', role:'Участник', school:'Горная школа', history:'+++++', registered:'2019-10-19', city:'Уфа'},
  {nickname:'egorov', name:'Фёдор Егоров', role:'Участник', school:'Велошкола', history:'+++++', registered:'2012-06-25'},
  {nickname:'alisa', name:'Алиса Зимина', role:'Участник', school:'Пешая школа', history:'----+', registered:'2026-03-08',
   city:'Уфа', about:'Недавно в клубе. Хочу увидеть Нугуш и Иремель.'},
  {nickname:'zhukov', name:'Степан Жуков', role:'Участник', school:'Лыжная школа', history:'+++++', registered:'2011-02-16',
   city:'Мелеуз', birthday:[1, 12]},
  {nickname:'sokol', name:'Андрей Соколов', registered:'2008-04-10', city:'Челябинск', about:'Собираю старые фотографии клуба.'},
  {nickname:'marina_b', name:'Марина Белова', registered:'2014-07-01', city:'Уфа', birthday:[18, 7]},
  {nickname:'volk', name:'Илья Волков', registered:'2012-11-05', city:'Уфа', birthday:[23, 10], about:'Горы, скалы и зимние походы.'},
  {nickname:'larina', name:'Ольга Ларина', registered:'2008-02-02'},
  {nickname:'orlov', name:'Антон Орлов', registered:'2009-01-15', city:'Стерлитамак'},
  {nickname:'mironova', name:'Елена Миронова', registered:'2012-08-08', birthday:[6, 1]},
  {nickname:'kot', name:'Павел Котов', registered:'2008-06-03', city:'Уфа', about:'Еду, если есть место в машине.'},
  {nickname:'zorina', name:'Ирина Зорина', registered:'2007-05-18'},
  {nickname:'novik', name:'Сергей Новиков', registered:'2010-04-11', city:'Миасс'}
].map((person, i) => ({...person, tone:i % 4}));

const nicknames = new Map(people.map(person => [person.name, person.nickname]));
