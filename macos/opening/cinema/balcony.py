"""One stone balcony seen from the valley, then beside Merlin's raised arm."""
from math import cos, sin, sqrt, pi, tau

import numpy as np
from mathutils import Vector

from craft import (link, block, lathe, surface, grid, mesh, subdiv, thicken, cord,
                   ellipsoid, lamp, camera, orient, sky)
from edit import FPS, ramp, flicker, conjure
from drape import casting_arm, hanging_sleeve, robe_section
from folds import folded_pattern
from performance import tower_pose
from faces import Face, template, BASE_HAND, expression
from stone import stonework, rock, Bond, arch, brazier
from valley import mountains


def parapet(stage, mats, wide):
    mortar = rock('Worn mortar', (.059, .047, .043))
    cap = rock('Pale sandstone', (.442, .344, .257))
    walls = Bond(mats, 118)
    block('Balcony foundation', (0, .043, -.177), (2.51, 2.46, .317), mortar, stage, .012)
    for j in range(3):
        walls.run((-1.34, -1.138), (1.34, -1.138), -.55+j*.25, .25, .402, .64)
        for sign in (-1, 1):
            walls.run((sign*1.135, -.988), (sign*1.135, 1.14), -.55+j*.25, .25, .393, .64)
    for z, h, length, width in ((-.53, .14, 2.69, 2.55), (-.65, .09, 2.47, 2.45),
                               (-.751, .13, 2.29, 2.48)):
        block('Cornice', (0, -.022, z), (length, width, h), cap, stage, .029)
    for j in range(8):
        walls.run((-1.1, -.889+j*.252), (1.1, -.889+j*.252), -.081, .1, .25, .61, vary=.001)
    runs = [((-1.345, -1.14), (1.345, -1.14)),
            ((1.139, -.96), (1.139, 1.16)), ((-1.139, -.96), (-1.139, 1.16))]
    for p, q in runs:
        axis = int(q[0] == p[0])
        core = [abs(p[0]-q[0]), abs(p[1]-q[1]), .71]
        core[1-axis] = .297
        if wide:
            # Recess the exposed mortar on the end grain of the front wall.
            core[axis] -= .112
        block('Mortar', ((p[0]+q[0])/2, (p[1]+q[1])/2, .48), core, mortar, stage)
        for i in range(3):
            walls.run(p, q, .2+.215*i, .215, .374, .44, vary=.013)
        walls.run(p, q, .841, .107, .401, .58, vary=.002)
    positions = [(x, -1.14) for x in (-1.138, -.382, .382, 1.138)]
    for s in (-1, 1):
        positions.extend([(s*1.138, -.382), (s*1.138, .378), (s*1.138, 1.138)])
    for i, (x, y) in enumerate(positions):
        for j in range(2):
            walls.add((x, y, 1.042+j*.168), (.368, .383, .161))
        block('Merlon crown', (x, y, 1.325), (.402, .405, .125), cap, stage, .027)
        block('Lip', (x, y, 1.246), (.42, .424, .049), mats[i % 5], stage, .014)
    for s in (-1, 1):
        for j in range(8):
            l = 2.32-.231*j
            block('Cantilever', (.862*s, 1.1-l*.5, -.894-.238*j),
                  (.338, l, .238), mats[(j+2)%5], stage, .027)
    walls.build(stage, radius=.021, steps=3)


