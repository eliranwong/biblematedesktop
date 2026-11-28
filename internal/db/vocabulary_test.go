package db

import (
	"os"
	"strings"
	"testing"
)

func TestJohnChapterVocabulary(t *testing.T) {
	home, _ := os.UserHomeDir()
	morph := home + "/biblemate/data/morphology.sqlite"
	tagged := home + "/biblemate/data/tagged_translations.sqlite"
	if _, err := os.Stat(morph); err != nil {
		t.Skip("morphology database not installed")
	}
	got := FetchScopeVocabulary(morph, tagged, "NET", "eng", 43, 3)
	if len(got.Top) == 0 || !strings.Contains(got.Top[0].Entry, "G3588") {
		t.Fatalf("John 3 top lemma = %+v", got.Top)
	}
	if got.Top[0].Count != 109 {
		t.Fatalf("John 3 article count = %d", got.Top[0].Count)
	}
	if got.Version != "NET" || !got.Matched {
		t.Fatalf("translation version = %q matched=%v", got.Version, got.Matched)
	}
	if len(got.TranslationTop) == 0 || got.TranslationTop[0].Stopword {
		t.Fatalf("filtered translation words = %+v", got.TranslationTop)
	}
	gotOHGB := FetchScopeVocabulary(morph, tagged, "OHGB", "eng", 43, 3)
	if gotOHGB.Version != "" || len(gotOHGB.TranslationTop) != 0 {
		t.Fatalf("original-language bible should skip translation words: %+v", gotOHGB.Version)
	}
}
