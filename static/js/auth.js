const dialog = document.getElementById('auth-dialog');
// The page that the person wanted before the login. It is empty for the open page.
let wantedAddress = '';

function showPanel(name) {
  for (const panel of dialog.querySelectorAll('[data-panel]')) {
    panel.hidden = panel.dataset.panel !== name;
  }
  dialog.querySelector(`[data-panel="${name}"] input`).focus();
}

function openDialog(address) {
  wantedAddress = address;
  dialog.showModal();
  showPanel('login');
}

function openWantedPage() {
  const next = new URL(wantedAddress || location.href, location.href);
  if (next.pathname !== location.pathname) {
    location.assign(next);
    return;
  }
  // A new fragment does not load the page again.
  if (wantedAddress) history.replaceState(null, '', next);
  location.reload();
}

document.getElementById('login-open').addEventListener('click', () => openDialog(''));
document.addEventListener('login-request', event => openDialog(event.detail));
document.addEventListener('click', event => {
  const link = event.target.closest('a[data-login]');
  if (!link || event.ctrlKey || event.metaKey || event.shiftKey) return;
  event.preventDefault();
  openDialog(link.href);
});

dialog.addEventListener('click', event => {
  if (event.target.closest('[data-close]')) dialog.close();
  const link = event.target.closest('[data-show]');
  if (link) showPanel(link.dataset.show);
});

// The next person at a shared computer must not find a typed password.
dialog.addEventListener('close', () => {
  for (const input of dialog.querySelectorAll('[type=password]')) input.value = '';
});

dialog.addEventListener('submit', async event => {
  event.preventDefault();
  const form = event.target;
  const submit = form.querySelector('.button-primary');
  const error = form.querySelector('.form-error');
  if (submit.disabled) return;
  submit.disabled = true;
  error.textContent = '';
  try {
    const response = await fetch(form.action, {method: 'POST', body: new URLSearchParams(new FormData(form))});
    if (response.status === 204) {
      openWantedPage();
      return;
    }
    if (response.status !== 422) throw new Error(`status ${response.status}`);
    const panel = form.parentElement;
    panel.innerHTML = await response.text();
    panel.querySelector(panel.querySelector('[name=username]').value ? '[name=password]' : '[name=username]').focus();
  } catch {
    error.textContent = 'Сервер не ответил как нужно. Попробуйте ещё раз чуть позже.';
    submit.disabled = false;
  }
});
