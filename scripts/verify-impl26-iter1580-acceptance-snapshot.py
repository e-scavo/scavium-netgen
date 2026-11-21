#!/usr/bin/env python3
"""Stable fingerprint for full PhaseX acceptance, including process-boundary stages.

Unlike the package runner, the full acceptance must reject changes made while
transversal and multiprocess scripts execute, after the package tests finished.
"""
import hashlib
import os
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
SUFFIXES = {'.go', '.sql', '.json', '.yaml', '.yml', '.toml', '.txt', '.html', '.tmpl', '.tpl', '.xml', '.csv', '.pem', '.graphql', '.js', '.mjs', '.cjs', '.ts', '.tsx', '.jsx', '.css', '.template', '.wasm', '.bin', '.dat'}


def fingerprint(root: Path = ROOT, go_identity: str = None, go_environment: str = None, packages: str = None) -> str:
    if go_identity is None:
        go_identity = subprocess.check_output(['go', 'version'], cwd=root, text=True)
    if go_environment is None:
        go_environment = subprocess.check_output(['go', 'env', 'GOOS', 'GOARCH', 'GOFLAGS', 'CGO_ENABLED', 'GOEXPERIMENT', 'GOTOOLCHAIN', 'GOWORK', 'GOENV', 'GODEBUG', 'CGO_CFLAGS', 'CGO_CPPFLAGS', 'CGO_CXXFLAGS', 'CGO_LDFLAGS'], cwd=root, text=True)
    if packages is None:
        packages = subprocess.check_output(['go', 'list', './...'], cwd=root, text=True)
    digest = hashlib.sha256()
    for p in sorted(root.rglob('*')):
        if not p.is_file():
            continue
        rel = p.relative_to(root)
        if any(part.startswith('.') for part in rel.parts):
            continue
        if p.suffix not in SUFFIXES and p.name not in ('go.mod', 'go.sum', 'Makefile') and not (rel.parts[0] == 'scripts' and p.suffix in ('.sh', '.py')):
            continue
        digest.update(str(rel).encode()); digest.update(b'\0')
        digest.update(p.read_bytes()); digest.update(b'\0')
    for field in (go_identity, go_environment, packages):
        digest.update(field.encode()); digest.update(b'\0')
    return digest.hexdigest()


if __name__ == '__main__':
    print(fingerprint())
