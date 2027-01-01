"""Raven's winter hide, bison horns, and ochre leggings."""
from math import pi, tau
from random import Random

from mathutils import Euler, Matrix
from mathutils.bvhtree import BVHTree
import numpy as np
from scipy.ndimage import gaussian_filter1d

from anatomy import smooth
from brocade import Loom, fabric_mesh, fit
from drape import unit
from filigree import clearance, shoulders, skin_at
from craft import (bsdf, cord, ellipsoid, grid, link, mesh, mix, paint, rgb_ramp,
                   shader_node, subdiv, surface, variation)
from faces import vertices_to_scalars
from plumage import vane
from regalia import Bands, Fleece, Panel, Sash, path, spring, tube
from tresses import lustre


def horn(parent, side):
    """Continuous ridged sheath, curving outwards and upwards to a worn tip."""
    root = surface('Horn', (.031, .012, .008), .412, grain=136, depth=.00029)
    p = path([(side*x, y, z) for x, y, z in ((.054, .036, .086), (.087, .025, .088),
             (.112, .021, .098), (.128, .023, .116), (.134, .03, .134), (.135, .041, .148))], 55)
    t = np.linspace(0., 1., len(p))
    r = .024*(1.12-t**1.41)*(1.+.008*np.cos(104.*t))
    r[-1] = .00016
    horn = subdiv(grid('Bison horn', tube(p, r, 32).reshape(-1, 3), 32, root, parent, closed=True), 1)
    vertices_to_scalars(horn, 'polish', np.repeat(t, 32))
    worn = shader_node(root, 'Attribute', attribute_name='polish').outputs['Fac']
    bsdf(root, 'Base Color', rgb_ramp(root, worn, [(0., (.078, .032, .013)), (.58, (.014, .006, .004)),
                                                  (.89, (.067, .033, .015)), (1., (.279, .155, .056))]))


