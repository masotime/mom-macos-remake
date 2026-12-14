"""Cross-reference local QA saves by timestamp, run, step and displayed turn."""
from collections import defaultdict
import csv
import gzip
import hashlib
import re


def index(base, dest, archive, runs, records):
    """Archive only the QA saves backed by a command. Ignore player saves."""
    latest = {s["ref"]: s["step"] for s in records}
    lookup = defaultdict(list)
    seen = {}
    for item in records:
        key = item["ref"]
        if item["step"] != latest[key]:
            item["state"] = "superseded"
            continue
        path = base/(key+".magic-save")
        payload = path.read_bytes()
        # Match the exact time and UTC offset recorded by the game loader.
        head = gzip.decompress(payload)[:500]
        stamp = re.search(rb'"date":"([-0-9]+)T([0-9:.]+)([+-]\d\d):(\d\d)"', head)
        if stamp:
            day,time,hr,minutes = [x.decode("ascii") for x in stamp.groups()]
            lookup[f"{day} {time} {hr}{minutes}"].append(key)
        item["state"] = "available"
        item["sha256"] = hashlib.sha256(payload).hexdigest()
        seen[key] = item
        archive(path, dest.parent/"Playtest Saves"/(key+".magic-save"))
    for run, info in runs.items():
        log = base/run/"play.log"
        if not log.exists():
            continue
        with log.open(errors="replace") as fp:
            start = re.search(r"Restored campaign from ([-0-9]+ [0-9:.]+ [+-]\d{4}) \S+ \(turn (\d+)\)", fp.read(1800))
        if not start:
            continue
        turn = int(start.group(2))+1
        matches = lookup.get(start.group(1), [])
        if len(matches) == 1:
            ref = matches[0]
            if seen[ref]["turn"] != turn:
                raise ValueError(f"Checkpoint does not match {run} on T{turn}")
            info["checkpoint"] = ref
        else:
            # A reused label may refer to an entirely different turn today.
            info["checkpoint"] = f"T{turn} (original save unavailable)"
    with (dest/"checkpoints.tsv").open("w", newline="") as f:
        writer = csv.DictWriter(f, fieldnames=["ref","turn","step","state","sha256"], delimiter="\t", lineterminator="\n")
        writer.writeheader()
        writer.writerows(records)
    return seen
