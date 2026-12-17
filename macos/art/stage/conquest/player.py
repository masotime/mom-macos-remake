"""Faces, gaze and head dressing for the in-game performances."""
from math import cos, sin, pi, tau
from random import Random

import numpy as np
from mathutils import Vector

from brocade import fit
from craft import cord, ellipsoid, grid, link, strands, subdiv, surface
from faces import age_lines, flesh, gauss, irises, sculpt, unit
from tresses import Tresses
from vestments import heraldry
from wardrobe import rgb


# Jaw breadth, cheek width, nose projection and downward tip, brow relief,
# eye angle and relative colour of the lower lip. Displacements in mm.
PROFILES = {
    0: (1.05, 1.06,  2.,  .2,  2., -.3, .61),
    1: (.92,  1.01,  3.,   2, 3.5,  .5, .62),
    2: (.78,  1.06, -6., -4., -3., 2.4, .34),
    3: (.89,  1.08, -4., -1.,  .3,  3., .62),
    4: (1.06, 1.02,  5.,  1.,  3.,  .9, .58),
    5: (1.09, 1.03,  1.,  1., 4.5, -.4, .65),
    8: (1.12, 1.07,  3.,  2., 4.9, .88, .58),
    9: (.74,   .99, -2., -4., -3., 1.5, .42),
    10:(.87,  1.04, -3., -3.,  .5, 2.6, .68),
    11:(.76,   .98, -3., -2., -2., 1.2, .38),
    12:(.97,  1.11, -5., -1., 1.3, 1.6, .61),
    13:(.79,  1.01,  .7, -2., -2., 2.6, .31),
}


def eye_shadow(ax,z):
    return gauss(ax,34.,18.)*gauss(z,7.+.197*(ax-33.),7.4)


