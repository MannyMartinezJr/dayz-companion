package main

import (
	"math"
	"slices"
)

// Finding signs in a picture of the game: flat, light or blue shapes with
// straight top and bottom edges are cut out and straightened for reading.

type picture struct {
	w, h int
	pix  []byte // blue, green, red, unused
}

type panel struct {
	kind string // white, plate (dark or shaded boards) or blue
	q    [4][2]float64
}

func maskOf(p *picture, f func(i int, lo, hi, sum int) bool) []bool {
	m := make([]bool, p.w*p.h)
	for i := range m {
		b, g, r := int(p.pix[4*i]), int(p.pix[4*i+1]), int(p.pix[4*i+2])
		m[i] = f(i, min(r, g, b), max(r, g, b), r+g+b)
	}
	return m
}

// grow spreads v one pixel in every direction.
func grow(m, t []bool, w, h int, v bool) {
	for y := range h {
		r, o := m[y*w:(y+1)*w], t[y*w:(y+1)*w]
		for x := range r {
			if r[x] == v || x > 0 && r[x-1] == v || x+1 < w && r[x+1] == v {
				o[x] = v
			} else {
				o[x] = !v
			}
		}
	}
	for y := range h {
		o, a := m[y*w:(y+1)*w], t[y*w:(y+1)*w]
		u, d := a, a
		if y > 0 {
			u = t[(y-1)*w : y*w]
		}
		if y+1 < h {
			d = t[(y+1)*w : (y+2)*w]
		}
		for x := range o {
			if a[x] == v || u[x] == v || d[x] == v {
				o[x] = v
			} else {
				o[x] = !v
			}
		}
	}
}

// boxMean is the average over an n by n window, clipped at the edges.
func boxMean(v []float32, w, h, n int) []float32 {
	r := n / 2
	t, o := make([]float32, w*h), make([]float32, w*h)
	for y := range h {
		s, c := 0.0, 0
		for x := -r; x < w; x++ {
			if x+r < w {
				s += float64(v[y*w+x+r])
				c++
			}
			if x-r-1 >= 0 {
				s -= float64(v[y*w+x-r-1])
				c--
			}
			if x >= 0 {
				t[y*w+x] = float32(s / float64(c))
			}
		}
	}
	s, c := make([]float64, w), 0
	for y := -r; y < h; y++ {
		if y+r < h {
			for x, e := range t[(y+r)*w : (y+r+1)*w] {
				s[x] += float64(e)
			}
			c++
		}
		if y-r-1 >= 0 {
			for x, e := range t[(y-r-1)*w : (y-r)*w] {
				s[x] -= float64(e)
			}
			c--
		}
		if y >= 0 {
			for x := range s {
				o[y*w+x] = float32(s[x] / float64(c))
			}
		}
	}
	return o
}

type run struct{ y, a, b int } // pixels a to b-1 of row y

// shapes groups touching pixels.
func shapes(m []bool, w, h int) [][]run {
	var runs []run
	var up []int
	root := func(i int) int {
		for up[i] != i {
			up[i] = up[up[i]]
			i = up[i]
		}
		return i
	}
	ps, pe := 0, 0
	for y := range h {
		s := len(runs)
		j := ps
		for x := 0; x < w; x++ {
			if !m[y*w+x] {
				continue
			}
			a := x
			for x < w && m[y*w+x] {
				x++
			}
			n := len(runs)
			runs, up = append(runs, run{y, a, x}), append(up, n)
			for j < pe && runs[j].b <= a {
				j++
			}
			for k := j; k < pe && runs[k].a < x; k++ {
				if r, q := root(k), root(n); r != q {
					up[max(r, q)] = min(r, q)
				}
			}
		}
		ps, pe = s, len(runs)
	}
	at := map[int]int{}
	var out [][]run
	for i, r := range runs {
		k := root(i)
		n, ok := at[k]
		if !ok {
			n = len(out)
			at[k] = n
			out = append(out, nil)
		}
		out[n] = append(out[n], r)
	}
	return out
}

