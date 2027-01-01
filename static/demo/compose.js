// Shared by the topic editor and the comment fields.
const modifier = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘' : 'Ctrl+';
const newId = () => Date.now().toString(36) + '-' + Math.random().toString(36).slice(2);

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
