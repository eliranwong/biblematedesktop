package api

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"BibleMateDesktop/internal/config"
	"BibleMateDesktop/internal/db"
	"BibleMateDesktop/internal/parser"
	"BibleMateDesktop/internal/staticdata"
)

type Engine struct {
	Cfg *config.Manager
}

func NewEngine(cfg *config.Manager) *Engine {
	return &Engine{Cfg: cfg}
}

// Execute parses and executes a triple-colon API query: `{keyword}:::{options}:::{query}`
func (e *Engine) Execute(rawQuery, lang string, custom bool) string {
	rawQuery = strings.TrimSpace(rawQuery)
	if rawQuery == "" {
		return "[NO_CONTENT]"
	}
	parts := strings.SplitN(rawQuery, ":::", 2)
	if len(parts) < 2 {
		return e.getVerses(rawQuery, lang, custom)
	}
	keyword := strings.ToLower(strings.TrimSpace(parts[0]))
	rest := parts[1]

	switch keyword {
	case "chapter":
		return e.getChapter(rest, lang, custom)
	case "comparechapter":
		return e.getCompareChapters(rest, lang, custom)
	case "verses", "bible":
		return e.getVerses(rest, lang, custom)
	case "literal":
		return e.searchVerses(rest, 1, lang, custom)
	case "regex":
		return e.searchVerses(rest, 2, lang, custom)
	case "search":
		lit := e.searchVerses(rest, 1, lang, custom)
		if lit == "" {
			lit = "[NO_CONTENT]"
		}
		return "## Literal Search\n\n" + lit
	case "morphology":
		return e.getMorphology(rest, lang, custom)
	case "commentary":
		return e.getCommentary(rest, lang, custom)
	case "xrefs", "crossreference":
		return e.getXrefs(rest, lang, custom)
	case "treasury", "tske":
		return e.getTreasury(rest, lang)
	case "promises":
		return e.getCollection("PROMISES", "Promises", rest, lang, custom)
	case "parallels":
		return e.getCollection("PARALLEL", "Parallels", rest, lang, custom)
	case "lexicons":
		return e.getLexicon(rest, custom)
	case "chronology":
		return e.getChronology(rest)
	case "topics":
		return e.getEXLB("exlbt", rest, lang)
	case "locations":
		return e.getEXLB("exlbl", rest, lang)
	case "characters":
		return e.getEXLB("exlbp", rest, lang)
	case "names":
		return e.getNames(rest, lang)
	case "dictionaries":
		return parser.HTMLToPlainText(db.FetchDataEntry(filepath.Join(e.Cfg.DataDir, "data", "dictionary.data"), "Dictionary", rest))
	case "encyclopedias":
		return e.getEncyclopedia(rest)
	default:
		return "[NO_CONTENT]"
	}
}

func (e *Engine) resolveOptions(q, defaultBible string, custom bool) ([]string, []int, string) {
	available := map[string]bool{}
	for _, b := range e.Cfg.GetBibleVersionList(custom) {
		available[b] = true
	}
	canon := parser.GetCanonicalBookNames()
	bookMap := map[string]int{}
	for i, name := range canon {
		bookMap[name] = i + 1
	}

	selectedBibles := []string{defaultBible}
	var selectedBooks []int
	if strings.Contains(q, ":::") {
		spl := strings.SplitN(q, ":::", 2)
		opts := spl[0]
		q = spl[1]
		var vb []string
		bookSet := map[int]bool{}
		for _, item := range strings.Split(opts, ",") {
			item = strings.TrimSpace(item)
			if available[item] {
				vb = append(vb, item)
			} else if item == "OT" {
				for i := 1; i <= 39; i++ {
					bookSet[i] = true
				}
			} else if item == "NT" {
				for i := 40; i <= 66; i++ {
					bookSet[i] = true
				}
			} else if id, ok := bookMap[item]; ok {
				bookSet[id] = true
			}
		}
		if len(vb) > 0 {
			selectedBibles = vb
		}
		for id := range bookSet {
			selectedBooks = append(selectedBooks, id)
		}
	}
	return selectedBibles, selectedBooks, q
}

