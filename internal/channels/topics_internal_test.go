package channels

import (
	"slices"
	"testing"
)

func TestPageNumbers(t *testing.T) {
	tests := []struct {
		current, last int
		want          []int
	}{
		{1, 1, []int{1}},
		{1, 5, []int{1, 2, 3, 4, 5}},
		{1, 9, []int{1, 2, 3, 0, 8, 9}},
		{10, 60, []int{1, 2, 0, 8, 9, 10, 11, 12, 0, 59, 60}},
		{58, 60, []int{1, 2, 0, 56, 57, 58, 59, 60}},
		{60, 60, []int{1, 2, 0, 58, 59, 60}},
	}
	for _, tt := range tests {
		if got := (pages{current: tt.current, last: tt.last}).numbers(); !slices.Equal(got, tt.want) {
			t.Errorf("page %d of %d: %v, want %v", tt.current, tt.last, got, tt.want)
		}
	}
}

func TestPlural(t *testing.T) {
	want := map[int]string{0: "many", 1: "one", 2: "few", 4: "few", 5: "many", 11: "many", 14: "many", 21: "one",
		22: "few", 101: "one", 111: "many", 1183: "few"}
	for n, form := range want {
		if got := plural(n, "one", "few", "many"); got != form {
			t.Errorf("%d: %s, want %s", n, got, form)
		}
	}
}
