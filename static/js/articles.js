const form = document.getElementById('article-years');
const topics = document.querySelector('.article-filters nav');
const topic = topics.querySelector('[aria-current]');

form.querySelector('button').hidden = true;
form.addEventListener('change', () => form.requestSubmit());
// The browser can keep the old choice when the person comes back to this page.
addEventListener('pageshow', () => form.reset());

if (topic) topics.scrollLeft = topic.offsetLeft - topics.offsetLeft - (topics.clientWidth - topic.offsetWidth) / 2;