class Pelt:
    """A continuous hood from temple to nape, cut into tabs below the jaw."""

    def __init__(self, head, take):
        self.take = take
        self.scale = head.scale[0]
        self.tails = []
        self.quills = []
        rng = Random(478)
        self.response = spring(take, [[-p.neck.x-p.spine.x+.012*p.gust,
                                      -.34*p.neck.z-.011*p.gust] for p in take.poses])
        hide = surface('White hide', (.748, .688, .618), .91, sheen=.31, grain=144, depth=.0012)
        silver = lustre('Silver', (.972, .945, .892))
        k = np.linspace(.006, 1., 31)[:, None]
        a = -np.arange(88)[None, :]*tau/88
        back = .5+.5*np.sin(a)
        theta = k*(1.987+.655*back)
        folds = 1.+.021*np.cos(11*a+4*k)+.025*np.cos(17*a+2*k)+.017*np.cos(23*a-3*k)
        x = .094*np.cos(a)*np.sin(theta)*folds
        y = .067+.103*np.sin(a)*np.sin(theta)*folds
        z = .065+.061*np.cos(theta)*folds-.032*back**2*k**2
        cap = np.stack([x, y, z], axis=2)
        subdiv(grid('Bison hide', cap.reshape(-1, 3), 88, hide, head, closed=True), 1)
        Fleece(head, silver, cap, 7680, .018, .00034, 53)

        # The folded return at each temple rolls inside the hide and
        # disappears behind the cheekbone. Keep the ears covered even
        # when he looks over a shoulder. The hood has a single back.
        self.anchor = anchor = link('Pelt fall', pos=(0., 0., .049), parent=head)
        self.folds = [anchor]
        u = np.linspace(-1., 1., 113)[None, :]
        v = np.linspace(0., 1., 36)[:, None]
        hx, hy = path([(0., .174), (.034, .169), (.066, .148), (.087, .119),
                       (.098, .078), (.097, .038), (.091, .005), (.082, -.009),
                       (.069, -.012), (.061, .001)], 57).T
        rear = 1.-smooth((abs(u)-.25)/.53)
        ripple = np.cos(53.*u+2.*v)+.67*np.sin(83.*u-4.*v)
        x = np.r_[-hx[:0:-1], hx]*(.914+.13*np.sin(2.591*v)+.015*ripple)
        y = np.r_[hy[:0:-1], hy]+.024*(1.-v)**2*(1.-rear)-.012*v**2+.0019*ripple
        z = .066-.163*v-.053*rear*v**2+(.0024+.0023*v**4)*ripple
        self.form = np.stack([x, y, z], axis=-1)
        self.flex = (smooth((v-.377)/.623)*(.59+.27*rear))[:, :, None]
        points = self.form-anchor.location
        self.net = fabric_mesh('Winter pelt', points, hide, anchor, thickness=.006,
                               closed=False)
        self.fleece = Fleece(anchor, silver, points, 10440, .0177, .000343, 46, closed=False)
        for side in (-1., 1.):
            horn(head, side)
            for i, (root, toe) in enumerate((
                    ((.072, -.007, -.065), (.074, -.098, 1.419)),
                    ((.083, .002, -.070), (.119, -.096, 1.445)),
                    ((.086, .026, -.065), (.18, -.086, 1.427)))):
                start = np.array(root)*[side, 1., 1.]
                end = np.array(toe)*[side, 1., 1.]
                # Store in the fitting hinge's frame for the uncovered study.
                tiny = tube(path([start, start+[0., 0., -.14]], 23), .013, 20)
                ob = subdiv(grid('Split hide', tiny.reshape(-1, 3), 20,
                                 hide, anchor, closed=True), 1)
                pile = Fleece(anchor, silver, tiny, 791, .012, .000307, 407+i)
                self.tails.append((start, end, ob, pile, i, side))
            for j in range(2):
                quill = link('Eagle feather', pos=(side*.076, .116, -.013), parent=head)
                eagle(quill, rng, .19-.016*j, .027, False)
                self.quills.append((quill, np.array(quill.location), side, j))

    def shoulders(self, figure):
        self.figure = figure
        v = figure.neutral
        torso = (v[:, 2] > 1.27)&(abs(v[:, 0]) < .28)
        self.faces = [f for f in figure.faces if torso[f[0]]]

    def pose(self, n):
        pitch, yaw = self.response[n]
        R, eye, spin, origin = self.take.poses[n].matrices()
        # Slip the feather sockets a little inside the pelt as he turns.
        # The inner pair lies behind the deltoid. Tip them farther back
        # as the shoulders come up in the high reach.
        for quill, socket, side, j in self.quills:
            root = socket*self.scale@R.T+eye
            root += .44*(np.array([side*.086, .034, 1.641])-root)
            quill.location = (root-eye)@R/self.scale
            lift = .43 if j else .816+.079*self.take.ritual
            turns = (pi+lift+.044*np.tanh(1.54*pitch), -side*(.541+.291*j),
                     side*.233+yaw*.082)
            quill.rotation_euler = (Matrix(R.T)@Euler(turns).to_matrix()).to_euler()
        # Interpolate from the skull to the breastbone. Counter-rotate
        # the bottom of the hood as the head turns, keeping the upper
        # part tight and the same hide between temple and jaw.
        rest = self.form*self.scale
        fall = rest@R.T+eye
        base = rest+[0., -.096, 1.667]
        lower = fall+self.flex*(base-fall)
        net = (lower-eye)@R/self.scale-self.anchor.location
        fit(self.net, net)
        self.fleece.fit(net)
        skin = (self.figure.frames[n]-origin)@spin
        tree = BVHTree.FromPolygons(skin, self.faces)
        # The three ends have staggered lengths. Start inside the hem
        # and fan out onto the collarbone with just a little delayed sway.
        v = np.linspace(0., 1., 23)
        for start, end, ob, pile, i, side in self.tails:
            top = start*self.scale@R.T+eye
            top += .43*(start*self.scale+[0., -.096, 1.667]-top)
            toe = end+np.array([-.027*yaw, .014*min(0., pitch), .0019*np.sin(pitch)])
            mid = .5*(toe+top)+np.array([-.009*i*side, -.0035, -.012])
            line = path([top, mid, toe], len(v))
            radius = .0123*(.994+.096*np.sin(v*13.+i))*(1.-.97*v**11)*smooth((v+.009)/.197)
            # A lateral measurement alone would leave the tips in the
            # air over the concavity below each collarbone. Fit along
            # the front of the moving shoulder, from the chest out.
            h = []
            for x, y, z in line:
                hit = tree.ray_cast((x, -.195, z), (0., 1., 0.), .2)[0]
                h.append(y if hit is None else min(-.018, hit.y))
            bed = np.array(h)-.0039-.0104-.00086*v**8
            fit_y = line[:, 1]+smooth(v*1.29)*(bed-line[:, 1])
            # Tension bridges the hollow at the collar. Gravity should
            # never bend the middle behind the line from jaw to chest.
            fit_y = np.minimum(fit_y, np.minimum(bed+.002, top[1]+v*(bed[-1]-top[1])+.010))
            line[:, 1] += smooth(v*4.)*(gaussian_filter1d(fit_y, 2.42)-line[:, 1])
            # Bring the tapered tufts into contact along the surface
            # normal without copying every small hollow in the skin.
            touch = np.zeros_like(line)
            for k in range(14, len(line)):
                at, normal, _, _ = tree.find_nearest(line[k])
                normal = np.array(normal)
                gap = np.dot(line[k]-at, normal)
                touch[k] = (.004+radius[k]*.884-gap)*normal
            line += smooth((v-.599)/.311)[:, None]*gaussian_filter1d(touch, 1.65, axis=0)
            p = (line-eye)@R/self.scale-self.anchor.location
            form = tube(p, radius, 20, .836)
            fit(ob, form)
            pile.fit(form)


