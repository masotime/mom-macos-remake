"""One stone balcony seen from the valley, then beside Merlin's raised arm."""
from math import cos, sin, sqrt, pi, tau

import numpy as np
from mathutils import Vector

from craft import (link, block, lathe, surface, grid, mesh, subdiv, thicken, cord,
                   ellipsoid, lamp, camera, orient, sky)
from edit import FPS, ramp, flicker, conjure
from drape import casting_arm, hanging_sleeve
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
    """A tucked hand and close folds at rest, a hanging bell cuff in the cast."""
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
        thicken(self.outer, .001)
        end = count-1
        facing = end-5
        if cloth is not None:
            mesh_data = self.outer.data
            for mat in (braid, lining, lining):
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
        # Follow the local bracelet axes at one end and the elbow at the
        # other. Transport a frame along the curve so the fabric never
        # turns inside out when the arm bends.
        basis = self.wrist.rotation_euler.to_matrix()
        x, z = basis.col[0], basis.col[2]
        p = wrist+basis @ Vector((0, -.0035, .032))
        q = p+bend*z
        points = []
        for i in range(13):
            f = i/12
            at = (1-f)**2*p+2*f*(1-f)*q+f*f*elbow
            tangent = ((1-f)*(q-p)+f*(elbow-q)).normalized()
            u = z.rotation_difference(tangent) @ x
            v = tangent.cross(u)
            for j in range(32):
                a = tau*j/32
                flutes = 1+.033*cos(8*a+3*f)
                offset = (.035+.017*f)*cos(a)*u+(.028+.019*f)*sin(a)*v
                points.append((at+offset*(fit*flutes))[:])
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


def robe(body):
    silk = surface('Blue velvet', (.003, .064, .295), .57, .115, sheen=.159,
                   grain=62., depth=.0023, bruise=.6)
    lining = surface('Folded silk', (.006, .319, .118), .54, .147,
                     grain=89., depth=.0016, sheen=.16, glow=.071)
    deep = surface('Indigo', (.005, .016, .15), .61, grain=82., depth=.0022, sheen=.17)
    green = surface('Emerald binding', (.006, .332, .123), .55, grain=115., depth=.001, glow=.075)
    brown = surface('Russet cord', (.331, .104, .026), .669, grain=68., depth=.00079)
    profile = [(.017, .416, .321, .095), (.21, .36, .313, .088),
               (.54, .292, .258, .09), (.806, .209, .183, .07),
               (.96, .172, .149, .07), (1.031, .189, .164, .047),
               (1.147, .192, .178, .053), (1.365, .238, .184, .045),
               (1.47, .24, .145, .064), (1.545, .151, .131, .048),
               (1.602, .076, .089, .015)]
    coat = lathe('Folds', (0, .053, 0), profile, silk, body, n=128, flutes=18, twist=3.64)
    subdiv(coat)
    # Run the green edging past the waist and open it below the cord.
    for side in (-1, 1):
        path = [(side*.111, .041, 1.565), (side*.139, -.071, 1.516),
                (side*.113, -.123, 1.461), (side*.097, -.139, 1.409),
                (side*.063, -.134, 1.334), (side*.056, -.112, 1.014),
                (side*.061, -.146, .8),
                (side*.145, -.229, .22), (side*.183, -.271, .031)]
        # The facing and the return use a single strip over the shoulder.
        # The narrow green band stays on the outside of the fold even
        # where it curves away from the chest under the hair.
        center = np.array(path)
        along = np.gradient(center, axis=0)
        along /= np.linalg.norm(along, axis=1, keepdims=True)
        across = (1., 0., 0.)-along*along[:, :1]
        across /= np.linalg.norm(across, axis=1, keepdims=True)
        normal = np.cross(along, across)
        n = 36
        angle = np.arange(n)*tau/n
        radius = side*.041*across[:, None, :]*np.cos(angle)[None, :, None]
        radius += .024*normal[:, None, :]*np.sin(angle)[None, :, None]
        folds = center[:, None, :]+radius
        roll = grid('Lapel', folds.reshape(-1, 3), n, deep, body, closed=True, reverse=side<0)
        roll.data.materials.append(green)
        indices = np.tile((angle >= .46*pi) & (angle < .806*pi), len(center)-1)
        roll.data.polygons.foreach_set('material_index', indices.astype(np.int32))
        subdiv(roll)
    for j in (-1., 1.):
        path = [(.212*cos(t), .04+.193*sin(t), 1.008+.012*j+.021*sin(t+.07))
                for t in np.arange(101)*tau/100]
        cord('Cord', path, .0123, brown, body, res=2)
    # The rolled collar finishes the back of the robe at the shoulders.
    for i in range(5):
        lathe('Cowl', (0, .096, 1.416+.018*i),
              [(-.04, .187-.011*i, .171), (0, .227-.008*i, .199-.003*i),
               (.045, .213-.009*i, .18-.002*i), (.057, .16-.012*i, .104)],
              (deep, silk, deep, silk, green)[i], body, n=72).rotation_euler.x = -.15+i*.05
    return silk, lining, green


def build(args):
    number = args.shot
    wide = number == 6
    sky((.034, .055, .098))
    _, sconce = tower(wide)
    merlin = link('Merlin')
    silk, lining, trim = robe(merlin)
    face = Face(args.base, merlin, elder=True)
    sleeves = [Sleeve(side, args.base, merlin, silk, lining, trim, face.skin, studs=False)
               for side in (-1, 1)]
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
        face.perform(number, f)
        for sleeve in sleeves:
            sleeve.pose(t, cast)
        power = conjure(f) if active else 0.
        red.data.energy = 7.3*power
        halo.data.energy = 36.1*power*ramp(f, 21, 43)
        sconce.data.energy = (5.8+2.7*flicker(t))*flicker(t)
        cam.location = home.lerp(Vector(target), (.071 if wide else .039)*ramp(t, 0., 5.3))
        orient(cam, target)
        return {'hand': sleeves[0].mark, 'brow': face.head, 'aura': halo}

    return pose
