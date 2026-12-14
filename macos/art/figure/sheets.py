"""Check the Blender output before publishing any pose to Go's embed tree."""
from pathlib import Path
import struct
import zlib


def complete(path: Path) -> bool:
    try:
        with path.open("rb") as src:
            if src.read(8) != b"\x89PNG\r\n\x1a\n":
                return False
            header = data = False
            while raw := src.read(8):
                length, kind = struct.unpack(">I4s", raw)
                if length > 16 << 20:
                    return False
                payload = src.read(length)
                if len(payload) != length:
                    return False
                if zlib.crc32(payload, zlib.crc32(kind)) != struct.unpack(">I", src.read(4))[0]:
                    return False
                if not header:
                    if kind != b"IHDR" or struct.unpack(">IIBBBBB", payload) != (1120, 420, 8, 6, 0, 0, 0):
                        return False
                    header = True
                elif kind == b"IDAT":
                    data |= length > 0
                elif kind == b"IEND":
                    return data and length == 0 and not src.read(1)
    except (OSError, struct.error):
        return False
    return False
