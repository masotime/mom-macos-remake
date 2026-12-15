"""Lossless storage for completed 1440p QA screenshots, outside the game.

The recorder writes a fast PNG during play. Check encoder success, file
size and dimensions when archiving. Only an explicit evidence audit
needs to reconstruct the recorder's PNG bytes.
"""
import argparse
from concurrent.futures import ThreadPoolExecutor
from contextlib import contextmanager
import ctypes
from functools import cache
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import struct
import subprocess
import sys
import tempfile
from urllib.parse import unquote

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
SIZE = (2560, 1440)
EFFORT = 7

if sys.platform == "darwin":
    _libc = ctypes.CDLL(None)
    _clonefile = _libc.clonefile
    _clonefile.argtypes = [ctypes.c_char_p, ctypes.c_char_p, ctypes.c_uint32]
    _clonefile.restype = ctypes.c_int
    _listxattr = _libc.listxattr
    _listxattr.argtypes = [ctypes.c_char_p, ctypes.c_char_p, ctypes.c_size_t, ctypes.c_int]
    _listxattr.restype = ctypes.c_ssize_t


def clone(src, dst):
    """Make an independent copy on APFS. Return False for the ordinary copy fallback."""
    if sys.platform != "darwin":
        return False
    # CLONE_NOFOLLOW | CLONE_NOOWNERCOPY
    return _clonefile(os.fsencode(src), os.fsencode(dst), 3) == 0


def _has_metadata(path):
    if sys.platform == "darwin":
        # Python's os.listxattr is unavailable on this platform. Keep the
        # source when the attribute list is nonempty or cannot be read.
        return _listxattr(os.fsencode(path), None, 0, 1) != 0
    return hasattr(os, "listxattr") and bool(os.listxattr(path))


def resolve(path):
    """Map a logical PNG path to the actual stored file, rejecting stale twins."""
    png = path.with_suffix(".png")
    jxl = png.with_suffix(".jxl")
    if jxl.exists():
        if png.exists():
            raise ValueError(f"Two versions of {png}. Check both before proceeding.")
        return jxl
    return png


def images(folder):
    return sorted(p for p in folder.iterdir() if p.suffix in {".png", ".jxl"} and p.is_file())


def size(path):
    if path.suffix == ".jxl":
        if not shutil.which("jxlinfo"):
            raise RuntimeError("Install jpeg-xl for jxlinfo to inspect archived screenshots")
        info = subprocess.check_output(["jxlinfo", path.resolve()], text=True)
        match = re.search(r"JPEG XL image, (\d+)x(\d+)", info)
        if not match:
            raise ValueError(f"Bad JPEG XL header in {path}")
        return tuple(map(int, match.groups()))
    with path.open("rb") as fp:
        if fp.read(16) != b"\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR":
            raise ValueError(f"Bad PNG header in {path}")
        return struct.unpack(">II", fp.read(8))


def viewer(template, site, *folders):
    """Embed the physical filenames. Offline file:// pages cannot fetch a manifest."""
    files = sorted(p.relative_to(site).with_suffix("").as_posix()
                   for folder in folders for p in (site/folder).rglob("*.jxl"))
    if template.count("/*__JXL__*/[]") != 1:
        raise ValueError("Check the screenshot list in the viewer template")
    return template.replace("/*__JXL__*/[]", json.dumps(files).replace("<", r"\u003c"))


@contextmanager
def png_reader(has_jxl):
    """Build the Go helper once per batch, only when reconstructing PNG bytes."""
    if not has_jxl:
        yield Path.read_bytes
        return
    if not shutil.which("djxl"):
        raise RuntimeError("Install jpeg-xl for djxl to read archived screenshots")
    with tempfile.TemporaryDirectory(prefix="mom-shotpng-") as tmp:
        helper = Path(tmp)/"shotpng"
        subprocess.run([sys.executable, HERE/"with_go_cache.py", "go", "build",
                        "-mod=readonly", "-buildvcs=false", "-o", helper, "./macos/shotpng"], cwd=ROOT, check=True)

        def read(path):
            if path.suffix == ".jxl":
                return subprocess.check_output([helper, path.resolve()])
            return path.read_bytes()

        yield read


def _check_path(path):
    if path.is_symlink() or path.resolve() != path.absolute() or path.parent.name not in {"captures", "frames"}:
        raise ValueError(f"Expected a local raw capture file: {path}")
    if path.suffix != ".png" or any(p.endswith(".app") or p in ("original", "GameData") for p in path.parts):
        raise ValueError(f"Not a raw screenshot: {path}")


