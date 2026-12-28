package ui

import "strconv"

// ParsePage reads a page number from an address. An empty value means the first page.
func ParsePage(value string) (int, bool) {
	if value == "" {
		return 1, true
	}
	page, err := strconv.Atoi(value)
	return page, err == nil && page > 0
}
