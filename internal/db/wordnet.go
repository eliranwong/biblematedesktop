package db

import (
	"encoding/json"
	"os"
	"strings"
	"unicode"
)

type WordNetSense struct {
	Definition string   `json:"definition"`
	Examples   []string `json:"examples,omitempty"`
	Synonyms   []string `json:"synonyms,omitempty"`
}

type WordNetEntry struct {
	Lemma  string         `json:"lemma"`
	POS    string         `json:"pos"`
	Pron   string         `json:"pron,omitempty"`
	Senses []WordNetSense `json:"senses"`
}

type WordNetLookupResult struct {
	Query   string         `json:"query"`
	Cleaned string         `json:"cleaned"`
	Entries []WordNetEntry `json:"entries"`
	Missing bool           `json:"missing,omitempty"`
}

var archaicEnglishMap = map[string][]string{
	"art":      {"be"},
	"begat":    {"beget"},
	"brake":    {"break"},
	"brethren": {"brother"},
	"canst":    {"can"},
	"clave":    {"cleave"},
	"couldst":  {"can"},
	"didst":    {"do"},
	"doeth":    {"do"},
	"dost":     {"do"},
	"doth":     {"do"},
	"drave":    {"drive"},
	"gat":      {"get"},
	"hadst":    {"have"},
	"hast":     {"have"},
	"hath":     {"have"},
	"hither":   {"here"},
	"kine":     {"cow"},
	"mayst":    {"may"},
	"mightest": {"may"},
	"nay":      {"no"},
	"saith":    {"say"},
	"shalt":    {"shall"},
	"shew":     {"show"},
	"shewed":   {"show"},
	"sheweth":  {"show"},
	"shouldst": {"shall"},
	"slew":     {"slay"},
	"smote":    {"smite"},
	"spake":    {"speak"},
	"strove":   {"strive"},
	"sware":    {"swear"},
	"tare":     {"tear"},
	"thee":     {"you"},
	"thine":    {"yours", "your"},
	"thither":  {"there"},
	"thou":     {"you"},
	"thy":      {"your"},
	"trode":    {"tread"},
	"unto":     {"to"},
	"verily":   {"truly"},
	"wast":     {"be"},
	"wert":     {"be"},
	"whence":   {"where"},
	"wherefore": {"why"},
	"whither":  {"where"},
	"wilt":     {"will"},
	"wist":     {"know"},
	"wot":      {"know"},
	"wouldst":  {"will"},
	"ye":       {"you"},
	"yea":      {"yes"},
}

type morphRule struct {
	suffix string
	add    string
	pos    string
}

var morphyRules = []morphRule{
	// Noun rules
	{"ses", "s", "n"},
	{"xes", "x", "n"},
	{"zes", "z", "n"},
	{"ches", "ch", "n"},
	{"shes", "sh", "n"},
	{"men", "man", "n"},
	{"ies", "y", "n"},
	{"ves", "f", "n"},
	{"ves", "fe", "n"},
	{"es", "", "n"},
	{"s", "", "n"},
	// Verb rules
	{"ies", "y", "v"},
	{"es", "e", "v"},
	{"es", "", "v"},
	{"s", "", "v"},
	{"ied", "y", "v"},
	{"ed", "e", "v"},
	{"ed", "", "v"},
	{"ing", "e", "v"},
	{"ing", "", "v"},
	// Adjective rules
	{"ier", "y", "a"},
	{"iest", "y", "a"},
	{"er", "e", "a"},
	{"er", "", "a"},
	{"est", "e", "a"},
	{"est", "", "a"},
}

func cleanEnglishQuery(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, "\u2019", "'")
	s = strings.ReplaceAll(s, "\u2018", "'")
	s = strings.ReplaceAll(s, "\u201C", "\"")
	s = strings.ReplaceAll(s, "\u201D", "\"")
	s = strings.TrimFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}

