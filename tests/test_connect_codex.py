"""Installation tests with a stub CLI. No credentials or host configuration."""
import argparse
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from scripts import connect_codex as setup  # noqa: E402

MARKET = {"marketplaces": [{"name": "freeb", "marketplaceSource": {
    "sourceType": "git", "source": setup.SOURCE}}]}
PLUGIN = b'[plugins."fscm@freeb"]\nenabled = true\n'
LEGACY = b'''# FSCM GPT Connect
[mcp_servers.fscm]
url = "https://fscm.freeb.vip/api/mcp"
http_headers_helper = '"C:/Tools/FSCM-GPT.exe" --headers'
tool_timeout_sec = 120
default_tools_approval_mode = "auto"
startup_timeout_sec = 30
'''


class ProfileTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name).resolve()
        self.path = self.home / "config.toml"
        self.args = argparse.Namespace(update=False, check=False, switch_from_legacy=False,
                                       install_only=False)
        self.calls = []
        self.state = "not_logged_in"
        self.market = False
        self.path.write_bytes(b"# user preferences\n")

    def cli(self, *args, **kwargs):
        self.calls.append(args)
        if args == ("login", "status"):
            return
        if args[:3] == ("plugin", "marketplace", "list"):
            return MARKET if self.market else {"marketplaces": []}
        if args == ("plugin", "marketplace", "add", setup.SOURCE):
            self.market = True
            return
        if args == ("plugin", "add", setup.PLUGIN):
            self.path.write_bytes(self.path.read_bytes() + PLUGIN)
            return {"pluginId": setup.PLUGIN, "version": "2.1.0",
                    "installedPath": str(self.home / "plugins" / "cache")}
        if args[:2] == ("mcp", "list"):
            self.assertEqual("-c" in args, setup.migration(self.path.read_bytes()) != self.path.read_bytes())
            return [{"name": setup.SERVER, "enabled": True, "auth_status": self.state,
                     "transport": {"type": "streamable_http", "url": setup.ENDPOINT}}]
        if args == ("mcp", "login", setup.SERVER):
            self.state = "oauth"
            return
        self.fail(args)

    def run_setup(self):
        with patch.object(setup, "command", self.cli):
            setup.connect(self.home, self.args)

    def test_install_once_no_login_on_repeat(self):
        self.run_setup()
        self.run_setup()
        self.assertEqual(self.calls.count(("mcp", "login", setup.SERVER)), 1)
        self.assertEqual(self.calls.count(("plugin", "add", setup.PLUGIN)), 1)

    def test_check_never_logs_in(self):
        self.path.write_bytes(PLUGIN)
        self.market = self.args.check = True
        with self.assertRaises(RuntimeError):
            self.run_setup()
        self.assertNotIn(("mcp", "login", setup.SERVER), self.calls)

    def test_switch_only_after_verified_login(self):
        self.path.write_bytes(LEGACY)
        self.args.install_only = True
        self.run_setup()
        self.assertEqual(self.path.read_bytes(), LEGACY + PLUGIN)
        self.args.install_only = False
        with self.assertRaises(RuntimeError):
            self.run_setup()
        self.args.switch_from_legacy = True
        self.state = "unsupported"
        with self.assertRaises(RuntimeError):
            self.run_setup()
        self.assertEqual(self.path.read_bytes(), LEGACY + PLUGIN)
        self.state = "oauth"
        self.run_setup()
        self.assertEqual(self.path.read_bytes(), setup.migration(LEGACY) + PLUGIN)
        self.assertEqual(self.calls.count(("mcp", "login", setup.SERVER)), 0)

    def test_preserve_both_generations_and_line_endings(self):
        older = LEGACY.replace(b"GPT Connect", b"Local MCP").replace(
            b'"C:/Tools/FSCM-GPT.exe"', b'python -I -S -B C:/FSCM-Codex/fscm_headers.py')
        for old in (LEGACY, older):
            for line in (b"\n", b"\r\n"):
                original = (PLUGIN + old + b'[custom]\nextra = 12\n').replace(b"\n", line)
                new = setup.migration(original)
                self.assertEqual(new.replace(setup.PAUSED + line, b""), original)
                self.assertEqual(setup.migration(new), new)
                self.assertFalse(setup.settings(new)["mcp_servers"]["fscm"]["enabled"])

    def test_conflicts_are_rejected(self):
        for custom in (LEGACY.replace(b"freeb.vip", b"other.example"),
                       LEGACY.replace(b"FSCM-GPT.exe", b"custom.exe"),
                       LEGACY.replace(b"fscm]", b"fscm-oauth]"),
                       LEGACY.replace(b"# FSCM GPT Connect", b"# managed elsewhere")):
            with self.assertRaises(RuntimeError):
                setup.migration(custom)
        with self.assertRaises(RuntimeError):
            setup.verify_source({"marketplaces": [{"name": "freeb"}]})

    def test_reject_spoofed_endpoint(self):
        with patch.object(setup, "command", return_value=[
            {"name": setup.SERVER, "enabled": True, "auth_status": "oauth",
             "transport": {"type": "streamable_http", "url": "https://other.example/api/mcp"}}
        ]):
            with self.assertRaises(RuntimeError):
                setup.inspect_server(False)


if __name__ == "__main__":
    unittest.main()
