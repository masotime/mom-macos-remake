"""Tailored costumes on the standing armature, measured in metres.

The fitted linings follow the corresponding skin vertices. Belts and
embroidery sit on the chest or hip. Loose cloth and chains move with the
gesture. The portrait and the full figure wear the same costume.
"""
from math import pi

import numpy as np

from brocade import fabric_mesh, fit
from drape import unit
from craft import ellipsoid, link, surface
from clothwork import (BoundCloth, Breeches, Doublet, HangingSleeve, Jerkin, PaddedSleeve, Shoe, Sleeve, Trouser,
                       braid, brooch, closed, cloth, fitted, mantle, seat)
from regalia import Bands, Sash, path, spring, tube
from tlaloc import Sandal
from anatomy import smooth
from wardrobe import THROAT_SWEEP
import shoulders
from skirts import Gown, Greatcoat, Panoply, Peplum, Swallowtail, Tunic


def clavicles(figure, use, depth, width, graph):
    """Turn the cut edge of the scan into the neck below the ear.

    The width of a shoulder section is a poor guide to the neck above it.
    Redistribute the first few courses along the spine, then round the
    trapezius into the original shoulder blades. Distances are in metres.
    """
    x, y, z = figure.neutral[use].T
    phi = np.arctan2(.812*x, .011-y)
    sn, cs = np.sin(phi), np.cos(phi)
    d = depth[use]
    # Front of the throat drops farther to the hollow over the sternum.
    front = np.maximum(0., cs)
    groove = np.exp(-((abs(sn)-.609)/.192)**2)*front
    build = (width-.053)/.019
    t = np.clip(d/.073, .0, 1.)
    slope = .011*sn**2+.016*(1.-cs)
    level = 1.478+slope
    radius = width*(.908+.073*t+.155*t**5)
    if figure.take.index == 10:
        # Follow the sides of the neck down to the linen collar. The
        # two tendons run inwards from behind the ear to the sternum.
        radius = width*(.987+.035*t)
        groove = np.exp(-((abs(sn)-(.91-.58*t))/.211)**2)*front
    sternum = np.column_stack([sn*(radius+.002*groove),
                               -.001-(.056+.013*build)*cs-(.004+.003*build)*groove, level])
    mastoid = np.column_stack([width*.886*sn, .073-(.048+.007*build)*cs-(.004+.002*build)*groove,
                               -.032+.009*(1.-cs)])
    release = smooth((d-.049)/.072)[:, None]
    if figure.take.index == 10:
        release = np.column_stack([smooth((d-.07)/.061), release, release])
        sternum[:, 1] -= .0026*groove+.0035*np.exp(-((t-.62)/.164)**2-(sn/.222)**2)*front
    # Bring the larynx up behind the jaw. The sternocleidomastoid
    # runs from behind the ear to the inner end of the collarbone.
    # Keep the hollow above the sternum and the posterior edge free.
    sweep = THROAT_SWEEP.get(figure.take.index)
    if sweep:
        tendon = np.exp(-((abs(sn)-(.982-.651*t))/.2)**2)*front
        central = front**4*np.exp(-((t-.552)/.203)**2)
        contour = np.sin(np.pi*t)
        # Taper behind the angle before fanning out across the clavicle.
        arch = np.column_stack([sn*(.006*tendon-.009*sn**2)*contour,
                                -sweep*(.55+.45*cs)*contour-.004*tendon-.003*central,
                                -.003*front*contour])
        arch *= smooth(d/.026)[:, None]
        # The head scan now supplies the unbroken upper throat. Preserve
        # the full contours for fitting and turn the hidden upper edge
        # of the shoulder mesh in below the ear.
        tip = .10 if figure.take.index in (4, 10, 12) else .0
        tuck = smooth((.043+.009*cs-d)/.038)*(tip+(.36-tip)*smooth(d/.016))
        if figure.take.index == 2:
            # Keep the throat beneath Sharee's rings at its full width.
            tuck *= .19
        guide = np.empty((len(figure.poses), len(d), 3))
        figure.throat = (use, guide)
    shoulder = .022*sn**2*smooth((z-1.447)/.072)*smooth((.166-d)/.06)
    # Shorten the irregular steps across the shoulder blades before
    # fitting the bands. A long diagonal can put two corners of the
    # same quad on very different slopes at the clavicle.
    around = graph[use][:, use].copy()
    around.data.fill(1.)
    around = around.multiply(1./around.sum(axis=1)).tocsr()
    blend = (.58*smooth((d-.015)/.032)*smooth((.129-d)/.049))[:, None]
    for n, pose in enumerate(figure.poses):
        R, eye, _, _ = figure.take.poses[n].matrices()
        target = mastoid@R.T+eye
        vertex = (figure.frames[n, use]-pose.origin)@pose.spin
        vertex[:, 2] -= shoulder
        # Let the tendon below the ear move with the head. Keep the
        # insertion near the sternum still as the jaw turns.
        neck = target+(sternum-target)*t[:, None]
        neck[:, 1] += .0039*np.sin(np.pi*t)*front*(1.-groove)
        if sweep:
            neck += arch
            # Flexion draws the front of the neck back beneath the jaw.
            # The larynx follows but the insertions on the chest stay still.
            flex = .5*(R[2, 1]+np.hypot(R[2, 1], .018))
            # The tall stack of gold only lets the skin compress a
            # little beneath it when Sharee ducks or recoils.
            give = .073
            if figure.take.index == 2:
                give = .023+.051*smooth((flex-.146)/.166)
            neck[:, 1] += give*flex*contour*(.55+.45*cs)
        local = neck+(vertex-neck)*release
        for _ in range(4):
            local += blend*(around@local-local)
        if sweep:
            guide[n] = local@pose.spin.T+pose.origin
            mid = eye+R@[0., .075, -.033]
            axis = mid+t[:, None]*([.0, .011, 1.478]-mid)
            local[:, :2] += tuck[:, None]*(axis[:, :2]-local[:, :2])
        figure.frames[n, use] = local@pose.spin.T+pose.origin


