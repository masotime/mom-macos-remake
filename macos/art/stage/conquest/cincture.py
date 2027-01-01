"""Merlin's twisted belt and its two free, knotted ends. Distances in metres."""
from math import pi

import numpy as np
from scipy.interpolate import CubicSpline
from scipy.linalg import solve_banded
from scipy.ndimage import gaussian_filter, gaussian_filter1d, grey_dilation

from blocking import FPS
from drape import unit
from surcoat import PANELS


def belt(waist):
    # Subdivide before twisting. Follow the elliptical waist, allowing
    # extra room over the two thick turnbacks at the front.
    back, front = waist
    loop = np.concatenate((front, back[-2::-1]))
    t = np.linspace(0., len(loop)-1, 283)
    center = np.column_stack([np.interp(t, np.arange(len(loop)), xyz) for xyz in loop.T])
    high = unit(np.cross(front[-1]-front[0], back[12]-front[12]))
    axis = unit(np.cross(np.gradient(center, axis=0), high))
    ease = .0187+.0166*np.exp(-((t-12.)/3.65)**6)
    center += ease[:, None]*axis
    k = len(center)//4
    knot = .5*(center[k]+center[k+1])+.011*axis[k]
    return center, high, axis, knot


def roots(waist):
    """Where the two free lengths leave the bottom of the knot."""
    _, up, axis, knot = belt(waist)
    out = axis[len(axis)//4]
    across = unit(np.cross(up, out))
    return knot-.015*up+.010*out+np.array([[-.011], [.011]])*across


def finish(points):
    """Round off the guide polyline and tie an overhand knot near the tip."""
    path = CubicSpline(np.arange(len(points)), points)(np.linspace(0., len(points)-1, 33))
    along = unit(path[-1]-path[-2])
    right = unit(np.cross(along, [0., 1., 0.]))
    front = np.cross(along, right)
    t = np.linspace(-pi, pi, 18)[:, None]
    tip = path[-1]+.0082*(np.sin(t)*right+np.cos(t)*front)+.0048*t*along
    return np.vstack((path[:-1], tip, path[-1]+.035*along))


class Cloth:
    """Front envelope of the moving pleats in a window around the knot."""
    step = .007
    pad = np.array([.287, .049])
    shape = (83, 96)

    def __init__(self, lapels, knots):
        self.origins = knots.mean(axis=1)
        fields = np.stack([self.profile(lapels, n) for n in range(len(knots))])
        # Smooth the changing contact normals over neighbouring frames.
        self.fields = gaussian_filter(fields, (1.15, 1.21, .51, 0.))

    def profile(self, lapels, n):
        patches = [lapels.lining(n)[-32:], lapels.coat[n, PANELS[1, :5]]]
        patches.extend(v for _, v in lapels.forms(n))
        cloud = np.vstack([v.reshape(-1, 3) for v in patches])-self.origins[n]
        coords = cloud[:, (0, 2)]*[1., -1.]+self.pad
        ij = np.rint(coords/self.step).astype(int)
        keep = ((ij>=0) & (ij<self.shape)).all(axis=1)
        d = np.full(self.shape, -.42)
        np.maximum.at(d, tuple(ij[keep].T), -cloud[keep, 1])
        # A cord spans narrow creases. Roll a convex surface across the
        # cloth samples to fill those valleys while retaining the folds.
        roll = (np.arange(-8., 9.)*self.step)**2
        d = grey_dilation(d, structure=-18.*roll[:, None])
        d = grey_dilation(d, structure=-16.*roll[None, :])
        d = gaussian_filter(d, 1.22)
        return np.stack([d, *np.gradient(d, self.step)], axis=2)

    def contact(self, p, n, margin):
        # Bilinear sample of depth and its derivatives. A cord that
        # touches the robe slides freely in the local tangent plane.
        q = p-self.origins[n]
        uv = (q[:, (0, 2)]*[1., -1.]+self.pad)/self.step
        x, y = np.clip(uv, 0., np.subtract(self.shape, 1)).T
        i = np.minimum(x.astype(int), self.shape[0]-2)
        j = np.minimum(y.astype(int), self.shape[1]-2)
        x, y = (x-i)[:, None], (y-j)[:, None]
        field = self.fields[n]
        low = field[i, j]+(field[i+1, j]-field[i, j])*x
        high = field[i, j+1]+(field[i+1, j+1]-field[i, j+1])*x
        depth, sx, sz = (low+y*(high-low)).T
        deficit = np.maximum(0., depth+margin+q[:, 1])
        normal = np.stack((-sx, -np.ones_like(sx), sz), axis=1)
        return normal*(deficit/(1.+sx*sx+sz*sz))[:, None]


class Ends:
    """Two inextensible chains, anchored only at the belt."""
    count = (11, 13)
    length = .0405  # one segment, giving free lengths of 405 and 486 mm

    def __init__(self, take, waist, lapels):
        self.knots = np.stack([roots(frame) for frame in waist])
        self.take = take
        self.fabric = Cloth(lapels, self.knots)
        a, b = self.count
        self.start = np.array([0, a])
        self.tips = np.array([a-1, a+b-1])
        self.left = np.r_[0:a-1, a:a+b-1]
        self.right = self.left+1
        self.weight = np.ones(a+b)
        self.weight[self.start] = 0.
        self.weight[self.tips] = .49
        self.pad = np.full(a+b, .016)
        self.pad[self.tips] = .028
        self.pad[self.tips-1] = .020
        self.side = np.repeat([-1., 1.], self.count)
        self.bands = np.zeros((3, len(self.left)))
        self.bands[1] = self.weight[self.left]+self.weight[self.right]

    def tighten(self, p):
        # The chain Jacobian gives one symmetric tridiagonal system
        # for all segment tensions. The knot has zero inverse mass.
        i, j, w = self.left, self.right, self.weight
        v = p[j]-p[i]
        length = np.linalg.norm(v, axis=1)
        line = v/length[:, None]
        off = -w[j[:-1]]*np.sum(line[:-1]*line[1:], axis=1)
        off[self.count[0]-2] = 0.  # no segment joining the two ends
        self.bands[0, 1:] = self.bands[2, :-1] = off
        tension = solve_banded((1, 1), self.bands, length-self.length, check_finite=False)
        force = line*tension[:, None]
        p[i] += force*w[i, None]
        p[j] -= force*w[j, None]

    def separate(self, p):
        # Leave room at the short end for the knot tied into it.
        a = self.count[0]
        high, low = p[a+1:2*a], p[1:a]
        gap = high[:, 0]-low[:, 0]
        limit = np.full_like(gap, .023)
        limit[-1] = .034
        lift = .5*np.maximum(0., limit-gap)
        high[:, 0] += lift
        low[:, 0] -= lift

    def simulate(self):
        rate = 4
        dt = 1./(rate*FPS)
        retain = np.exp(-2.19*dt)
        p = np.vstack([root+(self.length*np.arange(k))[:, None]*unit(np.array([.078*side, -.286, -1.]))
                       for root, side, k in zip(self.knots[0], (-1, 1), self.count)])
        last = p.copy()
        result = np.empty((self.take.count, len(p), 3))
        force = np.zeros_like(p)
        force[:, 2] = -9.81
        # Settle under gravity first. For the loop, lead in with a whole
        # previous cycle so phase and velocity agree at the join.
        loop = self.take.role=='vortex'
        period = (self.take.count-self.take.start)*rate
        for step in range(-period if loop else -int(1.75/dt), (self.take.count-1)*rate+1):
            sample = step+period if loop and step<0 else max(step, 0)
            n, rem = divmod(sample, rate)
            j = min(n+1, self.take.count-1)
            f = rem/rate
            knot = self.knots[n]*(1.-f)+self.knots[j]*f
            gust = (1.-f)*self.take.poses[n].gust+f*self.take.poses[j].gust
            wind = .446*6.*np.tanh(gust/6.)
            force[:, 0] = -wind*(1.-.18*self.side)+.19*self.side
            force[:, 1] = -.51*wind
            p, last = p+retain*(p-last)+dt*dt*force, p
            p[self.start] = knot
            for _ in range(5):
                self.tighten(p)
                self.separate(p)
                d0 = self.fabric.contact(p, n, self.pad)
                d1 = self.fabric.contact(p, j, self.pad)
                p += d0*(1.-f)+d1*f
                p[self.start] = knot
            if step>=0 and rem==0:
                result[n] = p
        # Dampen the small corrective impulses from contacts and then
        # reimpose the geometric constraints on the exposed frames.
        smooth = gaussian_filter1d(result, 1.36, axis=0)
        smooth[:, self.start] = self.knots
        for n, points in enumerate(smooth):
            for _ in range(4):
                self.tighten(points)
                self.separate(points)
                points += self.fabric.contact(points, n, self.pad)
                points[self.start] = self.knots[n]
        return self.take.settle(smooth)
