package main

import (
	"strings"
	"testing"
)

func TestMarkers(t *testing.T) {
	for name, engine := range map[string]string{"Game/UnityPlayer.dll": "Unity", "Foo/content/Paks/test.pak": "Unreal Engine", "foo.pak": "نامشخص", "Project.godot": "Godot", "Game/Script.rpyc": "Ren’Py", "www/js/rpg_core.js": "RPG Maker MV", "gameinfo.gi": "Source 2", "data.win": "GameMaker", "libcef.dll": "نامشخص"} {
		var d detection
		var g Game
		d.inspect(name)
		d.finish(&g)
		if g.Engine != engine {
			t.Error(name, g.Engine)
		}
	}
}
func TestResources(t *testing.T) {
	for ext, s := range map[string]string{
		".vtt":        "WEBVTT\n\n00:00.000 --> 00:01.123\nHello\n",
		".ssa":        "[Events]\nDialogue: 0,1,2,3,4,5,6,7,8,Hello",
		".ass":        "[Events]\nFormat: Layer, Start, Text\nDialogue: 1,2,Hello",
		".sbv":        "0:00:00.123,0:00:01.131\nHello",
		".lrc":        "[00:00.02]Hello",
		".properties": "# txt\r\nStart = Hello\r\n",
		".json":       "\ufeff{ \"key\":\"en\",\"a\":\"Hello\",\"b\":123,\"id\":\"hello\" }",
		".csv":        "key,English,fr\r\n1,\"Hello\",A\r\n2,Hello,B\r\n",
		".tsv":        "key\tde\ten\nfoo\tHallo\tHello\n",
	} {
		v := strings.Repeat("سلام ", strings.Count(s, "Hello"))
		out, err := patchSlots([]byte(s), ext, strings.Fields(v))
		if err != nil || string(out) != strings.ReplaceAll(s, "Hello", "سلام") {
			t.Error(ext, err, string(out))
		}
	}
	for _, s := range []string{"settings/en.json", "fr.srt", "Save/en.properties", "translations/en.exe"} {
		if eligible(s) {
			t.Error(s)
		}
	}
	if !eligible("localization/en-US.json") || len(slots([]byte("bad --> timing\nHello"), ".srt")) != 0 {
		t.Fatal("filter")
	}
}
