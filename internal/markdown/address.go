// Package markdown changes the texts that people write into safe HTML.
package markdown

import (
	"net/url"
	"regexp"
	"strings"
)

// linkAttributes tell the search engines that the club does not recommend the page.
const linkAttributes = ` rel="nofollow ugc"`

var (
	webAddress = regexp.MustCompile(`(?i)https?://[^\s\p{Z}<>"«»]+`)
	smileyCode = regexp.MustCompile(`:([a-z_]+):`)
)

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