def tower(wide):
    stage = link('High watch')
    stone = stonework()
    pale = rock('Window trim', (.327, .266, .221))
    grout = rock('Mortar', (.079, .059, .048))
    width, front, back = 2.68, 1.29, 6.65
    walls = Bond(stone, 354)
    low = -63 if wide else -20
    # A continuous opening into a lit room, with a semicircular arch
    # starting at 1.645 m. Course widths avoid stray polygons in the archway.
    h = .235
    spring = 7*h
    for j in range(low, 22):
        z = h*j
        r = .658
        extent = r if z < spring else sqrt(max(0., r*r-(z-spring)**2))
        if z+h < .001:
            extent = 0.
        if extent:
            walls.run((-width, front), (-extent, front), z, h, .46, .482)
            walls.run((extent, front), (width, front), z, h, .46, .482)
        else:
            walls.run((-width, front), (width, front), z, h, .46, .482)
        if wide:
            for sign in (-1, 1):
                at = width-.218
                walls.run((sign*at, front+.23), (sign*at, back), z, h, .437, .59)
                if j % 2 == 0:
                    block('Quoin', (sign*at, front, z+h/2), (.526, .535, .219), pale,
                          stage, .015)
    for s in (-1, 1):
        block('Reveal', (s*1.67, 1.229, 1.1), (1.96, .279, 3.86), grout, stage)
        if wide:
            block('Flank', (s*(width-.32), (back+front)/2, -4.06),
                  (.409, back-front-.25, 18.6), grout, stage)
            # Arrow windows high in the returns.
            bronze = surface('Light beyond', (1., .326, .054), glow=1.)
            rim = surface('Deep sill', (.009, .006, .004), .85)
            for y in (2.38, 4.012, 5.663):
                for z in (-4.1, 2.09):
                    block('Window niche', (s*(width+.021), y, z), (.114, .301, 1.4), rim, stage)
                    block('Lit slit', (s*(width+.086), y, z), (.045, .067, 1.18), bronze, stage)
                    for dz in (-.735, .735):
                        block('Cut stone', (s*(width+.036), y, z+dz), (.312, .48, .116),
                              pale, stage, .016)
    block('Tower body', (0, 1.37, h*low*.5), (5.202, .352, -h*low), grout, stage)
    block('Spandrel', (0, 1.37, 3.754), (5.202, .352, 2.73), grout, stage)
    block('Interior floor', (0, 1.97, -.086), (2.59, 2.92, .167), stone[0], stage)
    block('Vestibule', (0, 3.374, 1.78), (4.78, .33, 3.985), grout, stage)
    # Shade the intrados and the returns in the same light as the gallery.
    shadow = rock('Smoke-blackened stone', (.033, .028, .024), 1.3)
    for s in (-1, 1):
        block('Interior return', (s*1.72, 2.221, 1.64), (.31, 2.116, 3.52), grout, stage)
        block('Recess', (s*.704, 1.207, spring*.5), (.156, .279, spring), grout, stage)
        for j in range(7):
            block('Passage', (s*.678, 1.234, h*(j+.5)),
                  (.156, .254, h-.006), shadow, stage, .009)
            block('Door jamb', (s*.719, 1.023, h*j+h*.5), (.219, .252, h-.006),
                  pale if j % 2 else stone[0], stage, .014)
        block('Capital', (s*.72, .967, spring-.041), (.262, .193, .096), pale, stage, .009)
    arch(stage, (0, 1.18, spring), .61, .833, 13, [pale, stone[0], stone[3]], .384)
    arch(stage, (0, 1.234, spring), .592, .679, 13, [shadow], .274, .007)
    tunnel = [(.636*cos(t), y, spring+.636*sin(t)) for y in (1.024, 1.33)
              for t in np.linspace(0., pi, 49)]
    grid('Recess vault', tunnel, 49, shadow, stage)
    wall_torch = brazier(stage, (1.425, 2.124, 1.362), .81)
    # Upper story stepped out from the rest of the tower.
    for j in range(6):
        depth = j*.144
        block('Tower cornice', (0, 3.94, 5.216+.177*j),
              (2*width+depth+.06, 5.75+depth, .173), pale if j in (0, 5) else stone[2],
              stage, .024)
    if wide:
        for j in range(9):
            for s in (-1, 1):
                block('Corbel', (-2.496+.617*j, 1.035+s*.136, 4.919),
                      (.248, .332, .447), stone[j % 5], stage, .018)
                block('Corbel', (s*(width+.059), 1.34+.64*j, 4.906),
                      (.375, .278, .52), stone[j % 5], stage, .018)
        block('Lantern', (0, 3.94, 7.), (5.972, 6.45, 2.75), stone[2], stage)
    walls.build(stage, radius=.012 if wide else .015)
    if wide:
        block('Footing', (0., .028, .076), (1.71, .97, .131), stone[2], stage, .018)
    rail = link("Gallery", parent=stage)
    rail.scale = (1., 1., .806)
    parapet(rail, stone, wide)
    return stage, wall_torch


