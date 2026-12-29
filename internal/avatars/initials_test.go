package avatars

import "testing"

func TestInitials(t *testing.T) {
	for username, want := range map[string]string{
		"alff0x1f":           "A",
		"горный турист":      "ГТ",
		"ivan_petrov.sergey": "IP",
		"7 вершин":           "7В",
	} {
		if got := initials(username); got != want {
			t.Errorf("initials(%q) = %q, want %q", username, got, want)
		}
	}
}
