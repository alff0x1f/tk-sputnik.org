const dialog = document.getElementById('auth-dialog');

function showPanel(name) {
  for (const panel of dialog.querySelectorAll('[data-panel]')) {
    panel.hidden = panel.dataset.panel !== name;
  }
  dialog.querySelector(`[data-panel="${name}"] input`).focus();
}

document.getElementById('login-open').addEventListener('click', () => {
  dialog.showModal();
  showPanel('login');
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
      location.reload();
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
