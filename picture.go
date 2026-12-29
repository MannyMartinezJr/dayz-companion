package main

// fromScreen copies a captured frame, shrinking very large ones to 1440 rows
// or fewer, and reports an empty one.
func fromScreen(w, h int, pix []byte) (*picture, error) {
	lit := false
	for i := 0; i < len(pix) && !lit; i += 4 * 97 {
		lit = int(pix[i])+int(pix[i+1])+int(pix[i+2]) > 12
	}
	if !lit {
		return nil, errBlack
	}
	if h <= 1440 {
		return &picture{w, h, append([]byte(nil), pix[:4*w*h]...)}, nil
	}
	nh := 1440
	nw := w * nh / h
	out := make([]byte, 4*nw*nh)
	for y := range nh {
		y0, y1 := y*h/nh, (y+1)*h/nh
		for x := range nw {
			x0, x1 := x*w/nw, (x+1)*w/nw
			var s [3]int
			for j := y0; j < y1; j++ {
				for i := x0; i < x1; i++ {
					for c := range s {
						s[c] += int(pix[4*(j*w+i)+c])
					}
				}
			}
			for c := range s {
				out[4*(y*nw+x)+c] = byte(s[c] / ((y1 - y0) * (x1 - x0)))
			}
		}
	}
	return &picture{nw, nh, out}, nil
}
