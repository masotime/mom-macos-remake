"""Strand hairstyles for the court, measured from the sitter's own scalp.

The short comb and the loose locks have separate contact rules. A lock at
the jaw is rooted to moving skin, a crown braid to the skull. Long hair is
pinned only at the top before the contact simulation in Tresses.
"""
from math import cos, pi, sin, tau

import numpy as np
from scipy.interpolate import PchipInterpolator

from anatomy import smooth
from craft import grid, surface
from drape import unit
from regalia import path
from tresses import Curl, Groom, Tresses, lustre, root_weights


# Heights in mm from the axis of the eyes, measured around the temples
# from the centre part to the nape. The change of direction at the ear
# gives a separate root line for sideburns.
PARTINGS = {
    2: (52, 55, 58, 48, 36, 30, 20, 12, 8, 8, -15, -36, -51),
    3: (50, 54, 55, 44, 35, 28, 20, 9, 8, 5, -29, -53, -66),
    4: (53, 55, 52, 41, 29, 22, 17, 13, 9, 11, -26, -42, -52),
    5: (42, 45, 48, 46, 39, 27, 18, 16, 13, 11, -16, -34, -45),
    8: (34, 47, 57, 59, 54, 42, 21, 4, 12, 9, -22, -47, -57),
    10: (49, 49, 50, 46, 37, 24, 13, 12, 12, 8, -14, -24, -34),
    11: (68, 67, 63, 57, 49, 38, 25, 12, 9, 8, -26, -47, -58),
    13: (56, 58, 59, 51, 43, 34, 23, 18, 11, 7, -18, -42, -53),
}


