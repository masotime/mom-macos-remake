"""Rjak's articulated skull and gauntlets."""
from math import cos, sin, tau

import numpy as np
from scipy.sparse import csr_matrix
from scipy.sparse.csgraph import connected_components

from craft import (bsdf, ellipsoid, emitter, lamp, lathe, mesh, relief,
                   rgb_ramp, subdiv, surface, variation)
from faces import expression, template


def ivory():
    m = surface('Ancient ivory',(.51,.395,.248),.65)
    pits = variation(m, 179., 5, distortion=.113)
    chips = variation(m, 721., 2, distortion=.18)
    bsdf(m,'Base Color',rgb_ramp(m,pits,[(.31,(.061,.039,.023)),(.48,(.354,.246,.185)),
                                         (.71,(.712,.626,.417))]))
    relief(m,chips,.00112,.63,relief(m,pits,.0031,.67))
    return m


class Lich:
    def __init__(self,head,library,c,close=False):
        bone = ivory()
        socket = surface('Orbit',(.005,.001,.006),.87)
        hot = emitter('Violet eyes',(.578,.032,1.),7.6)
        seed = emitter('Pupil',(1.,.62,1.),9.)
        head.scale = (1.198,)*3
        # The CC0 skull includes separate dental arches. Keep the lower
        # teeth with the mandible, hinging under the zygomatic arch.
        v,f,e = template(library,'Skull - Realistic')
        net = csr_matrix((np.ones(len(e)),e.T),shape=(len(v),)*2)
        n,groups = connected_components(net,directed=False)
        below = np.zeros(len(v),bool)
        for k in range(n):
            component = groups==k
            if v[component,2].mean() < -.064:
                below |= component
        assert 2500 < np.sum(below) < 5800
        v = v+np.array([0.,.065,-.009])
        # Heavier metopic ridge, a pair of old fractures and a sharp brow.
        x,y,z = v.T.copy()
        brow = np.exp(-((np.abs(x)-.031)/.019)**2-((z-.019)/.016)**2)
        v[:,1] -= .0072*brow*np.minimum(1.,np.maximum(0.,1.-y/.024))
        skull = subdiv(mesh('Death mask',v,f,bone,head),1)
        skull.shape_key_add(name='Rest')
        open_jaw = v.copy()
        t = .274
        rot = np.array([[1.,0.,0.],[0.,cos(t),-sin(t)],[0.,sin(t),cos(t)]])
        hinge = np.array((0.,.079,-.03))
        open_jaw[below] = (v[below]-hinge)@rot.T+hinge
        self.jaw = expression(skull,'Bare jaw',open_jaw)
        ellipsoid('Nasal hollow',(0.,.019,-.031),(.011,.003,.022),socket,head)
        ellipsoid('Throat',(0.,.019,-.071),(.021,.009,.024),socket,head)
        self.lights = []
        self.closeup = close
        for s in (-1.,1.):
            x = s*.032
            ellipsoid('Sable depth',(x,.014,-.003),(.021,.012,.021),socket,head)
            if close:
                ellipsoid('Eye',(x,.002,-.004),(.008,.004,.0039),hot,head,rot=(0,-s*.274,0))
                ellipsoid('Iris',(x,-.002,-.004),(.0027,.0011,.0019),seed,head)
            else:
                ellipsoid('Eye',(x,-.002,-.005),(.009,.007,.0058),hot,head,rot=(0,-s*.32,0))
                ellipsoid('Iris',(x,-.007,-.005),(.003,.003,.005),seed,head)
            self.lights.append(lamp('Witchfire',(x,-.007,-.004),(.471,.018,1.),.03,.006,parent=head))
        # A short stack of vertebrae is visible inside the hood.
        for j in range(7):
            lathe('Atlas',(0,.072,-.075-.018*j),
                  [(0,.034),(.01,.037),(.016,.028),(.018,.024)],bone,head,27,7,9)
        ellipsoid('Shadow',(0,.093,-.15),(.05,.041,.077),socket,head)

    def pose(self,p):
        self.jaw.value = min(.95,.061+p.breath*.94)
        for light in self.lights:
            light.data.energy = (.224+p.breath*4.7+.139*p.gust if self.closeup
                                 else .038+.043*p.breath+.004*p.gust)


class Bones:
    """The digits and metacarpals share the casting hand's wrist and curl."""
    def __init__(self,arm):
        arm.hand.hide_render = True
        v, f, shifted = [], [], []
        side = -arm.side
        # Centrelines from the hand template in millimetres. The last
        # chain is the thumb with its own opposition at the palm.
        fingers = [
            [(-14,0,8),(-27,2,-51),(-37,5,-99),(-46,10,-132),(-48,16,-153),(-51,21,-172)],
            [(-5,1,8),(-11,0,-54),(-13,0,-105),(-14,2,-145),(-14,8,-172),(-13,19,-194)],
            [(3,-2,8),(5,-3,-56),(9,-5,-111),(14,-2,-149),(17,6,-179),(18,13,-204)],
            [(16,-1,8),(21,1,-51),(32,-3,-101),(42,-2,-140),(49,6,-166),(54,13,-193)],
            [(19,3,8),(34,6,-32),(58,17,-65),(76,22,-92),(86,24,-116)]]
        def flex(pt):
            x,y,z = pt
            t = max(0., -z-97.) if abs(x) < 63. else 0.
            return (x*(1.-.29*np.clip((-z-63.)*.008,0.,1.)),
                    y+(76.-y)*(1.-cos(t/76.)),z+t-(76.-y)*sin(t/76.))
        def phalanx(a,b,r):
            a,b = np.asarray(a,dtype=float),np.asarray(b,dtype=float)
            d = b-a
            u = np.cross(d,[0.,1.,0.])
            u /= np.linalg.norm(u)
            w = np.cross(d,u)/np.linalg.norm(d)
            cut = [(-.04,.04),(0.,.95),(.08,1.16),(.19,.79),(.35,.57),
                   (.62,.6),(.81,.88),(.91,1.11),(.99,.96),(1.04,.03)]
            return [a+t*d+r*width*(u*cos(j)+.79*w*sin(j)) for t,width in cut
                    for j in np.arange(12)*tau/12]
        for chain in fingers:
            for i,(a,b) in enumerate(zip(chain,chain[1:])):
                size = (9.8,8.9,7.9,6.2,5.7)[i]
                start = len(v)
                v.extend(phalanx(a,b,size))
                shifted.extend(phalanx(flex(a),flex(b),size))
                for k in range(9):
                    for l in range(12):
                        j = start+k*12+l
                        m = start+k*12+(l+1)%12
                        face = (j,m,m+12,j+12)
                        f.append(face if side>0 else tuple(reversed(face)))
        scale = np.array([side,1.,1.])*.001
        bone = ivory()
        obj = subdiv(mesh('Phalanges',np.array(v)*scale,f,bone,arm.wrist),1)
        self.hand = obj
        obj.shape_key_add(name='Rest')
        self.curl = expression(obj,'Gather',np.array(shifted)*scale)
        ellipsoid('Carpus',(0,0,-.003),(.029,.021,.019),bone,arm.wrist)

    def pose(self,curl):
        self.curl.value = curl
