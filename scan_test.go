package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSteam(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	put := func(p, s string) {
		os.MkdirAll(filepath.Dir(p), 0755)
		if e := os.WriteFile(p, []byte(s), 0644); e != nil {
			t.Fatal(e)
		}
	}
	put(a+"/steamapps/libraryfolders.vdf", `"path" "`+b+`"`)
	put(b+"/steamapps/appmanifest_1.acf", `"name" "Test" "installdir" "Game"`)
	d := b + "/steamapps/common/Game/"
	p := d + "English/intro.srt"
	s := "1\n00:00:00,000 --> 00:00:01,000\nHey"
	put(p, s)
	put(d+"fr.vtt", s)
	put(d+"x.pak", "")
	scanGame := func() Game { return scan([]string{a})[0] }
	g := scanGame()
	if len(g.Files) != 1 || g.Packed != 1 || g.Skipped != 1 {
		t.Fatal(g)
	}
	src, e := change(p, "read", "", nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = change(p, "apply", hash(src), []byte("00:00:00,000 --> 00:00:01,000\nسلام")); e != nil || len(scanGame().Backups) != 1 {
		t.Fatal(e)
	}
	out, _ := os.ReadFile(p)
	put(p, "update")
	if _, e = change(p, "restore", "", nil); e == nil {
		t.Fatal("conflict")
	}
	put(p, string(out))
	if _, e = change(p, "restore", "", nil); e != nil {
		t.Fatal(e)
	}
	original, _ := os.ReadFile(p)
	if string(original) != s {
		t.Fatal("restore")
	}
}

func TestGameMemory(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	call := func(data string) (int, string) {
		w := httptest.NewRecorder()
		steam(w, httptest.NewRequest("POST", "/steam", strings.NewReader(data)))
		return w.Code, w.Body.String()
	}
	if code, _ := call(`{"op":"tmwrite","file":"../one","text":"[1]"}`); code != 200 {
		t.Fatal(code)
	}
	if _, v := call(`{"op":"tmread","file":"two"}`); v != "{}" {
		t.Fatal(v)
	}
	if _, v := call(`{"op":"tmread","file":"../one"}`); v != "[1]" {
		t.Fatal(v)
	}
	if code, _ := call(`{"op":"tmwrite","file":"../one","text":"{"}`); code == 200 {
		t.Fatal("accepted invalid JSON")
	}
	if _, v := call(`{"op":"tmread","file":"../one"}`); v != "[1]" {
		t.Fatal(v)
	}
}
func TestEditResource(t *testing.T) {
	p := filepath.Join(t.TempDir(), "intro.srt")
	orig := []byte("1\n00:00:00,000 --> 00:00:02,000\nCoal\n")
	os.WriteFile(p, orig, 0600)
	out, _ := patchSlots(orig, ".srt", []string{"زغال‌سنگ"})
	if _, err := change(p, "apply", hash(orig), out); err != nil {
		t.Fatal(err)
	}
	r, err := editResource(p, ".srt", nil, "")
	if err != nil || r.(map[string]any)["values"].([]string)[0] != "زغال‌سنگ" {
		t.Fatal(err)
	}
	if _, err = editResource(p, ".srt", []string{"زغال"}, hash(out)); err != nil {
		t.Fatal(err)
	}
	if _, err = editResource(p, ".srt", []string{"سنگ"}, hash(out)); err == nil {
		t.Fatal("stale update")
	}
	if _, err = change(p, "restore", "", nil); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if string(b) != string(orig) {
		t.Fatal("original changed")
	}
}
