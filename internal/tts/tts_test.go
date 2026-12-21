package tts

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindBestPiperModel(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		"en_US-amy-medium.onnx",
		"en_US-lessac-high.onnx",
		"en_US-lessac-medium.onnx",
		"en_GB-alan-medium.onnx",
		"en_GB-cori-high.onnx",
		"en_GB-alba-medium.onnx",
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	us := FindBestPiperModel([]string{dir}, "american")
	if filepath.Base(us) != "en_US-lessac-high.onnx" {
		t.Fatalf("expected en_US-lessac-high.onnx, got %s", us)
	}

	gb := FindBestPiperModel([]string{dir}, "british")
	if filepath.Base(gb) != "en_GB-cori-high.onnx" {
		t.Fatalf("expected en_GB-cori-high.onnx, got %s", gb)
	}
}
