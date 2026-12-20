package photo

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func pngOf(t *testing.T, w, h int, c color.Color) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestProcess(t *testing.T) {
	for _, c := range []struct{ w, h, fullW, fullH, thumbW, thumbH int }{
		{3200, 2400, 1600, 1200, 400, 300},
		{600, 1200, 600, 1200, 200, 400},
		{50, 30, 50, 30, 50, 30},
		{5000, 1, 1600, 1, 400, 1},
	} {
		p, err := Process(pngOf(t, c.w, c.h, color.NRGBA{R: 200, G: 40, B: 40, A: 255}))
		if err != nil {
			t.Fatal(err)
		}
		if p.Width != c.fullW || p.Height != c.fullH {
			t.Errorf("%dx%d virou %dx%d", c.w, c.h, p.Width, p.Height)
		}
		thumb, err := jpeg.Decode(bytes.NewReader(p.Thumb))
		if err != nil {
			t.Fatal(err)
		}
		if got := thumb.Bounds().Size(); got != (image.Point{X: c.thumbW, Y: c.thumbH}) {
			t.Errorf("miniatura de %dx%d: %v", c.w, c.h, got)
		}
		if r, g, _, _ := thumb.At(0, 0).RGBA(); r>>8 < 185 || g>>8 > 60 {
			t.Errorf("a cor mudou: %d %d", r>>8, g>>8)
		}
	}
}

func TestTransparenteViraBranco(t *testing.T) {
	p, err := Process(pngOf(t, 10, 10, color.NRGBA{}))
	if err != nil {
		t.Fatal(err)
	}
	img, _ := jpeg.Decode(bytes.NewReader(p.Full))
	if r, _, _, _ := img.At(5, 5).RGBA(); r>>8 < 250 {
		t.Errorf("fundo %d", r>>8)
	}
}

func TestRecusa(t *testing.T) {
	ok := pngOf(t, 10, 10, color.White)
	huge := bytes.Clone(ok)
	copy(huge[16:24], []byte{0, 1, 0, 0, 0, 1, 0, 0}) // 65536 x 65536 no cabeçalho
	for name, raw := range map[string][]byte{"vazio": nil, "texto": []byte("<svg/>"), "cortado": ok[:40], "enorme": huge} {
		if _, err := Process(raw); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