def likeness(c):
    """Sculpt in the opening rig's eye coordinates before skinning the jaw."""
    jaw, cheek, projection, tip, brow, tilt, blush = PROFILES[c.index]
    soft = c.index in (2,9,11,13)
    def shape(v, neutral, flush, stubble):
        x,y,z = neutral.T
        ax = np.abs(x)
        front = unit((33-y)/38.)
        mentum = unit((-z-48)/47)*front
        high = gauss(z,-26,26)*gauss(ax,47,26)*front
        v[:,0] *= 1.+(jaw-1.)*mentum+.86*(cheek-1.)*high
        v[:,1] -= projection*gauss(ax,0.,14)*gauss(z,-28.,21.)*front
        v[:,2] -= tip*gauss(ax,0.,18.)*gauss(z,-31.,13.)*front
        v[:,1] -= brow*gauss(z,13.,13.)*gauss(ax,23.,23.)*front
        v[:,2] += tilt*gauss(ax,44.,12.)*gauss(z,0.,12.)*front
        if soft:
            # Narrow chin, short lower third and a less hollow midface.
            v[:,2] += mentum*8.
            v[:,1] -= 6.*gauss(ax,42.,17.)*gauss(z,-54.,26.)*front
            v[:,1] += 3.5*gauss(ax,4.,26.)*gauss(z,-108.,12.)*front
            v[:,0] *= 1.-.072*gauss(z,-33.,15.)*gauss(ax,0.,32.)*front
            stubble *= .147
            stubble += .54*gauss(ax,36,15.)*gauss(z,5,5.)*front
        elif c.index in (10,12):
            stubble *= .38
        stubble[:] = unit(stubble+.64*gauss(ax,32,16)*gauss(z,4,5)*front)
        if c.index in (0,3):
            # Compressed lower lid and the fold at the side of the nose.
            hollow = gauss(ax,31.,21.)*gauss(z,-11.-.14*(ax-29.),3.)*front
            smile = gauss(ax,19.-(z+47)*.272,3.92)*gauss(z,-53.,18.)*front
            cheekbone = gauss(ax,46.,17.)*gauss(z,-23.,13.)*front
            v[:,1] += 3.25*hollow+4.*smile-5.1*cheekbone
            v[:,2] += -2.6*gauss(z,12.,7.)*gauss(ax,26.,24.)*front
            socket = gauss(ax,31.,26.)*gauss(z,1.,12.)*front
            stubble[:] = unit(stubble+.477*hollow+.68*smile+.48*socket+.204*front)
        lip = gauss(ax,0.,26.)*gauss(z,-72.,8.)*front
        flush[:] = unit(flush*.61+.99*lip)
        color = rgb(c.pattern.skin)
        if c.index in (2,3,4,8,10,12,13):
            color = tuple(t*s for t,s in zip(color,(.731,.829,1.136)))
        if c.index in (1,9,11):
            color = tuple(t*s for t,s in zip(color,(.789,.872,.921)))
        lips = (color[0]*(.635 if soft else .461),color[1]*blush*.584,color[2]*blush*.89)
        # Reduce the lower third and open the top of the cheeks in the
        # young faces. Retain the eye anchors used by the blink rig.
        midface = gauss(z,-34.,37.)*front
        lipline = gauss(z,-72.,11.)*front
        jawline = gauss(z,-83.,29.)*front
        if soft:
            v[:,0] *= 1.-.106*jawline-.055*midface
            v[:,1] += 3.35*gauss(ax,0,29.)*midface
            v[:,2] += .74*gauss(ax,0,27.)*lipline+1.62*unit((-z-16)/40)*front
            v[:,1] -= (5.87 if c.index in (2,13) else 3.56)*lip
            v[:,1] -= 4.37*gauss(ax,44.,22.)*gauss(z,-28.,18.)*front
            v[:,1] += 1.71*eye_shadow(ax,z)*front
            stubble[:] = unit(stubble+.58*eye_shadow(ax,z)*front+.37*gauss(ax,34.,27.)*gauss(z,-7.,6.)*front)
        elif c.index == 1:
            # Long planes below high cheekbones and a hollow temple.
            v[:,1] += 7.58*gauss(z,-58.,18.)*gauss(ax,44.,19.)*front
            v[:,1] -= 4.97*gauss(z,-27.,14.)*gauss(ax,45.,18.)*front
            v[:,2] -= 5.7*gauss(ax,18.,17.)*gauss(z,9.,8.)*front
            v[:,0] *= 1.-.068*gauss(z,-60.,22.)*front
            stubble[:] = unit(stubble+.61*eye_shadow(ax,z)+.25*jawline)
        elif c.index == 10:
            v[:,1] -= 4.47*lip
            v[:,1] -= 1.87*gauss(ax,41.,14.)*midface
            v[:,0] *= 1.-.041*midface
        elif c.index == 12:
            v[:,1] -= 4.8*gauss(ax,53.,26.)*midface
            v[:,1] -= 3.62*lip
            v[:,0] *= 1.+.12*gauss(ax,4.,24.)*midface
            v[:,2] += 2.2*gauss(ax,40.,23.)*lipline
        elif c.index in (3,4):
            v[:,2] += 4.*gauss(ax,32.,21.)*jawline
            v[:,1] -= 4.*gauss(ax,3.,21.)*lipline
        # End the lower boundary of the head inside a flexible neck.
        # No flattened clavicles turning rigidly inside the collar.
        taper = unit((-z-116)/37.)
        v[:,0] *= 1.-.91*taper
        v[:,1] += (64.-v[:,1])*.915*taper
        v[:,2] += np.maximum(0.,-v[:,2]-130.)*.981
        return flesh(c.index in (0,3),skin=color,lips=lips)
    return shape


def eyebrows(c, head, look):
    rng = Random(901+c.index)
    soft = c.index in (2,9,11,13)
    hue = tuple(max(.015,d*.48) for d in rgb(c.pattern.hair))
    fiber = surface('Eyebrow',hue,.59)
    brow = []
    for sign in (-1,1):
        arc = link('Brow',parent=head)
        paths = []
        for i in range(101):
            t = i/101.
            h = rng.uniform(-1.,1.)
            path = []
            for j in range(5):
                k = j*.25
                x = sign*(11.+40*t+8*k)
                z = 9.+(8.1 if soft else 5.)*sin(pi*t*.85)+h*(2.4 if soft else 3.84)*(1.-.51*t)
                z += 4.*k*(1.-1.72*t)+(3. if soft else 0.)
                path.append((x*.001,(look(x,z)-1.6-.75*k)*.001,z*.001,.7*(1.-k)+.06))
            paths.append(path)
        strands('Brow hair',paths,.00091 if soft else .00184,fiber,arc,sides=0)
        brow.append(arc)
        lid = []
        for j in range(31):
            t = j/30
            x = 17.9+29.*t
            z = -1.+4.*sin(t*pi)+PROFILES[c.index][5]*t
            lid.append((x*.001*sign,min(-9.,look(x*sign,z)-1.)*.001,z*.001,.1+.91*sin(pi*t)))
        cord('Waterline',lid,.00151 if soft or c.index==10 else .00074,c.dark,head,sides=1)
        if soft or c.index in (1,10,12):
            lashes = [(x,y-.002,z+.0006,w) for x,y,z,w in lid]
            for j in range(1,10):
                x = 47.+j
                z = -1.+PROFILES[c.index][5]+j*.438
                lashes.append((x*.001*sign,(look(x*sign,z)-.79)*.001,z*.001,1.-.1*j))
            cord('Kohl',lashes,.0013,c.dark,head,sides=1)
            paths = []
            for j in range(6,31):
                x,y,z,w = lashes[j]
                l = .0032+.006*(j/30)**2
                paths.append([(x,y,z,.83),(x+.001*sign,y-.003,z,.59),
                              (x+.005*sign,y-l,z+.002,.18)])
            strands('Lashes',paths,.00051,fiber,head,sides=0)
    return brow


