"""The challenge, staff discharge and final reaction (shots 5, 8, 12)."""
from math import cos, sin, pi, tau
from scipy.interpolate import BSpline
import numpy as np

from craft import (link, surface, ellipsoid, camera, lamp, sky, lathe, cord, grid,
                   thicken, subdiv, orient, relief, variation, bsdf)
from edit import FPS, bell, ramp, staff, flicker
from faces import Face, head_transform


def alloy():
    return (surface('Chased electrum', (.71, .344, .081), .36, .87, grain=50, depth=.00105),
            surface('Old gold', (.317, .119, .024), .41, .83, grain=52, depth=.00128),
            surface('Oxide', (.027, .017, .019), .43, .75, grain=56, depth=.0004))


def bind_cowl(root):
    """Skin the crown, mantle and all stitched borders in the same coordinates.

    The steel collar holds the bottom. Above it, gravity leaves a little slack
    at each temple. Most of the weight rides on the skull. A delayed second
    support lets the loose pleats settle when he recoils, even on a random seek.
    """
    bindings = []
    for ob in root.children:
        is_mesh = ob.type == 'MESH'
        points = ob.data.vertices if is_mesh else ob.data.splines[0].points
        base = np.empty((len(points), 3 if is_mesh else 4), np.float32)
        points.foreach_get('co', base.ravel())
        rest = base[:, :3].copy()
        # Skin weights are continuous across the gold cord and the fabric.
        z = np.clip((rest[:, 2:3]+.137)/.213, 0., 1.)
        back = np.clip((rest[:, 1:2]-.058)/.175, 0., 1.)
        weight = z*z*(3-2*z)*(1.-.86*back*back)
        slack = .12+.61*(1.-z)
        bindings.append((ob, points, base, rest, weight, slack))

    def move(shot, t):
        head, delta = head_transform(shot, t)
        earlier, lag = head_transform(shot, t-.107)
        a, b = np.array(head.to_matrix()), np.array(earlier.to_matrix())
        for ob, points, base, rest, weight, slack in bindings:
            crown = rest@a.T + delta[:]
            folds = rest@b.T + lag[:]
            base[:, :3] = rest+weight*(crown-rest+slack*(folds-crown))
            points.foreach_set('co', base.ravel())
            if ob.type == 'MESH':
                ob.data.update()
    return move


