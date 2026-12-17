"""Build a private, frame-synchronised comparison next to the local HD preview."""
import argparse
from base64 import b64encode
import csv
import json
from pathlib import Path
import subprocess
import tempfile

from cinema.edit import (FPS, SHOTS, TOTAL, fade, TITLE_GLINT, STAFF_ARC, TURRET_HIT,
                         WARD_HIT, FIRST_PASS, SECOND_PASS, LAST_HIT)
from picture import ORIGINAL, picture_digest
from preview import DEFAULT, PREVIEWS, ROOT

HERE = Path(__file__).resolve().parent
# Interesting moments within each shot, in frames since the cut.
STILLS = (124, 110, 184, 80, 69, 137, 63, 129, 61, 111, 88, 53, 109)
MARKS = ((1, SHOTS[1].fade[1], 'Simtex'), (2, SHOTS[2].fade[1], 'MicroProse'),
         (3, TITLE_GLINT, 'Title glint'), (4, 0, 'March'), (5, 0, 'Challenge'),
         (6, 0, 'Balcony'), (7, 0, 'Reply'), (8, 0, 'Threat'),
         (8, STAFF_ARC, 'Staff'), (9, TURRET_HIT, 'Lightning'),
         (9, TURRET_HIT + FPS, 'Falling masonry'),
         (10, 0, 'Invocation'), (11, WARD_HIT, 'Shield'), (12, 0, 'Reaction'),
         (13, FIRST_PASS, 'First pass'), (13, SECOND_PASS, 'Second pass'), (13, LAST_HIT, 'Last chord'))


def plate_list(raw):
    """Resolve the edit against known frame keys. Store only unique images."""
    keys, images, timeline, starts = {}, [], [], []
    with (HERE/'frames.tsv').open() as file:
        rows = list(csv.DictReader(file, delimiter='\t'))
    for shot in SHOTS.values():
        for i, offset in enumerate(shot.exposures):
            frame = len(timeline)
            row = rows[frame]
            if (row['Scene'], int(row['Frame']), int(row['Exposure'])) != (
                    f'OP{shot.number:02}', i, frame):
                raise ValueError(f'Unexpected exposure at {frame}')
            key = row['Frame key']
            source = raw/f'{shot.number-1:02}-{i:02}-{key}.png'
            if not source.is_file():
                raise ValueError(f'Wrong Classic frame at exposure {frame}')
            if key not in keys:
                keys[key] = len(images)
                images.append(b64encode(source.read_bytes()).decode('ascii'))
            timeline.append(keys[key])
            starts.append(shot.start+offset)
    if len(rows) != len(timeline):
        raise ValueError('Unexpected Classic edit')
    return images, timeline, starts


def still(movie, frame):
    jpg = subprocess.check_output([
        'ffmpeg', '-nostdin', '-v', 'error', '-xerror', '-ss', f'{frame/FPS:.8f}', '-i', movie,
        '-an', '-vf', 'scale=288:162:flags=lanczos', '-frames:v', '1', '-c:v', 'mjpeg', '-q:v',
        '2', '-f', 'image2pipe', '-',
    ])
    if not jpg:
        raise ValueError(f'No thumbnail at frame {frame}')
    return b64encode(jpg).decode('ascii')


def publish(data, folder):
    movie = folder/'Opening.mp4'
    if picture_digest(data/'INTRO.LBX') != ORIGINAL:
        raise ValueError('This comparison needs the Classic 1.31 edit')
    receipt = json.loads(movie.with_suffix('.json').read_text())
    if (receipt['frames'] != TOTAL or receipt['fps'] != FPS or
            receipt['file_sha256'] != picture_digest(movie)
            or receipt['picture_sha256'] != picture_digest(data/'Opening.mp4')
            or receipt['soundtrack_sha256'] != picture_digest(data/'Opening.f32')):
        raise ValueError('Preview differs from this build. Run preview.py again.')
    with tempfile.TemporaryDirectory() as temp:
        subprocess.run(['go', 'run', '-mod=readonly', './macos/opening', data.resolve(), temp],
                       check=True, cwd=ROOT)
        images, timeline, starts = plate_list(Path(temp))
    shots = [dict(name=s.name, start=s.start, end=s.start+s.count,
                  still=still(movie, s.start+sample))
             for s, sample in zip(SHOTS.values(), STILLS, strict=True)]
    alpha = [round(fade(s, i), 5) for s in SHOTS.values() for i in s.frames()]
    marks = [(SHOTS[n].start+k, label) for n, k, label in MARKS]
    js = json.dumps(dict(shots=shots, images=images, timeline=timeline, alpha=alpha,
                         fps=FPS, starts=starts, marks=marks), separators=(',', ':')).replace('<', r'\u003c')
    template = (HERE/'compare.html').read_text()
    marker = '/* LOCAL_MEDIA */'
    if template.count(marker) != 1:
        raise ValueError('Missing payload slot')
    page = folder/'Compare-opening.html'
    with tempfile.TemporaryDirectory(dir=folder) as temp:
        private = Path(temp)/page.name
        private.write_text(template.replace(marker, js))
        private.chmod(0o600)
        private.replace(page)
    print(f'{len(shots)} shots, {len(images)} images, {len(timeline)} exposures. Local only at {page}')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--data', type=Path, default=DEFAULT, help='Packaged GameData directory')
    parser.add_argument('--out', type=Path, default=PREVIEWS, help='Folder containing preview.py output')
    args = parser.parse_args()
    publish(args.data, args.out)
