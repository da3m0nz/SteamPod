package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

type detection struct {
	engine   string
	score    int
	archives map[string]int
}

func (d *detection) inspect(rel string) {
	s := strings.ToLower(rel)
	name := filepath.Base(s)
	if d.archives == nil {
		d.archives = map[string]int{}
	}
	switch name {
	case "common.idx", "common.dat", "localizations.idx", "localizations.dat":
		d.archives[name]++
	}
	mark := func(engine string, score int) {
		if score > d.score {
			d.engine = engine
			d.score = score
		}
	}
	switch name {
	case "ue4prereqsetup_x64.exe":
		mark("Unreal Engine", 50)
	case "unityplayer.dll", "gameassembly.dll", "globalgamemanagers", "unityengine.coremodule.dll":
		mark("Unity", 90)
	case "ue4game.exe", "ue4game-win64-shipping.exe":
		mark("Unreal Engine 4", 80)
	case "unrealgame.exe", "unrealgame-win64-shipping.exe":
		mark("Unreal Engine 5", 80)
	case "project.godot", "godot.windows.opt.64.exe":
		mark("Godot", 90)
	case "rpg_core.js":
		mark("RPG Maker MV", 95)
	case "rmmz_core.js":
		mark("RPG Maker MZ", 95)
	case "game.rgss3a", "rgss301.dll":
		mark("RPG Maker VX Ace", 95)
	case "game.rgss2a":
		mark("RPG Maker VX", 95)
	case "game.rgssad":
		mark("RPG Maker XP", 95)
	case "renpy.py", "renpy.exe":
		mark("Ren’Py", 90)

	case "love.dll":
		mark("LÖVE", 90)
	case "cryengine.dll", "crysystem.dll":
		mark("CryEngine", 90)

	case "mono.game.dll", "monogame.framework.dll":
		mark("MonoGame", 85)
	case "libgdx64.dll", "gdx64.dll":
		mark("libGDX", 85)
	case "defold.exe", "game.projectc":
		mark("Defold", 85)
	case "agsgame.dat", "acsetup.cfg":
		mark("Adventure Game Studio", 65)
	case "vstdlib.dll", "gameinfo.txt":
		mark("Source", 45)
	case "gameinfo.gi":
		mark("Source 2", 85)
	case "data.win":
		mark("GameMaker", 70)

	case "fna.dll":
		mark("FNA", 70)
	case "script.rpyc", "options.rpyc":
		mark("Ren’Py", 90)
	}
	switch {

	case strings.HasSuffix(s, ".rpyc") || strings.HasSuffix(s, ".rpa"):
		mark("Ren’Py", 70)
	case strings.HasSuffix(s, ".utoc") || strings.HasSuffix(s, ".ucas") || strings.HasSuffix(s, ".uasset") || strings.HasSuffix(s, "-win64-shipping.exe") || strings.Contains(s, "content/paks/") && strings.HasSuffix(s, ".pak"):
		mark("Unreal Engine", 70)
	case strings.Contains(s, "_data/") && strings.HasSuffix(s, ".assets"):
		mark("Unity", 75)
	case strings.HasSuffix(s, ".xnb"):
		mark("XNA / MonoGame", 40)
	case strings.HasSuffix(s, ".love"):
		mark("LÖVE", 60)
	case strings.HasSuffix(name, ".bsa"):
		mark("Creation / Gamebryo", 45)
	}
}
func (d *detection) checkPCK(path string) {
	if d.score >= 90 {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	var sig [4]byte
	if _, err := io.ReadFull(f, sig[:]); err == nil && string(sig[:]) == "GDPC" {
		d.engine = "Godot"
		d.score = 90
	}
}
func (d detection) finish(g *Game) {
	g.Engine = d.engine
	if g.Engine == "" {
		g.Engine = "نامشخص"
	}
	if g.Frost {
		g.Engine = "Liquid Engine"
		g.FrostReady = len(d.archives) == 4
		for _, n := range d.archives {
			if n != 1 {
				g.FrostReady = false
			}
		}
	}
}

var locales = regexp.MustCompile(`(?i)(^|/)(locali[sz]ation|locales?|languages?|lang|i18n|translations?|l10n|strings|subtitles?)(/|$)`)
var englishFile = regexp.MustCompile(`(?i)(^|[./_ -])(english|eng|en|enus|engb|enuk|enau)([./_ -]|$)`)
var extension = regexp.MustCompile(`(?i)\.(srt|vtt|ass|ssa|lrc|sbv|json|properties|csv|tsv)$`)
var latin = regexp.MustCompile("[a-zA-Z]")
var cuePattern = regexp.MustCompile(`^(?:\d+:)?\d{2}:\d{2}[.,]\d{3}\s+-->\s+(?:\d+:)?\d{2}:\d{2}[.,]\d{3}`)
var sbvTime = regexp.MustCompile(`^\d+:\d\d:\d\d\.\d{3},\d+:\d\d:\d\d\.\d{3}$`)
var lrcTime = regexp.MustCompile(`^(?:\[\d+:\d\d(?:[.:]\d+)?\])+`)
var properties = regexp.MustCompile(`^[\w.-]+\s*[=:]\s*`)
var ignoredKey = regexp.MustCompile(`(?i)^(id|lang|locale|language|code|font|path|version|url|author|encoding|direction|file|icon|key)$`)
var markup = regexp.MustCompile(`<[^>]*>|\{[^}]*\}|\\[Nnh]|%[dsif]`)

func eligible(s string) bool {
	if !extension.MatchString(s) {
		return false
	}
	switch strings.ToLower(filepath.Ext(s)) {
	case ".csv", ".tsv":
		return locales.MatchString(s)
	case ".json", ".properties":
		return locales.MatchString(s) && englishFile.MatchString(s)
	}
	return englishFile.MatchString(s)
}

type slot struct {
	start, end int
	text       string
}

func translatable(text string) bool {
	return len(text) < 16000 && latin.MatchString(markup.ReplaceAllString(text, "")) && !strings.ContainsAny(text, "\r\n") && !strings.Contains(text, "://")
}
func slots(b []byte, ext string) []slot { return readSlots(b, ext, false) }
func readSlots(b []byte, ext string, all bool) []slot {
	if len(b) > 32<<20 || (!all && len(b) > 8<<20) || !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return nil
	}
	off := 0
	if bytes.HasPrefix(b, []byte{239, 187, 191}) {
		off = 3
	}
	var out []slot
	add := func(start, end int, text string) {
		if all || translatable(text) {
			out = append(out, slot{start, end, text})
		}
	}
	switch ext {
	case ".json":
		if !json.Valid(b[off:]) {
			return nil
		}
		dec := json.NewDecoder(bytes.NewReader(b[off:]))
		first, e := dec.Token()
		if e != nil || first != json.Delim('{') {
			return nil
		}
		for dec.More() {
			k, e := dec.Token()
			if e != nil {
				return nil
			}
			var raw json.RawMessage
			if dec.Decode(&raw) != nil {
				return nil
			}
			if len(raw) == 0 || raw[0] != '"' || ignoredKey.MatchString(k.(string)) {
				continue
			}
			var text string
			if json.Unmarshal(raw, &text) != nil {
				return nil
			}
			end := off + int(dec.InputOffset())
			add(end-len(raw), end, text)
		}
	case ".csv", ".tsv":
		r := csv.NewReader(bytes.NewReader(b[off:]))
		if ext == ".tsv" {
			r.Comma = '\t'
		}
		headers, e := r.Read()
		if e != nil {
			return nil
		}
		col := -1
		for i, h := range headers {
			switch strings.ToLower(strings.TrimSpace(h)) {
			case "en", "english", "en_us", "en-us", "en-gb", "en_gb":
				if col != -1 {
					return nil
				}
				col = i
			}
		}
		if col < 1 {
			return nil
		}
		base := off
		off = base + int(r.InputOffset())
		for {
			row, e := r.Read()
			if e == io.EOF {
				break
			}
			if e != nil {
				return nil
			}
			line := base + int(r.InputOffset())
			raw := bytes.TrimRight(b[off:line], "\r\n")
			if bytes.ContainsAny(raw, "\r\n") {
				return nil
			}
			_, column := r.FieldPos(col)
			start := off + column - 1
			end := start + len(row[col])
			if start < off+len(raw) && b[start] == '"' {
				end += 2 + strings.Count(row[col], "\"")
			}
			if end > off+len(raw) {
				return nil
			}
			add(start, end, row[col])
			off = line
		}
	default:
		cue := false
		fields := 10
		events := false
		for off < len(b) {
			n := bytes.IndexByte(b[off:], '\n')
			if n < 0 {
				n = len(b) - off
			}
			line := string(b[off : off+n])
			base := off
			off += n + 1
			t := strings.TrimSpace(line)
			if t == "" {
				cue = false
				continue
			}
			start := base + strings.Index(line, t)
			skip := 0
			switch ext {
			case ".ass", ".ssa":
				low := strings.ToLower(t)
				if strings.HasPrefix(low, "[") {
					events = low == "[events]"
					continue
				}
				if !events {
					continue
				}
				if strings.HasPrefix(low, "format:") {
					if !strings.HasSuffix(low, ", text") && !strings.HasSuffix(low, ",text") {
						return nil
					}
					fields = 1 + strings.Count(t, ",")
					continue
				}
				if !strings.HasPrefix(low, "dialogue:") || fields < 3 {
					continue
				}
				parts := strings.SplitN(t, ",", fields)
				if len(parts) != fields {
					return nil
				}
				skip = len(t) - len(parts[fields-1])
			case ".properties":
				skip = len(properties.FindString(t))
				if skip == 0 || ignoredKey.MatchString(strings.TrimRight(t[:skip], " :=\t")) {
					continue
				}
				if strings.Contains(t, "\\") {
					return nil
				}
			case ".lrc":
				skip = len(lrcTime.FindString(t))
				if skip == 0 {
					continue
				}
			case ".srt", ".vtt", ".sbv":
				if (ext == ".sbv" && sbvTime.MatchString(t)) || (ext != ".sbv" && cuePattern.MatchString(t)) {
					cue = true
					continue
				}
				if !cue {
					continue
				}
			default:
				return nil
			}
			val := strings.TrimSpace(t[skip:])
			start += skip + strings.Index(t[skip:], val)
			add(start, start+len(val), val)
		}
	}
	return out
}
func available(path, ext string) bool {
	b, e := os.ReadFile(path)
	return e == nil && len(slots(b, ext)) > 0
}
func patchSlots(src []byte, ext string, values []string) ([]byte, error) {
	parts := slots(src, ext)
	bad := errors.New("invalid translation")
	if len(parts) == 0 || len(parts) != len(values) {
		return nil, bad
	}
	var out bytes.Buffer
	pos := 0
	for i, p := range parts {
		v := values[i]
		if ext == ".properties" && strings.Contains(v, "\\") {
			return nil, bad
		}
		if strings.TrimSpace(v) == "" || strings.ContainsAny(v, "\r\n\x00") || p.start < pos {
			return nil, bad
		}
		out.Write(src[pos:p.start])
		switch ext {
		case ".json":
			quoted, _ := json.Marshal(v)
			out.Write(quoted)
		case ".csv", ".tsv":
			if strings.ContainsAny(v, ",\t\"") || src[p.start] == '"' {
				v = "\"" + strings.ReplaceAll(v, "\"", "\"\"") + "\""
			}
			out.WriteString(v)
		default:
			out.WriteString(v)
		}
		pos = p.end
	}
	out.Write(src[pos:])
	return out.Bytes(), nil
}
