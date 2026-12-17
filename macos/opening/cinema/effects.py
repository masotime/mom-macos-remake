"""Animated magical discharges, sprites of light, and scattering."""
from math import sin, cos, tau
from random import Random

import cv2 as cv
import numpy as np

from edit import FPS, clamp, ramp, staff, envelope, STAFF_ARC, TURRET_HIT, WARD_HIT, LAST_HIT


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
    for i, (start, x, offset, k) in enumerate(((-1, .116, 1, .81),
                                              (4, .228, 2, 1.),
                                              (11, .375, 2, .85),
                                              (16, .025, 1, .43))):
        t = f-STAFF_ARC-start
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


def overlay(rgb, raster):
    layer = cv.resize(raster, (rgb.shape[1], rgb.shape[0]))
    rgb *= 1.-layer[:, :, 3:]
    rgb += layer[:, :, :3]


def strike(rgb, frame, marks, volume):
    from edit import flash, flicker
    at = marks['turret']
    f = frame-TURRET_HIT
    energy = flash(f)
    if f > 0:
        dust = envelope(f, (0, 0.), (5, .97), (21, .656), (47, .373), (99, .036))
        overlay(rgb, volume.raster(f/FPS, 101, 0., 0., 0., energy, at, 0., dust))
    if -4 <= f <= 11:
        for n, (dx, start, duration) in enumerate(((-.103, -4, 11), (-.137, 3, 8))):
            if start <= f < start+duration:
                extent = .33+.67*ramp(f, start, 0 if n == 0 else start+1)
                p = (at[0]+dx, -.051)
                end = (p[0]+(at[0]-p[0])*extent, p[1]+(at[1]-p[1])*extent)
                electricity(rgb, [p, end], (energy*.85+.13)*(17.-5.1*n),
                            244+n, .0012+.0054*energy, .138, 14, (.61, .766, 1.), f)
    flare(rgb, at, .035, (.75, .881, 1.), energy*1.713*ramp(f, -1, 0)*(1.-ramp(f, 6, 22)))
    glow(rgb, at, .175, (.392, .453, 1.), energy*.61)
    glow(rgb, at, .053, (1., .144, .017), flicker(f/FPS)*ramp(f, -2, 4)*(1.-ramp(f, 5, 27)))
    for i, birth in enumerate((0, 4, 9)):
        motes(rgb, at, (f-birth)/FPS, (6., 3.36, 1.27), 318+i, (410, 141, 39)[i],
              .041, .246, .229, 1.26)


