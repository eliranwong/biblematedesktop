package parser

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

//go:embed bible_books_data.json
var bibleBooksJSON []byte

type BooksData struct {
	Abbrev   map[string]map[string][]string `json:"abbrev"`
	Chapters map[string]int                 `json:"chapters"`
	Verses   map[string]map[string]int      `json:"verses"`
}

var (
	booksOnce sync.Once
	booksData BooksData
	bookAlias map[string]int // lowercase alias -> book number
	aliasKeys []string       // sorted longest-first for regex matching
)

func loadBooks() {
	booksOnce.Do(func() {
		_ = json.Unmarshal(bibleBooksJSON, &booksData)
		bookAlias = map[string]int{}
		for _, langMap := range booksData.Abbrev {
			for bStr, names := range langMap {
				bNum, err := strconv.Atoi(bStr)
				if err != nil || bNum <= 0 {
					continue
				}
				for _, n := range names {
					n = strings.TrimSpace(n)
					if n != "" {
						bookAlias[strings.ToLower(n)] = bNum
					}
				}
			}
		}
		// Add common English/Chinese abbreviations
		extra := map[string]int{
			"ge": 1, "gn": 1, "gen": 1, "ex": 2, "exo": 2, "lv": 3, "lev": 3, "nm": 4, "nu": 4, "dt": 5, "deu": 5,
			"jos": 6, "jdg": 7, "ru": 8, "1sa": 9, "2sa": 10, "1ki": 11, "2ki": 12, "1ch": 13, "2ch": 14,
			"ezr": 15, "ne": 16, "est": 17, "jb": 18, "ps": 19, "psa": 19, "psalm": 19, "pr": 20, "pro": 20,
			"ec": 21, "ecc": 21, "sos": 22, "ss": 22, "is": 23, "isa": 23, "je": 24, "jer": 24, "la": 25,
			"eze": 26, "ezk": 26, "da": 27, "dn": 27, "ho": 28, "jl": 29, "am": 30, "ob": 31, "jnh": 32,
			"mi": 33, "na": 34, "hb": 35, "zep": 36, "hg": 37, "zec": 38, "ml": 39,
			"mt": 40, "mk": 41, "lk": 42, "jn": 43, "joh": 43, "ac": 44, "rm": 45, "ro": 45,
			"1co": 46, "2co": 47, "ga": 48, "ep": 49, "php": 50, "col": 51, "1th": 52, "2th": 53,
			"1ti": 54, "2ti": 55, "tit": 56, "phm": 57, "he": 58, "jas": 59, "jm": 59,
			"1pe": 60, "2pe": 61, "1jn": 62, "2jn": 63, "3jn": 64, "jud": 65, "re": 66, "rv": 66,
		}
		for k, v := range extra {
			if _, exists := bookAlias[k]; !exists {
				bookAlias[k] = v
			}
		}
		aliasKeys = make([]string, 0, len(bookAlias))
		for k := range bookAlias {
			aliasKeys = append(aliasKeys, k)
		}
		sort.Slice(aliasKeys, func(i, j int) bool {
			if len(aliasKeys[i]) != len(aliasKeys[j]) {
				return len(aliasKeys[i]) > len(aliasKeys[j])
			}
			return aliasKeys[i] < aliasKeys[j]
		})
	})
}

func GetBooksData() BooksData {
	loadBooks()
	return booksData
}

func GetCanonicalBookNames() []string {
	loadBooks()
	out := make([]string, 0, 66)
	for i := 1; i <= 66; i++ {
		if pair, ok := booksData.Abbrev["eng"][strconv.Itoa(i)]; ok && len(pair) > 0 {
			out = append(out, pair[0])
		}
	}
	return out
}

func GetBookName(b int, lang string, full bool) string {
	loadBooks()
	if lang != "tc" && lang != "sc" {
		lang = "eng"
	}
	pair, ok := booksData.Abbrev[lang][strconv.Itoa(b)]
	if !ok || len(pair) == 0 {
		pair = booksData.Abbrev["eng"][strconv.Itoa(b)]
	}
	if len(pair) == 0 {
		return fmt.Sprintf("Book %d", b)
	}
	if full && len(pair) > 1 && pair[1] != "" {
		return pair[1]
	}
	return pair[0]
}

