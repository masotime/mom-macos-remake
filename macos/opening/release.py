"""Prepare the thirteen independently playable, picture-only project assets."""
import argparse
from pathlib import Path
import shutil
import sys
import tempfile

if __package__:
    from . import picture
else:
    import picture


def prepare(movie, reels, folder):
    """Save only the index of the joined movie alongside the playable shots."""
    data = movie.read_bytes()
    region = picture.samples(data)
    if region.stop != len(data):
        raise ValueError('The joined cut must end with its media payload')
    (folder/picture.HEADER).write_bytes(data[:region.start])
    for name in picture.NAMES:
        shutil.copyfile(reels/name, folder/name)
    lines = [f'{picture.picture_digest(movie)}  {picture.MOVIE}\n']
    for name in (picture.HEADER, *picture.NAMES):
        lines.append(f'{picture.picture_digest(folder/name)}  {name}\n')
    (folder/picture.SUMS).write_text(''.join(lines))
    # Refuse a release if the muxer rewrote, interleaved or padded any sample.
    picture.assemble(folder)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('reels', type=Path, help='Freshly rendered, numbered silent MP4 files')
    parser.add_argument('out', type=Path, help='New staging folder for release files')
    args = parser.parse_args()
    if args.out.exists():
        parser.error('Choose an unused staging directory')
    sys.path.insert(0, str(Path(__file__).resolve().parent/'cinema'))
    from deliver import inspect, join
    from edit import SHOTS
    for n, shot in SHOTS.items():
        inspect(args.reels/f'{n:02}.mp4', shot.count)
    args.out.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=args.out.parent) as work:
        movie = Path(work)/picture.MOVIE
        join(args.reels, movie)
        ready = Path(work)/'reels'
        ready.mkdir()
        prepare(movie, args.reels, ready)
        ready.rename(args.out)
    print(f'Checked and prepared {args.out}')


if __name__ == '__main__':
    main()
