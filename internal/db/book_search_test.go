package db

import (
	"os"
	"strings"
	"testing"
)

func TestSearchGeseniusFindsAlphabet(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/books/Gesenius Hebrew Grammar.book"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Gesenius is not installed")
	}
	hits := SearchBookChapters(path, "alphabet", 5)
	if len(hits) == 0 || hits[0].ID <= 0 || !strings.Contains(strings.ToLower(hits[0].Snippet), "alphabet") {
		t.Fatalf("alphabet hits = %+v", hits)
	}
	if len(SearchBookChapters(path, "x", 5)) != 0 {
		t.Fatal("a one-letter query should not search")
	}
}
