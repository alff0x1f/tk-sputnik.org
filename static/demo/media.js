function mediaUrl(id) {
  return $('#media-files').content.querySelector('[data-id="' + id + '"]').src;
}