class Hand:
    """Fingers, wrist and the casting cue shared by clothed and bare arms."""
    def __init__(self, side, library, body, skin):
        self.side = side
        self.wrist = link('Wrist', parent=body)
        v, faces, _ = template(library, BASE_HAND)
        v = v.copy()
        if side > 0:
            v[:, 0] *= -1
            faces = [tuple(reversed(f)) for f in faces]
        # The neutral mesh extends up the forearm. End it inside the
        # bracelet so it stays covered when the wrist bends.
        v[:, 2] -= .79*np.maximum(0., v[:, 2]-.016)
        hand = subdiv(mesh('Casting hand', v, faces, skin, self.wrist), 2)
        self.hand = hand
        hand.shape_key_add(name='Rest')
        # Flex from knuckles through the fingertips. Keep the thumb apart.
        # Bend the centreline with constant arc length. A straight rotation
        # of successively longer segments pinches off the fingertips.
        t = np.maximum(0., -v[:, 2]-.097)
        t[np.abs(v[:, 0]) > .063] = 0.
        radius = .076
        angle = t/radius
        curved = v.copy()
        curved[:, 2] += t-(radius-v[:, 1])*np.sin(angle)
        curved[:, 1] += (radius-v[:, 1])*(1-np.cos(angle))
        # Fingers relax together, including a smaller movement at the thumb.
        curved[:, 0] *= 1.-.29*np.clip((-v[:, 2]-.063)*8., 0., 1.)
        self.curl = expression(hand, 'Gather', curved)
        # Bend the fingers toward the palm while the hands are tucked.
        t = np.maximum(-v[:, 2]-.074, 0.)
        r = .036
        grip = v.copy()
        grip[:, 0] *= 1.-.26*np.clip((-v[:, 2]-.023)*13., 0., 1.)
        grip[:, 1] += (r-v[:, 1])*(1-np.cos(t/r))
        grip[:, 2] += t-(r-v[:, 1])*np.sin(t/r)
        self.tuck = expression(hand, 'Resting fingers', grip)
        self.mark = link('Fingertips', pos=(0, .015, -.179), parent=self.wrist)


