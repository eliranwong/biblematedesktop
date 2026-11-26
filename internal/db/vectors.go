package db

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

type VectorHit struct {
	Book    int     `json:"b"`
	Chapter int     `json:"c"`
	Verse   int     `json:"v"`
	Text    string  `json:"text"`
	Score   float64 `json:"score"`
}

type TopicVectorHit struct {
	Path  string  `json:"path"`
	Entry string  `json:"entry"`
	Score float64 `json:"score"`
}

func cosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := range a {
		fa := float64(a[i])
		fb := float64(b[i])
		dot += fa * fb
		normA += fa * fa
		normB += fb * fb
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func SearchBibleVectors(dbPath string, queryVec []float32, topK int, bookFilter []int) []VectorHit {
	conn, err := OpenReadOnly(dbPath)
	if err != nil || len(queryVec) == 0 {
		return nil
	}
	q := "SELECT book, chapter, verse, text, vector FROM vectors"
	if len(bookFilter) > 0 {
		strs := make([]string, len(bookFilter))
		for i, b := range bookFilter {
			strs[i] = fmt.Sprintf("%d", b)
		}
		q += " WHERE book IN (" + strings.Join(strs, ",") + ")"
	}
	rows, err := conn.Query(q)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var hits []VectorHit
	for rows.Next() {
		var b, c, v int
		var txt, vecJSON string
		if err := rows.Scan(&b, &c, &v, &txt, &vecJSON); err != nil {
			continue
		}
		var vec []float32
		if err := json.Unmarshal([]byte(vecJSON), &vec); err != nil {
			continue
		}
		score := cosineSimilarity(queryVec, vec)
		hits = append(hits, VectorHit{Book: b, Chapter: c, Verse: v, Text: txt, Score: score})
	}
	sort.Slice(hits, func(i, j int) bool {
		return hits[i].Score > hits[j].Score
	})
	if topK > 0 && len(hits) > topK {
		hits = hits[:topK]
	}
	return hits
}

func SearchEntryVectors(dbPath, table string, queryVec []float32, topK int, hasPathCol bool) []TopicVectorHit {
	conn, err := OpenReadOnly(dbPath)
	if err != nil || len(queryVec) == 0 {
		return nil
	}
	q := fmt.Sprintf("SELECT entry, entry_vector FROM %s", table)
	if hasPathCol {
		q = fmt.Sprintf("SELECT path, entry, entry_vector FROM %s", table)
	}
	rows, err := conn.Query(q)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var hits []TopicVectorHit
	for rows.Next() {
		var path, entry, vecJSON string
		if hasPathCol {
			if err := rows.Scan(&path, &entry, &vecJSON); err != nil {
				continue
			}
		} else {
			if err := rows.Scan(&entry, &vecJSON); err != nil {
				continue
			}
		}
		var vec []float32
		if err := json.Unmarshal([]byte(vecJSON), &vec); err != nil {
			continue
		}
		score := cosineSimilarity(queryVec, vec)
		hits = append(hits, TopicVectorHit{Path: path, Entry: entry, Score: score})
	}
	sort.Slice(hits, func(i, j int) bool {
		return hits[i].Score > hits[j].Score
	})
	if topK > 0 && len(hits) > topK {
		hits = hits[:topK]
	}
	return hits
}
