package phpbb

import (
	"html"
	"regexp"
	"slices"
	"strings"
)

// Tags of the nodes that are not BBCode tags of the source.
const (
	tagRoot   = ""
	tagText   = "text"
	tagLink   = "link"
	tagSmiley = "smiley"
	tagMobile = "mobile"
)

// node is a part of a post. All values are plain text without entities.
type node struct {
	tag string
	// option is the value after «=», the address of a link, or the file of a smiley.
	option string
	// text is the content of a node without children.
	text     string
	children []*node
	// addresses are the places of a picture, the best one first.
	addresses []string
}

// uidMark replaces the UID of the post, so the expressions do not depend on the post.
const uidMark = "\x01"

// optionValue can have pairs of brackets, for example the colored name of an author.
const optionValue = `=((?:[^\[\]\n]|\[[^\[\]\n]*\])*?)`

var (
	// In phpBB text, «<» is always an entity. A real one is from a marker or from a post that WordPress made.
	token = regexp.MustCompile(`(?s)` + strings.Join([]string{
		`<!-- s\S+ --><img [^>]*?src="\{SMILIES_PATH\}/([^"]*)" alt="([^"]*)"[^>]*><!-- s\S+ -->`,
		`<!-- ([mlwe]) --><a [^>]*?href="([^"]*)"[^>]*>(.*?)</a><!-- [mlwe] -->`,
		`<!--.*?-->`,
		`<(/?)([a-zA-Z][a-zA-Z0-9]*)([^>]*)>`,
		`\[(quote)=&quot;([^` + uidMark + `]*?)&quot;` + uidMark + `\]`,
		`\[(/?)([a-zA-Z0-9_-]+|\*)(?:` + optionValue + `|:[a-z0-9])?` + uidMark + `\]`,
	}, "|"))
	markup    = regexp.MustCompile(`(?s)<!--.*?-->|<[^>]*>`)
	bbcode    = regexp.MustCompile(`\[[^\[\]\n]*` + uidMark + `\]`)
	attribute = regexp.MustCompile(`(?i)\s(href|src)\s*=\s*"([^"]*)"`)

	// rawTags have a content that is not BBCode.
	rawTags = []string{"code", "img", "email", "attachment", "youtube", "vimeo", "picasa", "gmap", "map", "mapid", "vk", "spot", "tweet"}
	// inlineTags open again if a tag around them closes first.
	inlineTags = []string{"b", "i", "u", "del", "size", "color"}
	blockTags  = []string{"quote", "spoiler", "code", "list", "center", "*"}
	// htmlTags are the tags of WordPress with the same meaning as a BBCode tag. The others only give their text.
	htmlTags = map[string]string{"b": "b", "strong": "b", "i": "i", "em": "i", "a": "url", "blockquote": "quote"}
	htmlRows = []string{"p", "br", "div", "li", "tr", "h", "hr", "table", "ul", "ol"}
)

type parser struct {
	source string
	stack  []*node
	// hasHTML is true for a post that WordPress made.
	hasHTML bool
}

func parse(source, uid string) (root *node, hasHTML bool) {
	source = strings.ReplaceAll(strings.ReplaceAll(source, uidMark, ""), "\r\n", "\n")
	if uid != "" {
		// Some tags have the UID two times.
		source = strings.ReplaceAll(source, ":"+uid+":"+uid+"]", ":"+uid+"]")
		source = strings.ReplaceAll(source, ":"+uid+"]", uidMark+"]")
	}
	p := parser{source: source, stack: []*node{{tag: tagRoot}}}
	root = p.stack[0]
	for position := 0; position < len(source); {
		match := token.FindStringSubmatchIndex(source[position:])
		if match == nil {
			p.addText(plain(source[position:]))
			break
		}
		group := func(i int) string {
			if match[2*i] < 0 {
				return ""
			}
			return source[position+match[2*i] : position+match[2*i+1]]
		}
		p.addText(plain(source[position : position+match[0]]))
		next := position + match[1]
		switch {
		case group(1) != "":
			p.add(&node{tag: tagSmiley, option: plain(group(1)), text: plain(group(2))})
		case group(3) != "":
			p.add(&node{tag: tagLink, option: plain(group(4)), text: plain(group(5))})
		case group(7) != "":
			p.addHTML(strings.ToLower(group(7)), group(6) != "", group(8))
		case group(9) != "" && strings.Contains(group(10), "[quote="):
			// The first start of a quote has no UID, so it is a text.
			next = position + match[0] + len("[quote=")
			p.addText("[quote=")
		case group(9) != "":
			p.open(&node{tag: "quote", option: plainOption(group(10))})
		case group(12) != "":
			next = p.addTag(strings.ToLower(group(12)), group(11) != "", group(13), next)
		}
		position = next
	}
	findPictures(root)
	return root, p.hasHTML
}