class Sleeve(Hand):
    """The bell drops over the folded hands or hangs open from the extended arm."""
    cap = 8
    divisions = 3
    density = 3

    def __init__(self, side, library, body, cloth, lining, braid, skin, *, studs=True):
        self.forearm = subdiv(grid('Undersleeve', [(0.,)*3]*32*13, 32, lining,
                                     body, closed=True), 1)
        super().__init__(side, library, body, skin)
        lathe('Vambrace', (0, -.0035, 0),
              [(.006, .022, .014), (.006, .035, .028), (.009, .037, .029),
               (.032, .039, .032), (.044, .041, .033), (.046, .023, .014)], lining, self.wrist)
        for z in (.004, .032):
            lathe('Cuff', (0, -.0035, z), [(0, .024, .015), (0, .037, .029),
                  (.003, .043, .035), (.012, .043, .035), (.015, .041, .034),
                  (.015, .027, .021)], braid, self.wrist)
        if studs:
            for j in range(28):
                a = tau*j/28
                ellipsoid('Stud', (.038*cos(a), -.0035+.031*sin(a), .025),
                          (.0025, .0025, .004), braid, self.wrist, n=8)
        self.tailor(body, cloth, lining, braid)

    def tailor(self, body, cloth, lining, braid):
        """Keep the fitted arm, articulation and casting mark independent of the cut."""
        self.rows, self.cols = 18*self.divisions+1, 72
        # One plain emerald facing along the opening of each bell.
        count = self.cap+self.rows
        self.outer = grid('Outer sleeve', [(0.,)*3]*(self.cols*count),
                          self.cols, cloth, body, closed=True)
        subdiv(self.outer, 1)
        # The braids use this first subdivision in stitch(). A further
        # projection to the limit surface would pull the cloth away
        # from the stitches inside a tight pleat.
        self.outer.modifiers['Finish'].use_limit_surface = False
        thicken(self.outer, .001)
        end = count-1
        facing = end-2
        if cloth is not None:
            mesh_data = self.outer.data
            tucked = surface('Indigo lining', (.017, .050, .209), .61, .06,
                             grain=86., depth=.0016, sheen=.196, glow=.061)
            for mat in (braid, tucked, braid):
                mesh_data.materials.append(mat)
            shell = self.outer.modifiers['Lining']
            shell.material_offset = 2
            shell.material_offset_rim = 1
            rows = np.arange(end) >= facing
            mesh_data.polygons.foreach_set('material_index', np.repeat(rows, self.cols).astype(np.int32))
        # Keep a narrow line of piping on each side of the green facing.
        self.bands = []
        n = self.cols*self.density
        inset = self.divisions*.028
        for row in (facing+inset, end-inset):
            trim = cord('Binding', [(0, 0, 0)]*(n+3), .00176, braid, body, res=2, sides=1)
            self.bands.append((row, trim))

    def underlayer(self, wrist, elbow, bend=.062, fit=1.):
        from drape import undersleeve
        points = undersleeve(np.asarray(wrist), np.asarray(elbow), self.wrist.rotation_euler[:],
                             bend, fit)
        self.forearm.data.vertices.foreach_set('co', np.asarray(points, np.float32).ravel())
        self.forearm.data.update()

    def pose(self, t, cast, arm=casting_arm):
        self.tuck.value = 0. if cast else 1.
        if cast:
            _, elbow, wrist, turn, curl = arm(self.side, t)
            self.wrist.location = wrist
            self.wrist.rotation_euler = turn
            self.curl.value = curl
            self.underlayer(Vector(wrist), Vector(elbow))
            centers, rings = hanging_sleeve(self.side, t, self.rows, self.cols, self.cap, arm)
        else:
            wrist, turn, elbow, centers, rings = folded_pattern(
                self.side, self.rows, self.cols, self.cap)
            self.wrist.location = wrist
            self.wrist.rotation_euler = turn
            self.curl.value = 0.
            self.underlayer(wrist, elbow, bend=.055, fit=.955)

        cloth = (centers+rings).astype(np.float32)
        self.outer.data.vertices.foreach_set('co', cloth.ravel())
        self.outer.data.update()
        self.stitch(cloth)

    def stitch(self, cloth):
        # Sample the same Catmull-Clark surface Blender renders. Each
        # subdivision inserts edge midpoints and rounds the control points.
        around = np.empty((len(cloth), self.cols*2, 3), np.float32)
        around[:, 1::2] = .5*(cloth+np.roll(cloth, -1, axis=1))
        around[:, ::2] = .75*cloth+.125*(np.roll(cloth, 1, axis=1)+np.roll(cloth, -1, axis=1))
        silk = np.empty((len(cloth)*2-1, self.cols*2, 3), np.float32)
        silk[0], silk[-1] = around[0], around[-1]
        silk[1::2] = .5*(around[:-1]+around[1:])
        silk[2:-1:2] = .75*around[1:-1]+.125*(around[2:]+around[:-2])
        normal = np.cross(np.roll(silk, -1, axis=1)-np.roll(silk, 1, axis=1), np.gradient(silk, axis=0))
        normal /= np.linalg.norm(normal, axis=2, keepdims=True)
        panel = silk+.00093*normal
        u = 2*np.arange(self.cols*self.density+3)/self.density
        i = u.astype(int)
        du = (u-i)[:, None]
        a, b = i%silk.shape[1], (i+1)%silk.shape[1]
        for row, trim in self.bands:
            j = int(2*row)
            dv = 2*row-j
            low = panel[j, a]*(1.-du)+panel[j, b]*du
            high = panel[j+1, a]*(1.-du)+panel[j+1, b]*du
            thread = np.ones((len(u), 4), np.float32)
            thread[:, :3] = low*(1.-dv)+high*dv
            trim.data.splines[0].points.foreach_set('co', thread.ravel())


