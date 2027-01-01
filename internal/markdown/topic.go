package markdown

import (
	"bytes"
	"html"
	"regexp"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	nethtml "golang.org/x/net/html"

	"github.com/alff0x1f/tk-sputnik.org/internal/smilies"
)

// photoScheme starts the address of a photo that comes together with the text.
const photoScheme = "photo:"

var photoID = regexp.MustCompile(`^[0-9a-f]{32}$`)

// IsPhotoID is true for an ID that a photo in the text can have.
func IsPhotoID(id string) bool { return photoID.MatchString(id) }

var (
	kindSmiley = ast.NewNodeKind("Smiley")
	kindPhoto  = ast.NewNodeKind("Photo")
)

// inline is a node that has no children and no Markdown inside.
type inline struct {
	ast.BaseInline
	kind  ast.NodeKind
	value string
}

func (n *inline) Kind() ast.NodeKind { return n.kind }

func (n *inline) Dump(source []byte, level int) {
	ast.DumpHelper(n, source, level, map[string]string{"Value": n.value}, nil)
}

// Topic shows Markdown that has only the formats of the editor: bold, italic, strikethrough, subheadings, lists, quotes,
// links, photos and old smileys. All other marks and HTML are normal text, so no part of a text disappears. photo returns the HTML of a photo.
//
// The result has no line breaks between the elements, because the pages and the editor show all spaces.
func Topic(source string, photo func(id string) string) string {
	return convert(source, photo, util.Prioritized(parser.NewATXHeadingParser(), 600))
}

// Comment has the formats of a topic without subheadings and photos. The photos of a comment are not a part of its text.
func Comment(source string) string { return convert(source, nil) }

// convert shows each image as a link if photo is nil.
func convert(source string, photo func(id string) string, blocks ...util.PrioritizedValue) string {
	blocks = append(blocks,
		util.Prioritized(parser.NewListParser(), 300),
		util.Prioritized(parser.NewListItemParser(), 400),
		util.Prioritized(parser.NewBlockquoteParser(), 800),
		util.Prioritized(paragraphParser{parser.NewParagraphParser()}, 1000),
	)
	engine := goldmark.New(
		goldmark.WithParser(parser.NewParser(
			parser.WithBlockParsers(blocks...),
			parser.WithInlineParsers(
				util.Prioritized(smileyParser{}, 100),
				util.Prioritized(addressParser{}, 100),
				util.Prioritized(parser.NewLinkParser(), 200),
				util.Prioritized(parser.NewAutoLinkParser(), 300),
				util.Prioritized(parser.NewEmphasisParser(), 500),
				util.Prioritized(extension.NewStrikethroughParser(), 500),
			),
			parser.WithASTTransformers(util.Prioritized(transformer{hasPhotos: photo != nil}, 100)),
		)),
		goldmark.WithRenderer(renderer.NewRenderer(renderer.WithNodeRenderers(
			util.Prioritized(nodeRenderer{photo}, 100),
			util.Prioritized(extension.NewStrikethroughHTMLRenderer(), 500),
			util.Prioritized(goldmarkhtml.NewRenderer(goldmarkhtml.WithHardWraps()), 1000),
		))),
	)
	var b bytes.Buffer
	if err := engine.Convert([]byte(source), &b); err != nil {
		// A write to the buffer never fails, and nothing else returns an error.
		panic(err)
	}
	return strings.ReplaceAll(b.String(), "\n", "")
}

// Photos returns the photos of the text in their order, each one only once.
func Photos(source string) []string {
	var ids []string
	seen := map[string]bool{}
	Topic(source, func(id string) string {
		if !seen[id] {
			ids = append(ids, id)
		}
		seen[id] = true
		return ""
	})
	return ids
}

// EditorPhoto shows a photo in the editor, which has the file.
func EditorPhoto(id string) string { return `<img data-photo="` + id + `">` }

// IsBlank tells that a person sees nothing in the HTML from this package.
func IsBlank(content string) bool {
	tokens := nethtml.NewTokenizer(strings.NewReader(content))
	for {
		switch tokens.Next() {
		case nethtml.ErrorToken:
			return true
		case nethtml.TextToken:
			if !isBlankText(tokens.Token().Data) {
				return false
			}
		case nethtml.StartTagToken, nethtml.SelfClosingTagToken:
			if tokens.Token().Data == "img" {
				return false
			}
		}
	}
}

// isBlankText is true also for a text that has only invisible characters.
func isBlankText(text string) bool {
	return !strings.ContainsFunc(text, func(r rune) bool { return !unicode.IsSpace(r) && !unicode.In(r, unicode.C) })
}

// paragraphParser also takes the lines that start with many spaces. There are no blocks of code, and without this parser
// goldmark drops the rest of the text.
type paragraphParser struct{ parser.BlockParser }

func (paragraphParser) CanAcceptIndentedLine() bool { return true }

var smileyStart = regexp.MustCompile("^" + smileyCode.String())

type smileyParser struct{}

func (smileyParser) Trigger() []byte { return []byte{':'} }

func (smileyParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	line, _ := block.PeekLine()
	match := smileyStart.FindSubmatchIndex(line)
	if match == nil {
		return nil
	}
	name := string(line[match[2]:match[3]])
	if _, ok := smilies.Image(name, ""); !ok {
		return nil
	}
	block.Advance(match[1])
	return &inline{kind: kindSmiley, value: name}
}

// maxAddress limits the work on a text that only looks like an address.
const maxAddress = 2048

var addressStart = regexp.MustCompile("^" + webAddress.String())

