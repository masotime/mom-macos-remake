"""Rebuild the opening one shot at a time. Requires no commercial data."""
import argparse
from pathlib import Path
import subprocess
import sys
import tempfile

from deliver import encode, inspect, join
from edit import SHOTS, TITLE_IN, LAST_HIT

HERE = Path(__file__).resolve().parent
SAMPLES = {1: 32, 2: 32, 3: 40, 4: 42, 5: 48, 6: 40, 7: 48, 8: 48, 9: 48, 10: 48,
           11: 44, 12: 64, 13: 44}


def render(number, base, working):
    cmd = [sys.executable, HERE/'shoot.py', '--base', base, '--shot', str(number),
           '--out', working]
    selected = ['--frames', f':{LAST_HIT}'] if number == 13 else []
    subprocess.run(cmd+selected+['--samples', str(SAMPLES[number])], check=True)
    if number == 3:
        subprocess.run(cmd+['--inscription', '--frames', f'{TITLE_IN+1}:', '--samples', '36'], check=True)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--base', type=Path, required=True, help='Neutral CC0 .blend')
    p.add_argument('--work', type=Path, required=True, help='Small, resumable reel cache')
    p.add_argument('--out', type=Path, required=True, help='Completed silent movie (.mp4)')
    p.add_argument('--replace', type=int, choices=SHOTS, nargs='+', default=[],
                   help='Also replace these finished shots')
    args = p.parse_args()
    if not args.base.is_file() or args.out.suffix != '.mp4':
        p.error("Supply a .blend library and an .mp4 output")
    reels = args.work/'reels'
    reels.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=args.work) as scratch:
        volume = Path(scratch)/'volume'
        subprocess.run(['xcrun', 'clang', '-O3', '-fobjc-arc', '-framework', 'Foundation',
                        '-framework', 'Metal', HERE/'atmosphere.m', '-o', volume], check=True)
        for number, shot in SHOTS.items():
            reel = reels/f'{number:02}.mp4'
            if reel.is_file() and number not in args.replace:
                inspect(reel, shot.count)
                continue
            with tempfile.TemporaryDirectory(dir=scratch) as plates:
                render(number, args.base, Path(plates))
                encode(Path(plates), volume, shot, reel)
    join(reels, args.out)


if __name__ == '__main__':
    main()
