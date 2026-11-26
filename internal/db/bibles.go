package db

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"BibleMateDesktop/internal/parser"
)

type VerseRow struct {
	Book    int    `json:"b"`
	Chapter int    `json:"c"`
	Verse   int    `json:"v"`
	Text    string `json:"text"`
}

type SearchVerseResult struct {
	Ref     string `json:"ref"`
	Content string `json:"content"`
	Bible   string `json:"bible"`
	Book    int    `json:"b"`
	Chapter int    `json:"c"`
	Verse   int    `json:"v"`
}

type BibleSearchResponse struct {
	Results       []SearchVerseResult `json:"results"`
	BookCounts    map[int]int         `json:"book_counts"`
	ChapterCounts map[string]int      `json:"chapter_counts"`
	LimitReached  bool                `json:"limit_reached"`
}

// GetBibleChapter fetches chapter HTML from the Bible table, falling back to Verses table.
func GetBibleChapter(dbPath string, b, c int) (string, error) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return "", err
	}
	var scripture string
	err = conn.QueryRow("SELECT Scripture FROM Bible WHERE Book=? AND Chapter=?", b, c).Scan(&scripture)
	if err == nil && scripture != "" {
		return scripture, nil
	}
	verses, err := GetBibleChapterVerses(dbPath, b, c)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for i, v := range verses {
		if i > 0 {
			sb.WriteString("<br>")
		}
		sb.WriteString(fmt.Sprintf(`<verse><vid id="v%d.%d.%d" onclick="luV(%d)">%d</vid> %s</verse>`, v.Book, v.Chapter, v.Verse, v.Verse, v.Verse, v.Text))
	}
	return sb.String(), nil
}

// GetBibleChapterVerses fetches all verses for a given Book and Chapter.
func GetBibleChapterVerses(dbPath string, b, c int) ([]VerseRow, error) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query("SELECT Book, Chapter, Verse, Scripture FROM Verses WHERE Book=? AND Chapter=? ORDER BY Verse", b, c)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []VerseRow
	for rows.Next() {
		var r VerseRow
		if err := rows.Scan(&r.Book, &r.Chapter, &r.Verse, &r.Text); err == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

func GetBibleBookList(dbPath string) ([]int, error) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query("SELECT DISTINCT Book FROM Verses WHERE Book > 0 ORDER BY Book")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var b int
		if err := rows.Scan(&b); err == nil {
			out = append(out, b)
		}
	}
	return out, nil
}

func GetBibleChapterList(dbPath string, b int) ([]int, error) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query("SELECT DISTINCT Chapter FROM Verses WHERE Book=? ORDER BY Chapter", b)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var c int
		if err := rows.Scan(&c); err == nil {
			out = append(out, c)
		}
	}
	return out, nil
}

func GetBibleVerseList(dbPath string, b, c int) ([]int, error) {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query("SELECT DISTINCT Verse FROM Verses WHERE Book=? AND Chapter=? ORDER BY Verse", b, c)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err == nil {
			out = append(out, v)
		}
	}
	return out, nil
}

var (
	refDetectRe   = regexp.MustCompile(` [0-9]+?[:：][0-9]`)
	clBlockRe     = regexp.MustCompile(`(?s)<cl[^>]*>.*?</cl>`)
	otClauseIDRe  = regexp.MustCompile(`class="[^"]*\bch(\d+)\b`)
	ntClauseIDRe  = regexp.MustCompile(`<cl id="c(\d+)"`)
	odbClauseIDRe = regexp.MustCompile(`(?:id="c(\d+)"|cl\('(\d+)'\)|class="[^"]*\bch(\d+)\b)`)
)

func loadClauseMap(clauseDBPath string, b, c int) map[string]string {
	out := map[string]string{}
	if clauseDBPath == "" {
		return out
	}
	conn, err := OpenReadOnly(clauseDBPath)
	if err != nil {
		return out
	}
	rows, err := conn.Query("SELECT ClauseID, Translation FROM clauses WHERE Book=? AND Chapter=?", b, c)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var tr string
		if err := rows.Scan(&cid, &tr); err == nil {
			out[fmt.Sprintf("%d", cid)] = tr
		}
	}
	return out
}

// InjectOriginalDiscourseClauses fills <trans></trans> in ODB.bible with clauses from *.clause DBs.
func InjectOriginalDiscourseClauses(content, clauseDBPath string, b, c int) string {
	if clauseDBPath == "" || !strings.Contains(content, "<trans></trans>") {
		return content
	}
	clauseMap := loadClauseMap(clauseDBPath, b, c)
	if len(clauseMap) == 0 {
		return content
	}
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if strings.Contains(line, "<trans></trans>") {
			if m := odbClauseIDRe.FindStringSubmatch(line); len(m) > 1 {
				cid := m[1]
				if cid == "" {
					cid = m[2]
				}
				if cid == "" {
					cid = m[3]
				}
				if tr, ok := clauseMap[cid]; ok {
					lines[i] = strings.Replace(line, "<trans></trans>", "<trans>"+tr+"</trans>", 1)
				}
			}
		}
	}
	return strings.Join(lines, "\n")
}

