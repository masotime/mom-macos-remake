"""Kali's raised collar, long gloves, gold belt and lined cloak."""
from math import pi

from mathutils import Matrix
import numpy as np

from anatomy import smooth
from brocade import fabric_mesh, fit
from clothwork import BoundCloth, braid, brooch, fitted
from drape import unit
from regalia import Bands
from skirts import Train


def gloves(court):
    """Cut the opening above the elbow and trim it where the arm turns."""
    f = court.figure
    dark = court.c.glove
    upper, elbow, _ = f.bind[1][:3]
    x, y, z = f.neutral.T
    depth = (np.column_stack((abs(x), y, z))-upper)@unit(elbow-upper)
    arm = f.weights[:, [1, 2, 6, 7]].sum(axis=1)
    line = .187+.01*np.sin(57.*y)
    margin = np.minimum((arm-.529)*.3, depth-line)
    fitted(f, dark, margin > .021)
    court.moving.append(BoundCloth(court.root, f, margin, dark, court.ink, 'Long gloves'))
    for s in (-1, 1):
        court.moving.append(Bands(court.root, f, s, False, [
            (.247, .279, .038, court.gold), (.252, .26, .04, court.lace)]))


def seam(f):
    """Bind the neck of the dress to the same curve as the cloak."""
    from filigree import clearance, skin_at
    from scipy.ndimage import gaussian_filter1d
    v = f.neutral
    near = (v[:, 2] > 1.263)&(abs(v[:, 0]) < .215)
    faces = [face for face in f.faces if near[face[0]]]
    skin = skin_at(f, faces, 0)
    u = np.linspace(-pi, pi, 129)
    s, c = np.sin(u), np.cos(u)
    h = 1.515-.135*np.maximum(-c, .0)**3+.009*s**2-.028*np.maximum(c, .0)**2
    line = np.stack((.128*s, .015+.116*c, h), axis=1)
    aim = unit(np.stack((s, c, .272+1.247*s**2+.41*(1.+c)), axis=1))
    reach = gaussian_filter1d(clearance(skin, line, aim), 1.1)
    line = line+reach[:, None]*aim
    dirs = unit(gaussian_filter1d(np.array([skin.find_nearest(p)[1] for p in line]), 1.865, axis=0))
    result = line+.009*dirs
    result[[0, -1]] = (0., result[0, 1], result[0, 2])
    return result, line


def collar(court, satin, velvet, edge):
    """Grow both high wings from one seam on the fitted bodice."""
    f = court.figure
    ledge, attachment = seam(f)
    upper = f.poses[0]
    x, y, z = ((f.frames[0]-upper.origin)@upper.spin).T
    arm = f.weights[:, [1, 2, 6, 7]].sum(axis=1)
    # Mark each armhole below the deltoid. The angled sides of the
    # collar rise from the same cut line as the dark silk on the chest.
    theta = np.arctan2(attachment[:, 0], attachment[:, 1]-.015)
    theta[[0, -1]] = [-pi, pi]
    a = np.arctan2(x, y-.015)
    height = np.interp(a, theta, attachment[:, 2])
    radius = np.interp(a, theta, np.hypot(attachment[:, 0], attachment[:, 1]-.015))
    along = .687*np.sin(a)**2
    cut = (np.hypot(x, y-.015)-radius)*along+(height-z)*(1.-along)
    inside = np.minimum.reduce([z-1.044, cut+.0047-.001*along, (.498-arm)*.21,
                     .177-.031*smooth((z-1.327)/.133)-abs(x)])
    bodice = BoundCloth(court.root, f, inside, satin, court.ink, 'Fitted bodice')
    court.moving.append(bodice)
    v = np.linspace(0., 1., 59)[:, None]
    u = np.linspace(-pi, pi, 129)[None, :]
    # Begin in the centre of the V and work around the nape. The last
    # edge is free to rise behind the temples, clear of the earrings.
    startx, starty, h = ledge.T
    curve = u*(1.-.472*(1.-(1.-v)**2.02))
    sn, cs = np.sin(curve), np.cos(curve)
    roll = np.exp(-((v-.963)/.031)**2)
    width = .152+.055*v**1.53+.009*roll
    x = (width+.0024*np.sin(8.*curve+3.*v))*sn
    y = .018+.068*v**1.52+(.163+.031*v+.008*roll)*cs
    z = h*(1.-v)+v*(1.746-.021*cs+.005*np.sin(3.*curve))
    release = smooth(v/.271)
    x = startx+release*(x-startx)
    y = starty+release*(y-starty)
    surface = np.stack((x, y, z), axis=2)
    court.back = surface[10, 47:82].copy()
    cloth = fabric_mesh('Wing collar', surface, satin, court.body, inside=velvet,
                        closed=False, thickness=.0084)
    braid(court.body, .87*ledge+.13*attachment, satin, .00464)
    braid(court.body, surface[-1], edge, .0064)
    braid(court.body, np.vstack([surface[::-1, 0], surface[1:, -1]]), edge, .0062)
    return cloth