def neckline(figure):
    """Carry the shoulder mesh through the open neckline into the skull.

    Use the full clavicular surface. An overlapping tube casts a second
    shadow at its base, especially noticeable above the pearl necklace.
    """
    from collections import Counter
    from scipy.sparse import csr_matrix
    from scipy.sparse.csgraph import dijkstra
    v = figure.neutral
    width = {1: .072, 2: .053, 4: .067, 5: .061, 9: .051, 10: .066, 11: .051, 12: .069, 13: .052}[figure.take.index]
    # The trapezius rises very nearly to the cut edge at the back.
    # Measure distance over the skin from the open ring so the shoulder
    # blades remain in place as the tendons turn with the head.
    edges = Counter(tuple(sorted((i, j))) for face in figure.faces if v[face[0], 2] > 1.31
                  for i, j in zip(face, face[1:]+face[:1]))
    ring = np.unique([e for e, n in edges.items() if n == 1 and min(v[list(e), 2]) > 1.5])
    figure.neck_ring = ring
    a, b = np.array(list(edges)).T
    distance = np.linalg.norm(v[a]-v[b], axis=1)
    net = csr_matrix((distance, (a, b)), shape=(len(v), len(v)))
    depth = dijkstra(net, directed=False, indices=ring, min_only=True, limit=.143)
    use = np.isfinite(depth)
    clavicles(figure, use, depth, width, net+net.T)