func (e *Engine) getChapter(q, lang string, custom bool) string {
	bibles, _, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	module := bibles[0]
	p := parser.NewVerseParser(lang)
	refs := p.ExtractAllReferences(query, false)
	dbPath := e.Cfg.GetBiblePath(module, custom)
	var chapters []string
	seen := map[[2]int]bool{}
	for _, r := range refs {
		k := [2]int{r.Book, r.Chapter}
		if seen[k] {
			continue
		}
		seen[k] = true
		verses, err := db.GetBibleChapterVerses(dbPath, r.Book, r.Chapter)
		if err != nil || len(verses) == 0 {
			continue
		}
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("## %s [%s]\n\n", p.BcvToVerseReference(r, true), module))
		for _, v := range verses {
			sb.WriteString(fmt.Sprintf("(%d) %s\n", v.Verse, parser.StripHTML(v.Text)))
		}
		chapters = append(chapters, sb.String())
	}
	return strings.Join(chapters, "\n---\n")
}

func (e *Engine) getCompareChapters(q, lang string, custom bool) string {
	bibles, _, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	if len(bibles) == 1 && bibles[0] == "NET" {
		bibles = []string{"NET", "OHGBi"}
	}
	var out []string
	for _, b := range bibles {
		out = append(out, e.getChapter(b+":::"+query, lang, custom))
	}
	return strings.Join(out, "\n---\n")
}

func (e *Engine) getVerses(q, lang string, custom bool) string {
	bibles, _, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	var paths []string
	for _, b := range bibles {
		if p := e.Cfg.GetBiblePath(b, custom); p != "" {
			paths = append(paths, p)
		}
	}
	res := db.SearchBibleContent(query, paths, nil, 1, 20, false, e.Cfg.GetSettings().VersesLimit, lang, false, "", nil)
	var lines []string
	for _, r := range res.Results {
		lines = append(lines, fmt.Sprintf("(%s) %s", r.Ref, r.Content))
	}
	return strings.Join(lines, "\n")
}

func (e *Engine) searchVerses(q string, mode int, lang string, custom bool) string {
	bibles, books, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	var paths []string
	for _, b := range bibles {
		if p := e.Cfg.GetBiblePath(b, custom); p != "" {
			paths = append(paths, p)
		}
	}
	res := db.SearchBibleContent(query, paths, books, mode, 20, false, e.Cfg.GetSettings().VersesLimit, lang, false, "", nil)
	var lines []string
	for _, r := range res.Results {
		lines = append(lines, fmt.Sprintf("(%s) %s", r.Ref, r.Content))
	}
	return strings.Join(lines, "\n")
}

func (e *Engine) getMorphology(q, lang string, custom bool) string {
	p := parser.NewVerseParser(lang)
	morphDB := e.Cfg.ResolveDB("morphology.sqlite", custom)
	var out []string
	for _, bcv := range p.ExtractExhaustiveReferences(q) {
		words := db.FetchMorphology(morphDB, bcv[0], bcv[1], bcv[2])
		if len(words) == 0 {
			continue
		}
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("## Morphology - %s\n\n", p.BcvToVerseReference(parser.VerseRef{Book: bcv[0], Chapter: bcv[1], Verse: bcv[2]}, false)))
		for _, w := range words {
			sb.WriteString(fmt.Sprintf("- **%s** (%s): %s — %s\n", w.Word, w.LexicalEntry, w.Morphology, w.Gloss))
		}
		out = append(out, sb.String())
	}
	return strings.Join(out, "\n\n---\n\n")
}

func (e *Engine) getCommentary(q, lang string, custom bool) string {
	module := "AIC"
	if lang == "tc" {
		module = "AICTC"
	} else if lang == "sc" {
		module = "AICSC"
	}
	if strings.Contains(q, ":::") {
		spl := strings.SplitN(q, ":::", 2)
		if e.Cfg.GetCommentaryPath(spl[0], custom) != "" {
			module = spl[0]
		}
		q = spl[1]
	}
	dbPath := e.Cfg.GetCommentaryPath(module, custom)
	p := parser.NewVerseParser(lang)
	var out []string
	for _, bcv := range p.ExtractExhaustiveReferences(q) {
		html := db.FetchCommentary(dbPath, bcv[0], bcv[1], bcv[2], lang)
		if html != "" {
			out = append(out, fmt.Sprintf("## %s - %s\n\n%s", module, p.BcvToVerseReference(parser.VerseRef{Book: bcv[0], Chapter: bcv[1], Verse: bcv[2]}, false), parser.HTMLToPlainText(html)))
		}
	}
	return strings.Join(out, "\n\n---\n\n")
}

