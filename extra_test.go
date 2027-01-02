package main

import (
	"path/filepath"
	"testing"
)

func TestExtraLines(t *testing.T) {
	s := &Store{path: filepath.Join(t.TempDir(), "x", "m.json")}
	if s.LoadExtra() != nil {
		t.Fatal("expected nothing")
	}
	if err := s.SaveExtra([]byte(`{"kind":"extra lines","lines":{"power":[[[1,2],[3,4]]],"streams":[[[1,2],[3,4]]],"ponds":[[[1,2],[3,4],[5,1]]]}}`)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`{}`, `x`, `{"kind":"extra lines","lines":{"odd":[]}}`,
		`{"kind":"extra lines","lines":{"power":[[[1,2]]]}}`, `{"kind":"extra lines","lines":{"power":[[[1,2],[99999,4]]]}}`} {
		if s.SaveExtra([]byte(bad)) == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	if l := s.LoadExtra(); len(l["power"]) != 1 || l["power"][0][1] != [2]float64{3, 4} {
		t.Fatal(l)
	}
}
