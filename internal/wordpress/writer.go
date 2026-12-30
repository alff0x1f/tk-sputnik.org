package wordpress

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

var (
	emptyLine = regexp.MustCompile(`\n[ \t\x{a0}]*\n\s*`)
	spaces    = regexp.MustCompile(`[ \t\r]+`)
	bareLink  = regexp.MustCompile(`https?://[^\s<>"«»\[\]]*[^\s<>"«»\[\].,;:!?)]`)
)

// block is a part of the result: a paragraph, an image or ready HTML.
type block struct {
	// tag is the element of a paragraph, whose content is in the field html.
	tag, html string
	image     *figure
}

type figure struct {
	photo Photo
	alt   string
	// href is the page that the image opens. If it is empty, the image opens its original.
	href, attributes string
	// isTile is true for a small image that was a link to the large one.
	isTile  bool
	caption string
}

// wrapper is an inline element. It opens at the first text in it, so there are no empty elements.
type wrapper struct {
	start, end string
	isOpen     bool
}

// writer makes paragraphs. A block in an inline element closes the element, and the next text opens it again.
type writer struct {
	blocks    []block
	text      strings.Builder
	tag       string
	wrappers  []*wrapper
	isVisible bool
	hasSpace  bool
	breaks    int
}

func newWriter() *writer { return &writer{tag: "p"} }

func (w *writer) addText(text string) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	for i, paragraph := range emptyLine.Split(text, -1) {
		if i > 0 {
			w.endParagraph()
		}
		for j, line := range strings.Split(paragraph, "\n") {
			if j > 0 {
				w.breaks = max(w.breaks, 1)
			}
			w.addLine(line)
		}
	}
}

func (w *writer) addLine(line string) {
	line = spaces.ReplaceAllString(line, " ")
	content := strings.TrimSpace(line)
	if content == "" {
		w.hasSpace = w.hasSpace || line != ""
		return
	}
	w.hasSpace = w.hasSpace || strings.HasPrefix(line, " ")
	w.add(html.EscapeString(strings.Trim(line, " ")))
	w.hasSpace = strings.HasSuffix(line, " ")
}

// add puts ready inline HTML into the paragraph.
func (w *writer) add(content string) {
	if w.isVisible {
		if w.breaks > 0 {
			w.text.WriteString(strings.Repeat("<br>", min(w.breaks, 2)))
		} else if w.hasSpace {
			w.text.WriteByte(' ')
		}
	}
	w.breaks, w.hasSpace, w.isVisible = 0, false, true
	for _, wrapper := range w.wrappers {
		if !wrapper.isOpen {
			w.text.WriteString(wrapper.start)
			wrapper.isOpen = true
		}
	}
	w.text.WriteString(content)
}

func (w *writer) open(start, end string) {
	w.wrappers = append(w.wrappers, &wrapper{start: start, end: end})
}

func (w *writer) close() {
	last := w.wrappers[len(w.wrappers)-1]
	if last.isOpen {
		w.text.WriteString(last.end)
	}
	w.wrappers = w.wrappers[:len(w.wrappers)-1]
}

func (w *writer) endParagraph() {
	for i := len(w.wrappers) - 1; i >= 0; i-- {
		if w.wrappers[i].isOpen {
			w.text.WriteString(w.wrappers[i].end)
			w.wrappers[i].isOpen = false
		}
	}
	if w.isVisible {
		w.blocks = append(w.blocks, block{tag: w.tag, html: w.text.String()})
	}
	w.text.Reset()
	w.breaks, w.hasSpace, w.isVisible = 0, false, false
}

func (w *writer) addBlock(b block) {
	w.endParagraph()
	w.blocks = append(w.blocks, b)
}

// joinBlocks returns the HTML of the blocks. Small images that stand together become tiles.
func joinBlocks(blocks []block, isCell bool) string {
	// A paragraph alone in a cell or an item does not need its element.
	if isCell && len(blocks) == 1 && blocks[0].tag == "p" {
		return blocks[0].html
	}
	var b strings.Builder
	for i := 0; i < len(blocks); i++ {
		end := i
		for end < len(blocks) && blocks[end].image != nil && blocks[end].image.isTile {
			end++
		}
		switch {
		case end-i > 1 || end > i && isCell:
			b.WriteString(`<div class="post-tiles">`)
			for _, tile := range blocks[i:end] {
				b.WriteString(tile.image.tile())
			}
			b.WriteString("</div>")
			i = end - 1
		case blocks[i].image != nil:
			b.WriteString(blocks[i].image.figure())
		case blocks[i].tag != "":
			b.WriteString("<" + blocks[i].tag + ">" + blocks[i].html + "</" + blocks[i].tag + ">")
		default:
			b.WriteString(blocks[i].html)
		}
	}
	return b.String()
}