type lemmaCandidate struct {
	lemma string
	pos   string // optional POS filter; empty means any POS
}

func appendArchaicCandidates(word string, add func(string, string)) {
	if mapped, ok := archaicEnglishMap[word]; ok {
		for _, m := range mapped {
			add(m, "")
		}
	}
	if len(word) > 4 && strings.HasSuffix(word, "edst") {
		base := strings.TrimSuffix(word, "edst")
		add(base, "v")
		add(base+"e", "v")
	}
	if len(word) > 4 && strings.HasSuffix(word, "ieth") {
		add(strings.TrimSuffix(word, "ieth")+"y", "v")
	}
	if len(word) > 4 && strings.HasSuffix(word, "eth") {
		base := strings.TrimSuffix(word, "eth")
		add(base, "v")
		add(base+"e", "v")
		if len(base) >= 2 && base[len(base)-1] == base[len(base)-2] {
			add(base[:len(base)-1], "v")
		}
	}
	if len(word) > 4 && strings.HasSuffix(word, "iest") {
		add(strings.TrimSuffix(word, "iest")+"y", "v")
		add(strings.TrimSuffix(word, "iest")+"y", "a")
	}
	if len(word) > 4 && strings.HasSuffix(word, "est") {
		base := strings.TrimSuffix(word, "est")
		add(base, "v")
		add(base+"e", "v")
		if len(base) >= 2 && base[len(base)-1] == base[len(base)-2] {
			add(base[:len(base)-1], "v")
		}
	}
}

func appendMorphyCandidates(word string, add func(string, string)) {
	for _, r := range morphyRules {
		if len(word) > len(r.suffix)+1 && strings.HasSuffix(word, r.suffix) {
			stem := word[:len(word)-len(r.suffix)]
			cand := stem + r.add
			if len(cand) >= 2 {
				add(cand, r.pos)
			}
			// Handle doubled final consonant (running -> run, stopped -> stop, bigger -> big)
			if r.add == "" && len(stem) >= 3 && stem[len(stem)-1] == stem[len(stem)-2] {
				add(stem[:len(stem)-1], r.pos)
			}
		}
	}
}

