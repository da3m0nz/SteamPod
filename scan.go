package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"
)

type Game struct {
	Archive          string
	ArchiveInstalled bool
	Engine           string
	FrostReady       bool
	Frost, Patched   bool
	Name             string
	Files, Backups   []string
	Packed, Skipped  int
	root             string
}

var packed = regexp.MustCompile(`(?i)\.(pak|utoc|ucas|assets|bundle|dat|locres|archive|bank|bin|rpa|pck|rgss3a|rgss2a|rgssad|bsa)$`)

func roots() []string {
	var a []string
	for _, key := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if p := os.Getenv(key); p != "" {
			a = append(a, filepath.Join(p, "Steam"))
		}
	}
	b, _ := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "reg.exe"), "query", `HKCU\Software\Valve\Steam`, "/v", "SteamPath").Output()
	if _, v, ok := strings.Cut(string(b), "REG_SZ"); ok {
		a = append(a, strings.TrimSpace(v))
	}
	return a
}
func scan(paths []string) []Game {
	games := []Game{}
	seen := map[string]bool{}
	for _, p := range paths {
		b, _ := os.ReadFile(filepath.Join(p, "steamapps", "libraryfolders.vdf"))
		for _, m := range regexp.MustCompile(`"path"\s+"([^"]+)"`).FindAllStringSubmatch(string(b), -1) {
			paths = append(paths, strings.ReplaceAll(m[1], `\\`, `\`))
		}
	}
	for _, p := range paths {
		d := filepath.Join(p, "steamapps")
		entries, _ := os.ReadDir(d)
		for _, f := range entries {
			if !strings.HasPrefix(f.Name(), "appmanifest_") || !strings.HasSuffix(f.Name(), ".acf") {
				continue
			}
			b, _ := os.ReadFile(filepath.Join(d, f.Name()))
			get := func(k string) string {
				m := regexp.MustCompile(`(?i)"` + k + `"\s+"([^"]+)"`).FindSubmatch(b)
				if m == nil {
					return ""
				}
				return string(m[1])
			}
			dir := get("installdir")
			if !filepath.IsLocal(dir) || dir == "." {
				continue
			}
			root := filepath.Join(d, "common", dir)
			id := strings.ToLower(root)
			if seen[id] {
				continue
			}
			seen[id] = true
			if st, e := os.Lstat(root); e != nil || !st.IsDir() {
				continue
			}
			g := Game{Name: get("name"), root: root, Files: []string{}, Backups: []string{}}
			g.Frost = f.Name() == "appmanifest_323190.acf" || strings.EqualFold(g.Name, "Frostpunk")
			if g.Frost {
				_, err := os.Stat(filepath.Join(root, ".steampod-frost", "manifest.json"))
				g.Patched = err == nil
			}
			var detector detection
			var unityFiles, unrealFiles bool
			filepath.WalkDir(root, func(path string, f os.DirEntry, e error) error {
				if e != nil {
					g.Skipped++
					return nil
				}
				if !f.Type().IsRegular() {
					return nil
				}
				rel, _ := filepath.Rel(root, path)
				s := filepath.ToSlash(rel)
				detector.inspect(s)
				if packed.MatchString(s) {
					g.Packed++
				}
				ext := strings.ToLower(filepath.Ext(s))
				switch ext {
				case ".assets", ".bundle", ".unity3d":
					unityFiles = true
				case ".pak", ".locres":
					unrealFiles = true
				}
				if ext == ".pck" {
					detector.checkPCK(path)
				}
				if !extension.MatchString(s) {
					return nil
				}
				if !eligible(s) {
					g.Skipped++
					return nil
				}
				if _, err := os.Stat(path + ".bazbak"); err == nil {
					g.Backups = append(g.Backups, rel)
					return nil
				}
				if st, e := f.Info(); e != nil || st.Size() > 8<<20 || !available(path, ext) {
					g.Skipped++
					return nil
				}
				g.Files = append(g.Files, rel)
				return nil
			})
			detector.finish(&g)
			if !g.Frost {
				switch {
				case f.Name() == "appmanifest_1054490.acf" || strings.EqualFold(g.Name, "Wingspan"):
					g.Engine = "Unity"
				case f.Name() == "appmanifest_1601580.acf" || strings.EqualFold(g.Name, "Frostpunk 2"):
					g.Engine = "Unreal Engine 5"
				}
				_, err := os.Stat(filepath.Join(root, ".steampod-archives", "inventory.json"))
				g.ArchiveInstalled = err == nil
				if g.Engine == "Unity" && unityFiles {
					g.Archive = "unity"
				} else if strings.HasPrefix(g.Engine, "Unreal Engine") && unrealFiles {
					g.Archive = "ue"
				}
				if g.ArchiveInstalled && g.Archive == "" {
					g.Archive = "restore"
				}
			}
			games = append(games, g)
		}
	}
	return games
}
func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func replace(p string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(p), ".baz-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	err := f.Close()
	if e != nil {
		return e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), p)
}
func change(p, op, h string, out []byte) ([]byte, error) {
	bad := fmt.Errorf("conflict")
	st, e := os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 32<<20 {
		return nil, bad
	}
	src, e := os.ReadFile(p)
	if e != nil {
		return nil, e
	}
	bak := p + ".bazbak"
	switch op {
	case "read":
		if utf8.Valid(src) && len(slots(src, strings.ToLower(filepath.Ext(p)))) > 0 {
			return src, nil
		}
	case "apply":
		if hash(src) != h || !utf8.Valid(out) || bytes.Count(src, []byte("-->")) != bytes.Count(out, []byte("-->")) || len(out) == 0 || len(out) > 32<<20 {
			return nil, bad
		}
		f, e := os.OpenFile(bak, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return nil, e
		}
		_, e = f.Write(append([]byte(hash(out)+hash(src)), src...))
		err := f.Close()
		if e != nil || err != nil {
			os.Remove(bak)
			return nil, bad
		}
		if e = replace(p, out); e != nil {
			os.Remove(bak)
			return nil, e
		}
		return nil, nil
	case "restore":
		b, e := os.ReadFile(bak)
		if e != nil || len(b) < 128 || hash(b[128:]) != string(b[64:128]) {
			return nil, bad
		}
		if hash(src) != string(b[:64]) && !bytes.Equal(src, b[128:]) {
			return nil, bad
		}
		if e = replace(p, b[128:]); e != nil {
			return nil, e
		}
		return nil, os.Remove(bak)
	}
	return nil, bad
}

