#!/usr/bin/env python3

import json
from pathlib import Path


TARGET_PATHS = [
    "/groups/search",
    "/websites",
    "/websites/list",
    "/websites/search",
    "/websites/update",
    "/websites/del",
    "/websites/operate",
    "/websites/:id",
    "/websites/domains",
    "/websites/domains/:websiteId",
    "/websites/domains/update",
    "/websites/domains/del",
    "/websites/proxies",
    "/websites/proxies/update",
    "/websites/proxies/delete",
    "/websites/proxies/status",
    "/websites/proxies/file",
    "/websites/ssl/search",
    "/websites/ssl",
    "/websites/ssl/obtain",
    "/websites/ssl/update",
    "/websites/ssl/del",
    "/websites/ssl/website/:websiteId",
    "/websites/:id/https",
    "/websites/dns/search",
    "/websites/dns",
    "/websites/dns/update",
    "/websites/dns/del",
    "/websites/acme/search",
]


def main() -> None:
    repo_root = Path(__file__).resolve().parents[2]
    spec = json.loads((repo_root / "api.json").read_text())
    subset = {path: spec["paths"][path] for path in TARGET_PATHS if path in spec["paths"]}
    print(json.dumps(subset, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
