package db

import "strings"

// CleanText replaces the bytes that PostgreSQL text cannot hold, so a query with this value does not fail.
func CleanText(value string) string {
	const replacement = "\uFFFD"
	return strings.ReplaceAll(strings.ToValidUTF8(value, replacement), "\x00", replacement)
}