func median(v []float64) float64 {
	s := slices.Sorted(slices.Values(v))
	if n := len(s); n%2 == 0 {
		return (s[n/2-1] + s[n/2]) / 2
	}
	return s[len(s)/2]
}

// fitEdge fits a straight line through an edge, ignoring outliers, and says
// what share of the edge lies on it.
func fitEdge(x, y []float64, tol float64) (a, b, good float64) {
	xs, ys := x, y
	e := make([]float64, len(x))
	for range 5 {
		var sx, sy, sxx, sxy float64
		n := float64(len(xs))
		for i := range xs {
			sx, sy, sxx, sxy = sx+xs[i], sy+ys[i], sxx+xs[i]*xs[i], sxy+xs[i]*ys[i]
		}
		d := n*sxx - sx*sx
		if d == 0 {
			return 0, 0, 0
		}
		a = (n*sxy - sx*sy) / d
		b = (sy - a*sx) / n
		for i := range x {
			e[i] = math.Abs(a*x[i] + b - y[i])
		}
		lim := max(1.5, median(e)*2)
		xs, ys = nil, nil
		for i := range x {
			if e[i] <= lim {
				xs, ys = append(xs, x[i]), append(ys, y[i])
			}
		}
	}
	c := 0
	for _, v := range e {
		if v < tol {
			c++
		}
	}
	return a, b, float64(c) / float64(len(e))
}

// brighten lifts a dim picture, so signs at dusk look like signs by day.
func brighten(p *picture) *picture {
	var hist [256]int
	n := p.w * p.h * 5 / 6 // leaves out the status icons at the bottom
	for i := range n {
		hist[(int(p.pix[4*i])+int(p.pix[4*i+1])+int(p.pix[4*i+2]))/3]++
	}
	top, c := 255, 0
	for ; top > 1; top-- {
		if c += hist[top]; c > n/200 {
			break
		}
	}
	if top >= 170 {
		return p
	}
	k := min(230/float64(top), 5)
	var to [256]byte
	for i := range to {
		to[i] = byte(min(float64(i)*k, 255))
	}
	o := &picture{p.w, p.h, make([]byte, len(p.pix))}
	for i, v := range p.pix {
		o.pix[i] = to[v]
	}
	return o
}

func findPanels(p *picture) []panel {
	w, h := p.w, p.h
	var out []panel
	tmp := make([]bool, w*h)
	try := func(kind string, m []bool) {
		grow(m, tmp, w, h, true)
		grow(m, tmp, w, h, false)
		grow(m, tmp, w, h, false)
		grow(m, tmp, w, h, true)
		for _, s := range shapes(m, w, h) {
			if q, ok := asPanel(s, h); ok && !slices.ContainsFunc(out, func(o panel) bool {
				d := 0.0
				for i := range q {
					d = max(d, math.Abs(q[i][0]-o.q[i][0]), math.Abs(q[i][1]-o.q[i][1]))
				}
				return o.kind == kind && d < 4
			}) {
				out = append(out, panel{kind, q})
			}
		}
	}
	try("white", maskOf(p, func(_, lo, hi, _ int) bool { return lo > 150 && hi-lo < 70 }))
	try("white", maskOf(p, func(_, lo, hi, _ int) bool { return lo > 185 && hi-lo < 60 }))
	try("blue", maskOf(p, func(i, _, _, _ int) bool {
		b, g, r := int(p.pix[4*i]), int(p.pix[4*i+1]), int(p.pix[4*i+2])
		return b > r+28 && b > g+8 && b > 85
	}))
	try("blue", maskOf(p, func(i, _, _, _ int) bool { // tells a sign from the sky behind it
		b, g, r := int(p.pix[4*i]), int(p.pix[4*i+1]), int(p.pix[4*i+2])
		return b > r+28 && b-g > g-r+8 && b > 70
	}))
	try("blue", maskOf(p, func(i, _, _, _ int) bool { // a sign at night or in dull light
		b, g, r := int(p.pix[4*i]), int(p.pix[4*i+1]), int(p.pix[4*i+2])
		return b > r+18 && b > g+12 && b < 110
	}))
	l := make([]float32, w*h)
	for i := range l {
		l[i] = float32(int(p.pix[4*i])+int(p.pix[4*i+1])+int(p.pix[4*i+2])) / 3
	}
	for _, n := range []int{61, 121} {
		mean := boxMean(l, w, h, n)
		for _, d := range []float32{4, 12} {
			try("plate", maskOf(p, func(i, lo, hi, _ int) bool { return l[i] > mean[i]+d && hi-lo < 60 }))
		}
	}
	for _, t := range []int{48, 62, 78, 95, 115} {
		try("plate", maskOf(p, func(_, lo, hi, sum int) bool { return sum > 3*t && hi-lo < 60 }))
	}
	return out
}