class Court:
    def __init__(self, root, body, c, figure):
        self.root, self.body, self.c, self.figure = root, body, c, figure
        self.moving = []
        self.beads = []
        i = c.index
        self.gold = c.metal
        self.lace = c.gimp
        self.silk = c.outer
        self.facing = c.inner
        self.red = cloth('Carmine', 0x9d0c18)
        self.ink = cloth('Twilight', 0x170f22)
        self.linen = cloth('Flax', 0xf1dfce)
        self.boot = surface('Hide', (.071, .026, .014), .485, grain=134, depth=.00063)
        self.cut = Doublet(figure)
        self.clad()
        if i in (2, 4, 5, 10, 11, 13):
            neckline(figure)
        {2: self.sharee, 3: self.lo_pan, 4: self.jafar, 5: self.oberic,
         8: self.tauron, 10: self.horus, 11: self.ariel, 13: self.kali}[i]()

    def clad(self):
        f = self.figure
        i = self.c.index
        z = f.neutral[:, 2]
        arm = f.weights[:, [1, 2, 6, 7]].sum(axis=1) > .5
        if i == 2:
            # Fitted lining beneath the front and back panels. Rise
            # along the hip before meeting the side of the sash.
            hem = .768+.181*smooth((abs(f.neutral[:, 0])-.074)/.126)
            inside = np.minimum(z-hem, 1.08-z)
            inside[arm] = -.02
            self.moving.append(BoundCloth(self.root, f, inside, self.silk, self.red, 'Hip lining'))
            fitted(f, self.silk, ~arm & (z > 1.244) & (z < 1.399))
            return
        if i == 4:
            self.silk = cloth('Madder', 0xa02d2d, .112, .648)
            fitted(f, self.silk, z > .74)
            fitted(f, self.red, ~arm & (z > .543) & (z < .757))
            return
        base = self.linen if i in (10, 11) else self.ink if i == 13 else self.silk
        covered = ~arm & (z > .798)
        if i == 11:
            covered &= z < 1.397
        if i == 13:
            covered &= (z < 1.36)&(arm == 0)&(abs(f.neutral[:, 0]) < .128)
        if i == 10:
            covered &= z < 1.459
        if i == 5:
            x, y, _ = f.neutral.T
            covered &= (z < 1.234)|(abs(x) > .157)|(((y > .064)|(abs(x) > .128))&(z < 1.449))
        if i == 3:
            covered &= (z < 1.509)|(abs(f.neutral[:, 0]) > .071)
        fitted(f, base, covered | (arm & (i in (3, 5, 8))))
        legs = (z <= .822)&~arm
        if i in (3, 10, 8):
            trouser = {3: 0x102c6f, 8: 0x656270, 10: 0x194789}[i]
            if i == 10 and f.take.role in ('study', 'summon'):
                trouser = 0x354a25
            fitted(f, cloth('Breeches', trouser), ~arm & (z < 1.071))
            fitted(f, self.boot, ~arm & (z < (.121 if i == 3 else .32)))
        else:
            fitted(f, self.ink, legs)

    def pose(self, n):
        for part in self.moving:
            part.pose(n)
        if self.beads:
            belt = self.bead_belt
            ring = belt.points(n)[8]+belt.out*.008
            for bead, point in zip(self.beads, ring[::3]):
                bead.location = point

    def belt(self, leather, welt):
        sash = Sash(self.body, self.figure, leather, welt, ease=.013 if self.c.index == 2 else .038)
        self.moving.append(sash)
        return sash

    def sharee(self):
        f, b = self.figure, self.body
        from filigree import Gorget
        self.moving.append(Gorget(b, f, self.gold))
        # A fully lined, closed bustier in the same oxblood and gold
        # as the beaded hip panels.
        a = self.cut.axis
        bust = cloth('Oxblood', 0x541017, .11)
        hem = 1.242+.016*np.sin(a)**2
        neck = 1.413+.023*np.cos(3.*a)**2
        panel = self.cut.cut(b, bust, hem, neck, .012, .0016)
        for row in (0, 2, -3, -1):
            closed(b, panel[row], self.gold, .0034)
        for j in range(8, 122, 8):
            braid(b, panel[:, j], self.lace, .00101)
        for sign in (-1, 1):
            braid(b, [panel[int(38.-12.*np.sin(j*pi/22.)), 64+sign*j]
                     for j in range(26)], self.lace, .00284)
        self.pin = brooch(b, (0., 0., 0.), self.gold, self.red, .021, depth=.85)
        # The facing curves in at the centre. Seat the pin across both
        # sides of the seam, just above the embroidered point.
        seat(self.pin, panel[42, 62:67].mean(axis=0), panel[46, 64]-panel[38, 64], .00417)
        # Two narrow falls from the beadwork. Leave the outer thighs free.
        belt = self.belt(self.red, self.lace)
        self.moving.append(Tunic(self.root, f, belt, None, .126, panels=[
            (False, .112, .155, self.red, self.silk), (True, .118, .163, self.red, self.silk)]))
        for sign in (-1, 1):
            self.moving.append(Bands(self.root, f, sign, True, [
                        (.128, .157, .063, self.gold), (.135, .15, .065, self.lace)]))
            self.moving.append(Bands(self.root, f, sign, False, [
                        (.219, .298, .042, self.gold), (.251, .264, .044, self.lace),
                        (.283, .293, .044, self.lace)]))
            self.moving.append(Sandal(self.root, f, sign, self.gold))
        self.bead_belt = belt
        line = belt.points(0)[8]
        for j, p in enumerate(line[::3]):
            at = p+self.cut.out[3*j]*.008
            self.beads.append(ellipsoid('Bead', at, (.009, .009, .013),
                                        self.linen if j%2 else self.gold, b, n=10))

    def lo_pan(self):
        b, f = self.body, self.figure
        # Tuck the top of the under-tunic beneath the facing. The
        # articulated throat above this line belongs to the head.
        x, _, z = f.neutral.T
        cover = smooth((.174-abs(x))/.064)*smooth((z-1.42)/.051)
        k = cover > 0.
        for n, p in enumerate(f.poses):
            section = (f.frames[n, k]-p.origin)@p.spin
            u = cover[k, None]
            section[:, :2] *= 1.-.19*u
            section[:, 2] -= cover[k]*np.maximum(0., section[:, 2]-1.45)*.78
            f.frames[n, k] = section@p.spin.T+p.origin
        for n, p in enumerate(f.poses):
            # Let the shoulder slope away from the collar. Keep full
            # range of movement as the arm comes up over the head.
            for s in (-1, 1):
                a, bicep, _ = p.arms[s]
                d = (bicep-a)@p.spin
                k = (x*s > .12)&(z > 1.268)
                torso = (f.frames[n, k]-p.origin)@p.spin
                lower = smooth((torso[:, 2]-1.424)/.112)*smooth((z[k]-1.31)/.135)
                lower *= smooth((.125-d[2])/.352)*smooth((abs(x[k])-.12)/.062)
                torso[:, 2] -= .026*lower
                f.frames[n, k] = torso@p.spin.T+p.origin
        braidmat = surface('Braid', (.823, .32, .019), .414, .646, grain=233, depth=.00041)
        silk = cloth('Deep blue silk', 0x102762, .103)
        trousers = [Trouser(self.root, f, s, silk) for s in (-1, 1)]
        self.moving.extend(trousers)
        belt = Sash(b, f, self.silk, self.silk, ease=.014)
        shirt = Tunic(self.root, f, belt, self.red, .182, trousers=trousers)
        self.moving.extend([belt, shirt, CourtCoat(self, shirt, braidmat)])
        for s in (-1, 1):
            self.moving.append(Swallowtail(self.root, f, s, self.silk, self.ink, braidmat))
            self.moving.append(HangingSleeve(self.root, f, s, self.silk, self.ink, braidmat,
                        [(-.028, .021), (-.005, .045), (.048, .062), (.152, .06),
                         (.268, .057), (.382, .059), (.491, .048), (.623, .044)],
                        drop=.014, band=.014, fold=.0028))
            self.moving.append(Shoe(self.root, f, s, self.boot, self.ink, size=1.039, height=.093))

    def jafar(self):
        b, f = self.body, self.figure
        chest = self.cut.cut(b, None, 1.043, 1.487, .012, .0028)
        # Feather the upper courses into the shoulder of the sleeve.
        # A vertical cut-off here would leave a shelf on the back.
        top = smooth((chest[:, :, 2]-1.381)/.106)
        chest[:, :, :2] *= 1.-.247*top[:, :, None]
        self.coat = fabric_mesh('Red coat', chest, self.silk, b, thickness=.0046, reverse=True)
        self.wrap = shoulders.Scarf(b, f, self.linen, self.gold, chest)
        self.moving.append(self.wrap)
        blood = cloth('Safflower piping', 0x7c111a, .16)
        for s in (-1, 1):
            # The fitted shoulder already wears madder silk. Ease
            # the bell out of that lining below the scarf.
            self.moving.append(HangingSleeve(self.root, f, s, self.silk, self.red, blood,
                        [(.083, .029), (.117, .047), (.164, .071), (.196, .073),
                         (.302, .062), (.405, .064), (.499, .055), (.625, .043)],
                        drop=.042, band=.024, fold=.0031))
            self.moving.append(Sandal(self.root, f, s, self.boot))
        # Curved scabbard behind the near hip. The hanging body pivots
        # on a short frog. Keep the guard in front of the elbow.
        sheath = link('Scimitar', parent=b, pos=(.213, -.059, 1.052), rot=(.298, -.201, .433))
        self.scabbard = sheath
        steel = surface('Damascene', (.241, .198, .162), .301, .706, grain=346, depth=.00014)
        blade = path([(.002, 0., 0.), (.065, .115, -.11), (.148, .257, -.268),
                    (.192, .361, -.463), (.19, .369, -.595)], 53)
        r = np.interp(np.linspace(0., 1., 53), [0., .81, .939, 1.], [.032, .026, .023, .002])
        shape = tube(blade, r, 20, oval=.582, axis=(1., 0., 0.))
        fabric_mesh('Sheath', shape, self.boot, sheath, thickness=.0041)
        for k in (slice(0, 4), slice(9, 11), slice(40, 43), slice(47, None)):
            band = blade[k, None]+1.17*(shape[k]-blade[k, None])
            fabric_mesh('Mount', band, self.gold, sheath, thickness=.0036)
        line = path([(.006, .0, .0), (.0, -.067, .041), (-.006, -.116, .056), (.004, -.137, .083)])
        braid(sheath, line, self.ink, .016)
        for j in range(4, 27, 4):
            ellipsoid('Binding', line[j], (.017, .006, .016), self.gold, sheath, n=14, rot=(-.41, 0., 0.))
        ellipsoid('Pommel', line[-1], (.019,)*3, self.gold, sheath, n=24)
        braid(sheath, path([(-.009, .032, .065), (-.002, .002, .026),
                          (.004, -.011, -.011), (.008, -.059, -.049)]), steel, .013)
        lace = cloth('Yellow silk', 0xc49627, .253)
        sash = Sash(b, f, lace, self.lace, ease=.025, width=.039)
        shirt = Tunic(self.root, f, sash, self.silk, .288)
        self.moving.extend([sash, shirt, Tassels(self.root, shirt, lace, self.lace),
                            SwordBelt(self.body, shirt, sheath, blade, r, self.boot)])

    def oberic(self):
        from sunburst import Purses, Robe
        b, f = self.body, self.figure
        cream = cloth('Cloth of gold', 0xe9a135, .194)
        amber = cloth('Amber', 0x995321, .136)
        patina = surface('Verdigris', (.055, .098, .019), .373, .43)
        plum = cloth('Mulberry', 0x541445, .132)
        silk = cloth('Tyrian purple', 0x631748, .084)
        self.robe = Robe(self, cream, patina)
        for s in (-1, 1):
            self.moving.append(HangingSleeve(self.root, f, s, cream, amber, self.lace,
                       [(-.041, .026), (-.014, .052), (.058, .078), (.169, .075),
                        (.305, .064), (.399, .063), (.52, .051), (.627, .044)],
                       drop=.039, band=.017, fold=.0035))
        belt = Sash(b, f, plum, silk, ease=.023)
        leaf = surface('Willow leather', (.094, .173, .057), .403)
        shoes = self.shoes(leaf, self.gold)
        skirt = Gown(self.root, f, belt, cream, self.gold, shoes=shoes,
                     width=.349, depth=.275, lift=.079, flutes=13)
        cord = cloth('Aubergine', 0x310e39, .103)
        self.purses = Purses(self.root, skirt, plum, silk, cord, self.gold)
        self.moving.extend([belt, skirt, self.purses])

    def shoes(self, mat, welt):
        low = [Shoe(self.root, self.figure, s, mat, welt, height=.163) for s in (-1, 1)]
        self.moving.extend(low)
        return low

    def collar(self, cloth, lining, rim, width, high, front):
        # A high rolled collar above a separate shoulder yoke. Leave an
        # opening down the front for the braid, gem or throat chain.
        b = self.body
        t = np.linspace(0., 1., 47)[:, None]
        opening = .089
        a = np.linspace(-pi+opening, pi-opening, 129)[None, :]
        u = np.cos(a)
        back = np.clip((u+1.)*1.7, 0., 1.)
        inner = .131+.011*back
        r = inner+(width-inner)*(.18*t+.82*t*t)+.0078*np.sin(7.*a+2.*t)
        rimroll = .014*np.exp(-((t-.934)/.052)**2)
        x = (r+rimroll)*np.sin(a)
        y = .016+(.153+.078*t+rimroll)*u
        h = 1.439-.078*np.maximum(-u, .0)**2.6
        dip = np.maximum(.0, -u)
        # The red cape stands high at the ears and drops in two
        # stages into the broad, gold-bound turn over the chest.
        # Sweep back at the temples so the bright piping clears
        # the mouth in profile and the nose on recoil.
        y += .118*t**1.48*smooth((.421-u)/.924)*(1.-smooth((dip-.433)/.349))
        high -= .032*smooth((.355-u)/.823)
        dip = smooth((dip-.423)/.332)*.792+.208*dip**7
        z = h+(high-h)*t-(high-front)*t*dip
        z += .009*np.cos(4.*a+t*1.32)
        mesh = np.stack((x, y, z), axis=2)
        panel = fabric_mesh('Standing collar', mesh, cloth, b, inside=lining, closed=False,
                            thickness=.009)
        # Weave the outer gold bars into the velvet. The inside
        # stays plain all the way up to the rolled edge.
        row, col = np.indices((len(t)-1, a.shape[1]-1))
        stripe = (row >= 34) & (abs(col-63.5) == 45.5)
        stripe |= (row >= 43) | (abs(col-63.5) >= 63.)
        panel.data.materials.append(cloth)
        panel.data.materials.append(rim)
        panel.data.polygons.foreach_set('material_index', 2*stripe.astype(np.int32).ravel())
        self.collar_edge = braid(b, mesh[-1], rim, .0051)
        for k in (0, -1):
            braid(b, mesh[:, k], rim, .0074)
        return mesh

    def tauron(self):
        b, f = self.body, self.figure
        trim = surface('Bullion', (.965, .477, .021), .343, .541, grain=273, depth=.00109, glow=.123)
        crimson = cloth('Scarlet pile', 0x730819, .28, .626)
        fire = cloth('Cherry', 0xc81216, .12, .497)
        grey = cloth('Charcoal', 0x4a4446, .069)
        ash = cloth('Ash lining', 0x989390, .113)
        fitted(f, grey, f.neutral[:, 2] > 1.08)
        fitted(f, crimson, f.neutral[:, 2] > 1.438)
        self.moving.append(Breeches(self.root, f, cloth('Pewter', 0x676467, .073, .673)))
        self.cut.cut(b, grey, 1.046, 1.433, .012, .0018)
        # Red train, ash lining and two sleeves inside the split cape.
        self.moving.append(Greatcoat(self.root, f, crimson, self.ink, ash, trim))
        mantle(b, [(1.523, .076, .088, .013, .081), (1.579, .141, .129, .019, .169),
                  (1.544, .223, .156, .021, .154), (1.51, .276, .182, .011, .161)],
                crimson, trim, flutes=11., fold=.0064, trim=(-1,))
        self.collar(crimson, fire, trim, .164, 1.666, 1.444)
        velvet = cloth('Wine red velvet', 0x730413, .126, .76)
        self.stock = shoulders.Stock(b, velvet, trim)
        self.moving.append(self.stock)
        for s in (-1, 1):
            sleeve = PaddedSleeve(self.root, f, s, crimson, trim, [
                    (-.043, .016), (.016, .078), (.179, .072), (.316, .065),
                    (.415, .064), (.58, .056), (.611, .06)], band=.013, fold=.0037)
            self.moving.extend([sleeve, Panoply(self.root, sleeve, crimson, ash, trim)])
            self.moving.append(Shoe(self.root, f, s, crimson, trim, size=1.139, height=.424, greave=True))
        self.moving.append(Sash(b, f, trim, self.lace, ease=.024, width=.088))
        # A braided double closure continues out of the piping.
        for s in (-1, 1):
            braid(b, [(.015*s, -.218, 1.445), (.009*s, -.207, 1.423),
                      (.008*s, -.184, 1.399), (.009*s, -.174, 1.372)], trim, .0075)

    def horus(self):
        b, f = self.body, self.figure
        wool = cloth('Umber wool', 0x693712, .071, .723)
        suede = cloth('Suede', 0xab703d, .092, .642)
        leather = cloth('Tawny leather', 0x96582c, .077, .701)
        ivory = cloth('Rolled linen', 0xffecd1)
        self.cut.cut(b, leather, 1.048, 1.431, .013, .003)
        self.moving.append(Jerkin(self.root, f, leather, suede, neck=1.446))
        silver = shoulders.hood(b, wool, suede, ivory)
        study = f.take.role in ('study', 'summon')
        sash = Sash(b, f, self.boot if study else suede, leather, ease=.029, width=.064)
        self.moving.append(sash)
        self.moving.append(Buckle(b, sash, silver))
        self.moving.append(Tunic(self.root, f, sash, leather, .096))
        for s in (-1, 1):
            self.moving.append(HangingSleeve(self.root, f, s, ivory, self.linen, self.linen, [
                (-.056, .016), (-.024, .074), (.062, .087), (.181, .071), (.274, .063),
                (.329, .074), (.357, .078)], drop=.053, fold=.0038, band=.012))
            self.moving.append(Shoe(self.root, f, s, self.boot, wool, size=1.036, height=.414))

    def ariel(self):
        b, f = self.body, self.figure
        sea = cloth('Jade', 0x195433, .137)
        willow = cloth('Willow', 0x359859, .172)
        shift = cloth('Lawn', 0x84a3da, .139)
        self.cut.cut(b, shift, 1.245, 1.427, .011, .0034)
        a = self.cut.axis
        stays = self.cut.cut(b, sea, 1.055-.025*np.cos(a)**8, 1.261+.036*np.sin(a)**2,
                             .018, .0018)
        radial = self.cut.out
        for k in (0, -1):
            closed(b, stays[k]+.003*radial, self.gold, .0083)
        # Gilt scrolls in the green stays meet beneath a broad busk.
        # Follow the dress itself through the waist and bust.
        for side in (-1, 1):
            for line in (2, 4, 23):
                j = 64+side*line
                braid(b, stays[:, j]+.004*radial[j], self.gold, .0047)
            for height in (13., 35.):
                u = np.linspace(.0, 2.48*pi, 63)
                r = np.linspace(1., .132, len(u))
                row = height+8.8*r*np.sin(u)
                col = 64.+side*(12.-8.6*r*np.cos(u))
                i, j = row.astype(int), col.astype(int)
                vertical, across = (row-i)[:, None], (col-j)[:, None]
                low = stays[i,j]+vertical*(stays[i+1,j]-stays[i,j])
                high = stays[i,j+1]+vertical*(stays[i+1,j+1]-stays[i,j+1])
                braid(b, low+across*(high-low)+.004*radial[j], self.gold, .00414)
        for k in (8, 25, 42):
            brooch(b, stays[k,64]-(0., .009, 0.), self.gold, sea, .0136)
        belt = self.belt(sea, self.gold)
        shoes = self.shoes(shift, sea)
        gown = Gown(self.root, f, belt, willow, self.linen, shoes=shoes, width=.396,
                    depth=.34, lift=.049, flutes=17, trim=False)
        self.moving.extend([gown, Peplum(self.root, gown, shift, self.lace)])
        mint = cloth('Mint', 0x85c9ae, .21)
        self.folds = shoulders.fichu(b, mint, self.linen, self.gold, self.lace)
        for side in (-1, 1):
            self.moving.append(HangingSleeve(self.root, f, side, shift, shift, self.linen, [
                (-.053, .009), (.006, .081), (.116, .082), (.201, .062), (.267, .067),
                (.304, .073), (.341, .081)], fold=.0038, band=.011, drop=.168))

    def kali(self):
        from filigree import Necklace
        from kali import collar, gloves, Girdle, Cape
        f, b = self.figure, self.body
        satin = cloth('Blue-black satin', 0x28233d, .102, .567)
        velvet = cloth('Tyrian velvet', 0x29133d, .236, .662)
        edge = cloth('Shot silk binding', 0x494e7b, .177, .493)
        lining = cloth('Crimson lining', 0xbd0d1f, .082, .443)
        self.moving.append(Necklace(b, f, self.gold))
        self.high_collar = collar(self, satin, velvet, edge)
        gloves(self)
        belt = Sash(b, f, satin, satin, ease=.021)
        shoes = self.shoes(self.ink, satin)
        skirt = Gown(self.root, f, belt, satin, self.ink, shoes=shoes, width=.297,
                     depth=.264, lift=.051, flutes=13, trim=False)
        self.moving.extend([belt, skirt, Girdle(self, skirt),
                            Cape(self, velvet, lining, edge)])


