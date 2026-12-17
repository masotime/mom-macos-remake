"""Ceremonial robes and headdresses. Order and colours follow the HD casting figures."""
from dataclasses import dataclass
from math import cos, pi, sin, tau
from random import Random

from craft import (cord, ellipsoid, grid, lathe, link, mesh, strands, subdiv,
                   surface, thicken)
from faces import BASE_HEAD, template
from regalia import regalia
from dragon import headpiece


@dataclass(frozen=True)
class Dress:
    name: str
    velvet: int
    lining: int
    metal: int
    hair: int
    skin: int
    crown: str
    length: float
    beard: float = 0.


# sRGB swatches. Lining is also used for the folds across the back.
CAST = (
    Dress('Merlin', 0x123577, 0x49246c, 0xffcc5e, 0xe3dbce, 0xdc9764, 'circlet', .41, .41),
    Dress('Raven', 0x24203b, 0x592a70, 0xc69957, 0x281917, 0xd89060, 'torc', .37),
    Dress('Sharee', 0x075644, 0x143d34, 0xffba36, 0x241612, 0x99522c, 'plumes', .52),
    Dress('Lo Pan', 0xa91216, 0x195355, 0xfcd250, 0x1d1414, 0xca7645, 'mandarin', .26, .29),
    Dress('Jafar', 0xe0bc80, 0xa43e11, 0xffcc65, 0x351c15, 0xc16b39, 'turban', .27, .16),
    Dress('Oberic', 0x155544, 0x91370e, 0xe1ac59, 0x974117, 0xe3a36b, 'antlers', .32, .3),
    Dress('Rjak', 0x291640, 0x692571, 0xc89970, 0x322436, 0xebd497, 'cowl', .0),
    Dress("Sss'ra", 0x126159, 0x25311c, 0xf3b844, 0x51652d, 0x849a42, 'dragon', .0),
    Dress('Tauron', 0xa41313, 0x512528, 0xf3ad3c, 0xa1431e, 0xab5228, 'volcanic', .43, .20),
    Dress('Freya', 0xbbdaf4, 0x34619b, 0xe5efff, 0xfaf5df, 0xf6b698, 'ice', .58),
    Dress('Horus', 0x254690, 0x175363, 0xffbd42, 0x1a1318, 0x934626, 'nemes', 0.),
    Dress('Ariel', 0xffdfb1, 0xe1a047, 0xffd157, 0xe7bc67, 0xf5ab84, 'rays', .55),
    Dress('Tlaloc', 0x117573, 0x913f22, 0xe4aa4b, 0x251718, 0xb5582e, 'plumes', .34),
    Dress('Kali', 0xab1830, 0x641431, 0xffab39, 0x31181a, 0x9c4f28, 'veil', .61),
)


def rgb(n):
    return tuple(((n >> i & 255)/255)**2.2 for i in (16, 8, 0))


def velvet(name, c):
    return surface(name, rgb(c), .57, .08, sheen=.14, grain=62., depth=.002, bruise=.67)


