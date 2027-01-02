package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Extra lines are an optional file the user loads themselves. It is kept beside
// the markers, so app updates leave it alone.
var extraKinds = map[string]bool{"roads": true, "tracks": true, "power": true, "streams": true, "ponds": true,
	"trail_red": true, "trail_green": true, "trail_blue": true, "trail_yellow": true}

type extraFile struct {
	Kind  string                    `json:"kind"`
	Lines map[string][][][2]float64 `json:"lines"`
}

func parseExtra(b []byte) (extraFile, error) {
	var f extraFile
	if json.Unmarshal(b, &f) != nil || f.Kind != "extra lines" || len(f.Lines) == 0 {
		return f, errors.New("that is not an extra lines file")
	}
	for k, ls := range f.Lines {
		if !extraKinds[k] {
			return f, errors.New("unknown line type in that file")
		}
		for _, l := range ls {
			if len(l) < 2 {
				return f, errors.New("that file has a line with fewer than two points")
			}
			for _, p := range l {
				if p[0] < 0 || p[1] < 0 || p[0] > 15360 || p[1] > 15360 {
					return f, errors.New("that file has a point outside the map")
				}
			}
		}
	}
	return f, nil
}

func (s *Store) extraPath() string { return filepath.Join(filepath.Dir(s.path), "extra-lines.json") }

func (s *Store) SaveExtra(b []byte) error {
	f, err := parseExtra(b)
	if err != nil {
		return err
	}
	if b, err = json.Marshal(f); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	return writeFile(s.extraPath(), b)
}

// LoadExtra returns nil when there is no usable file.
func (s *Store) LoadExtra() map[string][][][2]float64 {
	b, err := os.ReadFile(s.extraPath())
	if err != nil {
		return nil
	}
	f, err := parseExtra(b)
	if err != nil {
		return nil
	}
	return f.Lines
}
