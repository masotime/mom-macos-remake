"""Composite the CG plates and atmospheric light in scene-linear RGB."""
import argparse
import json
import os
import struct
import subprocess
from pathlib import Path

os.environ['OPENCV_IO_ENABLE_OPENEXR'] = '1'
import cv2 as cv
import numpy as np
from effects import discharge, invocation, strike, protection, counterattack
from edit import (FPS, WIDTH, HEIGHT, SHOTS, TITLE_IN, TITLE_FULL, TURRET_HIT, WARD_HIT, LAST_HIT,
                  staff, flash, rumble, parse_range)

HERE = Path(__file__).resolve().parent


class Volume:
    def __init__(self, binary, w, h):
        self.bin, self.w, self.h = binary, w, h

    def __enter__(self):
        self.p = subprocess.Popen([self.bin, HERE/'atmosphere.metal', str(self.w), str(self.h)],
                                  stdin=subprocess.PIPE, stdout=subprocess.PIPE)
        return self

    def __exit__(self, typ, value, tb):
        self.p.stdin.close()
        self.p.stdout.close()
        if self.p.wait() and typ is None:
            raise RuntimeError('Metal pass failed')

    def raster(self, seconds, number, horizon, lens, warmth, light, at,
               radius=0., power=0., extra=(0., 0., 0., 0.)):
        self.p.stdin.write(struct.pack('<16f', 0, 0, seconds, number, horizon, lens,
                                       warmth, light, *at, radius, power, *extra))
        self.p.stdin.flush()
        data = self.p.stdout.read(self.w*self.h*8)
        if len(data) != self.w*self.h*8:
            raise RuntimeError("Incomplete volume")
        return np.frombuffer(data, dtype=np.float16).reshape(self.h, self.w, 4).astype(np.float32)

    def sky(self, shot, f, marks):
        s = shot.number
        # Background parallax is continuous across returns to the same camera.
        t = (shot.start+f)/FPS
        horizon, lens, warmth, light, strike = .83, 1.13, .37, 0., (.21, .19)
        if s in (5, 8, 12):
            horizon, lens, warmth = 1.205, 1.24-.095*f/shot.count, .32
            if s == 8:
                light = staff(f)*.69
                strike = marks['staff']
            elif s == 12:
                horizon, lens, warmth = 1.221, 1.71, .55
        elif s in (7, 10):
            horizon, warmth = .874, .52
        elif s == 6:
            horizon, lens = 1.086, 1.1
        elif s == 4:
            horizon, warmth = .64, .44
        elif s == 9:
            light = flash(f-TURRET_HIT)*2.4+rumble(f)
            strike = (.046+.0057*f, .039) if f < TURRET_HIT-4 else marks['turret']
        elif s == 11:
            light = flash(f-WARD_HIT)*2.8
            strike = marks.get('spire', (.51, .24))
        layer = self.raster(t, s, horizon, lens, warmth, light, strike)[:, :, :3]
        layer *= .45 if s in (5, 8, 12) else (.357 if s in (6, 7, 10) else .395)
        return cv.GaussianBlur(layer, (0, 0), self.w*(.0021 if s in (5, 7, 8, 10, 12) else .00092))


def plate(src):
    raw = cv.imread(str(src), cv.IMREAD_UNCHANGED)
    if raw is None or raw.dtype != np.float32 or raw.shape[2] != 4:
        raise ValueError(f'Invalid linear plate {src}')
    marks = json.loads(src.with_suffix('.json').read_text())
    return cv.cvtColor(raw, cv.COLOR_BGRA2RGBA), marks


