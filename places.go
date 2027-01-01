package main

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// Turning sign text into a position.

type place struct {
	name, kind string
	x, z       int
}

type knownSign struct {
	Text     []string `json:"text"`
	Km       []int    `json:"km"`
	Altitude int      `json:"altitude"`
	X        int      `json:"x"`
	Z        int      `json:"z"`
	Accuracy int      `json:"accuracy"`
}

// Fix is where a sign says the player is.
type Fix struct {
	X    int    `json:"x"`
	Z    int    `json:"z"`
	Acc  int    `json:"acc"` // roughly how far off it can be, in metres
	Name string `json:"name"`
	At   int64  `json:"at"`   // Unix ms, also identifies the fix
	Sign string `json:"sign"` // tells signs apart, as far as their text does
	Post bool   `json:"post"` // a trail post, which stands in one spot, unlike town signs
	sure bool   // every letter matched, so one look is enough
}

type atlas struct {
	places map[string]place // by key
	signs  []knownSign
}

var latin = map[rune]string{'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "e", 'ж': "zh", 'з': "z", 'и': "i",
	'й': "y", 'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u", 'ф': "f",
	'х': "kh", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "shch", 'ы': "y", 'э': "e", 'ю': "yu", 'я': "ya"}

// nameKey writes a name in plain Latin letters, so Russian signs and English map names compare.
func nameKey(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' {
			b.WriteRune(r)
		} else {
			b.WriteString(latin[r])
		}
	}
	return strings.ReplaceAll(b.String(), "yy", "y") // "Старый" is "Stary" on the map
}

func loadAtlas() (*atlas, error) {
	a := &atlas{places: map[string]place{}}
	b, err := webFS.ReadFile("web/data/places.json")
	if err != nil {
		return nil, err
	}
	var rows [][4]any
	if err := json.Unmarshal(b, &rows); err != nil {
		return nil, err
	}
	for _, r := range rows {
		n, _ := r[0].(string)
		k, _ := r[1].(string)
		x, _ := r[2].(float64)
		z, _ := r[3].(float64)
		short, _, _ := strings.Cut(n, "(")
		a.places[nameKey(short)] = place{n, k, int(x), int(z)}
	}
	if b, err = webFS.ReadFile("web/data/signs.json"); err != nil {
		return nil, err
	}
	return a, json.Unmarshal(b, &a.signs)
}

// common counts letters shared in order: the longest shared piece, then the same on both sides of it.
func common(a, b string) int {
	n, at, bt := 0, 0, 0
	for i := range a {
		for j := range b {
			k := 0
			for i+k < len(a) && j+k < len(b) && a[i+k] == b[j+k] {
				k++
			}
			if k > n {
				n, at, bt = k, i, j
			}
		}
	}
	if n == 0 {
		return 0
	}
	return n + common(a[:at], b[:bt]) + common(a[at+n:], b[bt+n:])
}

func alike(a, b string) float64 { return 2 * float64(common(a, b)) / float64(len(a)+len(b)) }

var (
	tailRe     = regexp.MustCompile(`\s[\d,.\]З ]*\d.*$`)
	kmRe       = regexp.MustCompile(`\d+`)
	altitudeRe = regexp.MustCompile(`(?:^|\s)(\d{2,3})\s*[мМ](?:\s|$)`)
)

type reading struct {
	key   string
	score float64
	dist  bool // followed by a distance, so it is somewhere else
}

func (a *atlas) match(line string) (reading, bool) {
	r, ok := a.matchName(line)
	if ok {
		return r, ok
	}
	return a.matchName(unstray(line))
}

// unstray drops short words before a name, which rust and posts at a sign's end read as.
func unstray(line string) string {
	f := strings.Fields(line)
	for len(f) > 1 && len(nameKey(f[0])) < 4 {
		f = f[1:]
	}
	return strings.Join(f, " ")
}

func (a *atlas) matchName(line string) (reading, bool) {
	name := tailRe.ReplaceAllString(line, "")
	w := nameKey(name)
	if len(w) < 4 {
		return reading{}, false
	}
	var best, next float64
	var key string
	try := func(k string) {
		if len(k) < 4 || k == key {
			return
		}
		if s := alike(w, k); s > best {
			key, best, next = k, s, best
		} else if s > next {
			next = s
		}
	}
	for k := range a.places {
		try(k)
	}
	for _, s := range a.signs {
		for _, t := range s.Text {
			try(nameKey(t))
		}
	}
	need := .78
	if len(key) <= 5 {
		need = .9
	} else if len(key) < 8 {
		need = .84
	}
	return reading{key, best, name != line}, best >= need && best-next > .04
}