def leggings(figure):
    hide = surface('Ochre buckskin', (.562, .239, .024), .72, grain=161, depth=.00085)
    x, y, z = figure.source.T
    # A narrow green seam on the outside of each leg.
    seam = np.interp(z, [.09, .28, .46, .72, .941], [.045, .048, .006, -.024, -.031])
    edge = np.interp(z, [.09, .28, .46, .72, .941], [.18, .167, .13, .102, .11])
    d = np.where(abs(x) > edge, np.abs(y-seam), .2)
    vertices_to_scalars(figure.skin, 'seam', d)
    line = shader_node(hide, 'Attribute', attribute_name='seam').outputs['Fac']
    color = rgb_ramp(hide, line, [(.014, (.012, .169, .042)), (.018, (.008, .107, .031)),
                                 (.02, (.303, .083, .007)), (.022, (.624, .296, .033))])
    vertices_to_scalars(figure.skin, 'height', z)
    height = shader_node(hide, 'Attribute', attribute_name='height').outputs['Fac']
    hem = rgb_ramp(hide, height, [(.103, (.46, .26, .098)), (.109, (.39, .21, .062)), (.111, (1., .88, .75)),
                                (.114, (.53, .332, .164)), (.116, (1.,)*3)])
    dye = mix(hide, color, variation(hide, 66., 4), .58, 'MULTIPLY')
    bsdf(hide, 'Base Color', mix(hide, dye, hem, 1., 'MULTIPLY'))
    f = [(.091 < z[list(face)].mean() < .922 and abs(x[list(face)].mean()) < .27)
         for face in figure.faces]
    figure.skin.data.materials.append(hide)
    figure.skin.data.polygons.foreach_set('material_index', np.asarray(f, np.int32))


