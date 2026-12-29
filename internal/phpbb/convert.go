package phpbb

import (
	"fmt"
	"html"
	"image/gif"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/alff0x1f/tk-sputnik.org/static"
)

const smiliesPath = "img/smilies"

// Text is the text of a post as phpBB keeps it.
type Text struct {
	Source, UID string
	// Attachments are the names of the files, the newest first. This order gives the numbers in the text.
	Attachments []string
}

// Problems are the parts of a post that a person must check.
type Problems struct {
	// Tags are unknown tags. They stay in the post as text.
	Tags []string
	// Links are the links to the old forum without a target. They stay as they were.
	Links []string
}

type converter struct {
	resolve     func([]Target) (string, bool)
	attachments []string
	placed      map[int]bool
	problems    Problems
}

var (
	outerBreaks   = regexp.MustCompile(`^(?:\s|<br>)+|(?:\s|<br>)+$`)
	manyBreaks    = regexp.MustCompile(`(?:\s*<br>\s*){3,}`)
	emailPattern  = regexp.MustCompile(`^[^\s@<>"]+@[^\s@<>"]+$`)
	schemePattern = regexp.MustCompile(`(?i)^https?://[^\s/]`)
	// mobileMark is the text and the image that the old forum added to each post from a phone. Quotes have it too,
	// sometimes without the first bracket or the end of the size tag.
	mobileMark = regexp.MustCompile(`(?:\s|<br>)*<span class="post-small"><b><i>\[? ?` +
		`(?:Сообщение оставлено с мобильного устройства|Post made via Mobile Device) \]</i></b>(?:</span>|\[/size\])` +
		`(?:\s*<a href="[^"]*/mobile\.png"[^>]*>[^<]*</a>)?`)
)

// Convert returns safe HTML. The function resolve gives the address of the first target that exists.
func Convert(text Text, resolve func([]Target) (string, bool)) (string, Problems) {
	root, hasHTML := parse(text.Source, text.UID)
	c := converter{resolve: resolve, attachments: text.Attachments, placed: map[int]bool{}}
	result := mobileMark.ReplaceAllString(c.children(root, false), "")
	result = outerBreaks.ReplaceAllString(result, "")
	if hasHTML {
		result = manyBreaks.ReplaceAllString(result, "<br><br>")
	}
	for i := len(c.attachments) - 1; i >= 0; i-- {
		if !c.placed[i] {
			result += `<div class="post-attachment">` + attachmentText(c.attachments[i]) + "</div>"
		}
	}
	return result, c.problems
}

// children joins the parts of a node. Blocks have their own space, so one line break near them is not necessary.
func (c *converter) children(parent *node, inLink bool) string {
	var b strings.Builder
	afterBlock := slices.Contains(blockTags, parent.tag)
	for i, n := range parent.children {
		if n.tag != tagText {
			b.WriteString(c.render(n, inLink))
			afterBlock = slices.Contains(blockTags, n.tag)
			continue
		}
		value := n.text
		if afterBlock {
			value = strings.TrimPrefix(value, "\n")
		}
		if i+1 < len(parent.children) && slices.Contains(blockTags, parent.children[i+1].tag) {
			value = strings.TrimSuffix(value, "\n")
		}
		b.WriteString(textHTML(value))
		afterBlock = false
	}
	return b.String()
}

