#!/usr/bin/env python3
"""Writes a CycloneDX 1.5 SBOM for a FreeRADIUS build (ADR R1): FreeRADIUS
itself and every distribution package whose libraries its binaries and
modules load, with exact versions from the build image's package database.
Deterministic: the timestamp is SOURCE_DATE_EPOCH and the serial number is
derived from the content.

Usage: sbom.py <root> <prefix> <version> <revision> <elf>...
"""
import datetime
import hashlib
import json
import os
import subprocess
import sys
import uuid


def run(*args):
    return subprocess.run(args, capture_output=True, text=True).stdout


def libraries(elves):
    paths = set()
    for elf in elves:
        for line in run("ldd", elf).splitlines():
            parts = line.split("=>")
            if len(parts) == 2:
                p = parts[1].strip().split(" (")[0].strip()
                if p.startswith("/"):
                    paths.add(os.path.realpath(p))
    return sorted(paths)


def owner(path):
    out = run("dpkg-query", "-S", path).strip() or run("dpkg-query", "-S", path.replace("/usr/lib/", "/lib/", 1)).strip()
    if not out:
        return None
    pkg = out.split(":")[0].strip()
    arch = out.split(":")[1].split()[0] if out.count(":") > 1 else ""
    return pkg, arch


def main():
    root, prefix, version, revision = sys.argv[1:5]
    elves = sys.argv[5:]
    epoch = int(os.environ.get("SOURCE_DATE_EPOCH", "0"))
    target = os.environ.get("TARGET", "")
    distro = run("sh", "-c", ". /etc/os-release && echo $ID").strip()
    pkgs = {}
    for lib in libraries(elves):
        o = owner(lib)
        if o:
            pkgs.setdefault(o[0], o[1])
    components = [{
        "type": "application",
        "bom-ref": "freeradius-server",
        "name": "freeradius-server",
        "version": version,
        "licenses": [{"license": {"id": "GPL-2.0-or-later"}}],
        "purl": "pkg:generic/freeradius-server@%s?download_url=https://freeradius.org/ftp/pub/freeradius/freeradius-server-%s.tar.gz" % (version, version),
        "externalReferences": [{"type": "vcs", "url": "https://github.com/FreeRADIUS/freeradius-server/tree/release_%s" % version.replace(".", "_")}],
    }]
    for pkg in sorted(pkgs):
        ver = run("dpkg-query", "-W", "-f", "${Version}", pkg).strip()
        arch = pkgs[pkg] or run("dpkg-query", "-W", "-f", "${Architecture}", pkg).strip()
        components.append({
            "type": "library",
            "bom-ref": "deb:%s" % pkg,
            "name": pkg,
            "version": ver,
            "purl": "pkg:deb/%s/%s@%s?arch=%s&distro=%s" % (distro, pkg, ver, arch, target),
        })
    body = json.dumps(components, sort_keys=True).encode()
    bom = {
        "bomFormat": "CycloneDX",
        "specVersion": "1.5",
        "serialNumber": "urn:uuid:%s" % uuid.UUID(hashlib.sha256(body).hexdigest()[:32]),
        "version": 1,
        "metadata": {
            "timestamp": datetime.datetime.fromtimestamp(epoch, datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
            "component": {"type": "application", "bom-ref": "testudo-freeradius",
                          "name": "testudo-freeradius", "version": "%s-testudo%s" % (version, revision)},
        },
        "components": components,
        "dependencies": [
            {"ref": "testudo-freeradius", "dependsOn": ["freeradius-server"]},
            {"ref": "freeradius-server", "dependsOn": [c["bom-ref"] for c in components[1:]]},
        ],
    }
    json.dump(bom, sys.stdout, indent=1, sort_keys=True)
    sys.stdout.write("\n")


if __name__ == "__main__":
    main()
