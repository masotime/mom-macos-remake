"""Layered feather vanes for the fitted costumes and Tlaloc's headdress."""
from math import cos, sin, pi
from random import Random

import numpy as np

from blocking import FPS
from brocade import fabric_mesh
from craft import cord, link, strands


def vane(root, fabric, rib, rng, length, width, draped, *, arch=.351, reverse=False):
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
    relief = .0009 if reverse else -.0009
    cord('Shaft',[(x,y+relief,z,1.-.84*i/45.) for i,(x,y,z) in enumerate(pts[:,4])],
         width*.049,rib,root,sides=1,res=1)
    # Fine diagonal barbs catch a different specular than the vane.
    barbs = []
    for j in range(6,44):
        for s in (-1,1):
            barb = pts[j,4+s*np.arange(5)]+(0.,relief,0.)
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

    def shoulders(self, figure, pectoral):
        """The quetzal drops hang from swivel fittings below the ears.

        Tip each one over the leading shoulder and beads as the wearer
        turns. The feathers are layered on a common backing and the
        socket stays pinned to the red enamel throughout the gesture.
        """
        from mathutils import Euler, Matrix
        from scipy.ndimage import gaussian_filter1d
        from scipy.spatial import ConvexHull
        scale = self.head.scale.x
        level = np.linspace(1.286, 1.714, 98)
        y = figure.neutral[:, 1]
        z = figure.neutral[:, 2]
        for side, (root, turns) in zip((-1, 1), self.drops):
            # Evaluate the rim at each tier. A clavicle can reach the
            # short inner tips between two widely spaced outer blades.
            points = []
            for pivot in root.children:
                vane = next(ob for ob in pivot.children if ob.type == 'MESH')
                axis = np.asarray(pivot.rotation_euler.to_matrix())
                v = np.array([p.co for p in vane.data.vertices])
                points.append(v@axis.T+np.array(pivot.location))
            rim = scale*np.vstack([blade[ConvexHull(blade).vertices] for blade in points])
            use = (z>1.292)&(side*figure.neutral[:,0]>.018)&(y<.089)
            stops, angles = [], []
            for n, (p, pose) in enumerate(zip(self.take.poses, figure.poses)):
                neck, eye, spin, _ = p.matrices()
                pivot = neck@(scale*np.array(root.location))+eye
                body = (figure.frames[n,use]-pose.origin)@pose.spin
                body = body[(side*body[:,0]<.163)&(body[:,2]<1.556)]
                jewels = pectoral.frames[n]
                # A wide lower vane can reach a stone just inside the
                # nominal edge of the fringe. Fade support across the
                # inner stones instead of dropping one mid-turn.
                inset = np.maximum(.052-side*jewels[:, 0], 0.)
                reach = pectoral.radius+.0031-47.*inset**2
                def leading(v, k):
                    return np.max(-v[:,1]+k-27.*(level[:,None]-v[:,2])**2, axis=1)
                support = np.maximum(leading(body, .0024), leading(jewels, reach))
                # The socket is set beside the temple. At this height
                # the posts straddle the head instead of passing over it.
                support[level > 1.582] = -.14
                swing, roll, yaw = turns[n]
                roll = -side*.057+.28*roll
                axes = Euler((0.,roll,.24*yaw)).to_matrix()
                blade = rim@np.array(axes).T
                # Search just the free degree of swing about the post.
                # In the bow, gravity already pulls it away from the neck.
                desired = -.318*p.spine.x+.103*(swing+p.neck.x+p.spine.x)
                low, high = -.176, 1.102
                for _ in range(12):
                    a = (low+high)*.5
                    depth = pivot[1]+cos(a)*blade[:,1]+sin(a)*blade[:,2]
                    height = pivot[2]-sin(a)*blade[:,1]+cos(a)*blade[:,2]
                    if (depth+np.interp(height, level, support) > 0.).any():
                        low = a
                    else:
                        high = a
                stops.append(high)
                angles.append((neck, axes, desired))
            soft = gaussian_filter1d(stops, 1.72)
            for n, (neck, axes, desired) in enumerate(angles):
                stop = max(stops[n], soft[n])
                angle = max(stop, -desired)
                fall = Matrix.Rotation(-angle, 3, 'X')@axes
                turns[n] = (Matrix(neck.T)@fall).to_euler()
            self.take.settle(turns)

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
