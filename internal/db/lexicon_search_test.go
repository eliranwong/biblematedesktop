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
	hits := SearchLexiconTopics(path, "love", 0, 15)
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
	exact := SearchLexiconTopics(path, "G26", 0, 5)
	later := SearchLexiconTopics(path, "love", 40, 20)
	if len(later) == 0 {
		t.Fatal("love articles after the first forty were dropped")
	}
	if len(exact) == 0 || exact[0].Topic != "G26" {
		t.Fatalf("exact id search = %+v", exact)
	}
	padded := SearchLexiconTopics(path, "G0026", 0, 5)
	if len(padded) == 0 || padded[0].Topic != "G26" {
		t.Fatalf("padded id search = %+v", padded)
	}
	if FetchLexiconEntry(path, "g0026") == "" {
		t.Fatal("g0026 did not open G26")
	}
	heb := home + "/biblemate/data/lexicons/TBESH.lexicon"
	if _, err := os.Stat(heb); err != nil {
		t.Skip("Hebrew lexicon not installed")
	}
	stem := SearchLexiconTopics(heb, "H07225G", 0, 5)
	if len(stem) == 0 || stem[0].Topic != "H7225G" {
		t.Fatalf("padded Hebrew id = %+v", stem)
	}
}
