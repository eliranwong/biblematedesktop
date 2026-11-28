package db

import (
	"os"
	"strings"
	"testing"
)

func TestSearchStudyTitlesAaron(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/vectors/dictionary.db"
	if _, err := os.Stat(path); err != nil {
		t.Skip("dictionary index not installed")
	}
	hits := SearchStudyTitles(path, "Dictionary", "Aaron", 8)
	if len(hits) == 0 || hits[0].Title != "Aaron" {
		t.Fatalf("expected Aaron first, got %+v", hits)
	}
	found := false
	for _, h := range hits {
		if h.Path == "EAS9" {
			found = true
		}
		if strings.Contains(h.Title, "Aaronites") && hits[0].Title != "Aaron" {
			t.Fatalf("longer title outranked the exact name: %+v", hits)
		}
	}
	if !found {
		t.Fatalf("EAS9 missing: %+v", hits)
	}
	if got := SearchStudyTitles(path, "not_a_table", "Aaron", 5); len(got) != 0 {
		t.Fatalf("unknown table returned %+v", got)
	}
}