def split_charge(rgb, frame, at, radius, solid):
    """The current splits into arcing ribbons over the curved face of the ward."""
    if frame < 54 or frame > 135:
        return
    h, w = rgb.shape[:2]
    r = radius*h
    # Work locally around the dome. Combine the far and near paths separately
    # so the keep masks the parts of the discharge passing behind it.
    x0, y0 = max(0, int(at[0]*w-1.4*r)), max(0, int(at[1]*h-1.4*r))
    x1, y1 = min(w, int(at[0]*w+1.4*r)), min(h, int(at[1]*h+1.4*r))
    ox, oy = at[0]*w-x0, at[1]*h-y0
    far = np.zeros((y1-y0, x1-x0), np.uint8)
    near = np.zeros_like(far)
    for i, birth in enumerate((54, 62, 68, 76, 79, 83, 86, 94, 103, 112)):
        life = (29, 35, 28, 32, 29, 25, 28, 23, 19, 19)[i]
        age = (frame-birth)/life
        if not 0. < age < 1.:
            continue
        rng = Random(6293+i*91)
        # Azimuth and elevation of the new, tilting great circle.
        angle = rng.uniform(-1.31, 1.19)+age*rng.uniform(-.94, .75)
        tilt = (.27+.55*rng.random())*(-1 if i % 2 else 1)
        tip = -.41+rng.uniform(.5, 1.6)+age*(6.1 if i < 7 else 4.1)
        power = (ramp(age, 0., .114)*(1.-ramp(age, .32, 1.)) *
                 (1.-ramp(birth, 88, 132)*.76)*(.77+.19*sin(i+frame*.94)))
        reach = (1.32+rng.random()*1.77)*ramp(age, 0., .31)
        ca, sa = cos(angle), sin(angle)
        last = None
        for j in range(100):
            fraction = j/99
            u = tip-reach*fraction
            radius_j = 1.+.029*sin(u*13+i)+.016*sin(u*71-frame*.412)
            a = -cos(u)*radius_j
            b = (sin(u)*tilt+.014*sin(37*u+frame*.33))*radius_j
            x, y = ox+r*(ca*a-sa*b), oy+r*(ca*b+sa*a)
            line = near if sin(u) > 0. else far
            val = power*(1.-fraction)**.77*(.56+.44*rng.random())
            p = round(16*x), round(16*y)
            if last:
                cv.line(line, last, p, round(255*val), max(1, round(h*.0024*val)),
                        cv.LINE_AA, 4)
            last = p
            # Hairline forks and drops of incandescent material ejected
            # tangentially from the front of each leader.
            if j in (1, 15, 39, 53):
                t = rng.uniform(-1.2, 1.2)+u+age
                q = p
                for k in range(1, 7):
                    t += rng.uniform(-.83, .83)
                    dest = (int(q[0]+.51*r*cos(t)), int(q[1]+.51*r*sin(t)))
                    cv.line(line, q, dest, round(158*val*(7-k)/6), 1, cv.LINE_AA, 4)
                    q = dest
                if j == 1:
                    cv.circle(line, p, max(8, round(h*.0022*power*16)), round(255*power),
                              -1, cv.LINE_AA, 4)
    sparks = (near+far*(1.-solid[y0:y1, x0:x1]))*(1./255.)
    rgb[y0:y1, x0:x1] += sparks[:, :, None]*np.array((9.5, 7.69, 5.34), np.float32)


