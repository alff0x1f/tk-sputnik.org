// Shared by the topic editor and the comment fields.
const modifier = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘' : 'Ctrl+';
const newId = () => Date.now().toString(36) + '-' + Math.random().toString(36).slice(2);

const photoLimit = 10;
const photoSide = 1600;
const photoTypes = ['image/jpeg', 'image/png', 'image/webp'];
const smiliesPath = '/static/demo/smilies/';
const smilies = {smile:':)', biggrin:':D', wink:';)', tease:':P', blush:':oops:', dirol:'8)',
  lol:':lol:', rofl:':ROFL:', pardon:':pardon:', wacko:'%)', drinks:':beer:'};
// In a comment an old smiley is its name between colons, because «8)» is also normal text.
const smileyPattern = new RegExp(`:(${Object.keys(smilies).join('|')}):`, 'g');
const smileyCodes = text => text.replace(smileyPattern, (_, name) => smilies[name]);

// Drafts are in IndexedDB because localStorage is too small for photos.
let draftDatabase = null;
let draftWork = Promise.resolve();

function openDraftDatabase() {
  draftDatabase ??= new Promise((resolve, reject) => {
    const request = indexedDB.open('club-demo', 1);
    request.onupgradeneeded = () => request.result.createObjectStore('drafts');
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => {
      draftDatabase = null;
      reject(request.error);
    };
  });
  return draftDatabase;
}

// Each step waits for the one before it, so an old save never comes after a delete.
function draftStore(mode, action) {
  const step = draftWork.then(async () => {
    const database = await openDraftDatabase();
    return new Promise((resolve, reject) => {
      const transaction = database.transaction('drafts', mode);
      const request = action(transaction.objectStore('drafts'));
      transaction.oncomplete = () => resolve(request.result);
      transaction.onerror = transaction.onabort = () => reject(transaction.error);
    });
  });
  draftWork = step.catch(() => {});
  return step;
}

async function shrinkPhoto(file) {
  const bitmap = await createImageBitmap(file);
  const scale = Math.min(1, photoSide / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(1, Math.round(bitmap.width * scale));
  canvas.height = Math.max(1, Math.round(bitmap.height * scale));
  canvas.getContext('2d').drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close();
  const blob = await new Promise(resolve => canvas.toBlob(resolve, file.type, .85));
  if (!blob) throw new Error('Cannot encode the photo');
  return {blob, width:canvas.width, height:canvas.height};
}
