"""Verify a BuildKit OCI layout before publishing its entire index."""
import json
import pathlib
import sys

root = pathlib.Path(sys.argv[1])
platforms = []

def visit(index):
    for descriptor in index["manifests"]:
        algorithm, digest = descriptor["digest"].split(":")
        manifest = json.loads((root / "blobs" / algorithm / digest).read_bytes())
        if "manifests" in manifest:
            visit(manifest)
        else:
            platform = descriptor["platform"]
            platforms.append(platform["os"] + "/" + platform["architecture"])

visit(json.loads((root / "index.json").read_bytes()))
if sorted(platforms) != ["linux/amd64", "linux/arm64"]:
    raise SystemExit(f"Unexpected image platforms: {platforms}")
print("Verified:", ", ".join(platforms))