func (c *converter) render(n *node, inLink bool) string {
	switch n.tag {
	case tagText:
		return textHTML(n.text)
	case tagSmiley:
		return smiley(n.option, n.text)
	case tagLink:
		if inLink {
			return textHTML(n.text)
		}
		return c.link(n.option, n.text)
	case "b", "i", "u", "del":
		return "<" + n.tag + ">" + c.children(n, inLink) + "</" + n.tag + ">"
	case "color":
		return c.children(n, inLink)
	case "size":
		return c.size(n, inLink)
	case "center":
		return `<div class="post-center">` + c.children(n, inLink) + "</div>"
	case "code":
		return "<pre><code>" + html.EscapeString(strings.Trim(n.text, "\n")) + "</code></pre>"
	case "quote":
		author := ""
		if name := strings.TrimSpace(n.option); name != "" {
			author = "<cite>" + html.EscapeString(name) + "</cite>"
		}
		return "<blockquote>" + author + c.children(n, inLink) + "</blockquote>"
	case "spoiler":
		title := strings.TrimSpace(n.option)
		if title == "" {
			title = "Спойлер"
		}
		return "<details><summary>" + html.EscapeString(title) + "</summary>" + c.children(n, inLink) + "</details>"
	case "list":
		return c.list(n, inLink)
	case "*":
		return "<br>• " + c.children(n, inLink)
	case "url":
		return c.url(n, inLink)
	case "email":
		return email(n, inLink)
	case "img":
		return image(n.text, inLink)
	case "attachment":
		return c.attachment(n)
	}
	if slices.Contains(rawTags, n.tag) {
		if inLink {
			return textHTML(n.text)
		}
		return c.link(strings.TrimSpace(n.text), n.text)
	}
	c.problems.Tags = append(c.problems.Tags, n.tag)
	value := ""
	if n.option != "" {
		value = "=" + n.option
	}
	return html.EscapeString("["+n.tag+value+"]") + c.children(n, inLink) + html.EscapeString("[/"+n.tag+"]")
}

func (c *converter) size(n *node, inLink bool) string {
	content := c.children(n, inLink)
	percent, err := strconv.Atoi(n.option)
	switch {
	case err != nil || percent == 100:
		return content
	case percent < 100:
		return `<span class="post-small">` + content + "</span>"
	}
	return `<span class="post-large">` + content + "</span>"
}

// list puts a text that is not in an item into its own item without a mark.
func (c *converter) list(n *node, inLink bool) string {
	name := "ol"
	if slices.Contains([]string{"", "disc", "circle", "square"}, n.option) {
		name = "ul"
	}
	var b strings.Builder
	b.WriteString("<" + name + ">")
	other := &node{tag: "*"}
	flush := func() {
		if content := outerBreaks.ReplaceAllString(c.children(other, inLink), ""); content != "" {
			b.WriteString(`<li class="post-no-mark">` + content + "</li>")
		}
		other.children = nil
	}
	for _, child := range n.children {
		if child.tag != "*" {
			other.children = append(other.children, child)
			continue
		}
		flush()
		b.WriteString("<li>" + outerBreaks.ReplaceAllString(c.children(child, inLink), "") + "</li>")
	}
	flush()
	b.WriteString("</" + name + ">")
	return b.String()
}

func (c *converter) url(n *node, inLink bool) string {
	address := strings.TrimSpace(n.option)
	if address == "" {
		address = strings.TrimSpace(n.text)
		if len(n.children) > 0 {
			address = strings.TrimSpace(contentText(n))
		}
	}
	switch {
	case len(n.children) == 0:
		if inLink {
			return textHTML(address)
		}
		return c.link(address, address)
	case inLink:
		return c.children(n, true)
	}
	href, attributes, ok := c.href(address)
	if !ok {
		content := c.children(n, false)
		if address == "" || strings.TrimSpace(contentText(n)) == address {
			return content
		}
		return content + html.EscapeString(" ("+address+")")
	}
	text := strings.TrimSpace(contentText(n))
	if !hasImage(n) {
		if text == "" || attributes == "" && isAddress(text, address) {
			return anchor(href, attributes, html.EscapeString(href))
		}
		return anchor(href, attributes, c.children(n, true))
	}
	// A link cannot be in a link, so the images come first and then the link of the source.
	if text == "" {
		if only := n.children[0]; len(n.children) == 1 && strings.TrimSpace(only.text) == address {
			return image(address, false)
		}
		text = serverName(address)
	}
	return images(n) + anchor(href, attributes, textHTML(text))
}

func hasImage(n *node) bool {
	return n.tag == "img" || slices.ContainsFunc(n.children, hasImage)
}

func images(n *node) string {
	if n.tag == "img" {
		return image(n.text, false) + " "
	}
	var b strings.Builder
	for _, child := range n.children {
		b.WriteString(images(child))
	}
	return b.String()
}

// contentText is the text of a node without its images.
func contentText(n *node) string {
	if n.tag == "img" {
		return ""
	}
	var b strings.Builder
	b.WriteString(n.text)
	for _, child := range n.children {
		b.WriteString(contentText(child))
	}
	return b.String()
}