func GetChaptersCount(b int) int {
	loadBooks()
	return booksData.Chapters[strconv.Itoa(b)]
}

func GetVersesCount(b, c int) int {
	loadBooks()
	if m, ok := booksData.Verses[strconv.Itoa(b)]; ok {
		return m[strconv.Itoa(c)]
	}
	return 0
}

type VerseRef struct {
	Book       int
	Chapter    int
	Verse      int
	EndChapter int // 0 if single verse/range in same chapter
	EndVerse   int // 0 if single verse
}

func (r VerseRef) IsRange() bool {
	return r.EndChapter > 0 || r.EndVerse > 0
}

var (
	bcvTagRe = regexp.MustCompile(`bcv\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)(?:\s*,\s*(\d+)\s*,\s*(\d+))?\s*\)`)
	refSegRe = regexp.MustCompile(`(\d+)(?:\s*[:：]\s*(\d+)(?:\s*[-–]\s*(\d+)(?:\s*[:：]\s*(\d+))?)?)?`)
)

type VerseParser struct {
	Language string
}

func NewVerseParser(lang string) *VerseParser {
	loadBooks()
	if lang == "" {
		lang = "eng"
	}
	return &VerseParser{Language: lang}
}

func (p *VerseParser) BcvToVerseReference(ref VerseRef, isChapter bool) string {
	name := GetBookName(ref.Book, p.Language, false)
	if isChapter {
		return fmt.Sprintf("%s %d", name, ref.Chapter)
	}
	if ref.EndChapter > 0 && ref.EndVerse > 0 {
		return fmt.Sprintf("%s %d:%d-%d:%d", name, ref.Chapter, ref.Verse, ref.EndChapter, ref.EndVerse)
	}
	if ref.EndVerse > 0 && ref.EndVerse != ref.Verse {
		return fmt.Sprintf("%s %d:%d-%d", name, ref.Chapter, ref.Verse, ref.EndVerse)
	}
	return fmt.Sprintf("%s %d:%d", name, ref.Chapter, ref.Verse)
}

func (p *VerseParser) ExtractAllReferences(input string, tagged bool) []VerseRef {
	loadBooks()
	var refs []VerseRef

	if tagged {
		for _, m := range bcvTagRe.FindAllStringSubmatch(input, -1) {
			b, _ := strconv.Atoi(m[1])
			c, _ := strconv.Atoi(m[2])
			v, _ := strconv.Atoi(m[3])
			r := VerseRef{Book: b, Chapter: c, Verse: v}
			if m[4] != "" && m[5] != "" {
				r.EndChapter, _ = strconv.Atoi(m[4])
				r.EndVerse, _ = strconv.Atoi(m[5])
			}
			refs = append(refs, r)
		}
		if len(refs) > 0 {
			return refs
		}
	}

	// Normalize Chinese full-width punctuation
	norm := strings.NewReplacer("：", ":", "；", ";", "，", ",", "、", ",", "－", "-").Replace(input)
	// Split on semicolons or newlines
	parts := strings.FieldsFunc(norm, func(r rune) bool {
		return r == ';' || r == '\n'
	})

	lastBook := 0
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		bookNum, rest := matchLeadingBook(part)
		if bookNum > 0 {
			lastBook = bookNum
		} else {
			bookNum = lastBook
			rest = part
		}
		if bookNum == 0 {
			continue
		}

		// Handle comma-separated sub-references within the same book/chapter
		lastChap := 1
		subParts := strings.Split(rest, ",")
		for _, sp := range subParts {
			sp = strings.TrimSpace(sp)
			if sp == "" {
				continue
			}
			// Range like "1-3" after a chapter:verse
			if !strings.Contains(sp, ":") && lastChap > 0 && strings.Contains(sp, "-") {
				// Could be verse range "16-18" if we already had a colon in this part
				if strings.Contains(rest, ":") {
					bounds := strings.SplitN(sp, "-", 2)
					v1, err1 := strconv.Atoi(strings.TrimSpace(bounds[0]))
					v2, err2 := strconv.Atoi(strings.TrimSpace(bounds[1]))
					if err1 == nil && err2 == nil {
						refs = append(refs, VerseRef{Book: bookNum, Chapter: lastChap, Verse: v1, EndChapter: lastChap, EndVerse: v2})
						continue
					}
				}
			}
			if !strings.Contains(sp, ":") && strings.Contains(rest, ":") {
				if v, err := strconv.Atoi(sp); err == nil {
					refs = append(refs, VerseRef{Book: bookNum, Chapter: lastChap, Verse: v})
					continue
				}
			}

			m := refSegRe.FindStringSubmatch(sp)
			if m == nil {
				continue
			}
			c1, _ := strconv.Atoi(m[1])
			if c1 <= 0 {
				continue
			}
			lastChap = c1
			if m[2] == "" {
				// Chapter-only reference (e.g. "John 3")
				refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: 1})
				continue
			}
			v1, _ := strconv.Atoi(m[2])
			if m[3] != "" && m[4] != "" {
				c2, _ := strconv.Atoi(m[3])
				v2, _ := strconv.Atoi(m[4])
				refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: v1, EndChapter: c2, EndVerse: v2})
				lastChap = c2
			} else if m[3] != "" {
				v2, _ := strconv.Atoi(m[3])
				refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: v1, EndChapter: c1, EndVerse: v2})
			} else {
				refs = append(refs, VerseRef{Book: bookNum, Chapter: c1, Verse: v1})
			}
		}
	}
	return refs
}