def hood(body, gold, brass, fabric):
    root = link('Draped cowl', parent=body)
    # The mantle is open under the shoulder plates. Start with its front
    # edge. The skull supports the upper curve, and the free fabric gathers
    # where it reaches the stand collar. Each successive rib runs further
    # back from the face, with the crown drooping toward the nape.
    hem = [(-.093, -.023, -.193), (-.12, -.052, -.16), (-.118, -.083, -.123),
           (-.102, -.077, -.096), (-.113, -.091, -.066), (-.101, -.08, -.026),
           (-.087, -.06, .023), (-.083, -.055, .058), (-.062, -.064, .093),
           (-.038, -.071, .12), (-.006, -.079, .134),
           (.021, -.079, .125), (.052, -.072, .104), (.078, -.058, .066),
           (.084, -.056, .032), (.095, -.063, -.014), (.105, -.082, -.05),
           (.099, -.10, -.087), (.109, -.087, -.126), (.112, -.049, -.161),
           (.097, -.024, -.193)]
    cols, rows = 161, 65
    u = np.linspace(-1., 1., cols)[None, :]
    t = np.linspace(0., 1., rows)[:, None]

    def ease(q):
        f = np.clip(q, 0., 1.)
        return f*f*(3.-2.*f)

    knots = np.r_[0, 0, 0, np.linspace(0, 1, len(hem)-2), 1, 1, 1]
    x, y, z = BSpline(knots, np.array(hem), 3)(.5*u[0]+.5).T
    fall = ease((.068-z)/.196)
    side = np.tanh(6.*u)
    taper = 1.-.81*ease((t-.575)/.425)
    gather = ease(t/.15)*(1.-ease((t-.44)/.52))
    # Slightly offset the fold at the crown from the parting, then
    # separate into asymmetric, nearly vertical pleats below the temples.
    pinch = .009*np.exp(-((u+.051-.119*t)/.079)**2)-.006*np.exp(-((u-.05-.161*t)/.073)**2)
    # Let the silk settle onto the hair over the crown, leaving
    # a few millimetres for the flyaways above the main hair mass.
    support = ease(t/.26)*(1.-ease((t-.435)/.23))
    hood_top = .018*ease(t/.36)-.124*ease((t-.496)/.519)+gather*pinch
    hood_top -= (.014+.0275*support)*np.exp(-(u/.259)**2)
    crown = z+hood_top*(1.-fall)-fall*.027*ease(t/.37)
    room = .017*ease(t/.16)+.024*fall*gather
    pleat = (.016*np.sin(23*t+1.6*fall+.73*side)+.008*np.sin(39*t-4*fall+.45*side))
    give = .032*np.exp(-((t-.143-.047*fall+.022*side)/.057)**2)
    give -= .017*np.exp(-((t-.236-.067*fall)/.066)**2)
    fold = (give+.68*pleat)*gather*(.23+.77*fall)
    # Fold the sides back into the collar at the lower edge.
    tuck = ease((-z-.094)/.096)
    width = (x+side*(room+fold-.024*tuck*(1.-t)))*taper
    # The first gathered ridge bends over the two shoulder plates.
    fluting = np.exp(-((t-.14)/.11)**2)*fall
    back = (1.-t)*(y-.017*tuck)+t*.26+fluting*.006*np.sin(17.*u+4.*t+.32)
    crown = crown+fluting*.003*np.cos(15.*u-3.*t)
    panel = np.stack((width, back, crown), axis=-1)
    cloth = grid('Split mantle', panel.reshape(-1, 3).tolist(), cols, fabric, root)
    thicken(cloth, .0015)

    # The braid runs on the same surface as the silk. Sample position and
    # normal together so stitches remain seated on the shoulders as well.
    normal = np.cross(np.gradient(panel, axis=1), np.gradient(panel, axis=0))
    normal /= np.linalg.norm(normal, axis=2, keepdims=True)
    cord('Rolled edge', panel[0], .0049, fabric, root, res=3)
    for j, name, mat, r in ((1, 'Gold piping', gold, .00143),
                            (7, 'Braiding', brass, .00091), (8, 'Braiding', gold, .00122)):
        cord(name, panel[j]+normal[j]*r*.51, r, mat, root, res=3)
    thread = surface("Thread", (.61, .291, .069), .57, .31)
    ix = np.linspace(2, cols-3, 793)
    points = panel+normal*.00046
    for strand in (-1, 1):
        iy = 4.+2.45*strand*np.sin(np.arange(len(ix))*tau/24)
        a, b = ix.astype(int), iy.astype(int)
        p, q = (ix-a)[:, None], (iy-b)[:, None]
        low = points[b, a]*(1.-p)+points[b, a+1]*p
        high = points[b+1, a]*(1.-p)+points[b+1, a+1]*p
        cord('Twined laurel', low*(1.-q)+high*q, .00068, thread, root, res=2, sides=1)
    return bind_cowl(root)


