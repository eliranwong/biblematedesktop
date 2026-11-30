package update

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestArchiveFor(t *testing.T) {
	cases := map[string]string{
		"darwin":  "build/bin/macOS/BibleMateAI.zip",
		"windows": "build/bin/Windows/BibleMateAI.exe.zip",
		"linux":   "build/bin/Linux/BibleMateAI.zip",
	}
	for goos, want := range cases {
		got, ok := ArchiveFor(goos)
		if !ok || got != want {
			t.Fatalf("%s -> %s ok=%v", goos, got, ok)
		}
	}
	if _, ok := ArchiveFor("freebsd"); ok {
		t.Fatal("freebsd should have no archive")
	}
}

func TestCompare(t *testing.T) {
	if Compare("", "abc") != "recorded" || Compare("abc", "abc") != "current" || Compare("old", "new") != "available" || Compare("old", "") != "offline" {
		t.Fatal(Compare("", "abc"), Compare("abc", "abc"), Compare("old", "new"), Compare("old", ""))
	}
}

func TestUnzipRejectsEscape(t *testing.T) {
	buf := &bytes.Buffer{}
	w := zip.NewWriter(buf)
	h := &zip.FileHeader{Name: "../evil.txt", Method: zip.Store}
	wr, err := w.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wr.Write([]byte("nope")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(t.TempDir(), "bad.zip")
	if err := os.WriteFile(zipPath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "out")
	if err := os.Mkdir(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := unzip(zipPath, dest); err == nil {
		t.Fatal("expected the path to be refused")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dest), "evil.txt")); err == nil {
		t.Fatal("escaped file was written")
	}
}

func TestUnzipKeepsAppExecutable(t *testing.T) {
	buf := &bytes.Buffer{}
	w := zip.NewWriter(buf)
	h := &zip.FileHeader{Name: "BibleMateAI.app/Contents/MacOS/BibleMateAI", Method: zip.Store}
	h.SetMode(0o755)
	wr, err := w.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wr.Write([]byte("bin")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "app.zip")
	if err := os.WriteFile(zipPath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	staged, err := stage(zipPath, "app")
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(staged, "Contents", "MacOS", "BibleMateAI"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("mode %v", info.Mode().Perm())
	}
}
