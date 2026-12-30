package wordpress

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/alff0x1f/tk-sputnik.org/internal/phpbb"
)

// Picture is one size of a photo on this site.
type Picture struct {
	Address       string
	Width, Height int
}

type Photo struct {
	// Original is the address of the file as it was on the old site.
	Original string
	// Medium is for a single image, and Thumbnail is for a tile.
	Medium, Thumbnail Picture
}

// Sources finds the files and the pages of this site. The functions get addresses from fileAddress.
type Sources struct {
	Photo    func(address string) (Photo, bool)
	Document func(address string) (string, bool)
	// Post finds the page of a post by the last part of its old address, or by its ID if the name is empty.
	Post func(name string, id int64) (string, bool)
	// Forum finds the first target that exists.
	Forum func([]phpbb.Target) (string, bool)
}

// Text is a post or a comment as WordPress keeps it.
type Text struct {
	PostID int64
	Source string
	// Video is the address of a video that the old site showed above the text.
	Video string
}

// Problems are the parts of a text that a person must check.
type Problems struct {
	// Images have no file here. The text has links to their old addresses.
	Images []string
	// Links are the links to the old site without a target. They stay as they were.
	Links []string
	// Codes are unknown shortcodes.
	Codes []string
}

type converter struct {
	postID   int64
	sources  Sources
	files    attachments
	problems Problems
}

const (
	outerLink     = ` rel="nofollow ugc"`
	downloadStart = ` download="`
	// smallImage is the largest width of an image that becomes a tile.
	smallImage = 200
	maxSpan    = 50
)

var (
	schemePattern = regexp.MustCompile(`(?i)^https?://[^\s/]`)
	emailPattern  = regexp.MustCompile(`^mailto:[^\s@<>"]+@[^\s@<>"]+$`)
	addressSize   = regexp.MustCompile(`/s(\d+)(?:-c)?/|-(\d+)x\d+\.\w+$`)
	digits        = regexp.MustCompile(`^\d+`)
	youtubeVideo  = regexp.MustCompile(`^https?://(?:www\.)?youtube(?:-nocookie)?\.com/(?:embed|v)/([\w-]+)`)
	vimeoVideo    = regexp.MustCompile(`^https?://player\.vimeo\.com/video/(\d+)`)
	embedMark     = regexp.MustCompile(`[?&](?:output=embed|embedded=true)`)

	inlineTags = []atom.Atom{atom.Strong, atom.Em, atom.B, atom.I, atom.U, atom.Del, atom.S, atom.Sup, atom.Sub, atom.Code}
	headings   = []atom.Atom{atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6}
	silentTags = []atom.Atom{atom.Script, atom.Style, atom.Noscript, atom.Template, atom.Head, atom.Title, atom.Textarea, atom.Select}
	containers = []atom.Atom{atom.P, atom.Div, atom.Center, atom.Dl, atom.Dt, atom.Dd, atom.Address, atom.Section, atom.Article,
		atom.Table, atom.Tbody, atom.Thead, atom.Tfoot, atom.Tr, atom.Td, atom.Th, atom.Figcaption, atom.Li, atom.Header, atom.Footer}
)

// Convert returns safe HTML: it writes all tags and attributes itself.
func (s Sources) Convert(text Text, files attachments) (string, Problems, error) {
	c := converter{postID: text.PostID, sources: s, files: files}
	source, unknown := replaceCodes(text.Source)
	c.problems.Codes = unknown
	nodes, err := html.ParseFragment(strings.NewReader(source), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return "", c.problems, fmt.Errorf("parse HTML: %w", err)
	}
	w := newWriter()
	if text.Video != "" {
		c.embed(text.Video, w)
	}
	for _, n := range nodes {
		c.render(n, w)
	}
	w.endParagraph()
	return joinBlocks(w.blocks, false), c.problems, nil
}