def regalia(body, gold, brass, black, fabric):
    silk = surface('Embossed surcoat', (.004, .014, .018), .56, .27, grain=135, depth=.00089,
                   sheen=.07)
    jade = surface('Peacock glass', (.001, .095, .106), .18, .59, glow=.28)
    lathe('Torso', (0, .054, 0),
          [(-.86, .169, .16), (-.34, .229, .181), (-.222, .234, .144),
           (-.194, .164, .128), (-.163, .091, .083), (-.155, .07, .072)], silk, body)
    # High black facing behind the open collar. Keep the back of the
    # mantle continuous where the shorter fork of the beard reveals it.
    facing = lathe('Collar lining', (0., .051, 0.),
                   [(-.225, .105, .102), (-.17, .093, .093), (-.141, .079, .078),
                    (-.118, .069, .066), (-.108, .065, .061)], silk, body, n=96)
    # The centre of the facing dips under the point of the beard.
    for v in facing.data.vertices:
        v.co.z -= .031*max(0., -v.co.y/.078)**4
    subdiv(facing, 1)
    # Padded silk under the armour. A split collar leaves the jaw free.
    for j in (-1, 1):
        ellipsoid('Upper sleeve', (.206*j, .064, -.389), (.106, .153, .209),
                  fabric, body, rot=(.13, -.28*j, -.09*j))
        ellipsoid('Under sleeve', (.214*j, .055, -.29), (.086, .132, .104), silk, body)
        # Gold-thread returns flank the dark opening above the three rolls.
        trim = np.array([(j*.08, .014, -.102), (j*.073, -.018, -.111),
                         (j*.062, -.043, -.123), (j*.048, -.057, -.131),
                         (j*.029, -.065, -.146), (j*.019, -.073, -.171),
                         (j*.017, -.082, -.19)])
        cord('Welt', trim+[0., .0064, -.003], .0077, silk, body)
        for row in range(2):
            cord('Gorget edging', trim-[0., .0007, .006*row],
                 .0014 if not row else .00069, brass, body)
        for row in range(3):
            dz = -.013*row
            cord('Stand collar', [(j*.086, .026, -.105+dz), (j*.087, -.064, -.14+dz),
                 (j*.053, -.108, -.173+dz), (j*.012, -.125, -.179+dz),
                 (0, -.125, -.184+dz)], .013, silk, body)
            cord('Collar piping', [(j*.089, -.003, -.103+dz), (j*.082, -.081, -.138+dz),
                 (j*.039, -.126, -.178+dz), (0, -.138, -.183+dz)], .0013, brass, body)
        # Long hanging folds gather under each pauldron.
        vs = []
        for k in range(24):
            f = k/23
            for i in range(57):
                u = i/56
                y = .125-.225*sin(u*pi*.94)-.135*f
                y += (.012+.019*f)*sin(9*u*pi+2.2*f+.7*j)
                x = (.091+.178*u+f*(.027+.176*u)+.018*sin(u*15+1.4*f))
                vs.append((j*x, y, -.206-.099*u-.59*f+.014*sin(u*3+f)))
        cape = grid('Falling folds', vs, 57, fabric, body, reverse=j > 0)
        subdiv(cape, 1)
        thicken(cape, .003)
        cord('Mantle border', vs[0::57], .003, gold, body)
        # Cast half shells flaring out from the collar.
        arm = link('Pauldron', pos=(j*.185, .012, -.195), parent=body,
                   rot=(0, .225*j, .05*j))
        shape = [(-.027, .12, .135), (-.022, .133, .15), (-.012, .134, .149),
                 (-.007, .131, .148), (.012, .12, .138), (.034, .092, .111),
                 (.046, .059, .078), (.053, .024, .044), (.056, .001, .001)]
        lathe('Scalloped plate', (0, 0, 0), shape, brass, arm, n=96)
        for z, a, b, r, m in [(-.023, .133, .15, .0038, gold),
                              (-.014, .134, .149, .0019, black),
                              (-.004, .131, .148, .0025, gold),
                              (.025, .106, .125, .0022, gold)]:
            cord('Beaded edge', [(a*cos(t*pi/32), b*sin(t*pi/32), z) for t in range(66)],
                 r, m, arm)
        for i in range(33):
            a = i*tau/33
            ellipsoid('Rivet', (.134*cos(a), .15*sin(a), -.013), (.0031,)*3, gold, arm, n=10)
            cord('Fluted shoulder', [(r*cos(a+.5*z), v*sin(a+.5*z), z, .2+(.05-z)*11)
                 for z, r, v in shape[3:-1]], .0016, gold, arm)
        # Chained links of office.
        for i in range(27):
            f = i/26
            x = (.022+.163*f)*j
            y = -.153-.007*f+.006*sin(f*pi)
            z = -.301+.084*f**1.7
            cord('Collar chain', [(x+.0052*cos(a*.52), y+.0017*sin(a*.52)*(-1)**i,
                  z+.004*sin(a*.52)+.003*f*cos(a*.52)) for a in range(14)], .00123,
                 gold if i % 2 else brass, body, res=2, sides=1)
        seam = [(j*.151, -.031, -.162), (j*.088, -.076, -.157),
                (j*.074, -.127, -.17), (j*.041, -.137, -.259), (0, -.171, -.32)]
        cord('Cowl trim', seam, .006, brass, body)
        cord('Narrow braid', [(x, y-.005, z) for x, y, z in seam], .0022, gold, body)
    badge = link('Sigil', pos=(0, -.154, -.292), parent=body)
    for m, size, y in ((brass, .048, 0.), (gold, .041, -.004), (black, .037, -.007),
                       (jade, .026, -.009)):
        ellipsoid('Gorget', (0, y, 0), (size, .011, size*1.2), m, badge)
    for i in range(12):
        a = i*tau/12
        ellipsoid('Claw', (.032*cos(a), -.017, .038*sin(a)), (.0038,)*3, gold, badge, n=12)


