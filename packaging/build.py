"""Build or verify the FSCM OAuth plugin. Uses only the Python standard library."""

import argparse
import hashlib
import io
import json
from pathlib import Path
from zipfile import ZipFile, ZipInfo

ROOT = Path(__file__).resolve().parents[1]
PLUGIN = ROOT / "plugins/fscm"
OUTPUT = ROOT / "packages/fscm.zip"
FILES = (
    "plugin.json",
    "mcp.json",
    "assets/fscm.svg",
    "assets/LICENSE",
    "skills/fscm/SKILL.md",
    "skills/fscm/agents/openai.yaml",
    "skills/fscm/references/changes.md",
    "skills/fscm/references/products.md",
)
SCHEMA = "https://agent-plugins.org/schemas/1.0.0/"


def require(condition, message):
    if not condition:
        raise ValueError(message)


def load_files():
    # Only approved source files. Never archive the checkout or an installed client.
    files = {}
    for name in FILES:
        path = PLUGIN / name
        require(path.resolve() == path and path.is_file(), f"Invalid source: {name}")
        files[name] = path.read_bytes()
        require(b"fscm_mcp_" not in files[name], f"Possible credential in {name}")

    manifest = json.loads(files["plugin.json"])
    market = json.loads((ROOT / ".agents/plugins/marketplace.json").read_bytes())
    entry = next(p for p in market["plugins"] if p["name"] == "fscm")
    require(market["name"] == "freeb" and manifest["name"] == "fscm", "Plugin ID changed")
    require(entry["source"] == {"source": "local", "path": "./plugins/fscm"}, "Wrong source")
    require(not (PLUGIN / ".mcp.json").exists(), "Unexpected legacy MCP connection")
    require(manifest["$schema"] == SCHEMA + "plugin.schema.json", "Wrong plugin schema")
    require(b"\n  allow_implicit_invocation: true\n" in files["skills/fscm/agents/openai.yaml"],
            "FSCM skill must allow implicit invocation")
    ui = manifest["extensions"]["com.openai"]["interface"]
    require(ui["category"] == entry["category"], "Category mismatch")
    require(0 < len(ui["shortDescription"]) <= 30, "Invalid subtitle")
    prompts = ui["defaultPrompt"]
    require(isinstance(prompts, list) and 1 <= len(prompts) <= 3 and
            all(0 < len(p.strip()) <= 128 for p in prompts), "Invalid prompts")
    for icon in ("logo", "composerIcon"):
        require(ui[icon].removeprefix("./") in files, "Missing icon")
    # Desktop Codex discovers OAuth from the 401 challenge. The OpenAI ZIP
    # declares DCR explicitly. Both variants must use the very same endpoint.
    require(json.loads(files["mcp.json"]) == {
        "$schema": SCHEMA + "mcp.schema.json",
        "mcpServers": {"fscm-oauth": {
            "type": "streamable-http", "url": "https://fscm.freeb.vip/api/mcp",
        }},
    }, "Unexpected desktop MCP connection")
    remote = ROOT / "packaging/remote/mcp.json"
    require(remote.resolve() == remote, "Invalid remote source")
    files["mcp.json"] = remote.read_bytes()
    require(json.loads(files["mcp.json"]) == {
        "$schema": SCHEMA + "mcp.schema.json",
        "mcpServers": {"fscm-oauth": {
            "type": "streamable-http",
            "url": "https://fscm.freeb.vip/api/mcp",
            "extensions": {"com.openai": {"auth": {
                "type": "oauth", "client": {"mode": "dcr"},
                "resource": "https://fscm.freeb.vip/api/mcp",
                "authorizationUrl": "https://fscm.freeb.vip/api/mcp/oauth/authorize",
                "tokenUrl": "https://fscm.freeb.vip/api/mcp/oauth/token",
                "registrationUrl": "https://fscm.freeb.vip/api/mcp/oauth/register",
                "baseScopes": ["fscm.workspace"], "defaultScopes": ["fscm.workspace"],
            }}},
        }},
    }, "Unexpected endpoint, authentication or embedded credential")
    return files


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="Fail if the ZIP differs from source")
    args = parser.parse_args()
    files = load_files()
    buffer = io.BytesIO()
    with ZipFile(buffer, "w") as package:
        for name, data in files.items():
            # Fixed timestamp, platform and uncompressed data for reproducible builds.
            entry = ZipInfo(name)
            entry.create_system = 3
            entry.external_attr = 0o100644 << 16
            package.writestr(entry, data)
    with ZipFile(buffer) as package:
        require(package.namelist() == list(files), "Invalid ZIP layout")
        for name, data in files.items():
            require(package.read(name) == data, f"Corrupt entry: {name}")
    data = buffer.getvalue()
    if args.check:
        require(OUTPUT.read_bytes() == data, "Stale ZIP. Run python packaging/build.py")
    else:
        OUTPUT.parent.mkdir(exist_ok=True)
        OUTPUT.write_bytes(data)
    print(hashlib.sha256(data).hexdigest(), OUTPUT.name)


if __name__ == "__main__":
    main()
