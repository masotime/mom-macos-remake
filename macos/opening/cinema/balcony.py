"""One stone balcony seen from the valley, then beside Merlin's raised arm."""
from math import cos, sin, sqrt, pi, tau

import numpy as np
from mathutils import Vector

from craft import (link, block, lathe, surface, grid, mesh, subdiv, thicken, cord,
                   ellipsoid, lamp, camera, orient, sky)
from edit import FPS, ramp, flicker, conjure
from drape import casting_arm, hanging_sleeve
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


class Sleeve:
    """A lifted forearm and a hanging, flared cuff with its own delayed sway."""
    cap = 8
    divisions = 3
    density = 3

    def __init__(self, side, library, body, cloth, lining, braid, skin):
        self.side = side
        self.forearm = subdiv(grid('Undersleeve', [(0.,)*3]*32*13, 32, lining,
                                     body, closed=True), 1)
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
        self.mark = link('Fingertips', pos=(0, .015, -.179), parent=self.wrist)
        lathe('Vambrace', (0, -.0035, 0),
              [(.006, .022, .014), (.006, .035, .028), (.009, .037, .029),
               (.032, .039, .032), (.044, .041, .033), (.046, .023, .014)], lining, self.wrist)
        for z in (.004, .032):
            lathe('Cuff', (0, -.0035, z), [(0, .024, .015), (0, .037, .029),
                  (.003, .043, .035), (.012, .043, .035), (.015, .041, .034),
                  (.015, .027, .021)], braid, self.wrist)
        for j in range(28):
            a = tau*j/28
            ellipsoid('Stud', (.038*cos(a), -.0035+.031*sin(a), .025),
                      (.0025, .0025, .004), braid, self.wrist, n=8)
        self.rows, self.cols = 18*self.divisions+1, 72
        # One tailored shell. The purple bands are woven into the outer
        # panel, with the lining and narrow golden lip on the same mesh.
        count = self.cap+self.rows
        self.outer = grid('Outer sleeve', [(0.,)*3]*(self.cols*count),
                          self.cols, cloth, body, closed=True)
        subdiv(self.outer, 1)
        thicken(self.outer, .001)
        if cloth is not None:
            mesh_data = self.outer.data
            edge = surface('Woven gold', (.58, .271, .061), .54, .55, grain=120, depth=.00032)
            for mat in (lining, lining, edge):
                mesh_data.materials.append(mat)
            shell = self.outer.modifiers['Lining']
            # Both the blue and the embroidered panels have purple backs.
            shell.material_offset = 1
            shell.material_offset_rim = 3
            stations = (np.arange(count-1)-self.cap)//self.divisions
            rows = (stations == 1) | (stations == 16)
            mesh_data.polygons.foreach_set('material_index', np.repeat(rows, self.cols).astype(np.int32))
        # Keep the goldwork in sleeve coordinates. All four threads follow
        # the folds and the delayed motion of the fabric.
        self.bands = []
        for row in (1, 16):
            for braid_index in range(4):
                n = self.cols*self.density
                a = np.arange(n+3)*tau/n
                if braid_index < 2:
                    s = np.full_like(a, .028 if braid_index == 0 else .972)
                    w = .00176
                else:
                    s = .5+(.317 if braid_index == 2 else -.317)*np.cos(15*a)
                    w = .00113
                trim = cord('Brocade', [(0, 0, 0)]*len(a), w, braid, body, res=2, sides=1)
                self.bands.append((row*self.divisions+self.cap, s, trim, braid_index < 2))
        self.pose(0., 0.)

    def underlayer(self, wrist, elbow, bend=.062):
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
                points.append((at+offset*flutes)[:])
        self.forearm.data.vertices.foreach_set('co', np.asarray(points, np.float32).ravel())
        self.forearm.data.update()

    def folded(self):
        # Rest one hand on the opposite forearm, with the other hand
        # tucked into the far cuff. Both poses use the casting arm lengths
        # (342 mm and 306 mm), with clearance for the bracelets.
        side = self.side
        shoulder = Vector((side*.184, .035, 1.454))
        if side < 0:
            elbow = Vector((-.26887, -.18317, 1.20468))
            wrist = Vector((-.016, -.334, 1.288))
        else:
            elbow = Vector((.26222, -.10802, 1.15335))
            wrist = Vector((.02, -.295, 1.155))
        self.wrist.location = wrist
        self.wrist.rotation_euler = (-1.64, .95, -1.22) if side > 0 else (-1.19, -.34, 1.47)
        self.curl.value = .62
        # Round the elbow in the plane of the bend. A constant radius and
        # a transported frame keep the cloth from folding inside itself on
        # the inside of the joint.
        upper = (elbow-shoulder).normalized()
        cuff = wrist+self.wrist.rotation_euler.to_matrix() @ Vector((0, -.0035, .054))
        cuff += .043*(elbow-wrist).normalized()
        lower = (cuff-elbow).normalized()
        axis = upper.cross(lower).normalized()
        normal = axis.cross(upper)
        angle = upper.angle(lower)
        radius = .108
        length = radius*sin(angle)/(1.+cos(angle))
        before, after = elbow-length*upper, elbow+length*lower
        center = before+radius*normal
        first = (shoulder-before).length
        last = first+angle*radius
        extent = last+(cuff-after).length
        # Tuck the fitted forearm inside the gathered elbow.
        self.underlayer(wrist, after-.041*lower, bend=.055)
        rings, centers = [], []
        for i in range(self.rows):
            f = i/(self.rows-1)
            distance = f*extent
            a = max(0., min(angle, (distance-first)/radius))
            tangent = upper*cos(a)+normal*sin(a)
            u, v = axis, tangent.cross(axis)
            p = center+v*radius+tangent*(min(0., distance-first)+max(0., distance-last))
            # A rounded shoulder cut from the sleeve itself follows the
            # raised arm. Ease the folds down as they reach the shoulder.
            if i == 0:
                for k in range(self.cap):
                    arc = (k-self.cap)*1.56/self.cap
                    centers.append((p+.1*sin(arc)*tangent)[:])
                    rings.append([(.108*cos(arc)*(cos(a)*u+sin(a)*v))[:]
                                  for a in (tau*j/self.cols for j in range(self.cols))])
            centers.append(p[:])
            r = .108-.034*f+.007*sin(f*pi)+.006*f**5
            ring = []
            for j in range(self.cols):
                a = j*tau/self.cols
                folds = 1.+ramp(f, 0., .23)*(.072*cos(8*a+f*2.5)+.036*sin(6*a+f*5)
                                               +.039*sin(13*a+f))
                # Ease the inner bend and let spare cloth fall below.
                depth = r*(.84 if sin(a) < 0 else 1.04)
                delta = r*folds*cos(a)*u+depth*folds*sin(a)*v
                delta.z -= .015*f**2.4
                # Gather the near panel in front of the belt and flare
                # the far opening over the tucked hand.
                fall = ramp(f, .41, 1.)*max(0., -delta.z/r)**1.35
                if side > 0:
                    layer = ramp(f, .35, .83)*ramp(-delta.z/r, -.16, .93)
                    delta.y -= .057*layer
                    delta.z -= .17*fall*f**2
                else:
                    room = ramp(f, .54, .89)*ramp(-delta.z/r, -.28, .8)
                    delta.y *= 1.+.436*room
                    delta.x *= 1.+.436*room
                    delta.z -= .143*fall*f**2
                ring.append(delta[:])
            rings.append(ring)
        centers = np.asarray(centers, np.float32)[:, None, :]
        rings = np.asarray(rings, np.float32)
        return centers, rings

    def pose(self, t, cast):
        if cast:
            _, elbow, wrist, turn, curl = casting_arm(self.side, t)
            self.wrist.location = wrist
            self.wrist.rotation_euler = turn
            self.curl.value = curl
            self.underlayer(Vector(wrist), Vector(elbow))
            centers, rings = hanging_sleeve(self.side, t, self.rows, self.cols, self.cap)
        else:
            centers, rings = self.folded()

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
        # The wider piping sits a little higher than the fine brocade.
        piping, brocade = silk+.00093*normal, silk+.00038*normal
        for row, s, trim, border in self.bands:
            panel = piping if border else brocade
            v = 2*(row+s*self.divisions)
            u = 2*np.arange(len(s))/self.density
            j, i = v.astype(int), u.astype(int)
            dv, du = (v-j)[:, None], (u-i)[:, None]
            a, b = i%silk.shape[1], (i+1)%silk.shape[1]
            low = panel[j, a]*(1.-du)+panel[j, b]*du
            high = panel[j+1, a]*(1.-du)+panel[j+1, b]*du
            thread = np.ones((len(s), 4), np.float32)
            thread[:, :3] = low*(1.-dv)+high*dv
            trim.data.splines[0].points.foreach_set('co', thread.ravel())