class Necklet:
    """Six courses of beadwork above an independent shell on a leather thong."""

    columns, rows = 126, 6

    def __init__(self, body, figure, gold):
        self.figure = figure
        self.faces = shoulders(figure)
        green = surface('Seed beads', (.051, .157, .009), .39, .167)
        hide = surface('Rawhide', (.329, .107, .038), .65, grain=423, depth=.00025)
        white = surface('Shell', (.86, .657, .443), .382, .116, grain=126, depth=.00036)
        self.disk = link('Pale disk', parent=body)
        self.disk.rotation_mode = 'QUATERNION'
        ellipsoid('Cockle', (0., 0., 0.), (.018, .004, .0186), white, self.disk, n=36)
        cord('Loop', [(0., -.003+.004*np.sin(a), .0178+.006*np.cos(a))
                     for a in np.linspace(0., tau, 24)], .00141, gold, self.disk)
        # Walk the band up either side of the trapezius to the nape.
        # The lower necklace rises in a V from the bail, following its
        # own path. Each is projected onto the moving scan separately.
        a = np.arange(self.columns)*tau/self.columns
        cs, sn = np.cos(a), np.sin(a)
        d = .5*(1.-cs)
        self.aim = unit(np.stack([sn, -cs, .161+.692*sn**2+.75*d], axis=1))
        v = np.array([-.011, 0., .011])[:, None]
        self.pattern = np.stack([(.079-.27*v)*sn,
                    -.012-(.061-.12*v)*cs,
                    1.512+.064*d+.018*sn**2+v], axis=-1)
        self.cord = np.stack([.094*sn, -.009-.076*cs,
                    1.462+.044*np.sqrt(d)+.037*d+.031*sn**2], axis=-1)
        self.poses = [self.fitting(n) for n in range(figure.take.count)]
        net, line, _, _ = self.poses[0]
        self.tape = fabric_mesh('Bead ground', net, green, body, thickness=.001)
        self.string = fabric_mesh('Leather lace', self.lace(line), hide, body,
                                  thickness=0., smooth=1)
        # Rounded rectangular beads strung along the local warp. A diagonal
        # gold motif steps one bead to the side in each successive row.
        u = np.arange(12)*tau/12
        v = np.array([-.96, -.71, .0, .71, .96])[:, None]
        r = np.array([.39, .79, 1., .79, .39])[:, None]
        self.sample = np.stack([r*np.cos(u), r*np.sin(u), v+0.*u], axis=-1)
        self.strand = (np.arange(self.rows)[:, None, None]+.5)/self.rows
        a = np.arange(self.rows*self.columns*5*12).reshape(self.rows, self.columns, 5, 12)
        b = np.roll(a, -1, axis=3)
        faces = np.stack((a[:, :, :-1], b[:, :, :-1], b[:, :, 1:], a[:, :, 1:]), axis=-1)
        self.beads = mesh('Seed beads', self.woven(net), faces.reshape(-1, 4).tolist(), green, body)
        self.beads.data.materials.append(gold)
        pattern = (np.arange(self.columns)[None, :]-np.arange(self.rows)[:, None]+3)%18 < 2
        pattern[[0, -1]] = True
        self.beads.data.polygons.foreach_set('material_index', np.repeat(pattern, 48).astype(np.int32))
        self.pose(0)

    def fitting(self, n):
        tree = skin_at(self.figure, self.faces, n)
        band = []
        for row in self.pattern:
            depth = gaussian_filter1d(clearance(tree, row, self.aim), 1.79, mode='wrap')
            band.append(row+self.aim*(depth[:, None]+.00286))
        r = gaussian_filter1d(clearance(tree, self.cord, self.aim), 1.41, mode='wrap')
        line = self.cord+self.aim*(r[:, None]+.0037)
        # Seat the back of the shell on the actual breastbone and tip it
        # with that surface. Fit the last span to the apex of the loop.
        low, high = np.array([tree.ray_cast((0., -.22, z), (0., 1., 0.), .25)[0]
                              for z in (1.425, 1.459)])
        up = unit(high-low)
        right = np.array([1., 0., 0.])
        outward = np.cross(right, up)
        pos = .5*(low+high)+.0061*outward
        pull = np.maximum(0., 1.-np.minimum(np.arange(self.columns),
                              self.columns-np.arange(self.columns))/14.)**2
        line += pull[:, None]*(pos+up*.0215+outward*.003-line[0])
        return np.stack(band), line, pos, np.stack([right, -outward, up], axis=1)

    def woven(self, net):
        span = net[-1]-net[0]
        base = net[0]+span*self.strand
        axis = np.roll(base, -1, axis=1)-np.roll(base, 1, axis=1)
        out = unit(np.cross(axis, span))
        a, b, c = self.sample.transpose(2, 0, 1).reshape(3, 1, 1, -1, 1)
        return ((base+.00093*out)[:, :, None, :]+a*.083*span[:, None, :]
                + b*.00184*out[:, :, None, :]+c*.252*axis[:, :, None, :]).reshape(-1, 3)

    def lace(self, line):
        axis = unit(np.roll(line, -1, axis=0)-np.roll(line, 1, axis=0))
        up = unit(np.cross(self.aim, axis))
        v = np.linspace(0., tau, 13)[:, None, None]
        return line+.00213*(np.sin(v)*up+np.cos(v)*np.cross(axis, up))

    def pose(self, n):
        net, line, pos, orientation = self.poses[n]
        fit(self.tape, net)
        fit(self.beads, self.woven(net))
        fit(self.string, self.lace(line))
        self.disk.location = pos
        self.disk.rotation_quaternion = Matrix(orientation).to_quaternion()