def robe(body, contact=None):
    silk = surface('Blue velvet', (.003, .064, .295), .57, .115, sheen=.159,
                   grain=62., depth=.0023, bruise=.6)
    lining = surface('Folded silk', (.006, .319, .118), .54, .147,
                     grain=89., depth=.0016, sheen=.16, glow=.071)
    deep = surface('Indigo', (.005, .016, .15), .61, grain=82., depth=.0022, sheen=.17)
    green = surface('Emerald binding', (.006, .332, .123), .55, grain=115., depth=.001, glow=.075)
    brown = surface('Russet cord', (.331, .104, .026), .669, grain=68., depth=.00079)
    # A close dress below the cord and a coat with two free front edges.
    # Cut the facings out of the same sections as the main panel so the
    # turn of the velvet is continuous from shoulder to hem.
    height = np.linspace(.017, 1.60, 142)[:, None]
    linen = surface('Underdress', (.004, .037, .219), .68, grain=97, depth=.0013, sheen=.136)
    def cut(z, angle, ease):
        w, d, flute, _ = np.moveaxis(robe_section(z), -1, 0)
        drape = 1.+flute*np.cos(angle*18.+z*3.64)
        return np.stack(((w*drape+ease)*np.sin(angle), .038-(d*drape+ease)*np.cos(angle),
                         z+0.*angle), axis=-1)

    # The narrower linen layer shares the folds pressed into the hem.
    # Following a different grain here let its ridges break through the coat.
    skirt = cut(height, np.linspace(0., tau, 216, endpoint=False)[None, :], -.024)
    dress = grid('Underdress', skirt.reshape(-1, 3), skirt.shape[1], linen, body, closed=True)
    subdiv(dress, 1)

    w, _, _, gap = robe_section(height[:, 0]).T
    opening = np.arcsin(gap/w)[:, None]
    facing = (.052-.021*np.clip((height-1.477)/.116, .0, 1.))/w[:, None]
    edge = opening+facing
    around = np.linspace(0., 1., 197)[None, :]
    panel = cut(height, edge+(tau-2.*edge)*around, 0.)
    # The green facings are turned out of the coat itself. Share a seam
    # with the blue silk on both sides before subdivision and lining.
    u = np.linspace(0., 1., 16, endpoint=False)[None, :]
    turn = .006*np.cos(.5*pi*u)+.005*np.sin(pi*u)
    right, left = [cut(height, side*(opening+facing*u), turn) for side in (1, -1)]
    velvet = np.concatenate((right, panel, left[:, ::-1]), axis=1)
    coat = grid('Folds', velvet.reshape(-1, 3), velvet.shape[1], silk, body)
    coat.data.materials.append(deep)
    coat.data.materials.append(green)
    binding = [1]*2+[2]*10+[1]*4
    stripe = binding+[0]*(panel.shape[1]-1)+binding[::-1]
    coat.data.polygons.foreach_set('material_index', np.tile(np.int32(stripe), len(height)-1))
    thicken(subdiv(coat, 1), .004)
    # Both turns follow the waist of the gathered coat. The twist is
    # in the individual strands and continues around the far side.
    a = np.linspace(-pi, pi, 513)
    for sign in (-1, 1):
        z = 1.008+sign*.0097-.011*np.cos(a+.07)
        slack = .012+.009*np.exp(-((abs(a)-.268)/.252)**2)
        for layer in (0., pi):
            twist = 68.*a+layer
            yarn = cut(z+.0036*np.cos(twist), a, slack+.0036*np.sin(twist))
            cord('Cord', yarn, .0058, brown, body, res=1, sides=1)
    # A single piece of cloth falls in shallow folds across the back,
    # held at either shoulder. It stops behind the two open front edges.
    a = np.linspace(-1., 1., 103)[None, :]
    t = np.linspace(0., 1., 41)[:, None]
    z = 1.364+.122*t+(.131-.079*t)*a*a
    depth = (1.-a*a)*(.061+.009*np.cos(8.*pi*t)+.022*t)+.009
    mantle = cut(z, pi+a*(1.11-.072*t), depth)
    cowl = grid('Cowl', mantle.reshape(-1, 3), mantle.shape[1], deep, body)
    cowl.data.materials.append(silk)
    cowl.data.materials.append(green)
    stripes = ([0]*5+[1]*5)*3+[0]*5+[2]*5
    cowl.data.polygons.foreach_set('material_index', np.repeat(np.int32(stripes), a.size-1))
    thicken(subdiv(cowl, 1), .001)
    if contact is not None:
        contact.extend((dress, coat, cowl))
    return silk, lining, green


