package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspaceTreeAndEdit(t *testing.T) {
	root := t.TempDir()
	study := filepath.Join(root, "biblemate")
	if err := os.MkdirAll(study, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(study, "2026-hope.md"), []byte("# Hope\n\nA study."), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "guide.md"), []byte("guide"), 0o644); err != nil {
		t.Fatal(err)
	}
	nodes := listWorkspaceTree(root)
	if len(nodes) == 0 || nodes[0].ID != "biblemate" {
		t.Fatalf("tree = %+v", nodes)
	}
	doc, err := readWorkspaceDoc(root, "biblemate/2026-hope.md")
	if err != nil || !strings.Contains(doc.Text, "A study.") {
		t.Fatalf("read = %+v %v", doc, err)
	}
	if err := saveWorkspaceMarkdown(root, "biblemate/2026-hope.md", "# Hope\n\nEdited."); err != nil {
		t.Fatal(err)
	}
	doc, err = readWorkspaceDoc(root, "biblemate/2026-hope.md")
	if err != nil || !strings.Contains(doc.Text, "Edited.") {
		t.Fatalf("saved = %+v %v", doc, err)
	}
	if err := saveWorkspaceMarkdown(root, "docs/guide.md", "no"); err == nil {
		t.Fatal("docs should stay read-only")
	}
	if _, err := readWorkspaceDoc(root, "../secret.md"); err == nil {
		t.Fatal("path escape should fail")
	}
}

func TestTimelineImagePath(t *testing.T) {
	got, err := timelineImagePath("/data", "patriarchs.png")
	if err != nil || !strings.HasSuffix(got, filepath.Join("books", "Timelines", "patriarchs.png")) {
		t.Fatalf("path = %s %v", got, err)
	}
	if _, err := timelineImagePath("/data", "../secret.png"); err == nil {
		t.Fatal("a path outside Timelines should fail")
	}
}