// InjectOriginalParallelClauses fills <trans1></trans1><trans2></trans2> in OPB.bible.
func InjectOriginalParallelClauses(content, clauseDB1, clauseDB2 string, b, c int) string {
	if !strings.Contains(content, "<trans1></trans1><trans2></trans2>") {
		return content
	}
	m1 := loadClauseMap(clauseDB1, b, c)
	m2 := m1
	if clauseDB2 != clauseDB1 {
		m2 = loadClauseMap(clauseDB2, b, c)
	}
	cidRe := ntClauseIDRe
	if b < 40 {
		cidRe = otClauseIDRe
	}
	return clBlockRe.ReplaceAllStringFunc(content, func(block string) string {
		m := cidRe.FindStringSubmatch(block)
		if len(m) < 2 {
			return block
		}
		cid := m[1]
		t1 := m1[cid]
		t2 := m2[cid]
		return strings.ReplaceAll(block, "<trans1></trans1><trans2></trans2>", fmt.Sprintf("<trans1>%s</trans1><trans2>%s</trans2>", t1, t2))
	})
}

// SearchBibleContent searches or retrieves verses across one or more Bible DB paths.
// searchMode: 1=literal (LIKE), 2=regex (REGEXP), 3=semantic (vector_db).
func SearchBibleContent(
	userInput string,
	dbPaths []string,
	bookFilter []int,
	searchMode int,
	topSimilar int,
	caseSensitive bool,
	versesLimit int,
	lang string,
	htmlOut bool,
	vectorDBPath string,
	queryVector []float32,
) BibleSearchResponse {
	resp := BibleSearchResponse{
		Results:       []SearchVerseResult{},
		BookCounts:    map[int]int{},
		ChapterCounts: map[string]int{},
	}
	if len(dbPaths) == 0 {
		return resp
	}
	if versesLimit <= 0 {
		versesLimit = 2000
	}

	p := parser.NewVerseParser(lang)
	var refs []parser.VerseRef
	if refDetectRe.MatchString(userInput) {
		refs = p.ExtractAllReferences(userInput, strings.Contains(userInput, `<ref onclick="bcv(`))
	}

	if len(refs) == 0 && searchMode == 3 && len(queryVector) > 0 && vectorDBPath != "" {
		if topSimilar <= 0 {
			topSimilar = 20
		}
		hits := SearchBibleVectors(vectorDBPath, queryVector, topSimilar, bookFilter)
		for _, h := range hits {
			refs = append(refs, parser.VerseRef{Book: h.Book, Chapter: h.Chapter, Verse: h.Verse})
		}
	}

	if len(refs) > 0 {
		// Deduplicate
		seen := map[parser.VerseRef]bool{}
		var unique []parser.VerseRef
		for _, r := range refs {
			if !seen[r] {
				seen[r] = true
				unique = append(unique, r)
			}
		}
		for _, r := range unique {
			resp.BookCounts[r.Book] += len(dbPaths)
			ck := fmt.Sprintf("%d:%d", r.Book, r.Chapter)
			resp.ChapterCounts[ck] += len(dbPaths)
		}
		if len(unique) > versesLimit {
			unique = unique[:versesLimit]
			resp.LimitReached = true
		}

		for _, dbPath := range dbPaths {
			abb := strings.TrimSuffix(filepath.Base(dbPath), ".bible")
			conn, err := OpenReadOnly(dbPath)
			if err != nil {
				continue
			}
			for _, r := range unique {
				if r.IsRange() {
					expanded := p.ExpandRefs([]parser.VerseRef{r})
					var sb strings.Builder
					b1, c1, v1 := r.Book, r.Chapter, r.Verse
					for _, bcv := range expanded {
						var txt string
						if err := conn.QueryRow("SELECT Scripture FROM Verses WHERE Book=? AND Chapter=? AND Verse=?", bcv[0], bcv[1], bcv[2]).Scan(&txt); err != nil {
							continue
						}
						txt = strings.TrimSpace(txt)
						if !htmlOut {
							txt = parser.StripHTML(txt)
						}
						sb.WriteString(fmt.Sprintf("<vid>%d</vid> %s ", bcv[2], txt))
					}
					refStr := p.BcvToVerseReference(r, false)
					if len(dbPaths) > 1 {
						refStr += " [" + abb + "]"
					}
					resp.Results = append(resp.Results, SearchVerseResult{
						Ref: refStr, Content: strings.TrimSpace(sb.String()), Bible: abb, Book: b1, Chapter: c1, Verse: v1,
					})
				} else {
					var txt string
					if err := conn.QueryRow("SELECT Scripture FROM Verses WHERE Book=? AND Chapter=? AND Verse=?", r.Book, r.Chapter, r.Verse).Scan(&txt); err != nil {
						continue
					}
					txt = strings.TrimSpace(txt)
					if !htmlOut {
						txt = parser.StripHTML(txt)
					}
					refStr := p.BcvToVerseReference(r, false)
					if len(dbPaths) > 1 {
						refStr += " [" + abb + "]"
					}
					resp.Results = append(resp.Results, SearchVerseResult{
						Ref: refStr, Content: txt, Bible: abb, Book: r.Book, Chapter: r.Chapter, Verse: r.Verse,
					})
				}
			}
		}
		return resp
	}

	// Literal or Regex search concurrently across dbPaths
	bookClause := ""
	if len(bookFilter) > 0 {
		strs := make([]string, len(bookFilter))
		for i, b := range bookFilter {
			strs[i] = fmt.Sprintf("%d", b)
		}
		bookClause = "Book IN (" + strings.Join(strs, ",") + ") AND "
	}

	pattern := userInput
	op := "REGEXP"
	if searchMode == 1 {
		op = "LIKE"
		pattern = "%" + userInput + "%"
	} else if !caseSensitive && !strings.HasPrefix(pattern, "(?i)") {
		pattern = "(?i)" + pattern
	}

	type dbRes struct {
		rows []SearchVerseResult
		bc   map[int]int
		cc   map[string]int
	}
	resChan := make(chan dbRes, len(dbPaths))
	var wg sync.WaitGroup

	for _, dbPath := range dbPaths {
		wg.Add(1)
		go func(dp string) {
			defer wg.Done()
			abb := strings.TrimSuffix(filepath.Base(dp), ".bible")
			conn, err := OpenReadOnly(dp)
			if err != nil {
				return
			}
			if searchMode == 1 {
				if caseSensitive {
					_, _ = conn.Exec("PRAGMA case_sensitive_like = true")
				} else {
					_, _ = conn.Exec("PRAGMA case_sensitive_like = false")
				}
			}
			var hasPlain int
			_ = conn.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='VersesPlain'").Scan(&hasPlain)
			table := "Verses"
			if hasPlain > 0 {
				table = "VersesPlain"
			}
			q := fmt.Sprintf("SELECT Book, Chapter, Verse, Scripture FROM %s WHERE %s(Scripture %s ?) ORDER BY Book, Chapter, Verse", table, bookClause, op)
			rows, err := conn.Query(q, pattern)
			if err != nil {
				return
			}
			defer rows.Close()

			local := dbRes{bc: map[int]int{}, cc: map[string]int{}}
			for rows.Next() {
				var b, c, v int
				var txt string
				if err := rows.Scan(&b, &c, &v, &txt); err != nil {
					continue
				}
				local.bc[b]++
				local.cc[fmt.Sprintf("%d:%d", b, c)]++
				if len(local.rows) < versesLimit {
					if hasPlain > 0 && htmlOut {
						var rich string
						if err := conn.QueryRow("SELECT Scripture FROM Verses WHERE Book=? AND Chapter=? AND Verse=?", b, c, v).Scan(&rich); err == nil {
							txt = rich
						}
					}
					txt = strings.TrimSpace(txt)
					if !htmlOut {
						txt = parser.StripHTML(txt)
					}
					refStr := p.BcvToVerseReference(parser.VerseRef{Book: b, Chapter: c, Verse: v}, false)
					if len(dbPaths) > 1 {
						refStr += " [" + abb + "]"
					}
					local.rows = append(local.rows, SearchVerseResult{
						Ref: refStr, Content: txt, Bible: abb, Book: b, Chapter: c, Verse: v,
					})
				}
			}
			resChan <- local
		}(dbPath)
	}
	wg.Wait()
	close(resChan)

	for lr := range resChan {
		for k, v := range lr.bc {
			resp.BookCounts[k] += v
		}
		for k, v := range lr.cc {
			resp.ChapterCounts[k] += v
		}
		resp.Results = append(resp.Results, lr.rows...)
	}
	sort.Slice(resp.Results, func(i, j int) bool {
		if resp.Results[i].Book != resp.Results[j].Book {
			return resp.Results[i].Book < resp.Results[j].Book
		}
		if resp.Results[i].Chapter != resp.Results[j].Chapter {
			return resp.Results[i].Chapter < resp.Results[j].Chapter
		}
		if resp.Results[i].Verse != resp.Results[j].Verse {
			return resp.Results[i].Verse < resp.Results[j].Verse
		}
		return resp.Results[i].Bible < resp.Results[j].Bible
	})
	if len(resp.Results) > versesLimit {
		resp.Results = resp.Results[:versesLimit]
		resp.LimitReached = true
	}
	return resp
}

// FileExists is a helper used across db packages.
func FileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