def guard(pos, parent, turn=0., scale=1.):
    soldier = link("House guard", pos=pos, parent=parent, rot=(0, 0, turn))
    soldier.scale = (scale,)*3
    steel = surface('Cold steel', (.068, .098, .136), .41, .88, grain=18, depth=.0007)
    dark = surface('Blackened plate', (.017, .022, .029), .32, .74, grain=26, depth=.0007)
    trim = surface('Tarnish', (.39, .22, .065), .34, .86, grain=45, depth=.0006)
    red = surface('Crimson', (.184, .007, .002), .67, grain=67, depth=.0023, sheen=.092)
    lathe('Breastplate', (0, 0, 0), [(-.95, .206, .174), (-.46, .214, .17),
          (-.27, .243, .18), (-.165, .188, .137), (-.127, .099, .095)], steel, soldier)
    lathe('Pointed helm', (0, 0, 0), [(-.103, .118, .12), (-.02, .106, .113),
          (.016, .107, .116), (.046, .099, .10), (.12, .067, .073),
          (.192, .01, .013), (.21, .001, .001)], steel, soldier)
    for h in (-.095, .005, .022):
        lathe('Band', (0, 0, h), [(0, .112, .119), (.009, .112, .119)], trim, soldier)
    lathe('Visor', (0, -.003, 0), [(-.14, .105, .135), (-.1, .118, .133),
          (-.019, .114, .127), (.002, .116, .126)], dark, soldier)
    slot = surface('Dark slit', (.0013, .00085, .001), .96)
    for j in (-1, 1):
        ellipsoid('Slit', (j*.052, -.112, -.014), (.047, .009, .0075), slot, soldier,
                  n=12, rot=(0, -.11*j, .39*j))
        for k in range(5):
            theta = (k+1)*.163
            ellipsoid('Vent', (j*.114*sin(theta), -.137*cos(theta), -.079), (.003, .005, .031),
                      slot, soldier, n=10)
        ellipsoid('Armour', (j*.208, 0, -.225), (.113, .159, .097), dark, soldier, n=22)
        ellipsoid('Mantle', (j*.226, .046, -.555), (.142, .157, .398), red, soldier,
                  n=18, rot=(0, -.21*j, 0))
    cord('Nasal ridge', [(0, -.144, -.14), (0, -.145, -.045), (0, -.125, .038),
         (0, -.089, .111), (0, 0, .207)], .007, trim, soldier)
    for i in range(6):
        ob = lathe('Scarf', (0, .003, -.216+i*.019),
                   [(-.012, .142, .151), (0, .17-i*.004, .161),
                    (.024, .15-i*.004, .155)], red, soldier)
        ob.rotation_euler[1] = .13*sin(i+turn)-.052*i
    return soldier