def robe(body):
    silk = surface('Peacock velvet', (.009, .053, .156), .57, .115, sheen=.159,
                   grain=62., depth=.0023, bruise=.6)
    lining = surface('Amethyst lining', (.094, .029, .216), .54, .147,
                     grain=89., depth=.0016, sheen=.16)
    deep = surface('Indigo', (.006, .023, .092), .61, grain=82., depth=.0022, sheen=.17)
    sea = surface('Azurite', (.011, .168, .173), .51, .19, grain=81., depth=.002)
    gold = surface('Ancient filigree', (.873, .474, .095), .314, .869, grain=67., depth=.00079)
    profile = [(.017, .416, .321, .095), (.21, .36, .313, .088),
               (.54, .292, .258, .09), (.806, .209, .183, .07),
               (.96, .172, .149, .07), (1.031, .189, .164, .047),
               (1.147, .192, .178, .053), (1.365, .238, .184, .045),
               (1.47, .24, .145, .064), (1.545, .151, .131, .048),
               (1.602, .076, .089, .015)]
    coat = lathe('Folds', (0, .053, 0), profile, silk, body, n=128, flutes=18, twist=3.64)
    subdiv(coat)
    for j, side in enumerate((-1, 1)):
        cord('Stole', [(side*.111, .041, 1.565), (side*.145, -.039, 1.516),
             (side*.107, -.118, 1.401), (side*.043, -.148, 1.28),
             (side*.037, -.109, 1.014), (side*.061, -.155, .8),
             (side*.145, -.239, .22), (side*.183, -.281, .031)],
             .042, lining if j else deep, body)
        cord('Trim', [(side*.124, .04, 1.583), (side*.173, -.09, 1.536),
             (side*.134, -.149, 1.409), (side*.046, -.198, 1.271),
             (side*.045, -.163, 1.014), (side*.059, -.212, .785),
             (side*.146, -.29, .21), (side*.18, -.33, .031)],
             .006, gold, body)
        for i in (-1, 1):
            cord('Goldwork', [(side*(.124+i*.016), .04, 1.583),
                 (side*(.173+i*.012), -.082, 1.53),
                 (side*(.134+i*.017), -.151, 1.409),
                 (side*(.046+i*.013), -.193, 1.271),
                 (side*(.045+i*.013), -.16, 1.014)], .0019, gold, body)
    for z, dz, r, mat in ((1.011, .077, .221, deep), (1.006, .012, .223, gold),
                          (1.078, .016, .224, gold), (1.033, .018, .224, sea)):
        lathe('Girdle', (0, .04, z), [(0, r, .215), (dz, r, .211)], mat, body)
    # Folded travelling hood. A long cape in the wind from the valley.
    for i in range(5):
        lathe('Cowl', (0, .096, 1.416+.018*i),
              [(-.04, .187-.011*i, .171), (0, .227-.008*i, .199-.003*i),
               (.045, .213-.009*i, .18-.002*i), (.057, .16-.012*i, .104)],
              (deep, silk, deep, sea, silk)[i], body, n=72).rotation_euler.x = -.15+i*.05
    ellipsoid('Clasp', (.027, -.178, 1.375), (.045, .015, .044), gold, body)
    ellipsoid('Cabochon', (.027, -.192, 1.375), (.024, .014, .024), sea, body)
    vs, lift = [], []
    for i in range(28):
        f = i/27
        for j in range(41):
            a = j/40*2-1
            x = a*(.208+.217*f)
            z = 1.522-1.31*f+.084*sin(a*pi)*f*f
            y = .161+.352*f+.271*f*f+.052*sin(18*a+.64*f)+.13*(1-a*a)
            vs.append((x, y, z))
            lift.append((x+.11*f*f, y+.31*f**1.8, z+.19*f*f+.069*sin(12*a)*f))
    cape = grid('Windblown mantle', vs, 41, deep, body)
    cape.shape_key_add(name='Rest')
    wind = expression(cape, 'Gust', lift)
    thicken(subdiv(cape, 1), .005)
    return silk, lining, gold, wind


