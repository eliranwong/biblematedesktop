package api

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"BibleMateDesktop/internal/config"
)

func TestAPIQueryWithLocalData(t *testing.T) {
	cfg := config.NewManager()
	netPath := filepath.Join(cfg.DataDir, "bibles", "NET.bible")
	if _, err := os.Stat(netPath); err != nil {
		t.Skip("NET.bible not present in ~/biblemate/data; skipping live DB test")
	}

	eng := NewEngine(cfg)
	out := eng.Execute("verses:::NET:::John 3:16", "eng", true)
	if !strings.Contains(out, "John 3:16") {
		t.Fatalf("expected John 3:16 in output, got: %s", out)
	}

	morph := eng.Execute("morphology:::John 3:16", "eng", true)
	if !strings.Contains(morph, "Morphology") {
		t.Fatalf("expected Morphology header, got: %s", morph)
	}
}