func (c *converter) render(n *html.Node, w *writer) {
	if n.Type == html.TextNode {
		c.text(n.Data, w)
		return
	}
	if n.Type != html.ElementNode {
		return
	}
	switch {
	case slices.Contains(silentTags, n.DataAtom):
	case slices.Contains(inlineTags, n.DataAtom):
		w.open("<"+n.Data+">", "</"+n.Data+">")
		c.children(n, w)
		w.close()
	case slices.Contains(headings, n.DataAtom):
		c.heading(n, w)
	case n.DataAtom == atom.A:
		c.link(n, w)
	case n.DataAtom == atom.Img:
		c.image(n, nil, w)
	case n.DataAtom == atom.Br:
		w.breaks++
	case n.DataAtom == atom.Hr:
		w.addBlock(block{html: "<hr>"})
	case n.DataAtom == atom.Pre:
		w.addBlock(block{html: "<pre>" + html.EscapeString(strings.Trim(plainText(n), "\n")) + "</pre>"})
	case n.DataAtom == atom.Blockquote:
		if content := joinBlocks(c.inner(n), false); content != "" {
			w.addBlock(block{html: "<blockquote>" + content + "</blockquote>"})
		}
	case n.DataAtom == atom.Details:
		c.details(n, w)
	case n.DataAtom == atom.Figure:
		c.figure(n, w)
	case n.DataAtom == atom.Ul || n.DataAtom == atom.Ol:
		c.list(n, w)
	case n.DataAtom == atom.Table && strings.TrimSpace(plainText(n)) != "":
		c.table(n, w)
	case n.DataAtom == atom.Iframe || n.DataAtom == atom.Embed:
		c.embed(attributeOf(n.Attr, "src"), w)
	case n.DataAtom == atom.Object:
		c.object(n, w)
	case n.Data == codeElement:
		c.code(attributeOf(n.Attr, "name"), codeAttributes(attributeOf(n.Attr, "value")), w)
	case slices.Contains(containers, n.DataAtom):
		w.endParagraph()
		c.children(n, w)
		w.endParagraph()
	default:
		c.children(n, w)
	}
}

func (c *converter) children(n *html.Node, w *writer) {
	for child := range n.ChildNodes() {
		c.render(child, w)
	}
}

// inner converts the content of an element that is a block of its own.
func (c *converter) inner(n *html.Node) []block {
	w := newWriter()
	c.children(n, w)
	w.endParagraph()
	return w.blocks
}

// text also makes links from addresses, as WordPress did in the comments.
func (c *converter) text(text string, w *writer) {
	end := 0
	if !slices.ContainsFunc(w.wrappers, func(o *wrapper) bool { return strings.HasPrefix(o.start, "<a ") }) {
		for _, match := range bareLink.FindAllStringIndex(text, -1) {
			w.addText(text[end:match[0]])
			address := text[match[0]:match[1]]
			if href, attributes, ok := c.href(address); ok {
				w.add(anchor(href, attributes, html.EscapeString(addressLabel(address, href, attributes))))
			} else {
				w.addText(address)
			}
			end = match[1]
		}
	}
	w.addText(text[end:])
}

// heading keeps the page heading alone on its level.
func (c *converter) heading(n *html.Node, w *writer) {
	w.endParagraph()
	before := w.tag
	w.tag = n.Data
	if n.DataAtom == atom.H1 {
		w.tag = "h2"
	}
	c.children(n, w)
	w.endParagraph()
	w.tag = before
}

func (c *converter) details(n *html.Node, w *writer) {
	title := "Подробнее"
	if first := n.FirstChild; first != nil && first.DataAtom == atom.Summary {
		title = strings.TrimSpace(plainText(first))
		n.RemoveChild(first)
	}
	w.addBlock(block{html: "<details><summary>" + html.EscapeString(title) + "</summary>" + joinBlocks(c.inner(n), false) + "</details>"})
}

