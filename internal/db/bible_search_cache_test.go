package db

import (
	"os"
	"reflect"
	"testing"
	"time"
)

func TestCachedAndStreamingSearchMatch(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/bibles/NET.bible"
	if _, err := os.Stat(path); err != nil {
		t.Skip("NET bible not installed")
	}

	defer SetBibleSearchCacheEnabled(true)

	cases := []struct {
		name          string
		query         string
		bookFilter    []int
		mode          int
		caseSensitive bool
	}{
		{"literal_common", "Jesus", nil, 1, false},
		{"literal_case_sensitive", "Lord", []int{43, 62}, 1, true},
		{"literal_apostrophe", "man's", nil, 1, false},
		{"regex_pattern", `God.*love`, nil, 2, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ClearBibleSearchCache()
			SetBibleSearchCacheEnabled(true)
			tCold := time.Now()
			cold := SearchBibleContent(tc.query, []string{path}, tc.bookFilter, tc.mode, 20, tc.caseSensitive, 2000, "eng", true, "", nil)
			coldDur := time.Since(tCold)

			tWarm := time.Now()
			warm := SearchBibleContent(tc.query, []string{path}, tc.bookFilter, tc.mode, 20, tc.caseSensitive, 2000, "eng", true, "", nil)
			warmDur := time.Since(tWarm)

			SetBibleSearchCacheEnabled(false)
			tStream := time.Now()
			stream := SearchBibleContent(tc.query, []string{path}, tc.bookFilter, tc.mode, 20, tc.caseSensitive, 2000, "eng", true, "", nil)
			streamDur := time.Since(tStream)

			if len(cold.Results) == 0 {
				t.Fatalf("expected hits for %q", tc.query)
			}
			if !reflect.DeepEqual(cold, warm) {
				t.Fatalf("cold and warm cache results differ for %q", tc.query)
			}
			if !reflect.DeepEqual(warm, stream) {
				t.Fatalf("cached (hits=%d) and streaming (hits=%d) results differ for %q", len(warm.Results), len(stream.Results), tc.query)
			}
			t.Logf("%s: hits=%d cold=%v warm=%v streaming=%v", tc.name, len(warm.Results), coldDur, warmDur, streamDur)
		})
	}
}

func TestMorphologyCachedAndConcurrentSQLMatch(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/morphology.sqlite"
	if _, err := os.Stat(path); err != nil {
		t.Skip("morphology database not installed")
	}

	defer SetBibleSearchCacheEnabled(true)

	queries := []struct {
		name    string
		query   string
		books   []int
		chapter int
		limit   int
	}{
		{"greek_agape", "G26|", nil, 0, 0},
		{"greek_jesus", "G2424|", nil, 0, 0},
		{"hebrew_hifil", "E70234|verb,%|%,hif‘il,%", nil, 0, 0},
		{"hebrew_code", "E70001|@prep", nil, 0, 50},
		{"filtered_john", "G26|", []int{43}, 15, 20},
	}

	for _, tc := range queries {
		t.Run(tc.name, func(t *testing.T) {
			ClearBibleSearchCache()
			SetBibleSearchCacheEnabled(true)
			tCold := time.Now()
			coldRefs, coldLim := MorphologyRefs(path, tc.query, tc.books, tc.chapter, tc.limit)
			coldDur := time.Since(tCold)

			tWarm := time.Now()
			warmRefs, warmLim := MorphologyRefs(path, tc.query, tc.books, tc.chapter, tc.limit)
			warmBD := MorphologyBreakdown(path, tc.query, tc.books, tc.chapter)
			warmDur := time.Since(tWarm)

			SetBibleSearchCacheEnabled(false)
			tConc := time.Now()
			concRefs, concLim := MorphologyRefs(path, tc.query, tc.books, tc.chapter, tc.limit)
			concBD := MorphologyBreakdown(path, tc.query, tc.books, tc.chapter)
			concDur := time.Since(tConc)

			if coldLim != warmLim || warmLim != concLim || !reflect.DeepEqual(coldRefs, warmRefs) || !reflect.DeepEqual(warmRefs, concRefs) {
				t.Fatalf("refs mismatch: cold=%d warm=%d conc=%d", len(coldRefs), len(warmRefs), len(concRefs))
			}
			if !reflect.DeepEqual(warmBD, concBD) {
				t.Fatalf("breakdown mismatch: warm=%+v conc=%+v", warmBD, concBD)
			}
			t.Logf("%s: refs=%d cold=%v warm(refs+bd)=%v concurrentSQL(refs+bd)=%v", tc.name, len(warmRefs), coldDur, warmDur, concDur)
		})
	}
}

