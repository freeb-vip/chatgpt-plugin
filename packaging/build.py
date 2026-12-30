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
    "skills/fscm/references/supply.md",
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


def workbuddy_files(files):
    """Bundle a self-contained local marketplace with the same skill and OAuth server."""
    folder = ".codebuddy-plugin/"
    manifest_path = folder + "plugin.json"
    market_path = folder + "marketplace.json"
    version = json.loads(files["plugin.json"])["version"]
    manifest = (PLUGIN / manifest_path).read_bytes()
    market = (ROOT / market_path).read_bytes()
    meta, catalog = json.loads(manifest), json.loads(market)
    require(meta["name"] == "fscm" and meta["version"] == version, "WorkBuddy version mismatch")
    require(catalog["name"] == "freeb" and len(catalog["plugins"]) == 1, "Invalid WorkBuddy marketplace")
    entry = catalog["plugins"][0]
    require(entry["name"] == meta["name"] and entry["version"] == version
            and entry["source"] == "./plugins/fscm", "Wrong WorkBuddy plugin")
    # Use the desktop discovery flow. No OpenAI-specific extension or embedded secret.
    local = {"plugins/fscm/" + key: data for key, data in files.items()
             if key.startswith("skills/") and key.endswith(".md")}
    return {
        market_path: market,
        "plugins/fscm/" + manifest_path: manifest,
        "plugins/fscm/mcp.json": (PLUGIN / "mcp.json").read_bytes(),
        **local,
    }


def archive(files):
    buffer = io.BytesIO()
    with ZipFile(buffer, "w") as package:
        for name, data in files.items():
            entry = ZipInfo(name)
            entry.create_system = 3
            entry.external_attr = 0o100644 << 16
            package.writestr(entry, data)
    with ZipFile(buffer) as package:
        require(package.namelist() == list(files), "Invalid ZIP layout")
        for name, data in files.items():
            require(package.read(name) == data, f"Corrupt entry: {name}")
    return buffer.getvalue()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="Fail if the ZIP differs from source")
    parser.add_argument("--web", type=Path, help="FSCM frontend root to sync or check ChatGPT Work and WorkBuddy downloads")
    args = parser.parse_args()
    files = load_files()
    buddy = archive(workbuddy_files(files))
    outputs = {OUTPUT: archive(files), OUTPUT.with_name("fscm-workbuddy.zip"): buddy}
    if args.web:
        require((args.web / "src/components/AccessCredentials.vue").is_file(), "Wrong FSCM frontend directory")
        outputs[args.web / "public/downloads/fscm.zip"] = outputs[OUTPUT]
        outputs[args.web / "public/downloads/fscm-workbuddy.zip"] = buddy
    for path, data in outputs.items():
        if args.check:
            require(path.read_bytes() == data, f"Stale ZIP: {path}")
        else:
            path.parent.mkdir(exist_ok=True, parents=True)
            path.write_bytes(data)
        print(hashlib.sha256(data).hexdigest(), path)


if __name__ == "__main__":
    main()
