package main

import (
	"bytes"
	"context"
	_ "embed"
	"image"
	"image/png"
	"strings"

	tess "github.com/danlock/gogosseract"
)

//go:embed ocr/rus.traineddata
var rusData []byte

type reader struct{ t *tess.Tesseract }

func newReader() (*reader, error) {
	t, err := tess.New(context.Background(), tess.Config{Language: "rus", TrainingData: bytes.NewReader(rusData),
		Variables: map[string]string{"tessedit_pageseg_mode": "6"}})
	if err != nil {
		return nil, err
	}
	return &reader{t}, nil
}

// lines reads the text of one straightened panel.
func (r *reader) lines(g gray) ([]string, error) {
	const pad = 14
	im := image.NewGray(image.Rect(0, 0, g.w+2*pad, g.h+2*pad))
	for i := range im.Pix {
		im.Pix[i] = 255
	}
	for y := range g.h {
		for x := range g.w {
			im.Pix[(y+pad)*im.Stride+x+pad] = byte(g.v[y*g.w+x])
		}
	}
	var b bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.NoCompression}).Encode(&b, im); err != nil {
		return nil, err
	}
	ctx := context.Background()
	if err := r.t.LoadImage(ctx, bytes.NewReader(b.Bytes()), tess.LoadImageOptions{}); err != nil {
		return nil, err
	}
	s, err := r.t.GetText(ctx, nil)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out, nil
}