func (e *Engine) getXrefs(q, lang string, custom bool) string {
	bibles, _, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	module := bibles[0]
	p := parser.NewVerseParser(lang)
	xrefDB := filepath.Join(e.Cfg.DataDir, "cross-reference.sqlite")
	var out []string
	for _, bcv := range p.ExtractExhaustiveReferences(query) {
		xr := db.FetchXrefs(xrefDB, bcv[0], bcv[1], bcv[2])
		if xr == "" {
			continue
		}
		refStr := p.BcvToVerseReference(parser.VerseRef{Book: bcv[0], Chapter: bcv[1], Verse: bcv[2]}, false)
		verses := e.getVerses(module+":::"+refStr+"; "+xr, lang, custom)
		out = append(out, fmt.Sprintf("## Cross References - %s\n\n%s", refStr, verses))
	}
	return strings.Join(out, "\n\n---\n\n")
}

func (e *Engine) getTreasury(q, lang string) string {
	p := parser.NewVerseParser(lang)
	xrefDB := filepath.Join(e.Cfg.DataDir, "cross-reference.sqlite")
	var out []string
	for _, bcv := range p.ExtractExhaustiveReferences(q) {
		html := db.FetchTSKE(xrefDB, bcv[0], bcv[1], bcv[2])
		if html != "" {
			refStr := p.BcvToVerseReference(parser.VerseRef{Book: bcv[0], Chapter: bcv[1], Verse: bcv[2]}, false)
			out = append(out, fmt.Sprintf("## TSKE - %s\n\n%s", refStr, parser.HTMLToPlainText(html)))
		}
	}
	return strings.Join(out, "\n\n---\n\n")
}

func (e *Engine) getCollection(table, label, q, lang string, custom bool) string {
	bibles, _, query := e.resolveOptions(q, e.Cfg.GetDefaultBible(lang), custom)
	collDB := filepath.Join(e.Cfg.DataDir, "collections3.sqlite")
	topic, passages := db.FetchCollectionEntry(collDB, table, query)
	if passages == "" {
		return "[NO_CONTENT]"
	}
	verses := e.getVerses(bibles[0]+":::"+passages, lang, custom)
	return fmt.Sprintf("## %s - %s\n\n%s", label, topic, verses)
}

func (e *Engine) getLexicon(q string, custom bool) string {
	lex := "SECE"
	topic := q
	if strings.Contains(q, ":::") {
		spl := strings.SplitN(q, ":::", 2)
		lex = spl[0]
		topic = spl[1]
	}
	p := e.Cfg.GetLexiconPath(lex, custom)
	if p == "" {
		return "[NO_CONTENT]"
	}
	return parser.HTMLToPlainText(db.FetchLexiconEntry(p, topic))
}

func (e *Engine) getChronology(q string) string {
	events := staticdata.Get().BibleEvents
	var sb strings.Builder
	sb.WriteString("## Bible Chronology\n\n")
	var re *regexp.Regexp
	if q != "" {
		re, _ = regexp.Compile("(?i)" + q)
	}
	for _, ev := range events {
		if re == nil || re.MatchString(ev.Year) || re.MatchString(ev.Event) || re.MatchString(ev.Reference) {
			sb.WriteString(fmt.Sprintf("- %s | %s | %s\n", ev.Year, ev.Event, ev.Reference))
		}
	}
	return sb.String()
}

func (e *Engine) getEXLB(table, q, lang string) string {
	if lang == "tc" || lang == "sc" {
		table += "_" + lang
	}
	html := db.FetchDataEntry(filepath.Join(e.Cfg.DataDir, "data", "exlb3.data"), table, q)
	if html == "" {
		return "[NO_CONTENT]"
	}
	return parser.HTMLToPlainText(html)
}

func (e *Engine) getNames(q, lang string) string {
	tbl := "exlbn"
	if lang == "tc" || lang == "sc" {
		tbl += "_" + lang
	}
	conn, err := db.OpenReadOnly(filepath.Join(e.Cfg.DataDir, "vectors", "exlbn.db"))
	if err != nil {
		return ""
	}
	var entry string
	_ = conn.QueryRow(fmt.Sprintf("SELECT entry FROM %s WHERE path=? LIMIT 1", tbl), q).Scan(&entry)
	return entry
}

func (e *Engine) getEncyclopedia(q string) string {
	tbl := "ISB"
	if strings.Contains(q, ":::") {
		spl := strings.SplitN(q, ":::", 2)
		tbl = spl[0]
		q = spl[1]
	} else if len(q) >= 3 {
		prefix := q[:3]
		if _, ok := config.Encyclopedias[prefix]; ok {
			tbl = prefix
		}
	}
	return parser.HTMLToPlainText(db.FetchDataEntry(filepath.Join(e.Cfg.DataDir, "data", "encyclopedia.data"), tbl, q))
}
