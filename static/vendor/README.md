# Vendored libraries

Copies of the npm releases, without the source map line. To update one, replace its files and the version here.

| Library | Version | License | File in the package |
|---|---|---|---|
| [squire-rte](https://github.com/fastmail/Squire) | 2.4.11 | MIT | `dist/squire.js` |
| [dompurify](https://github.com/cure53/DOMPurify) | 3.5.2 | Apache-2.0 or MPL-2.0 | `dist/purify.min.js` |

`static/demo/editor.js` also calls the private image resizer of Squire to turn it off. Check this after an update.