class Buckle:
    """An open silver frame around the tongue of Horus's belt."""
    def __init__(self, body, sash, silver):
        self.sash = sash
        self.pin = link('Buckle', parent=body)
        corners = np.array([(-.044, .022), (-.044, -.022), (-.039, -.028), (.039, -.028),
                            (.044, -.022), (.044, .022), (.039, .028), (-.039, .028)])
        rim = [(x, -.003+.149*abs(x), z) for x, z in corners]
        closed(self.pin, rim, silver, .0056)
        braid(self.pin, [(-.043, .003, .0), (-.011, -.011, .0),
                         (.004, -.008, .0), (.012, -.001, .0)], silver, .0034)
        self.pose(0)

    def pose(self, n):
        a = self.sash.points(n)
        self.pin.location = a[7, 64]-(0., .008, .0)
        self.pin.rotation_euler.x = np.arctan2(a[13, 64, 1]-a[1, 64, 1],
                                               a[1, 64, 2]-a[13, 64, 2])


class CourtCoat:
    """Lo Pan's open jacket. The short blue skirts ride over the red shirt."""
    opening = np.arange(68, 189)%128

    def __init__(self, tailor, shirt, braidmat):
        self.shirt = shirt
        self.figure = f = tailor.figure
        b = tailor.body
        # Separate layers from the waist to the stand collar. Ease at
        # the armhole changes into a narrow roll against the throat.
        rows = tailor.cut.cut(b, None, 1.098, 1.445, .008, .0023, steps=45)
        a = tailor.cut.axis[None, :]
        sn, cs = np.sin(a), np.cos(a)
        front = np.maximum(0., -cs)
        folds = .0012*np.sin(19.*a)
        z, w, d, y, dip = path([(1.452, .207, .112, .021, .004),
                 (1.487, .195, .107, .021, .007), (1.511, .131, .099, .014, .013),
                 (1.518, .084, .093, .006, .019), (1.526, .08, .091, .003, .017),
                 (1.548, .08, .092, .001, .016)], 28).T[:, :, None]
        inset = np.stack([(w+folds)*sn, y+(d+folds)*cs, z-dip*front**2.8], axis=2)
        # Ease out the turn of the pectoral through the clavicle.
        # A corner between the two cuts would make a horizontal shelf.
        rows = np.vstack([rows, inset])
        from scipy.ndimage import gaussian_filter1d
        rows[31:58] = gaussian_filter1d(rows, 3.49, axis=0)[31:58]
        shift = tailor.cut.out
        vest = rows[:-4, 55:74].copy()
        vest[:, :, 1] += .0032
        vest[0, :, 2] -= .044
        fabric_mesh('Carmine shirt', vest, tailor.red, b, closed=False, thickness=.004, reverse=True)
        # Coat panels meet behind the neck. The gold facing turns up
        # and around the collar on the same pattern as the blue silk.
        self.coat = rows[:, self.opening]+.005*shift[self.opening]
        self.coat[:6] += np.linspace(.012, 0., 6)[:, None, None]*shift[self.opening]
        # Cut the two facings on the straight grain. Carry their width
        # through the turn over the chest. Ease the dart into the silk
        # instead of widening the opening at each rib.
        for sign, half in ((-1., self.coat), (1., self.coat[:, ::-1])):
            collar = smooth((np.arange(len(rows))-32.)/30.)
            gap = .0265-.0076*collar
            edge = gap[:, None]+.0067*np.arange(15)[None, :]
            falloff = 1.-smooth((np.arange(15)-2.)/12.)
            half[:, :15, 0] += (sign*edge-half[:, :15, 0])*falloff
        ob = fabric_mesh('Silk jacket', self.coat, tailor.silk, b, closed=False,
                         thickness=.0063, reverse=True)
        ob.data.materials.append(braidmat)
        cols = len(self.opening)-1
        facing = np.zeros((len(rows)-1, cols), np.int32)
        facing[:, :2] = facing[:, -2:] = 1
        facing[-8:] = 1
        ob.data.polygons.foreach_set('material_index', facing.ravel())
        for k in (0, -1):
            braid(b, self.coat[:, k], tailor.lace, .00193)
        braid(b, self.coat[-1], tailor.lace, .00184)
        # Pairs of domed buttons. Two passes of twisted cord make a
        # shallow loop around the opposite shank, easing between them.
        for row in (1, 9, 17, 25, 33):
            at = rows[row, 51:78]+.0095*shift[51:78]
            u = np.linspace(-1., 1., len(at))
            at[:, 1] -= .008*(1.-u*u)
            at[:, 2] -= .0058*(1.-u*u)
            for s in (-1., 1.):
                braid(b, at+np.array([.0, .0, .0023*s]), braidmat, .00269)
            for k in (0, -1):
                ellipsoid('Button', at[k], (.0106, .0089, .0106), tailor.gold, b, n=18)
                ellipsoid('Shank', at[k]+[0., -.007, 0.], (.0052,)*3, tailor.lace, b, n=12)
        form = self.panels(0)
        self.laps = fabric_mesh('Hip seam', form, tailor.silk, b,
                                closed=False, thickness=.0046, reverse=True)
        self.laps.data.materials.append(braidmat)
        border = np.zeros((len(form)-1, cols), np.int32)
        border[0] = 1
        border[:, :2] = border[:, -2:] = 1
        self.laps.data.polygons.foreach_set('material_index', border.ravel())

    def panels(self, n):
        p = self.figure.poses[n]
        fall = (self.shirt.points(n)[:21, self.opening]-p.origin)@p.spin
        outward = self.shirt.belt.out[self.opening]
        lap = fall[::-1]+.0107*outward
        # Span the sash with the same darts at both ends of the seam.
        t = np.linspace(0., 1., 9)[1:, None, None]
        darts = (1.-t)*lap[-1]+t*self.coat[0]+.0032*np.sin(pi*t)*outward
        return np.vstack([lap, darts])

    def pose(self, n):
        fit(self.laps, self.panels(n))