// link makes a link from an address and its text. Without a permitted address, it gives only the text.
func (c *converter) link(address, text string) string {
	href, attributes, ok := c.href(address)
	if !ok {
		return textHTML(text)
	}
	if attributes == "" && isAddress(text, address) {
		text = href
	}
	return anchor(href, attributes, html.EscapeString(text))
}

// href changes the address of a link to the old forum. The attributes are empty for a page of this site.
func (c *converter) href(address string) (href, attributes string, ok bool) {
	if mail, isMail := strings.CutPrefix(address, "mailto:"); isMail && emailPattern.MatchString(mail) {
		return address, ` rel="nofollow"`, true
	}
	if !schemePattern.MatchString(address) {
		return "", "", false
	}
	if targets, internal := ParseAddress(address); internal {
		if page, found := c.resolve(targets); found {
			return page, "", true
		}
		c.problems.Links = append(c.problems.Links, address)
	}
	return address, ` rel="nofollow ugc"`, true
}

// isAddress is true also for the short forms of the address that phpBB shows.
func isAddress(text, address string) bool {
	text = strings.TrimSpace(text)
	if text == address || strings.HasSuffix(address, "://"+text) {
		return true
	}
	if strings.HasPrefix(text, topicPage) || strings.HasPrefix(text, forumPage) {
		return strings.HasSuffix(address, text)
	}
	start, end, short := strings.Cut(text, " ... ")
	return short && strings.HasPrefix(address, start) && strings.HasSuffix(address, end)
}

func anchor(href, attributes, content string) string {
	return `<a href="` + html.EscapeString(href) + `"` + attributes + ">" + content + "</a>"
}

func email(n *node, inLink bool) string {
	address := strings.TrimSpace(n.option)
	if address == "" {
		address = strings.TrimSpace(n.text)
	}
	if inLink || !emailPattern.MatchString(address) {
		return textHTML(n.text)
	}
	return anchor("mailto:"+address, ` rel="nofollow"`, textHTML(n.text))
}

func image(address string, inLink bool) string {
	address = strings.TrimSpace(address)
	if !schemePattern.MatchString(address) {
		return textHTML(address)
	}
	text := html.EscapeString("Изображение (" + serverName(address) + ")")
	if inLink {
		return text
	}
	return anchor(address, ` rel="nofollow ugc"`, text)
}

func serverName(address string) string {
	if u, err := url.Parse(address); err == nil && u.Hostname() != "" {
		return u.Hostname()
	}
	_, rest, _ := strings.Cut(address, "://")
	name, _, _ := strings.Cut(rest, "/")
	return name
}

// attachment finds the file by its name, because in some old posts the number is of a different file.
func (c *converter) attachment(n *node) string {
	name := strings.TrimSpace(n.text)
	isSame := func(i int) bool { return !c.placed[i] && c.attachments[i] == name }
	number, err := strconv.Atoi(n.option)
	if err != nil || number < 0 || number >= len(c.attachments) || !isSame(number) {
		number = slices.Index(c.attachments, name)
	}
	if number >= 0 {
		c.placed[number] = true
	}
	return `<span class="post-attachment">` + attachmentText(name) + "</span>"
}

func attachmentText(name string) string { return html.EscapeString("Вложение: " + name) }

func textHTML(text string) string {
	return strings.ReplaceAll(html.EscapeString(text), "\n", "<br>")
}

var smileySizes = sync.OnceValue(func() map[string]string {
	sizes := map[string]string{}
	files, err := fs.ReadDir(static.Files, smiliesPath)
	if err != nil {
		panic(err)
	}
	for _, entry := range files {
		file, err := static.Files.Open(path.Join(smiliesPath, entry.Name()))
		if err != nil {
			panic(err)
		}
		config, err := gif.DecodeConfig(file)
		_ = file.Close()
		if err != nil {
			panic(fmt.Errorf("%s: %w", entry.Name(), err))
		}
		sizes[entry.Name()] = fmt.Sprintf(`width="%d" height="%d"`, config.Width, config.Height)
	}
	return sizes
})

// smiley shows the code of a smiley without a file.
func smiley(file, code string) string {
	size, ok := smileySizes()[file]
	if !ok {
		return textHTML(code)
	}
	return `<img src="` + path.Join("/static", smiliesPath, file) + `" alt="` + html.EscapeString(code) + `" ` + size + ">"
}
