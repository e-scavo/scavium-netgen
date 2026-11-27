#!/usr/bin/env python3
"""Stable fingerprint for full PhaseX acceptance, including process-boundary stages.

Unlike the package runner, the full acceptance must reject changes made while
transversal and multiprocess scripts execute, after the package tests finished.
"""
import hashlib
import os
import stat
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent
# Impl26/3053: fingerprint source by exclusion of known generated/runtime
# directories, not by file suffix. Extension allowlists silently miss go:embed
# assets with custom extensions, new contract fixtures and executable helpers.
# Keep runtime outputs out of the fingerprint so a test run does not invalidate
# itself while writing logs. Hidden source files such as .gitignore are included.
RUNTIME_ROOT_DIRS = frozenset({
    '.git', '.vscode', '.idea', 'logs', 'test-artifacts',
    'stress-artifacts', 'go123-compat-results',
    'impl26-sqlite-validation-2403',
})
RUNTIME_CACHE_DIRS = frozenset({'__pycache__', '.pytest_cache'})


def fingerprint(root: Path = ROOT, go_identity: str = None, go_environment: str = None, packages: str = None) -> str:
    if go_identity is None:
        go_identity = subprocess.check_output(['go', 'version'], cwd=root, text=True)
    if go_environment is None:
        go_environment = subprocess.check_output(['go', 'env', 'GOOS', 'GOARCH', 'GOFLAGS', 'CGO_ENABLED', 'GOEXPERIMENT', 'GOTOOLCHAIN', 'GOWORK', 'GOENV', 'GODEBUG', 'CGO_CFLAGS', 'CGO_CPPFLAGS', 'CGO_CXXFLAGS', 'CGO_LDFLAGS'], cwd=root, text=True)
    if packages is None:
        packages = subprocess.check_output(['go', 'list', './...'], cwd=root, text=True)
    digest = hashlib.sha256()
    # Impl26/3053: include all regular source-tree files except explicitly
    # excluded runtime/output trees. Unknown suffixes must not be ignored.
    # Never follow symlinks into untracked or external trees. A linked source
    # can change independently of the apparent repository snapshot.
    for p in sorted(root.rglob('*')):
        rel = p.relative_to(root)
        if rel.parts[0] in RUNTIME_ROOT_DIRS or any(
                part in RUNTIME_CACHE_DIRS for part in rel.parts):
            continue
        if p.is_symlink():
            raise ValueError('symlink in acceptance source tree: ' + str(rel))
        if p.is_dir():
            continue
        if not p.is_file():
            raise ValueError('nonregular source entry: ' + str(rel))
        # Recheck immediately before opening: fail closed if an entry was
        # swapped for a link during the source inventory.
        fd = os.open(p, os.O_RDONLY | getattr(os, 'O_NOFOLLOW', 0))
        try:
            if not stat.S_ISREG(os.fstat(fd).st_mode):
                raise ValueError('nonregular acceptance source: ' + str(rel))
            digest.update(str(rel).encode()); digest.update(b'\0')
            with os.fdopen(fd, 'rb', closefd=False) as stream:
                for chunk in iter(lambda: stream.read(1024 * 1024), b''):
                    digest.update(chunk)
            digest.update(b'\0')
        finally:
            os.close(fd)
    for field in (go_identity, go_environment, packages):
        digest.update(field.encode()); digest.update(b'\0')
    return digest.hexdigest()


if __name__ == '__main__':
    print(fingerprint())
