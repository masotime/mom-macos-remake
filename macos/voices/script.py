"""Create a private English recording script from the owner's 1.31 installation.

The output is game data. Never check it or the recordings into source control.
"""
import argparse
from dataclasses import asdict, dataclass
from hashlib import sha256
import json
import os
from pathlib import Path
import re
from struct import unpack_from

ROOT = Path(__file__).resolve().parents[2]
LOCAL = ROOT / ".build" / "voices"
CAST = ("Merlin", "Raven", "Sharee", "Lo Pan", "Jafar", "Oberic", "Rjak", "Sss'ra",
        "Tauron", "Freya", "Horus", "Ariel", "Tlaloc", "Kali")
SPOKEN = {"Sss'ra": "Sess-rah", "Rjak": "Ryak", "Tlaloc": "Tlah-lock"}
# Ordinary play uses 41 groups. Imported DOS campaigns can carry messages
# from the remaining groups as pending proposals, refusals or replies.
GROUPS = range(1, 74)
TAKES = 383 + 17 + 102 * len(CAST)
ARCHIVE = "4c02c445a364cffb513f2a7a67432a75877487116a6d3e129ae11ee913ed5653"
PROMPTS = "ebd50c9fc7da1354d71b00b6147811ede0ceca37fc427ee31dfd88ff5bbea190"
HEADINGS = {"main": 0, "treaty": 1, "actions": 2, "war-target": 6, "ally-target": 7,
            "tribute": 12, "learn": 13, "pay": 14, "receive": 15}


@dataclass(frozen=True)
class Take:
    cue: str
    text: str


def verified(raw, digest, name):
    if sha256(raw).hexdigest() != digest:
        raise ValueError(f"Unrecognized {name}. Expected the English Classic 1.31 data.")
    return raw


def records(raw):
    verified(raw, ARCHIVE, "DIPLOMSG.LBX")
    index, messages = unpack_from("<II", raw, 8)
    for group in GROUPS:
        count, = unpack_from("<H", raw, index + 8 + 6 * group)
        for i in range(count):
            offset = messages + 4 + 200 * (group * 15 + i)
            record = raw[offset:offset + 200].split(b"\0", 1)[0]
            variant = f"{group:02d}.{i + 1:02d}"
            # Same unexpanded record as dialogue.Archive.Choose in the game.
            yield variant, variant + "-" + sha256(record).hexdigest()[:16], record


def offers(raw):
    fields = verified(raw, PROMPTS, "prompts").decode("ascii").split("\0")
    for key, i in HEADINGS.items():
        text = fields[i].strip()
        if text.endswith(":"):
            text = text[:-1] + (" this." if key == "receive" else "?")
        yield Take(key, text)
    for kind, pairs in (("request", ((8, 9), (10, 11))), ("incentive", ((16, 18), (17, None)))):
        for index, (start, end) in enumerate(pairs, 1):
            # Amounts and spells are printed on screen. Do not read a made-up
            # number or name over an actual offer.
            for what, noun in (("gold", 4), ("spell", 3)):
                text = fields[start] + "this" + fields[noun]
                if end is not None:
                    text += fields[end]
                if kind == "incentive":
                    text += "?"
                yield Take(f"{kind}-{index}-{what}", text)


def address(text, variant, player):
    """Keep stock names in the sentence. Adapt only the spoken custom address."""
    if variant == "04.01":
        return (player or "Wizard") + "."
    if player:
        if variant == "72.02":
            player += "'s"
        if variant in {"01.01", "01.10", "01.15", "04.10", "04.14", "05.01", "05.09", "15.01", "15.02",
                       "15.03", "15.07", "16.01", "16.03", "17.02", "18.05", "18.06", "19.06", "50.01"}:
            text = text.replace(" \x80", ", \x80")
        if variant in {"19.01", "39.09"}:
            text = text.replace(" \x80 ", ", \x80, ")
        if variant == "40.01":
            text = text.replace("\x80 ", "\x80, ")
        return text.replace("\x80", player)
    if variant in {"51.01", "52.01", "52.04", "53.01", "56.05"}:
        return text.replace("\x81 and \x80", "You and I" if variant == "52.04" else "you and I")
    if variant in {"18.03", "19.03", "40.05", "41.01", "41.05", "42.01", "42.02",
                   "42.03", "49.01", "49.04", "49.06", "68.03", "69.03", "70.01", "71.05"}:
        return text.replace("\x80", "wizard" if variant in {"19.03", "49.01"} else "one")
    if variant == "39.04":
        return text.replace("the \x80", "this")
    if variant == "40.03":
        return text.replace("\x80", "you")
    if variant == "72.02":
        return text.replace("\x80", "your")
    # Vocatives at either end or in the middle of a sentence.
    text = re.sub(r"^\x80,?\s+", "", text)
    return re.sub(r",? \x80", "", text)


