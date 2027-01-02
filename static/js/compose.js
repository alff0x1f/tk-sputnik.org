// Shared by the comment fields and the topic editor: the drafts, the limits and the request to the server.
const draftLifetime = 30 * 24 * 60 * 60000;
const answerTimeout = 30000;
// The server stops to read a request with photos after 5 minutes, and then it needs time for the previews.
const photosTimeout = 6 * 60000;
const requestLimit = 50 * 1024 * 1024;
const photoSide = 1600;
const photoWeight = 3 * 1024 * 1024;

export const photoTypes = ['image/jpeg', 'image/png', 'image/webp'];

export const plural = (n, one, few, many) => ({one, few})[new Intl.PluralRules('ru').select(n)] || many;

// The server counts characters in the same way. The length of a string counts most emoji as two.
export const countCharacters = text => [...text].length;

// crypto.randomUUID is not there without HTTPS.
export const newId = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), byte => byte.toString(16).padStart(2, '0')).join('');

// IndexedDB has space for photos. The key of a draft starts with the account, so a member never gets the draft of another one.
let database;

function openDatabase() {
  database ??= new Promise((resolve, reject) => {
    const request = indexedDB.open('sputnik', 2);
    request.onupgradeneeded = () => {
      for (const name of ['drafts', 'photos']) {
        if (!request.result.objectStoreNames.contains(name)) request.result.createObjectStore(name, {keyPath: 'key'});
      }
    };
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
  const transaction = (await openDatabase()).transaction(['drafts', 'photos'], mode);
  return new Promise((resolve, reject) => {
    const request = action(transaction.objectStore('drafts'), transaction.objectStore('photos'));
    transaction.oncomplete = () => resolve(request?.result);
    transaction.onerror = transaction.onabort = () => reject(transaction.error);
  });
}

export const readDrafts = prefix => transact('readonly', store => store.getAll(IDBKeyRange.bound(prefix, prefix + '\uffff')));

// The key of a photo is the key of its draft and its own ID.
const photoKey = (draftKey, id) => `${draftKey}#${id}`;
const photoRange = draftKey => IDBKeyRange.bound(photoKey(draftKey, ''), photoKey(draftKey, '\uffff'));

// Only new photos go into the database, so a change of the text does not write all of them again.
function storePhotos(store, draftKey, photos) {
  const request = store.getAllKeys(photoRange(draftKey));
  request.onsuccess = () => {
    const unused = new Set(request.result);
    for (const {id, blob} of photos) {
      const key = photoKey(draftKey, id);
      if (!unused.delete(key)) store.put({key, id, blob});
    }
    for (const key of unused) store.delete(key);
  };
}

export const saveDraft = (draft, photos = []) => transact('readwrite', (drafts, files) => {
  storePhotos(files, draft.key, photos);
  return drafts.put({...draft, photos: photos.map(({id}) => id), saved: Date.now()});
});

// A draft that is newer than the sent message is from a different tab, and it stays.
export const deleteDraft = (key, sentAt = Infinity) => transact('readwrite', (drafts, files) => {
  const request = drafts.get(key);
  request.onsuccess = () => {
    if (request.result?.saved > sentAt) return;
    storePhotos(files, key, []);
    drafts.delete(key);
  };
});

// The photos that the browser lost are not in the result.
export async function readPhotos(draft) {
  const stored = await transact('readonly', (_, files) => files.getAll(photoRange(draft.key)));
  const blobs = new Map(stored.map(({id, blob}) => [id, blob]));
  return (draft.photos || []).filter(id => blobs.has(id)).map(id => openPhoto(id, blobs.get(id)));
}

const openPhoto = (id, blob) => ({id, blob, url: URL.createObjectURL(blob)});

// shrinkPhoto also removes the place where the photo was taken.
async function shrinkPhoto(file) {
  const bitmap = await createImageBitmap(file);
  const scale = Math.min(1, photoSide / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(1, Math.round(bitmap.width * scale));
  canvas.height = Math.max(1, Math.round(bitmap.height * scale));
  const context = canvas.getContext('2d');
  context.fillStyle = 'white';
  context.fillRect(0, 0, canvas.width, canvas.height);
  context.imageSmoothingQuality = 'high';
  context.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close();
  for (const quality of [0.85, 0.7, 0.5]) {
    const blob = await new Promise(resolve => canvas.toBlob(resolve, 'image/jpeg', quality));
    if (blob && blob.size <= photoWeight) return openPhoto(newId(), blob);
  }
  throw new Error('Cannot encode the photo');
}

// addPhotos gives each ready photo to the "add" function, and returns a message about the files that it did not add.
export async function addPhotos(files, {limit, count, add, place}) {
  const wrong = [];
  const extra = [];
  for (const file of files) {
    if (!photoTypes.includes(file.type)) {
      wrong.push(file.name);
    } else if (count() >= limit) {
      extra.push(file.name);
    } else {
      try {
        add(await shrinkPhoto(file));
      } catch {
        wrong.push(file.name);
      }
    }
  }
  return [
    wrong.length ? `Не удалось добавить: ${wrong.join(', ')}. Нужны фото JPEG, PNG или WebP.` : '',
    extra.length ? `В ${place} может быть до ${limit} фото. Не добавлены: ${extra.join(', ')}.` : ''
  ].filter(Boolean).join(' ');
}

// Excel and Word also put a picture of the text on the clipboard. The text is more important.
export function pastedPhotos(clipboard) {
  const files = [...clipboard.files].filter(file => file.type.startsWith('image/'));
  if (!files.length) return [];
  const html = new DOMParser().parseFromString(clipboard.getData('text/html'), 'text/html');
  return html.body.textContent.trim() ? [] : files;
}

export const hasFiles = event => !!event.dataTransfer?.types.includes('Files');

async function deleteOldDrafts() {
  for (const {key, saved} of await transact('readonly', store => store.getAll())) {
    if (Date.now() - saved > draftLifetime) await deleteDraft(key);
  }
}

deleteOldDrafts().catch(() => {});

// send returns the answer of the server, or throws an error with a message for the person.
export async function send(address, fields, {photos = [], action = 'отправить'} = {}) {
  const body = new FormData();
  for (const [name, value] of Object.entries(fields)) body.append(name, value ?? '');
  for (const {id, blob} of photos) body.append('photo', blob, id);
  // The form has some text around each part.
  const size = new Blob([...Object.values(fields).map(value => value ?? ''), ...photos.map(({blob}) => blob)]).size + 1000 * (photos.length + 10);
  if (size > requestLimit) throw new Error('Фото вместе занимают больше 50 МБ. Уберите часть фото.');
  let response;
  let text;
  try {
    response = await fetch(address + (photos.length ? '?photos' : ''),
      {method: 'POST', body, signal: AbortSignal.timeout(photos.length ? photosTimeout : answerTimeout)});
    text = await response.text();
  } catch {
    throw new Error(`Не удалось ${action}: нет связи с сервером. Текст сохранён, попробуйте ещё раз.`);
  }
  if (response.ok) return {text, address: response.headers.get('Location')};
  if ([400, 409, 413, 422].includes(response.status)) throw new Error(text.trim());
  if (response.status === 404) throw new Error(`Не удалось ${action}: страница больше недоступна или вы вышли из аккаунта. Текст сохранён.`);
  throw new Error('Сервер не ответил как нужно. Текст сохранён, попробуйте ещё раз чуть позже.');
}

const openedKey = 'opened-message';

// A new fragment does not load a page that is already open.
export function openPage(target) {
  const next = new URL(target, location.href);
  if (next.pathname + next.search !== location.pathname + location.search) {
    location.assign(next);
    return;
  }
  // After a reload, the browser goes to the old place and not to the fragment.
  sessionStorage.setItem(openedKey, next.hash);
  history.replaceState(null, '', next);
  location.reload();
}

// The last message can be under the comment field, so the field must be on the page before this.
export function showOpened() {
  const target = sessionStorage.getItem(openedKey);
  if (!target) return;
  sessionStorage.removeItem(openedKey);
  history.scrollRestoration = 'manual';
  document.querySelector(target)?.scrollIntoView();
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
