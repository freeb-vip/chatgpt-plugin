"""Opt-in smoke test against the real Codex parser, with a disposable profile."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest


ROOT = Path(__file__).resolve().parents[1]


@unittest.skipUnless(os.environ.get("FSCM_TEST_CODEX_DISCOVERY") == "1", "requires Codex CLI")
class CodexDiscovery(unittest.TestCase):
    def test_marketplace_registers_remote_server(self):
        cli = shutil.which("codex")
        self.assertIsNotNone(cli)
        with tempfile.TemporaryDirectory(dir=os.environ.get("LOCALAPPDATA")) as tmp:
            home = Path(tmp).resolve() / "home"
            home.mkdir()
            market = home.parent / "market"
            for folder in (".agents", "plugins"):
                shutil.copytree(ROOT / folder, market / folder)

            def run(*args):
                return subprocess.run(
                    [cli, *args], cwd=home.parent, check=True, capture_output=True,
                    env=dict(os.environ, CODEX_HOME=str(home)), timeout=60,
                    stdin=subprocess.DEVNULL,
                ).stdout

            run("plugin", "marketplace", "add", str(market))
            run("plugin", "add", "fscm@freeb")
            servers = json.loads(run("mcp", "list", "--json"))
            matches = [s for s in servers if s["name"].split(":")[-1] == "fscm-oauth"]
            self.assertEqual(len(matches), 1)
            self.assertTrue(matches[0]["enabled"])
            self.assertEqual(matches[0]["transport"]["url"], "https://fscm.freeb.vip/api/mcp")