var mutex sync.Mutex
var library []Game

func steam(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	defer mutex.Unlock()
	var q struct {
		Op, File, Hash, Text string
		Values               []string
		ID                   int
	}
	if r.Method != "POST" || json.NewDecoder(io.LimitReader(r.Body, 64<<20)).Decode(&q) != nil {
		http.Error(w, "invalid", 400)
		return
	}
	if q.Op == "tmread" || q.Op == "tmwrite" {
		dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "SteamPodCache", "memory-v1")
		path := filepath.Join(dir, fmt.Sprintf("%x.json", sha256.Sum256([]byte(q.File))))
		if q.Op == "tmread" {
			b, err := os.ReadFile(path)
			if os.IsNotExist(err) {
				io.WriteString(w, "{}")
				return
			}
			if err != nil || !json.Valid(b) {
				http.Error(w, "memory", 500)
				return
			}
			w.Write(b)
			return
		}
		if !json.Valid([]byte(q.Text)) || os.MkdirAll(dir, 0700) != nil || replace(path, []byte(q.Text)) != nil {
			http.Error(w, "memory", 500)
			return
		}
		io.WriteString(w, "{}")
		return
	}
	if q.Op == "scan" {
		library = scan(roots())
		json.NewEncoder(w).Encode(library)
		return
	}
	if q.ID >= 0 && q.ID < len(library) {
		g := library[q.ID]
		if (g.Frost && strings.HasPrefix(q.Op, "fp")) || (g.Archive != "" && (strings.HasPrefix(q.Op, "arc") || q.Op == "fpload" || q.Op == "fpsave")) {
			frost(w, g, q.Op, q.File, q.Text)
			return
		}
		files := g.Files
		if q.Op == "restore" || q.Op == "editread" || q.Op == "editwrite" {
			files = g.Backups
		}
		for _, s := range files {
			if q.File == s {
				p := filepath.Join(g.root, s)
				real, e := filepath.EvalSymlinks(p)
				if e != nil || !strings.EqualFold(real, p) {
					break
				}
				ext := strings.ToLower(filepath.Ext(p))
				if q.Op == "editread" || q.Op == "editwrite" {
					if (q.Op == "editread") != (q.Values == nil) {
						break
					}
					result, err := editResource(p, ext, q.Values, q.Hash)
					if err != nil {
						break
					}
					json.NewEncoder(w).Encode(result)
					return
				}
				if q.Op == "read" {
					b, e := change(p, "read", "", nil)
					if e != nil {
						break
					}
					var lines []string
					for _, item := range slots(b, ext) {
						lines = append(lines, item.text)
					}
					json.NewEncoder(w).Encode(map[string]any{"lines": lines, "hash": hash(b)})
					return
				}
				if q.Op == "apply" {
					b, e := change(p, "read", "", nil)
					if e != nil || hash(b) != q.Hash {
						break
					}
					out, e := patchSlots(b, ext, q.Values)
					if e != nil {
						break
					}
					if _, e = change(p, "apply", q.Hash, out); e != nil {
						break
					}
				} else if q.Op == "restore" {
					if _, e := change(p, "restore", "", nil); e != nil {
						break
					}
				} else {
					break
				}
				io.WriteString(w, "{}")
				return
			}
		}
	}
	http.Error(w, "failed", 409)
}
func frost(w http.ResponseWriter, g Game, op, key, data string) {
	fail := func(s string) { json.NewEncoder(w).Encode(map[string]string{"error": s}) }
	switch op {
	case "fpload", "fpsave":
		if !regexp.MustCompile("^(spoken1-|terms1-|plain1-)?[a-f0-9]{64}-(qwen3:(4b-instruct|8b|1[.]7b)|translategemma:4b)(-g[24])?$").MatchString(key) {
			fail("مدل نامعتبر")
			return
		}
		dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "SteamPodCache")
		path := filepath.Join(dir, strings.ReplaceAll(key, ":", "_")+".json")
		if op == "fpload" {
			b, e := os.ReadFile(path)
			if os.IsNotExist(e) {
				io.WriteString(w, "[]")
				return
			}
			if e != nil || !json.Valid(b) {
				fail("خطای خواندن ترجمه‌ها")
				return
			}
			w.Write(b)
			return
		}
		if os.MkdirAll(dir, 0700) != nil || !json.Valid([]byte(data)) || replace(path, []byte(data)) != nil {
			fail("ذخیرهٔ ترجمه‌ها انجام نشد")
			return
		}
		io.WriteString(w, "{}")
	case "fpeditread", "fpeditwrite", "arceditread", "arceditwrite", "fpapply", "fpundo", "fpread", "arcread", "arcapply", "arcundo":
		exe, _ := os.Executable()
		dir := filepath.Join(filepath.Dir(exe), "engine")
		script := "frost.py"
		if strings.HasPrefix(op, "arc") {
			script = "archives.py"
		}
		cmd := exec.Command(filepath.Join(dir, "python.exe"), "-I", "-B", filepath.Join(dir, script), g.root, op, g.Archive)
		cmd.Dir = dir
		if data == "" {
			data = "{}"
		}
		cmd.Stdin = strings.NewReader(data)
		b, e := cmd.Output()
		if e != nil || !json.Valid(b) {
			fail("اجرای ماژول آرشیو ناموفق بود")
			return
		}
		w.Write(b)
	default:
		fail("درخواست نامعتبر")
	}
}

