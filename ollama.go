package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const localAPI = "http://127.0.0.1:11434"
const setupURL = "https://github.com/ollama/ollama/releases/download/v0.40.25/OllamaSetup.exe"
const setupSHA = "60604424688d1f4faf091db6fc83b7c995124f2f5880ef49385108cd8fad2489"
const setupSize = 2108669680

var setupLock sync.Mutex
var models = map[string]bool{"translategemma:4b": true, "qwen3:1.7b": true, "qwen3:4b-instruct": true, "qwen3:8b": true}
var localHTTP = &http.Client{Transport: &http.Transport{}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type event struct {
	State       string
	Done, Total int64
	Detail      string
}
type emit func(event)

func binaryPath() string {
	for _, base := range []string{os.Getenv("LOCALAPPDATA"), os.Getenv("ProgramFiles")} {
		if !filepath.IsAbs(base) {
			continue
		}
		for _, sub := range []string{"Programs", ""} {
			p := filepath.Join(base, sub, "Ollama", "ollama.exe")
			if info, e := os.Stat(p); e == nil && info.Mode().IsRegular() {
				return p
			}
		}
	}
	if p, e := exec.LookPath("ollama.exe"); e == nil && filepath.IsAbs(p) {
		return p
	}
	return ""
}
func probe(ctx context.Context, base, model string) string {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", base+"/api/tags", nil)
	r, e := localHTTP.Do(req)
	if e != nil {
		return "offline"
	}
	defer r.Body.Close()
	var data struct {
		Models []struct{ Name, Model string }
	}
	if r.StatusCode != 200 || json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&data) != nil || data.Models == nil {
		return "conflict"
	}
	for _, m := range data.Models {
		if m.Name == model || m.Model == model {
			return "ready"
		}
	}
	return "model"
}
func verifiedCopy(dst io.Writer, src io.Reader, size int64, expected string, send emit) error {
	h := sha256.New()
	w := io.MultiWriter(dst, h)
	var n int64
	last := time.Time{}
	buf := make([]byte, 256*1024)
	for n <= size {
		k, e := src.Read(buf)
		if k > 0 {
			if _, err := w.Write(buf[:k]); err != nil {
				return err
			}
			n += int64(k)
			if time.Since(last) > 250*time.Millisecond {
				send(event{State: "download", Done: n, Total: size})
				last = time.Now()
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
	}
	if n != size || fmt.Sprintf("%x", h.Sum(nil)) != expected {
		return errors.New("فایل نصب ناقص است یا با نسخهٔ رسمی مطابقت ندارد. اجرا نشد.")
	}
	return nil
}
func install(ctx context.Context, send emit) error {
	send(event{State: "download", Total: setupSize})
	client := http.Client{Timeout: 3 * time.Hour, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 6 || r.URL.Scheme != "https" || !(r.URL.Hostname() == "github.com" || strings.HasSuffix(r.URL.Hostname(), ".githubusercontent.com")) {
			return errors.New("redirect")
		}
		return nil
	}}
	req, _ := http.NewRequestWithContext(ctx, "GET", setupURL, nil)
	r, e := client.Do(req)
	if e != nil {
		return errors.New("اتصال به گیت‌هاب برای دریافت Ollama برقرار نشد.")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("دانلود Ollama ناموفق بود (%d)", r.StatusCode)
	}
	dir, e := os.MkdirTemp("", "SteamPod-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	p := filepath.Join(dir, "OllamaSetup.exe")
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	e = verifiedCopy(f, r.Body, setupSize, setupSHA, send)
	end := f.Close()
	if e != nil {
		return e
	}
	if end != nil {
		return end
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	send(event{State: "install"})
	cmd := exec.Command(p, "/VERYSILENT", "/SUPPRESSMSGBOXES", "/NORESTART", "/SP-")
	cmd.Dir = dir
	if e = cmd.Run(); e != nil {
		return fmt.Errorf("نصب Ollama انجام نشد. فضای دیسک و مجوز ویندوز را بررسی کن (%v)", e)
	}
	return nil
}
func pull(ctx context.Context, base, model string, send emit) error {
	payload, _ := json.Marshal(map[string]any{"model": model, "stream": true})
	req, _ := http.NewRequestWithContext(ctx, "POST", base+"/api/pull", strings.NewReader(string(payload)))
	req.Header.Set("Content-Type", "application/json")
	r, e := localHTTP.Do(req)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	var prev time.Time
	for {
		var p struct {
			Status, Error    string
			Completed, Total int64
		}
		if dec.Decode(&p) != nil {
			return errors.New("دانلود مدل قطع شد. دوباره تلاش کن.")
		}
		if p.Error != "" {
			return errors.New(p.Error)
		}
		if r.StatusCode != 200 {
			return errors.New("دانلود مدل ناموفق بود")
		}
		if p.Status == "success" {
			return nil
		}
		if time.Since(prev) > 250*time.Millisecond {
			send(event{State: "pull", Done: p.Completed, Total: p.Total})
			prev = time.Now()
		}
	}
}
func setup(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Model string
		Start bool
	}
	if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(io.LimitReader(r.Body, 512)).Decode(&q) != nil || !models[q.Model] {
		http.Error(w, "invalid", 400)
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	send := func(v event) {
		json.NewEncoder(w).Encode(v)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}
	state := func(s string) { send(event{State: s}) }
	fail := func(e error) { send(event{State: "error", Detail: e.Error()}) }
	if !setupLock.TryLock() {
		state("busy")
		return
	}
	defer setupLock.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Hour)
	defer cancel()
	s := probe(ctx, localAPI, q.Model)
	if s == "offline" && binaryPath() == "" {
		s = "missing"
	}
	if !q.Start || s == "ready" || s == "conflict" {
		state(s)
		return
	}
	if s == "missing" {
		if e := install(ctx, send); e != nil {
			fail(e)
			return
		}
		s = probe(ctx, localAPI, q.Model)
	}
	if s == "offline" {
		state("start")
		p := binaryPath()
		if p == "" {
			fail(errors.New("مسیر Ollama پس از نصب پیدا نشد."))
			return
		}
		cmd := exec.Command(p, "serve")
		cmd.Dir = filepath.Dir(p)
		cmd.Env = append(os.Environ(), "OLLAMA_HOST=127.0.0.1:11434", "OLLAMA_NO_CLOUD=1")
		if e := cmd.Start(); e != nil {
			fail(e)
			return
		}
		go cmd.Wait()
		for i := 0; i < 60 && ctx.Err() == nil; i++ {
			time.Sleep(time.Second)
			s = probe(ctx, localAPI, q.Model)
			if s != "offline" {
				break
			}
		}
	}
	if s == "model" {
		state("pull")
		if e := pull(ctx, localAPI, q.Model, send); e != nil {
			fail(e)
			return
		}
		s = probe(ctx, localAPI, q.Model)
	}
	if s != "ready" {
		fail(errors.New("Ollama یا مدل آماده نشد. وضعیت سرویس محلی را بررسی کن."))
		return
	}
	state("ready")
}