class Tassels:
    """Two golden cords ride over the skirt and part below the belt."""

    def __init__(self, root, shirt, silk, gold):
        self.shirt = shirt
        take = shirt.figure.take
        self.lag = spring(take, [p.gust for p in take.poses])
        self.polygons = [tuple(f.vertices) for f in shirt.wrap.data.polygons]
        self.knot = link('Waist knot', parent=root)
        ellipsoid('Loop', (0., 0., 0.), (.022, .013, .018), silk, self.knot, n=20)
        ellipsoid('Binding', (0., 0., 0.), (.009, .0146, .019), gold, self.knot, n=20)
        self.parts = []
        for name, form, material in self.pieces(0, silk, gold):
            self.parts.append(fabric_mesh(name, form, material, root, thickness=0.))

    def pieces(self, n, silk=None, gold=None):
        skirt = self.shirt
        pose = skirt.figure.poses[n]
        body = skirt.points(n)
        from mathutils.bvhtree import BVHTree
        surface = BVHTree.FromPolygons(body.reshape(-1, 3), self.polygons)
        # Take the normal just outside the folds, keeping clear of the
        # raised knee. One cord runs down the thigh, the other drops
        # below it. Anchor both to a knot on the near side of the sash.
        cover = skirt.panel(n, body, False, .137, .092)
        knot = skirt.belt.points(n)[5, 72]+.016*skirt.belt.out[72]
        fasten = knot@pose.spin.T+pose.origin
        at, normal, _, d = surface.find_nearest(fasten)
        if d < .038:
            normal = np.array(normal)
            fasten += normal*max(0., .015-np.dot(fasten-at, normal))
        self.knot.location = fasten
        for k, (end, length) in enumerate(((27, 33), (13, 55))):
            v = np.linspace(0., 1., length)
            x = 22.+(end-22.)*smooth(v/.87)+1.17*np.sin(pi*v*(2.1+k))+.88*v*self.lag[n]
            j = np.clip(x, 0., 29.).astype(int)
            i = np.arange(length)
            line = cover[i, j]+(x-j)[:, None]*(cover[i, j+1]-cover[i, j])
            line += .0056*unit(cover[i, 15]-body[i.clip(max=len(body)-1), 64])
            line[:4] += (np.asarray(self.knot.location)-line[0])*np.linspace(1., .0, 4)[:, None]
            # Smooth the turn over the first pleat. Keep a rolled edge
            # and a tapered skirt of yarn on either side of the binding.
            from scipy.ndimage import gaussian_filter1d
            line[1:] = gaussian_filter1d(line, 1.15, axis=0)[1:]
            drape = .0056+.0018*smooth((v-.83)/.17)
            # During the surrender the upper folds swing up under the
            # knot. Ease the first turn over them before adding width.
            for point in line[1:10]:
                at, normal, _, d = surface.find_nearest(point)
                normal = np.array(normal)
                gap = np.dot(point-at, normal)
                if d < .025 and gap < .0094:
                    point += (.0094-gap)*normal
            axis = pose.spin[:, 1]
            yield 'Drawstring', tube(line, drape, 14, axis=axis), silk
            tail = np.linspace(0., 1., 18)
            if k:
                fringe = line[-1]+tail[:, None]*[.004*self.lag[n], -.006, -.073]
            else:
                # The short fringe still lies over the thigh. Follow
                # the last tuck down the knee until the loose threads
                # clear the hem, including the last turn of the bow.
                base = cover[length-1:length+7, end]
                fringe = path(base, len(tail))+line[-1]-base[0]
                fringe -= np.outer(.013*tail, pose.spin[:, 1])
            r = (.007+.009*tail**.73)*(1.-.56*tail**19)
            fold = tube(fringe, r, 40)
            knot = np.cos(20.*np.arange(40)*pi/40.)[None, :, None]
            fold += (fold-fringe[:, None, :])*(.103*knot)
            yield 'Tassel', fold, silk
            yield 'Binding', tube(fringe[1:5], .0098, 16), gold

    def pose(self, n):
        for ob, (_, form, _) in zip(self.parts, self.pieces(n)):
            fit(ob, form)


