package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLiteralSearchRespectsCase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CASE.bible")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE Verses (Book INT, Chapter INT, Verse INT, Scripture TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO Verses VALUES (43,3,16,'For God so loved the world'), (43,21,15,'Jesus said, Love one another')`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()

	loose := SearchBibleContent("Love", []string{path}, nil, 1, 5, false, 20, "eng", false, "", nil)
	if len(loose.Results) != 2 {
		t.Fatalf("case-insensitive Love hits = %d", len(loose.Results))
	}
	strict := SearchBibleContent("Love", []string{path}, nil, 1, 5, true, 20, "eng", false, "", nil)
	if len(strict.Results) != 1 || !strings.Contains(strict.Results[0].Content, "Love one another") {
		t.Fatalf("case-sensitive Love hits = %+v", strict.Results)
	}
}

func TestSearchBibleBookCounts(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NET bible not installed")
	}
	res := SearchBibleContent("covenant", []string{path}, nil, 1, 20, false, 50, "eng", true, "", nil)
	if len(res.Results) == 0 || len(res.BookCounts) < 2 {
		t.Fatalf("expected hits across books, results=%d books=%d", len(res.Results), len(res.BookCounts))
	}
	ot, nt := 0, 0
	for b, n := range res.BookCounts {
		if n <= 0 {
			continue
		}
		if b < 40 {
			ot += n
		} else {
			nt += n
		}
	}
	if ot == 0 || nt == 0 {
		t.Fatalf("covenant should hit both testaments, OT=%d NT=%d", ot, nt)
	}
	genesis := SearchBibleContent("covenant", []string{path}, []int{1}, 1, 20, false, 50, "eng", true, "", nil)
	for _, row := range genesis.Results {
		if row.Book != 1 {
			t.Fatalf("book filter returned book %d", row.Book)
		}
	}
	if genesis.BookCounts[1] == 0 {
		t.Fatal("Genesis count missing")
	}
}

func TestSearchKeepsWordTooltips(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NET bible not installed")
	}
	res := SearchBibleContent("John 3:16", []string{path}, nil, 1, 5, false, 5, "eng", true, "", nil)
	for _, row := range res.Results {
		if row.Book == 43 && row.Chapter == 3 && row.Verse == 16 {
			if !strings.Contains(row.Content, `class="tooltip-word"`) || !strings.Contains(row.Content, `data-word="w50654"`) {
				t.Fatalf("John 3:16 search HTML lost word notes: %s", row.Content)
			}
			return
		}
	}
	t.Fatalf("John 3:16 missing from search results: %+v", res.Results)
}

func TestChineseReferenceSearch(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NET bible not installed")
	}
	res := SearchBibleContent("約 3:16", []string{path}, nil, 1, 5, false, 5, "tc", false, "", nil)
	if len(res.Results) != 1 || res.Results[0].Book != 43 || res.Results[0].Chapter != 3 || res.Results[0].Verse != 16 {
		t.Fatalf("約 3:16 = %+v", res.Results)
	}
	tight := SearchBibleContent("約3:16", []string{path}, nil, 1, 5, false, 5, "tc", false, "", nil)
	if len(tight.Results) != 1 || tight.Results[0].Verse != 16 {
		t.Fatalf("約3:16 = %+v", tight.Results)
	}
	both := SearchBibleContent("約 3:16；羅 5:8", []string{path}, nil, 1, 5, false, 5, "tc", false, "", nil)
	if len(both.Results) != 2 || both.Results[1].Book != 45 || both.Results[1].Chapter != 5 || both.Results[1].Verse != 8 {
		t.Fatalf("two refs = %+v", both.Results)
	}
	word := SearchBibleContent("love", []string{path}, nil, 1, 5, false, 5, "tc", false, "", nil)
	if len(word.Results) == 0 || word.Results[0].Book == 0 {
		t.Fatalf("love should stay a text search: %+v", word.Results)
	}
}

func TestJohn316PlainVerse(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NET bible not installed")
	}
	text := GetBibleVersePlain(path, 43, 3, 16)
	if len(text) < 20 || !strings.Contains(strings.ToLower(text), "loved") {
		t.Fatalf("John 3:16 plain text = %q", text)
	}
}
