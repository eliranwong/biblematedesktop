package db

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"BibleMateDesktop/internal/parser"
)

type TooltipData struct {
	Description string `json:"description"`
	Links       string `json:"links"`
}

var (
	morphWordIDRe = regexp.MustCompile(`^(wh|w)[0-9]+$`)
	strongWordRe  = regexp.MustCompile(`^(H|G)[0-9]`)
	eventLink1Re  = regexp.MustCompile(`(onclick|ondblclick)="(bdbid|bdbeid|bdagid|halotid|chalotid|lsjid|lex|cr|bcv)\((.*?)\)"`)
	eventLink2Re  = regexp.MustCompile(`(onclick|ondblclick)='(bdbid|bdbeid|bdagid|halotid|chalotid|lsjid|lex|cr|bcv)\((.*?)\)'`)
	ubaCmdRe      = regexp.MustCompile(`<ref onclick='document\.title="BIBLE:::([^<>]+?)"'>`)
)

func GetTooltipData(
	word string,
	hebrewLexPath string,
	greekLexPath string,
	hebrewLexName string,
	greekLexName string,
	morphDBPath string,
	bibleNoteDBPath string,
	availableLexicons map[string]bool,
) *TooltipData {
	if strings.HasPrefix(word, "bn,") {
		return getBNData(word, bibleNoteDBPath)
	}
	if morphWordIDRe.MatchString(word) {
		return getMorphologyTooltip(word, morphDBPath, availableLexicons)
	}
	if strongWordRe.MatchString(word) {
		lexPath := greekLexPath
		lexName := greekLexName
		if strings.HasPrefix(word, "H") {
			lexPath = hebrewLexPath
			lexName = hebrewLexName
		}
		return getLexicalTooltip(word, lexPath, lexName)
	}
	return nil
}

func getLexicalTooltip(word, dbPath, lexName string) *TooltipData {
	if dbPath == "" {
		return nil
	}
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	var def string
	if err := conn.QueryRow("SELECT Definition FROM Lexicon WHERE Topic=? LIMIT 1", word).Scan(&def); err != nil {
		return nil
	}
	content := fmt.Sprintf(`<ref onclick='lex("%s")'>[%s] %s</ref><hr>%s`, word, lexName, word, def)
	content = rewriteLinkEvents(content)
	return &TooltipData{Description: content}
}