// addTag returns the position after the tag, or after its content if the content is not BBCode.
func (p *parser) addTag(tag string, isEnd bool, value string, next int) int {
	if isEnd {
		p.close(tag)
		return next
	}
	n := &node{tag: tag, option: plainOption(value)}
	if tag == "quote" {
		n.option = strings.TrimSuffix(strings.TrimPrefix(n.option, `"`), `"`)
	}
	if slices.Contains(rawTags, tag) || tag == "url" && value == "" {
		content, _, closed := strings.Cut(p.source[next:], "[/"+tag+uidMark+"]")
		if !closed {
			return next
		}
		n.text = plain(content)
		p.add(n)
		return next + len(content) + len("[/"+tag+uidMark+"]")
	}
	if tag == "*" {
		p.closeItem()
	}
	p.open(n)
	return next
}

func (p *parser) addHTML(tag string, isEnd bool, attributes string) {
	p.hasHTML = true
	value := ""
	if match := attribute.FindStringSubmatch(attributes); match != nil {
		value = plain(match[2])
	}
	switch same := htmlTags[tag]; {
	case same != "" && isEnd:
		p.close(same)
	case same != "":
		p.open(&node{tag: same, option: value})
	case tag == "img" && strings.Contains(attributes, "mceWPmore"):
		// The mark of the WordPress editor is not a picture.
	case tag == "img":
		p.add(&node{tag: "img", text: value})
	case slices.Contains(htmlRows, tag):
		p.addText("\n")
	}
}

func (p *parser) top() *node { return p.stack[len(p.stack)-1] }

func (p *parser) add(n *node) { p.top().children = append(p.top().children, n) }

func (p *parser) addText(text string) {
	if text != "" {
		p.add(&node{tag: tagText, text: text})
	}
}

func (p *parser) open(n *node) {
	p.add(n)
	p.stack = append(p.stack, n)
}

// close ends the last open tag with this name. An end without a start does nothing.
func (p *parser) close(tag string) {
	depth := len(p.stack) - 1
	for depth > 0 && p.stack[depth].tag != tag {
		depth--
	}
	if depth == 0 {
		return
	}
	above := p.stack[depth+1:]
	p.stack = p.stack[:depth:depth]
	for _, n := range above {
		if slices.Contains(inlineTags, n.tag) {
			p.open(&node{tag: n.tag, option: n.option})
		}
	}
}

// closeItem ends the open item of the nearest list.
func (p *parser) closeItem() {
	for depth := len(p.stack) - 1; depth > 0 && p.stack[depth].tag != "list"; depth-- {
		if p.stack[depth].tag == "*" {
			p.close("*")
			return
		}
	}
}

// plainOption also removes the tags, for example a color in the name of an author.
func plainOption(source string) string { return plain(bbcode.ReplaceAllString(source, "")) }

// plain removes the markers and the entities from a part of the source. A smiley becomes its code.
func plain(source string) string {
	if strings.Contains(source, "<!--") {
		source = token.ReplaceAllStringFunc(source, func(part string) string {
			if match := token.FindStringSubmatch(part); match[1] != "" {
				return match[2]
			}
			return part
		})
	}
	if strings.Contains(source, "<") {
		source = markup.ReplaceAllString(source, "")
	}
	return html.UnescapeString(strings.ReplaceAll(source, uidMark, ""))
}