def protection(rgb, frame, marks, volume, solid):
    from edit import ward, flash
    f = frame
    energy = ward(f)
    t = f/FPS
    hit = f-WARD_HIT
    impact = flash(hit)
    at = marks['spire']
    radius = (.059+.146*ramp(f, -9, WARD_HIT-4))*(1.+.036*sin(5*t)+.081*impact)
    contact = (at[0]-.53*radius, at[1]-.28*radius)
    alive = ramp(hit, -3, 6)*(1.-ramp(f, 93, 117))
    if energy:
        shell = volume.raster(t, 102, 0., 0., 0., impact, at, radius, energy,
                              (alive, 0., 0., 0.))
        overlay(rgb, shell)
        glow(rgb, at, radius*.816, (1., .242, .013), .103*energy)
    if -4 <= hit <= 13:
        source = (.203, -.039)
        fraction = ramp(hit, -5, 0)
        end = tuple(a+(b-a)*fraction for a, b in zip(source, contact))
        electricity(rgb, [source, end], 24.*impact+1.3, 225, .0023+.004*impact, .126,
                    13, (.764, .834, 1.), t*20)
        flare(rgb, end, .028, (.713, .798, 1.), 2.61*impact)
    if hit >= 0 and f < 129:
        # A shock front sweeps around a great circle. The far half of each
        # orbit disappears behind the lantern. The raised pole precesses.
        tail = ramp(hit, 0, 20)*(1.-ramp(f, 82, 122))
        phase = hit*.149
        azimuth = .29+.51*sin(phase*.659)
        c, s = cos(azimuth), sin(azimuth)
        def point(u):
            x = -radius*cos(u)
            y = radius*sin(u)*(.24+.33*sin(phase*.363))
            return (at[0]+(x*c-y*s)*.5625, at[1]+x*s+y*c)
        h, w = rgb.shape[:2]
        rays = np.zeros((h, w), np.uint8)
        rng = Random(142)
        for i in range(3):
            line = []
            for k in range(215):
                a = k/214
                u = phase-5.17*tail*a
                x, y = point(u)
                jitter = (.0011+i*.0015)*sin(27*u+t*5)
                line.append((round((x+.49*jitter)*w), round((y+jitter)*h)))
            for k in range(len(line)-1):
                u = phase-5.17*tail*k/214.
                weight = (1.-k/214)**.85*(.55+.43*rng.random())
                x, y = line[k]
                if sin(u) < 0. and 0 <= x < w and 0 <= y < h:
                    weight *= 1.-.94*solid[y, x]
                thickness = max(1, round(.0045*h*weight/(1+i)))
                cv.line(rays, line[k], line[k+1], round(255*weight/(i+.999)), thickness, cv.LINE_AA)
        rgb += rays[:, :, None]*np.array([8.16, 6.74, 4.11], np.float32)*(alive/255)
        head = point(phase)
        flare(rgb, head, .016, (1., .817, .354), 1.12*alive)
        for k in range(max(0, (hit-22)//3), min(24, hit//3+1)):
            start = 3*k
            motes(rgb, point(start*.149), (hit-start)/FPS, (4.85, 2.764, .398),
                  833+k, 19, .019, .237, .18, .61)
    split_charge(rgb, f, at, radius, solid)
    motes(rgb, contact, hit/FPS, (5.27, 4.976, 3.614), 417, 129, .041, .265, .26, .95)


def counterattack(rgb, frame, marks, volume):
    """Three throws from one balcony. The last enters the camera."""
    from edit import THROWS, tracer, flicker
    h, w = rgb.shape[:2]
    t = frame/FPS
    for i, path in reversed(list(enumerate(THROWS))):
        if frame >= LAST_HIT:
            break
        location = tracer(frame, path)
        if location is None:
            continue
        x, y, radius = location
        elapsed = frame-path[0][0]
        x += (marks['gallery'][0]-.51)*(1.-ramp(elapsed, 0, 12))
        y += (marks['gallery'][1]-.37)*(1.-ramp(elapsed, 0, 12))
        at = x, y
        a, b, _ = tracer(max(frame-8, path[0][0]), path)
        dx, dy = (a-x)*w/h, b-y
        mag = max(.0001, np.hypot(dx, dy))
        axis = (dx/mag, dy/mag) if mag > .00011 else (0., -1.)
        length = min(4.2, .71*mag/radius)
        strength = (.683+.182*flicker(t))*(1.+.49*ramp(radius, .08, .5))
        plume = volume.raster(t+i*.611, 103, 0., 0., 0., 0., at, radius,
                              strength, (*axis, length, 0.))
        overlay(rgb, plume)
        if radius < .4:
            flare(rgb, at, .39*radius, (1., .296, .016), .276)
            glow(rgb, at, 1.716*radius, (1., .059, .002), .246)
        for birth in range(max(0, elapsed-10)//4, elapsed//4+1):
            a, b, r = tracer(path[0][0]+birth*4, path)
            motes(rgb, (a, b), (elapsed-birth*4)/FPS, (5.14, 2.26, .157), 2891+birth+i,
                  15, .9*r, 4.2*r, .18, .39)
    if frame >= LAST_HIT-5:
        age = (frame-LAST_HIT)/FPS
        alpha = clamp(1.+age*FPS/5)**2
        fire = volume.raster(age, 104, 0., 0., 0., 0., (.501, .505), 1., alpha)
        rgb *= 1.-alpha
        rgb += cv.resize(fire[:, :, :3], (w, h))*alpha
        # Fragments decelerate through the cooling cloud, swept upwards.
        if age > 0:
            motes(rgb, (.5, .63), age, (1.36, .417, .048), 517, 192, .77, .24, -.074, 3.36)
