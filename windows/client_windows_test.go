package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWindowsStorage(t *testing.T) {
	d := t.TempDir()
	l := layout{filepath.Join(d, "FSCM-GPT.exe"), filepath.Join(d, "config.toml"), filepath.Join(d, "access.dpapi")}
	g := grant{status{7, 10, 11, "products", time.Now().Add(time.Hour)}, "fscm_mcp_catalog_" + strings.Repeat("a", 43)}
	data, _ := json.Marshal(g)
	enc, e := protect(data, false)
	if e != nil || bytes.Contains(enc, []byte(g.Token)) {
		t.Fatal("encryption")
	}
	if e = l.configure(enc, false); e != nil {
		t.Fatal(e)
	}
	loaded, e := l.load()
	if e != nil || loaded.Token != g.Token || !loaded.valid() {
		t.Fatal("roundtrip")
	}
	if l.handle(request{Action: "ready", User: 10, Namespace: 12}).Error == "" {
		t.Fatal("namespace")
	}
	if l.handle(request{Action: "disconnect", User: 9, Namespace: 11, Grant: g}).Error == "" {
		t.Fatal("foreign user")
	}
	if l.handle(request{Action: "disconnect", User: 10, Namespace: 11, Grant: g}).State != "disconnected" {
		t.Fatal("disconnect")
	}
}

type testTransport struct {
	want grant
	t    *testing.T
}

func (tr testTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.String() != endpoint || r.Header.Get("Authorization") != "Bearer "+tr.want.Token || r.Header.Get("X-Namespace-ID") != "11" {
		tr.t.Fatal("wrong destination or authorization")
	}
	body, _ := json.Marshal(map[string]any{"result": map[string]any{"structuredContent": struct {
		status
		OK bool `json:"authenticated"`
	}{tr.want.status, true}}})
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(body))}, nil
}
func TestConnectAndUpgrade(t *testing.T) {
	d := t.TempDir()
	l := layout{filepath.Join(d, "FSCM-GPT.exe"), filepath.Join(d, "config.toml"), filepath.Join(d, "access.dpapi")}
	g := grant{status{7, 10, 11, "", time.Now().Add(time.Hour)}, "fscm_mcp_" + strings.Repeat("b", 43)}
	old := http.DefaultTransport
	http.DefaultTransport = testTransport{g, t}
	defer func() { http.DefaultTransport = old }()
	before := []byte("# preserve\n")
	if e := os.WriteFile(l.config, before, 0600); e != nil {
		t.Fatal(e)
	}
	in := request{Action: "connect", User: 10, Namespace: 11, Grant: g}
	if out := l.handle(in); out.State != "verified" {
		t.Fatal(out.Error)
	}
	if l.handle(in).Error == "" {
		t.Fatal("concurrent update")
	}
	in.Action = "check"
	if l.handle(in).State != "verified" {
		t.Fatal("verification")
	}
	secret, _ := read(l.secret)
	current, _ := read(l.config)
	if replace(l.config, bytes.Replace(current, []byte(sessionSettings), []byte(previousQuerySettings), 1)) != nil || !l.upgrade() || !l.upgrade() {
		t.Fatal("managed connection upgrade")
	}
	config, _ := read(l.config)
	after, _ := read(l.secret)
	if len(secret) == 0 || !bytes.Equal(secret, after) || !bytes.Equal(config, current) {
		t.Fatal("upgrade changed the grant or other settings")
	}
	if e := l.configure(nil, true); e != nil {
		t.Fatal(e)
	}
	legacy := append(before, []byte(`
# FSCM Local MCP
[mcp_servers.fscm]
url = "https://fscm.freeb.vip/api/mcp"
http_headers_helper = "C:/Python/python.exe -I -S -B C:/FSCM-Codex/fscm_headers.py --headers"
tool_timeout_sec = 120
`)...)
	if !legacyBlock.Match(legacy) {
		t.Fatal("original helper")
	}
	if !legacyBlock.Match(append(bytes.Clone(legacy), []byte("default_tools_approval_mode = \"writes\"\n")...)) {
		t.Fatal("legacy query mode")
	}
	legacy = append(legacy, []byte("default_tools_approval_mode = \"auto\"\n")...)
	path := filepath.Join(d, "legacy")
	raw, _ := json.Marshal(map[string]any{"url": endpoint, "headers": g.headers()})
	blob, _ := protect(raw, false)
	if replace(path, blob) != nil || replace(l.config, legacy) != nil {
		t.Fatal("fixture")
	}
	if e := l.importLegacy(legacy, path); e != nil {
		t.Fatal(e)
	}
	if l.handle(in).State != "verified" {
		t.Fatal("upgrade")
	}
	b, _ := read(l.config)
	if !bytes.HasPrefix(b, before) || bytes.Contains(b, []byte(g.Token)) || bytes.Contains(b, []byte("python.exe")) {
		t.Fatal("legacy block")
	}
}
