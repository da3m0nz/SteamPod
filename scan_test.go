package main

import (
	"os"
	"path/filepath"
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
