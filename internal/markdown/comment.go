// Package markdown changes the texts that people write into safe HTML.
package markdown

import (
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/alff0x1f/tk-sputnik.org/internal/smilies"
)

// linkAttributes tell the search engines that the club does not recommend the page.
const linkAttributes = ` rel="nofollow ugc"`

var (
	webAddress = regexp.MustCompile(`(?i)https?://[^\s\p{Z}<>"«»]+`)
	smileyCode = regexp.MustCompile(`:([a-z_]+):`)
)

// Comment shows plain text with links, old smileys and line breaks.
func Comment(text string) string {
	var b strings.Builder
	end := 0
	for _, match := range webAddress.FindAllStringIndex(text, -1) {
		address := trimAddress(text[match[0]:match[1]])
		if !isWebAddress(address) {
			continue
		}
		b.WriteString(plainText(text[end:match[0]]))
		escaped := html.EscapeString(address)
		b.WriteString(`<a href="` + escaped + `"` + linkAttributes + ">" + escaped + "</a>")
		end = match[0] + len(address)
	}
	b.WriteString(plainText(text[end:]))
	return b.String()
}

func plainText(text string) string {
	var b strings.Builder
	for text != "" {
		match := smileyCode.FindStringSubmatchIndex(text)
		if match == nil {
			break
		}
		name := text[match[2]:match[3]]
		image, ok := smilies.Image(name, smilies.Code(name))
		if !ok {
			// The last colon can start the next smiley.
			b.WriteString(textHTML(text[:match[1]-1]))
			text = text[match[1]-1:]
			continue
		}
		b.WriteString(textHTML(text[:match[0]]) + image)
		text = text[match[1]:]
	}
	b.WriteString(textHTML(text))
	return b.String()
}

func textHTML(text string) string {
	return strings.ReplaceAll(html.EscapeString(text), "\n", "<br>")
}

// trimAddress cuts off only the punctuation that can end a sentence, so an address with brackets stays whole.
func trimAddress(address string) string {
	for {
		shorter := strings.TrimRight(address, ".,;:!?'…")
		if strings.HasSuffix(shorter, ")") && strings.Count(shorter, ")") > strings.Count(shorter, "(") {
			shorter = shorter[:len(shorter)-1]
		}
		if shorter == address {
			return address
		}
		address = shorter
	}
}

func isWebAddress(address string) bool {
	u, err := url.Parse(address)
	return err == nil && u.Hostname() != "" && (u.Scheme == "http" || u.Scheme == "https")
}
