"""Common masonry, geological detail and practical firelight for the fortress."""
from math import cos, pi, sin
from random import Random

from craft import (surface, relief, variation, shader_node, bsdf, rgb_ramp, mix, Masonry,
                   mesh, bevel, link, lamp, lathe, emitter, ellipsoid, cord)


def rock(name, color=(.243, .201, .183), scale=1., weather=.54):
    stone = surface(name, color, .84)
    coord = shader_node(stone, 'TexCoord').outputs['Object']
    vein = variation(stone, 2.1*scale, detail=8, vector=coord, distortion=.44)
    pits = variation(stone, 15*scale, detail=6, vector=coord, rough=.71)
    fine = variation(stone, 71*scale, detail=3, vector=coord)
    roughness = rgb_ramp(stone, pits, [(.33, (.33,)*3), (.62, (.86,)*3)])
    bsdf(stone, 'Roughness', roughness)
    stain = rgb_ramp(stone, vein, [(.21, (.039, .04, .023)),
                     (.41, tuple(c*.39 for c in color)), (.57, color),
                     (.68, tuple(c*1.5 for c in color)), (.83, (.18, .152, .112))])
    eye = rgb_ramp(stone, pits, [(.29, (.2, .22, .235)), (.59, (.81,)*3), (.74, (1.,)*3)])
    bsdf(stone, 'Base Color', mix(stone, stain, eye, weather, 'MULTIPLY'))
    base = relief(stone, vein, .064/scale, .68)
    pock = relief(stone, pits, .036/scale, .65, base)
    relief(stone, fine, .009/scale, .67, pock)
    return stone


def stonework():
    return [rock('Granite', col) for col in ((.277, .199, .158), (.196, .159, .141),
             (.135, .123, .123), (.224, .195, .177), (.179, .148, .143))]


class Bond:
    """Mortared wall runs in different directions, independently varied courses."""
    def __init__(self, stone, seed=842):
        self.groups = [Masonry() for _ in stone]
        self.stone = stone
        self.rng = Random(seed)

    def add(self, xyz, size, angle=0.):
        self.rng.choice(self.groups).add(xyz, size, angle)

    def run(self, start, end, base, height, depth, width, gap=.014, vary=.02):
        axis = int(start[0] == end[0])
        if start[1-axis] != end[1-axis]:
            raise ValueError('Walls must follow X or Y')
        if end[axis]-start[axis] < gap:
            return
        count = max(1, round((end[axis]-start[axis])/width+self.rng.uniform(-.54, .43)))
        pos = start[axis]
        for i in range(count):
            w = (end[axis]-pos)/(count-i)
            if i+1 < count:
                w *= self.rng.uniform(.63, 1.31)
            center = [*start, base+height/2]
            center[axis] = pos+w*.5
            center[1-axis] += self.rng.uniform(-vary, vary)
            size = [depth, depth, height-gap*self.rng.uniform(.52, 1.)]
            size[axis] = max(.01, w-gap)
            self.add(center, size, self.rng.uniform(-.009, .009))
            pos += w

    def build(self, parent=None, radius=.012, name='Ashlar', steps=2):
        for group, material in zip(self.groups, self.stone):
            if group.v:
                group.build(name, material, parent, radius, steps)


def voussoir(root, mat, theta, angle, inner, outer, thick, radius):
    v = []
    for y in (-thick/2, thick/2):
        for a, r in ((theta, inner), (theta, outer), (theta+angle, outer), (theta+angle, inner)):
            v.append((r*cos(a), y, r*sin(a)))
    p = [(0, 1, 2, 3), (7, 6, 5, 4), (4, 5, 1, 0), (5, 6, 2, 1),
         (6, 7, 3, 2), (7, 4, 0, 3)]
    bevel(mesh('Voussoir', v, p, mat, root, False), radius)


def arch(parent, xyz, inner, outer, count, material, thickness, radius=.012):
    root = link('Romanesque arch', parent=parent, pos=xyz)
    for i in range(count):
        key = i == count//2
        voussoir(root, material[i % len(material)], i*pi/count+.003, pi/count-.006,
                 inner*(.964 if key else 1), outer*(1.061 if key else 1),
                 thickness*(1.06 if key else 1), radius)
    return root


def brazier(parent, xyz, k=1.):
    root = link('Wall sconce', parent=parent, pos=xyz)
    root.scale = (k, k, k)
    copper = surface('Brazen cup', (.236, .101, .028), .41, .74, grain=9, depth=.002)
    lathe('Bowl', (0, 0, 0), [(-.26, .021), (-.11, .05), (-.01, .13), (.031, .13),
          (.038, .119), (-.043, .001)], copper, root)
    for i in range(9):
        a = i*pi*2/9
        cord('Petal', [(0, 0, -.18, 1.), (.109*cos(a), .109*sin(a), -.007, 1.4),
             (.131*cos(a), .131*sin(a), .117, .03)], .008, copper, root)
    ember = emitter('Hot coals', (1., .289, .017), 11.)
    for i in range(4):
        a = pi*.5*i
        ellipsoid('Coal', (.047*cos(a), .047*sin(a), .03), (.058, .056, .04),
                  ember, root, n=10)
    return lamp('Firelight', (0, 0, .166), (1, .287, .045), 18.*k*k, .15*k, parent=root)
