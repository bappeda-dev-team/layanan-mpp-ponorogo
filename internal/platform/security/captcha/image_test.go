package captcha

import (
	"bytes"
	"image/png"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	for _, ch := range []byte(Alphabet) {
		if _, ok := glyphs[ch]; !ok {
			t.Fatalf("missing glyph %c", ch)
		}
	}
	for i := 0; i < 4; i++ {
		answer, data, err := Generate()
		if err != nil {
			t.Fatal(err)
		}
		if len(answer) != 4 || strings.Trim(answer, Alphabet) != "" {
			t.Fatal("invalid answer")
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil || img.Bounds().Dx() != 180 || img.Bounds().Dy() != 60 {
			t.Fatal("invalid PNG", err)
		}
	}
}