def tower_wizard(body, library):
    from silver import Yoke
    panels = []
    silk, lining, trim = robe(body, panels)
    face = Face(library, body, elder=True)
    sleeves = [Sleeve(side, library, body, silk, lining, trim, face.skin, studs=False)
               for side in (-1, 1)]
    face.fall.yoke = Yoke(panels+[s.outer for s in sleeves])
    return face, sleeves


def build(args):
    number = args.shot
    wide = number == 6
    sky((.034, .055, .098))
    _, sconce = tower(wide)
    merlin = link('Merlin')
    face, sleeves = tower_wizard(merlin, args.base)
    red = lamp('Magic', (0, -.031, .024), (1., .019, .003), 0., .144, parent=sleeves[0].mark)
    halo = lamp('Nimbus', (0, .503, 1.514), (1., .028, .008), 0., .29, parent=merlin)
    key = lamp('Moon', (-1.7, -1.434, 4.), (.55, .68, 1.), 173, 2., (0, 0, 1.43))
    lamp('Edge', (-.45, .61, 2.4), (.313, .633, 1.), 29, .81, (0, 0, 1.33))
    fire = lamp('Fire below', (2., -2.36, 1.262), (1., .546, .237), 52, 1.45, (0, 0, 1.06))
    fill = lamp('Bounce', (.91, -.326, 2.72), (.284, .463, 1.), 21, .94, (0, 0, 1.376))
    if not wide:
        # Let the moon graze the far cheek, leaving the near eye in shade.
        key.location = (-1.97, -1.33, 3.71)
        orient(key, (0, 0, 1.48))
        key.data.size = .87
        key.data.energy = 151
        fire.data.energy = 6.5
        fill.data.energy = 4.6
        lamp('Moon on the brow', (-.494, -.507, 2.022), (.747, .811, 1.), 1.899, .345,
             (.097, -.053, 1.68), angle=1.061)
        lamp('Silver', (.65, -.376, 2.043), (.568, .754, 1.), .372, .383,
             (.103, .03, 1.683), angle=1.21)
        lamp('Cheek', (.14, -.569, 1.593), (.636, .787, 1.), .216, .258,
             (.097, -.081, 1.626), angle=.865)
    if wide:
        lamp('Silver rim', (-6.2, 1.98, 9.8), (.394, .53, 1.), 1740, 5., (0, 0, .5))
        lamp('Sundown', (5.89, -9.6, 1.63), (1., .48, .219), 639, 7., (0, 0, 0))
        home = Vector((12.061, -8.167, -1.734))
        target = (0., .621, 1.257)
        cam = camera(home, target, 36.)
        mountains(cam, ((0., 1.), (.125, .904), (.248, 1.), (.409, .826), (1., .96)), scale=.87)
    else:
        home = Vector((4.492, -1.525, 1.432))
        target = (0, -.086, 1.384)
        cam = camera(home, target, 46.35, 4.8, (0, -.091, 1.69))
        mountains(cam, ((0., .79), (.194, .976), (.45, 1.1), (1., .89)), scale=.74)

    def pose(f):
        t = f/FPS
        active = number == 10
        cast = 1. if active else 0.
        merlin.rotation_euler, merlin.location = tower_pose(number, t)
        for sleeve in sleeves:
            sleeve.pose(t, cast)
        face.perform(number, f)
        power = conjure(f) if active else 0.
        red.data.energy = 7.3*power
        halo.data.energy = 36.1*power*ramp(f, 21, 43)
        sconce.data.energy = (5.8+2.7*flicker(t))*flicker(t)
        cam.location = home.lerp(Vector(target), (.071 if wide else .039)*ramp(t, 0., 5.3))
        orient(cam, target)
        return {'hand': sleeves[0].mark, 'brow': face.head, 'aura': halo}

    return pose
