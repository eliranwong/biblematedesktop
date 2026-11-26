package db

import (
	"fmt"
	"strings"

	"BibleMateDesktop/internal/parser"
)

type MorphWord struct {
	WordID          int    `json:"word_id"`
	ClauseID        int    `json:"clause_id"`
	Book            int    `json:"b"`
	Chapter         int    `json:"c"`
	Verse           int    `json:"v"`
	Word            string `json:"word"`
	LexicalEntry    string `json:"lexical_entry"`
	MorphologyCode  string `json:"morphology_code"`
	Morphology      string `json:"morphology"`
	Lexeme          string `json:"lexeme"`
	Transliteration string `json:"transliteration"`
	Pronunciation   string `json:"pronunciation"`
	Interlinear     string `json:"interlinear"`
	Translation     string `json:"translation"`
	Gloss           string `json:"gloss"`
}

func FetchCommentary(dbPath string, b, c, v int, lang string) string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	var content string
	if v > 0 {
		if err := conn.QueryRow("SELECT Content FROM Commentary WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1", b, c, v).Scan(&content); err == nil && content != "" {
			return parser.NewVerseParser(lang).ParseText(content)
		}
	}
	rows, err := conn.Query("SELECT Verse, Content FROM Commentary WHERE Book=? AND Chapter=? ORDER BY Verse", b, c)
	if err != nil {
		return ""
	}
	defer rows.Close()
	var sb strings.Builder
	p := parser.NewVerseParser(lang)
	for rows.Next() {
		var vs int
		var txt string
		if err := rows.Scan(&vs, &txt); err == nil {
			sb.WriteString(fmt.Sprintf(`<div class="q-mb-sm"><vid id="v%d.%d.%d">%d</vid> %s</div>`, b, c, vs, vs, p.ParseText(txt)))
		}
	}
	return sb.String()
}

func FetchMorphology(morphDBPath string, b, c, v int) []MorphWord {
	conn, err := OpenReadOnly(morphDBPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query("SELECT WordID, ClauseID, Book, Chapter, Verse, Word, LexicalEntry, MorphologyCode, Morphology, Lexeme, Transliteration, Pronunciation, Interlinear, Translation, Gloss FROM morphology WHERE Book=? AND Chapter=? AND Verse=? ORDER BY WordID", b, c, v)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []MorphWord
	for rows.Next() {
		var w MorphWord
		if err := rows.Scan(&w.WordID, &w.ClauseID, &w.Book, &w.Chapter, &w.Verse, &w.Word, &w.LexicalEntry, &w.MorphologyCode, &w.Morphology, &w.Lexeme, &w.Transliteration, &w.Pronunciation, &w.Interlinear, &w.Translation, &w.Gloss); err == nil {
			out = append(out, w)
		}
	}
	return out
}

func FetchXrefs(xrefDBPath string, b, c, v int) string {
	conn, err := OpenReadOnly(xrefDBPath)
	if err != nil {
		return ""
	}
	var info string
	_ = conn.QueryRow("SELECT Information FROM ScrollMapper WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1", b, c, v).Scan(&info)
	return info
}

func FetchTSKE(xrefDBPath string, b, c, v int) string {
	conn, err := OpenReadOnly(xrefDBPath)
	if err != nil {
		return ""
	}
	var info string
	_ = conn.QueryRow("SELECT Information FROM TSKe WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1", b, c, v).Scan(&info)
	return info
}

func FetchLexiconEntry(lexPath, topic string) string {
	conn, err := OpenReadOnly(lexPath)
	if err != nil {
		return ""
	}
	var def string
	if err := conn.QueryRow("SELECT Definition FROM Lexicon WHERE Topic=? LIMIT 1", topic).Scan(&def); err == nil {
		return rewriteLinkEvents(def)
	}
	return ""
}

func SearchLexiconTopics(lexPath, query string, limit int) []string {
	conn, err := OpenReadOnly(lexPath)
	if err != nil {
		return nil
	}
	if limit <= 0 {
		limit = 50
	}
	rows, err := conn.Query("SELECT Topic FROM Lexicon WHERE Topic LIKE ? ORDER BY Topic LIMIT ?", "%"+query+"%", limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err == nil {
			out = append(out, t)
		}
	}
	return out
}

type CollectionEntry struct {
	Tool     int    `json:"tool"`
	Number   int    `json:"number"`
	Topic    string `json:"topic"`
	Passages string `json:"passages"`
}

func FetchCollectionList(collDBPath, table, query string) []CollectionEntry {
	conn, err := OpenReadOnly(collDBPath)
	if err != nil {
		return nil
	}
	q := fmt.Sprintf("SELECT Tool, Number, Topic, Passages FROM %s", table)
	var args []any
	if query != "" {
		q += " WHERE Topic LIKE ? OR Passages LIKE ?"
		args = append(args, "%"+query+"%", "%"+query+"%")
	}
	q += " ORDER BY Tool, Number"
	rows, err := conn.Query(q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []CollectionEntry
	for rows.Next() {
		var e CollectionEntry
		if err := rows.Scan(&e.Tool, &e.Number, &e.Topic, &e.Passages); err == nil {
			out = append(out, e)
		}
	}
	return out
}

func FetchCollectionEntry(collDBPath, table, number string) (string, string) {
	conn, err := OpenReadOnly(collDBPath)
	if err != nil {
		return "", ""
	}
	parts := strings.SplitN(number, ".", 2)
	var topic, passages string
	if len(parts) == 2 {
		_ = conn.QueryRow(fmt.Sprintf("SELECT Topic, Passages FROM %s WHERE Tool=? AND Number=? LIMIT 1", table), parts[0], parts[1]).Scan(&topic, &passages)
	} else {
		_ = conn.QueryRow(fmt.Sprintf("SELECT Topic, Passages FROM %s WHERE Topic LIKE ? LIMIT 1", table), "%"+number+"%").Scan(&topic, &passages)
	}
	return topic, passages
}

func FetchDataEntry(dbPath, table, path string) string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	var content string
	_ = conn.QueryRow(fmt.Sprintf("SELECT content FROM %s WHERE path=? LIMIT 1", table), path).Scan(&content)
	return rewriteLinkEvents(content)
}

func SearchDataEntries(dbPath, table, query string, limit int) []string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	if limit <= 0 {
		limit = 100
	}
	q := fmt.Sprintf("SELECT path FROM %s WHERE path LIKE ? OR content LIKE ? ORDER BY path LIMIT ?", table)
	if query == "" {
		q = fmt.Sprintf("SELECT path FROM %s ORDER BY path LIMIT ?", table)
		rows, err := conn.Query(q, limit)
		if err != nil {
			return nil
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var p string
			if err := rows.Scan(&p); err == nil {
				out = append(out, p)
			}
		}
		return out
	}
	rows, err := conn.Query(q, "%"+query+"%", "%"+query+"%", limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err == nil {
			out = append(out, p)
		}
	}
	return out
}

