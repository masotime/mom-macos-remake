"""Neck joint for the portraits and the two non-human head rigs."""
from math import tau

import numpy as np
from mathutils import Vector

from brocade import fit
from craft import grid, link, subdiv
from wardrobe import STANDING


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
        elif self.c.index == 7:
            w *= 1.073
        angle = t*np.pi
        slender = self.take.role == 'vision' and self.c.index in (2,9,11,13)
        if slender:
            w *= .925
        width = (.066+.022*(1.-t)**4)*w
        s = np.where(np.sin(a)<0.,1.,0.)
        # Sternocleidomastoid follows from below the ear to the clavicle.
        neck = .0054*np.exp(-((np.abs(np.cos(a))-.36-.527*t)/.15)**2)*s*np.sin(angle)
        x = (width+neck)*np.cos(a)
        y = (.071+.013*(1.-t)**3+neck)*np.sin(a)
        if slender:
            y *= .938
        start = np.array((0.,.011,1.499))
        if self.c.index in STANDING:
            start = np.array((0.,.018,1.445))
            x *= .76+.34*t*(2.-t)
            y *= .7+.38*t*(2.-t)
        top = np.asarray(p.eyes()+p.neck.to_matrix()@Vector((0.,.071,-.067)))
        if self.c.index in (2,11,13):
            enter = np.minimum(1., t/.57)
            x *= .49+.51*enter
            y *= .47+.53*enter
        if self.c.index==9 and self.take.role=='vision':
            # Keep the front of the throat behind the cheek through
            # the three-quarter turn. The collar still fits at the base.
            x *= 1.-.151*t**2
            y *= 1.-.264*t**1.5
            top[1] += .015
        if self.c.index==7:
            # The scaled neck rises through the rigid opening. Leave
            # clearance to slide inside the gold when the muzzle bows.
            x *= .916+.119*t
            y *= .909+.079*t
            top[2]+=.067
        center = start+(top-start)*t[...,None]
        offset = np.stack((x,y,np.zeros_like(x)),axis=2)
        offset += (offset@np.asarray(p.neck.to_matrix()).T-offset)*t[...,None]**2
        return (center+offset).reshape((-1,3))

    def pose(self,n):
        fit(self.neck,self.points(n))


class Lead:
    def __init__(self,body,take,c,library):
        head = self.head = link(c.pattern.name+' gaze',parent=body)
        self.take = take
        self.hair = self.drape = self.throat = None
        if c.index == 7:
            from drake import Crest
            self.creature = Crest(head,c,take)
            self.throat = Throat(body,c,take,c.skin)
        elif c.index == 6:
            from ossuary import Lich
            self.creature = Lich(head,c,take,library)
        else:
            raise ValueError(c.index)

    def pose(self,n):
        p = self.take.poses[n]
        self.head.rotation_euler = p.neck
        self.head.location = p.eyes()
        if self.throat:
            self.head.location.z += .065
            self.throat.pose(n)
        self.creature.pose(n)
