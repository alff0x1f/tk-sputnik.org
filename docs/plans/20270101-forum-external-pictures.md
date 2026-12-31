# External pictures of the old forum

## Overview

Posts of the old forum show pictures from other servers only as a link: «Изображение (pp.vk.me)». After this work, they
show the picture from our own copy, in the same way as the attachments since commit cbed2a8.

The pictures disappear as old servers close, so a new command downloads them one time. Then a repeated `phpbb-import`
writes the HTML of the posts again.

Done means: the command and the import work, and the post `/topics/8740/#post-122081` shows its four pictures on the local
site after both commands.

## Context

- The posts have 8,039 different `[img]` addresses on about 1,100 domains. A sample of about 320 shows that about 45% are
  alive. About 4,500 posts show «Изображение (…)» now.
- The four pictures of post 122081 are alive. `pp.vk.me` redirects to `pp.userapi.com`.
- `radikal.ru` answers with an HTML page and the code 200 for a dead picture.
- `phpbb-copy` deletes the full schema `phpbb` before each copy.
- `internal/wordpress/download.go` has a downloader for the articles. It has special rules for Google.
- The icon `mobile.png` has three addresses, all with the path end `/images/mobile.png`. The import removes it with an
  expression that looks for the **link** that the converter makes from the picture. A change of that link breaks the removal.
- 1,776 pictures are in a link of the author:
  - 227 link to a picture file. The tag has a small preview and the link has the full picture. Six of six tested full
    pictures on `linkme.ufanet.ru` are alive, up to 2048 px.
  - 1,415 link to a page on the same domain. Most are viewer pages of picture hosts: `fotki.yandex.ru` 494,
    `radikal.ru` 398. But `katushkin.ru` (268) links to the page of a ride.
  - 131 link to a page on a different domain, for example an event.
- An address on `img-fotki.yandex.ru` ends with a size, for example `_XL` (541) or `_L` (179), sometimes with `.jpg` after
  it. The same address with the end `_orig`, without `.jpg`, gives the full picture. In a sample of 12, ten were alive and
  all ten had `_orig`, up to 4928 px and 8 MB.

## Rules

### Which pictures

- All pictures that the parser of the import finds as an image: `[img]` tags, also in quotes, and `<img>` in the posts that
  WordPress made. The download and the import must find the same addresses.
- Not `mobile.png`. It is not downloaded, not shown and not in the reports.
- Plain links to picture files stay links.

### Addresses of one picture

A picture has a list of addresses, the best one first. The first address with a good file wins.

1. If the picture is the only one in a link of the author, and the link goes to a picture file: the address of the link.
   A page `http://radikal.ru/F/<host>/<path>.jpg`, also with `.html` at the end, means the picture `http://<host>/<path>.jpg`.
2. The address of the tag.

Before each address on `img-fotki.yandex.ru` with a size, try the same address with `_orig`. This needs about 2-3 GB more
disk space (rough estimate).

### Download

- The command is `cmd/phpbb-images`, with `make phpbb-images`. It runs only on the computer of the developer.
- The files go into `phpbb-files` in the root of the repository. Git ignores it. The name is the hash of the content, as in
  `internal/media`.
- The table `phpbb.images` connects each downloaded address with its file name. `phpbb-copy` keeps this table and its rows,
  also when the copy fails.
- An address `…/download/file.php?id=N` of the old forum (`forum.veloufa.ru`, and `/forum/` on `veloufa.ru` and
  `www.veloufa.ru`) uses the local file of the attachment N, never the network. The parameter `t=1` means the same file.
  Without a local file, the picture is dead.
- Network: one request at a time to each domain, with a pause of 0.5 s between requests; at most 8 domains in parallel;
  20 s for each picture; at most 64 MB for each file.
- After 3 connection failures in sequence, the command skips the domain until the next run. An HTTP answer with an error code
  is not a connection failure.
- Only JPEG, PNG and GIF that decode fully are good. The content decides, not the header or the name.
- No connections to loopback, private or link-local addresses. The check uses the real IP address of each connection, also
  after a redirect. Tests can switch it off.
- The requests have a general `User-Agent` without personal data (my choice).
- The user can stop the command at any time. All saved files stay usable. The next run downloads only what is missing and
  tries the dead addresses again, also a better address of a picture that has only a worse one.
