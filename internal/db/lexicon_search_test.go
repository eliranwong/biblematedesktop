package db

import (
	"os"
	"strings"
	"testing"
)

func TestSearchLexiconByGloss(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/lexicons/TBESG.lexicon"
	if _, err := os.Stat(path); err != nil {
		t.Skip("Greek lexicon not installed")
	}
	hits := SearchLexiconTopics(path, "love", 15)
	if len(hits) == 0 {
		t.Fatal("love returned no lexicon rows")
	}
	found := false
	for _, h := range hits {
		if h.Topic == "G26" {
			found = true
			if !strings.Contains(strings.ToLower(h.Label), "love") {
				t.Fatalf("G26 label = %q", h.Label)
			}
		}
	}
	if !found {
		t.Fatalf("G26 missing from love results: %+v", hits[:min(5, len(hits))])
	}
	exact := SearchLexiconTopics(path, "G26", 5)
	if len(exact) == 0 || exact[0].Topic != "G26" {
		t.Fatalf("exact id search = %+v", exact)
	}
}
