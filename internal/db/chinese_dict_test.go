package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLookupChineseWord(t *testing.T) {
	home, _ := os.UserHomeDir()
	dbPath := filepath.Join(home, "biblemate", "data", "lookup", "chinese.sqlite")
	if _, err := os.Stat(dbPath); err != nil {
		t.Skip("chinese.sqlite not installed")
	}

	cases := []string{"恩典", "救贖", "救赎", "憐憫", "怜悯", "耶穌", "耶稣", "恩典與真理"}
	for _, q := range cases {
		res, err := LookupChineseWord(dbPath, q)
		if err != nil {
			t.Fatalf("LookupChineseWord(%q) error: %v", q, err)
		}
		if res.Missing {
			t.Fatalf("LookupChineseWord(%q) reported missing", q)
		}
		if len(res.Moedict) == 0 && len(res.Cedict) == 0 {
			t.Errorf("LookupChineseWord(%q) returned no definitions", q)
		}
	}
}