// figure gives the text near an image to the image as its caption.
func (c *converter) figure(n *html.Node, w *writer) {
	var captions []string
	if title := attributeOf(n.Attr, "title"); title != "" {
		captions = append(captions, html.EscapeString(title))
	}
	var first *figure
	var others []block
	for _, b := range c.inner(n) {
		switch {
		case b.image != nil && first == nil:
			first = b.image
		case b.tag == "p":
			captions = append(captions, b.html)
		default:
			others = append(others, b)
		}
	}
	caption := strings.Join(captions, "<br>")
	if first != nil {
		first.caption, first.isTile = caption, false
		w.addBlock(block{image: first})
	} else if caption != "" {
		w.addBlock(block{tag: "p", html: caption})
	}
	for _, b := range others {
		w.addBlock(b)
	}
}

func (c *converter) list(n *html.Node, w *writer) {
	var b strings.Builder
	for child := range n.ChildNodes() {
		item := child
		if child.DataAtom != atom.Li {
			// Some lists have a text or a list directly in them.
			item = &html.Node{Type: html.ElementNode, Data: "li", DataAtom: atom.Li}
			item.AppendChild(clone(child))
		}
		content := joinBlocks(c.inner(item), true)
		switch {
		case content == "":
		case strings.HasPrefix(content, "<ul>") || strings.HasPrefix(content, "<ol>"):
			b.WriteString(`<li class="post-no-mark">` + content + "</li>")
		default:
			b.WriteString("<li>" + content + "</li>")
		}
	}
	if b.Len() > 0 {
		w.addBlock(block{html: "<" + n.Data + ">" + b.String() + "</" + n.Data + ">"})
	}
}

func clone(n *html.Node) *html.Node {
	copied := &html.Node{Type: n.Type, Data: n.Data, DataAtom: n.DataAtom, Attr: n.Attr}
	for child := range n.ChildNodes() {
		copied.AppendChild(clone(child))
	}
	return copied
}

func (c *converter) table(n *html.Node, w *writer) {
	var b strings.Builder
	var rows func(*html.Node)
	rows = func(parent *html.Node) {
		for child := range parent.ChildNodes() {
			switch child.DataAtom {
			case atom.Caption:
				if title := strings.TrimSpace(plainText(child)); title != "" {
					w.addBlock(block{tag: "p", html: html.EscapeString(title)})
				}
			case atom.Thead, atom.Tbody, atom.Tfoot:
				rows(child)
			case atom.Tr:
				if cells, ok := c.cells(child); ok {
					b.WriteString("<tr>" + cells + "</tr>")
				}
			}
		}
	}
	rows(n)
	w.addBlock(block{html: `<div class="post-table"><table>` + b.String() + "</table></div>"})
}

// cells returns false for a row without content.
func (c *converter) cells(row *html.Node) (string, bool) {
	var b strings.Builder
	hasContent := false
	for cell := range row.ChildNodes() {
		if cell.DataAtom != atom.Td && cell.DataAtom != atom.Th {
			continue
		}
		content := joinBlocks(c.inner(cell), true)
		hasContent = hasContent || content != ""
		b.WriteString("<" + cell.Data)
		for _, name := range []string{"colspan", "rowspan"} {
			if span, err := strconv.Atoi(attributeOf(cell.Attr, name)); err == nil && span > 1 && span <= maxSpan {
				fmt.Fprintf(&b, ` %s="%d"`, name, span)
			}
		}
		b.WriteString(">" + content + "</" + cell.Data + ">")
	}
	return b.String(), hasContent
}

