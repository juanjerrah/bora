// Package photo confere e reduz as fotos enviadas.
package photo

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // o app manda JPEG; PNG entra por segurança
)

const (
	fullSide  = 1600
	thumbSide = 400
	// maxPixels barra a imagem pequena em bytes e enorme na memória.
	maxPixels = 16_000_000
)

// ErrInvalid é o arquivo que não é uma foto que dê para usar.
var ErrInvalid = errors.New("envie uma foto JPEG ou PNG de até 16 megapixels")

// Photo é a foto pronta para guardar.
type Photo struct {
	Width, Height int
	Full, Thumb   []byte
}

// Process lê a foto e a grava de novo em dois tamanhos. Regravar tira os dados da câmera, como o
// lugar em que a foto foi feita.
func Process(raw []byte) (Photo, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxPixels/cfg.Height {
		return Photo{}, ErrInvalid
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return Photo{}, ErrInvalid
	}
	full := shrink(opaque(src), fullSide)
	p := Photo{Width: full.Rect.Dx(), Height: full.Rect.Dy()}
	if p.Full, err = encode(full, 82); err != nil {
		return Photo{}, err
	}
	p.Thumb, err = encode(shrink(full, thumbSide), 76)
	return p, err
}

func encode(img image.Image, quality int) ([]byte, error) {
	var b bytes.Buffer
	err := jpeg.Encode(&b, img, &jpeg.Options{Quality: quality})
	return b.Bytes(), err
}

// opaque copia a imagem sobre fundo branco, com a origem em (0, 0).
func opaque(src image.Image) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(out, out.Rect, image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(out, out.Rect, src, src.Bounds().Min, draw.Over)
	return out
}

// shrink reduz até o maior lado caber em side: cada ponto novo é a média dos que ele cobre.
func shrink(src *image.RGBA, side int) *image.RGBA {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	long := max(sw, sh)
	if long <= side {
		return src
	}
	w, h := max(1, sw*side/long), max(1, sh*side/long)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		y0, y1 := y*sh/h, (y+1)*sh/h
		for x := range w {
			x0, x1 := x*sw/w, (x+1)*sw/w
			var sum [3]int
			for sy := y0; sy < y1; sy++ {
				row := src.Pix[sy*src.Stride+x0*4 : sy*src.Stride+x1*4]
				for i := 0; i < len(row); i += 4 {
					sum[0] += int(row[i])
					sum[1] += int(row[i+1])
					sum[2] += int(row[i+2])
				}
			}
			n := (y1 - y0) * (x1 - x0)
			out.SetRGBA(x, y, color.RGBA{uint8(sum[0] / n), uint8(sum[1] / n), uint8(sum[2] / n), 255})
		}
	}
	return out
}
