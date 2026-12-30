"""Read-only integration check for FSCM MCP and the packaged OAuth contract."""

import json
from pathlib import Path
import unittest
from urllib.error import HTTPError
from urllib.request import HTTPRedirectHandler, build_opener
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[1]
ORIGIN = "https://fscm.freeb.vip"
MCP = ORIGIN + "/api/mcp"


class RejectRedirect(HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


class Discovery(unittest.TestCase):
    def test_client_formats(self):
        desktop = json.loads((ROOT / "plugins/fscm/mcp.json").read_bytes())
        with ZipFile(ROOT / "packages/fscm.zip") as archive:
            self.assertIn("skills/fscm/SKILL.md", archive.namelist())
            remote = json.loads(archive.read("mcp.json"))
            self.assertEqual(archive.read("plugin.json"), (ROOT / "plugins/fscm/plugin.json").read_bytes())
            self.assertEqual(archive.read("mcp.json"), (ROOT / "packaging/remote/mcp.json").read_bytes())
        auth = remote["mcpServers"]["fscm-oauth"].pop("extensions")["com.openai"]["auth"]
        self.assertEqual(remote, desktop)
        self.assertEqual(auth["baseScopes"], ["fscm.workspace"])
        self.assertEqual(auth["defaultScopes"], auth["baseScopes"])
        self.assertEqual(auth["resource"], MCP)

    def test_discovery(self):
        desktop = json.loads((ROOT / "plugins/fscm/mcp.json").read_bytes())
        with ZipFile(ROOT / "packages/fscm.zip") as archive:
            package = json.loads(archive.read("mcp.json"))
        remote = package["mcpServers"]["fscm-oauth"]
        self.assertEqual(desktop["mcpServers"]["fscm-oauth"]["url"], MCP)
        self.assertEqual(remote["url"], MCP)
        auth = remote["extensions"]["com.openai"]["auth"]
        self.assertEqual(auth["type"], "oauth")
        self.assertEqual(auth["client"], {"mode": "dcr"})
        http = build_opener(RejectRedirect())
        with self.assertRaises(HTTPError) as error:
            http.open(MCP, timeout=15)
        self.addCleanup(error.exception.close)
        self.assertEqual(error.exception.code, 401)
        metadata_url = ORIGIN + "/.well-known/oauth-protected-resource/api/mcp"
        self.assertIn(metadata_url, error.exception.headers.get("WWW-Authenticate", ""))
        with http.open(metadata_url, timeout=15) as response:
            resource = json.load(response)
        self.assertEqual(resource["resource"], auth["resource"])
        self.assertEqual(resource["authorization_servers"], [ORIGIN])
        with http.open(ORIGIN + "/.well-known/oauth-authorization-server", timeout=15) as response:
            server = json.load(response)
        self.assertEqual(server["issuer"], ORIGIN)
        self.assertTrue(server["authorization_response_iss_parameter_supported"])
        self.assertEqual(server["code_challenge_methods_supported"], ["S256"])
        self.assertIn("fscm.workspace", server["scopes_supported"])
        self.assertIn("none", server["token_endpoint_auth_methods_supported"])
        self.assertIn("authorization_code", server["grant_types_supported"])
        for endpoint in ("authorization", "registration", "token"):
            self.assertEqual(server[endpoint + "_endpoint"], auth[endpoint + "Url"])


if __name__ == "__main__":
    unittest.main()
