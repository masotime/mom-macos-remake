"""The fortress, from the title through the destruction and counterattack."""
from math import atan2, cos, sin, pi, sqrt
from random import Random

from mathutils import Vector

from balcony import tower
from collapse import simulate
from craft import (link, lamp, sky, surface, lathe, ellipsoid, block,
                   emitter, cord, camera, orient, radiance)
from stone import Bond, rock, stonework, arch, brazier
from valley import mountains, escarpment, terrain, rowan
from edit import FPS, ramp, flash, rumble, ward, flicker, THROWS, tracer, TURRET_HIT, WARD_HIT

# The same stonework and architectural sightlines are used for each angle.
CORNER = 20.45
PORT = 6.24
KEEP = (0., 7.88, 11.786)
TURRET = (-CORNER, .48, 7.89)
LANTERN = (0., 10., KEEP[2]+7.39)
BALCONY = (0., KEEP[1]-1.691, KEEP[2]+1.54)


class Fabric:
    """Shared materials for a single castle, including its lit window circuit."""
    def __init__(self):
        self.stone = stonework()
        self.trim = rock('Limestone trim', (.377, .323, .261), scale=.73)
        self.grout = rock('Dark pointing', (.061, .049, .041), scale=.47)
        self.wood = surface('Oak', (.223, .084, .014), .65, grain=1.8, depth=.018)
        self.slate = [surface('Blue slate', (.041*v, .065*v, .092*v), .58,
                              grain=2.1, depth=.033) for v in (1., .83, 1.12, .95)]
        self.metal = surface('Bronze', (.392, .168, .028), .349, .81, grain=7, depth=.003)
        self.iron = surface('Blackened iron', (.019, .017, .023), .529, .65)
        self.glass = emitter('Lamplight', (1., .284, .039), 3.7)
        self.beams = []