// Reconstruct the installed rows from the original slot positions. Refuse to
// write unless the recovered translations reproduce the entire current file.
func editResource(p, ext string, values []string, expected string) (any, error) {
	bad := fmt.Errorf("conflict")
	for _, path := range []string{p, p + ".bazbak"} {
		st, e := os.Lstat(path)
		if e != nil || !st.Mode().IsRegular() || st.Size() > 32<<20 {
			return nil, bad
		}
	}
	b, e := os.ReadFile(p + ".bazbak")
	if e != nil || len(b) < 128 || hash(b[128:]) != string(b[64:128]) {
		return nil, bad
	}
	src := b[128:]
	current, e := os.ReadFile(p)
	h := string(b[:64])
	if e != nil || hash(current) != h {
		return nil, bad
	}
	if values == nil {
		a, z := readSlots(src, ext, true), readSlots(current, ext, true)
		if len(a) != len(z) {
			return nil, bad
		}
		var lines, translated []string
		for i, item := range a {
			if translatable(item.text) {
				lines = append(lines, item.text)
				translated = append(translated, z[i].text)
			}
		}
		test, e := patchSlots(src, ext, translated)
		if e != nil || !bytes.Equal(test, current) {
			return nil, bad
		}
		return map[string]any{"lines": lines, "values": translated, "hash": h}, nil
	}
	out, e := patchSlots(src, ext, values)
	if e != nil || expected != h || len(out) > 32<<20 || bytes.Count(src, []byte("-->")) != bytes.Count(out, []byte("-->")) {
		return nil, bad
	}
	if e = replace(p, out); e != nil {
		return nil, e
	}
	next := hash(out)
	copy(b, next)
	if e = replace(p+".bazbak", b); e != nil {
		if err := replace(p, current); err != nil {
			return nil, err
		}
		return nil, e
	}
	return map[string]string{"hash": next}, nil
}
