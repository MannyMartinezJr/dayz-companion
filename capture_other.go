//go:build !windows

package main

import (
	"image/jpeg"
	"os"
)

func quietThread() {}

// Development only: the "game" is the picture named by FRAME_FILE.
func grabGame() (*picture, error) {
	b, err := os.ReadFile(os.Getenv("FRAME_FILE"))
	if err != nil {
		return nil, errNoGame
	}
	f, err := os.Open(string(b))
	if err != nil {
		return nil, errBackground
	}
	defer f.Close()
	im, err := jpeg.Decode(f)
	if err != nil {
		return nil, err
	}
	w, h := im.Bounds().Dx(), im.Bounds().Dy()
	p := make([]byte, 4*w*h)
	for y := range h {
		for x := range w {
			r, g, b, _ := im.At(x, y).RGBA()
			i := 4 * (y*w + x)
			p[i], p[i+1], p[i+2] = byte(b>>8), byte(g>>8), byte(r>>8)
		}
	}
	return fromScreen(w, h, p)
}
