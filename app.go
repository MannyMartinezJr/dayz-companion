package main

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

// Server is the last server DayZ wrote to its settings file.
type Server struct {
	Key     string `json:"key"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Mission string `json:"mission"`
	Seen    int64  `json:"seen"` // when DayZ last saved the file, Unix ms
}

var (
	settingRe  = regexp.MustCompile(`(?m)^\s*(lastMPServer|lastMPServerName|lastMPMission)="(.*)";\s*$`)
	officialRe = regexp.MustCompile(`^(\d{3,})\s*\|`)
)

// parseProfile reads the last-server lines of a .DayZProfile file.
func parseProfile(b []byte) (Server, bool) {
	var s Server
	for _, m := range settingRe.FindAllSubmatch(b, -1) {
		v := strings.ToValidUTF8(string(m[2]), "?")
		switch string(m[1]) {
		case "lastMPServer":
			s.Address = fixPort(v)
		case "lastMPServerName":
			s.Name = strings.TrimSpace(v)
		case "lastMPMission":
			s.Mission = v
		}
	}
	if s.Address == "" {
		return s, false
	}
	// Official servers carry a fixed number in the name, which outlives an
	// address change. Other server names change often, so use the address.
	if m := officialRe.FindStringSubmatch(s.Name); m != nil {
		s.Key = "official-" + m[1]
	} else {
		s.Key = s.Address
	}
	if s.Name == "" {
		s.Name = s.Address
	}
	return s, true
}

// fixPort undoes DayZ's habit of saving the port multiplied by 65536.
func fixPort(a string) string {
	host, port, err := net.SplitHostPort(a)
	if err != nil {
		return a
	}
	if n, err := strconv.ParseUint(port, 10, 32); err == nil && n > 65535 && n%65536 == 0 {
		return net.JoinHostPort(host, strconv.FormatUint(n/65536, 10))
	}
	return a
}

// detectServer looks in the given folders for the most recently saved profile
// that names a server. It only ever reads.
func detectServer(dirs []string) (Server, bool) {
	var best Server
	found := false
	for _, d := range dirs {
		files, _ := filepath.Glob(filepath.Join(d, "*.DayZProfile"))
		for _, f := range files {
			st, err := os.Stat(f)
			if err != nil || st.Size() > 1<<20 {
				continue
			}
			t := st.ModTime().UnixMilli()
			if found && t <= best.Seen {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			if s, ok := parseProfile(b); ok {
				s.Seen = t
				best, found = s, true
			}
		}
	}
	return best, found
}

var errStale = errors.New("saved data changed in another window")

// Store keeps the markers in one JSON file, with the previous version beside it.
type Store struct {
	mu   sync.Mutex
	path string
}

type header struct {
	Rev     int                        `json:"rev"`
	Servers map[string]json.RawMessage `json:"servers"`
}

func (s *Store) read() ([]byte, header, error) {
	var h header
	b, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return []byte(`{"rev":0,"servers":{}}`), h, nil
	}
	if err != nil {
		return nil, h, err
	}
	return b, h, json.Unmarshal(b, &h)
}

func (s *Store) Load() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, _, err := s.read()
	return b, err
}

// Save accepts a document whose rev is exactly one above the saved one.
func (s *Store) Save(b []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var next header
	if err := json.Unmarshal(b, &next); err != nil {
		return err
	}
	if next.Servers == nil {
		return errors.New("no servers in data")
	}
	old, cur, err := s.read()
	if err != nil {
		return err // never overwrite a file we could not understand
	}
	if next.Rev != cur.Rev+1 {
		return errStale
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	if cur.Rev > 0 {
		if err := writeFile(s.path+".bak", old); err != nil {
			return err
		}
	}
	return writeFile(s.path, b)
}

func writeFile(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), "tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if e := f.Sync(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func newToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// handler serves the page and its data to this computer only. The token stops
// other programs' web pages from reading or changing the markers.
func handler(host, token string, st *Store, dirs []string, up *Updater, wt *Watcher) http.Handler {
	sub, _ := fs.Sub(webFS, "web")
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	api := func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Token") != token {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			f(w, r)
		}
	}
	mux.HandleFunc("GET /api/server", api(func(w http.ResponseWriter, r *http.Request) {
		s, ok := detectServer(dirs)
		if !ok {
			io.WriteString(w, "null")
			return
		}
		json.NewEncoder(w).Encode(s)
	}))
	mux.HandleFunc("GET /api/state", api(func(w http.ResponseWriter, r *http.Request) {
		b, err := st.Load()
		if err != nil {
			http.Error(w, "Could not read "+st.path+": "+err.Error(), 500)
			return
		}
		w.Write(b)
	}))
	mux.HandleFunc("PUT /api/state", api(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 20<<20))
		if err == nil {
			err = st.Save(bytes.TrimSpace(b))
		}
		if errors.Is(err, errStale) {
			http.Error(w, err.Error(), http.StatusConflict)
		} else if err != nil {
			http.Error(w, "Could not save: "+err.Error(), 500)
		}
	}))
	mux.HandleFunc("GET /api/extra", api(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(st.LoadExtra())
	}))
	mux.HandleFunc("PUT /api/extra", api(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 5<<20))
		if err == nil {
			err = st.SaveExtra(b)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
	}))
	mux.HandleFunc("GET /api/watch", api(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(wt.Status())
	}))
	mux.HandleFunc("PUT /api/watch", api(func(w http.ResponseWriter, r *http.Request) {
		var on bool
		if err := json.NewDecoder(io.LimitReader(r.Body, 16)).Decode(&on); err != nil {
			http.Error(w, "expected true or false", http.StatusBadRequest)
			return
		}
		wt.Set(on)
	}))
	mux.HandleFunc("GET /api/update", api(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(up.Status())
	}))
	mux.HandleFunc("POST /api/restart", api(func(w http.ResponseWriter, r *http.Request) {
		if up.Status().State != "ready" {
			http.Error(w, "no update is ready", http.StatusConflict)
			return
		}
		if err := exec.Command(up.Exe).Start(); err != nil {
			http.Error(w, "Could not restart: "+err.Error(), 500)
			return
		}
		time.AfterFunc(300*time.Millisecond, func() { os.Exit(0) })
	}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:")
		mux.ServeHTTP(w, r)
	})
}

// start serves the app on a free local port and returns the address to open.
func start(st *Store, dirs []string) (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	host, token := l.Addr().String(), newToken()
	up := newUpdater()
	go up.Run()
	wt := newWatcher(grabGame)
	go wt.Run()
	go http.Serve(l, handler(host, token, st, dirs, up, wt))
	return "http://" + host + "/#" + token, nil
}
