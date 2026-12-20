package main

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"
)

func TestHardware(t *testing.T) {
	for _, test := range []struct {
		ram, vram int
		want      string
	}{{32, 4096, "qwen3:4b-instruct"}, {32, 4040, "qwen3:4b-instruct"}, {32, 8192, "qwen3:8b"}, {8, 0, "qwen3:1.7b"}, {16, 0, "qwen3:4b-instruct"}, {0, 0, "qwen3:1.7b"}} {
		if got := recommend(test.ram, test.vram); got != test.want {
			t.Fatalf("unexpected model %v: %s", test, got)
		}
	}
	var pairs [][]string
	if json.Unmarshal(samples, &pairs) != nil || len(pairs) != 12 {
		t.Fatal("benchmark samples")
	}
	for _, p := range pairs {
		if len(p) != 2 || strings.TrimSpace(p[0]) == "" {
			t.Fatal(p)
		}
	}
	if runtime.GOOS == "windows" {
		h := detectHardware()
		t.Logf("Windows probe: %+v", h)
		if h.RAM <= 0 {
			t.Fatal("RAM unavailable")
		}
	}
}
