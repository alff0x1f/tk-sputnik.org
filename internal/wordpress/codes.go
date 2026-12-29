package wordpress

import (
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// codeElement replaces a shortcode that has no content. Its attributes are the name and the source of the shortcode.
const codeElement = "wp-code"

var (
	code         = regexp.MustCompile(`\[(/?)([a-zA-Z][\w-]*)([^\[\]\n]*)\]`)
	hasAttribute = regexp.MustCompile(`^\s+\w+\s*=`)

	// blockCodes have a content. The others in this list have none, or their content is usual text.
	blockCodes = []string{"caption", "toggle", "spoiler"}
	plainCodes = []string{"box", "one_half", "one_half_last"}
	emptyCodes = []string{"gallery", "map", "gview", "peg-gallery"}
)

type openCode struct {
	name, attributes string
	// place is the index of the piece that starts the block.
	place int
}

// replaceCodes changes the shortcodes to elements, so that the HTML parser corrects their nesting too.
// It returns the unknown shortcodes. Their marks go away, but the text between them stays.
func replaceCodes(source string) (result string, unknown []string) {
	var pieces []string
	var stack []openCode
	tokens := html.NewTokenizer(strings.NewReader(source))
	for tokens.Next() != html.ErrorToken {
		raw := string(tokens.Raw())
		if tokens.Token().Type != html.TextToken {
			pieces = append(pieces, raw)
			continue
		}
		end := 0
		for _, match := range code.FindAllStringSubmatchIndex(raw, -1) {
			isEnd, name, attributes := match[2] != match[3], raw[match[4]:match[5]], raw[match[6]:match[7]]
			replacement := ""
			switch {
			case slices.Contains(plainCodes, name):
				replacement = "\n\n"
			case slices.Contains(emptyCodes, name):
				if !isEnd {
					replacement = "<" + codeElement + ` name="` + name + `" value="` + html.EscapeString(attributes) + `"></` + codeElement + ">"
				}
			case slices.Contains(blockCodes, name) && !isEnd:
				stack = append(stack, openCode{name, attributes, len(pieces) + 1})
			case slices.Contains(blockCodes, name):
				replacement = closeCode(name, &stack, pieces)
			case hasAttribute.MatchString(attributes) || strings.Contains(source, "[/"+name+"]"):
				if !isEnd {
					unknown = append(unknown, name)
				}
			default:
				continue
			}
			pieces = append(pieces, raw[end:match[0]], replacement)
			end = match[1]
		}
		pieces = append(pieces, raw[end:])
	}
	// A block without an end has no known size, so only its title stays.
	for _, open := range stack {
		pieces[open.place] = lostTitle(open)
	}
	return strings.Join(pieces, ""), unknown
}

// closeCode writes the start of the block into its place and returns the end. An end without a start gives nothing.
func closeCode(name string, stack *[]openCode, pieces []string) string {
	depth := len(*stack) - 1
	for depth >= 0 && (*stack)[depth].name != name {
		depth--
	}
	if depth < 0 {
		return ""
	}
	open := (*stack)[depth]
	for _, lost := range (*stack)[depth+1:] {
		pieces[lost.place] = lostTitle(lost)
	}
	*stack = (*stack)[:depth]
	attributes := codeAttributes(open.attributes)
	if name == "caption" {
		pieces[open.place] = `<figure title="` + html.EscapeString(attributes["caption"]) + `">`
		return "</figure>"
	}
	title := attributes["title"]
	if title == "" {
		title = "Подробнее"
	}
	pieces[open.place] = "<details><summary>" + html.EscapeString(title) + "</summary>"
	return "</details>"
}

func lostTitle(open openCode) string {
	attributes := codeAttributes(open.attributes)
	return html.EscapeString(attributes["title"] + attributes["caption"])
}