var reach = map[string]int{"city": 450, "village": 300, "military": 300}

// locate decides what one frame's panels say. Each panel is its lines of text.
func (a *atlas) locate(kinds []string, panels [][]string) *Fix {
	away := map[string]bool{}
	type here struct {
		r   reading
		alt string
	}
	var heres []here
	for i, lines := range panels {
		var rs []reading
		seen := map[string]bool{}
		for _, l := range lines {
			if r, ok := a.match(l); ok && !seen[r.key] {
				seen[r.key] = true
				rs = append(rs, r)
			}
		}
		// Two names from one distance sign are enough to know which sign it is,
		// even when one of them is a little blurry.
		for _, s := range a.signs {
			n, top := 0, 0.0
			right, wrong := 0, 0 // distances: the same names can be on another junction's sign
			for i, t := range s.Text {
				b, km := 0.0, ""
				for _, l := range lines {
					for _, o := range []string{l, unstray(l)} {
						if w := nameKey(tailRe.ReplaceAllString(o, "")); len(w) > 4 {
							if v := alike(w, nameKey(t)); v > b {
								b, km = v, kmRe.FindString(l)
							}
						}
					}
				}
				if b >= .7 && km != "" && i < len(s.Km) {
					if km == itoa(s.Km[i]) {
						right++
					} else {
						wrong++
					}
				}
				if b >= .7 {
					n++
				}
				top = max(top, b)
			}
			if n >= 2 && top >= .84 && (right > 0 || wrong == 0) {
				return &Fix{X: s.X, Z: s.Z, Acc: s.Accuracy, Name: "road sign to " + a.title(s.Text[0])}
			}
		}
		if len(rs) == 1 && !rs[0].dist && kinds[i] != "blue" && len(lines) <= 3 && a.alone(lines) {
			alt := ""
			if m := altitudeRe.FindStringSubmatch(strings.Join(lines, " ")); m != nil {
				alt = m[1]
			}
			heres = append(heres, here{rs[0], alt})
			continue
		}
		for _, r := range rs {
			away[r.key] = true
		}
	}
	heres = slices.DeleteFunc(heres, func(h here) bool { return away[h.r.key] })
	if len(heres) == 0 {
		return nil
	}
	best := heres[0]
	for _, h := range heres {
		if h.r.key != best.r.key {
			return nil // two different places at once is a map or a list, not a sign
		}
		if h.r.score > best.r.score || h.r.score == best.r.score && best.alt == "" {
			best = h
		}
	}
	sure := best.r.score == 1 && len(best.r.key) >= 6
	for _, s := range a.signs {
		if s.Altitude > 0 && best.alt != "" && nameKey(s.Text[0]) == best.r.key && best.alt == itoa(s.Altitude) {
			return &Fix{X: s.X, Z: s.Z, Acc: s.Accuracy, Name: a.title(s.Text[0]) + " trail post", Sign: best.r.key + " " + best.alt, Post: true, sure: sure}
		}
	}
	p, ok := a.places[best.r.key]
	if !ok {
		return nil
	}
	r, ok := reach[p.kind]
	if !ok {
		r = 200
	}
	f := &Fix{X: p.x, Z: p.z, Acc: r, Name: p.name, Sign: best.r.key, sure: sure}
	if best.alt != "" {
		f.Sign, f.Post = f.Sign+" "+best.alt, true
	}
	return f
}

// alone says that a panel has no other long line: more lines mean a list of
// directions whose distances were too blurry to read.
func (a *atlas) alone(lines []string) bool {
	n := 0
	for _, l := range lines {
		if _, ok := a.match(l); !ok && len(nameKey(l)) > 4 {
			n++
		}
	}
	return n == 0
}

func (a *atlas) title(s string) string {
	k := nameKey(s)
	if p, ok := a.places[k]; ok {
		return p.name
	}
	return strings.ToUpper(k[:1]) + k[1:]
}
