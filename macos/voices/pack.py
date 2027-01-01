"""Package private, finished Ogg Vorbis takes for local use by the game."""
import argparse
from hashlib import sha256
import os
from pathlib import Path
import struct
from tempfile import TemporaryDirectory
import zipfile

if __package__:
    from .script import CAST, LOCAL, script
else:
    from script import CAST, LOCAL, script


MAX_BYTES = 2 << 20


def check_audio(raw, name):
    # The first Ogg page has one 30-byte Vorbis identification packet.
    if (not 58 <= len(raw) <= MAX_BYTES or raw[:6] != b"OggS\x00\x02"
            or raw[26:35] != b"\x01\x1e\x01vorbis"
            or struct.unpack_from("<IBI", raw, 35) != (0, 1, 44100)):
        raise ValueError(f"{name} must be mono 44100 Hz Ogg Vorbis, at most 2 MiB")


def check_bank(path, expected, full=False):
    with zipfile.ZipFile(path) as bank:
        if len(bank.namelist()) != len(expected) or set(bank.namelist()) != expected:
            raise ValueError(f"{path} has missing, duplicate or unexpected takes")
        for info in bank.infolist():
            if (info.compress_type != zipfile.ZIP_STORED or info.flag_bits & 1
                    or not 58 <= info.file_size <= MAX_BYTES):
                raise ValueError(f"Invalid entry {info.filename} in {path}")
            if full:
                check_audio(bank.read(info), info.filename)


def build_bank(recordings, destination, expected):
    destination.parent.mkdir(parents=True, exist_ok=True)
    # Only replace a bank once every required take is present and verified.
    with TemporaryDirectory(dir=destination.parent) as tmp:
        path = Path(tmp) / destination.name
        with zipfile.ZipFile(path, "x") as bank:
            for name in sorted(expected):
                raw = (recordings / name).read_bytes()
                check_audio(raw, name)
                bank.writestr(zipfile.ZipInfo(name), raw)
        check_bank(path, expected, full=True)
        path.replace(destination)


def names(source):
    # Names, unlike the lines themselves, are independent of speaking role.
    return {take.cue + ".ogg" for take in script(source, 0)}


def include_voices(source, data, store):
    """Only the numbered banks go into GameData. No masters, scripts or keys."""
    folder = Path(os.environ.get("MOM_VOICES") or LOCAL / "WizardVoices")
    banks = [folder / f"{actor:02d}.zip" for actor in range(len(CAST))]
    banks = [path for path in banks if path.is_file()]
    if not banks:
        return
    try:
        expected = names(source)
    except (KeyError, ValueError):
        # An optional default bank must not prevent an LBX-only or localized
        # build. A specifically requested pack should report the mismatch.
        if os.environ.get("MOM_VOICES"):
            raise
        return
    target = data / "WizardVoices"
    target.mkdir()
    for path in banks:
        check_bank(path, expected)
        store(path, target / path.name)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--data", type=Path, default=os.environ.get("MOM_DATA"))
    p.add_argument("--recordings", type=Path, default=LOCAL / "ogg")
    p.add_argument("--out", type=Path, default=LOCAL / "WizardVoices")
    p.add_argument("--actor", type=int, choices=range(len(CAST)))
    p.add_argument("--verify", action="store_true", help="check existing archives without writing")
    args = p.parse_args()
    if not args.data:
        p.error("Set MOM_DATA or pass --data with your local Classic directory.")
    expected = names(args.data)
    for actor in range(len(CAST)) if args.actor is None else [args.actor]:
        bank = args.out / f"{actor:02d}.zip"
        if args.verify:
            check_bank(bank, expected, full=True)
        else:
            build_bank(args.recordings / f"{actor:02d}", bank, expected)
        with bank.open("rb") as f:
            h = sha256()
            for block in iter(lambda: f.read(1 << 20), b""):
                h.update(block)
        print(h.hexdigest(), bank.name, f"({len(expected)} takes, {CAST[actor]})")


if __name__ == "__main__":
    main()
