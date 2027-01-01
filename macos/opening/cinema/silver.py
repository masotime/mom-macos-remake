"""The silver locks on Merlin's shoulders, for the tower and the game takes."""
import numpy as np
from scipy.ndimage import gaussian_filter, gaussian_filter1d, grey_dilation, map_coordinates


class Yoke:
    """Meet the front and back of the folded silk from above.

    The undercut at the crown of the sleeve can give several depths at
    the same height. Roll a smooth support over the exposed folds, with
    one oblique projection on either side of the shoulder seam.
    """

    origin = np.array([0., 0., 1.5])
    pitch = .003

    def __init__(self, panels):
        self.panels = panels
        self.fields = {}
        self.region = {}
        self.guard = {}
        self.inside = []

    def project(self, rotation, pivot, scale=1., *, body=None, fixed=False):
        self.rotation = rotation
        self.pivot = pivot-self.origin
        self.scale = scale
        if fixed and self.fields:
            return
        patches = []
        self.inside = []
        for ob in self.panels:
            v = np.empty((len(ob.data.vertices), 3), np.float32)
            ob.data.vertices.foreach_get('co', v.ravel())
            if ob in self.guard:
                # The two forearms can enclose the beard as the hands
                # come up. Press the locks sideways, inside the guard.
                spin, centre = body
                for side, ids in self.guard[ob]:
                    patch = (v[ids]-centre)@spin-self.origin
                    flat = np.stack((-patch[:, 1], patch[:, 2]+.36), axis=1)
                    field = self.surface(flat, -side*patch[:, 0], (181, 201))
                    self.inside.append((side, field))
            if ob in self.region:
                v = v[self.region[ob]]
            patches.append(v+np.asarray(ob.location))
        cloth = np.concatenate(patches)
        if body is not None:
            spin, centre = body
            cloth = (cloth-centre)@spin
        cloth = cloth[(cloth[:, 2]>1.08)&(abs(cloth[:, 0])<.343)]-self.origin
        for sign in (-1, 1):
            normal = np.array([0., .8*sign, .6])
            tangent = np.array([0., -.6*sign, .8])
            flat = np.stack((cloth[:, 0]+.36, cloth@tangent+.51), axis=1)
            self.fields[sign] = normal, tangent, self.surface(flat, cloth@normal, (241, 291))

    def surface(self, flat, height, shape):
        depth = np.full(shape, -.42)
        cells = np.rint(flat/self.pitch).astype(int)
        keep = ((cells>=0)&(cells<depth.shape)).all(axis=1)
        np.maximum.at(depth, tuple(cells[keep].T), height[keep])
        k = (np.arange(-22., 23.)*self.pitch)**2
        depth = grey_dilation(depth, structure=-21.*k[:, None])
        depth = grey_dilation(depth, structure=-17.*k[None, :])
        return gaussian_filter(depth, 1.74)

    def drape(self, points, front, allowance, *, fibres=False):
        out = points.copy()
        for sign, active in ((-1, front), (1, ~front)):
            if not active.any():
                continue
            normal, tangent, depth = self.fields[sign]
            q = points[active]@self.rotation.T*self.scale+self.pivot
            if sign < 0 and self.inside:
                coords = np.stack((-q[:, :, 1], q[:, :, 2]+.36))/self.pitch
                for side, wall in self.inside:
                    edge = map_coordinates(wall, coords, order=1, mode='constant', cval=-.42)
                    shift = .004*np.logaddexp(0., (side*q[:, :, 0]+edge+allowance)/.004)
                    shift[:, :5 if fibres else 4] = 0.
                    q[:, :, 0] -= side*shift
                    out[active] -= (side*shift[:, :, None])*(self.rotation[0]/self.scale)
            coords = np.stack((q[:, :, 0]+.36, q@tangent+.51))/self.pitch
            gap = map_coordinates(depth, coords, order=1, mode='nearest')+allowance-q@normal
            if fibres:
                # The inner fibres touch the fabric. Ease the pressure
                # away from the contact to preserve the individual waves.
                lift = .0032*np.logaddexp(0., gap/.0032)
                lift = np.maximum(lift, gaussian_filter1d(lift, 1.61, axis=1))
                lift[:, :5] = 0.
            else:
                # Lead each lock smoothly into the turn over the shoulder.
                lift = .006*np.logaddexp(0., gap/.006)
                lift = gaussian_filter1d(lift, .63, axis=1)
                lift[:, :4] = 0.
            out[active] += lift[:, :, None]*(normal@self.rotation/self.scale)
        return out