def eagle(parent, rng, length, width, tipped):
    """Two-tone feather with a narrow pale shaft, hanging from a leather tie."""
    feather = surface('Eagle', (.76, .607, .439), .59, sheen=.12, grain=146, depth=.0003)
    ivory = surface('Quill', (.843, .722, .558), .612)
    vane(parent, feather, ivory, rng, length, width, False,
         arch=.351 if tipped else .108, reverse=not tipped)
    uv = shader_node(feather, 'TexCoord').outputs['UV']
    split = shader_node(feather, 'SeparateXYZ')
    paint(feather, split.inputs[0], uv)
    if tipped:
        shade = rgb_ramp(feather, split.outputs[1], [(.53, (.899, .863, .775)), (.61, (.593, .011, .003))])
    else:
        shade = rgb_ramp(feather, split.outputs[0], [(.07, (.717, .565, .389)), (.32, (.261, .126, .048)),
                                                     (.61, (.087, .034, .014)), (.848, (.871, .792, .624))])
    bsdf(feather, 'Base Color', mix(feather, shade, variation(feather, 37., 4, uv), .51, 'MULTIPLY'))


class Raven:
    """A checked white apron, beadwork and two pairs of arm plumes."""

    def __init__(self, root, body, c, figure):
        gold = surface('Brass', (.862, .43, .062), .341, .657, grain=176, depth=.00051)
        blue = surface('Cobalt belt', (.018, .031, .274), .514, grain=168, depth=.0005)
        pale = surface('Braid', (.726, .672, .554), .71)
        from court import neckline
        neckline(figure)
        leggings(figure)
        sash = Sash(body, figure, blue, gold)
        loom = Loom(192, 384, 3)
        for j in range(3):
            for i in range(8):
                if (j+i)%2 == 0:
                    loom.band(i*24, 384-28-j*19, 24*(i+1), 384-9-j*19, silk=True)
        for y in (3, 69, 74):
            loom.band(0, 381-y, 192, 384-y, silk=True)
        cloth = loom.shader('Checked cotton', (.732, .663, .506), (.015, .027, .181), (.466, .241, .052))
        self.parts = [
            Necklet(body, figure, gold),
            sash,
            Panel(root, figure, sash, cloth, pale, width=.113, drop=.457, y=.124, level=1.064),
            Panel(root, figure, sash, blue, blue, width=.112, drop=.336, y=.131, level=1.052, back=True),
        ]
        self.drops = []
        self.tilt = spring(figure.take, [p.gust for p in figure.take.poses])
        rng = Random(478)
        for side in (-1., 1.):
            band = Bands(root, figure, side, True, [(.231, .286, .055, gold), (.234, .242, .057, c.gimp),
                                               (.274, .283, .057, c.gimp)])
            wrist = Bands(root, figure, side, False, [(.259, .301, .036, blue), (.266, .28, .039, gold)])
            self.parts.extend([band, wrist])
            a, b = band.endpoints.transpose(1, 0, 2)
            direction = (b-a)/.342
            if side > 0 and figure.take.role == 'cast':
                # With the arm hanging, the lowest generatrix changes
                # sides at the vertical. Tie at the front of the cuff.
                band.tie = np.array([p.spin@[.12, -.993, 0.] for p in figure.poses])
                down = band.tie-direction*(band.tie*direction).sum(axis=1, keepdims=True)
            else:
                down = -np.array([0., 0., 1.])+direction[:, 2:]*direction
            down /= np.linalg.norm(down, axis=1, keepdims=True)
            # Tie both vanes to one knot on the underside of the armlet.
            # The short stand-off leaves room for the bent forearm when
            # he shields his face. Both sockets swing together in the bow.
            cord('Knot', [(.053, 0., .25), (.083, 0., .25)], .004, blue, band.body)
            line = a+.25*direction+.083*down
            drop = link('Tie', parent=root)
            self.drops.append((drop, line, spring(figure.take, line)-line, side))
            for j in range(2):
                socket = ((2*j-1)*side*.012, (1-2*j)*.009, -.013)
                cord('Thong', [(0., 0., 0.), socket], .0024, blue, drop)
                feather = link('Eagle tip', pos=socket, rot=(pi, side*(-.224 if j else .206), -.32), parent=drop)
                eagle(feather, rng, .12+.014*j, .027, True)

    def pose(self, n):
        for piece in self.parts:
            piece.pose(n)
        self.swing(n)

    def swing(self, n):
        for ob, point, lag, side in self.drops:
            dx, dy = .49*np.tanh(lag[n, :2]*8.)
            ob.location = point[n]
            ob.rotation_euler = (.14+.072*self.tilt[n]+dy, side*.077+.056*self.tilt[n]-dx, 0.)
