package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Set when building a release:
//
//	-ldflags "-X main.build=3 -X main.updateBase=https://.../"
//
// updateBase may also be a folder on this computer. With no updateBase the app
// never looks for updates.
var build, updateBase = "0", ""

// Release is latest.json, which sits beside the program file it describes.
type Release struct {
	Build  int    `json:"build"`
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	Notes  string `json:"notes"`
}

type UpdateStatus struct {
	State string `json:"state"` // "", "checking", "current", "ready", "failed"
	Build int    `json:"build,omitempty"`
	Notes string `json:"notes,omitempty"`
	Error string `json:"error,omitempty"`
}

type Updater struct {
	Base  string
	Build int
	Exe   string

	mu     sync.Mutex
	status UpdateStatus
}

func (u *Updater) Status() UpdateStatus {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.status
}

func (u *Updater) set(s UpdateStatus) {
	u.mu.Lock()
	u.status = s
	u.mu.Unlock()
}

const maxProgram = 100 << 20

var fileNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

func (u *Updater) open(name string) (io.ReadCloser, error) {
	if !strings.HasPrefix(u.Base, "https://") && !strings.HasPrefix(u.Base, "http://127.0.0.1:") {
		return os.Open(filepath.Join(u.Base, name))
	}
	c := http.Client{Timeout: 5 * time.Minute}
	r, err := c.Get(strings.TrimSuffix(u.Base, "/") + "/" + name)
	if err != nil {
		return nil, err
	}
	if r.StatusCode != http.StatusOK {
		r.Body.Close()
		return nil, fmt.Errorf("%s: %s", name, r.Status)
	}
	return r.Body, nil
}

// Run checks once. A newer program is downloaded, checked against its published
// fingerprint and swapped in; it takes effect the next time the app starts.
func (u *Updater) Run() {
	if u.Base == "" {
		return
	}
	u.set(UpdateStatus{State: "checking"})
	rel, err := u.latest()
	if err == nil && rel.Build <= u.Build {
		os.Remove(u.Exe + ".new")
		u.set(UpdateStatus{State: "current"})
		return
	}
	if err == nil {
		err = u.install(rel)
	}
	if err != nil {
		u.set(UpdateStatus{State: "failed", Error: err.Error()})
		return
	}
	u.set(UpdateStatus{State: "ready", Build: rel.Build, Notes: rel.Notes})
}

func (u *Updater) latest() (Release, error) {
	var rel Release
	f, err := u.open("latest.json")
	if err != nil {
		return rel, err
	}
	defer f.Close()
	if err := json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&rel); err != nil {
		return rel, fmt.Errorf("latest.json: %w", err)
	}
	if !fileNameRe.MatchString(rel.File) || len(rel.SHA256) != 64 {
		return rel, errors.New("latest.json is not valid")
	}
	return rel, nil
}

func (u *Updater) install(rel Release) error {
	src, err := u.open(rel.File)
	if err != nil {
		return err
	}
	defer src.Close()
	tmp, old := u.Exe+".new", u.Exe+".old"
	dst, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, h), io.LimitReader(src, maxProgram+1))
	if e := dst.Sync(); err == nil {
		err = e
	}
	if e := dst.Close(); err == nil {
		err = e
	}
	if err == nil && n > maxProgram {
		err = errors.New("the update is too large")
	}
	if err == nil && !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), rel.SHA256) {
		err = errors.New("the update did not match its fingerprint, so it was thrown away")
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	// Windows lets a running program be renamed, but not overwritten.
	os.Remove(old)
	if err := os.Rename(u.Exe, old); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, u.Exe); err != nil {
		return errors.Join(err, os.Rename(old, u.Exe))
	}
	return nil
}

func newUpdater() *Updater {
	n, _ := strconv.Atoi(build)
	exe, err := os.Executable()
	if err != nil {
		return &Updater{Build: n}
	}
	return &Updater{Base: updateBase, Build: n, Exe: exe}
}
