package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

const origin = "https://fscm.freeb.vip"
const endpoint = origin + "/api/mcp"
const portal = origin + "/user-center?tab=api-tokens&connect=codex"

type status struct {
	ID        int64     `json:"token_id"`
	User      int64     `json:"user_id"`
	Namespace int64     `json:"namespace_id"`
	Scope     string    `json:"scope"`
	Expires   time.Time `json:"expires_at"`
}
type grant struct {
	status
	Token string `json:"token"`
}

var tokenPattern = regexp.MustCompile("^fscm_mcp_(catalog_)?[A-Za-z0-9_-]{43}$")

// Six calendar months span at most 184 days. The server calculates the
// calendar deadline from issuance, and verify compares that exact instant.
const maxGrantAge = 184 * 24 * time.Hour

func (g grant) valid() bool {
	now := time.Now()
	return g.ID > 0 && g.User > 0 && g.Namespace > 0 && g.Expires.After(now) && !g.Expires.After(now.Add(maxGrantAge)) &&
		tokenPattern.MatchString(g.Token) && (g.Scope == "" || g.Scope == "products" || g.Scope == "proposal") &&
		strings.HasPrefix(g.Token, "fscm_mcp_catalog_") == (g.Scope != "")
}

func (g grant) headers() map[string]string {
	return map[string]string{"Authorization": "Bearer " + g.Token, "X-Namespace-ID": strconv.FormatInt(g.Namespace, 10)}
}

var errAccess = errors.New("授权无效或已过期，请重新连接")
var errNetwork = errors.New("无法验证 FSCM 授权，请检查网络后重试")

func (g grant) verify() error {
	if !g.valid() {
		return errAccess
	}
	c, e := lookup(g.headers())
	if e != nil {
		return e
	}
	if c.ID != g.ID || c.Namespace != g.Namespace || c.User != g.User || c.Scope != g.Scope || c.Expires.Unix() != g.Expires.Unix() {
		return errAccess
	}
	return nil
}

func lookup(headers map[string]string) (status, error) {
	client := &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"system_context","arguments":{}}}`))
	if err != nil {
		return status{}, errNetwork
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	res, err := client.Do(req)
	if err != nil {
		return status{}, errNetwork
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return status{}, errAccess
	}
	if res.StatusCode != 200 {
		return status{}, errNetwork
	}
	var rpc struct {
		Result struct {
			Context struct {
				status
				OK bool `json:"authenticated"`
			} `json:"structuredContent"`
		} `json:"result"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&rpc) != nil {
		return status{}, errNetwork
	}
	c := rpc.Result.Context
	if !c.OK || c.ID <= 0 {
		return status{}, errAccess
	}
	return c.status, nil
}

var conflict = errors.New("Codex 已有其他 FSCM 配置或配置文件有误，已保留原设置。请联系管理员检查")
var errWrite = errors.New("无法保存本机设置，请确认 Codex 配置目录可写后重试")

type layout struct{ exe, config, secret string }

// Codex auto offers "Allow for this session" for the same MCP tool.
// Preserve user policies and the shell settings outside our exact block.
const sessionSettings = "default_tools_approval_mode = \"auto\"\nstartup_timeout_sec = 30\n"
const previousQuerySettings = "default_tools_approval_mode = \"writes\"\nstartup_timeout_sec = 30\n"

// Only touch our exact block. Keep comments, other servers and user-defined TOML intact.
func (l layout) plan(before []byte, remove bool) ([]byte, error) {
	path := filepath.ToSlash(l.exe)
	if strings.ContainsAny(path, "\"'\r\n$`&|<>%;!^()") {
		return nil, conflict
	}
	cmd := "\"" + path + "\" --headers"
	quoted, _ := json.Marshal(cmd)
	previous := []byte("\n# FSCM GPT Connect\n[mcp_servers.fscm]\nurl = \"" + endpoint + "\"\nhttp_headers_helper = " + string(quoted) + "\ntool_timeout_sec = 120\n")
	block := append(bytes.Clone(previous), sessionSettings...)
	var cfg struct {
		Servers map[string]map[string]any `toml:"mcp_servers"`
	}
	if toml.Unmarshal(bytes.TrimPrefix(before, []byte{239, 187, 191}), &cfg) != nil {
		return nil, conflict
	}
	for name, s := range cfg.Servers {
		if name != "fscm" && s["url"] == endpoint {
			return nil, conflict
		}
	}
	if s, ok := cfg.Servers["fscm"]; ok {
		expected := map[string]any{"url": endpoint, "http_headers_helper": cmd, "tool_timeout_sec": int64(120)}
		installed := previous
		if !reflect.DeepEqual(s, expected) {
			expected["default_tools_approval_mode"] = "auto"
			expected["startup_timeout_sec"] = int64(30)
			installed = block
			if s["default_tools_approval_mode"] == "writes" {
				expected["default_tools_approval_mode"] = "writes"
				installed = append(bytes.Clone(previous), previousQuerySettings...)
			}
			if !reflect.DeepEqual(s, expected) {
				return nil, conflict
			}
		}
		if !bytes.Contains(before, installed) {
			installed = bytes.ReplaceAll(installed, []byte("\n"), []byte("\r\n"))
			if !bytes.Contains(before, installed) {
				return nil, conflict
			}
			block = bytes.ReplaceAll(block, []byte("\n"), []byte("\r\n"))
		}
		if remove {
			block = nil
		}
		return bytes.Replace(before, installed, block, 1), nil
	}
	if remove {
		return before, nil
	}
	next := append(bytes.Clone(before), block...)
	var check map[string]any
	if toml.Unmarshal(bytes.TrimPrefix(next, []byte{239, 187, 191}), &check) != nil {
		return nil, conflict
	}
	return next, nil
}

func read(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errWrite
	}
	return data, nil
}

func replace(path string, data []byte) error {
	if os.MkdirAll(filepath.Dir(path), 0700) != nil {
		return errWrite
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".fscm-*")
	if e != nil {
		return errWrite
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	if f.Close() != nil || e != nil || os.Rename(f.Name(), path) != nil {
		return errWrite
	}
	return nil
}

func (l layout) configure(data []byte, remove bool) error {
	before, e := read(l.config)
	if e != nil {
		return e
	}
	next, e := l.plan(before, remove)
	if e != nil {
		return e
	}
	old, e := read(l.secret)
	if e != nil {
		return e
	}
	if remove {
		if len(old) > 0 && os.Remove(l.secret) != nil {
			return errWrite
		}
	} else if replace(l.secret, data) != nil {
		return errWrite
	}
	if !bytes.Equal(next, before) {
		now, e := read(l.config)
		if e != nil || !bytes.Equal(now, before) || replace(l.config, next) != nil {
			if len(old) > 0 {
				_ = replace(l.secret, old)
			} else {
				_ = os.Remove(l.secret)
			}
			return errWrite
		}
	}
	return nil
}
