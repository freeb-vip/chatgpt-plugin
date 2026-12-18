"""Install FSCM using the signed-in Codex CLI. Never handle a login callback."""
import argparse
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import tomllib

SOURCE = "https://github.com/freeb-vip/chatgpt-plugin.git"
PLUGIN = "fscm@freeb"
SERVER = "fscm-oauth"
ENDPOINT = "https://fscm.freeb.vip/api/mcp"
PAUSED = b"enabled = false # FSCM plugin OAuth"


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def command(*args, as_json=False):
    # Keep the calling client's CODEX_HOME. Suppress CLI dumps of other MCP settings.
    cli = shutil.which("codex")
    require(cli, "未找到 Codex CLI。请从日常使用的 Codex 环境运行。")
    result = subprocess.run([cli, *args, *(["--json"] if as_json else [])],
                            capture_output=True, timeout=630 if args[:2] == ("mcp", "login") else 180, check=False)
    require(result.returncode == 0, "Codex 命令失败，请检查登录、版本及网络：" + " ".join(args[:3]))
    if as_json:
        return json.loads(result.stdout)


def verify_source(markets):
    entries = [m for m in markets["marketplaces"] if m["name"] == "freeb"]
    if not entries:
        return False
    origin = entries[0].get("marketplaceSource") or {}
    require(len(entries) == 1 and origin.get("sourceType") == "git" and
            origin.get("source") in (SOURCE, SOURCE.removesuffix(".git")),
            "freeb 已由其他来源注册，已停止，未替换现有市场。")
    return True


def settings(raw):
    return tomllib.loads(raw.decode("utf-8-sig"))


def migration(raw):
    """Only pause a known Windows helper. Preserve even unrelated whitespace."""
    cfg = settings(raw)
    servers = cfg.get("mcp_servers", {})
    require(SERVER not in servers, "同名的自定义 fscm-oauth 会遮蔽插件，已停止。")
    require(not any(k != "fscm" and s.get("enabled", True) and s.get("url") == ENDPOINT
                    for k, s in servers.items()), "发现另一条自定义 FSCM 连接，已停止。")
    old = servers.get("fscm")
    if old is None or old.get("enabled") is False:
        return raw
    helper = old.get("http_headers_helper", "").replace("\\", "/")
    require(old.get("url") == ENDPOINT and "enabled" not in old and
            helper.endswith(('/FSCM-GPT.exe" --headers', '/FSCM-Codex/fscm_headers.py --headers',
                             '/FSCM-Codex/fscm_headers.py" --headers')),
            "旧连接为自定义配置，请在 Codex 设置中审核后手动停用。")
    for marker in (b"# FSCM Local MCP", b"# FSCM GPT Connect"):
        for newline in (b"\r\n", b"\n"):
            header = newline.join([marker, b"[mcp_servers.fscm]", b""])
            if raw.count(header) != 1:
                continue
            updated = raw.replace(header, header + PAUSED + newline, 1)
            old["enabled"] = False
            require(settings(updated) == cfg, "配置校验失败，已保留原配置。")
            return updated
    raise RuntimeError("未识别旧 Windows 连接的受管配置段，已保留原配置。")


def pause_legacy(path):
    require(not path.is_symlink(), "请在 Codex 设置中停用链接配置内的旧连接。")
    raw = path.read_bytes()
    changed = migration(raw)
    if raw == changed:
        return
    tmp = tempfile.NamedTemporaryFile(dir=path.parent, delete=False)
    try:
        with tmp:
            tmp.write(changed)
        require(path.read_bytes() == raw, "配置已被其他进程修改，请重试。")
        os.replace(tmp.name, path)
    finally:
        Path(tmp.name).unlink(missing_ok=True)
    print("旧版 fscm 已停用，保留了原有配置和授权。")