class Style(Tresses):
    def __init__(self, head, index, look, muscles, *, take=None, costume=None):
        self.head, self.look, self.muscles = head, look, muscles
        self.take, self.scale = take, head.scale.x
        self.bundles, self.whiskers = [], []
        self.pins, self.curls = [], []
        self.merlin = self.freya = False
        self.ritual = take is not None and take.ritual
        self.index = i = index
        self.rng = np.random.default_rng(5147+11*i)
        self.part = PchipInterpolator((0., .092, .234, .451, .649, .829, 1.05, 1.22, 1.44, 1.72, 1.9, 2.41, pi), PARTINGS[i])
        self.color = {2: (.027, .009, .006), 3: (.025, .012, .009), 4: (.047, .021, .013),
                    5: (.981, .864, .806), 8: (.015, .006, .004), 10: (.711, .268, .034),
                    11: (.124, .038, .015), 13: (.016, .009, .017)}[i]
        self.mat = lustre('Silk' if i != 5 else 'Pearl', self.color)
        self.base()
        if i in (3, 4, 8):
            from .beards import whiskers
            whiskers(self, i)
        if i in (5, 10, 11, 13):
            from .locks import waves, ringlets, plaits, chignon
            {5: waves, 10: ringlets, 11: plaits, 13: chignon}[i](self, costume)

    def draw(self, name, guides, count=19, *, mat=None, radius=.113, spread=2., bend=.72,
             kink=12., skin=False, free=False, front=False, wave=False, curl=0.):
        if not guides:
            return
        # Per-shot reductions remove the finer child hairs at full length
        # but retain every guide, including the loose flyaways.
        count = max(2, round(count*(1. if self.take is None or self.take.role == 'vision' else .672)))
        groom = Groom(name, self.head, mat or self.mat, guides, self.rng.integers(10000000),
                    count, bend, spread, radius, kink)
        if wave:
            # Preserve a common wavefront down each group of white curls.
            # Tresses transports the transverse axes when the head moves.
            t = np.linspace(0., 1., groom.samples)[None, :, None]
            arc = groom.distance(t)
            root = groom.rest[groom.guides, 3]
            phase = (.19*np.floor(root[:, 1]*83.)+.247*np.floor(abs(root[:, 0])*126.))[:, None, None]
            if front:
                phase = (groom.guides//16)[:, None, None]*.769
            groom.jitter *= .754 if self.index == 5 else .563
            spin = arc*(66.2+2.8*np.sin(phase))+phase
            if self.index == 5:
                spin = arc*(78.1+6.5*np.sin(phase))+phase+.77*np.sin(phase*.87)
            hold = np.clip((arc-.062)/.087, 0., 1.)*(.71 if self.index == 5 else 1.)
            groom.jitter[:, :, :1] += .0142*hold*np.sin(spin)
            groom.jitter[:, :, 1:2] += .0078*hold*np.cos(spin)
        if curl:
            self.flex(groom.rest, groom.set_guide, curl)
        if free:
            self.prepare(groom, front)
        if skin:
            self.whiskers.append((groom, root_weights(groom, self.muscles),
                                  self.bundles[-1][1] if free else None))

    def flex(self, rest, apply, softness):
        if self.take is not None:
            skin = self.look.bvh if self.index == 13 else None
            curl = Curl(self.take, rest, self.scale, softness, skin)
            self.curls.append(curl)
            self.pins.append(lambda n: apply(curl.points(n)))

    def pose(self, n, muscles):
        for pin in self.pins:
            pin(n)
        for groom, frames in self.bundles:
            if not any(groom is hairs for hairs, _, _ in self.whiskers):
                groom.set_guide(frames[n])
        for groom, weights, frames in self.whiskers:
            d = sum(muscles[k].value*w for k, w in weights.items())
            if frames is not None:
                follow = np.array((1., 1., 1., .95, .79, .55, .38, .21, .06))[None, :, None]
                groom.set_guide(frames[n]+d*follow)
            else:
                groom.set_guide(groom.rest+d)

    def border(self, a):
        z = float(self.part(abs(a)))+.76*sin(a*5.38)+.44*cos(a*21.72)
        e = np.arcsin((z-22.)/98.)
        return np.array([sin(a)*cos(e), -cos(a)*cos(e), sin(e)])

    def scalp(self, direction, offset=0.):
        # Cast from inside to catch the skull under the top of the ear.
        d = unit(np.asarray(direction)*[81., 96., 96.])
        eye = (0., 76., 22.)
        at = self.look.bvh.ray_cast(eye, d)[0]
        if at is None:
            at = np.asarray(eye)+d*90.
        return np.array(at)+offset*d

    def base(self):
        i, rng = self.index, self.rng
        a0 = np.linspace(-pi, pi, 180, endpoint=False)
        lines = []
        for a in a0:
            start = self.border(a)
            e = np.arcsin(start[2])
            row = []
            for t in np.linspace(0., 1., 28):
                b = e+(pi*.5-e)*t
                row.append(self.scalp([sin(a)*cos(b), -cos(a)*cos(b), sin(b)],
                                      1.68-5.12*np.exp(-t*25.)))
            lines.append(row)
        base = surface('Undercoat', tuple(v*.39 for v in self.color), .663, grain=361, depth=.00017)
        grid('Roots', np.array(lines).transpose(1, 0, 2).reshape(-1, 3)*.001, len(a0),
             base, self.head, closed=True)
        # Sweep the hair from the whole part, curving the direction of the
        # comb as it rounds the occiput. A few fine tips break the outline.
        locks = []
        count = {2: 335, 3: 368, 4: 204, 5: 528, 8: 847, 10: 277, 11: 628, 13: 492}[i]
        for a in np.linspace(-pi, pi, count, endpoint=False):
            a += rng.uniform(-.006, .006)
            if abs(a) > pi:
                a = np.sign(a)*(tau-abs(a))
            h = {8: 3.73, 11: 12., 13: 12., 5: 8.}.get(i, 5.)*rng.uniform(.52, 1.19)
            start = self.border(a)
            flare = np.exp(-(a/.97)**2)
            half = np.tanh(6.*a)
            gather = i in (11, 13)
            end = np.array([.19*sin(a), .87,
                          1.39 if i == 13 else .344 if i == 11 else -.312+.117*cos(a)])
            top = np.array([1.03*sin(a)+(.463*half*flare if i == 8 else .03),
                          -.35*cos(a), flare+.249 if gather else flare+.155*cos(a)])
            if i == 8:
                # Sleek locks turn away from the widow's peak before
                # sweeping back over the temple. Stagger their crests.
                top[2] *= .658
                top[0] += .913*half*flare+.034*sin(41.*a)
                top[1] += .224*flare
            lift = rng.uniform(-.6, 3.91)*(.392 if i == 8 else 1.)
            cut = rng.uniform(.63, 1.)
            line = []
            for t in np.linspace(0., cut, 9):
                mid = (1.-t)**2*start+2.*t*(1.-t)*top+t*t*end
                height = lift+2.16+h*sin(pi*t)**.75 if t else -1.34
                if i == 8 and t:
                    # The two wings sweep outwards from a deep part,
                    # then turn together over each temple.
                    crest = np.exp(-((t-.203)/.121)**2)*flare
                    mid[0] += (.217*half+.031*sin(a*29.))*crest
                    mid[2] += .101*flare*sin(pi*t)*sin(27.*a+t*6.)
                    height += (5.63+1.34*sin(a*41.))*crest
                if i == 11 and abs(a) > 1.7:
                    height *= .526
                line.append(self.scalp(mid, height))
            locks.append(line)
        if i in (3, 5):
            # Comb the hair flat under the close silk band. Leave the
            # visible edge at the nape and the temples full.
            roots = np.asarray(locks)
            ray = unit(roots-[0., 76., 22.])
            edge = 19.-15.3*ray[:, :, 1]
            press = smooth((roots[:, :, 2]-edge+21.)/19.)
            if i == 5:
                # The silver hair is flattened under the turned edge.
                # Retain a thicker pad at the back of the helmet.
                edge = 11.+7.*ray[:, :, 1]
                press = smooth((roots[:, :, 2]-edge+22.)/20.)
            locks = list(roots-ray*(press*(16.2 if i == 5 else 11.6))[:, :, None])
        sweep = lustre('Jet', self.color) if i == 8 else self.mat
        self.draw('Swept hair', locks, 34 if i in (8, 11) else 23, mat=sweep,
                  spread=1.72 if i in (3, 5) else 3.37, bend=1.13 if i != 8 else .581, kink=11.3)
        if i == 8:
            # Fine steel strands break up the dark sweep in raking light.
            pewter = lustre('Salt', (.135, .105, .087))
            glints = np.asarray(locks)[::15].copy()
            glints += unit(glints-[0., 76., 22.])*.85
            self.draw('Silver threads', list(glints), 6, mat=pewter, radius=.076,
                      spread=1.07, bend=.35, kink=11.3)
        self.temples()

    def temples(self):
        i, rng = self.index, self.rng
        depth = {2: -11., 3: -27., 4: -32., 5: -9., 8: -42., 10: -19., 11: -29., 13: -18.}[i]
        if i == 3:
            return self.behind_ear()
        if i == 8:
            return self.sideburns()
        guides = []
        for side in (-1, 1):
            for _ in range(48):
                u = rng.random()
                x = side*(61.78+u*6.8)
                h = depth+(u-.253)**2*15.+rng.uniform(-6., 12.4)
                y = 25.+24.*u
                guides.append(path([(x*.938, y-4., 39.), (x*1.01, y, 26.),
                                    (x*1.066, y, 11.), (x*1.12, y+4., 3.),
                                    (x*1.062, y+6., .6*h), (x*1.013, y+2.+6.*u, h)], 9))
        if i == 5:
            guides = np.array(guides)
            guides[:, :, 0] *= .927
            guides[:, :, 1] += 13.4
            guides = list(guides)
        self.draw('Temples', guides, 15, radius=.095, spread=2.41, bend=.69)

    def sideburns(self):
        """Comb short locks out of the hairline, forward of the ear.

        Sample the taper of the actual jaw, including the hollow at the
        temple. Continue down into the clipped hair on the cheek.
        """
        rng, strands = self.rng, []
        for side in (-1, 1):
            for u in rng.uniform(0., 1., 96):
                j = rng.normal(0., 2.06)
                end = -51.+11.*u+rng.normal(0., 5.6)
                yz = path([(10.+14.*u, 52.+6.*u), (19.+17.*u, 39.+8.*u),
                           (26.+18.*u, 23.+11.*u), (35.+16.*u, 5.),
                           (41.+13.*u, -14.), (43.+12.*u, -29.),
                           (40.+11.*u, end)], 9)
                yz += rng.normal(0., .64, yz.shape)
                line = []
                for k, (y, z) in enumerate(yz):
                    y += j
                    p = self.look.bvh.ray_cast((140.*side, y, z), (-side, 0., 0.))[0]
                    lift = 1.45+1.27*sin(k*.75+u*6.)-3.8*(k == 0)+1.8*(0 < k <= 3)
                    line.append((p.x+side*lift, y, z))
                strands.append(line)
        self.draw('Sideburns', strands, 13, radius=.081, spread=2.1, bend=.72, skin=True)

    def behind_ear(self):
        """A thin, continuous sweep over the helix under Lo Pan's cap."""
        guides = []
        rng = self.rng
        for side in (-1., 1.):
            # A short point immediately in front of the ear. Taper to a
            # few loose fibres, with no second patch on the cheek.
            for u in rng.uniform(0., 1., 49):
                end = -31.+14.*u+rng.normal(0., 2.)
                yz = path([(31.+11.*u, 36.), (36.+13.*u, 24.), (41.+14.*u, 10.),
                           (45.+13.*u, 0.), (48.+11.*u, end*.65), (51.+6.*u, end)], 9)
                guides.append(self.comb(side, yz))
            # Behind the point the line climbs over the cartilage and
            # drops towards the nape. Let the ear stand clear of the hair.
            for u in rng.uniform(0., 1., 105):
                yz = path([(29.+6.*u, 34.), (40., 17.+14.*u), (54., 1.+26.*u),
                           (69., 4.+19.*u), (83., 7.+13.*u), (96., 4.+13.*u),
                           (105.+9.*u, -9.+19.*u), (109.+18.*u, -29.+20.*u)], 9)
                guides.append(self.comb(side, yz))
        self.draw('Temples', guides, 17, radius=.093, spread=1.23, bend=.39)

    def comb(self, side, yz):
        line = []
        for y, z in yz:
            x = self.look.bvh.ray_cast((0., y, z), (side, 0., 0.))[0].x
            # Leave room for the crimson binding on both sides.
            lift = 2.42-6.*smooth((z-12.+(y-76.)*.15)/11.)
            line.append((x+side*lift, y, z))
        return line