// LookupEnglishWord looks up an English word or short phrase in wordnet.sqlite,
// resolving irregular, regular, possessive, and archaic KJV inflected forms.
func LookupEnglishWord(dbPath, rawQuery string) (WordNetLookupResult, error) {
	cleaned := cleanEnglishQuery(rawQuery)
	res := WordNetLookupResult{
		Query:   strings.TrimSpace(rawQuery),
		Cleaned: cleaned,
		Entries: []WordNetEntry{},
	}
	if dbPath == "" {
		res.Missing = true
		return res, nil
	}
	if _, err := os.Stat(dbPath); err != nil {
		res.Missing = true
		return res, nil
	}
	if cleaned == "" {
		return res, nil
	}

	conn, err := OpenReadOnly(dbPath)
	if err != nil {
		return res, err
	}

	seenCand := map[string]bool{}
	var candidates []lemmaCandidate
	addCand := func(lemma, pos string) {
		lemma = strings.ToLower(strings.TrimSpace(lemma))
		if lemma == "" {
			return
		}
		key := lemma + "|" + pos
		if seenCand[key] {
			return
		}
		seenCand[key] = true
		candidates = append(candidates, lemmaCandidate{lemma: lemma, pos: pos})
	}

	addForTerm := func(term string) {
		low := strings.ToLower(strings.TrimSpace(term))
		if low == "" {
			return
		}
		addCand(low, "")
		if strings.HasSuffix(low, "'s") && len(low) > 2 {
			base := strings.TrimSuffix(low, "'s")
			addCand(base, "")
			low = base
		} else if strings.HasSuffix(low, "s'") && len(low) > 2 {
			base := strings.TrimSuffix(low, "'")
			addCand(base, "")
			low = base
		}

		// Irregular morphology exceptions from WordNet
		if rows, qErr := conn.Query(`SELECT lemma, pos FROM morph_exc WHERE inflected = ?`, low); qErr == nil {
			for rows.Next() {
				var lem, pos string
				if rows.Scan(&lem, &pos) == nil {
					addCand(lem, pos)
				}
			}
			rows.Close()
		}

		// Archaic / KJV English forms
		appendArchaicCandidates(low, addCand)

		// Standard WordNet Morphy suffix rules
		appendMorphyCandidates(low, addCand)
	}

	addForTerm(cleaned)

	// Query candidates in priority order
	seenEntry := map[string]bool{}
	fetchEntries := func(cands []lemmaCandidate) {
		for _, c := range cands {
			var q string
			var args []any
			if c.pos != "" {
				q = `SELECT id, lemma, pos, pron FROM entries WHERE lemma_lower = ? AND pos = ? ORDER BY id LIMIT 4`
				args = []any{c.lemma, c.pos}
			} else {
				q = `SELECT id, lemma, pos, pron FROM entries WHERE lemma_lower = ? ORDER BY CASE pos WHEN 'n' THEN 1 WHEN 'v' THEN 2 WHEN 'a' THEN 3 WHEN 'r' THEN 4 ELSE 5 END, id LIMIT 8`
				args = []any{c.lemma}
			}
			rows, qErr := conn.Query(q, args...)
			if qErr != nil {
				continue
			}
			type entryRow struct {
				id    int64
				lemma string
				pos   string
				pron  string
			}
			var found []entryRow
			for rows.Next() {
				var er entryRow
				if rows.Scan(&er.id, &er.lemma, &er.pos, &er.pron) == nil {
					found = append(found, er)
				}
			}
			rows.Close()

			for _, er := range found {
				ekey := strings.ToLower(er.lemma) + "|" + er.pos
				if seenEntry[ekey] {
					continue
				}
				seenEntry[ekey] = true

				sRows, sErr := conn.Query(`
					SELECT sy.definition, sy.examples, sy.synonyms
					FROM senses se
					JOIN synsets sy ON sy.id = se.synset_id
					WHERE se.entry_id = ?
					ORDER BY se.sense_order
					LIMIT 6
				`, er.id)
				if sErr != nil {
					continue
				}
				var senses []WordNetSense
				for sRows.Next() {
					var def, exJSON, synJSON string
					if sRows.Scan(&def, &exJSON, &synJSON) != nil {
						continue
					}
					var exs []string
					if exJSON != "" {
						_ = json.Unmarshal([]byte(exJSON), &exs)
					}
					var rawSyns, syns []string
					if synJSON != "" {
						_ = json.Unmarshal([]byte(synJSON), &rawSyns)
						for _, syn := range rawSyns {
							if strings.EqualFold(syn, er.lemma) {
								continue
							}
							syns = append(syns, syn)
							if len(syns) >= 6 {
								break
							}
						}
					}
					senses = append(senses, WordNetSense{
						Definition: def,
						Examples:   exs,
						Synonyms:   syns,
					})
				}
				sRows.Close()
				if len(senses) > 0 {
					res.Entries = append(res.Entries, WordNetEntry{
						Lemma:  er.lemma,
						POS:    er.pos,
						Pron:   er.pron,
						Senses: senses,
					})
				}
			}
		}
	}

	fetchEntries(candidates)

	// If a multi-word selection found nothing as a phrase, fall back to the first word.
	if len(res.Entries) == 0 && strings.Contains(cleaned, " ") {
		parts := strings.Fields(cleaned)
		if len(parts) > 0 {
			first := cleanEnglishQuery(parts[0])
			if first != "" && !strings.EqualFold(first, cleaned) {
				candidates = nil
				seenCand = map[string]bool{}
				addForTerm(first)
				fetchEntries(candidates)
				if len(res.Entries) > 0 {
					res.Cleaned = first
				}
			}
		}
	}

	return res, nil
}
