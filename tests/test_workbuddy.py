"""Check both plugin packages without a local client or a user grant."""

import json
from pathlib import Path
import unittest
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[1]
PREFIX = "plugins/fscm/"


class WorkBuddyDistribution(unittest.TestCase):
    def test_self_contained_market(self):
        with ZipFile(ROOT / "packages/fscm-workbuddy.zip") as wb:
            paths = [
                ".codebuddy-plugin/marketplace.json",
                PREFIX + ".codebuddy-plugin/plugin.json",
                PREFIX + "mcp.json",
                PREFIX + "skills/fscm/SKILL.md",
                PREFIX + "skills/fscm/references/products.md",
                PREFIX + "skills/fscm/references/changes.md",
                PREFIX + "skills/fscm/references/supply.md",
            ]
            self.assertCountEqual(wb.namelist(), paths)
            for name in paths:
                self.assertEqual(wb.read(name), (ROOT / name).read_bytes())
            market = json.loads(wb.read(paths[0]))
            plugin = json.loads(wb.read(paths[1]))
            self.assertEqual(market["name"], "freeb")
            self.assertEqual(len(market["plugins"]), 1)
            entry = market["plugins"][0]
            self.assertEqual(entry["source"], "./plugins/fscm")
            self.assertEqual(entry["name"], "fscm")
            self.assertEqual(entry["name"], plugin["name"])
            self.assertEqual(entry["version"], plugin["version"])
            with ZipFile(ROOT / "packages/fscm.zip") as codex:
                self.assertEqual(plugin["version"], json.loads(codex.read("plugin.json"))["version"])
                for doc in paths[3:]:
                    self.assertEqual(wb.read(doc), codex.read(doc[len(PREFIX):]))
            self.assertEqual(json.loads(wb.read(paths[2]))["mcpServers"], {
                "fscm-oauth": {"type": "streamable-http", "url": "https://fscm.freeb.vip/api/mcp"}
            })
            for doc in paths[3:5]:
                text = wb.read(doc).decode()
                for route in ("tool.proposal_context", "tool.sku_image_get", "tool.sku_image_history",
                              "api_query", "api_describe", "api_call"):
                    self.assertIn(route, text)
            supply = wb.read(paths[6]).decode()
            for term in ("purchase_order.submit.post", "supplier_order_tracking", "payment_bill_tracking",
                         "consolidation_bill_summary", "api_confirm", "inventory_snapshot"):
                self.assertIn(term, supply)
            guide = wb.read(paths[4]).decode()
            for tool in ("online_product_search", "online_price_preview", "online_product_preview",
                         "publication_move_guide", "publication_move_preview", "publication_preview", "online_price_get", "online_product_get"):
                self.assertIn(tool, guide)
                self.assertIn(tool, wb.read(paths[3]).decode())
            for term in ("main_image_asset_id", "main_image_position", "image_asset_id", "sale_price",
                         "use_suggested", "expected_sale_price", "online_product_verify",
                         "tool.online_price_update", "tool.online_product_update", "tool.publication_submit",
                         "商品搬家", "managed_shop_id", "cover_asset_id", "media_product_id", "publication_image_jobs",
                         "catalog_upload_prepare", "submit_body", "ready=true", "markdown_rate", "publication_task", "target_image"):
                self.assertIn(term, guide)
            for tool in ("proposal_context", "proposal_preview", "proposal_submit", "proposal_task_get",
                         "catalog_sku_patch", "catalog_upload_complete", "catalog_commit", "catalog_verify"):
                self.assertIn(tool, guide)