class Girdle:
    """Gold V riding on the folds, including at the deepest part of the bow."""

    def __init__(self, court, skirt):
        self.skirt = skirt
        self.u = np.arange(128)
        angle = self.u*(pi/64.)
        # Carry the point past the waist onto the apron of the dress.
        route = np.maximum(.0, 1.-np.abs(np.sin(angle))) * smooth(-np.cos(angle)/.61)
        self.row = .19+6.07*route
        form = self.points()
        self.band = fabric_mesh('Chevron', form, court.gold, court.root, thickness=.0051)
        self.gem = brooch(court.root, (0., 0., 0.), court.lace, court.c.gem, .0221)
        self.pose(0)

    def points(self):
        gown = self.skirt.form[:10]
        centre = gown.mean(axis=1, keepdims=True)
        outward = unit((gown-centre)*[1., 1., .0])
        across = np.roll(gown, -1, axis=1)-np.roll(gown, 1, axis=1)
        normal = unit(np.cross(across, np.gradient(gown, axis=0)))
        net = gown+unit(.28*outward+.72*normal)*.0109
        h = self.row[None, :]+np.linspace(.0, 1.78, 8)[:, None]
        j = h.astype(int)
        v = (h-j)[:, :, None]
        return net[j, self.u]*(1.-v)+net[j+1, self.u]*v

    def pose(self, n):
        net = self.points()
        fit(self.band, net)
        along = unit(net[4, 63]-net[4, 65])
        up = unit(net[0, 64]-net[-1, 64])
        out = unit(np.cross(along, up))
        self.gem.location = net[4, 64]+out*.0067
        self.gem.rotation_euler = Matrix(np.stack((along, -out, up), axis=1)).to_euler()


class Cape(Train):
    """A scarlet reverse behind the dress and bare shoulders."""

    def __init__(self, court, velvet, lining, edge):
        self.back = court.back
        super().__init__(court.root, court.figure, velvet, lining, edge,
                         width=.647, length=1.446, shoulder=.179, lining=.169, neck=1.514)

    def points(self, n):
        from scipy.interpolate import CubicSpline
        form = super().points(n)
        pose = self.f.poses[n]
        t = np.linspace(.0, 1., 61)[:, None]
        u = np.linspace(-1., 1., 87)[None, :]
        seam = CubicSpline(np.linspace(-1., 1., len(self.back)), self.back)(u[0])
        seam = (seam+[0., .006, -.003])@pose.spin.T+pose.origin
        flare = smooth(t/.25)
        form[:, :, 1] += (.117-.217*flare)*u**4
        form[:, :, 0] += .087*np.sin(2.11*u)*smooth(t/.27)
        across = form[10]-seam
        top = seam+across*np.minimum(1., t*6.)[:, :, None]
        net = top+(form-top)*smooth(t/.186)[:, :, None]
        ease = smooth(t/.057)*(1.-smooth((t-.235)/.144))
        net += (.099*ease*(.32+.68*u**2))[:, :, None]*pose.spin[:, 1]
        return net
