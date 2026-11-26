package notes

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Store struct {
	mu       sync.RWMutex
	NotesDir string
	Index    map[string]bool
}

func NewStore(notesDir string) *Store {
	_ = os.MkdirAll(notesDir, 0755)
	s := &Store{
		NotesDir: notesDir,
		Index:    map[string]bool{},
	}
	s.RebuildIndex()
	return s
}

func (s *Store) noteKey(b, c, v int) string {
	return fmt.Sprintf("%d_%d_%d", b, c, v)
}

func (s *Store) notePath(b, c, v int) string {
	return filepath.Join(s.NotesDir, fmt.Sprintf("%d_%d_%d.md", b, c, v))
}

func (s *Store) RebuildIndex() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Index = map[string]bool{}
	entries, err := os.ReadDir(s.NotesDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		name := e.Name()
		if !e.IsDir() && strings.HasSuffix(name, ".md") && name != "notepad.md" {
			key := strings.TrimSuffix(name, ".md")
			if len(strings.Split(key, "_")) == 3 {
				s.Index[key] = true
			}
		}
	}
}

func (s *Store) GetChapterNotesVerses(b, c int) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	prefix := fmt.Sprintf("%d_%d_", b, c)
	var out []string
	for k := range s.Index {
		if strings.HasPrefix(k, prefix) {
			out = append(out, strings.TrimPrefix(k, prefix))
		}
	}
	return out
}

func (s *Store) HasBookNote(b int) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Index[fmt.Sprintf("%d_0_0", b)]
}

func (s *Store) GetNote(b, c, v int) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	raw, err := os.ReadFile(s.notePath(b, c, v))
	if err != nil {
		// Fallback to legacy .json note if present
		jsonPath := filepath.Join(s.NotesDir, fmt.Sprintf("%d_%d_%d.json", b, c, v))
		if jraw, jerr := os.ReadFile(jsonPath); jerr == nil {
			var obj map[string]string
			if json.Unmarshal(jraw, &obj) == nil {
				return obj["content"]
			}
		}
		return ""
	}
	return string(raw)
}

func (s *Store) SaveNote(b, c, v int, content string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := s.noteKey(b, c, v)
	p := s.notePath(b, c, v)
	if strings.TrimSpace(content) == "" {
		delete(s.Index, key)
		_ = os.Remove(p)
		return nil
	}
	s.Index[key] = true
	return os.WriteFile(p, []byte(content), 0644)
}

func (s *Store) GetNotepad() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	raw, err := os.ReadFile(filepath.Join(s.NotesDir, "notepad.md"))
	if err != nil {
		return ""
	}
	return string(raw)
}

func (s *Store) SaveNotepad(content string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return os.WriteFile(filepath.Join(s.NotesDir, "notepad.md"), []byte(content), 0644)
}

func (s *Store) ListAllNotes() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]string, 0, len(s.Index))
	for k := range s.Index {
		out = append(out, k)
	}
	return out
}
