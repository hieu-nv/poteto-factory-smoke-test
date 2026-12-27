"""Validate a complete OFS factory tree via Fabrikon CLI or control-plane API."""

from __future__ import annotations

import argparse
import json
import os
import shutil
import subprocess
import sys
import urllib.error
import urllib.request
from pathlib import Path

from demo import IGNORED, fingerprint, sha


def _resolve_factory_root(root: Path) -> Path:
    if (root / ".factory" / "factory.yaml").is_file():
        return root / ".factory"
    if (root / "factory.yaml").is_file():
        return root
    raise ValueError("The directory has no factory.yaml or .factory/factory.yaml")


def _collect_tree_files(root: Path) -> tuple[dict[str, str], dict[str, str]]:
    in_git = any((parent / ".git").exists() for parent in (root, *root.parents))
    paths: list[Path] = []
    if in_git:
        names = (
            subprocess.check_output(
                ["git", "-C", str(root), "ls-files", "-z", "--", "."]
            )
            .decode("utf-8")
            .split("\0")
        )
        paths = [root / name for name in names if name]
    if not paths:
        paths = sorted(root.rglob("*"))

    files_content: dict[str, str] = {}
    hashes: dict[str, str] = {}
    for path in paths:
        relative = path.relative_to(root)
        if any(part in IGNORED for part in relative.parts):
            continue
        if any(p.is_symlink() for p in (path, *path.parents)):
            raise ValueError(f"Refusing symlink: {relative}")
        if path.is_file():
            rel_posix = relative.as_posix()
            files_content[rel_posix] = path.read_text("utf-8")
            hashes[rel_posix] = fingerprint(path)
    return files_content, hashes


def _validate_via_server(
    server_url: str,
    files_content: dict[str, str],
    factory_root: Path,
    root: Path,
    warp_compat: bool,
) -> dict:
    prefix = "" if factory_root != root else ".factory/"
    payload_files: dict[str, str] = {}
    for rel_posix, content in files_content.items():
        if factory_root != root:
            if not rel_posix.startswith(".factory/"):
                continue
            key = rel_posix
        else:
            key = prefix + rel_posix
        payload_files[key] = content

    body: dict[str, object] = {"files": payload_files}
    if warp_compat:
        body["warp_compat"] = True

    headers = {"Content-Type": "application/json", "Accept": "application/json"}
    token = os.environ.get("FABRIKON_TOKEN")
    if token:
        headers["Authorization"] = f"Bearer {token}"

    request = urllib.request.Request(
        server_url.rstrip("/") + "/api/v1/ofs/validate",
        data=json.dumps(body).encode("utf-8"),
        headers=headers,
    )
    with urllib.request.urlopen(request, timeout=30) as response:
        raw = json.load(response)
    if not isinstance(raw, dict) or "valid" not in raw:
        raise ValueError("Malformed server validation response")
    diagnostics = raw.get("errors")
    if diagnostics is None:
        diagnostics = []
    if not isinstance(diagnostics, list):
        raise ValueError("Malformed server validation diagnostics")
    config = raw.get("config")
    schema_version = (
        config.get("schema_version")
        if isinstance(config, dict) and config.get("schema_version")
        else raw.get("schema_version", "0.2.0")
    )
    return {
        "valid": bool(raw["valid"]),
        "diagnostics": diagnostics,
        "schema_version": schema_version,
        "validator": "fabrikon-server",
    }


def _validate_via_cli(root: Path, warp_compat: bool) -> dict:
    fabrikon_bin = os.environ.get("FABRIKON_BIN") or shutil.which("fabrikon")
    if not fabrikon_bin:
        raise ValueError("FABRIKON_BIN is not set and fabrikon is not in PATH")

    cmd = [fabrikon_bin, "validate", "--dir", str(root), "--json"]
    if warp_compat:
        cmd.append("--warp-compat")
    else:
        cmd.append("--strict-spec")

    proc = subprocess.run(cmd, capture_output=True, text=True, check=False)
    stdout = proc.stdout.strip()
    stderr = proc.stderr.strip()

    if proc.returncode == 0:
        raw = json.loads(stdout)
        if not isinstance(raw, dict) or "valid" not in raw:
            raise ValueError("Malformed CLI validation response")
        diagnostics = raw.get("diagnostics")
        if diagnostics is None:
            diagnostics = raw.get("errors") or []
        return {
            "valid": bool(raw["valid"]),
            "diagnostics": diagnostics,
            "schema_version": raw.get("schema_version", "0.2.0"),
            "validator": "fabrikon-cli",
        }

    if proc.returncode == 1:
        if stdout:
            try:
                raw = json.loads(stdout)
                if isinstance(raw, dict) and "valid" in raw:
                    diagnostics = raw.get("diagnostics") or raw.get("errors") or []
                    return {
                        "valid": bool(raw["valid"]),
                        "diagnostics": diagnostics,
                        "schema_version": raw.get("schema_version", "0.2.0"),
                        "validator": "fabrikon-cli",
                    }
            except json.JSONDecodeError:
                pass
        diagnostics = [line for line in stderr.splitlines() if line.strip()] or [
            "OFS validation failed"
        ]
        return {
            "valid": False,
            "diagnostics": diagnostics,
            "schema_version": "0.2.0",
            "validator": "fabrikon-cli",
        }

    raise ValueError(
        f"fabrikon validate exited with code {proc.returncode}: {stderr or stdout}"
    )


def validate_tree(directory: Path, warp_compat: bool = False) -> dict:
    root = directory.resolve()
    factory_root = _resolve_factory_root(root)
    files_content, hashes = _collect_tree_files(root)
    source_hash = sha(json.dumps(hashes, sort_keys=True).encode("utf-8"))

    server_url = os.environ.get("FABRIKON_SERVER_URL") or os.environ.get(
        "FABRIKON_SERVER"
    )
    if server_url:
        result = _validate_via_server(
            server_url, files_content, factory_root, root, warp_compat
        )
    else:
        result = _validate_via_cli(root, warp_compat)

    result["source_sha256"] = source_hash
    result["source_files"] = len(files_content)
    return result


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument(
        "--warp-compat",
        action="store_true",
        help="Validate a legacy Warp v1alpha1/v1alpha2 tree using --warp-compat.",
    )
    args = parser.parse_args()
    try:
        result = validate_tree(args.directory, warp_compat=args.warp_compat)
        print(json.dumps(result, indent=2))
        print(
            f"Validated with the {result['validator']} parser for "
            f"{result['schema_version']}; state-dependent apply checks were not run.",
            file=sys.stderr,
        )
        return 0 if result["valid"] and not result["diagnostics"] else 1
    except (
        OSError,
        ValueError,
        KeyError,
        json.JSONDecodeError,
        urllib.error.URLError,
        subprocess.CalledProcessError,
    ) as error:
        parser.exit(2, f"The tree was NOT validated: {error}\n")


if __name__ == "__main__":
    raise SystemExit(main())
