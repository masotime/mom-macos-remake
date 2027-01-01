"""Folded emerald facings over Merlin's long blue underdress.

Work on the existing solved mesh. Each front edge has a rounded inside
lip and a short return to the velvet. The fall behind it opens below
the cord and rides on the same pleats as the long skirt.
"""
import numpy as np
from math import pi

from brocade import fabric_mesh, fit
from drape import unit
from surcoat import PANELS


def edge(points, at, side, width):
    # Positions in courses across the cloth. Use two samples on the
    # inside return to show the thickness in profile.
    t = np.linspace(0., 1., 13)[None, :]
    k = (points.shape[1]-1)/2.+side*(at+width*t)
    j = k.astype(int)
    i = np.arange(len(points))[:, None]
    p = points[i, j]+(points[i, j+1]-points[i, j])*(k-j)[:, :, None]
    # Use a convex envelope of the immediate neighbourhood. A normal
    # can point into the adjacent pleat where the silk buckles. A lip
    # pressed outward over the whole fold lies clear of both faces.
    from scipy.spatial import cKDTree
    across = np.mean(points[:, -4:]-points[:, :4], axis=(0, 1))
    along = np.mean(points[-1]-points[0], axis=0)
    outer = unit(np.cross(across, along))
    vertical = unit(np.cross(outer, across))
    plane = np.stack([unit(across), vertical], axis=1)
    patch = points.reshape(-1, 3)
    dist, near = cKDTree(patch@plane).query(p@plane, k=10)
    support = ((patch@outer)[near]-47.*dist**2).max(axis=2)
    lift = np.maximum(0., support-p@outer)
    length = np.arange(len(points))[:, None]
    guard = .0028*np.exp(-((length-5.)/2.1)**2)
    roll = .008+.005*np.sin(t*pi)**.673+guard
    return p+(lift+roll)[:, :, None]*outer


def panel(name, points, c, parent, direction, trim=False):
    ob = fabric_mesh(name, points, c.fabric('lapel' if trim else 'binding'), parent,
                     closed=False, thickness=.0026, reverse=direction < 0)
    if trim:
        ob.data.materials.append(c.fabric('binding'))
        index = np.zeros((points.shape[0]-1, points.shape[1]-1), np.int32)
        index[:3] = index[:, :6] = index[:, -6:] = 1
        ob.data.polygons.foreach_set('material_index', index.ravel())
    return ob


def still(body, c, chest):
    # The portrait camera sees a section of the upper coat beyond
    # the collar. Its edge follows the same flare as the moving cut.
    v = np.linspace(0., 1., len(chest))[:, None]
    panels = []
    for sign in (-1., 1.):
        form = edge(chest[:, 60:101], 2.73+6.46*v**4, sign, 4.21)
        panels.append(panel('Folded silk', form, c, body, sign))
    # Sample the lining on the same moving seam to avoid a second
    # bright vertical line through the centre of the opening.
    t = np.linspace(-1., 1., 27)
    loc = 80.+(3.24+6.54*v**4)*t
    i = np.arange(len(chest))[:, None]
    j = loc.astype(int)
    insert = chest[i, j]+(chest[i, j+1]-chest[i, j])*(loc-j)[:, :, None]
    insert[:, :, 1] -= .0048
    panels.append(fabric_mesh('Inset', insert, c.fabric('skirt'), body, closed=False, thickness=.0017))
    return panels


class Front:
    def __init__(self, root, c, coat, train):
        self.coat = coat
        self.train = train
        self.parts = [panel('Turnback', points, c, root, sign, sign == 0)
                      for sign, points in self.forms(0)]

    def lining(self, n):
        """Turn the upper pleats under the open skirt of the coat.

        The bake leaves room for the outermost layer. Recess only the
        covered part of each pleat to keep the visible hem on the floor.
        """
        skirt = self.train[n].copy()
        high = skirt[-17:]
        radial = high-high.mean(axis=1, keepdims=True)
        t = np.linspace(0., 1., len(high))[:, None, None]
        weight = np.minimum(1., t*2.2)
        high -= radial*(.201*weight**2*(3.-2.*weight))
        return skirt

    def forms(self, n):
        front = self.coat[n, PANELS[1]]
        v = np.linspace(0., 1., len(front))[:, None]
        for sign in (-1., 1.):
            yield sign, edge(front, .94+1.13*v**4, sign, 1.73-.19*(1.-v))
        # The overcoat turns over the hips. Flare the green return away
        # from the middle on the way down to the two rounded corners.
        skirt = self.train[n]
        t = np.linspace(0., 1., 27)[:, None]
        u = np.linspace(0., 1., 161)[None, :]
        stop = np.sin(pi*u)**.68
        span = .026+.171*(1.-t)**1.52
        col = (1.+(u-.5)*(1.-span))*len(skirt[0])
        row = (len(skirt)-1)-4.*t-(1.-t)*(6.5+3.8*stop)
        r, k = row.astype(int), col.astype(int)
        g = (col-k)[:, :, None]
        def stripe(j):
            left, right = j%len(skirt[0]), (j+1)%len(skirt[0])
            a = skirt[r, left]*(1.-g)+skirt[r, right]*g
            b = skirt[r+1, left]*(1.-g)+skirt[r+1, right]*g
            return a+f*(b-a)
        r = np.minimum(r, len(skirt)-2)
        f = (row-r)[:, :, None]
        lower = stripe(k)
        # The top courses tuck under the cord. Round outward over the
        # pleats and finish with a continuous turned border on the bias.
        center = skirt.mean(axis=1)
        out = unit(lower-((1.-f)*center[r]+f*center[r+1]))
        edge_lift = np.cos(u*pi)**16
        lower += out*(-.002+.018*edge_lift+.003*np.cos(31.*u+t))[:, :, None]
        # Join the lower edge of the solved jacket. The upper turn
        # tucks into the seam, then rolls back over the petticoat.
        hem = np.concatenate([front[0, 12:], self.coat[n, PANELS[0, 0, -2::-1]], front[0, 1:13]])
        shape = 48.*(u+.019*(1.-2.*u))
        idx = shape.astype(int)
        seam = hem[idx]+(hem[idx+1]-hem[idx])*(shape-idx)[:, :, None]
        radial = unit(seam-hem[:-1].mean(axis=0))
        rise = unit((front[1]-front[0]).mean(axis=0))
        seam += radial*(-.008+.008*edge_lift[0, :, None])-.003*rise
        ease = np.clip((t-.321)/.679, 0., 1.)**1.47
        fall = lower+ease[:, :, None]*(seam-lower)
        # Keep the turn below the jacket even when the hips and
        # chest are at very different angles in the defensive bow.
        excess = (fall-seam)@rise+.082*(1.-t)
        press = np.clip((t-.44)/.173, 0., 1.)**1.5
        fall -= (press*np.maximum(0., excess))[:, :, None]*rise
        yield 0, fall

    def pose(self, n):
        for ob, (_, points) in zip(self.parts, self.forms(n)):
            fit(ob, points)
