// Changes the visual text into Markdown. The server changes it back in internal/markdown, and the two must agree.
const webAddress = /https?:\/\/[^\s\p{Z}<>"«»]+/giu;
const marks = [['bold', '**'], ['strike', '~~'], ['italic', '_']];
const markOf = {B: 'bold', STRONG: 'bold', I: 'italic', EM: 'italic', S: 'strike', DEL: 'strike', STRIKE: 'strike'};
const isSpace = text => /^\s*$/.test(text);

export const isPhoto = node => node.nodeName === 'IMG' && !!node.dataset.photo;
export const isSmiley = node => node.nodeName === 'IMG' && (node.getAttribute('src') || '').startsWith('/static/img/smilies/');
const isBlock = node => ['P', 'DIV', 'H2', 'UL', 'OL', 'BLOCKQUOTE', 'LI'].includes(node.nodeName);

// A cell is one character, or one part that has its own Markdown in "out".
function readCells(nodes, style = {}, cells = []) {
  for (const node of nodes) {
    if (node.nodeType === Node.TEXT_NODE) {
      for (const text of node.data.replace(/[\u200b\ufeff\r]/g, '')) cells.push(text === '\n' ? {isBreak: true, ...style} : {text, ...style});
    } else if (node.nodeName === 'BR') {
      // A photo has a line of its own, so the break after it is not visible.
      if (!cells.at(-1)?.isPhoto) cells.push({isBreak: true, ...style});
    } else if (isPhoto(node)) {
      cells.push({out: `![](photo:${node.dataset.photo})`, isPhoto: true});
    } else if (isSmiley(node)) {
      cells.push({out: node.alt, isPicture: true, ...style});
    } else if (node.nodeName === 'A') {
      readCells(node.childNodes, {...style, link: node.getAttribute('href') || undefined}, cells);
    } else {
      const mark = markOf[node.nodeName];
      readCells(node.childNodes, mark ? {...style, [mark]: true} : style, cells);
    }
  }
  return cells;
}

// A mark in Markdown cannot start or end with a space. Spaces and pictures keep only the marks that go on at both sides.
function trimMarks(cells) {
  const isVisible = cell => cell.text && !isSpace(cell.text);
  let before = {};
  for (let i = 0; i < cells.length;) {
    if (isVisible(cells[i])) {
      before = cells[i++];
      continue;
    }
    let end = i;
    while (end < cells.length && !isVisible(cells[end])) end++;
    const gap = cells.slice(i, end);
    const after = cells[end] || {};
    const isSame = name => before[name] === after[name] && !gap.some(cell => cell.isBreak);
    const isFull = name => gap.every(cell => cell[name] === before[name]);
    const isOneLink = isSame('link') && isFull('link');
    // The marks are one inside another, so a change of an outer mark also ends the inner ones.
    let goesOn = isOneLink;
    const kept = new Set();
    for (const [name] of marks) {
      goesOn &&= isSame(name) && (!before[name] || isFull(name));
      if (goesOn && before[name]) kept.add(name);
    }
    for (const cell of gap) {
      if (!cell.isPicture && !isOneLink) cell.link = undefined;
      for (const [name] of marks) cell[name] = kept.has(name);
    }
    i = end;
  }
}

function trimAddress(address) {
  for (;;) {
    let shorter = address.replace(/[.,;:!?'…]+$/, '');
    if (shorter.endsWith(')') && shorter.split(')').length > shorter.split('(').length) shorter = shorter.slice(0, -1);
    if (shorter === address) return address;
    address = shorter;
  }
}

function isWebAddress(address) {
  try {
    return /^https?:$/.test(new URL(address).protocol);
  } catch {
    return false;
  }
}

// An address that is also its own text becomes one part: <https://example.com>.
function joinAddresses(cells) {
  const result = [];
  for (let i = 0; i < cells.length;) {
    const {link} = cells[i];
    let end = i + 1;
    while (end < cells.length && cells[end].link === link) end++;
    const run = cells.slice(i, end);
    i = end;
    const text = run.map(cell => cell.text || ' ').join('');
    const found = link ? text === link && /^https?:\/\/[^\s\p{Cc}<>]+$/iu.test(link) ? [[0, link]] : []
      : [...text.matchAll(webAddress)].map(match => [match.index, trimAddress(match[0])]).filter(([, address]) => isWebAddress(address));
    // The positions are in the string, and a character of the run can have two units there.
    let position = 0;
    let next = 0;
    while (next < run.length) {
      const match = found.find(([start]) => start === position);
      if (!match) {
        position += (run[next].text || ' ').length;
        result.push(run[next++]);
        continue;
      }
      const stop = position + match[1].length;
      const part = {out: `<${match[1]}>`};
      for (const [name] of marks) part[name] = true;
      while (position < stop) {
        for (const [name] of marks) part[name] &&= run[next][name];
        position += run[next++].text.length;
      }
      result.push(part);
    }
  }
  return result;
}

function escapeCells(cells, smileys) {
  for (const cell of cells) {
    if (cell.text) cell.out = /[\\*_~[\]<]/.test(cell.text) ? '\\' + cell.text : cell.text;
  }
  cells.forEach((cell, i) => {
    if (!':!&'.includes(cell.text || ' ')) return;
    let rest = '';
    for (let next = i + 1; next < cells.length && rest.length < 40 && !cells[next].isBreak; next++) rest += cells[next].out;
    const isMarkup = {
      ':': () => smileys.has(/^([a-z_]+):/.exec(rest)?.[1]),
      '!': () => cells[i + 1]?.link && !cell.link,
      '&': () => /^(?:#\w+|\w+);/.test(rest)
    }[cell.text];
    if (isMarkup()) cell.out = '\\' + cell.text;
  });
}

const escapeAddress = address => address.replace(/&/g, '&amp;').replace(/[\\()<>]/g, '\\$&').replace(/[\s\p{Cc}]/gu, encodeURIComponent);

// The parts of a line in order: {cell}, or {mark, opens} for a mark.
function addMarks(cells) {
  const parts = [];
  let open = [];
  for (const cell of [...cells, {}]) {
    const wanted = [];
    if (cell.link) wanted.push({name: 'link', address: cell.link});
    for (const [name, text] of marks) if (cell[name]) wanted.push({name, text});
    let same = 0;
    while (same < open.length && same < wanted.length && open[same].name === wanted[same].name && open[same].address === wanted[same].address) same++;
    for (const {name, text, address} of open.slice(same).reverse()) parts.push({out: text || `](${escapeAddress(address)})`, mark: name});
    for (const {name, text} of wanted.slice(same)) parts.push({out: text || '[', mark: name, opens: true});
    open = [...open.slice(0, same), ...wanted.slice(same)];
    if (cell.out) parts.push({out: cell.out, cell});
  }
  return parts;
}

function kindOf(character) {
  if (!character || isSpace(character)) return 'space';
  if (/^[!-/:-@[-`{-~]$/.test(character)) return 'sign';
  return /^[\p{L}\p{N}]$/u.test(character) ? 'letter' : 'other';
}

// A mark next to a letter is often plain text in Markdown: а**«б»**в. With the code of the letter it is always a mark.
function protectMarks(parts) {
  const first = part => part && [...part.out][0];
  const last = part => part && [...part.out].at(-1);
  for (let changed = true; changed;) {
    changed = false;
    parts.forEach((part, i) => {
      if (!part.mark || part.mark === 'link') return;
      const previous = parts[i - 1];
      if (part.mark === 'strike' && previous?.cell && last(previous) === '~') {
        // Goldmark does not see a mark after this sign.
        previous.out = '&#126;';
        changed = true;
      }
      const [outside, inside] = part.opens ? [parts[i - 1], parts[i + 1]] : [parts[i + 1], parts[i - 1]];
      const outsideKind = kindOf(part.opens ? last(outside) : first(outside));
      const insideKind = kindOf(part.opens ? first(inside) : last(inside));
      if (['space', 'sign'].includes(outsideKind) || part.mark !== 'italic' && insideKind === 'letter') return;
      outside.out = `&#${outside.cell.text.codePointAt(0)};`;
      changed = true;
    });
  }
}

function lineText(cells, smileys) {
  const isBlank = cell => !cell.out && isSpace(cell.text);
  while (cells.length && isBlank(cells.at(-1))) cells.pop();
  let parts = joinAddresses(cells);
  escapeCells(parts, smileys);
  parts = addMarks(parts);
  protectMarks(parts);
  return parts.map(part => part.out).join('')
    .replace(/^\s/, space => `&#${space.charCodeAt(0)};`)
    .replace(/^(#{1,6})(?=\s|$)/, '\\$1')
    .replace(/^([>]|[-+](?=\s|$))/, '\\$1')
    .replace(/^(\d{1,9})([.)])(?=\s|$)/, '$1\\$2');
}

function readLines(nodes, smileys) {
  const cells = readCells(nodes);
  trimMarks(cells);
  const lines = [[]];
  for (const cell of cells) {
    if (cell.isBreak) lines.push([]);
    else lines.at(-1).push(cell);
  }
  const result = lines.map(line => lineText(line, smileys));
  while (result.length && !result.at(-1)) result.pop();
  return result;
}

const indent = (text, first, next) => text.split('\n').map((line, i) => i === 0 ? first + line : line && next + line).join('\n');

function listText(list, marker, smileys) {
  const isOrdered = list.nodeName === 'OL';
  let number = Math.min(Math.max(list.start || 1, 0), 9999999);
  // Squire puts a nested list beside its item and not into it.
  const items = [];
  for (const child of list.children) {
    if (child.nodeName === 'LI') items.push([...child.childNodes]);
    else if (items.length) items.at(-1).push(child);
    else items.push([child]);
  }
  return items.map(nodes => {
    const sign = isOrdered ? `${number++}${marker} ` : marker + ' ';
    return indent(blocksText(nodes, smileys, true) || '&nbsp;', sign, ' '.repeat(sign.length));
  }).join('\n');
}

function blocksText(nodes, smileys, inItem = false) {
  const blocks = [];
  let inline = [];
  const add = (kind, text) => blocks.push({kind, text});
  const flush = () => {
    const lines = readLines(inline, smileys);
    if (lines.length) add('P', lines.map(line => line || '\\').join('\n'));
    inline = [];
  };
  for (const node of nodes) {
    if (!isBlock(node)) {
      inline.push(node);
      continue;
    }
    flush();
    if (node.nodeName === 'H2') {
      const lines = readLines(node.childNodes, smileys).filter(Boolean);
      for (const line of lines) add('H2', '## ' + line.replace(/(^|\s)(#+)$/, '$1\\$2'));
      if (!lines.length) add('P', '&nbsp;');
    } else if (node.nodeName === 'UL' || node.nodeName === 'OL') {
      if (!node.children.length) continue;
      // Two lists with the same sign would become one list.
      const signs = node.nodeName === 'OL' ? ['.', ')'] : ['-', '*'];
      const previous = blocks.at(-1);
      const sign = previous?.kind === node.nodeName && previous.sign === signs[0] ? signs[1] : signs[0];
      blocks.push({kind: node.nodeName, sign, text: listText(node, sign, smileys), isPlain: node.nodeName === 'UL' || node.start === 1});
    } else if (node.nodeName === 'BLOCKQUOTE') {
      add('BLOCKQUOTE', indent(blocksText(node.childNodes, smileys) || '&nbsp;', '> ', '> ').replace(/^$/gm, '>'));
    } else {
      const lines = readLines(node.childNodes, smileys);
      add('P', lines.map(line => line || '\\').join('\n') || '&nbsp;');
    }
  }
  flush();
  return blocks.map(({text, isPlain}, i) => {
    if (i === 0) return text;
    return (inItem && i === 1 && isPlain && blocks[0].kind === 'P' ? '\n' : '\n\n') + text;
  }).join('');
}

// toMarkdown drops the empty lines at the start and the end. The smileys are a set of known names.
export function toMarkdown(root, smileys) {
  const nodes = [...root.childNodes];
  const isGap = node => node && !node.textContent.replace(/[\u200b\ufeff]/g, '').trim() && !(node.nodeName === 'IMG' || node.querySelector?.('img,li'));
  while (isGap(nodes[0])) nodes.shift();
  while (isGap(nodes.at(-1))) nodes.pop();
  return blocksText(nodes, smileys);
}
