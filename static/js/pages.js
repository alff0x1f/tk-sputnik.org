// Loads the next pages of a list at its end. Without this script, the link «Дальше» opens them.
const loadDistance = 1200;
// Safari permits 100 changes of the history in 30 seconds.
const historyInterval = 400;

const nav = document.querySelector('.page-numbers');
const navs = new Map();
const listName = document.querySelector('.list-name');
const lateLine = document.querySelector('.list-head-late');
const heading = document.querySelector('.page-header h1');
let shownPage;
let historyTimer;

const blocks = () => [...document.querySelectorAll('[data-page]')];
const nextLink = root => root.querySelector('.next-page');
const readingLine = () => document.querySelector('.list-head').getBoundingClientRect().bottom + 1;

// Each page has the page numbers with its own mark, so the script does not make them.
function remember(block, root) {
  navs.set(block.dataset.page, [...root.querySelector('.page-numbers').childNodes]);
}

function currentBlock() {
  // A short last page never comes to the top of the window.
  const isEnd = innerHeight + scrollY >= document.documentElement.scrollHeight - 1;
  if (isEnd && !nextLink(document)) return blocks().at(-1);
  const line = readingLine();
  return blocks().findLast(block => block.getBoundingClientRect().top <= line) || blocks()[0];
}

function centerMark() {
  const mark = nav.querySelector('[aria-current]');
  if (mark) nav.scrollLeft = mark.offsetLeft - nav.offsetLeft - (nav.clientWidth - mark.offsetWidth) / 2;
}

// The name in the sticky line replaces the heading that is out of view.
function showName() {
  listName?.classList.toggle('is-shown', heading.getBoundingClientRect().bottom <= 0);
  const top = blocks()[0].getBoundingClientRect().top;
  lateLine?.classList.toggle('is-shown', top < 0);
  // A short last page cannot scroll far enough for the late line, so there it is a usual line.
  const maxScroll = document.documentElement.scrollHeight - innerHeight;
  if (!nextLink(document) && maxScroll <= top + scrollY) lateLine?.classList.remove('list-head-late');
}

function update() {
  const page = currentBlock().dataset.page;
  if (page !== shownPage) {
    const focused = nav.contains(document.activeElement) && document.activeElement.href;
    shownPage = page;
    nav.replaceChildren(...navs.get(page));
    if (focused) [...nav.querySelectorAll('a')].find(link => link.href === focused)?.focus({preventScroll: true});
    centerMark();
  }
  showName();
  historyTimer ||= setTimeout(savePosition, historyInterval);
}

// The address opens the page of the server, and the state has the exact place on it.
function savePosition() {
  historyTimer = undefined;
  const address = new URL(location.href);
  const opened = address.searchParams.get('page') || '1';
  if (opened !== shownPage) {
    address.hash = '';
    if (shownPage === '1') address.searchParams.delete('page');
    else address.searchParams.set('page', shownPage);
  }
  const line = readingLine();
  const item = [...currentBlock().children].find(child => child.getBoundingClientRect().bottom > line);
  const isAbove = blocks()[0].getBoundingClientRect().top > line;
  const place = isAbove || !item ? {scroll: scrollY} : {id: item.id, top: item.getBoundingClientRect().top};
  history.replaceState({place}, '', address);
}

function restorePosition() {
  const place = history.state?.place;
  if (!place) return;
  const item = place.id && document.getElementById(place.id);
  if (item) scrollBy(0, item.getBoundingClientRect().top - place.top);
  else if (place.scroll !== undefined) scrollTo(0, place.scroll);
}

async function load(link) {
  try {
    const response = await fetch(link.href);
    if (!response.ok) throw new Error(`status ${response.status}`);
    const loaded = new DOMParser().parseFromString(await response.text(), 'text/html');
    const block = loaded.querySelector('[data-page]');
    remember(block, loaded);
    // A new post moves the others to the next pages, so an item can come again.
    for (const item of [...block.children]) {
      if (document.getElementById(item.id)) item.remove();
    }
    const next = nextLink(loaded);
    link.replaceWith(block, ...(next ? [next] : []));
    if (next) observer.observe(next);
    update();
    document.dispatchEvent(new CustomEvent('page-load', {detail: loaded}));
  } catch (error) {
    // The link stays on the page and works.
    console.warn('load the next page', error);
  }
}

const observer = new IntersectionObserver(entries => {
  for (const {isIntersecting, target} of entries) {
    if (!isIntersecting) continue;
    observer.unobserve(target);
    load(target);
  }
}, {rootMargin: `0px 0px ${loadDistance}px`});

if (nav && blocks().length) {
  remember(blocks()[0], document);
  shownPage = blocks()[0].dataset.page;
  history.scrollRestoration = 'manual';
  restorePosition();
  centerMark();
  showName();
  addEventListener('popstate', restorePosition);
  addEventListener('scroll', update, {passive: true});
  addEventListener('resize', () => {
    centerMark();
    showName();
  });
  if (nextLink(document)) observer.observe(nextLink(document));
}
