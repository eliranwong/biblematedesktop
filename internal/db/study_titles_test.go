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

func TestChineseTopicIndexFile(t *testing.T) {
	home, _ := os.UserHomeDir()
	data := home + "/biblemate/data"
	path, table := EXLBVectorPath(data, "exlbt", "tc")
	if table != "exlbt_tc" || !strings.HasSuffix(path, "/vectors/exlbt_tc.db") {
		t.Fatalf("topic index: %s %s", path, table)
	}
	people, peopleTable := EXLBVectorPath(data, "exlbp", "tc")
	if peopleTable != "exlbp_tc" || !strings.HasSuffix(people, "/vectors/exlbp.db") {
		t.Fatalf("people index: %s %s", people, peopleTable)
	}
	eng, engTable := EXLBVectorPath(data, "exlbt", "eng")
	if engTable != "exlbt" || !strings.HasSuffix(eng, "/vectors/exlbt.db") {
		t.Fatalf("english topics: %s %s", eng, engTable)
	}
	if _, err := os.Stat(path); err != nil {
		t.Skip("Chinese topic index not installed")
	}
	hits := SearchStudyTitles(path, table, "神是愛", 5)
	if len(hits) == 0 || !strings.Contains(hits[0].Title, "神是愛") {
		t.Fatalf("expected 神是愛, got %+v", hits)
	}
	listed := ListStudyTitles(path, table, 0, 5)
	if len(listed) == 0 || listed[0].Title == "" {
		t.Fatalf("empty Chinese topic list: %+v", listed)
	}
}