func matchLeadingBook(s string) (int, string) {
	lower := strings.ToLower(strings.TrimSpace(s))
	for _, key := range aliasKeys {
		if strings.HasPrefix(lower, key) {
			after := lower[len(key):]
			if after == "" || after[0] == ' ' || after[0] == '.' || (after[0] >= '0' && after[0] <= '9') {
				rest := strings.TrimSpace(strings.TrimPrefix(s[len(key):], "."))
				return bookAlias[key], rest
			}
		}
	}
	return 0, s
}

func (p *VerseParser) ExpandRefs(refs []VerseRef) [][3]int {
	var out [][3]int
	seen := map[[3]int]bool{}
	add := func(b, c, v int) {
		k := [3]int{b, c, v}
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	for _, r := range refs {
		if !r.IsRange() {
			add(r.Book, r.Chapter, r.Verse)
			continue
		}
		cEnd := r.EndChapter
		if cEnd == 0 {
			cEnd = r.Chapter
		}
		for c := r.Chapter; c <= cEnd; c++ {
			vStart := 1
			if c == r.Chapter {
				vStart = r.Verse
			}
			vEnd := GetVersesCount(r.Book, c)
			if vEnd == 0 {
				vEnd = r.EndVerse
			}
			if c == cEnd && r.EndVerse > 0 && r.EndVerse < vEnd {
				vEnd = r.EndVerse
			}
			if c == r.Chapter && c == cEnd && r.EndVerse > 0 {
				vEnd = r.EndVerse
			}
			for v := vStart; v <= vEnd; v++ {
				add(r.Book, c, v)
			}
		}
	}
	return out
}

func (p *VerseParser) ExtractExhaustiveReferences(input string) [][3]int {
	return p.ExpandRefs(p.ExtractAllReferences(input, false))
}

var plainRefRe = regexp.MustCompile(`(?i)\b([1-3]?\s*[A-Za-z]+)\s+(\d+):(\d+)(?:-(\d+))?`)

// ParseText tags plain-text verse references into clickable <ref onclick="bcv(b,c,v)"> links.
func (p *VerseParser) ParseText(text string) string {
	loadBooks()
	return plainRefRe.ReplaceAllStringFunc(text, func(match string) string {
		refs := p.ExtractAllReferences(match, false)
		if len(refs) == 0 {
			return match
		}
		r := refs[0]
		return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">%s</ref>`, r.Book, r.Chapter, r.Verse, match)
	})
}
