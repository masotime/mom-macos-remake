"""Layered feather vanes for the fitted costumes and Tlaloc's headdress."""
from math import cos, sin, pi
from random import Random

import numpy as np

from blocking import FPS
from brocade import fabric_mesh
from craft import cord, link, strands


def vane(root, fabric, rib, rng, length, width, draped, *, arch=.351):
    t = np.linspace(0.,1.,46)[:,None]
    v = np.linspace(-1.,1.,9)[None,:]
    run = length*t
    curve = length*((-.522 if draped else arch)*t**2+.074*np.sin(t*2.3))
    sway = width*t*t*rng.uniform(-.954,.81)
    w = (np.sin(t*pi)**.54+.006)*(1.27-.68*t)
    x = v*width*w+sway
    y = curve+width*.26*v*v*np.sin(5*t)+.073*x
    cut = np.zeros_like(x)
    for k in range(6):
        notch = rng.randint(9,40)
        i = rng.choice((-1.,1.))
        cut[notch] += .64*(np.maximum(v*i,0.)**1.9)[0]
    x -= (x-sway)*cut
    z = run+width*.63*(v*v)*w*(1.-cut)
    pts = np.stack((x,y,z),axis=2)
    fabric_mesh('Vane',pts,fabric,root,closed=False,thickness=.00056)
    cord('Shaft',[(x,y-.0009,z,1.-.84*i/45.) for i,(x,y,z) in enumerate(pts[:,4])],
         width*.049,rib,root,sides=1,res=1)
    # Fine diagonal barbs catch a different specular than the vane.
    barbs = []
    for j in range(6,44):
        for s in (-1,1):
            barb = pts[j,4+s*np.arange(5)]-(0.,.0009,0.)
            barbs.append([(*p,1.-.14*k) for k,p in enumerate(barb)])
    strands('Barbs',barbs,.00032,rib,root,res=1,sides=0)


class Plumes:
    """Feather shafts pivot in their sockets against elastic resistance."""
    def __init__(self,head,take,c):
        self.tips = []
        self.rng = Random(653+c.index)
        self.response = []
        self.c = c
        self.head = head
        self.take = take
        from tlaloc import headdress
        self.drops = headdress(self)
        # The crown bears the change of head angle. The three lengths
        # respond to the angular velocity with different spring constants.
        spring = np.array([329.,249.,187.])
        turn = np.zeros(3)
        v = np.zeros_like(turn)
        for j in range(-30,4*take.count):
            time = max(0.,j/(4*FPS))
            p = take.place(time)
            tilt = p.spine.x+p.neck.x
            if j==-30:
                last = tilt
            motion = (tilt-last)*4*FPS
            pressure = -.0061*p.gust-.0074*motion-.007*sin(time*5.)
            v += ((pressure-turn)*spring-14.2*v-8.4*motion)/(4*FPS)
            turn += v/(4*FPS)
            if j>=0 and j%4==0:
                self.response.append(turn.copy())
            last = tilt
        take.settle(self.response)

    def plume(self,parent,origin,direction,tone,rib,length,width,arch=.351):
        ob = link('Quill',pos=origin,rot=direction,parent=parent)
        vane(ob,tone,rib,self.rng,length,width,False,arch=arch)
        self.tips.append((ob,direction,self.rng.randrange(3),length))

    def pose(self,n):
        bends = self.response[n]
        for root,turns in self.drops:
            root.rotation_euler = turns[n]
        for ob,(pitch,tilt,yaw),i,length in self.tips:
            delta = bends[i]*length*2.63
            # The two long flights pivot in a joint behind the ears,
            # carrying part of the head tilt while keeping their rake.
            if length>.156 and self.take.role!='vision':
                p = self.take.poses[n]
                pitch -= .774*(p.spine.x+p.neck.x)
            ob.rotation_euler = (pitch+cos(tilt)*delta,tilt,yaw+sin(tilt)*delta)
