package db

import (
	"os"
	"strings"
	"testing"
)

func TestJerusalemLocationPoint(t *testing.T) {
	home, _ := os.UserHomeDir()
	path := home + "/biblemate/data/data/exlb3.data"
	if _, err := os.Stat(path); err != nil {
		t.Skip("location database not installed")
	}
	name, lat, lng := FetchLocationPoint(path, "exlbli", "BL636")
	if name != "Jerusalem" || lat < 31 || lat > 32 || lng < 35 || lng > 36 {
		t.Fatalf("Jerusalem = %s %.4f %.4f", name, lat, lng)
	}
	pins := FetchLocationPoints(path, "exlbli", []string{"BL636", "nope", "BL636"})
	if len(pins) != 1 || pins[0].Name != "Jerusalem" {
		t.Fatalf("pins = %+v", pins)
	}
	if _, lat, lng := FetchLocationPoint(path, "exlbl", "BL636"); lat != 0 || lng != 0 {
		t.Fatal("article table was accepted as a coordinate table")
	}
	raw := `<ref onclick="openHtmlImage('exlbl/BL636.png')"><img src="photos.png" alt="Small Map"></ref><p>Jerusalem</p>`
	clean := StripLocationChrome(raw)
	if strings.Contains(clean, "openHtmlImage") || strings.Contains(clean, "photos.png") || !strings.Contains(clean, "Jerusalem") {
		t.Fatalf("cleaned = %s", clean)
	}
}
