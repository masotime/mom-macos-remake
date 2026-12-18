"""Compare the 14 performances side by side at the original 30 poses per second."""

import argparse
from html import escape
import json
from pathlib import Path
from subprocess import run
from tempfile import TemporaryDirectory
from zipfile import ZipFile

import numpy as np

from review import REELS, ROOT
from wardrobe import CAST


SHOTS = {
    "study": "Discovery", "summon": "Summoning", "cast": "Banishment",
    "defend": "Defense", "surrender": "Surrender", "vision": "Apparition",
    "vortex": "Mastery",
}
FFMPEG = ["ffmpeg", "-hide_banner", "-nostdin", "-loglevel", "error", "-xerror", "-n"]
FPS = 30


def joined(stem, poses):
    """Read the actual motion layout. A new fitting needs no edit to this list."""
    if stem.startswith("vision-"):
        return False
    with np.load(ROOT/"motion"/f"{stem}.npz", allow_pickle=False) as archive:
        shape = archive["d2"].shape
    if shape[1] >= poses and shape[-1] == 3:
        if len(shape) == 4 and shape[0] == 1:
            return True
        if len(shape) == 5 and shape[0] == 2:
            return False
    raise ValueError(f"Unexpected motion layout for {stem} bound to {poses} poses, got {shape}")


def backdrop(role, cuts, chapter, directory):
    """Keep names and markings clear of the silhouette even at full extension."""
    cards = []
    for i, (wizard, sewn) in enumerate(zip(CAST, cuts, strict=True)):
        colour = "#ffd181" if sewn else "#dfdfda"
        diamond = '<path fill="#fdc372" d="M384 637 l13 13 -13 13 -13 -13z"/>' if sewn else ""
        cards.append(f"""
          <g transform="translate({i%5*768} {i//5*720})">
            <rect x="3" y="3" width="762" height="714" rx="5" fill="url(#lamp)"/>
            <path d="M235 650 H533" stroke="#53767c" opacity=".55" stroke-width="1.6"/>
            <text x="384" y="699" font-size="39" fill="{colour}">{escape(wizard.name)}</text>
            {diamond}
          </g>""")
    if role == "vision":
        legend, count = "Head and shoulders", "All 14 close-ups"
    else:
        legend, count = "Gold marks the joined robe", f"{sum(cuts)} of {len(cuts)} wizards"
    colour = "#ffd181" if any(cuts) else "#dfdfda"
    svg = directory/"grid.svg"
    svg.write_text(f"""<svg xmlns="http://www.w3.org/2000/svg" width="3840" height="2160"
        text-anchor="middle" font-family="Georgia,serif">
      <defs><radialGradient id="lamp" cx="48%" cy="47%" r="72%">
        <stop offset="0" stop-color="#35484e"/><stop offset=".69" stop-color="#182a31"/>
        <stop offset="1" stop-color="#102026"/>
      </radialGradient></defs>
      <rect width="3840" height="2160" fill="#08161a"/>
      {''.join(cards)}
      <g transform="translate(3456 1440)" font-family="Helvetica Neue,Helvetica,sans-serif">
        <text y="122" font-size="29" font-weight="bold" letter-spacing="6" fill="#cba269">CHAMBER CAST</text>
        <text y="205" font-size="36" letter-spacing="4" fill="#afc9cc">{chapter}</text>
        <text y="318" font-family="Georgia,serif" font-size="84" fill="#ffdfaa">{SHOTS[role]}</text>
        <path d="M-235 381 H235" stroke="#9f8359" stroke-width="1.5"/>
        <path fill="{colour}" opacity="{int(any(cuts))}" d="M0 365 l16 16 -16 16 -16 -16z"/>
        <text y="470" font-size="37" fill="{colour}">{legend}</text>
        <text y="529" font-size="32" fill="#b7c6c7">{count}</text>
        <text y="643" letter-spacing="3" font-size="24" fill="#92aeae">CUTSCENE STUDIO</text>
      </g></svg>""", encoding="utf-8")
    path = directory/"grid.png"
    run(["rsvg-convert", "-o", path, svg], check=True)
    return path


