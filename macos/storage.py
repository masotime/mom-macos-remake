"""Read-only APFS accounting for local builds and screenshot galleries.

Count whole file data streams across a set of disjoint project directories.
Separate references outside that set from bytes held only by that set.
Snapshots and filesystem metadata are outside the scope of this report.
"""
import argparse
from collections import Counter
import ctypes
import os
from pathlib import Path
import stat
import struct
import sys


def apfs_reader():
    # Darwin sys/attr.h. Extended fields are packed in bit order, aligned
    # to four bytes. Request the returned mask so unsupported fields fail.
    returned = 0x80000000
    extended = 0x08 | 0x100 | 0x1000  # PRIVATESIZE, CLONEID, CLONE_REFCNT
    request = struct.pack("=HH5I", 5, 0, returned, 0, 0, 0, extended)
    result = struct.Struct("=6IqQI")
    buffer = ctypes.create_string_buffer(result.size)
    options = 0x01 | 0x08 | 0x20  # NOFOLLOW, PACK_INVAL_ATTRS, ATTR_CMN_EXTENDED
    get = ctypes.CDLL(None, use_errno=True).getattrlist
    get.argtypes = [ctypes.c_char_p, ctypes.c_char_p, ctypes.c_void_p, ctypes.c_size_t, ctypes.c_ulong]
    get.restype = ctypes.c_int

    def attributes(path):
        if get(os.fsencode(path), request, buffer, result.size, options):
            error = ctypes.get_errno()
            raise OSError(error, os.strerror(error), path)
        size, common, _, _, _, mask, private, clone, links = result.unpack(buffer.raw)
        if (size, common, mask) != (result.size, returned, extended) or not clone or not links:
            raise ValueError(f"Missing APFS clone information for {path}")
        return private, clone, links

    return attributes


def scan(directory, attributes, streams):
    counts = Counter()
    files = 0

    def visit(folder):
        nonlocal files
        with os.scandir(folder) as entries:
            for entry in entries:
                info = entry.stat(follow_symlinks=False)
                if stat.S_ISDIR(info.st_mode):
                    visit(entry.path)
                elif stat.S_ISREG(info.st_mode):
                    files += 1
                    allocated = info.st_blocks * 512
                    if not allocated:
                        continue
                    private, clone, refs = attributes(entry.path)
                    if info.st_nlink != 1 or private != (allocated if refs == 1 else 0):
                        raise ValueError(f"Hard link or partially shared data at {entry.path}")
                    key = info.st_dev, clone
                    record = allocated, refs
                    if streams.setdefault(key, record) != record:
                        raise ValueError(f"Clone changed during scan at {entry.path}")
                    counts[key] += 1

    visit(directory)
    return files, counts


def totals(counts, streams):
    paths = unique = exclusive = 0
    for key, copies in counts.items():
        size, refs = streams[key]
        if copies > refs:
            raise ValueError("Overlapping paths or changed APFS references. Retry on a quiet tree.")
        paths += copies * size
        unique += size
        if copies == refs:
            exclusive += size
    return paths, unique, exclusive


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("folders", nargs="*", type=Path, default=list(map(Path, (".build", "dist", "game"))))
    args = parser.parse_args()
    if sys.platform != "darwin":
        parser.error("Requires macOS and APFS clone attributes")
    roots = [p.resolve(strict=True) for p in args.folders]
    for i, root in enumerate(roots):
        if any(root.is_relative_to(p) or p.is_relative_to(root) for p in roots[:i]):
            parser.error("Choose disjoint folders")

    attributes = apfs_reader()
    streams, combined = {}, Counter()
    files = 0
    print("Folder\tFiles\tPath bytes\tUnique bytes\tExclusive bytes")
    for label, root in zip(args.folders, roots):
        n, counts = scan(root, attributes, streams)
        print(label, n, *totals(counts, streams), sep="\t")
        combined.update(counts)
        files += n
    if len(roots) > 1:
        print("Combined", files, *totals(combined, streams), sep="\t")


if __name__ == "__main__":
    main()
