package main

import (
	"net/url"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func splitPlaylist(raw string) []string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	var out []string
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, filepath.Base(line))
	}
	return out
}

var podcastFileRe = regexp.MustCompile(`^.*?_([0-9]+)[_-](.*)\.[^.]+$`)

func parsePodcastFile(name string) (verse int, title string) {
	base := filepath.Base(name)
	m := podcastFileRe.FindStringSubmatch(base)
	if m == nil {
		title = strings.TrimSuffix(base, filepath.Ext(base))
		title = strings.ReplaceAll(title, "_s_", "'s ")
		title = strings.ReplaceAll(title, "_", " ")
		title = strings.TrimSpace(title)
		if strings.Contains(strings.ToLower(title), "overview") {
			return 0, title
		}
		// Obadiah, Philemon, 2 John, 3 John, and Jude store the one chapter
		// without a chapter number. A leading book number, as in 57_Philemon, is the book.
		if i := strings.IndexByte(title, ' '); i > 0 {
			if n, err := strconv.Atoi(title[:i]); err == nil && n > 0 {
				title = strings.TrimSpace(title[i+1:])
			}
		}
		return 1, title
	}
	num := m[1]
	if len(num) > 1 && num[0] == '0' {
		verse, _ = strconv.Atoi(num[1:])
	} else {
		verse, _ = strconv.Atoi(num)
	}
	body := strings.ReplaceAll(m[2], "_s_", "'s ")
	body = strings.ReplaceAll(body, "_", " ")
	return verse, strings.TrimSpace(body)
}

func podcastFolderForBook(folders map[string]string, b int) (folder, dir string) {
	want := ""
	if b < 100 {
		want = sprintf2(b)
	}
	if want != "" {
		for k, v := range folders {
			if strings.HasPrefix(k, want) {
				return k, v
			}
		}
	}
	for k, v := range folders {
		i := strings.IndexByte(k, '_')
		if i <= 0 {
			continue
		}
		n, err := strconv.Atoi(k[:i])
		if err == nil && n == b {
			return k, v
		}
	}
	return "", ""
}

func sprintf2(b int) string {
	if b < 10 {
		return "0" + strconv.Itoa(b) + "_"
	}
	return strconv.Itoa(b) + "_"
}

type audioName struct {
	verse int
	seq   int
	word  bool
}

var (
	wordAudioRe  = regexp.MustCompile(`(?i)^.+_(\d+)_(\d+)_(\d+)_(\d+)\.(mp3|m4a|wav)$`)
	verseAudioRe = regexp.MustCompile(`(?i)^.+_(\d+)_(\d+)_(\d+)\.(mp3|m4a|wav)$`)
)

func parseAudioFileName(name string) (audioName, bool) {
	base := filepath.Base(name)
	if m := wordAudioRe.FindStringSubmatch(base); m != nil {
		v, _ := strconv.Atoi(m[3])
		seq, _ := strconv.Atoi(m[4])
		return audioName{verse: v, seq: seq, word: true}, true
	}
	if m := verseAudioRe.FindStringSubmatch(base); m != nil {
		v, _ := strconv.Atoi(m[3])
		return audioName{verse: v, seq: 0, word: false}, true
	}
	return audioName{}, false
}

type audioClipGroup struct {
	Verse int
	Files []string
}

// chapterAudioSelection keeps one entry per verse. Verse recordings stay one file each.
// Word clips, used by BHS5 and OGNT, are grouped under their verse. Lexeme pronunciations
// (lex_…) are left out of the chapter reading.
func chapterAudioSelection(names []string) []audioClipGroup {
	type item struct {
		name string
		meta audioName
	}
	var exact, words []item
	for _, name := range names {
		base := filepath.Base(name)
		if strings.HasPrefix(strings.ToLower(base), "lex_") {
			continue
		}
		meta, ok := parseAudioFileName(base)
		if !ok || meta.verse <= 0 {
			continue
		}
		if meta.word {
			words = append(words, item{base, meta})
		} else {
			exact = append(exact, item{base, meta})
		}
	}
	chosen := exact
	grouped := len(exact) == 0
	if grouped {
		chosen = words
	}
	sort.Slice(chosen, func(i, j int) bool {
		if chosen[i].meta.verse != chosen[j].meta.verse {
			return chosen[i].meta.verse < chosen[j].meta.verse
		}
		return chosen[i].meta.seq < chosen[j].meta.seq
	})
	var out []audioClipGroup
	for _, it := range chosen {
		if grouped && len(out) > 0 && out[len(out)-1].Verse == it.meta.verse {
			out[len(out)-1].Files = append(out[len(out)-1].Files, it.name)
			continue
		}
		out = append(out, audioClipGroup{Verse: it.meta.verse, Files: []string{it.name}})
	}
	return out
}

func mediaURL(base string, parts ...string) string {
	var b strings.Builder
	b.WriteString(strings.TrimRight(base, "/"))
	for _, p := range parts {
		b.WriteByte('/')
		b.WriteString(url.PathEscape(p))
	}
	return b.String()
}