def diadem(head,c):
    """A pair of small gold bands meeting at the sapphire on the brow."""
    paths = []
    for i in range(3):
        paths.append([(.101*cos(a),.076+.108*sin(a),
                       .04-.013*sin(a)+.0041*i+.004*cos(4*a)) for a in np.linspace(0,tau,121)])
    strands('Crown',paths,.00257,c.metal,head,sides=2)
    heraldry(head,(0,-.036,.056),.0147,c,point=1.12,rays=6)
    for sign in (-1.,1.):
        for j in range(6):
            t = j*.124+.19
            ellipsoid('Inlay',(sign*.102*sin(t),.076-.114*cos(t),.044+.013*cos(t)+.004*cos(4*t)),
                      (.0041,)*3,c.gimp if j%2==0 else c.gem,head,n=14)


class Throat:
    """A neck spanning the gap between the jaw and the collar even in the bow."""
    def __init__(self,body,c,take,skin):
        self.take, self.c = take,c
        self.neck = subdiv(grid('Throat',self.points(0),64,skin,body,closed=True),1)

    def points(self,n):
        p = self.take.poses[n]
        a = (np.arange(64)*tau/64.)[None,:]
        t = np.linspace(0.,1.,24)[:,None]
        w = self.c.build
        if self.c.index in (2,9,11,13):
            w *= .92
        angle = t*np.pi
        width = (.066+.022*(1.-t)**4)*w
        s = np.where(np.sin(a)<0.,1.,0.)
        # Sternocleidomastoid follows from below the ear to the clavicle.
        neck = .0054*np.exp(-((np.abs(np.cos(a))-.36-.527*t)/.15)**2)*s*np.sin(angle)
        x = (width+neck)*np.cos(a)
        y = (.071+.013*(1.-t)**3+neck)*np.sin(a)
        start = np.array((0.,.011,1.499))
        top = np.asarray(p.eyes()+p.neck.to_matrix()@Vector((0.,.071,-.067)))
        center = start+(top-start)*t[...,None]
        offset = np.stack((x,y,np.zeros_like(x)),axis=2)
        offset += (offset@np.asarray(p.neck.to_matrix()).T-offset)*t[...,None]**2
        return (center+offset).reshape((-1,3))

    def pose(self,n):
        fit(self.neck,self.points(n))


class Lead:
    def __init__(self,body,take,c,library):
        head = self.head = link(c.pattern.name+' gaze',parent=body)
        self.take, self.costume = take,c
        self.elder = c.index in (0,3)
        self.muscles,self.skin,look = sculpt(library,head,self.elder,False,portrait=likeness(c))
        self.gaze = irises(head,self.elder,False,False)
        self.brows = eyebrows(c,head,look)
        if self.elder:
            age_lines(head,True,look,self.brows[0])
        # Mouth depth is inside the jaw, never pasted on the front lip.
        ellipsoid('Oral cavity',(0,-.01,-.069),(.018,.006,.009),c.dark,head)
        self.throat = Throat(body,c,take,self.skin)
        head.scale = (1.163 if c.index==0 else 1.092,)*3
        self.hair = Tresses(head,take,c,look,self.muscles)
        diadem(head,c)

    def pose(self,n):
        p = self.take.poses[n]
        self.head.rotation_euler = p.neck
        self.head.location = p.eyes()
        self.throat.pose(n)
        self.muscles['open'].value = p.breath
        self.muscles['seal'].value = max(0.,1.-p.breath*9.)
        self.muscles['anger'].value = p.frown
        self.muscles['blink'].value = min(1., p.blink)
        self.muscles['alarm'].value = min(.88,.109+1.14*p.breath)
        self.muscles['raise'].value = .64*p.breath
        for eye,brow in zip(self.gaze,self.brows):
            eye.rotation_euler.x = p.glance
            eye.rotation_euler.z = .109
            brow.location.z = -.0031*p.frown+.002*p.breath
        self.hair.pose(n,self.muscles)