def focus_staff(parent, gold, brass, black):
    wood = surface('Rosewood', (.125, .03, .012), .34, .12, grain=24, depth=.0008)
    leather = surface('Gauntlet', (.072, .033, .011), .56, grain=184, depth=.0005)
    gem = surface('Lodestone', (.016, .152, .127), .135, .57)
    root = link('Rod', parent=parent)
    lathe('Spindle', (0, 0, 0), [(-1.78, .015), (-.12, .014), (.0, .012)], wood, root)
    for i in range(9):
        z = -.076+.007*i
        lathe('Sceptre bands', (0, 0, z), [(0, .015), (.0033, .0165),
              (.0044, .015)], brass if i % 2 else gold, root)
    lathe('Socket', (0, 0, 0), [(-.04, .013), (-.02, .024), (-.008, .018),
          (.0, .031), (.013, .02)], gold, root, flutes=8)
    crown = link('Finial', pos=(0, 0, .064), parent=root)
    # The winding openwork keeps the circular silhouette of the original.
    for i in range(3):
        path = []
        for j in range(101):
            a = j*tau/100
            r = .049+.006*sin(3*a+i*tau/3)
            path.append((r*cos(a), .014*sin(3*a+i*tau/3), r*1.19*sin(a)))
        cord('Cage', path, .004, (gold, brass, gold)[i], crown, res=2)
    ellipsoid("Heart", (0, 0, 0), (.025, .023, .0365), gem, crown)
    for i in range(8):
        a = tau*i/8
        path = []
        for j in range(12):
            u = j/11
            d = a-.64*u
            r = .021+.04*u
            path.append((cos(d)*r, -.024+.02*u, sin(d)*r*1.2, .24+sin(u*pi)))
        cord('Claw', path, .0043, gold, crown)
        ellipsoid('Knot', (.047*cos(a), -.014, .056*sin(a)), (.0065,)*3, gold, crown, n=16)
    sphere = surface('Spell seed', (.004, .089, .132), .14, .52)
    bsdf(sphere, 'Emission Color', (1., .74, .3, 1.))
    center = ellipsoid('Seal', (0, -.022, 0), (.011, .005, .018), sphere, crown)
    flare = lamp('Sceptre light', (0, -.048, .03), (1., .67, .26), 0., .067,
                 parent=crown)
    # Articulated plate glove enclosing the shaft.
    grip = link('Glove', parent=root, pos=(0, 0, -.374))
    ellipsoid('Palm', (0, .027, 0), (.048, .032, .061), leather, grip)
    for j in range(4):
        z = .037-j*.023
        reach = .04-j*.002
        cord('Curled finger', [(reach, .024, z), (reach, -.014, z+.004),
             (.024, -.028, z+.002), (-.025, -.03, z),
             (-.034, -.009, z-.004), (-.021, .009, z-.005)], .0127, leather, grip)
        ellipsoid('Finger plate', (.004, -.035, z), (.028, .009, .009), brass, grip, n=18)
        ellipsoid('Knuckle', (.029, -.029, z+.003), (.011, .011, .010), gold, grip, n=16)
    cord('Thumb', [(-.04, .026, -.02), (-.054, -.012, 0), (-.038, -.031, .039),
         (-.015, -.038, .048)], .016, leather, grip)
    return root, center, sphere, flare