func (c *converter) code(name string, attributes map[string]string, w *writer) {
	switch name {
	case "gallery":
		for _, file := range c.files.gallery(c.postID, attributes) {
			address := uploads + file.File
			photo, ok := c.sources.Photo(address)
			if !ok {
				c.missingImage(address, "", w)
				continue
			}
			caption := strings.TrimSpace(plainFragment(file.Caption))
			w.addBlock(block{image: &figure{photo: photo, alt: file.Alt, isTile: true, caption: html.EscapeString(caption)}})
		}
	case "map":
		for _, key := range []string{"kml", "gpx"} {
			if attributes[key] != "" {
				c.fileLink("Карта", attributes[key], w)
			}
		}
		if place := attributes["address"]; place != "" {
			w.addBlock(block{tag: "p", html: html.EscapeString("Карта: " + place)})
		}
	case "gview":
		c.fileLink("Документ", attributes["file"], w)
	case "peg-gallery":
		c.fileLink("Фотоальбом", attributes["album"], w)
	}
}

// fileLink names the file, or the server if the address is not of a file.
func (c *converter) fileLink(title, address string, w *writer) {
	address = strings.TrimSpace(address)
	href, attributes, ok := c.href(address)
	if !ok {
		return
	}
	label := serverName(address)
	if file := linkedFile(address); file != "" {
		label = path.Base(file)
	}
	w.addBlock(block{tag: "p", html: anchor(href, attributes, html.EscapeString(title+": "+label))})
}

func (c *converter) object(n *html.Node, w *writer) {
	address := attributeOf(n.Attr, "data")
	for child := range n.Descendants() {
		switch {
		case child.DataAtom == atom.Embed:
			address = attributeOf(child.Attr, "src")
		case child.DataAtom == atom.Param && address == "" && slices.Contains([]string{"movie", "src"}, strings.ToLower(attributeOf(child.Attr, "name"))):
			address = attributeOf(child.Attr, "value")
		}
	}
	c.embed(address, w)
}

// embed makes a link to the page that an element showed inside the old page.
func (c *converter) embed(address string, w *writer) {
	if strings.HasPrefix(address, "//") {
		address = "https:" + address
	}
	title := ""
	if match := youtubeVideo.FindStringSubmatch(address); match != nil {
		address, title = "https://www.youtube.com/watch?v="+match[1], "Видео на YouTube"
	} else if match := vimeoVideo.FindStringSubmatch(address); match != nil {
		address, title = "https://vimeo.com/"+match[1], "Видео на Vimeo"
	}
	address = removeEmbedMark(address)
	href, attributes, ok := c.href(address)
	if !ok {
		return
	}
	if title == "" {
		title = "Страница на другом сайте: " + serverName(address)
		if strings.Contains(address, "/maps") || strings.Contains(address, "mapsengine.") || strings.Contains(address, "gpsies.com/map") {
			title = "Карта: " + serverName(address)
		}
	}
	w.addBlock(block{tag: "p", html: anchor(href, attributes, html.EscapeString(title))})
}

// removeEmbedMark turns an address for a frame into the address of the usual page.
func removeEmbedMark(address string) string {
	address = embedMark.ReplaceAllStringFunc(address, func(mark string) string {
		if mark[0] == '?' {
			return "?"
		}
		return ""
	})
	address = strings.TrimSuffix(strings.Replace(address, "?&", "?", 1), "?")
	address = strings.Replace(address, "gpsies.com/mapOnly.do", "gpsies.com/map.do", 1)
	return strings.Replace(address, "mapsengine.google.com/map/embed?", "mapsengine.google.com/map/viewer?", 1)
}

func (c *converter) link(n *html.Node, w *writer) {
	address := attributeOf(n.Attr, "href")
	if hasImage(n) {
		c.photoLink(n, address, w)
		return
	}
	href, attributes, ok := c.href(address)
	if !ok {
		c.children(n, w)
		return
	}
	w.open(`<a href="`+html.EscapeString(href)+`"`+attributes+">", "</a>")
	switch text := strings.TrimSpace(plainText(n)); {
	case text == "":
	case isAddress(text, address):
		w.add(html.EscapeString(addressLabel(text, href, attributes)))
	default:
		c.children(n, w)
	}
	w.close()
}