def chapter_movie(role, number, work, directory):
    # Scale the long axis once. The remaining part of each cell is transparent.
    cuts, inputs, filters, positions = [], [], [], []
    count = None
    height = 568 if role == "vision" else 638
    for i in range(len(CAST)):
        stem = f"{role}-{i:02}"
        with ZipFile(REELS/f"{stem}.reel") as reel:
            spec = json.loads(reel.read("take.json"))
            count = count or len(spec["hand"])
            if (spec["role"], spec["wizard"], spec["fps"], len(spec["hand"])) != (role, i, FPS, count):
                raise ValueError(f"Cannot synchronize {stem}")
            cuts.append(joined(stem, count))
            for n in range(count):
                (directory/f"{i}-{n:03}.webp").write_bytes(reel.read(f"{n:03}.webp"))
        width = 2*round(height*spec["width"]/spec["height"]/2)
        x, y = i%5*768+(768-width)//2, i//5*720+6+(648-height)//2
        inputs.extend(["-threads", "1", "-framerate", str(FPS), "-i", directory/f"{i}-%03d.webp"])
        positions.append(f"{x}_{y}")
        filters.append(f"[{i+1}:v]scale={width}:{height}:flags=lanczos,format=rgba[p{i}]")

    plate = backdrop(role, cuts, number, directory)
    streams = "".join(f"[p{i}]" for i in range(len(CAST)))
    filters.append(f"{streams}xstack=inputs={len(CAST)}:layout={'|'.join(positions)}:fill=0x00000000[cast]")
    filters.append("[0:v][cast]overlay=format=rgb:shortest=1,"
                   "scale=out_color_matrix=bt709:flags=accurate_rnd+full_chroma_int,format=yuv420p[out]")
    run([*FFMPEG, "-filter_complex_threads", "3", "-threads", "1", "-loop", "1",
         "-framerate", str(FPS), "-i", plate, *inputs, "-filter_complex", ";".join(filters),
         "-map", "[out]", "-frames:v", str(count), "-c:v", "libx264", "-threads", "5",
         "-preset", "slow", "-crf", "18", "-colorspace", "bt709", "-color_primaries", "bt709",
         "-color_trc", "bt709", "-g", "60", work/f"{role}.mp4"], check=True)
    print(f"{role}  {count} frames  {sum(cuts)} joined", flush=True)
    return count


def export(roles, out):
    if out.exists():
        raise FileExistsError(out)
    with TemporaryDirectory(dir=out.parent) as temp:
        work = Path(temp)
        meta = [";FFMETADATA1", "title=The chamber cast"]
        playlist = ["ffconcat version 1.0"]
        start = 0
        for i, role in enumerate(roles, 1):
            # Release the intermediate WebPs before opening the next group.
            with TemporaryDirectory(dir=work) as folder:
                frames = chapter_movie(role, f"{i:02}  /  {len(roles):02}", work, Path(folder))
            playlist.append(f"file {role}.mp4")
            meta.extend(["[CHAPTER]", f"TIMEBASE=1/{FPS}", f"START={start}",
                         f"END={start+frames}", f"title={SHOTS[role]}"])
            start += frames
        (work/"list.ffconcat").write_text("\n".join(playlist)+"\n")
        (work/"chapters.ffmeta").write_text("\n".join(meta)+"\n")
        run([*FFMPEG, "-f", "concat", "-i", "list.ffconcat", "-i", "chapters.ffmeta",
             "-map", "0:v:0", "-map_metadata", "1", "-map_chapters", "1",
             "-c", "copy", "-movflags", "+faststart", "chapters.mp4"], cwd=work, check=True)
        (work/"chapters.mp4").replace(out)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", type=Path, required=True, help="New MP4 file")
    parser.add_argument("--roles", choices=SHOTS, nargs="+", default=list(SHOTS))
    args = parser.parse_args()
    export(list(dict.fromkeys(args.roles)), args.out)
