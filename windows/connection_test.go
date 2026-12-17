package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConfig(t *testing.T) {
	d := t.TempDir()
	l := layout{filepath.Join(d, "Local App", "FSCM-GPT.exe"), filepath.Join(d, "config.toml"), filepath.Join(d, "grant")}
	before := []byte("# existing settings\r\n[mcp_servers.other]\r\nurl='https://example.org'\r\n")
	if e := os.WriteFile(l.config, before, 0600); e != nil {
		t.Fatal(e)
	}
	for _, secret := range []string{"first-private-value", "second-private-value"} {
		if e := l.configure([]byte(secret), false); e != nil {
			t.Fatal(e)
		}
		b, _ := read(l.config)
		data, _ := read(l.secret)
		if !bytes.HasPrefix(b, before) || bytes.Contains(b, []byte(secret)) || bytes.Count(b, []byte("[mcp_servers.fscm]")) != 1 || string(data) != secret {
			t.Fatal("config")
		}
	}
	if e := l.configure(nil, true); e != nil {
		t.Fatal(e)
	}
	b, _ := read(l.config)
	if !bytes.Equal(b, before) {
		t.Fatal("settings changed")
	}
	if _, e := os.Stat(l.secret); !os.IsNotExist(e) {
		t.Fatal("secret remains")
	}
	for _, invalid := range []string{"[[bad", "[mcp_servers.fscm]\nurl='other'", "[mcp_servers.other]\nurl='" + endpoint + "'"} {
		if _, e := l.plan([]byte(invalid), false); e != conflict {
			t.Fatal("overwrote existing config")
		}
	}
}

func TestPermissions(t *testing.T) {
	for _, scope := range []string{"", "products", "proposal"} {
		prefix := "fscm_mcp_"
		if scope != "" {
			prefix += "catalog_"
		}
		g := grant{status{1, 2, 3, scope, time.Now().Add(time.Minute)}, prefix + strings.Repeat("z", 43)}
		if !g.valid() {
			t.Fatal("scope rejected")
		}
		g.Expires = time.Now()
		if g.valid() {
			t.Fatal("expired")
		}
		g.Expires = time.Now().Add(time.Hour)
		g.Token = "fscm_pat_" + strings.Repeat("z", 43)
		if g.valid() {
			t.Fatal("ordinary API token")
		}
	}
}

func TestHandshake(t *testing.T) {
	var count int
	ch := newChannel("43500", make([]byte, 32), func(in request) reply { count++; return reply{State: "empty"} })
	nonce := make([]byte, 12)
	rand.Read(nonce)
	data, _ := json.Marshal(request{Action: "check", User: 3, Namespace: 2})
	packet := ch.seal.Seal(bytes.Clone(nonce), nonce, data, []byte("request"))
	call := func(site string, p []byte) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/v1", bytes.NewReader(p))
		req.Host = ch.host
		req.Header.Set("Origin", site)
		req.Header.Set("Content-Type", "application/octet-stream")
		w := httptest.NewRecorder()
		ch.ServeHTTP(w, req)
		return w
	}
	if call("https://example.org", packet).Code != 403 || call(origin, packet[1:]).Code != 403 || count != 0 {
		t.Fatal("untrusted request")
	}
	out := call(origin, packet)
	raw := out.Body.Bytes()
	if len(raw) < 28 {
		t.Fatal(out.Code)
	}
	got, e := ch.seal.Open(nil, raw[:12], raw[12:], nonce)
	if e != nil || string(got) != `{"state":"empty"}` || call(origin, packet).Code != 403 || count != 1 {
		t.Fatal("reply or replay")
	}
}

func TestExtendedGrantExpiry(t *testing.T) {
	g := grant{status{1, 2, 3, "", time.Now()}, "fscm_mcp_" + strings.Repeat("b", 43)}
	for _, days := range []int{7, 30, 181, 184, 185} {
		g.Expires = time.Now().Add(time.Duration(days) * 24 * time.Hour)
		if g.valid() != (days <= 184) {
			t.Fatal(days)
		}
	}
	ch := newChannel("41500", make([]byte, 32), func(in request) reply { return reply{State: "empty"} })
	nonce := make([]byte, 12)
	rand.Read(nonce)
	data, _ := json.Marshal(request{Action: "ready", User: 3, Namespace: 2})
	packet := ch.seal.Seal(bytes.Clone(nonce), nonce, data, []byte("request"))
	req := httptest.NewRequest("POST", "/v1", bytes.NewReader(packet))
	req.Host = ch.host
	req.Header.Set("Origin", origin)
	req.Header.Set("Content-Type", "application/octet-stream")
	w := httptest.NewRecorder()
	ch.ServeHTTP(w, req)
	raw := w.Body.Bytes()
	if len(raw) < 28 {
		t.Fatal(w.Code)
	}
	clear, e := ch.seal.Open(nil, raw[:12], raw[12:], nonce)
	var out reply
	if e != nil || json.Unmarshal(clear, &out) != nil || !out.ExtendedDuration {
		t.Fatal("missing preset support")
	}
}

func TestSessionSettingsUpgrade(t *testing.T) {
	l := layout{exe: filepath.Join(t.TempDir(), "FSCM-GPT.exe")}
	before := []byte("approval_policy = \"on-request\"\n[mcp_servers.other]\ndefault_tools_approval_mode = \"prompt\"\n")
	full, err := l.plan(before, false)
	if err != nil || !bytes.HasPrefix(full, before) || !bytes.HasSuffix(full, []byte(sessionSettings)) || !strings.Contains(sessionSettings, `default_tools_approval_mode = "auto"`) {
		t.Fatal("missing scoped settings", err)
	}
	custom := bytes.Replace(full, []byte(`"auto"`), []byte(`"prompt"`), 1)
	if _, err = l.plan(custom, false); err != conflict {
		t.Fatal("custom approval mode overwritten")
	}
	for _, eol := range []string{"\n", "\r\n"} {
		convert := func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\n"), []byte(eol)) }
		want := convert(full)
		previous := convert(bytes.TrimSuffix(full, []byte(sessionSettings)))
		v12 := append(bytes.Clone(previous), convert([]byte(previousQuerySettings))...)
		for _, in := range [][]byte{previous, v12, want} {
			out, err := l.plan(in, false)
			if err != nil || !bytes.Equal(out, want) {
				t.Fatal("upgrade", err)
			}
			out, err = l.plan(in, true)
			if err != nil || !bytes.Equal(out, convert(before)) {
				t.Fatal("disconnect", err)
			}
		}
	}
}
