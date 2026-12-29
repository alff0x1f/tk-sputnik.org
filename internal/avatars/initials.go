package avatars

import (
	"strings"
	"unicode"
)

// initials returns the first letters of the first two words of a username.
func initials(username string) string {
	words := strings.FieldsFunc(username, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var result strings.Builder
	for _, word := range words[:min(len(words), 2)] {
		for _, r := range word {
			result.WriteRune(unicode.ToUpper(r))
			break
		}
	}
	return result.String()
}
