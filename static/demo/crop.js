const avatarSize = 256;
const frameSize = 232;
const maxZoom = 4;

const cropDialog = document.createElement('dialog');
cropDialog.className = 'crop';
cropDialog.setAttribute('aria-labelledby', 'crop-title');
cropDialog.innerHTML = `<h2 id="crop-title">Выберите часть фото</h2>
  <div class="crop-stage" tabindex="0" role="group" aria-label="Фото. Двигайте его мышью или стрелками">
    <img alt="" draggable="false"><span class="crop-frame"></span>
  </div>
  <label>Масштаб <input type="range" min="1" max="${maxZoom}" step="0.01"></label>
  <div class="row"><button type="button" class="primary">Готово</button><button type="button" class="cancel">Отмена</button></div>`;
document.body.append(cropDialog);

// Returns the square as a JPEG in a data: address, or null after a cancel. A file that is not a photo gives an error.
async function cropPhoto(file) {
  const url = URL.createObjectURL(file);
  try {
    const photo = cropDialog.querySelector('img');
    photo.src = url;
    await photo.decode();
    return await askForSquare(photo);
  } finally {
    URL.revokeObjectURL(url);
  }
}

function askForSquare(photo) {
  const stage = cropDialog.querySelector('.crop-stage');
  const range = cropDialog.querySelector('input');
  const {naturalWidth:width, naturalHeight:height} = photo;
  // The center of the frame is in pixels of the photo, so a zoom does not move it.
  let x = width / 2;
  let y = height / 2;
  let zoom = 1;
  const scale = () => frameSize / Math.min(width, height) * zoom;
  const clamp = (value, min, max) => Math.min(Math.max(value, min), max);

  function draw() {
    const half = frameSize / scale() / 2;
    x = clamp(x, half, width - half);
    y = clamp(y, half, height - half);
    photo.style.width = width * scale() + 'px';
    photo.style.height = height * scale() + 'px';
    photo.style.transform = `translate(${-x * scale()}px, ${-y * scale()}px)`;
    range.value = zoom;
  }
  function move(dx, dy) {
    x -= dx / scale();
    y -= dy / scale();
    draw();
  }
  // The place of the photo under the pointer stays under it.
  function zoomAt(next, {clientX, clientY}) {
    const box = stage.getBoundingClientRect();
    const dx = clientX - box.left - box.width / 2;
    const dy = clientY - box.top - box.height / 2;
    const before = scale();
    zoom = clamp(next, 1, maxZoom);
    x += dx / before - dx / scale();
    y += dy / before - dy / scale();
    draw();
  }

  const pointers = new Map();
  const middle = () => {
    const points = [...pointers.values()];
    const sum = points.reduce((a, b) => ({clientX:a.clientX + b.clientX, clientY:a.clientY + b.clientY}));
    return {clientX:sum.clientX / points.length, clientY:sum.clientY / points.length};
  };
  const distance = () => {
    const [a, b] = pointers.values();
    return b ? Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY) : 0;
  };
  stage.onpointerdown = event => {
    if (event.button || pointers.size === 2) return;
    stage.setPointerCapture(event.pointerId);
    pointers.set(event.pointerId, {clientX:event.clientX, clientY:event.clientY});
  };
  stage.onpointermove = event => {
    if (!pointers.has(event.pointerId)) return;
    const from = middle();
    const spread = distance();
    pointers.set(event.pointerId, {clientX:event.clientX, clientY:event.clientY});
    const to = middle();
    move(to.clientX - from.clientX, to.clientY - from.clientY);
    if (spread) zoomAt(zoom * distance() / spread, to);
  };
  stage.onlostpointercapture = event => pointers.delete(event.pointerId);
  stage.onwheel = event => {
    event.preventDefault();
    zoomAt(zoom * Math.exp(-event.deltaY * (event.deltaMode ? 0.05 : 0.002)), event);
  };
  stage.onkeydown = event => {
    const step = {ArrowLeft:[10, 0], ArrowRight:[-10, 0], ArrowUp:[0, 10], ArrowDown:[0, -10]}[event.key];
    if (!step) return;
    event.preventDefault();
    move(...step);
  };
  range.oninput = () => {
    zoom = Number(range.value);
    draw();
  };

  return new Promise(resolve => {
    let result = null;
    cropDialog.querySelector('.primary').onclick = () => {
      const canvas = document.createElement('canvas');
      canvas.width = canvas.height = avatarSize;
      const context = canvas.getContext('2d');
      context.fillStyle = 'white';
      context.fillRect(0, 0, avatarSize, avatarSize);
      context.imageSmoothingQuality = 'high';
      const side = frameSize / scale();
      context.drawImage(photo, x - side / 2, y - side / 2, side, side, 0, 0, avatarSize, avatarSize);
      result = canvas.toDataURL('image/jpeg', 0.9);
      cropDialog.close();
    };
    cropDialog.querySelector('.cancel').onclick = () => cropDialog.close();
    cropDialog.onclose = () => resolve(result);
    draw();
    cropDialog.showModal();
    stage.focus();
  });
}
