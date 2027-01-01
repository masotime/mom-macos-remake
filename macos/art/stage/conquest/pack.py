"""Index one Cycles performance for frame-accurate playback and scrubbing."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import json
import math
from pathlib import Path
from subprocess import run, PIPE
from tempfile import TemporaryDirectory
from zipfile import ZIP_STORED, ZipFile, ZipInfo

import cv2
import numpy as np


# The runtime draws the actors at 7x in both the studio and the game.
VIEW = {'study': (672, 672), 'defend': (560, 756), 'cast': (896, 1092), 'vision': (512, 512),
        'vortex': (672, 672), 'summon': (784, 784), 'surrender': (560, 756)}
VIEW['reply'] = VIEW['vision']


def frame(folder, spec, n, quality):
    source = folder/f'{n:03}.png'
    mark = json.loads(source.with_suffix('.json').read_text())['hand']
    if len(mark) != 2 or not all(math.isfinite(x) for x in mark):
        raise ValueError(f'{source} lacks a projected hand')
    art = cv2.imread(str(source), cv2.IMREAD_UNCHANGED)
    if art is None or art.shape != (spec['height'], spec['width'], 4):
        raise ValueError(f'Wrong size or missing alpha in {source}')
    width, height = VIEW[spec['role']]
    if spec['role'] in ('vision', 'reply') and art[spec['height']//2,spec['width']//2,3] < 96:
        raise ValueError(f'Empty portal centre in {source}')
    alpha = cv2.resize(art[:,:,3], (width,height), interpolation=cv2.INTER_AREA)
    x,y,w,h = cv2.boundingRect((alpha >= 96).astype(np.uint8))
    if not w or not h:
        raise ValueError(f'Empty actor in {source}')
    data = run(['cwebp', '-quiet', '-resize', str(width), str(height), '-sharp_yuv',
                '-q', str(quality), '-m', '4', '-alpha_q', '100', source, '-o', '-'],
               check=True, stdout=PIPE).stdout
    if data[:4] != b'RIFF' or data[8:16] != b'WEBPVP8X':
        raise ValueError(f'Missing alpha in {source}')
    return n, data, mark, (x,y,x+w,y+h)


def validate(role, boxes, path):
    width, height = VIEW[role]
    left, top, right, base = zip(*boxes)
    bounds = min(left), min(top), max(right), max(base)
    print(f'{path.name} extent {bounds}, foot {min(base)} to {max(base)}', flush=True)
    if role in ('vision', 'reply'):
        # The wide embroidered shoulders and feather fans continue
        # outside the disc. Every pose should fill the centre.
        for x0, y0, x1, y1 in boxes:
            if x0 > width*.26 or x1 < width*.74 or y0 > height*.25 or y1 < height*.98:
                raise ValueError(f'Head out of frame in {path}')
        return
    # The closer camera deliberately cuts across the foreground wizard
    # at waist level. The other wide shots include the hair and feet.
    if min(top) < 2 or min(left) < 2 or max(right) > width-2:
        raise ValueError(f'Camera cuts into {path} at {bounds}')
    if role != 'cast' and max(base) > height-2:
        raise ValueError(f'Feet clipped in {path}')
    if role == 'summon':
        if min(base) < 758 or max(base) > 776 or max(base)-min(base) > 3:
            raise ValueError(f'Summoning wizard moved off the paving in {path}')
    if role in ('defend','surrender'):
        if min(base) < 706 or max(base) > 721 or max(base)-min(base) > 3:
            raise ValueError(f'Feet left the floor in {path}')
        if role == 'defend' and (top[87] < top[0]+30 or top[87] < top[106]+18):
            raise ValueError(f'Crouch or recoil missing in {path}')


def pack(folder, target, quality, workers):
    spec = json.loads((folder/'take.json').read_text())
    role = spec['role']
    if folder.name != f"{role}-{spec['wizard']:02}" or not 0 <= spec['wizard'] < 14:
        raise ValueError(f'Unexpected take in {folder}')
    width, height = VIEW[role]
    if width*spec['height'] != spec['width']*height or min(
            spec['width']/width, spec['height']/height) < 1:
        raise ValueError(f'Render {folder} at production resolution before packing')
    target.mkdir(parents=True, exist_ok=True)
    with TemporaryDirectory(dir=target) as temp:
        out = Path(temp)/(folder.name+'.reel')
        marks, boxes = [], []
        with ZipFile(out, 'w', compression=ZIP_STORED) as reel:
            def encode(n):
                return frame(folder, spec, n, quality)

            with ThreadPoolExecutor(workers) as pool:
                for n, data, mark, box in pool.map(encode, range(spec['count'])):
                    reel.writestr(ZipInfo(f'{n:03}.webp'), data)
                    marks.append([round(x,7) for x in mark])
                    boxes.append(box)
            validate(role, boxes, out)
            index = dict(role=role, wizard=spec['wizard'], fps=spec['fps'],
                         first_tick=spec['first_tick'], width=width, height=height, hand=marks)
            reel.writestr(ZipInfo('take.json'), json.dumps(index, separators=(',', ':')))
        print(f'Packed {out.name} ({len(marks)} poses, {out.stat().st_size:,} bytes)', flush=True)
        out.replace(target/out.name)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('folders', type=Path, nargs='+')
    parser.add_argument('--out', type=Path, required=True)
    parser.add_argument('--workers', type=int, default=4)
    parser.add_argument('--quality', type=int, help='default 91 for figures, 89 for portals')
    args = parser.parse_args()
    if args.workers < 1 or (args.quality is not None and not 1 <= args.quality <= 100):
        parser.error('positive worker count and quality in 1..100 required')
    cv2.setNumThreads(1)
    for folder in args.folders:
        quality = 89 if folder.name.startswith(('vision-', 'reply-')) else 91
        pack(folder, args.out, args.quality or quality, args.workers)


if __name__ == '__main__':
    main()
