package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func setup(t *testing.T, latest string) (*Updater, string) {
	src, app := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(src, "app-2.exe"), []byte("new program"), 0o644)
	os.WriteFile(filepath.Join(src, "latest.json"), []byte(latest), 0o644)
	exe := filepath.Join(app, "app.exe")
	os.WriteFile(exe, []byte("old program"), 0o755)
	return &Updater{Base: src, Build: 1, Exe: exe}, src
}

func want(t *testing.T, path, s string) {
	t.Helper()
	if b, _ := os.ReadFile(path); string(b) != s {
		t.Fatalf("%s holds %q, want %q", filepath.Base(path), b, s)
	}
}

func manifest(build int, sum string) string {
	return fmt.Sprintf(`{"build":%d,"file":"app-2.exe","sha256":"%s","notes":"hi"}`, build, sum)
}

var good = fmt.Sprintf("%x", sha256.Sum256([]byte("new program")))

func TestUpdateFromFolderAndWeb(t *testing.T) {
	for _, web := range []bool{false, true} {
		u, src := setup(t, manifest(2, good))
		if web {
			s := httptest.NewServer(http.FileServer(http.Dir(src)))
			defer s.Close()
			u.Base = s.URL + "/"
		}
		u.Run()
		if s := u.Status(); s.State != "ready" || s.Build != 2 {
			t.Fatalf("%+v", s)
		}
		want(t, u.Exe, "new program")
		want(t, u.Exe+".old", "old program")
	}
}

func TestUpdateRefused(t *testing.T) {
	bad := fmt.Sprintf("%064d", 0)
	for name, c := range map[string]struct{ latest, state string }{
		"wrong fingerprint": {manifest(2, bad), "failed"},
		"same build":        {manifest(1, good), "current"},
		"older build":       {manifest(0, good), "current"},
		"path in name":      {`{"build":2,"file":"../x","sha256":"` + good + `"}`, "failed"},
		"garbage":           {"<html>", "failed"},
	} {
		u, _ := setup(t, c.latest)
		u.Run()
		if s := u.Status(); s.State != c.state {
			t.Errorf("%s: %+v", name, s)
		}
		want(t, u.Exe, "old program")
		if _, err := os.Stat(u.Exe + ".new"); err == nil {
			t.Errorf("%s: left a partial download", name)
		}
	}
	u, src := setup(t, manifest(2, good))
	os.Remove(filepath.Join(src, "app-2.exe"))
	u.Run()
	if u.Status().State != "failed" {
		t.Error("missing file accepted")
	}
	want(t, u.Exe, "old program")
}
