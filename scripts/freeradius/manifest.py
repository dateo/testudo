#!/usr/bin/env python3
"""Writes the manifest of a FreeRADIUS build (ADR R1): version, revision and
the SHA-256 of every file under the prefix. Testudo embeds the manifest of
the build it was released with and refuses Monitor and Enforce when the
installed files differ.

Usage: manifest.py <root> <prefix> <version> <revision> <target>
"""
import hashlib
import json
import os
import sys


def main():
    root, prefix, version, revision, target = sys.argv[1:6]
    base = os.path.join(root, prefix.lstrip("/"))
    files = {}
    for d, dirs, names in os.walk(base):
        dirs.sort()
        for n in sorted(names):
            p = os.path.join(d, n)
            rel = os.path.relpath(p, base)
            if rel == "manifest.json" or os.path.islink(p) or not os.path.isfile(p):
                continue
            with open(p, "rb") as f:
                files[rel] = hashlib.sha256(f.read()).hexdigest()
    json.dump(
        {"name": "testudo-freeradius", "version": version, "revision": int(revision),
         "prefix": prefix, "target": target, "files": files},
        sys.stdout, indent=1, sort_keys=True)
    sys.stdout.write("\n")


if __name__ == "__main__":
    main()
