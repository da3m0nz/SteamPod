package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBootstrap(t *testing.T) {
	var installed bool
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			if installed {
				io.WriteString(w, `{"models":[{"name":"qwen3:4b-instruct"}]}`)
			} else {
				io.WriteString(w, `{"models":[]}`)
			}
		case "/api/pull":
			installed = true
			io.WriteString(w, `{"total":100,"completed":44}
{"status":"success"}`)
		}
	}))
	defer s.Close()
	ctx := context.Background()
	if probe(ctx, s.URL, "qwen3:4b-instruct") != "model" {
		t.Fatal("missing")
	}
	var progress event
	if pull(ctx, s.URL, "qwen3:4b-instruct", func(e event) { progress = e }) != nil || progress.Done != 44 || probe(ctx, s.URL, "qwen3:4b-instruct") != "ready" {
		t.Fatal("pull")
	}
	if probe(ctx, s.URL, "qwen3:8b") != "model" {
		t.Fatal("wrong model")
	}
}
func TestVerified(t *testing.T) {
	for _, v := range []string{"abc", "abcd", "abd", "a"} {
		var b bytes.Buffer
		e := verifiedCopy(&b, strings.NewReader(v), 3, hash([]byte("abc")), func(event) {})
		if (e == nil) != (v == "abc") {
			t.Fatal(v)
		}
	}
}
func TestBadSetup(t *testing.T) {
	req := httptest.NewRequest("POST", "/setup", strings.NewReader(`{"model":"other","start":true}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	setup(w, req)
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