class Costume:
    def __init__(self, dress):
        self.pattern = d = dress
        self.outer = velvet(d.name, d.velvet)
        self.inner = velvet('Damask', d.lining)
        self.skin = surface('Skin', rgb(d.skin), .55, grain=38, depth=.00051)
        self.metal = surface('Crown', rgb(d.metal), .28, .86, grain=77, depth=.00081)
        self.gimp = surface('Gold thread', rgb(d.metal), .44, .66, grain=181, depth=.00048)
        self.gem = surface('Star sapphires', (.021, .165, .43), .136, .38, glow=.21)
        self.dark = surface('Shadow', (.004, .002, .006))
        self.coats = [surface('Hair', tuple(c*k for c in rgb(d.hair)), .51,
                              grain=292, depth=.00044, sheen=.19) for k in (.42, .75, 1., 1.26)]

    def mantle(self, body, separate=False):
        # A fluted rochet underneath a cut velvet mantle. The latter is
        # trimmed on its own surface, including the folds at the shoulder.
        profile = [(0, .422, .38, .1), (.55, .316, .277, .093),
                   (.907, .198, .189, .078), (1.09, .174, .17, .044),
                   (1.31, .228, .175, .062), (1.465, .249, .158, .047),
                   (1.547, .17, .129, .063), (1.6, .082, .076, .017)]
        if separate:
            profile = [(.999, .185, .167, .04)]+profile[3:]
        subdiv(lathe('Robe', (0, .032, 0), profile, self.outer, body, 144, 18, 3.3), 1)
        for z, dz, r, cloth in ((.986, .1, .219, self.inner), (.986, .009, .221, self.gimp),
                                (1.073, .014, .221, self.gimp), (1.05, .004, .221, self.gimp)):
            lathe('Sash', (0, .036, z), [(0, r, .209), (dz, r, .205)], cloth, body)
        for i in range(40):
            a = i*tau/40
            ellipsoid('Bead', (.22*cos(a), .035+.208*sin(a), 1.022), (.006, .006, .013),
                      self.metal, body, 10, (.38*cos(a), .38*sin(a), 0))

        def cloth(f, a, delta=0.):
            # The cut is shallow on both sides to leave the casting arm free.
            depth = max(0., sin(a))**2
            p = f*(.055+.78*depth+.17*depth**.17)
            pleat = sin(16*a+2*f)+.67*sin(11*a+5.3*f)+.18*sin(31*a-2*f)
            fold = (1.+(.03+.049*p)*pleat)
            r = .118+.125*(1.-(1.-f)**3)+.037*p+.05*p**3
            y = .131+.073*(1.-(1.-f)**3)+.062*p+.04*p**3
            return ((delta+r*fold)*cos(a), .046+(delta+y*fold)*sin(a),
                    1.58-.069*f-.69*p+.013*sin(9*a+f)*p)
        across, down = 163, 48
        def at(i):
            return -.43+i*(pi+.86)/(across-1)
        vs = [cloth(j/down, at(i)) for j in range(down+1) for i in range(across)]
        outer = thicken(subdiv(grid('Mantle', vs, across, self.outer, body, reverse=True), 1), .004)
        outer.data.materials.append(self.inner)
        for f in outer.data.polygons:
            if f.index//(across-1) >= down-6:
                f.material_index = 1
        for inset, pattern, radius in ((0., 0., .0037), (.118, 0., .0038), (.025, 0., .0013),
                                       (.099, 0., .0013), (.062, .033, .0015), (.062, -.033, .0015)):
            pts = []
            for i in range(4*(across-1)+1):
                a = at(i*.25)
                pts.append(cloth(1.-inset+pattern*cos(36*a), a, .0048))
            cord('Twisted hem', pts, radius, self.gimp, body, sides=1, res=1)
        for a in (.38, .45, 1.41, 1.49, 1.65, 1.73, 2.68, 2.75):
            cord('Mantle seam', [cloth(i/64, a, .005) for i in range(57)],
                 .0027, self.gimp, body)
        for i in range(4):
            r = .174 + i*.011
            collar = [(0, .126, .137), (.016, r, .17), (.059, r+.01, .176),
                      (.062, r, .17), (.069, .096, .12)]
            y = .055+.011*i
            z = 1.475-.025*i
            lathe('Cowl', (0, y, z), collar, self.inner, body, n=84).rotation_euler.x = -.25
            cord('Collar braid', [((r+.01)*cos(a), y+.186*sin(a), z+.05-.045*sin(a))
                                 for a in (tau*k/96 for k in range(97))], .0047, self.gimp, body)
        ellipsoid('Seal', (.002, .264, 1.335), (.063, .026, .08), self.metal, body, 44)
        ellipsoid('Inlay', (.002, .284, 1.335), (.038, .014, .053), self.gem, body, 28)
        for i in range(24):
            a = tau*i/24
            ellipsoid('Pearl', (.05*cos(a), .279, 1.335+.065*sin(a)), (.006,)*3, self.gimp, body, 10)

    def hair(self, head, front=False):
        length = self.pattern.length
        if not length:
            return
        rnd = Random(4513+self.pattern.velvet)
        # Curls grow from the crown, clear the cowl and hang behind it.
        ellipsoid('Hair mass', (0, .038, .041), (.108, .107, .12), self.coats[0], head)
        paths = [[] for _ in self.coats]
        # The hairline sits over the diadem at the temples. Comb separate
        # locks over the crown so a change of angle never reveals a seam.
        for side in (-1, 1):
            for j in range(140):
                u = rnd.uniform(0, 1)
                thick = rnd.uniform(.74, 1.27)
                y = rnd.uniform(-.011, .003)
                x = side*u
                line = [(x*.093, -.101+y+.044*u*u, .066+.012*cos(3*u), .61),
                        (x*.12, -.063+y, .158-.072*u*u, 1.18),
                        (x*.107, .012+y, .187-.076*u*u, 1.44),
                        (x*.109, .118+y, .166-.092*u*u, 1.37),
                        (x*.085, .167+y, .056-.077*u*u, .67),
                        (x*.116, .175+y, -.062, .05)]
                paths[rnd.randrange(4)].append([(a,b,c,r*thick) for a,b,c,r in line])
        for k in range(76):
            a = -.22+(pi+.44)*(k+rnd.random())/76
            phase = rnd.uniform(0, tau)
            depth = rnd.uniform(-.01, .019)
            hanging = length*rnd.uniform(.73, 1.16)
            for j in range(9):
                w = rnd.uniform(-.019, .019)
                y = depth+rnd.uniform(-.006, .006)
                path = []
                for i in range(24):
                    f = i/23
                    t = min(1., f/.354)
                    tail = max(0., (f-.354)/.646)
                    curl = sin(tail*10+phase)
                    angle = a+.12*curl+.25*(1-t)
                    r = (.112+y)*sin(t*pi*.5)+.021*tail
                    x = r*cos(angle)+w+.013*tail*curl
                    fall = .095*min(1.,tail*2)**1.45
                    py = .038+.011*cos(t*pi*.5)+r*sin(angle)+fall*(.52+.64*sin(a))
                    pz = .025+(.136+y)*cos(t*pi*.5)-hanging*tail
                    path.append((x,py,pz,(.94+.13*sin(phase+f*8.))*(1.-tail**4)+.015))
                paths[rnd.randrange(4)].append(path if j else [(x,y,z,r*4) for x,y,z,r in path])
        for coat, locks in zip(self.coats, paths):
            strands('Locks', locks, .0025, coat, head, sides=1, res=2)
        if self.pattern.beard and not front:
            for j in range(2):
                paths = []
                for i in range(91):
                    f = (i+rnd.random())/91
                    x = .069*cos(pi*f)
                    y = -.109*sin(pi*f)
                    z = -.017-.059*sin(pi*f)
                    l = self.pattern.beard*rnd.uniform(.65,1.07)
                    paths.append([(x,y,z,.6),(x*1.2,y-.034,z-.036,1.1),
                                  (x*1.31, y-.058, z-l*.41,.9),
                                  (x*.88+.014*sin(i),y-.123,z-l*.77,.51),
                                  (x*.55,y-.134,z-l,.027)])
                for side in (-1, 1):
                    for i in range(40):
                        f = rnd.uniform(-.01,.01)
                        paths.append([(0,-.119,-.052+f,1.), (.023*side,-.125,-.052+f,1.),
                                      (.051*side,-.106,-.065+f, .77),
                                      (.058*side,-.121,-.148+f,.074)])
                strands('Beard', paths,.0041, self.coats[1+2*j], head, sides=1)

    def face(self, base, body, front=False):
        head = link('Head', pos=(0., -.048, 1.729), parent=body)
        head.scale = (1.09,)*3
        d = self.pattern
        if d.crown == 'dragon':
            headpiece(head, self)
            return head
        v, faces, _ = template(base, BASE_HEAD)
        v = v-[0., -.044, .308]
        if front:
            from reaction import features
            features(self, head, v, faces)
        else:
            # Draw the brow and nose of the profile out of the shadow.
            v[:, 1] -= .008*(v[:, 1] < -.106)
            subdiv(mesh('Head', v, faces, self.skin, head), 1)
            for side in (-1,1):
                ellipsoid('Eye', (.033*side,-.084,.001), (.014,.012,.007), self.dark, head, 16)
                arc = [(.015,-.107,.011), (.04,-.101,.019),(.066,-.078,.016)]
                cord('Brow',[(side*x,y,z) for x,y,z in arc], .006,self.coats[0],head)
        self.hair(head, front)
        # Keep the gems small enough to catch a highlight in profile.
        lathe('Diadem', (0, .01, .05), [(0,.116,.124),(.028,.121,.126),(.034,.116,.12)],
              self.metal, head, 72)
        for i in range(14):
            a = tau*i/14
            ellipsoid('Set stone', (.119*cos(a),.01+.129*sin(a),.067),(.011,)*3,
                      self.gem, head,16)
        regalia(head,self)
        return head
