"""Capture catalogue previews using the same GPU pixels as the audit."""
import argparse
import os
from pathlib import Path
import subprocess
import sys

from assets import readtraces, size
from register import HERE


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("stage", type=Path, help="parent of the suite output directories")
    p.add_argument("--current", action="store_true", help="export only the current build")
    a = p.parse_args()
    root = a.stage.resolve()
    pictures = root/"pictures"
    pictures.mkdir(parents=True, exist_ok=True)
    for name in (["after"] if a.current else ["before", "after"]):
        target = root/("catalogue-"+name)
        cmd = [sys.executable, HERE/"render.py", "--out", target]
        if name == "before":
            cmd.append("--before")
        cmd += ["cards", "index", "catalogue", "manual"]
        if name == "after":
            cmd += ["grimoire", "books", "study", "library"]
        subprocess.run(cmd, check=True,
                       env={**os.environ, "MOM_COVERAGE_PICTURES": str(pictures)})
        _, _, current = readtraces(target)
        recorded = readtraces(root/name)[2]
        if current != recorded:
            diff = {k for k in current.keys() | recorded.keys() if current.get(k) != recorded.get(k)}
            raise ValueError(f"{name} pictures differ from reference {len(diff)} {list(diff)[:8]}")
        for _, _, dims, rgba in current.values():
            if "%dx%d" % size(pictures/(rgba+".png")) != dims:
                raise ValueError(f"{name} preview has wrong size {rgba}")
        print(name, len(current), "catalogue entries")


if __name__ == "__main__":
    main()
