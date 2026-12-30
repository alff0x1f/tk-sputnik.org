// Package excerpt makes the short plain text of a post for the lists of topics.
package excerpt

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const maxLength = 200

// FromHTML returns the start of the text in one line. It leaves out quotes, spoilers, images and their captions.
// The result is not escaped.
func FromHTML(source string) string {
	var b strings.Builder
	tokens := html.NewTokenizer(strings.NewReader(source))
	hidden, length, space := 0, 0, false
	for {
		kind := tokens.Next()
		if kind == html.ErrorToken {
			return b.String()
		}
		token := tokens.Token()
		if kind != html.TextToken {
			switch token.DataAtom {
			case atom.Blockquote, atom.Details, atom.Figure:
				if kind == html.StartTagToken {
					hidden++
				} else if kind == html.EndTagToken && hidden > 0 {
					hidden--
				}
				space = true
			case atom.Br, atom.Div, atom.P, atom.Pre, atom.Ul, atom.Ol, atom.Li, atom.Img, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Td, atom.Th:
				space = true
			}
			continue
		}
		if hidden > 0 {
			continue
		}
		for _, r := range token.Data {
			if strings.ContainsRune(" \t\r\n\u00a0", r) {
				space = true
				continue
			}
			if space && length > 0 {
				b.WriteByte(' ')
				length++
			}
			space = false
			b.WriteRune(r)
			length++
			if length > maxLength {
				return cut(b.String())
			}
		}
	}
}

func cut(text string) string {
	for utf8.RuneCountInString(text) >= maxLength {
		_, size := utf8.DecodeLastRuneInString(text)
		text = text[:len(text)-size]
	}
	return strings.TrimRight(text, " ") + "…"
}