def pyramid(parent, material, base, radius, height, m):
    courses = round(height/.231)
    for n in range(courses):
        low = n/courses
        high = (n+1)/courses
        near = max(.05, radius*(1-low)**1.27)
        far = max(.017, radius*(1-high)**1.27)
        # Overlapping rows of slates, steeper toward the finial.
        profile = [(height*low, near+.046), (height*low+.055, near+.053),
                   (height*high+.021, far+.022)]
        roof = lathe('Slate', (0, 0, base), profile, material[(n**2+n//3) % 4], parent, n=4)
        roof.rotation_euler.z = pi/4
        roof.data.polygons.foreach_set('use_smooth', [False]*8)
    lathe('Finial', (0, 0, base+height-.23), [(0, .106), (.21, .099), (.28, .138),
          (.33, .049), (.998, .006)], m.metal, parent, n=12)
    ellipsoid('Ball', (0, 0, base+height+.147), (.116,)*3, m.metal, parent, 12)
    for side in range(4):
        a = pi*(side+.5)/2
        path = [(cos(a)*r, sin(a)*r, base+height*i/8)
                for i in range(9) for r in [radius*(1-i/8)**1.27+.072]]
        cord('Hip', path, .054, m.metal, parent, res=1, sides=1)


def windows(parent, z, radius, m, height=.735, four=False):
    block('Window gallery', (0., 0., z), (radius*2, radius*2, height+.165),
          m.grout, parent)
    for s in range(4 if four else 3):
        wall = link('Clerestory', parent=parent, rot=(0, 0, s*pi*.5 if s < 2 else -pi*.5*(s-1)))
        w = radius*.405
        for x in (-radius*.44, radius*.44):
            block('Lintel', (x, -radius, z), (w+.312, .212, height+.088), m.iron, wall, .021)
            block('Window', (x, -radius-.118, z), (w, .085, height*.688), m.glass, wall)
            block('Stone sill', (x, -radius-.113, z-height*.37), (w+.285, .249, .1),
                  m.trim, wall, .016)
            for sign in (-1, 1):
                block('Mullion', (x+sign*w*.186, -radius-.179, z), (.042, .1, height*.76),
                      m.iron, wall)
            block('Transom', (x, -radius-.153, z+height*.106), (w, .121, .042), m.iron, wall)
        for x in (0., radius-.236, -radius+.236):
            block('Pier', (x, -radius, z), (.481, .292, height+.138), m.stone[s], wall, .026)


def merlons(parent, z, radius, m):
    bond = Bond(m.stone, 631)
    n = round(radius*2/.951)
    for i in range(n):
        a = (2*i/n-1)*(radius-.313)
        for s in (-1, 1):
            b = (radius-.313)*s
            for x, y in ((a, b), (b, -a)):
                bond.add((x, y, z+.264), (.546, .546, .552))
                bond.add((x, y, z+.585), (.613, .613, .126))
    bond.build(parent, .032, 'Crenellations')


def wall(parent, x, end, m):
    h = .314
    top = 17*h
    bond = Bond(m.stone, int((x+36)*111))
    block('Core', ((x+end)/2, .56, .2), (end-x, 1.247, top*2.), m.grout, parent)
    for row in range(-12, 17):
        z = h*row
        bond.run((x, -.19), (end, -.19), z, h, .459, .802, gap=.021, vary=.027)
    bond.run((x, -.19), (end, -.19), top, .216, .651, .921)
    for i in range(int((end-x)/1.42)):
        mid = x+.51+i*1.42
        for j in range(2):
            bond.add((mid, -.214, top+.41+.357*j), (.764, .47, .34))
        bond.add((mid, -.211, top+1.), (.832, .539, .141))
    bond.build(parent, .02, 'Curtain')
    for u in (.27, .73):
        mid = x+(end-x)*u
        block('Buttress', (mid, -.56, 1.17), (.729, .49, 6.68), m.stone[3],
              parent, .019, (.068, 0., 0.))
        block('Coping', (mid, -.454, 4.572), (.823, .52, .163), m.trim, parent, .023)


def entrance(parent, m):
    iron = m.iron
    width, rise = 4.469, 2.421
    bond = Bond(m.stone, 222)
    for i in range(-7, 18):
        z = i*.352
        gap = sqrt(max(0, 2.582**2-max(0., z-rise)**2))
        if not gap:
            bond.run((-width, 0.), (width, 0.), z, .352, 1.03, .924)
        else:
            bond.run((-width, 0.), (-gap, 0.), z, .352, 1.03, .924)
            bond.run((gap, 0.), (width, 0.), z, .352, 1.03, .924)
    bond.build(parent, .029)
    block('Interior darkness', (0., .535, 1.943), (8.117, .575, 8.076), m.grout, parent)
    arch(parent, (0, -.26, rise), 2.389, 2.928, 21, [m.trim, m.stone[0]], 1.08, .028)
    for s in (-1, 1):
        for i in range(12):
            x = (.5+i)*.196
            z = rise+sqrt(2.412**2-x*x)
            block('Oak gate', (s*x, -.322, (z-2)/2), (.191, .29, z+2), m.wood, parent, .022)
        for j in range(8):
            block('Jamb', (s*2.665, -.379, rise-.223-.45*j), (.594, .819, .438),
                  m.trim if j == 0 else m.stone[j % 5], parent, .019)
        block('Meeting rail', (s*.128, -.471, 1.597), (.239, .27, 6.382), iron, parent)
        for h in (.44, 2.36, 3.75):
            for x in (.4, 1.157, 1.643):
                ellipsoid('Stud', (s*x, -.569, h), (.077, .083, .077), m.metal, parent, 8)
            block('Hinge', (s*(1.18 if h < 3 else .975), -.502, h),
                  (2.25 if h < 3 else 1.82, .132, .165), iron, parent, .012)
        m.beams.append(brazier(parent, (s*3.268, -.944, 2.631), 1.78))
    block('Parapet', (0., .051, 6.43), (8.923, 1.19, .238), m.trim, parent, .039)
    for x in range(-3, 4):
        block('Merlon', (x*1.14, -.159, 6.839), (.68, .641, .596), m.stone[3], parent, .04)


def pier(parent, x, y, radius, top, m):
    """A coursed stone tower up to the corbels."""
    root = link('Turret', pos=(x, y, 0), parent=parent)
    h = .354
    bond = Bond(m.stone, int(x*318))
    block('Keep', (0., 0., (top-4)*.5), (2*radius-.274, 2*radius-.274, top+4),
          m.grout, root)
    for i in range(-9, round(top/h)):
        z = i*h
        r = radius+.285*max(0, 1.-z/(top*.82))
        for s in (-1, 1):
            bond.run((-r, r*s), (r, r*s), z, h, .416, .742, .02)
            bond.run((r*s, -r+.175), (r*s, r-.175), z, h, .401, .798, .02)
    bond.build(root, .019, 'Flank')
    for i in range(5):
        x = (i-2)*radius*.429
        for s in (-1, 1):
            for a, b in ((x, radius*s), (radius*s, x)):
                block('Bracket', (a, b, top-.257), (.415, .43, .663), m.trim, root, .029)
    return root


def crown(root, height, radius, m, peak=0.):
    r = radius+.305
    for j in range(2):
        w = r*2+j*.31
        block('String course', (0., 0., height+.158*j), (w, w, .183), m.trim, root, .024)
    z = height+.742
    windows(root, z, r-.193, m, height=.782)
    block('Upper deck', (0, 0, z+.621), (r*2+.217, r*2+.217, .38), m.trim, root, .033)
    if peak:
        pyramid(root, m.slate, z+.762, (r+.29)*sqrt(2), peak, m)
    else:
        merlons(root, z+.85, r, m)


class Breach:
    """Free the capstones on impact, leaving the torn parapet in later shots."""
    def __init__(self, flanker, m, shot):
        self.intact = link('West gallery', parent=flanker)
        if shot == 9:
            crown(self.intact, 6.04, 2.06, m)
        self.broken = link('Broken crown', parent=flanker)
        rng = Random(55)
        top = Bond(m.stone, 136)
        for j in range(8):
            for i in range(8):
                x, y = (i-3.5)*.524, (j-3.5)*.524
                z = 6.+rng.uniform(-.06, .24)+max(0., -.54*x+.24*y-.51)
                top.add((x, y, z-.238), (.538, .553, .736), rng.uniform(-.52, .52))
        top.build(self.broken, .044, 'Jagged stone')
        self.fall = []
        radii = []
        cracks = Random(42)
        for j in range(208):
            size = .124+.643*rng.random()**2
            thin = rng.uniform(.37, .85)
            ob = block('Ejecta', (0, 0, 0), (size, size*rng.uniform(.35, 1.1), size*thin),
                       rng.choice(m.stone), self.broken, .026 if size > .15 else .009)
            for vertex in ob.data.vertices:
                vertex.co *= cracks.uniform(.71, 1.17)
            radii.append((max(v.co.length for v in ob.data.vertices), ob, size))
        # Pack the largest blocks first. Intersecting hulls at release
        # add a second, spurious impulse to the blast.
        packed = []
        for radius, ob, size in sorted(radii, reverse=True, key=lambda x: x[0]):
            for trial in range(1500):
                origin = Vector((cracks.uniform(-2.23, 2.23), cracks.uniform(-2.23, 2.23),
                                 cracks.uniform(6.43+radius, 8.91)))
                if (origin.z >= 6.4+radius+max(0., -.54*origin.x+.24*origin.y-.5) and
                        all((origin-p).length_squared > (radius+r)**2 for p, r in packed)):
                    break
            else:
                raise RuntimeError('Could not place gallery fragment')
            packed.append((origin, radius))
            angle = atan2(origin.y, origin.x)
            speed = rng.uniform(1.91, 7.91)*(1.16-.72*size)
            velocity = Vector((cos(angle), sin(angle), rng.uniform(.15, 1.04)))*speed
            velocity.x -= 2.01
            velocity.y -= 1.352
            velocity.z += rng.uniform(.92, 3.52)
            spin = Vector([rng.uniform(-7.26, 7.68) for _ in range(3)])
            self.fall.append((ob, origin, velocity, spin))

    def bake(self, shot):
        self.samples = simulate(shot, self.broken, self.intact, self.fall)

    def move(self, frame):
        hit = frame in self.samples
        for root, hide in ((self.intact, hit), (self.broken, not hit)):
            for ob in root.children_recursive:
                ob.hide_render = hide
        if hit:
            for (ob, *_), matrix in zip(self.fall, self.samples[frame]):
                ob.matrix_basis = matrix


def battlement(shot, m):
    world = link('Fortress')
    damage = None
    entrance(world, m)
    wall(world, -CORNER+.56, -PORT, m)
    wall(world, PORT, CORNER-.56, m)
    for side in (-1, 1):
        flanker = pier(world, side*CORNER, .48, 2.06, 6.04, m)
        if side > 0 or shot == 3:
            crown(flanker, 6.04, 2.06, m)
        else:
            damage = Breach(flanker, m, shot)
        flank = pier(world, side*PORT, -.234, 1.874, 7.789, m)
        crown(flank, 7.789, 1.874, m, 3.17)
        # Receding curtain walls and a second rank of low towers.
        wing = link('Court', pos=(side*CORNER, 0., 0.), parent=world, rot=(0., 0., pi*.5))
        wall(wing, 0., 18., m)
        crown(pier(wing, 18., 0., 1.987, 6.734, m), 6.734, 1.987, m)
    tallest, sconce = tower(True)
    tallest.parent = world
    tallest.location = KEEP
    m.beams.append(sconce)
    lantern = link('Lantern', pos=(0., 3.94, 0.), parent=tallest)
    windows(lantern, 7.292, 3.213, m, 1.225, True)
    block('Crown', (0., 0., 8.194), (6.825, 6.825, .351), m.trim, lantern, .039)
    pyramid(lantern, m.slate, 8.236, 5.134, 4.84, m)
    return damage


def build(args):
    shot = args.shot
    front = shot == 13
    long = shot == 3
    sky((.035, .048, .066))
    m = Fabric()
    damage = battlement(shot, m)
    escarpment(142. if long else 90., 188. if long else 128.)
    if damage:
        damage.bake(shot)
    lamp('Storm light', (-22., -28., 42.), (.45, .61, 1.), 14878, 24., (0., 0., 9.))
    lamp('Edge', (31., 8., 37.), (1., .518, .25), 19563, 17., (0, 2., 13.))
    lamp('Earth light', (5., -29., -1.), (.719, .373, .201), 1002., 27., (0., 0., 7.))
    lamp('West flank', (-42., 17., 9.5), (.857, .389, .167), 6243., 12., (-14., 3., 7.))
    spark = lamp('Fork', (-20.3, -1.7, 10.35), (.621, .746, 1.), 0., 2.8)
    burnt = lamp('Smoulder', (-21.7, -1.981, 6.854), (1., .143, .017), 0., 1.854)
    shield = lamp('Barrier', (-5.67, 1.82, 17.03), (1., .311, .027), 0., 3.54)
    alt = lamp('Barrier edge', (5.387, 3.8, 18.672), (1., .236, .044), 0., 2.766)
    missiles = [lamp('Fireball', BALCONY, (1., .193, .021), 0., .414)
                for _ in THROWS] if front else []
    if long:
        home = Vector((-62.99, -127.98, -5.84))
        target = (-4.17, 6., -11.42)
        cam = camera(home, target, 36.52)
        trees = []
        for x, y, height, gold in ((-60.971, -35., 19.4, False), (-4.35, -63.518, 14., True)):
            foot = (x, y, terrain(x, y))
            trees.append(rowan(foot, height, gold, 130 if gold else 9))
            lamp('Leaves', (x-7., y-17., foot[2]+height*1.64),
                 (1., .71, .391) if gold else (.464, .586, .861), 2951., 10., foot)
    elif front:
        home = Vector((2.23, -59.55, -2.28))
        target = (-.83, 6., 7.28)
        cam = camera(home, target, 29.07)
    else:
        home = Vector((-35.36, -67.67, -10.6))
        target = (-4.38, 6., 7.1)
        cam = camera(home, target, 41.36)
    mountains(cam, ((0., .665), (.22, .748), (.544, .601), (.795, .784), (1., .572)),
              depth=298., seed=263, scale=.697)

    def pose(f):
        t = f/FPS
        for n, flame in enumerate(m.beams):
            flame.data.energy = (192. if n < 2 else 14.)*flicker(t+n*.179)
        radiance(m.glass, 1.08+.48*flicker(t))
        dolly = .039*ramp(f, 0., 144.) if not long else .035*ramp(f, 1, 149)
        cam.location = home.lerp(Vector(target), dolly)
        if long:
            for i, tree in enumerate(trees):
                tree.rotation_euler.y = .012*sin(1.86*t+i)+.006*sin(3.3*t)
        if damage:
            damage.move(f)
        if shot == 9:
            hit = f-TURRET_HIT
            spark.data.energy = flash(hit)*19952.+rumble(f)*1652.
            burnt.data.energy = ramp(hit, -1, 6)*(1.-ramp(hit, 12, 84))*2596.*flicker(t)
            # Short, damped movement of the camera immediately after impact.
            shake = ramp(hit, -1, 1)*(1.-ramp(hit, 2, 24))
            cam.location.z += .221*shake*cos((hit-2)*1.48)
            cam.location.x += .138*shake*sin((hit-1)*1.28)
        if shot == 11:
            pulse = ward(f)*flicker(t)
            shield.data.energy = 4183*pulse+14520.*flash(f-WARD_HIT)
            alt.data.energy = pulse*3139.
        orient(cam, target)
        for source, path in zip(missiles, THROWS):
            p = tracer(f, path)
            if p:
                x, y, r = p
                d = min(64., .68/r)
                width = d*36/cam.data.lens
                view = Vector(((x-.5)*width, (.5-y)*width*9/16, -d))
                pos = cam.location+cam.rotation_euler.to_matrix()@view
                source.location = Vector(BALCONY).lerp(pos, ramp(f-path[0][0], 0, 18))
                source.data.energy = (1294.+4433.*ramp(r, .011, .035))*flicker(t)
            else:
                source.data.energy = 0.
        if shot == 9:
            cam.rotation_euler.rotate_axis("Z", .0095*shake*sin((hit-2)*1.45))
        return {'turret': TURRET, 'spire': LANTERN, 'gallery': BALCONY,
                'portal': (0., -.6, 0.)}

    return pose