// photoLink takes the images out of the link, because each of them has its own link. The text stays in the link.
func (c *converter) photoLink(n *html.Node, address string, w *writer) {
	if strings.TrimSpace(plainText(n)) != "" {
		if href, attributes, ok := c.href(address); ok {
			w.open(`<a href="`+html.EscapeString(href)+`"`+attributes+">", "</a>")
			defer w.close()
		}
	}
	var visit func(*html.Node)
	visit = func(parent *html.Node) {
		for child := range parent.ChildNodes() {
			switch {
			case child.DataAtom == atom.Img:
				c.image(child, &address, w)
			case child.Type == html.ElementNode && hasImage(child):
				visit(child)
			default:
				c.render(child, w)
			}
		}
	}
	visit(n)
}

// hasImage is also true for a gallery and other shortcodes, which cannot be in a link.
func hasImage(n *html.Node) bool {
	for child := range n.Descendants() {
		if child.DataAtom == atom.Img || child.Data == codeElement {
			return true
		}
	}
	return false
}

// image uses the address of the link around the image. The link is nil if there is none.
func (c *converter) image(n *html.Node, link *string, w *writer) {
	source, alt := attributeOf(n.Attr, "src"), attributeOf(n.Attr, "alt")
	if u, err := url.Parse(source); err == nil && isIcon(u) {
		// A smiley becomes its code. The other icons were marks of the WordPress editor.
		if strings.Contains(u.Path, "/smilies/") {
			w.addText(" " + alt + " ")
		}
		return
	}
	target := ""
	if link != nil {
		target = *link
	}
	address, isSame := photoAddress(source, target)
	if address == "" {
		return
	}
	photo, ok := c.sources.Photo(address)
	if !ok {
		c.missingImage(source, target, w)
		return
	}
	found := figure{photo: photo, alt: alt, isTile: link != nil && isSmall(n, source)}
	if link != nil && !isSame && !isAlbum(target) {
		href, attributes, ok := c.href(target)
		if ok {
			found.href, found.attributes, found.isTile = href, attributes, false
		}
	}
	w.addBlock(block{image: &found})
}

// isAlbum is true for a page of a Google album. Google closed them all.
func isAlbum(address string) bool {
	return strings.HasPrefix(serverName(address), "picasaweb.google.")
}

func isSmall(n *html.Node, source string) bool {
	width := attributeOf(n.Attr, "width")
	if width == "" {
		if match := addressSize.FindStringSubmatch(source); match != nil {
			width = match[1] + match[2]
		}
	}
	size, err := strconv.Atoi(digits.FindString(width))
	return err == nil && size <= smallImage
}

// missingImage makes a link to the old address, and also to the page that the image opened.
func (c *converter) missingImage(source, link string, w *writer) {
	source = strings.TrimSpace(source)
	c.problems.Images = append(c.problems.Images, source)
	if strings.HasPrefix(source, "//") {
		source = "http:" + source
	}
	inLink := false
	for _, o := range w.wrappers {
		inLink = inLink || strings.HasPrefix(o.start, "<a ")
	}
	label := html.EscapeString("Изображение (" + serverName(source) + ")")
	w.hasSpace = true
	if inLink || !schemePattern.MatchString(source) {
		w.add(label)
		w.hasSpace = true
		return
	}
	w.add(anchor(source, outerLink, label))
	w.hasSpace = true
	if link != "" && linkedFile(link) == "" && !isAlbum(link) {
		if href, attributes, ok := c.href(link); ok {
			w.add(anchor(href, attributes, html.EscapeString(serverName(link))))
			w.hasSpace = true
		}
	}
}

// addressLabel replaces an old address in the text. The address of a document has no meaning for people, but its name does.
func addressLabel(address, href, attributes string) string {
	switch {
	case attributes == outerLink:
		return address
	case strings.HasPrefix(attributes, downloadStart):
		return path.Base(linkedFile(address))
	}
	return href
}