def build(args):
    number = args.shot
    close = number == 12
    sky((.022, .032, .054))
    gold, brass, black = alloy()
    velvet = surface('Storm silk', (.0026, .039, .064), .63, .075, grain=61,
                     depth=.00213, sheen=.11, bruise=.72)
    fleck = variation(velvet, 735, 3, distortion=.18)
    rough = variation(velvet, 182, 4, distortion=.28)
    relief(velvet, fleck, .00175, .82, relief(velvet, rough, .0033, .71))
    bsdf(velvet, 'Specular IOR Level', .19)
    stage = link('Breath')
    face = Face(args.base, stage, close=close, hostile=not close)
    cowl = hood(stage, gold, brass, velvet)
    regalia(stage, gold, brass, black, velvet)
    if close:
        ember = lamp('Reflected ward', (.163, -.592, .114), (1., .208, .019),
                     0., .087, (0, 0, 0))
    else:
        guards = [guard((j*.69, .614, -.23), None, -.125*j) for j in (-1, 1)]
        rod, tip, charge, glow = focus_staff(None, gold, brass, black)
        hand = link('Staff sleeve', pos=(0, .056, -.365), parent=rod)
        ellipsoid('Forearm', (.044, .091, -.021), (.088, .178, .073), velvet, hand,
                  rot=(.18, -.15, -.46))
        for i in range(3):
            torc = lathe('Vambrace', (.025+i*.008, .027+i*.024, -.017),
                         [(-.014, .070+i*.006), (.0, .077+i*.006), (.01, .07+i*.005)],
                         brass if i != 1 else gold, hand)
            torc.rotation_euler = (1.44, -.29, -.36)
    aim = (0, 0, .012 if close else -.077)
    home = (0, -1.185, -.048) if close else (0, -1.87, -.331)
    cam = camera(home, aim, 66 if close else 56.5, 8.5 if close else 3.7, (0, -.013, 0))
    # A warm bounce from the valley cuts through the shadow of the hood.
    key = lamp('Valley fire', (-.341, -.608, .175), (1, .69, .48),
               6.2, .235, (0, 0, -.008))
    moon = lamp('Blue moon', (.23, -.36, .128), (.22, .45, 1.), 1.36, .25, (0, 0, 0))
    lamp('Silver lining', (-.34, .32, .389), (.313, .7, 1.), 12.7, .23, (0, 0, 0))
    lamp('Low sun', (.67, .28, .203), (1., .322, .105), 10.8, .24, (0, 0, -.1))
    lamp('Sky dome', (0, .47, .75), (.41, .65, 1.), 8, .75, (0, .3, -.16))
    fill = lamp('Eye sparkle', (.037, -.687, .034), (1, .91, .71), .31, .07, (0, 0, 0))
    storm = lamp('Illumination', (-.51, -.9, .431), (.377, .58, 1.), 0., .34, (0, 0, -.1))
    if not close:
        # Rake the cheekbones from above. The cowl and orbital ridges cut
        # into the light, leaving just a sliver of green below the brow.
        key.location = (-.297, -.583, .315)
        key.data.size = .149
        orient(key, (0., 0., -.025))
        moon.data.energy = .67
        fill.data.energy = .202
    def pose(frame):
        t = frame/FPS
        face.perform(number, frame)
        cowl(number, t)
        stage.location.z = .00075*bell(t, 2.25 if number == 8 else 1.18, .46)
        marks = {}
        if close:
            # He pulls back, takes a breath and recoils from the second flare.
            shock = bell(t, .64, .35)
            recoil = ramp(t, 1.43, 1.89)
            brace = bell(t, 1.36, .196)
            panic = .78*shock+recoil
            cam.location.y = home[1]+.022*t
            key.data.energy = 4.5+panic*(1.67+1.26*flicker(t))
            key.location.z = .312+.035*panic
            orient(key, (0., 0., -.008))
            key.data.color = (1., .62-.185*panic, .37-.211*panic)
            ember.location.x = .182-.126*sin(3.3*t)
            ember.data.energy = (1.46*shock+4.2*recoil)*flicker(t)
            storm.data.energy = 3.*bell(t, .03, .27)+.96*brace
            return marks
        attack = number == 8
        pose = ramp(t, 2.6, 4.18) if attack else 0
        sparks = staff(frame) if attack else 0.
        for i, person in enumerate(guards):
            person.location.z = -.229+.0048*sin(t*2.4+i*2)
            person.rotation_euler.z = (1-2*i)*(.16+.044*sin(t*1.3+i))
        rod.location = (-.413+.071*pose, -.116-.045*pose,
                        .004+.013*pose)
        rod.rotation_euler = (.063+.016*pose, -.057-.048*pose,
                              .26*pose)
        bsdf(charge, 'Emission Strength', 42*sparks**2)
        glow.data.energy = 2.6*sparks
        storm.data.energy = 8.3*sparks**2
        key.data.energy = 4.16+.59*flicker(t)
        cam.location.y = home[1]+(.027 if attack else .023)*t
        orient(cam, aim)
        marks['staff'] = tip
        return marks
    return pose
