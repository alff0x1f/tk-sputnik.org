// The menu «⋯» closes after Escape, after a click outside it, and when the keyboard leaves it.
const menu = document.querySelector('.action-menu');

document.addEventListener('click', event => {
  if (menu && !menu.contains(event.target)) menu.open = false;
});
menu?.addEventListener('keydown', event => {
  if (event.key !== 'Escape' || !menu.open) return;
  menu.open = false;
  menu.querySelector('summary').focus();
});
menu?.addEventListener('focusout', event => {
  if (event.relatedTarget && !menu.contains(event.relatedTarget)) menu.open = false;
});
// After a long title, the menu of a list would go past the right side of the screen.
menu?.addEventListener('toggle', () => {
  menu.classList.remove('action-menu-left');
  const isOutside = menu.lastElementChild.getBoundingClientRect().right > document.documentElement.clientWidth;
  menu.classList.toggle('action-menu-left', menu.open && isOutside);
});
// Without this, the menu is open again after Back.
addEventListener('pagehide', () => { if (menu) menu.open = false; });
