package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func protect(data []byte, decrypt bool) ([]byte, error) {
	if len(data) == 0 || len(data) > 16384 {
		return nil, errAccess
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if decrypt {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		return nil, errWrite
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	plaintext := unsafe.Slice(out.Data, out.Size)
	defer clear(plaintext)
	return bytes.Clone(plaintext), nil
}

func paths() layout {
	local := os.Getenv("LOCALAPPDATA")
	home := os.Getenv("CODEX_HOME")
	if home == "" {
		user, _ := os.UserHomeDir()
		home = filepath.Join(user, ".codex")
	}
	if !filepath.IsAbs(local) || !filepath.IsAbs(home) || strings.HasPrefix(local, `\\`) {
		os.Exit(1)
	}
	return layout{filepath.Join(local, "Programs", "FSCM-GPT", "FSCM-GPT.exe"), filepath.Join(home, "config.toml"), filepath.Join(local, "FSCM-GPT", "access.dpapi")}
}

func (l layout) load() (grant, error) {
	var g grant
	data, e := read(l.secret)
	if e != nil || len(data) == 0 {
		return g, e
	}
	raw, e := protect(data, true)
	if e != nil {
		return g, e
	}
	defer clear(raw)
	if json.Unmarshal(raw, &g) != nil {
		return grant{}, errAccess
	}
	return g, nil
}

func (l layout) headers() int {
	if typ, e := windows.GetFileType(windows.Handle(os.Stdout.Fd())); e != nil || typ != windows.FILE_TYPE_PIPE {
		return 1
	}
	g, e := l.load()
	if e != nil || !g.valid() {
		return 1
	}
	if json.NewEncoder(os.Stdout).Encode(g.headers()) != nil {
		return 1
	}
	return 0
}

func (l layout) hasCodex() bool {
	if _, err := exec.LookPath("codex"); err == nil {
		return true
	}
	if _, err := os.Stat(l.config); err == nil {
		return true
	}
	for _, p := range []string{`Microsoft\WindowsApps\codex.exe`, `OpenAI\Codex\bin\*\codex.exe`, `Packages\OpenAI.Codex_*`} {
		if matches, _ := filepath.Glob(filepath.Join(os.Getenv("LOCALAPPDATA"), p)); len(matches) > 0 {
			return true
		}
	}
	return false
}

func (l layout) handle(in request) reply {
	if in.Action == "connect" || in.Action == "disconnect" {
		lock, e := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(`Local\FSCM-GPT-Connect-v1`))
		if e != nil {
			return reply{Error: "本机正在连接，请稍后再试"}
		}
		defer windows.CloseHandle(lock)
	}
	g, e := l.load()
	if in.Action == "connect" && in.Previous != g.ID {
		return reply{Error: "本机授权已变化，请重新连接"}
	}
	if e != nil {
		return reply{Error: e.Error()}
	}
	if g.ID != 0 && (g.User != in.User || g.Namespace != in.Namespace) {
		return reply{Error: "本机已连接其他账号或工作空间。请在原账号断开，或从 Windows 开始菜单打开 FSCM GPT 清除本机连接。"}
	}
	if in.Action == "disconnect" {
		if g.ID != 0 && in.Grant.ID == g.ID {
			if e := l.configure(nil, true); e != nil {
				return reply{Error: e.Error()}
			}
		} else if g.ID != 0 {
			return reply{Error: "连接已改变，请重新检查"}
		}
		return reply{State: "disconnected"}
	}
	if !l.hasCodex() {
		return reply{Error: "未检测到 Codex。请安装并登录 Windows 版 Codex，打开一次后重试。"}
	}
	before, e := read(l.config)
	if e != nil {
		return reply{Error: e.Error()}
	}
	next, e := l.plan(before, false)
	if e != nil {
		return reply{Error: e.Error()}
	}
	switch in.Action {
	case "ready", "check":
		if g.ID == 0 {
			return reply{State: "empty"}
		}
		state := "saved"
		if in.Action == "check" {
			if !bytes.Equal(before, next) {
				return reply{State: "missing", Info: &g.status}
			}
			if err := g.verify(); err != nil {
				return reply{Info: &g.status, Error: err.Error()}
			}
			state = "verified"
		}
		return reply{State: state, Info: &g.status}
	case "connect":
		newGrant := in.Grant
		if newGrant.User != in.User || newGrant.Namespace != in.Namespace {
			return reply{Error: errAccess.Error()}
		}
		if e := newGrant.verify(); e != nil {
			return reply{Error: e.Error()}
		}
		raw, _ := json.Marshal(newGrant)
		encrypted, e := protect(raw, false)
		clear(raw)
		if e != nil {
			return reply{Error: e.Error()}
		}
		if e = l.configure(encrypted, false); e != nil {
			return reply{Error: e.Error()}
		}
		return reply{State: "verified", Info: &newGrant.status}
	}
	return reply{Error: errAccess.Error()}
}

func message(s string, buttons uint32) int32 {
	text, _ := windows.UTF16PtrFromString(s)
	title, _ := windows.UTF16PtrFromString("FSCM · 连接本机 GPT")
	id, _ := windows.MessageBox(0, text, title, buttons|windows.MB_SETFOREGROUND|windows.MB_ICONINFORMATION)
	return id
}

func openPortal() {
	uri, _ := windows.UTF16PtrFromString(portal)
	if windows.ShellExecute(0, nil, uri, nil, nil, windows.SW_SHOWNORMAL) != nil {
		message("请登录 FSCM，进入个人中心 → 连接本机 GPT。", 0)
	}
}

const protocol = `Software\Classes\fscm-gpt`
const uninstall = `Software\Microsoft\Windows\CurrentVersion\Uninstall\FSCM-GPT`

func (l layout) install(src string) error {
	data, e := os.ReadFile(src)
	if e != nil {
		return errWrite
	}
	if !strings.EqualFold(src, l.exe) {
		old, e := read(l.exe)
		if e != nil {
			return e
		}
		if !bytes.Equal(old, data) && replace(l.exe, data) != nil {
			return errWrite
		}
	}
	for key, values := range map[string]map[string]string{
		protocol:                         {"": "URL:FSCM GPT", "URL Protocol": ""},
		protocol + `\shell\open\command`: {"": `"` + l.exe + `" "%1"`},
		uninstall:                        {"DisplayName": "FSCM GPT", "DisplayVersion": "1.3.0", "Publisher": "FSCM", "UninstallString": `"` + l.exe + `" --uninstall`},
	} {
		k, _, err := registry.CreateKey(registry.CURRENT_USER, key, registry.SET_VALUE)
		if err != nil {
			return errWrite
		}
		for name, value := range values {
			if k.SetStringValue(name, value) != nil {
				k.Close()
				return errWrite
			}
		}
		k.Close()
	}
	return replace(shortcut(), []byte("[InternetShortcut]\r\nURL=fscm-gpt://manage\r\n"))
}

func shortcut() string {
	return filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\FSCM GPT.url`)
}

func (l layout) clear() bool {
	if _, err := os.Stat(l.secret); errors.Is(err, os.ErrNotExist) {
		return true
	}
	if e := l.configure(nil, true); e != nil {
		if os.Remove(l.secret) != nil {
			message("清理失败，请在 FSCM 访问凭据页面吊销授权。", 0)
			return false
		}
		message("已清除密钥，Codex 配置曾被修改，请检查 FSCM 条目。", 0)
	}
	return true
}

func (l layout) manage() {
	info := "尚未连接。"
	if g, e := l.load(); e == nil && g.ID > 0 {
		label := map[string]string{"": "账号业务权限", "products": "产品维护", "proposal": "新品上架"}[g.Scope]
		info = fmt.Sprintf("上次授权 · 工作空间 #%d · %s\n到期时间 %s", g.Namespace, label, g.Expires.Local().Format("2006-01-02 15:04"))
		if time.Until(g.Expires) <= 0 {
			info += "（已过期）"
		} else if time.Until(g.Expires) < 30*time.Minute {
			info += "（即将到期）"
		}
	}
	switch message(info+"\n\n是　打开 FSCM 检查、更新或断开连接\n否　仅清除本机配置，云端授权请到网页吊销\n取消　关闭窗口", windows.MB_YESNOCANCEL) {
	case 6:
		openPortal()
	case 7:
		if message("确定清除本机连接？已打开的对话可能继续使用缓存的授权。", windows.MB_YESNO) == 6 {
			l.clear()
		}
	}
}

func main() {
	l := paths()
	if len(os.Args) == 2 && os.Args[1] == "--headers" {
		os.Exit(l.headers())
	}
	src, e := os.Executable()
	if e != nil {
		return
	}
	installed := strings.EqualFold(src, l.exe)
	if len(os.Args) == 1 && !installed {
		if message("安装 FSCM GPT 到当前 Windows 用户？\n\nCodex 可直接查询 FSCM。写入提示里选择“本次会话允许”，本次对话会记住同一工具的选择。不会更改其他应用或本机命令的权限。\n请先安装并登录 Codex。", windows.MB_YESNO) != 6 {
			return
		}
		if e = l.install(src); e != nil {
			message("安装失败，请检查文件权限后重试。", 0)
			return
		}
		if l.upgrade() {
			message("已沿用原有授权并验证连接。请完全退出并重开 Codex，在新对话中直接使用 FSCM。", 0)
			return
		}
		message("安装完成。请回到原来的 FSCM 页面点击“一键连接”，按提示允许打开本机工具。\n以后可在开始菜单搜索 FSCM GPT。", 0)
		return
	}
	if !installed {
		return
	}
	if len(os.Args) == 1 || (len(os.Args) == 2 && strings.TrimSuffix(os.Args[1], "/") == "fscm-gpt://manage") {
		l.manage()
		return
	}
	if len(os.Args) != 2 {
		return
	}
	if os.Args[1] == "--uninstall" {
		if message("卸载 FSCM GPT 并清除本机配置？请同时到 FSCM 网页吊销未过期的授权。", windows.MB_YESNO) != 6 || !l.clear() {
			return
		}
		for _, key := range []string{protocol + `\shell\open\command`, protocol + `\shell\open`, protocol + `\shell`, protocol, uninstall} {
			_ = registry.DeleteKey(registry.CURRENT_USER, key)
		}
		_ = os.Remove(shortcut())
		_ = os.Remove(l.exe)
		return
	}
	match := linkPattern.FindStringSubmatch(os.Args[1])
	if match == nil {
		return
	}
	key, _ := hex.DecodeString(match[2])
	newChannel(match[1], key, l.handle).serve()
}

// Upgrade only the exact block written by the previous FSCM helper. Never run
// a program named in the user's TOML, and never issue a replacement credential.
var legacyBlock = regexp.MustCompile(`\r?\n# FSCM Local MCP\r?\n\[mcp_servers\.fscm\]\r?\nurl = "https://fscm\.freeb\.vip/api/mcp"\r?\nhttp_headers_helper = "[^"\r\n]+ -I -S -B [^"\r\n]+/FSCM-Codex/fscm_headers\.py --headers"\r?\ntool_timeout_sec = 120\r?\n(?:default_tools_approval_mode = "(?:writes|auto)"\r?\n)?`)

func (l layout) upgrade() bool {
	before, e := read(l.config)
	if e != nil {
		return false
	}
	if !legacyBlock.Match(before) {
		// Do not create a new connection at install time. Upgrade only
		// the managed block of an existing, verified Windows connection.
		if !bytes.Contains(before, []byte("[mcp_servers.fscm]")) {
			return false
		}
		next, err := l.plan(before, false)
		if err != nil {
			message(conflict.Error(), 0)
			return false
		}
		g, err := l.load()
		if err != nil || g.verify() != nil {
			return false
		}
		if !bytes.Equal(before, next) {
			current, err := read(l.config)
			if err != nil || !bytes.Equal(current, before) || replace(l.config, next) != nil {
				message(errWrite.Error(), 0)
				return false
			}
		}
		return true
	}
	path := filepath.Join(os.Getenv("LOCALAPPDATA"), "FSCM-Codex", "access.dpapi")
	if message("检测到旧版 FSCM 连接。是否继续使用原授权并升级到免 Python 配置？不会延长有效期。", windows.MB_YESNO) != 6 {
		return false
	}
	if e = l.importLegacy(before, path); e != nil {
		message("未迁移原配置，请检查原授权是否过期。如需更换，请先移除旧版连接。", 0)
		return false
	}
	return true
}

func (l layout) importLegacy(before []byte, path string) error {
	if !legacyBlock.Match(before) {
		return conflict
	}
	config, err := l.plan(legacyBlock.ReplaceAll(before, nil), false)
	if err != nil {
		return err
	}
	if old, e := read(l.secret); e != nil || len(old) > 0 {
		return conflict
	}
	blob, e := read(path)
	if e != nil {
		return e
	}
	plain, e := protect(blob, true)
	if e != nil {
		return e
	}
	defer clear(plain)
	var prev struct {
		URL     string
		Headers map[string]string
	}
	if json.Unmarshal(plain, &prev) != nil || prev.URL != endpoint || len(prev.Headers) != 2 {
		return errAccess
	}
	auth := prev.Headers["Authorization"]
	ns := prev.Headers["X-Namespace-ID"]
	token, ok := strings.CutPrefix(auth, "Bearer ")
	if !ok || !tokenPattern.MatchString(token) || !regexp.MustCompile("^[1-9][0-9]{0,17}$").MatchString(ns) {
		return errAccess
	}
	c, e := lookup(prev.Headers)
	g := grant{c, token}
	if e != nil || !g.valid() || g.headers()["X-Namespace-ID"] != ns {
		return errAccess
	}
	raw, _ := json.Marshal(g)
	defer clear(raw)
	encrypted, e := protect(raw, false)
	if e != nil || replace(l.secret, encrypted) != nil {
		return errWrite
	}
	if now, e := read(l.config); e != nil || !bytes.Equal(now, before) || replace(l.config, config) != nil {
		_ = os.Remove(l.secret)
		return errWrite
	}
	return nil
}