def _pack(path, effort, reuse=None, initial=None):
    _check_path(path)
    if initial is None:
        initial = path.stat()
    if initial.st_nlink != 1 or size(path) != SIZE or getattr(initial, "st_flags", 0):
        return path
    if _has_metadata(path):
        return path
    dest = path.with_suffix(".jxl")
    if dest.exists():
        raise FileExistsError(dest)
    with tempfile.TemporaryDirectory(dir=path.parent, prefix=".encoding-") as tmp:
        staged = Path(tmp)/dest.name
        try:
            if reuse is None or not clone(reuse, staged):
                subprocess.run(["cjxl", path.absolute(), staged.absolute(), "-d", "0", "-e", str(effort),
                                "--strip_alpha=0", "--keep_invisible=1", "--num_threads=0", "--quiet"], check=True)
            if not 0 < staged.stat().st_size < initial.st_size or size(staged) != SIZE:
                return path
        except subprocess.CalledProcessError as error:
            # An interrupted recording can leave a PNG with a valid header
            # but no end chunk. Keep it and continue with the other captures.
            print(f"Keeping {path} ({error.cmd[0]} exited with {error.returncode})", file=sys.stderr)
            return path
        os.chmod(staged, stat.S_IMODE(initial.st_mode))
        os.utime(staged, ns=(initial.st_atime_ns, initial.st_mtime_ns))
        current = path.lstat()
        if current.st_ino != initial.st_ino or current.st_ctime_ns != initial.st_ctime_ns:
            raise RuntimeError(f"Screenshot changed during compression: {path}")
        # Publish without clobbering an existing destination. The temporary
        # name disappears on exit. A crash can leave both formats, never none.
        os.link(staged, dest)
        path.unlink()
    return dest


def pack(paths, jobs=4, effort=EFFORT):
    paths = list(dict.fromkeys(paths))
    if not paths:
        return []
    if not shutil.which("cjxl") or not shutil.which("jxlinfo"):
        raise RuntimeError("Install jpeg-xl to archive screenshots")
    # Only equal-sized files can be duplicates. Remember the original stat
    # so an edit between grouping and encoding cannot inherit a stale clone.
    by_size = {}
    for path in paths:
        _check_path(path)
        info = path.stat()
        by_size.setdefault(info.st_size, []).append((path, info))
    groups = {}
    for length, candidates in by_size.items():
        if len(candidates) == 1:
            groups[length] = candidates
            continue
        for path, info in candidates:
            with path.open("rb") as f:
                key = hashlib.file_digest(f, "sha256").digest()
            groups.setdefault(key, []).append((path, info))

    def pack_group(group):
        reuse = None
        for path, info in group:
            archived = _pack(path, effort, reuse, info)
            if archived.suffix == ".jxl":
                reuse = archived

    with ThreadPoolExecutor(max_workers=jobs) as workers:
        list(workers.map(pack_group, groups.values()))
    return [resolve(path) for path in paths]


@cache
def linked_pngs():
    """Keep direct local links, including shorthand paths in the campaign log."""
    links = set()
    for folder in (ROOT/"docs", HERE):
        for doc in folder.rglob("*.md"):
            body = doc.read_text()
            for link in re.findall(r"(?:dist|\.build)/[\w.%/-]+\.png", body):
                links.add(ROOT/unquote(link))
            for link in re.findall(r"(?<![/\w-])[\w-]+/captures/[\w-]+\.png", body):
                links.add(ROOT/".build/campaign"/link)
    return links


def archive_new(pairs, keep_png=False):
    """Pack new captures. A destination of None means the gallery owns its captures."""
    if keep_png or not all(shutil.which(tool) for tool in ("cjxl", "jxlinfo")):
        return
    linked = linked_pngs()
    pending = [src for src, dst in pairs if src.suffix == ".png"
               and src not in linked and dst not in linked and (dst is None or not dst.exists())
               and src.resolve() == src.absolute()]
    if pending:
        print(f"Checking {len(pending)} new screenshots for lossless JPEG XL storage", flush=True)
        pack(pending)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folders", nargs="+", type=Path, help="finished raw captures or frames directories")
    parser.add_argument("--jobs", type=int, default=4)
    parser.add_argument("--effort", type=int, choices=range(1, 10), default=EFFORT)
    args = parser.parse_args()
    paths = [p for folder in args.folders for p in images(folder.resolve(strict=True))
             if p.suffix == ".png" and p not in linked_pngs()]
    results = pack(paths, args.jobs, args.effort)
    print(f"Archived {sum(p.suffix == '.jxl' for p in results)} of {len(results)} PNGs")


if __name__ == "__main__":
    main()