// href finds the page of this site for an address. A document keeps its name when a person saves it.
func (c *converter) href(address string) (href, attributes string, ok bool) {
	address = strings.TrimSpace(address)
	if strings.HasPrefix(address, "//") {
		address = "http:" + address
	}
	if emailPattern.MatchString(address) {
		return address, ` rel="nofollow"`, true
	}
	if !schemePattern.MatchString(address) {
		return "", "", false
	}
	u, err := url.Parse(address)
	if err != nil {
		return "", "", false
	}
	if page, found := c.target(address, u); found {
		if file := linkedFile(address); hasType(file, documentTypes) {
			return page, downloadStart + html.EscapeString(path.Base(file)) + `"`, true
		}
		return page, "", true
	}
	if isOldHost(u) || strings.EqualFold(u.Hostname(), "forum.veloufa.ru") {
		c.problems.Links = append(c.problems.Links, address)
	}
	return address, outerLink, true
}

func (c *converter) target(address string, u *url.URL) (string, bool) {
	if file := linkedFile(address); file != "" {
		if hasType(file, documentTypes) {
			return c.sources.Document(file)
		}
		photo, ok := c.sources.Photo(file)
		return photo.Original, ok
	}
	if strings.EqualFold(u.Hostname(), "old.veloufa.ru") {
		address = "http://veloufa.ru" + u.RequestURI()
	}
	if targets, internal := phpbb.ParseAddress(address); internal {
		return c.sources.Forum(targets)
	}
	if !isOldHost(u) {
		return "", false
	}
	if id, err := strconv.ParseInt(u.Query().Get("p"), 10, 64); err == nil && strings.Trim(u.Path, "/") == "" {
		return c.sources.Post("", id)
	}
	name := path.Base(u.Path)
	if name == "/" || name == "." {
		return "/", true
	}
	return c.sources.Post(name, 0)
}

func isAddress(text, address string) bool {
	short := func(value string) string {
		_, rest, found := strings.Cut(value, "://")
		if !found {
			rest = value
		}
		return strings.TrimSuffix(strings.TrimPrefix(rest, "www."), "/")
	}
	return short(text) == short(address)
}

func anchor(href, attributes, content string) string {
	return `<a href="` + html.EscapeString(href) + `"` + attributes + ">" + content + "</a>"
}

func serverName(address string) string {
	if u, err := url.Parse(address); err == nil && u.Hostname() != "" {
		return u.Hostname()
	}
	_, rest, _ := strings.Cut(address, "://")
	name, _, _ := strings.Cut(rest, "/")
	return name
}

func plainText(n *html.Node) string {
	var b strings.Builder
	for child := range n.Descendants() {
		if child.Type == html.TextNode {
			b.WriteString(child.Data)
		}
	}
	return b.String()
}

// plainFragment removes the tags from a short text.
func plainFragment(source string) string {
	nodes, err := html.ParseFragment(strings.NewReader(source), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return ""
	}
	var b strings.Builder
	for _, n := range nodes {
		b.WriteString(plainText(n))
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
	}
	return b.String()
}

func (i figure) tag(p Picture) string {
	return fmt.Sprintf(`<img src="%s" width="%d" height="%d" alt="%s" loading="lazy">`,
		html.EscapeString(p.Address), p.Width, p.Height, html.EscapeString(i.alt))
}

func (i figure) link(content string) string {
	if i.href != "" {
		return anchor(i.href, i.attributes, content)
	}
	return anchor(i.photo.Original, "", content)
}

func (i figure) figure() string {
	caption := ""
	if i.caption != "" {
		caption = "<figcaption>" + i.caption + "</figcaption>"
	}
	return "<figure>" + i.link(i.tag(i.photo.Medium)) + caption + "</figure>"
}

func (i figure) tile() string {
	if i.caption != "" {
		return "<figure>" + i.link(i.tag(i.photo.Thumbnail)) + "<figcaption>" + i.caption + "</figcaption></figure>"
	}
	return i.link(i.tag(i.photo.Thumbnail))
}
