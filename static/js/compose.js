// Shared by the comment fields and the topic editor: the drafts, the limits and the request to the server.
const draftLifetime = 30 * 24 * 60 * 60000;
const answerTimeout = 30000;

export const plural = (n, one, few, many) => ({one, few})[new Intl.PluralRules('ru').select(n)] || many;

// The server counts characters in the same way. The length of a string counts most emoji as two.
export const countCharacters = text => [...text].length;

// crypto.randomUUID is not there without HTTPS.
export const newId = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), byte => byte.toString(16).padStart(2, '0')).join('');

// IndexedDB has space for photos. The key of a draft starts with the account, so a member never gets the draft of another one.
let database;

function openDatabase() {
  database ??= new Promise((resolve, reject) => {
    const request = indexedDB.open('sputnik', 1);
    request.onupgradeneeded = () => request.result.createObjectStore('drafts', {keyPath: 'key'});
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => {
      database = undefined;
      reject(request.error);
    };
  });
  return database;
}

// The action returns a request, and its result is the result of the transaction.
async function transact(mode, action) {
  const transaction = (await openDatabase()).transaction('drafts', mode);
  return new Promise((resolve, reject) => {
    const request = action(transaction.objectStore('drafts'));
    transaction.oncomplete = () => resolve(request?.result);
    transaction.onerror = transaction.onabort = () => reject(transaction.error);
  });
}

export const readDrafts = prefix => transact('readonly', store => store.getAll(IDBKeyRange.bound(prefix, prefix + '\uffff')));

export const saveDraft = draft => transact('readwrite', store => store.put({...draft, saved: Date.now()}));

export const deleteDraft = key => transact('readwrite', store => store.delete(key));

async function deleteOldDrafts() {
  for (const {key, saved} of await transact('readonly', store => store.getAll())) {
    if (Date.now() - saved > draftLifetime) await deleteDraft(key);
  }
}

deleteOldDrafts().catch(() => {});

// send returns the answer of the server, or throws an error with a message for the person.
export async function send(address, fields, action = 'отправить') {
  const body = new FormData();
  for (const [name, value] of Object.entries(fields)) body.append(name, value ?? '');
  let response;
  let text;
  try {
    response = await fetch(address, {method: 'POST', body, signal: AbortSignal.timeout(answerTimeout)});
    text = await response.text();
  } catch {
    throw new Error(`Не удалось ${action}: нет связи с сервером. Текст сохранён, попробуйте ещё раз.`);
  }
  if (response.ok) return {text, address: response.headers.get('Location')};
  if ([400, 409, 413, 422].includes(response.status)) throw new Error(text.trim());
  if (response.status === 404) throw new Error(`Не удалось ${action}: страница больше недоступна или вы вышли из аккаунта. Текст сохранён.`);
  throw new Error('Сервер не ответил как нужно. Текст сохранён, попробуйте ещё раз чуть позже.');
}

// The login form is on the page only for a guest. After the login, the address opens.
export function requestLogin(address) {
  document.dispatchEvent(new CustomEvent('login-request', {detail: address}));
}

// The keyboard of iOS covers the bottom of the page and does not change its height.
export function liftAboveKeyboard(panel) {
  if (!window.visualViewport) return;
  const lift = () => {
    const covered = innerHeight - visualViewport.height - visualViewport.offsetTop;
    panel.style.bottom = visualViewport.scale === 1 ? Math.max(0, covered) + 'px' : '';
  };
  visualViewport.addEventListener('resize', lift);
  visualViewport.addEventListener('scroll', lift);
}

// A page from the memory of the browser can be from before a login, a logout or a sent message.
addEventListener('pageshow', event => { if (event.persisted) location.reload(); });
