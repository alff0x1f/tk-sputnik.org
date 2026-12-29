const lead = $('.lead');
const cards = [...document.querySelectorAll('.card')];
const topicLinks = [...document.querySelectorAll('.filters nav a')];
const year = $('#year');

function articlesAddress(topic, year) {
  const params = new URLSearchParams();
  if (topic) params.set('topic', topic);
  if (year) params.set('year', year);
  return location.pathname + (params.size ? '?' + params : '');
}

function showArticles() {
  const params = new URLSearchParams(location.search);
  const topic = params.get('topic') || '';
  year.value = params.get('year') || '';
  const filtered = !!(topic || params.get('year'));
  lead.hidden = filtered;
  for (const card of cards) {
    card.hidden = filtered
      ? !!topic && card.dataset.topic !== topic || params.has('year') && card.dataset.year !== params.get('year')
      : 'lead' in card.dataset;
  }
  for (const link of topicLinks) {
    link.setAttribute('aria-current', link.dataset.topic === topic);
    link.href = articlesAddress(link.dataset.topic, year.value);
  }
  $('.no-articles').hidden = cards.some(card => !card.hidden);
}

function openArticles(address) {
  history.pushState(null, '', address);
  showArticles();
}

for (const link of [...topicLinks, $('.no-articles a')]) {
  link.onclick = event => {
    if (event.metaKey || event.ctrlKey || event.shiftKey) return;
    event.preventDefault();
    openArticles(link.href);
  };
}
year.onchange = () => openArticles(articlesAddress(new URLSearchParams(location.search).get('topic'), year.value));
window.addEventListener('popstate', showArticles);

for (const article of [lead, ...cards]) {
  const title = article.querySelector('h2 button');
  title.onclick = () => {
    const image = article.querySelector('img');
    show(title.textContent, `<div class="article-preview">
      ${image ? image.outerHTML : ''}
      <p>${article.querySelector('.card-excerpt').innerHTML}</p>
      ${article.querySelector('.card-about').outerHTML}
      <p class="note">В демо доступно только начало статьи.</p>
    </div>`);
  };
}
showArticles();