func asPanel(s []run, height int) (q [4][2]float64, ok bool) {
	x0, x1, y0, y1, area := s[0].a, s[0].b, s[0].y, s[len(s)-1].y+1, 0
	for _, r := range s {
		x0, x1, area = min(x0, r.a), max(x1, r.b), area+r.b-r.a
	}
	w, h := x1-x0, y1-y0
	ratio := float64(w) / float64(h)
	if w <= 55 || w >= 900 || h <= 14 || h >= 450 || ratio <= 1.3 || ratio >= 8 || float64(y1) >= float64(height)*.83 {
		return
	}
	top, bot := make([]int, w), make([]int, w)
	for i := range top {
		top[i] = -1
	}
	for _, r := range s {
		for x := r.a - x0; x < r.b-x0; x++ {
			if top[x] < 0 {
				top[x] = r.y
			}
			bot[x] = r.y
		}
	}
	var xs, ts, bs []float64
	a, b := int(float64(w)*.06), int(float64(w)*.86)
	for x := a; x < b; x++ {
		if top[x] >= 0 {
			xs, ts, bs = append(xs, float64(x)), append(ts, float64(top[x])), append(bs, float64(bot[x]))
		}
	}
	if float64(len(xs)) < .9*float64(b-a) {
		return
	}
	tol := max(2, float64(h)*.05)
	a1, b1, g1 := fitEdge(xs, ts, tol)
	a2, b2, g2 := fitEdge(xs, bs, tol)
	if min(g1, g2) < .55 || max(math.Abs(a1), math.Abs(a2)) > .4 || math.Abs(a1-a2) > .3 {
		return
	}
	fw := float64(w)
	mid := (a2-a1)*fw/2 + b2 - b1
	if mid < 12 || float64(area) < .5*fw*mid {
		return
	}
	l, r := float64(x0), float64(x1)
	return [4][2]float64{{l, b1}, {r, a1*fw + b1}, {r, a2*fw + b2}, {l, b2}}, true
}

func cubic(t float64) [4]float64 {
	f := func(x float64) float64 {
		x = math.Abs(x)
		if x <= 1 {
			return (1.25*x-2.25)*x*x + 1
		}
		return ((-.75*x+3.75)*x-6)*x + 3
	}
	return [4]float64{f(t + 1), f(t), f(1 - t), f(2 - t)}
}

type gray struct {
	w, h int
	v    []float32 // 0 to 255, text dark
}