def inspect_server(switch):
    # Inspect only metadata. Never execute either connector's business tools.
    overrides = ("-c", "mcp_servers.fscm.enabled=false") if switch else ()
    rows = command("mcp", "list", *overrides, as_json=True)
    found = [row for row in rows if row["name"] == SERVER and row["enabled"]]
    require(len(found) == 1, "当前配置没有启用 FSCM 插件连接，请检查插件设置。")
    transport = found[0]["transport"]
    require(transport.get("type") == "streamable_http" and transport.get("url") == ENDPOINT
            and not any(transport.get(key) for key in (
                "http_headers", "env_http_headers", "bearer_token_env_var", "http_headers_helper")),
            "连接与插件的官方 OAuth 地址或认证方式不一致，已停止。")
    return found[0]["auth_status"]


def connect(home, args):
    command("login", "status")
    path = home / "config.toml"
    raw = path.read_bytes() if path.is_file() else b""
    switch = migration(raw) != raw
    require(not switch or args.switch_from_legacy or args.check or args.install_only,
            "检测到旧连接。确认切换时请加 --switch-from-legacy，原配置将保留。")
    exists = verify_source(command("plugin", "marketplace", "list", as_json=True))
    enabled = settings(raw).get("plugins", {}).get(PLUGIN, {}).get("enabled") is True
    if not args.check and (not exists or not enabled or args.update):
        if not exists:
            command("plugin", "marketplace", "add", SOURCE)
        elif args.update:
            command("plugin", "marketplace", "upgrade", "freeb")
        require(verify_source(command("plugin", "marketplace", "list", as_json=True)),
                "未找到官方 freeb 市场。")
        result = command("plugin", "add", PLUGIN, as_json=True)
        require(result["pluginId"] == PLUGIN and
                Path(result["installedPath"]).resolve().is_relative_to(home / "plugins"),
                "插件未安装到当前用户的 Codex 配置。")
        print("已安装", PLUGIN, result["version"])
    current = path.read_bytes() if path.is_file() else b""
    switch = migration(current) != current
    require(exists or not args.check, "尚未注册官方 freeb 市场。")
    require(settings(current).get("plugins", {}).get(PLUGIN, {}).get("enabled") is True,
            "当前登录配置尚未启用 fscm@freeb。")
    state = inspect_server(switch)
    if state == "not_logged_in" and not (args.check or args.install_only):
        print("请核对 FSCM 官方授权页上的工作空间和时长。默认 24 小时，临时测试务必手动选 10 分钟再允许。", flush=True)
        command("mcp", "login", SERVER)
        state = inspect_server(switch)
    if args.install_only:
        print("插件已启用，OAuth 状态", state, "旧连接未改动。")
        return
    require(state in ("oauth", "o_auth"), "尚未取得 OAuth 登录状态，请检查连接。")
    if switch and args.switch_from_legacy and not (args.check or args.install_only):
        pause_legacy(path)
    final = path.read_bytes()
    require(migration(final) == final, "旧连接仍处于启用状态。")
    print("FSCM 插件已启用，Codex 已保存 OAuth 登录。请新建对话查询 FSCM 当前工作空间。")


def main():
    parser = argparse.ArgumentParser(description="在日常使用的 Codex 中安装、启用和登录 FSCM。")
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--check", action="store_true", help="只检查，不安装、不登录")
    mode.add_argument("--install-only", action="store_true", help="仅安装，暂不切换旧连接")
    parser.add_argument("--update", action="store_true", help="先更新已注册的官方 freeb 市场")
    parser.add_argument("--switch-from-legacy", action="store_true", help="OAuth 登录后停用受管的旧连接")
    args = parser.parse_args()
    home = Path(os.environ.get("CODEX_HOME") or Path.home() / ".codex").resolve()
    print("当前 Codex 配置", home, flush=True)
    try:
        connect(home, args)
    except RuntimeError as exc:
        sys.exit(str(exc))
    except (OSError, ValueError, KeyError, TypeError, subprocess.SubprocessError):
        sys.exit("未能验证当前 Codex 设置或命令返回值，请检查版本、配置和网络。")


if __name__ == "__main__":
    main()
