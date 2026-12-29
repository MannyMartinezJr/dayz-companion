package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const prof = "version=1;\r\nlastMPServer=\"10.0.0.1:714342400\";\r\nlastMPServerName=\"1234 | TEST SERVER\";\r\nlastMPMission=\"chernarusplus\";\r\n"

func TestProfile(t *testing.T) {
	s, ok := parseProfile([]byte(prof))
	if !ok || s.Address != "10.0.0.1:10900" || s.Key != "official-1234" || s.Mission != "chernarusplus" {
		t.Fatalf("%+v %v", s, ok)
	}
	s, _ = parseProfile([]byte("lastMPServer=\"1.2.3.4:2302\";\nlastMPServerName=\"My \"cool\" server\";\n"))
	if s.Key != "1.2.3.4:2302" || s.Name != `My "cool" server` {
		t.Fatalf("%+v", s)
	}
	if _, ok := parseProfile([]byte("\x00raP junk")); ok {
		t.Fatal("binary file matched")
	}
}

func TestNewestProfileWins(t *testing.T) {
	d := t.TempDir()
	a, b := filepath.Join(d, "a.DayZProfile"), filepath.Join(d, "b.DayZProfile")
	os.WriteFile(a, []byte(prof), 0o644)
	os.WriteFile(b, []byte(strings.Replace(prof, "1234", "9999", 1)), 0o644)
	os.Chtimes(b, time.Now(), time.Now().Add(-time.Hour))
	if s, ok := detectServer([]string{d}); !ok || s.Key != "official-1234" {
		t.Fatalf("%+v", s)
	}
}

func TestStore(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x", "m.json")
	s := &Store{path: p}
	if err := s.Save([]byte(`{"rev":1,"servers":{}}`)); err != nil {
		t.Fatal(err)
	}
	if err := s.Save([]byte(`{"rev":1,"servers":{}}`)); err != errStale {
		t.Fatal(err)
	}
	if err := s.Save([]byte(`{"rev":2,"servers":{"a":{}}}`)); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p + ".bak"); !strings.Contains(string(b), `"rev":1`) {
		t.Fatal("no backup")
	}
	os.WriteFile(p, []byte("broken"), 0o644)
	if s.Save([]byte(`{"rev":1,"servers":{}}`)) == nil {
		t.Fatal("overwrote a damaged file")
	}
}

func TestLocalOnly(t *testing.T) {
	h := handler("127.0.0.1:5", "tok", &Store{path: filepath.Join(t.TempDir(), "m")}, nil, &Updater{}, newWatcher(nil))
	for _, c := range []struct {
		host, tok string
		want      int
	}{{"127.0.0.1:5", "tok", 200}, {"127.0.0.1:5", "", 403}, {"evil.example", "tok", 403}} {
		r := httptest.NewRequest("GET", "/api/state", nil)
		r.Host = c.host
		r.Header.Set("X-Token", c.tok)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%+v got %d", c, w.Code)
		}
	}
}