func FetchBookChapters(bookDBPath string) []string {
	conn, err := OpenReadOnly(bookDBPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query("SELECT Chapter FROM Reference")
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var ch string
		if err := rows.Scan(&ch); err == nil {
			out = append(out, ch)
		}
	}
	return out
}

func FetchBookContent(bookDBPath, chapter string) string {
	conn, err := OpenReadOnly(bookDBPath)
	if err != nil {
		return ""
	}
	var content string
	_ = conn.QueryRow("SELECT Content FROM Reference WHERE Chapter=? LIMIT 1", chapter).Scan(&content)
	return rewriteLinkEvents(content)
}

func FetchIndexes(indexDBPath string, b, c, v int, lang string) map[string]string {
	conn, err := OpenReadOnly(indexDBPath)
	if err != nil {
		return nil
	}
	suffix := ""
	if lang == "tc" {
		suffix = "_tc"
	} else if lang == "sc" {
		suffix = "_sc"
	}
	tables := []string{"dictionaries", "encyclopedia", "exlbp" + suffix, "exlbt" + suffix, "exlbl" + suffix}
	out := map[string]string{}
	for _, tbl := range tables {
		var info string
		if err := conn.QueryRow(fmt.Sprintf("SELECT Information FROM %s WHERE Book=? AND Chapter=? AND Verse=? LIMIT 1", tbl), b, c, v).Scan(&info); err == nil && info != "" {
			out[tbl] = rewriteLinkEvents(info)
		}
	}
	return out
}

func FetchBookAnalysis(dbPath string, b int) []string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	rows, err := conn.Query("SELECT Content FROM Introduction WHERE Book=? ORDER BY Section", b)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err == nil {
			out = append(out, c)
		}
	}
	return out
}

func FetchChapterSummary(dbPath string, b, c int) string {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return ""
	}
	var content string
	_ = conn.QueryRow("SELECT Content FROM Summary WHERE Book=? AND Chapter=? LIMIT 1", b, c).Scan(&content)
	return content
}

type PeopleRelation struct {
	PersonID          int    `json:"person_id"`
	Name              string `json:"name"`
	Sex               string `json:"sex"`
	RelatedPersonID   int    `json:"related_person_id"`
	Relationship      string `json:"relationship"`
	RelationshipOrder int    `json:"relationship_order"`
}

func FetchPeopleRelationships(dbPath, nameQuery, lang string) []PeopleRelation {
	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return nil
	}
	tbl := "PEOPLERELATIONSHIP"
	if lang == "tc" {
		tbl = "PEOPLERELATIONSHIP_TC"
	} else if lang == "sc" {
		tbl = "PEOPLERELATIONSHIP_SC"
	}
	rows, err := conn.Query(fmt.Sprintf("SELECT PersonID, Name, Sex, RelatedPersonID, Relationship, RelationshipOrder FROM %s WHERE Name LIKE ? ORDER BY RelationshipOrder LIMIT 100", tbl), "%"+nameQuery+"%")
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []PeopleRelation
	for rows.Next() {
		var r PeopleRelation
		if err := rows.Scan(&r.PersonID, &r.Name, &r.Sex, &r.RelatedPersonID, &r.Relationship, &r.RelationshipOrder); err == nil {
			out = append(out, r)
		}
	}
	return out
}

func FetchImageBlob(imagesDBPath, table, path string) ([]byte, error) {
	conn, err := OpenReadOnly(imagesDBPath)
	if err != nil {
		return nil, err
	}
	var blob []byte
	err = conn.QueryRow(fmt.Sprintf("SELECT image FROM %s WHERE path=? LIMIT 1", table), path).Scan(&blob)
	return blob, err
}
