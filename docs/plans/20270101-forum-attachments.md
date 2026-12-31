# Attachments of the old forum

## Overview

The posts of the old forum have photos and files. The site shows only the text «Вложение: y_9e58911a.jpg» for each one. This work imports the files and shows them in the posts: photos as previews that open the original, other files as links that download them.

The work is done when a visitor opens `/topics/7050/?page=2#post-112762` on the local site, sees both photos of the post, and a click on a photo opens the original.

## Context

- The files are in `../django/media/forum/attachments`. `phpbb.attachments.physical_filename` is the name of the file there. Most names have no extension. The files `thumb_*` are previews of phpBB. Do not use them.
- 5,960 attachments belong to posts (`in_message = 0 AND is_orphan = 0`). They are in 3,733 posts, with 10 at most in one post. About 5,000 are JPEG, PNG or GIF images. 540 photos are larger than 1600 px, and the largest files have about 10 MB.
- 4 files are missing: posts 17491 (zip), 17884, 98575 and 98586 (jpg). 3 files are empty: 2 jpg and 1 doc. 617 other files are smaller than `filesize` in the database. In the samples the difference was 1 byte. So `filesize` does not show if a file is good.
- 1,295 attachments have a text in `attach_comment`. It is plain text with HTML entities (`&quot;`), and 27 of these texts have line breaks. None has BBCode or tags.
- 876 posts have an attachment in the text, 42 have one in a quote. In phpBB an attachment without a tag in the text shows below the post.
- The extensions of the other files are doc, docx, xls, xlsx, ppt, pdf, txt, rar, zip, kml, kmz, gpx, plt, wpt, avi and one exe.
- The import of articles already makes such previews (`internal/wordpress/pictures.go`) and serves them (`internal/media`). The styles `.post-body figure` and `.post-tiles` exist. The article files use about 1.9 GB in `media`.
- The local database has the schema `phpbb` and the imported posts, so a real import can run locally. `.env` has the settings.
- `docs/todo/` is not in Git and is not part of this work. Do not commit it.

## Rules

### Storage

- The import writes ready HTML into the posts and files into `MEDIA_DIR/forum`. There is no table for attachments, no migration and no change to the topic pages.
- The name of a file is the hash of its content with an extension, as for articles. The address is `/forum-files/<name>`.
- The code for previews moves from `internal/wordpress` to `internal/media`, and both imports use it. A later feature will use it for photos in new comments. The names, sizes and HTML of the article files must not change.
- The site does not check who asks for a file, because nobody can guess the hash. This is also true for files from hidden channels. The user agreed to this.

### Import

- `phpbb-import` gets the flag `-files` with the directory of the attachments. The default is `../django/media/forum/attachments`. `phpbb-copy` and the schema `phpbb` do not change.
- If the directory does not exist, the import stops with a clear message before it changes anything. If not, an import without the files would replace all photos in the posts with text. (my choice)
- `physical_filename` must never give a file outside this directory.
- The extension from the database tells if an attachment is a photo (jpg, jpeg, png, gif). The content tells the real format of a photo and the extension of its new file.
- A photo has an original and one preview with a short side of 320 px, the same as the thumbnail of the articles. The user chose this size for all forum photos, so do not make the 1024 px size for them. Never enlarge a photo. If it is already small, the original is its preview.
- If a file is missing or empty, or if a photo cannot be decoded, the post shows «Вложение: имя (файл не сохранился)» and the import continues. The report has a list of these files with the post IDs.
- The exe file is «Вложение: имя» without a link, and its file is not written.
- Read and write the files before the import takes the locks that stop the site, as `wordpress-import` does. If the import fails later, the new files stay.
- A second import does not make existing files again, changes no post and keeps all IDs. It restores a file that was lost from `MEDIA_DIR/forum`.
- A trial does the same checks and prints the same report, but writes no files.

### Serving

- Photos open in the browser. All other files are always a download: `application/octet-stream` with `Content-Disposition: attachment`, without a file name in the header. The link has a `download` attribute with the old name.
- Any name that does not match the hash pattern and the known extensions gives 404.

### Look in the post

- A photo with a tag in the text shows at the place of the tag, as one whole preview in its own size: a 4:3 photo is 427×320 px. It is not cropped and not stretched to the width of the post, but it is never wider than the text column. This is also true in a quote.
- Attachments without a tag come after the text, in the order of `attach_id`: first the photos, then the files.
- Exactly one photo without a tag looks the same as a photo in the text. Two or more show as square tiles in `.post-tiles`, from the same preview files. Count only the photos that can be shown. Photos with a tag do not count.
- A click on a photo opens the original in the same tab. A photo inside `[url]` leads to that address instead.
- The old name of a photo is only in `alt`. `attach_comment` is the caption below a photo and the text next to a file. Keep its line breaks and escape it.
- A file is one line with a link and its real size: «маршрут.gpx · 120 КБ», from 1 MB «1,5 МБ». A file with a tag stays at its place. The other files are a list at the end.
- A file inside `[url]` is only text, because links cannot be nested. (my choice)
- If a tag names an attachment that is not in the database, the text «Вложение: имя» stays, as now.
- Images have `loading="lazy"`, `width` and `height`.

### Excerpts in the topic lists

- Names and captions of photos are not in the excerpt. The name and size of a file are.
- If the excerpt is empty and the post shows a photo, the excerpt is «Фото».

### Out of scope

Upload of files, new comments and Markdown, a table of attachments, a photo viewer, attachments of private messages, and the import on the server.

## Validation Commands

- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done.

## Tasks

### Task 1: The site can keep and serve files of the forum

The preview code becomes shared, and `/forum-files/` serves files from `MEDIA_DIR/forum`. See "Storage" and "Serving".

- [x] Both imports can use one set of preview code from `internal/media`, and the existing article tests pass without changes to their expected results
- [x] A photo from `MEDIA_DIR/forum` opens in the browser, and any other file is a download
- [x] Unknown names, unknown extensions and paths give 404

### Task 2: The import shows the attachments in the posts

All rules in "Import", "Look in the post" and "Excerpts" apply. The README describes the flag, the free space (about 2 GB, and the same for a backup), and the steps on the server. There the directory is mounted into the container, and all users must be able to read its files.

- [ ] The tests cover a photo in the text, in a quote and in a link, one and several photos without a tag, a caption, a file, a lost file and the excerpt
- [ ] The tests show that a second import changes nothing and that a trial writes no files
- [ ] `make phpbb-trial` and then `make phpbb-import` finish on the local database, and the report lists the 4 missing and 3 empty files. If other photos cannot be read, the list has them too
- [ ] A second `make phpbb-import` changes no posts
- [ ] On the local site, post 112762 shows two whole photos with a short side of 320 px or less. A post with several photos without a tag shows tiles, a post with a gpx or doc file downloads it with its old name, and all three look right on a wide and on a narrow screen

## Post-Completion

- Look at some posts with photos in different channels and decide if the sizes are good.
- Import on the server: send the attachments directory, update the site, make a backup of the database, run the trial and then the import. The media volume must be in the backup, because the database dump has no files.
