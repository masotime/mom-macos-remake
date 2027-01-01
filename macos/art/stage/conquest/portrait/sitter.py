"""The head studies use millimetres in the head frame. The eyes are 64.6 apart.
z up, -y towards the sitter's audience. Views remain independent of the sculpt.
"""
from pathlib import Path
from wardrobe import CAST
from .sittings import FITS
import numpy as np
from scipy.interpolate import PchipInterpolator
from scipy.spatial import cKDTree
from scipy.sparse import diags, csr_matrix, vstack
from scipy.sparse.csgraph import dijkstra

PAINTINGS = Path(__file__).resolve().parents[5]/'game/magic/skin'
NAMES = {i: d.name for i, d in enumerate(CAST)}
# Horizontal viewing angle, pitch, roll. The closest view of the eye line.
POSE = {0: (-2.1, -1.12, -1.21), 1: (-.35, -.5, .30), 9: (-29.65, 1.45, -5.35), 12: (.5, .1, .2)}
# Eye midpoint and interpupillary distance on the 1254px paintings.
GUIDES = {0: (547, 387, 271), 1: (622, 494, 238), 9: (507, 409, 146), 12: (621, 632, 218)}


def g(v, c, w):
    return np.exp(-((v-c)/w)**2)


def sat(v):
    return np.clip(v, 0., 1.)


def smooth(v):
    u = sat(v)
    return u*u*(3.-2.*u)


def gate(v, l, h):
    return smooth((v-l)/(h-l))


def interp(v, xx, yy):
    return PchipInterpolator(xx, yy)(np.clip(v, xx[0], xx[-1]))


def halfway(v0, v1, w):
    return v0+(v1-v0)*w


def subdivision(n, faces):
    """One editable Catmull-Clark step and its sparse weights for binding.
    Use the same topology for skin, muscles, rest coordinates and local dyes.
    """
    eids = {}
    near = [[] for _ in range(n)]
    fids = [[] for _ in range(n)]
    edges, fe, ff, quads = [], [], [], []
    idx, cols, coef = [], [], []
    for k, face in enumerate(faces):
        edges_here = []
        for a, b in zip(face, face[1:]+face[:1]):
            idx.append(k)
            cols.append(a)
            coef.append(1./len(face))
            fids[a].append(k)
            pair = tuple(sorted((a, b)))
            if pair not in eids:
                eids[pair] = len(edges)
                edges.append(pair)
                near[a].append(b)
                near[b].append(a)
                fe.append([])
            eid = eids[pair]
            edges_here.append(eid+n)
            fe[eid].append(k)
        ff.append(edges_here)
    for k, (face, ed) in enumerate(zip(faces, ff)):
        quads.extend([[a, ed[j], n+len(edges)+k, ed[j-1]] for j, a in enumerate(face)])
    def average(ragged, m):
        ln = np.array(list(map(len, ragged)))
        return csr_matrix((np.repeat(1./ln, ln), [a for u in ragged for a in u], np.r_[0, np.cumsum(ln)]),
                          shape=(len(ragged), m))
    F = csr_matrix((coef, (idx, cols)), shape=(len(faces), n))
    E = (average(edges, n)+average(fe, len(faces))@F)*.5
    q = np.array(list(map(len, near)))
    V = diags((q-2.)/q)+diags(1./q)@(average(fids, len(faces))@F+average(near, n))
    return vstack([V, E, F], format='csr'), quads


UP = np.array([3060, 1850, 2504, 1836, 1837, 2401, 1838, 1839, 1840, 1841, 2745, 1842])
DN = np.array([3060, 1835, 1834, 2501, 1846, 2402, 1845, 1844, 2403, 1843, 3013, 1848, 3023, 1842])
UPIN = np.array([3055, 1849, 2505, 1819, 1813, 2404, 1818, 1814, 1815, 1816, 2746, 1820])
DNIN = np.array([3055, 1817, 1821, 2502, 1809, 2406, 1810, 1811, 2408, 1812, 3004, 1847, 3025, 1820])
UPFOLD = np.array([1996, 2503, 2395, 2335, 2334, 2333, 2332, 2342, 2340, 2747, 2336])
UPCLEFT = np.array([2356, 2516, 2396, 1869, 2103, 2331, 2104, 2341, 2339, 2743, 2105])
UPRIDGE = np.array([2119, 2515, 2514, 2513, 2512, 2511, 2510, 2509, 2338])
DNROLL = np.array([1924, 2102, 2500, 2508, 2120, 2117, 2110, 2258, 1907, 3012, 2054, 3027, 1900])
UEDGE = np.array([3104, 1887, 2003, 2057, 1948, 1888, 2043, 2677, 2678, 2181, 1949])
LEDGE = np.array([3080, 1953, 2058, 1952, 2074, 2021, 2311, 1951, 1950, 1949])
UFACE = np.array([3103, 2482, 2483, 2484, 2485, 2486, 2487, 2681, 2682, 2488, 2489])
LFACE = np.array([3081, 2497, 2496, 2495, 2494, 2493, 2492, 2491, 2490, 2489])
UIN = np.array([3102, 2030, 2065, 1886, 1885, 1906, 1919, 2693, 2694, 2182, 1893])
LIN = np.array([3082, 2137, 2136, 2135, 2134, 2133, 2312, 2132, 1916])
UDEEP = np.array([3101, 1789, 1792, 1780, 1781, 1782, 1783, 2673, 2674, 1801, 1796])
LDEEP = np.array([3083, 1788, 1791, 1787, 1800, 1786, 1802, 1785])
ALAE = [1995, 2000, 2001, 1873, 1872, 1902, 2148, 2006, 2005, 2259, 2262]
NARES = [1855, 1857, 2413, 2364, 2412, 1854, 1862, 2362, 2411, 1856, 1853, 1852, 1851, 2363, 2365, 2410, 2366, 2367, 2314]


class Face:
    def __init__(self, which, v, faces, edges):
        self.index = which
        self.fit = FITS.get(which)
        self.form = self.fit.form if self.fit else which
        self.name = NAMES[which]
        self.p = v.copy()
        self.orig = v.copy()
        self.faces = [list(f) for f in faces]
        self.edges = np.array(edges)
        self.mirror = cKDTree(v).query(v*[-1., 1., 1.])[1]
        self.attrs = {}
        self.keys = {}
        self.skin = None

    def of(self, a, b, c, d):
        return {0: a, 1: b, 9: c, 12: d}[self.form]

    def both(self, ids):
        return np.unique(np.r_[ids, self.mirror[ids]])

    def subdivide(self):
        S, self.faces = subdivision(len(self.p), self.faces)
        self.orig = S@self.orig
        self.p = S@self.p
        for arr in (self.keys, self.attrs):
            for key in arr:
                arr[key] = S@arr[key]
        return S

    def distances(self, indices):
        e = self.edges
        l = np.linalg.norm(self.orig[e[:, 0]]-self.orig[e[:, 1]], axis=1)
        net = csr_matrix((l, e.T), shape=(len(self.p),)*2)
        return dijkstra(net, directed=False, indices=indices)
