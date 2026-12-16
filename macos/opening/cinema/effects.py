"""Animated magical discharges, sprites of light, and scattering."""
from math import sin, cos, tau
from random import Random

import cv2 as cv
import numpy as np

from edit import FPS, ramp, staff, envelope


def glow(rgb, at, radius, color, amount, power=2.):
    """Local scatter kernel. Distances use frame height, positions screen UV."""
    if amount < .0001:
        return
    h, w = rgb.shape[:2]
    x, y = at[0]*w, at[1]*h
    rx, ry = radius if isinstance(radius, tuple) else (radius, radius)
    rx, ry = rx*h, ry*h
    x0, y0 = max(0, int(x-4*rx)), max(0, int(y-4*ry))
    x1, y1 = min(w, int(1+x+4*rx)), min(h, int(1+y+4*ry))
    if x1 <= x0 or y1 <= y0:
        return
    xx = ((np.arange(x0, x1, dtype=np.float32)-x)/rx)**2
    yy = ((np.arange(y0, y1, dtype=np.float32)-y)/ry)**2
    k = 1./(1+yy[:, None]+xx[None, :])**power
    rgb[y0:y1, x0:x1] += (k*amount)[:, :, None]*np.asarray(color, np.float32)


def flare(rgb, at, r, color, energy):
    glow(rgb, at, r, color, energy*3.8)
    glow(rgb, at, (.36*r, 2.36*r), color, energy*.54)
    glow(rgb, at, (6*r, .083*r), color, energy*.63)
    glow(rgb, at, (12*r, .21*r), color, energy*.135)
    glow(rgb, at, r*4, color, energy*.23)


def electricity(rgb, waypoints, energy, seed, width=.005, spread=.139,
                branches=9, color=(.48, .662, 1.), flick=0.):
    """Branch leaders at several scales. Small distortions dance on the same path."""
    if energy <= 0:
        return
    h, w = rgb.shape[:2]
    rng = Random(seed)
    lines = np.zeros((h, w), dtype=np.uint8)
    def break_arc(a, b, depth, s):
        if depth == 0:
            return [a]
        u = rng.uniform(.39, .61)
        dx = b[0]-a[0]
        dy = b[1]-a[1]
        offset = s*(rng.uniform(-1., 1.)+.075*sin(flick+depth+dx*.84))
        m = (a[0]+u*dx+dy*offset, a[1]+u*dy-dx*offset)
        return break_arc(a, m, depth-1, s)+break_arc(m, b, depth-1, s)
    def poly(pts, col, thick):
        p = (np.array(pts)*16).round().astype(np.int32)
        cv.polylines(lines, [p], False, col, max(1, round(thick)), cv.LINE_AA, 4)
    pts = [(x*w, y*h) for x, y in waypoints]
    skeleton = []
    for a, b in zip(pts, pts[1:]):
        skeleton.extend(break_arc(a, b, 6 if len(pts) < 5 else 3, spread))
    skeleton.append(pts[-1])
    length = sum(np.hypot(a[0]-b[0], a[1]-b[1]) for a, b in zip(pts, pts[1:]))
    for i in range(branches):
        index = rng.randrange(1, len(skeleton)-2)
        root = skeleton[index]
        tangent = skeleton[index+2]
        angle = np.arctan2(tangent[1]-root[1], tangent[0]-root[0])+rng.choice((-1, 1))*rng.uniform(.5, 1.36)
        size = length*rng.uniform(.053, .235)
        end = (root[0]+cos(angle)*size, root[1]+sin(angle)*size)
        spurs = break_arc(root, end, 5, spread*1.24)
        for k in (8, 17):
            u = spurs[k]
            a = angle+rng.uniform(-1.7, 1.7)
            to = (u[0]+size*.6*cos(a), u[1]+size*.6*sin(a))
            poly(break_arc(u, to, 4, .197), 32, 1)
        poly(spurs, rng.randrange(47, 136), width*h*rng.uniform(.039, .243))
    poly(skeleton, 255, width*h)
    mask = lines.astype(np.float32)/255.
    rgb += (mask*energy)[:, :, None]*np.asarray(color, np.float32)
    fine = cv.GaussianBlur(mask, (0, 0), max(.74, h*width*1.31))
    rgb += (fine*energy*.65)[:, :, None]*np.asarray(color, np.float32)