def spoken(variant, record, speaker, player=""):
    """Freeze only facts that can be known at recording time."""
    text = record.decode("latin-1").strip()
    # No date until a campaign is running.
    if "\x90" in text:
        text = "Today, " + text.split("\x90, ", 1)[1]
    # Avoid adjacent determiner, noun or article duplicates when generalizing
    # the variable part. Slot 55.05 omits the space after the ally's name.
    text = (text.replace("the \x84 of \x83", "my city")
            .replace("the \x91 spell", "that spell")
            .replace("\x8c spell", "spell")
            .replace("\x88 gold", "gold")
            .replace("a \x8e", "\x8e")
            .replace("\x8e\x8d", "\x8e \x8d")
            .replace("spell of \x8c", "spell")
            .replace("the spell of \x89", "that spell")
            .replace("\x93an ", "\x93 an ")
            .replace("the \x92 ", "this ")
            .replace("this \x94 ", "this ")
            .replace("\x94 ", "this "))
    # The archived text has a few doubled words, spelling and spacing errors.
    # Keep the original bytes for page selection, captions and cue hashes.
    text = (text.replace("ammassing", "amassing")
            .replace("terrritory", "territory")
            .replace("sensless", "senseless")
            .replace("angrered", "angered"))
    if variant == "06.03":
        text = text.replace("you to ", "you too ")
    if variant == "27.01":
        text = text.replace(".If", ". If")
    if variant == "60.04":
        text = text.replace("the \x81", "\x81")
    if variant == "64.01":
        text = text.replace("immpossible", "impossible")
    if variant == "65.01":
        text = text.replace("\x8c", "that spell")
    if variant == "09.11":
        text = text.replace("both by", "by")
    if variant == "25.01":
        text = text.replace("closes to", "closer to")
    if variant == "42.02":
        text = text.replace("\x81 ", "\x81, ")
    if variant == "52.03":
        text = text.replace(" \x81 ", ", \x81, ")
    if variant == "56.02":
        text = text.replace("\x92", "enemy")
    text = address(text, variant, player)
    replacements = {
        "\x81": speaker, "\x82": "that wizard", "\x83": "my city", "\x85": "that wizard",
        "\x87": "that wizard", "\x88": "gold", "\x8a": "gold",
        "\x89": "that spell", "\x8b": "treaty", "\x91": "that spell",
        "\x8c": "spell", "\x8d": "creature", "\x8e": "a", "\x8f": "treaty",
        "\x92": "our enemy", "\x93": "that wizard",
    }
    for marker, word in replacements.items():
        text = text.replace(marker, word)
    text = " ".join(text.split())
    if not text.isascii() or not text.isprintable() or not text:
        raise ValueError(f"Unhandled substitution in {variant}")
    return text[0].upper() + text[1:]


def script(source, actor):
    files = {p.name.upper(): p for p in source.iterdir()}
    speaker = SPOKEN.get(CAST[actor], CAST[actor])
    for variant, cue, record in records(files["DIPLOMSG.LBX"].read_bytes()):
        yield Take(cue, spoken(variant, record, speaker))
        if b"\x80" in record:
            for i, name in enumerate(CAST):
                yield Take(f"{cue}-{i:02d}", spoken(variant, record, speaker, SPOKEN.get(name, name)))
    if "DIPLO131.DAT" in files:
        prompts = files["DIPLO131.DAT"].read_bytes()[:447]
    else:
        exe = files["WIZARDS.EXE"].read_bytes()
        prompts = exe[0x2e256:0x2e339] + exe[0x2e360:0x2e3bc] + exe[0x2e3fc:0x2e47c]
    yield from offers(prompts)


def write_script(source, actor, folder):
    takes = list(script(source, actor))
    if len(takes) != TAKES or len({t.cue for t in takes}) != len(takes):
        raise ValueError("Unexpected coverage of the 1.31 script")
    folder.mkdir(mode=0o700, parents=True, exist_ok=True)
    path = folder / f"wizard-speech-{actor:02d}.jsonl"
    with path.open("w", encoding="utf-8") as f:
        for take in takes:
            print(json.dumps(asdict(take), ensure_ascii=True), file=f)
    print(f"{CAST[actor]:8} {len(takes):4} takes, {sum(len(t.text) for t in takes):6} characters")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, default=os.environ.get("MOM_DATA"))
    parser.add_argument("--out", type=Path, default=LOCAL / "scripts")
    parser.add_argument("--actor", type=int, choices=range(len(CAST)))
    args = parser.parse_args()
    if not args.data:
        parser.error("Set MOM_DATA or pass --data with your local Classic directory.")
    for i in range(len(CAST)) if args.actor is None else [args.actor]:
        write_script(args.data, i, args.out)


if __name__ == "__main__":
    main()