// addressParser makes a link from an address in the text.
type addressParser struct{}

// Trigger has a space for a space and for the start of a line. Goldmark permits no letters here, and a semicolon
// would break the entities.
func (addressParser) Trigger() []byte { return []byte(" \"'(),-./:=>*_|~") }

func (addressParser) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	if pc.IsInLinkLabel() {
		return nil
	}
	line, segment := block.PeekLine()
	line = line[:min(len(line), maxAddress)]
	before := 0
	if line[0] != 'h' && line[0] != 'H' {
		before = 1
	}
	match := addressStart.Find(line[before:])
	if match == nil || before+len(match) == maxAddress {
		return nil
	}
	address := string(match)
	for trimmed := ""; trimmed != address; {
		trimmed = address
		address = strings.TrimRight(trimAddress(address), "*_~")
	}
	if !isWebAddress(address) {
		return nil
	}
	if before != 0 {
		ast.MergeOrAppendTextSegment(parent, segment.WithStop(segment.Start+before))
	}
	start := segment.Start + before
	block.Advance(before + len(address))
	return ast.NewAutoLink(ast.AutoLinkURL, ast.NewTextSegment(text.NewSegment(start, start+len(address))))
}

// transformer removes everything that the editor cannot show.
type transformer struct{ hasPhotos bool }

func (t transformer) Transform(document *ast.Document, reader text.Reader, _ parser.Context) {
	var nodes []ast.Node
	_ = ast.Walk(document, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		// The children come first, so a link knows what is in it.
		if !entering {
			nodes = append(nodes, n)
		}
		return ast.WalkContinue, nil
	})
	for _, n := range nodes {
		switch n := n.(type) {
		case *ast.Heading:
			n.Level = 2
		case *ast.Image:
			t.replaceImage(n)
		case *ast.Link:
			n.Destination = resolve(n.Destination)
			// A photo is a link itself, to the large photo.
			if !isLink(string(n.Destination)) || isInLink(n) || hasPhoto(n) {
				unwrap(n)
			}
		case *ast.AutoLink:
			label := n.Label(reader.Source())
			if n.AutoLinkType == ast.AutoLinkURL && !isLink(string(label)) {
				replace(n, rawText("<"+string(label)+">"))
			} else if isInLink(n) {
				replace(n, rawText(string(label)))
			}
		}
	}
}

func (t transformer) replaceImage(n *ast.Image) {
	address := string(resolve(n.Destination))
	if id, ok := strings.CutPrefix(address, photoScheme); ok && t.hasPhotos && photoID.MatchString(id) {
		replace(n, &inline{kind: kindPhoto, value: id})
		return
	}
	if !n.HasChildren() {
		n.AppendChild(n, rawText(address))
	}
	if !isLink(address) || isInLink(n) {
		unwrap(n)
		return
	}
	link := ast.NewLink()
	link.Destination = []byte(address)
	for child := n.FirstChild(); child != nil; child = n.FirstChild() {
		link.AppendChild(link, child)
	}
	replace(n, link)
}

func rawText(value string) ast.Node {
	n := ast.NewString([]byte(html.EscapeString(value)))
	n.SetCode(true)
	return n
}

func replace(old, next ast.Node) { old.Parent().ReplaceChild(old.Parent(), old, next) }

func unwrap(n ast.Node) {
	parent := n.Parent()
	for child := n.FirstChild(); child != nil; child = n.FirstChild() {
		parent.InsertBefore(parent, n, child)
	}
	parent.RemoveChild(parent, n)
}

func hasPhoto(n ast.Node) bool {
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		if child.Kind() == kindPhoto || hasPhoto(child) {
			return true
		}
	}
	return false
}

func isInLink(n ast.Node) bool {
	for parent := n.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Kind() == ast.KindLink || parent.Kind() == ast.KindImage {
			return true
		}
	}
	return false
}

// resolve gives the address without escapes and entities, which can hide its scheme.
func resolve(destination []byte) []byte {
	return util.UnescapePunctuations(util.ResolveEntityNames(util.ResolveNumericReferences(destination)))
}

func isLink(address string) bool {
	const mail = "mailto:"
	return isWebAddress(address) || len(address) > len(mail) && strings.EqualFold(address[:len(mail)], mail)
}

type nodeRenderer struct {
	photo func(id string) string
}

func (r nodeRenderer) RegisterFuncs(register renderer.NodeRendererFuncRegisterer) {
	register.Register(ast.KindLink, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(linkStart(n.(*ast.Link).Destination))
		} else {
			_, _ = w.WriteString("</a>")
		}
		return ast.WalkContinue, nil
	})
	register.Register(ast.KindAutoLink, func(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			link := n.(*ast.AutoLink)
			address := link.URL(source)
			if link.AutoLinkType == ast.AutoLinkEmail && !isLink(string(address)) {
				address = append([]byte("mailto:"), address...)
			}
			_, _ = w.WriteString(linkStart(address) + html.EscapeString(string(link.Label(source))) + "</a>")
		}
		return ast.WalkContinue, nil
	})
	register.Register(kindSmiley, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			name := n.(*inline).value
			image, _ := smilies.Image(name, smilies.Code(name))
			_, _ = w.WriteString(image)
		}
		return ast.WalkContinue, nil
	})
	register.Register(kindPhoto, func(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			_, _ = w.WriteString(r.photo(n.(*inline).value))
		}
		return ast.WalkContinue, nil
	})
}

func linkStart(address []byte) string {
	return `<a href="` + html.EscapeString(string(util.URLEscape(address, false))) + `"` + linkAttributes + ">"
}