- The report has the totals, the pictures without a file with the reason and the post IDs, and each file that came from 3 or
  more different addresses. Such a file can be an image «picture deleted».
- A short list in the code has the hashes of these false images. A file from the list counts as dead in the download and in
  the import. The list is empty at first; a person adds the hashes.
- The WordPress download shares only the code for one request with its limits. Its behavior does not change.

### Import

- The new flag `-images` gives the folder, by default `phpbb-files`.
- The originals and the previews go into `MEDIA_DIR/forum`, and the site serves them from `/forum-files/`. No migration.
- The import stops and changes nothing if the table or the folder does not exist, if the table is empty (my choice), or if a
  file from the table is missing. The message says what to run or which flag to check. Without this rule, an import would
  replace good pictures with text.
- A trial checks the files, but writes nothing.
- The report lists the dead pictures with the post ID and the full address of the tag.
- A second import changes nothing.

### Display

| Case | Result |
| --- | --- |
| Normal picture | The preview at its place, as an attachment with a tag: short side at most 320 px. A click opens our original. |
| Height at most 64 px, as a browser shows it | The original in the line of text, without a link of our own. |
| In a link to a picture file, or to a page of a picture host | As the first two rows. The link of the author disappears. |
| In any other link of the author | The picture opens the address of the author, as for attachments. |
| Dead | Gray text «Изображение не сохранилось (radikal.ru)» without a link. The name is the host of the tag. |
| Dead, in any other link of the author | The same gray text, then the link of the author with its text, or with the host name if there is no text. |

- The picture hosts are a short list in the code: Yandex Fotki, `radikal.ru`, `hostingkartinok.com`, `savepic.ru`,
  `savepic.su`, `ipicture.ru`, `fastpic.ru`, `imageshost.ru`, `imageshack.us`, `imagehost.org`. It includes their subdomains.
  `katushkin.ru` is not in it.
- If a link that disappears also has text, the text stays without a link (my choice).
- A link with two or more pictures that goes to a picture file is «any other link» (my choice).
- Pictures in sequence stay one below the other. They do not become tiles.
- A post that has only a picture gets the excerpt «Фото».
- Pages load nothing from other servers.

### Out of scope

Plain links to picture files, WordPress articles, web archives, and the import on the server.

## Validation Commands

- `make generate format lint test`

Every task includes tests for its behaviour, and all these commands pass before the task is done. The tests do not use the
internet.

## Tasks

### Task 1: Download the pictures

`make phpbb-images` saves the pictures and fills `phpbb.images`. The rules «Which pictures», «Addresses of one picture» and
«Download» apply. The command gives the list of addresses of a picture in one place, because the import needs the same list.

- [ ] A run against a local test server saves the good pictures, and reports a 404, an HTML page with the code 200, a damaged picture and a domain that does not answer
- [ ] A second run asks only for what is missing, and a stopped run loses no saved file
- [ ] The full picture wins, and the address of the tag is used if the full picture is dead
- [ ] A redirect to a local network address does not connect
- [ ] `phpbb-copy` keeps the rows of `phpbb.images`

### Task 2: Show the pictures

`phpbb-import` copies the pictures to the site and the posts show them. The rules «Import» and «Display» apply. The README
describes the new command, the flag and the changed steps for the server: copy `phpbb-files` together with the attachments,
make it readable for all, mount it, and replace the older schema `phpbb` if the server has one.

- [ ] Each row of the display table gives the correct HTML, and `mobile.png` is still removed
- [ ] An import without the table, the folder or one of the files stops and changes nothing
- [ ] A trial writes no files, and a second import changes no posts
- [ ] The README has the full sequence for the developer and for the server

## Post-Completion

- Run `make phpbb-images`. It needs more than one hour. Look at the files that came from 3 or more addresses, and add the
  hashes of the false ones to the list in the code.
- Run `make phpbb-trial`, then `make phpbb-import`. Check `/topics/8740/#post-122081`, and a post with a dead picture.
- Measure `phpbb-files` and the growth of `MEDIA_DIR/forum`, and write the sizes in the README.
- Some days later, run `make phpbb-images` again: some servers can be down only for a short time.
- `new.tk-sputnik.org` does not have the photos of cbed2a8 yet. One import there can bring the attachments and these pictures.
