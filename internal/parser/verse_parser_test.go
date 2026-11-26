package parser

import "testing"

func TestExtractAllReferences(t *testing.T) {
	p := NewVerseParser("eng")
	refs := p.ExtractAllReferences("John 3:16-18; Rom 5:8", false)
	if len(refs) != 2 {
		t.Fatalf("expected 2 refs, got %d", len(refs))
	}
	if refs[0].Book != 43 || refs[0].Chapter != 3 || refs[0].Verse != 16 || refs[0].EndVerse != 18 {
		t.Fatalf("unexpected first ref: %+v", refs[0])
	}
	if refs[1].Book != 45 || refs[1].Chapter != 5 || refs[1].Verse != 8 {
		t.Fatalf("unexpected second ref: %+v", refs[1])
	}

	expanded := p.ExpandRefs(refs)
	if len(expanded) != 4 {
		t.Fatalf("expected 4 expanded verses (John 3:16,17,18 + Rom 5:8), got %d", len(expanded))
	}
}

func TestAddBibleWordTooltips(t *testing.T) {
	in := `<heb id="wh1">בְּרֵאשִׁית</heb>`
	out := AddBibleWordTooltips(in, "ORB")
	if out == "" || out == in {
		t.Fatalf("expected tooltip-word injection, got %s", out)
	}

	in2 := `<grk id="w050393" class="c10398 G1510">Ἦν</grk>`
	out2 := AddBibleWordTooltips(in2, "ORB")
	if out2 != `<grk id="w050393" data-word="w050393" class="tooltip-word c10398 G1510">Ἦν</grk>` {
		t.Fatalf("expected merged class attribute, got %s", out2)
	}
}
