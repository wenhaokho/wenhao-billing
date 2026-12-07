package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/wenhaokho/wenhao-billing/backend/internal/email"
)

// widePNG is a PNG about 4.3 times as wide as it is tall, the shape of the
// wenhao.id wordmark, so the logo box takes its widest size.
func widePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 430, 100))
	for x := range 430 {
		for y := range 100 {
			img.Set(x, y, color.RGBA{0x50, 0x19, 0x21, 0xff})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// A wide logo's box takes its widest size.
func TestHeaderWideLogoTakesWidestBox(t *testing.T) {
	t.Parallel()
	w, _, ok := (&brand{logo: widePNG(t)}).box()
	if !ok {
		t.Fatal("wide logo does not decode")
	}
	eq(t, "logo box takes its widest size", w, float64(logoMaxW))
}

// The default logo is the emails' wordmark. It sits on the red band at the
// height it is given, its width kept in proportion.
func TestHeaderWordmarkIsTheEmailLogo(t *testing.T) {
	t.Parallel()
	if !bytes.Equal(DefaultLogo(), email.Logo()) {
		t.Fatal("DefaultLogo is not the email wordmark")
	}
	b := &brand{logo: DefaultLogo(), wordmark: true, wordmarkH: 14}
	w, _, ok := b.box()
	if !ok {
		t.Fatal("wordmark does not decode")
	}
	eq(t, "wordmark height", b.logoHeight(), 14.0)
	if w <= 14 || w > headLeftW {
		t.Errorf("wordmark width %.1f mm, want wider than tall and inside the %d mm column", w, headLeftW)
	}
}

// The chip's and the pill's capitals sit in the middle of their box: as much
// room above the capitals as under the baseline.
func TestChipAndPillLabelsAreCentred(t *testing.T) {
	t.Parallel()
	for _, f := range fontFiles {
		tp := style(f.family, f.style == "B", 10, cInk)
		if r := capHeight(tp) / fontHeight(tp); r < 0.6 || r > 0.8 {
			t.Errorf("%s %q: cap height %.2f of the font size, want a real cap height", f.family, f.style, r)
		}
	}
	c := chip{label: "PARTIALLY PAID", fg: cInk}
	_, ch := c.size()
	pill := pillProp()
	for name, b := range map[string]struct {
		t textProp
		h float64
	}{"chip": {c.prop(), ch}, "pill": {pill, fontHeight(pill) + 2*pillPadY}} {
		baseline := centredTop(b.t, b.h) + fontHeight(b.t)
		above, below := baseline-capHeight(b.t), b.h-baseline
		if d := above - below; d > 1e-9 || d < -1e-9 {
			t.Errorf("%s: %.3f mm above the capitals, %.3f mm under them", name, above, below)
		}
	}
}