def diadem(head, gold):
    base = surface('Old silver', (.397, .436, .484), .279, .88, grain=58, depth=.00043)
    sapphire = surface('Sapphire', (.006, .055, .218), .115, .55, glow=.62)
    pts = []
    for j in range(101):
        a = tau*j/100
        pts.append((.084*sin(a), .051-.084*cos(a), .042+.008*sin(3*a)**2))
    cord('Coronet', pts, .0054, base, head, res=2)
    for sign in (-1, 1):
        cord('Wire', [(x, y, z+.005*sign) for x, y, z in pts],
             .00146, gold, head, res=2)
    for i in (-2, -1, 0, 1, 2):
        a = i*.39
        x, y = .083*sin(a), .051-.084*cos(a)
        z = .042+.008*sin(3*a)**2
        r = .011 if i == 0 else .0056
        ellipsoid('Setting', (x, y, z), (r, r*.87, r*1.2), gold, head, n=18)
        ellipsoid('Sapphire', (x, y-.005, z), (r*.8, r*.73, r), sapphire, head, n=18)


def build(args):
    number = args.shot
    wide = number == 6
    sky((.034, .055, .098))
    _, sconce = tower(wide)
    merlin = link('Merlin')
    silk, lining, trim, gust = robe(merlin)
    face = Face(args.base, merlin, elder=True)
    diadem(face.head, trim)
    sleeves = [Sleeve(side, args.base, merlin, silk, lining, trim, face.skin)
               for side in (-1, 1)]
    red = lamp('Magic', (0, -.031, .024), (1., .019, .003), 0., .144, parent=sleeves[0].mark)
    halo = lamp('Nimbus', (0, .503, 1.514), (1., .028, .008), 0., .29, parent=merlin)
    lamp('Moon', (-1.7, -1.434, 4.), (.55, .68, 1.), 173, 2., (0, 0, 1.43))
    lamp('Edge', (-.45, .61, 2.4), (.313, .633, 1.), 29, .81, (0, 0, 1.33))
    lamp('Fire below', (2., -2.36, 1.262), (1., .546, .237), 52, 1.45, (0, 0, 1.06))
    lamp('Bounce', (.91, -.326, 2.72), (.284, .463, 1.), 21, .94, (0, 0, 1.376))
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
        # One measured pace per heel strike. Reach the threshold before speaking.
        stroll = (.81*ramp(t, -.12, 3.16)+.19*ramp(t, .07, 1.21)) if wide else 1.
        walk = 1-ramp(t, 1.96, 3.16) if wide else 0.
        cast = 1. if active else 0.
        # A shallow stone step just inside the parapet in the low-angle view.
        step = .123*ramp(t, 1.65, 1.93) if wide else 0.
        merlin.location = (.016*sin(6.9*t)*walk+.091*stroll, 1.733*(1-stroll)-.026*stroll,
                           walk*.012*(1+sin(t*13.8))+step)
        # He walks with arms folded. Sway the torso slightly with each pace.
        merlin.rotation_euler.x = walk*(.041+.018*cos(6.9*t))
        merlin.rotation_euler.y = walk*.028*sin(6.9*t)
        merlin.rotation_euler.z = .184+.068*walk*sin(6.9*t)+.116*cast
        face.perform(number, f)
        gust.value = (.44+.256*sin(t*3.7)+.13*sin(t*6.07))*stroll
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