def bloom(im):
    w = im.shape[1]
    down = cv.resize(im, (w//2, im.shape[0]//2), interpolation=cv.INTER_AREA)
    light = np.maximum(np.minimum(down, 20.)-.26, 0.)
    glow = np.zeros_like(light)
    for strength in (.142, .126, .104, .068, .054, .040, .028):
        half = cv.pyrDown(light)
        back = cv.pyrUp(half, dstsize=(light.shape[1], light.shape[0]))
        glow += cv.resize(back, (glow.shape[1], glow.shape[0]))*strength
        light = half
    return im+cv.resize(glow, (w, im.shape[0]))


def vignette(w, h):
    x = np.linspace(-1., 1., w, dtype=np.float32)[None, :]
    y = np.linspace(-1., 1., h, dtype=np.float32)[:, None]
    return np.maximum(.40, 1-.164*(x*x+y*y)**1.68)[:, :, None]


def tone(im, exposure=.98):
    # Filmic shoulder with a soft, desaturating roll-off for magic and fire.
    v = np.maximum(0., im*exposure)
    peak = np.max(v, axis=2, keepdims=True)
    # Preserve the saturated mid-tones of scarlet pyromancy.
    scarlet = np.clip((v[:, :, :1]-v[:, :, 1:2]*3.-v[:, :, 2:])*.98, 0., 1.)
    v += (peak-v)*((.23-.203*scarlet)*peak/(.63+peak))
    col = v*(2.51*v+.03)/(v*(2.43*v+.59)+.14)
    rgb = cv.pow(np.maximum(0., col), 1./2.25)
    return np.clip(rgb, 0., 1.)


def grade(rgb, vign, frame, exposure=1., scatter=1., *, cinema=False):
    glow = bloom(rgb)
    if scatter != 1.:
        glow = rgb+(glow-rgb)*scatter
    graded = tone(glow*vign, exposure*.835)
    # One layer of fine film grain, applied after lens effects.
    grain = np.random.default_rng(1422+frame).standard_normal((*rgb.shape[:2], 1),
                                                             dtype=np.float32)
    limit, kind = (65535, np.uint16) if cinema else (255, np.uint8)
    out = (graded+grain*(.82/255))*limit+.5
    return cv.cvtColor(np.clip(out, 0., limit).astype(kind), cv.COLOR_RGB2BGR)


def composite(shot, frame, raw, marks, volume, vign, depth=None, title=None, *, cinema=False):
    if shot.number <= 2:
        # Graphic reds lose their hue in the highlight shoulder used for
        # magic. Preserve their chroma and keep the black lettering crisp.
        rgb = raw[:, :, :3]
        power = 1.06 if shot.number == 1 else .88
        rgb = (rgb+.048*(bloom(rgb)-rgb))*vign*power
        limit, kind = (65535, np.uint16) if cinema else (255, np.uint8)
        graded = cv.pow(np.clip(rgb, 0., 1.), 1./2.23)
        return cv.cvtColor((graded*limit+.5).astype(kind), cv.COLOR_RGB2BGR)
    sky = volume.sky(shot, frame, marks)
    if sky.shape[:2] != raw.shape[:2]:
        sky = cv.resize(sky, (raw.shape[1], raw.shape[0]), interpolation=cv.INTER_CUBIC)
    # Cycles writes associated alpha in EXR. Do not multiply the foreground again.
    rgb = raw[:, :, :3]+sky*(1.-raw[:, :, 3:4])
    if shot.number == 3 and title is not None:
        from edit import ramp
        amount = ramp(frame, TITLE_IN, TITLE_FULL)
        shade = cv.GaussianBlur(title[:, :, 3], (0, 0), rgb.shape[0]*.024)
        rgb *= (1.-amount*(.491+.489*shade[:, :, None]))
        rgb *= 1.-amount*title[:, :, 3:4]
        rgb += title[:, :, :3]*(.589*amount)
        return grade(rgb, vign, shot.start+frame, scatter=.519, cinema=cinema)
    elif shot.number == 8:
        discharge(rgb, frame, marks['staff'])
    elif shot.number == 9:
        strike(rgb, frame, marks, volume)
    elif shot.number == 11:
        protection(rgb, frame, marks, volume, raw[:, :, 3])
    elif shot.number == 13:
        counterattack(rgb, frame, marks, volume)
    elif shot.number == 10:
        invocation(rgb, frame, marks, volume, depth)
    return grade(rgb, vign, shot.start+frame, cinema=cinema)


def frames(src, volume_binary, shot, seq, *, cinema=False):
    """Yield composited BGR frames directly to the encoder or the contact sheet."""
    base = src / f'{shot.number:02}'
    pattern = lambda f: base/f'{f:03}.exr'
    # The final chord and its decay can be previewed on their own. After
    # the third impact there is no longer a castle plate for each frame.
    ref = pattern(seq[0])
    if shot.number == 13 and seq[0] >= LAST_HIT and not ref.exists():
        ref = next(base.glob('[0-9][0-9][0-9].exr'), None)
    if ref is None:
        w, h = WIDTH, HEIGHT
    else:
        im, _ = plate(ref)
        h, w = im.shape[:2]
        del im
    vw = min(w, 1440)
    varnish = vignette(w, h)
    with Volume(volume_binary, vw, round(vw*h/w)) as volume:
        for frame in seq:
            if shot.number == 13 and frame >= LAST_HIT:
                # Beyond the fire front the whole picture is moving gas.
                rgb = np.zeros((h, w, 3), np.float32)
                counterattack(rgb, frame, None, volume)
                yield frame, grade(rgb, varnish, shot.start+frame, cinema=cinema)
                continue
            raw, marks = plate(pattern(frame))
            if raw.shape[:2] != varnish.shape[:2]:
                raise ValueError("Render all frames of one shot at the same size")
            depth = None
            if shot.number == 10:
                depth = cv.imread(str(pattern(frame).with_suffix('.z.exr')), cv.IMREAD_UNCHANGED)
                if depth is None or depth.shape[:2] != raw.shape[:2]:
                    raise ValueError(f'Bad depth plate at {frame}')
                if depth.ndim == 3:
                    depth = depth[:, :, 0]
            title = None
            if shot.number == 3 and frame > TITLE_IN:
                title, _ = plate(src/'title'/f'{frame:03}.exr')
            yield frame, composite(shot, frame, raw, marks, volume, varnish, depth, title, cinema=cinema)


def process(args):
    shot = SHOTS[args.shot]
    seq = parse_range(args.frames, shot)
    dest = args.out / f'{shot.number:02}'
    dest.mkdir(parents=True, exist_ok=True)
    for frame, im in frames(args.src, args.volume, shot, seq):
        if not cv.imwrite(str(dest/f'{frame:03}.jpg'), im, [cv.IMWRITE_JPEG_QUALITY, 95]):
            raise RuntimeError("Could not write sample")
        print(f'Graded {shot.number:02}/{frame:03}', flush=True)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--src', type=Path, required=True)
    p.add_argument('--out', type=Path, required=True)
    p.add_argument('--volume', type=Path, required=True)
    p.add_argument('--shot', type=int, choices=SHOTS, required=True)
    p.add_argument('--frames', default='all')
    process(p.parse_args())


if __name__ == '__main__':
    main()