def motes(rgb, at, age, color, seed, count, size=.26, speed=.42, gravity=.35, life=1.2):
    """Trajectories in the image plane with a 180-degree virtual shutter."""
    if age < 0 or age > life+.14:
        return
    h, w = rgb.shape[:2]
    rng = Random(seed)
    sparks = np.zeros((h, w), np.uint8)
    for i in range(count):
        theta = rng.uniform(0., tau)
        v = rng.uniform(.22, 1.22)*speed
        x0 = at[0]*w+size*h*cos(theta)*rng.random()
        y0 = at[1]*h+size*h*sin(theta)*rng.random()
        born = rng.random()*.126
        alive = rng.uniform(.26, 1.)*life
        thick = rng.uniform(.0004, .0028)
        light = rng.uniform(.3, 1.)
        dt = age-born
        if dt < 0 or dt >= alive:
            continue
        def pos(t):
            return (round(x0+v*cos(theta)*t*h), round(y0+(v*sin(theta)*t+gravity*t*t)*h))
        energy = light*(1-dt/alive)**.61
        cv.line(sparks, pos(dt), pos(max(0., dt-.5/FPS)), round(energy*255),
                max(1, round(thick*h)), cv.LINE_AA)
    rgb += sparks[:, :, None]*(np.asarray(color, np.float32)/255)


def discharge(rgb, frame, tip):
    f = frame
    q = staff(f)
    if not q:
        return
    blue, gold = (.4, .64, 1.), (1., .55, .16)
    # Two leaders find the cloud, followed by a much wider return stroke.
    for i, (start, x, offset, k) in enumerate(((126, .116, 1, .68),
                                              (129, .228, 3, 1.),
                                              (136, .375, 2, .85),
                                              (141, .025, 1, .43))):
        t = f-start
        if 0 <= t <= 9:
            scale = ramp(t, -1, offset)
            to = (tip[0]+scale*(x-tip[0]), tip[1]-(.043+tip[1])*scale)
            level = envelope(t, (-1, 0), (offset, 1), (offset+2, .18), (offset+3, .5), (9, 0.))
            electricity(rgb, [tip, to], level*18*k, 149+i, width=.0017+.003*level,
                        branches=9, color=blue, flick=t*2)
    for i in range(3):
        phase = f*.14+i*2.1
        at = (tip[0]+.038*cos(phase), tip[1]+.068*sin(phase))
        electricity(rgb, [tip, at], q*2.9, 116+i+f//3, .0016, .29, 3, gold, flick=f)
    flare(rgb, tip, .031*(.65+.35*q), gold, .92*q)
    glow(rgb, tip, .103, blue, .18*q*q)
    for i, birth in enumerate((115, 128, 134, 139)):
        motes(rgb, tip, (f-birth)/FPS, (6., 2.51, .35), 477+i, (31, 152, 63, 36)[i],
              .027, .32, .15, .65)


def invocation(rgb, frame, marks, volume, z):
    """Ray-marched fire behind the hand with small surface arcs and cinders."""
    from edit import conjure
    level = conjure(frame)
    if level <= 0.:
        return
    h, w = rgb.shape[:2]
    t = frame/FPS
    hand = marks['hand']
    at = (hand[0]-.013, hand[1]-.01)
    radius = (.026+.076*ramp(frame, 0, 27))*(1+.047*cos(11*t))
    reach = ramp(frame, 22, 53)
    body = ramp(frame, 40, 66)
    flame = volume.raster(t, 100, 0., 0., 0., 0., at, radius, level,
                          (reach*1.26, body, 0., 0.))
    flame = cv.resize(flame, (w, h), interpolation=cv.INTER_LINEAR)
    # Arc from just behind the fingertips to the far side of the shoulders.
    j = np.clip((np.arange(w, dtype=np.float32)/w-at[0])/.25, 0., 1.)
    focus = marks['distance']
    z0 = focus['hand']+.084
    distance = z0+j*(focus['brow']+.374-z0)
    visible = cv.GaussianBlur((z > distance).astype(np.float32), (0, 0), max(.68, h*.0014))
    rgb *= 1.-flame[:, :, 3:]*visible[:, :, None]
    rgb += flame[:, :, :3]*visible[:, :, None]
    glow(rgb, at, radius*.99, (1., .017, .003), .143*level)
    flare(rgb, at, radius*.244, (1., .085, .012), level*.34)
    ember = (4.27, .48, .028)
    for burst in range(max(0, (frame-34)//5), frame//5+1):
        motes(rgb, at, (frame-burst*5)/FPS, ember, 14306+burst, 16, radius*.82,
              .196, -.143, .79)
    if reach:
        for i in range(max(0, (frame-47)//5), (frame-27)//5+1):
            u = (.085+i*.247)%1
            origin = (at[0]+(.064+.248*u)*reach, at[1]+.087*u-.112*body)
            motes(rgb, origin, (frame-i*5-27)/FPS, ember, 87271+i, 13,
                  .068, .173, -.64, .54)