func getMorphologyTooltip(word, morphDBPath string, availableLexicons map[string]bool) *TooltipData {
	if morphDBPath == "" {
		return nil
	}
	conn, err := OpenReadOnly(morphDBPath)
	if err != nil {
		return nil
	}

	extraCols := []string{"eStrongContextSpecific", "BDAGContextSpecific", "LSJContextSpecific", "HALOTContextSpecific", "CHALOTContextSpecific", "BDBEContextSpecific"}
	present := map[string]bool{}
	if rows, err := conn.Query("PRAGMA table_info(morphology)"); err == nil {
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull int
			var dflt any
			var pk int
			if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
				present[name] = true
			}
		}
		_ = rows.Close()
	}

	var presentExtras []string
	for _, col := range extraCols {
		if present[col] {
			presentExtras = append(presentExtras, col)
		}
	}

	baseCols := "WordID, ClauseID, Book, Chapter, Verse, Word, LexicalEntry, MorphologyCode, Morphology, Lexeme, Transliteration, Pronunciation, Interlinear, Translation, Gloss"
	cols := baseCols
	if len(presentExtras) > 0 {
		cols += ", " + strings.Join(presentExtras, ", ")
	}

	isHeb := strings.HasPrefix(word, "wh")
	idStr := strings.TrimPrefix(strings.TrimPrefix(word, "wh"), "w")
	wordID, err := strconv.Atoi(idStr)
	if err != nil {
		return nil
	}

	cond := "WordID=? AND Book > 39"
	if isHeb {
		cond = "WordID=? AND Book < 40"
	}
	q := fmt.Sprintf("SELECT %s FROM morphology WHERE %s LIMIT 1", cols, cond)

	var (
		rWordID, clauseID, book, chapter, verse                                       int
		wText, lexicalEntry, morphCode, morphology, lexeme, translit, pron, inter, tr, gloss string
	)
	extraVals := make([]string, len(presentExtras))
	dest := []any{&rWordID, &clauseID, &book, &chapter, &verse, &wText, &lexicalEntry, &morphCode, &morphology, &lexeme, &translit, &pron, &inter, &tr, &gloss}
	for i := range extraVals {
		dest = append(dest, &extraVals[i])
	}
	if err := conn.QueryRow(q, wordID).Scan(dest...); err != nil {
		return nil
	}

	extraMap := map[string]string{}
	for i, col := range presentExtras {
		extraMap[col] = extraVals[i]
	}

	audioPath := "/ognt_audio"
	audioMod := "OGNT"
	tag := "grk"
	if book < 40 {
		audioPath = "/bhs5_audio"
		audioMod = "BHS5"
		tag = "heb"
	}
	audioFile := fmt.Sprintf("%s/%d_%d/%s_%d_%d_%d_%d.mp3", audioPath, book, chapter, audioMod, book, chapter, verse, rWordID)
	audioFileLex := fmt.Sprintf("%s/%d_%d/lex_%s_%d_%d_%d_%d.mp3", audioPath, book, chapter, audioMod, book, chapter, verse, rWordID)

	lexParts := strings.Split(lexicalEntry, ",")
	lexEntry1 := lexParts[0]
	morphParts := strings.Split(strings.TrimSuffix(morphology, ","), ",")
	var morphQueries []string
	for idx, el := range morphParts {
		if el != "" && el != "unknown" {
			if idx == 0 {
				morphQueries = append(morphQueries, el+",%")
			} else {
				morphQueries = append(morphQueries, "%,"+el+",%")
			}
		}
	}
	wordMorphQuery := lexEntry1 + "|%"
	if len(morphQueries) > 0 {
		wordMorphQuery = strings.Join(append([]string{lexEntry1}, morphQueries...), "|")
	}
	lexemeMorphQuery := lexEntry1 + "|%"

	desc := fmt.Sprintf(`<%s onclick="emitEvent('morph', ['%s']); return false;">%s</%s> | <wphono>%s</wphono> | <wphono>%s</wphono><br>
<audio controls style="margin-top: 4px;">
  <source src="%s" type="audio/mpeg">
</audio>
<%s onclick="emitEvent('morph', ['%s']); return false;">%s</%s><br>
<audio controls style="margin-top: 4px;">
  <source src="%s" type="audio/mpeg">
</audio>
<clid>%s</clid><br>
<wgloss>%s</wgloss><br>
<wtrans>%s</wtrans>`,
		tag, wordMorphQuery, wText, tag, translit, pron,
		audioFile,
		tag, lexemeMorphQuery, lexeme, tag,
		audioFileLex,
		strings.ReplaceAll(strings.TrimSuffix(morphology, ","), ",", ", "),
		inter, tr,
	)

	var extraLines []string
	estrongRaw := extraMap["eStrongContextSpecific"]
	estrongSet := map[string]bool{}
	var estrongEntries []string
	for _, e := range strings.Split(estrongRaw, ",") {
		e = strings.TrimSpace(e)
		if e != "" {
			estrongSet[e] = true
			estrongEntries = append(estrongEntries, e)
		}
	}
	var lexEntries []string
	for _, e := range strings.Split(lexicalEntry, ",") {
		e = strings.TrimSpace(e)
		if e != "" && !((strings.HasPrefix(e, "H") || strings.HasPrefix(e, "G")) && estrongSet[e]) {
			lexEntries = append(lexEntries, e)
		}
	}
	if len(lexEntries) > 0 {
		var links []string
		for _, e := range lexEntries {
			links = append(links, fmt.Sprintf(`<ref onclick="emitEvent('wd', ['%s']); return false;">%s</ref>`, e, e))
		}
		extraLines = append(extraLines, strings.Join(links, ", "))
	}
	if len(estrongEntries) > 0 {
		var links []string
		for _, e := range estrongEntries {
			links = append(links, fmt.Sprintf(`<ref onclick="emitEvent('wd', ['%s']); return false;">%s</ref>`, e, e))
		}
		extraLines = append(extraLines, strings.Join(links, ", "))
	}
	for _, lexName := range []string{"BDAG", "LSJ", "HALOT", "CHALOT", "BDBE"} {
		if !availableLexicons[lexName] {
			continue
		}
		raw := extraMap[lexName+"ContextSpecific"]
		if raw == "" {
			continue
		}
		var links []string
		for _, e := range strings.Split(raw, ",") {
			e = strings.TrimSpace(e)
			if e != "" {
				links = append(links, fmt.Sprintf(`<ref onclick="emitEvent('wd', ['%s:::%s']); return false;">%s</ref>`, lexName, e, e))
			}
		}
		if len(links) > 0 {
			extraLines = append(extraLines, strings.Join(links, ", "))
		}
	}
	if len(extraLines) > 0 {
		desc += "<hr>" + strings.Join(extraLines, ", ")
	}
	return &TooltipData{Description: desc}
}

func getBNData(word, dbPath string) *TooltipData {
	parts := strings.SplitN(word, ",", 6)
	if len(parts) < 6 || dbPath == "" {
		return nil
	}
	b, _ := strconv.Atoi(parts[2])
	c, _ := strconv.Atoi(parts[3])
	v, _ := strconv.Atoi(parts[4])
	id := parts[5]

	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	var note string
	if err := conn.QueryRow("SELECT Note FROM Notes WHERE Book=? AND Chapter=? AND Verse=? AND ID=?", b, c, v, id).Scan(&note); err != nil {
		return nil
	}
	if !strings.Contains(note, "<") && !strings.Contains(note, ">") {
		note = parser.NewVerseParser("eng").ParseText(note)
	}
	if strings.Contains(note, `<ref onclick='document.title="BIBLE:::`) {
		p := parser.NewVerseParser("eng")
		note = ubaCmdRe.ReplaceAllStringFunc(note, func(m string) string {
			sub := ubaCmdRe.FindStringSubmatch(m)
			if len(sub) > 1 {
				refs := p.ExtractAllReferences(sub[1], false)
				if len(refs) > 0 {
					return fmt.Sprintf(`<ref onclick="bcv(%d,%d,%d)">`, refs[0].Book, refs[0].Chapter, refs[0].Verse)
				}
			}
			return m
		})
	}
	note = rewriteLinkEvents(note)
	return &TooltipData{Description: note}
}

func rewriteLinkEvents(s string) string {
	s = eventLink1Re.ReplaceAllString(s, `$1="emitEvent('$2', [$3]); return false;"`)
	s = eventLink2Re.ReplaceAllString(s, `$1='emitEvent("$2", [$3]); return false;'`)
	return s
}
