package db

import (
	"os"
	"strings"
	"testing"

	"BibleMateDesktop/internal/parser"
)

func TestPromiseTopicsResolveVerses(t *testing.T) {
	home, _ := os.UserHomeDir()
	coll := home + "/biblemate/data/collections3.sqlite"
	if _, err := os.Stat(coll); err != nil {
		t.Skip("collections database not installed")
	}
	topics := ListCollectionTopics(coll, "PROMISES", "")
	if len(topics) < 300 {
		t.Fatalf("promise topics = %d", len(topics))
	}
	if SafeCollectionTable("promises;drop") != "" {
		t.Fatal("collection table name was not restricted")
	}
	found := ListCollectionTopics(coll, "PROMISES", "0.2")
	if len(found) != 1 || !strings.Contains(found[0].Topic, "TEMPORAL") {
		t.Fatalf("topic 0.2 = %+v", found)
	}
	_, passages := FetchCollectionEntry(coll, "PROMISES", "0.2")
	refs := parser.NewVerseParser("eng").ExpandRefs(parser.NewVerseParser("eng").ExtractAllReferences(passages, true))
	hasPsalm := false
	hasPhilippians := false
	for _, r := range refs {
		if r == [3]int{19, 23, 1} {
			hasPsalm = true
		}
		if r == [3]int{50, 4, 19} {
			hasPhilippians = true
		}
	}
	hits := FetchVerseCollections(coll, 43, 3, 16)
	if len(hits["promises"]) == 0 || len(hits["parallels"]) == 0 {
		t.Fatalf("John 3:16 collections = %+v", hits)
	}
	chapterHits := FetchChapterCollections(coll, 43, 3)
	if len(chapterHits["promises"]) < len(hits["promises"]) || len(chapterHits["parallels"]) == 0 {
		t.Fatalf("John 3 collections = %+v", chapterHits)
	}
	if !strings.Contains(hits["promises"][0].Key, ".") || hits["promises"][0].Topic == "" {
		t.Fatalf("promise hit = %+v", hits["promises"][0])
	}
	if !hasPsalm || !hasPhilippians {
		t.Fatalf("temporal blessings refs missing psalm or philippians: %v", refs)
	}
	hope, hopePassages := FetchCollectionEntry(coll, "PROMISES", "HOPE")
	if hope != "HOPE" || strings.Count(hopePassages, "; ") < 1 {
		t.Fatalf("HOPE should join both stored topics, got %q passages %d", hope, strings.Count(hopePassages, "; ")+1)
	}
	_, parallel := FetchCollectionEntry(coll, "PARALLEL", "0.1")
	expanded := parser.NewVerseParser("eng").ExpandRefs(parser.NewVerseParser("eng").ExtractAllReferences(parallel, true))
	if len(expanded) < 4 {
		t.Fatalf("genealogy parallel did not expand, got %d refs", len(expanded))
	}
}
