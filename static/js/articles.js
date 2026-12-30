const form = document.getElementById('article-years');
const topics = document.querySelector('.article-filters nav');
const filters = document.querySelector('.article-filters');
const topic = topics.querySelector('[aria-current]');

// The page numbers show only after the start of the cards goes above the window. They are not on the page yet.
function togglePages() {
  const cards = document.querySelector('.article-cards');
  document.querySelector('.list-head')?.classList.toggle('is-shown', cards.getBoundingClientRect().top < 0);
}

filters.classList.add('has-floating-pages');
addEventListener('scroll', togglePages, {passive: true});

form.querySelector('button').hidden = true;
form.addEventListener('change', () => form.requestSubmit());
// The browser can keep the old choice when the person comes back to this page.
addEventListener('pageshow', () => form.reset());

if (topic) topics.scrollLeft = topic.offsetLeft - topics.offsetLeft - (topics.clientWidth - topic.offsetWidth) / 2;
