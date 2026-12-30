package channels

import (
	"slices"
	"testing"
	"time"

	"github.com/alff0x1f/tk-sputnik.org/internal/clubtime"
)

func TestArticleOfDay(t *testing.T) {
	t.Parallel()
	const count = 40
	var keys []articleKey
	for id := range int64(count) {
		keys = append(keys, articleKey{ID: id + 1, HasLargeCover: true}, articleKey{ID: id + 1001})
	}
	midnight := time.Date(2026, 12, 25, 0, 0, 0, 0, clubtime.Zone)
	var cycle []int64
	for day := range count {
		start := midnight.AddDate(0, 0, day)
		id := articleOfDay(keys, start)
		if last := articleOfDay(keys, start.AddDate(0, 0, 1).Add(-time.Nanosecond).UTC()); last != id {
			t.Errorf("day %d: the article changes from %d to %d before midnight", day, id, last)
		}
		cycle = append(cycle, id)
	}
	if again := articleOfDay(keys, midnight.AddDate(0, 0, count)); again != cycle[0] {
		t.Errorf("the second cycle starts with %d, want %d", again, cycle[0])
	}
	sorted := slices.Sorted(slices.Values(cycle))
	for i, id := range sorted {
		if id != int64(i+1) {
			t.Fatalf("a cycle does not have each candidate one time: %v", sorted)
		}
	}
	steps := map[int64]int{}
	for i := range cycle {
		steps[cycle[(i+1)%count]-cycle[i]]++
	}
	if steps[1] > count/4 || steps[-1] > count/4 {
		t.Errorf("the order is not mixed: %v", cycle)
	}

	slices.Reverse(keys)
	if id := articleOfDay(keys, midnight); id != cycle[0] {
		t.Errorf("the order of the list changes the article: %d, want %d", id, cycle[0])
	}
	if id := articleOfDay([]articleKey{{ID: 5}}, midnight); id != 0 {
		t.Errorf("the article %d without a large cover", id)
	}
}