func TestTier1And2StudyAndLexiconSearchMatch(t *testing.T) {
	home, _ := os.UserHomeDir()
	defer SetBibleSearchCacheEnabled(true)

	encVec := home + "/biblemate/data/vectors/encyclopedia.db"
	if _, err := os.Stat(encVec); err == nil {
		t.Run("study_titles_MSC", func(t *testing.T) {
			ClearBibleSearchCache()
			SetBibleSearchCacheEnabled(true)
			tCold := time.Now()
			cold := SearchStudyTitles(encVec, "MSC", "David", 50)
			coldDur := time.Since(tCold)

			tWarm := time.Now()
			warm := SearchStudyTitles(encVec, "MSC", "David", 50)
			warmDur := time.Since(tWarm)

			SetBibleSearchCacheEnabled(false)
			tStream := time.Now()
			stream := SearchStudyTitles(encVec, "MSC", "David", 50)
			streamDur := time.Since(tStream)

			if len(warm) == 0 || !reflect.DeepEqual(cold, warm) || !reflect.DeepEqual(warm, stream) {
				t.Fatalf("MSC title mismatch: cold=%d warm=%d stream=%d", len(cold), len(warm), len(stream))
			}
			t.Logf("MSC titles (49k rows): hits=%d cold=%v warm=%v streaming=%v", len(warm), coldDur, warmDur, streamDur)
		})
	}

	bdb := home + "/biblemate/data/lexicons/BDB.lexicon"
	if _, err := os.Stat(bdb); err == nil {
		t.Run("lexicon_BDB", func(t *testing.T) {
			ClearBibleSearchCache()
			SetBibleSearchCacheEnabled(true)
			tCold := time.Now()
			cold := SearchLexiconTopics(bdb, "covenant", 0, 50)
			coldDur := time.Since(tCold)

			tWarm := time.Now()
			warm := SearchLexiconTopics(bdb, "covenant", 0, 50)
			warmDur := time.Since(tWarm)

			SetBibleSearchCacheEnabled(false)
			tStream := time.Now()
			stream := SearchLexiconTopics(bdb, "covenant", 0, 50)
			streamDur := time.Since(tStream)

			if len(warm) == 0 || !reflect.DeepEqual(cold, warm) || !reflect.DeepEqual(warm, stream) {
				t.Fatalf("BDB lexicon mismatch: cold=%d warm=%d stream=%d", len(cold), len(warm), len(stream))
			}
			t.Logf("BDB lexicon (80MB): hits=%d cold=%v warm=%v streaming=%v", len(warm), coldDur, warmDur, streamDur)
		})
	}

	encData := home + "/biblemate/data/data/encyclopedia.data"
	if _, err := os.Stat(encData); err == nil {
		t.Run("data_entries_MSC", func(t *testing.T) {
			t0 := time.Now()
			hits := SearchDataEntries(encData, "MSC", "covenant", 50)
			dur := time.Since(t0)
			if len(hits) == 0 {
				t.Fatal("expected hits in MSC encyclopedia.data")
			}
			t.Logf("encyclopedia.data MSC (198MB): hits=%d concurrent=%v", len(hits), dur)
		})
	}
}
