package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLookupEnglishWord(t *testing.T) {
	home, _ := os.UserHomeDir()
	dbPath := filepath.Join(home, "biblemate", "data", "lookup", "wordnet.sqlite")
	if _, err := os.Stat(dbPath); err != nil {
		t.Skip("wordnet.sqlite not installed")
	}

	cases := []struct {
		query     string
		wantLemma string
	}{
		{"take", "take"},
		{"took", "take"},
		{"taken", "take"},
		{"taking", "take"},
		{"running", "run"},
		{"shepherd’s", "shepherd"},
		{"cometh", "come"},
		{"knowest", "know"},
		{"spake", "speak"},
		{"begat", "beget"},
		{"Jerusalem", "Jerusalem"},
		{"saw", "see"},
	}

	for _, tc := range cases {
		res, err := LookupEnglishWord(dbPath, tc.query)
		if err != nil {
			t.Fatalf("LookupEnglishWord(%q) error: %v", tc.query, err)
		}
		if res.Missing {
			t.Fatalf("LookupEnglishWord(%q) reported missing", tc.query)
		}
		found := false
		for _, e := range res.Entries {
			if strings.EqualFold(e.Lemma, tc.wantLemma) && len(e.Senses) > 0 {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("LookupEnglishWord(%q): expected lemma %q in %+v", tc.query, tc.wantLemma, res.Entries)
		}
	}
}
