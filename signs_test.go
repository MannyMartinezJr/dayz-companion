package main

import (
	"errors"
	"testing"
	"time"
)

func TestLocate(t *testing.T) {
	a, err := loadAtlas()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		say    string
		kinds  []string
		panels [][]string
		want   string
	}{
		{"town sign", []string{"white"}, [][]string{{"(; ПОЛЯНА ="}}, "Polyana"},
		{"two-word town sign", []string{"white"}, [][]string{{"СТАРЫЙ СОБОР"}}, "Stary Sobor"},
		{"trail post", []string{"plate", "plate"}, [][]string{{"_^ ЗАБОЛОТЬЕ", "312 м"}, {"ТРИ КРЕСТА 1,6км", "СИНЫСТОК 6.2 км"}}, "Zabolote trail post"},
		{"same name, unknown height", []string{"plate"}, [][]string{{"ЗАБОЛОТЬЕ", "200 м"}}, "Zabolote"},
		{"known road sign, one name blurry", []string{"blue"}, [][]string{{"МИРОСЛЮ 17", "КИРОВОГРАА — 63"}}, "road sign to Miroslav"},
		{"road sign at the Rogovo junction", []string{"blue"}, [][]string{{"_ РОГОВО 1%", "= НАДЕЖДИНОХ 5"}}, "road sign to Rogovo"},
		{"same names, other distances", []string{"blue"}, [][]string{{"РОГОВО 2", "НАДЕЖДИНО 4"}}, ""},
		{"road sign at night", []string{"blue"}, [][]string{{"эь> 2%", "ы ВОЛИНА 2\"", "В. я ОРловац"}}, "road sign to Dolina"},
		{"road sign at the Stary Sobor side", []string{"blue"}, [][]string{{"_ СТАРЫЙ СОБОР 3", "* РОГОВО 1"}}, "road sign to Stary Sobor"},
		{"stray letters before a town name", []string{"white"}, [][]string{{"СВУ ТУГЛОВО |"}}, "Guglovo"},
		{"one name on a road sign", []string{"blue"}, [][]string{{"ПОЛЯНА 5"}}, ""},
		{"directions", []string{"plate"}, [][]string{{"ТРИ КРЕСТА 1,6км"}}, ""},
		{"directions with lost distances", []string{"plate"}, [][]string{{"ТРИ КРЕСТА", "СЖВСЧ ЬИАТА"}}, ""},
		{"map with many names", []string{"white", "white"}, [][]string{{"ПОЛЯНА"}, {"ГОРКА"}}, ""},
		{"noise", []string{"white"}, [][]string{{"ош ИА"}, {"А МЮ"}}, ""},
	} {
		got := ""
		if f := a.locate(append(c.kinds, "white"), c.panels); f != nil {
			got = f.Name
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.say, got, c.want)
		}
	}
}

func TestSignIdentity(t *testing.T) {
	a, _ := loadAtlas()
	f := a.locate([]string{"plate"}, [][]string{{"ЗАБОЛОТЬЕ", "200 м"}})
	if f == nil || f.Sign != "zabolote 200" || !f.Post {
		t.Fatalf("%+v", f)
	}
	f = a.locate([]string{"white"}, [][]string{{"ПОЛЯНА"}})
	if f == nil || f.Sign != "polyana" || f.Post {
		t.Fatalf("%+v", f)
	}
}

func TestPictureSizes(t *testing.T) {
	if _, err := fromScreen(640, 360, make([]byte, 4*640*360)); !errors.Is(err, errBlack) {
		t.Fatal(err)
	}
	b := make([]byte, 4*3840*2160)
	for i := range b {
		b[i] = 90
	}
	p, err := fromScreen(3840, 2160, b)
	if err != nil || p.w != 2560 || p.h != 1440 || p.pix[4000] != 90 {
		t.Fatal(err, p.w, p.h)
	}
}

func TestWatcherStates(t *testing.T) {
	w := newWatcher(func() (*picture, error) { return nil, errNoGame })
	go w.Run()
	if s := w.Status(); s.On || s.State != "off" {
		t.Fatal(s)
	}
	w.Set(true)
	for range 100 {
		if w.Status().State == "closed" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if s := w.Status(); s.State != "closed" {
		t.Fatal(s)
	}
	w.Set(false)
	time.Sleep(50 * time.Millisecond)
	if s := w.Status(); s.On || s.State != "off" {
		t.Fatal(s)
	}
}