class SwordBelt:
    """Leather loop suspending the scabbard just outside the raised thigh."""

    def __init__(self, body, shirt, sword, blade, radius, leather):
        self.shirt = shirt
        self.sword = sword
        self.sweep = blade[:38]@np.asarray(sword.rotation_euler.to_matrix()).T
        self.r = radius[:38, None]+.009
        form = self.points(0)
        self.loop = fabric_mesh('Sword loop', form, leather, body, thickness=.0015)

    def points(self, n):
        p = self.shirt.figure.poses[n]
        belt = self.shirt.belt.points(n)
        z = belt[7, 39, 2]
        start = np.array([.214, -.059, z])
        # Sweep spheres along the rigid blade. A crease in the cloth
        # under the guard lifts the leather, never the cutting edge.
        kilt = (self.shirt.points(n).reshape(-1, 3)-p.origin)@p.spin
        front = kilt[kilt[:, 0] > .123]
        y, h = (self.sweep+start)[:, 1:].T
        d2 = (front[:, 1]-y[:, None])**2+(front[:, 2]-h[:, None])**2
        extra = self.r-9.7*d2+front[:, 0]-self.sweep[:, :1]-start[0]
        start[0] += max(0., extra.max())
        self.sword.location = start
        strap = path([belt[2, 42], start+[-.015, -.012, .018],
                      start+[.017, -.005, .012], start+[.017, .006, -.026],
                      start+[-.003, .014, -.036], belt[11, 34]], 32)
        return tube(strap, .009, 14, .663, axis=(0., -.91, .17))

    def pose(self, n):
        fit(self.loop, self.points(n))