// straighten cuts the panel out as an upright rectangle and evens out its light.
func straighten(p *picture, n panel) []gray {
	q := n.q
	pw, ph := q[1][0]-q[0][0], (q[3][1]-q[0][1]+q[2][1]-q[1][1])/2
	H := 110
	if ph/pw > .3 {
		H = 200
	}
	W := int(min(pw*float64(H)/ph, 1100))
	// Map the output rectangle's corners onto the panel's.
	dx1, dx2, dx3 := q[1][0]-q[2][0], q[3][0]-q[2][0], q[0][0]-q[1][0]+q[2][0]-q[3][0]
	dy1, dy2, dy3 := q[1][1]-q[2][1], q[3][1]-q[2][1], q[0][1]-q[1][1]+q[2][1]-q[3][1]
	den := dx1*dy2 - dx2*dy1
	if den == 0 {
		return nil
	}
	g, k := (dx3*dy2-dx2*dy3)/den, (dx1*dy3-dx3*dy1)/den
	a, b, c := q[1][0]-q[0][0]+g*q[1][0], q[3][0]-q[0][0]+k*q[3][0], q[0][0]
	d, e, f := q[1][1]-q[0][1]+g*q[1][1], q[3][1]-q[0][1]+k*q[3][1], q[0][1]
	m := H / 20
	w, h := W-2*m, H-2*m
	v := make([]float32, w*h)
	for y := range h {
		for x := range w {
			s, t := float64(x+m)/float64(W), float64(y+m)/float64(H)
			z := g*s + k*t + 1
			sx, sy := (a*s+b*t+c)/z, (d*s+e*t+f)/z
			ix, iy := int(math.Floor(sx)), int(math.Floor(sy))
			cx, cy := cubic(sx-float64(ix)), cubic(sy-float64(iy))
			sum := 0.0
			for j, wy := range cy {
				o := min(max(iy+j-1, 0), p.h-1) * p.w
				for i, wx := range cx {
					u := 4 * (o + min(max(ix+i-1, 0), p.w-1))
					val := 0.0
					if n.kind == "blue" {
						val = 255 - float64(p.pix[u+2])
					} else {
						val = float64(int(p.pix[u])+int(p.pix[u+1])+int(p.pix[u+2])) / 3
					}
					sum += wx * wy * val
				}
			}
			v[y*w+x] = float32(min(max(sum, 0), 255))
		}
	}
	scale := func(f func(i int) float64) gray {
		o := make([]float32, w*h)
		for i := range o {
			o[i] = float32(min(max(f(i), 0), 1) * 255)
		}
		return gray{w, h, o}
	}
	if n.kind == "blue" {
		s := slices.Sorted(slices.Values(v))
		lo, hi := float64(s[len(s)/50]), float64(s[len(s)*3/5])
		if hi-lo < 5 {
			return nil
		}
		return []gray{scale(func(i int) float64 { return ((float64(v[i])-lo)/(hi-lo) - .05) / .35 }),
			scale(func(i int) float64 { return ((float64(v[i])-lo)/(hi-lo) - .18) / .35 })}
	}
	var s, ss float64
	for _, x := range v {
		s, ss = s+float64(x), ss+float64(x)*float64(x)
	}
	N := float64(len(v))
	if ss/N-s*s/N/N < 9 {
		return nil
	}
	light := v
	for range 3 { // three box averages come close to a wide Gaussian blur
		light = boxMean(light, w, h, H/8|1)
	}
	return []gray{scale(func(i int) float64 { return (float64(v[i])/(float64(light[i])+1) - .55) / .5 })}
}

// textLike is a cheap check that spares the slow reader from grass and walls:
// it counts letter-sized dark shapes that sit side by side.
func textLike(g gray) (letters, specks int) {
	m := make([]bool, len(g.v))
	for i, v := range g.v {
		m[i] = v < 120
	}
	type box struct{ y, h float64 }
	var bs []box
	for _, s := range shapes(m, g.w, g.h) {
		x0, x1, n := g.w, 0, 0
		for _, r := range s {
			x0, x1, n = min(x0, r.a), max(x1, r.b), n+r.b-r.a
		}
		w, h := float64(x1-x0), float64(s[len(s)-1].y-s[0].y+1)
		if h >= 13 && h < float64(g.h)*.8 && w > h*.12 && w < h*2.2 && float64(n) > w*h*.18 {
			bs = append(bs, box{float64(s[0].y) + h/2, h})
		} else if n > 6 {
			specks++
		}
	}
	for _, a := range bs {
		n := 0
		for _, b := range bs {
			if math.Abs(a.y-b.y) < a.h*.35 && math.Abs(a.h-b.h) < a.h*.3 {
				n++
			}
		}
		letters = max(letters, n)
	}
	return
}
