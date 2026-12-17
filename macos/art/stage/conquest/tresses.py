"""Combed, articulated hair and beards for Cycles.

A groom is a set of bundles. Each bundle uses one nine-station guide
under the same 120 Hz simulation as the balcony close-up. The children
are native Cycles hair curves with tapered ends and individual kinks.
"""
from math import cos, sin, pi, tau
from random import Random

import bpy
import numpy as np
from scipy.spatial import cKDTree

from drape import unit
from craft import ellipsoid, link, mix, paint, rgb_ramp, shader_node, surface
from hairfall import guide_motion, _outside
from wardrobe import rgb


def lustre(name, color):
    m = surface(name,color,.47)
    hair = shader_node(m,'HairInfo')
    dark = tuple(max(.002,v*.085) for v in color)
    full = tuple(min(1.,v*1.27+.014) for v in color)
    varied = rgb_ramp(m,hair.outputs['Random'],[(.1,dark),(.57,tuple(.59*v for v in color)),(.92,full)])
    dye = mix(m, dark, varied, rgb_ramp(m,hair.outputs['Intercept'],
                                       [(0.,(.32,)*3),(.24,(1.,)*3),(.98,(1.,)*3)]))
    strands = shader_node(m,'BsdfHairPrincipled')
    paint(m, strands.inputs['Color'], dye)
    strands.inputs['Roughness'].default_value = .39
    strands.inputs['Radial Roughness'].default_value = .464
    strands.inputs['Random Roughness'].default_value = .18
    paint(m, m.node_tree.nodes['Material Output'].inputs['Surface'], strands.outputs[0])
    return m


class Groom:
    """Guide and child positions are head-local metres, never screen pixels."""
    samples = 37

    def __init__(self, name, parent, mat, guides, seed, count, bend, spread, radius, kink):
        rng = np.random.default_rng(seed)
        self.rest = np.asarray(guides)*.001
        self.particles = len(guides)*count
        self.comb = name in ('Waves','Beard')
        self.guides = np.repeat(np.arange(len(guides)), count)
        t = np.linspace(0.,1.,self.samples)[None,:,None]
        length = rng.uniform(.861,1.,(self.particles,1,1))
        # Preserve slower bulk waves and short ringlets when the guide turns.
        phase = rng.uniform(0.,tau,(len(guides),1,1))[self.guides]
        speed = rng.uniform(.81,1.27,(len(guides),1,1))[self.guides]
        loft = (rng.random((self.particles,1,1)) < .054)
        scatter = rng.standard_normal((self.particles,1,3))
        shift = rng.uniform(0.,tau,(self.particles,1,3))
        freq = rng.uniform(.91,1.12,(self.particles,1,1))
        wave = phase+(t*length+.012*np.sin(t*18+phase))*speed*kink
        wobble = (.44+.87*t)*bend*.001
        curl = np.concatenate((np.sin(wave),np.cos(wave),.52*np.sin(wave*1.15)),axis=2)
        pitch = freq*wave+shift
        stray = np.sin(pitch*1.7)+.32*np.sin(pitch*3.86)
        width = (.52+.61*np.sin(.91*pi*t))*spread*.001
        self.jitter = (wobble*curl+width*(scatter*.57+.249*stray)*(.73+1.34*loft)).astype(np.float32)
        self.jitter *= (.25+.75*np.minimum(1.,t*9.))
        # Tangential scatter is reduced so adjacent samples cannot invert.
        self.jitter[:,:,2] *= .54
        offsets = t*8*length
        self.stations = np.minimum(offsets.astype(int),7)
        self.phase = (offsets-self.stations).astype(np.float32)
        self.k = self.guides[:,None]
        self.i = self.stations[:,:,0]
        radius = radius*.001*rng.uniform(.52,1.44,(self.particles,1,1))
        taper = (.58+.42*np.minimum(1.,t*8.))*(1.-t**3.52)
        radius = (radius*(.013+taper)*(1.-.56*loft)).astype(np.float32)
        obj = bpy.data.hair_curves.new(name)
        obj.add_curves([self.samples]*self.particles)
        obj.materials.append(mat)
        self.curves = obj
        self.ob = link(name,obj,parent=parent)
        attr = obj.attributes.new('radius','FLOAT','POINT')
        attr.data.foreach_set('value',radius.ravel())
        self.set_guide(self.rest)

    def set_guide(self, points):
        # Analytic Catmull-Rom at a slightly different arclength for
        # each fibre. There is no random re-sampling between frames.
        p = points.astype(np.float32)
        tangent = np.gradient(p,axis=1)
        i, k, f = self.i, self.k, self.phase
        base = p[k,i]
        pos = base+(p[k,i+1]-base)*(3.-2.*f)*f*f
        pos += f*(1.-f)*((1.-f)*tangent[k,i]-f*tangent[k,i+1])
        if self.comb:
            # Transport the curl plane down the moving guide. A world- or
            # head-fixed wave can become a straight spike when caught in a gust.
            axis = unit(tangent)
            u = np.zeros_like(p)
            u[:,0,0] = 1.
            x = axis[:,0]
            u[:,0] = unit(u[:,0]-x*x[:,:1])
            for j in range(1,p.shape[1]):
                # Minimum twist parallel transport through a bend.
                a, b = axis[:,j-1], axis[:,j]
                mid = a+b
                u[:,j] = u[:,j-1]-mid*(np.sum(b*u[:,j-1],axis=1,keepdims=True)/
                                         np.maximum(1.e-6,1.+np.sum(a*b,axis=1,keepdims=True)))
            v = np.cross(axis,u)
            def interpolate(x):
                return (1.-f)*x[k,i]+f*x[k,i+1]
            pos += (interpolate(u)*self.jitter[:,:,:1]+interpolate(v)*self.jitter[:,:,1:2]
                    +interpolate(axis)*self.jitter[:,:,2:])
        else:
            pos += self.jitter
        self.curves.position_data.foreach_set('vector', pos.ravel())
        self.curves.update_tag()


def mane(c):
    """Comb over the whole crown. Let side locks sweep past the ears."""
    rnd = Random(217+c.index)
    length = c.pattern.length*1000
    for side in (-1.,1.):
        for i in range(44):
            f = (i+rnd.random())/44
            q = rnd.uniform(-1.,1.)
            a = f*1.57
            z = 11.*q
            s = side
            x = s*(103.+z)*cos(a)
            y = 22.+174.*sin(a)
            h = length*(.794+.143*q+.083*f+.11*sin(23*f))
            if f<.25 and i%3==1:
                h *= .74
            if c.index in (3,4,12):
                h *= .6
            # Resolve the part high on one side. The first few locks come
            # from the temple and loop around the ear. The rest cover the
            # crown in successively longer waves over the nape.
            lift = 6.*sin(38*f+side)
            short = max(0.,1.-f*5.)
            start = (s*(31.*short-3.)-6.,-8.+94.*f,68.+37.*sin(f*pi*.43)-18.*short)
            roll = (s*(37.+22*short), -9.+126.*f,91.+35.*sin(f*pi*.88)-35.*short+lift)
            upper = (s*89.*cos(a*.83),12.+167.*sin(a),71.+z+32.*f-47.*short)
            # Keep the temple open, especially when an ear carries jewelry.
            next_lock = (x+13*s,y+26.,24.+z+25.*f-32.*short)
            yield [start,roll,upper,next_lock,
                   (x*1.37,y+54.+z,-.191*h-7.),
                   (x*1.62,y+76.+z,-.39*h+.6*z),
                   (x*1.84,y+97.,-.636*h+z),
                   (x*1.97,y+129.,-.796*h+z),
                   (x*2.03,y+146.,-h+z)]
        for j in range(12):
            f = (j+rnd.random())/12.
            q = 11.*cos(34*f+side)
            y = 20+94*f
            h = length*(.478+.3*f+.081*side+.09*sin(j*3.4))
            yield [(side*61.,y,49.+q),(side*77.,y,36.+q),
                   (side*(89.+q),y,-3.),(side*102.,y+18.,-46.),
                   (side*116.,y+12.,-64.+q),(side*(169+q),y+23.,-.41*h),
                   (side*197.,y+26.,-.61*h),(side*230.,y+41.,-.79*h),
                   (side*246.,y+55.,-h)]
        # On each side the shorter curls follow the line of the ear
        # instead of taking the full force of the air on the nape.
        for i in range(15):
            h = length*(.618+.106*cos(i*1.641))
            x = side*(105.+7.*sin(1.72*i))
            y = 34.+i*3.21
            yield [(x*.73,y,47.),(x*.87,y-4.,21.),(x*.92,y+8.,-4.),
                   (x*1.043,y+21.,-19.),(x*1.37,y+41.,-51.),
                   (x*1.69,y+14.,-.591*h),(x*1.928,y+41.,-.72*h),
                   (x*2.34,y+39.,-.85*h),(x*2.55,y+19.,-h)]
        # Cover the part itself with locks combed back over the skull.
        for i in range(9):
            x = side*(.5+i*4.)
            q = 7.*sin(3.*i)
            yield [(x,-12.,63.),(1.23*x,-7.,88.+q),(1.69*x,71.,139.+q),
                   (x*1.741,162.,94.+q),(1.68*x,202.,26.),(x*2.04,232.,-64.),
                   (2.11*x,286.,-115.),(x*2.5,326.,-189.),(x*2.53,362.,-length*.814+q)]


def whiskers(c,look):
    rnd = Random(137+c.index)
    thin = c.index == 3
    length = c.pattern.beard*853.
    for k in range(45):
        u = ((k+rnd.random())/22.5-1.)*(.52 if thin else 1.)
        f = abs(u)
        x = 66.*u
        z = -85.+41*f*f+rnd.uniform(-4.,4.)
        y = look(x,z)
        h = length*rnd.uniform(.774,1.)*(1.-.077*f*f)
        extra = rnd.uniform(-12.,10.)
        # Cheek locks fill the space below the moustache. A shorter
        # fringe is interleaved with the long locks on the chin.
        if k%5==1:
            h *= .63
        scale = .71 if thin else 1.
        yield [(x,y+2.,z),
               (x*1.014,y-9.,z-10.),
               (x*.992,y-14.+extra*.34,z-21.),
               (x*1.036,y-18.+extra*.54,z-34.),
               (x*1.23,y-31.+extra,z-38.-h*.114),
               (x*1.33,-96.+extra+36*f,z-26.-h*.287),
               (x*1.33*scale,-106.+extra+31*f,z-h*.555),
               (x*scale,-112.+extra+31*f,z-h*.753),
               (x*1.07*scale,-127.+1.74*extra+22*f,z-h)]


def moustache(look):
    for side in (-1.,1.):
        for k in range(12):
            d = k*.595
            yield [(side*2.,look(side*2.,-57.-d),-57.-d),
                   (side*8.,-39.-d,-56.-d), (side*17.,-38.-d,-56.-d),
                   (side*25.,-35.-d,-59.-d),(side*31.,-32.-d,-66.-d),
                   (side*37.,-28.-d,-77.-d),(side*39.,-23.-d,-84.-d),
                   (side*44.,-19.-d,-93.-d),(side*43.,-21.-d,-106.-d)]


def root_weights(stubble, muscles):
    """Follow the five nearest moving skin vertices at each beard root."""
    def points(key):
        v = np.empty((len(key.data),3), np.float32)
        key.data.foreach_get('co',v.ravel())
        return v
    head = points(muscles['open'].relative_key)
    dist,idx = cKDTree(head).query(stubble.rest[:,0],5)
    weights = 1./(.000006+dist**2)
    weights /= weights.sum(axis=1,keepdims=True)
    return {name: np.sum((points(muscles[name])-head)[idx]*weights[:,:,None],axis=1)[:,None,:]
            for name in ('open','wide','round','sneer','seal')}


class Tresses:
    def __init__(self, head, take, c, look, muscles):
        self.bundles = []
        self.whiskers = []
        if not c.pattern.length:
            return
        color = rgb(c.pattern.hair)
        mat = lustre('Dressed hair',color)
        beard = (lustre('Silver',(.992,.864,.696)) if c.index==0 else mat)
        self.take = take
        self.scale = head.scale.x
        curl = {0:16.7,1:12.,2:13.,3:4.,4:6.,5:17.,8:16.,9:16.,11:19.,12:6.,13:13.}[c.index]
        # Fill only the inside of the groom, below the moving surface.
        scalp = surface('Scalp',tuple(t*.21 for t in color),.76)
        ellipsoid('Scalp',(0,.081,.043),(.083,.093,.075),scalp,head,n=44)
        back = Groom('Waves',head,mat,list(mane(c)),146+c.index,45,curl,10.27,.574,34.9 if curl>12. else 23.)
        self.prepare(back,False)
        if c.pattern.beard:
            hair = Groom('Beard',head,beard,list(whiskers(c,look)),91+c.index,60,
                         curl*.889,6.73,.567,28.)
            self.prepare(hair,True)
            upper = Groom('Moustache',head,beard,list(moustache(look)),87,31,1.71,3.29,.57,9.)
            self.whiskers = [(ob,root_weights(ob,muscles)) for ob in (hair,upper)]

    def prepare(self, groom, front):
        take = self.take
        def collide(points, shoulders):
            x,y,z = points.transpose(2,0,1)
            if front:
                # Rest against the sloping front of the embroidered cloak.
                depth = np.clip((1.612-z)/.103,0.,1.)
                y[:] = np.minimum(y,-.083-.157*depth+.052*np.minimum(1.,(x/.18)**2))
            else:
                _outside(points,(0.,.082,1.455),(.208,.175,.104),4)
                _outside(points,shoulders,(.125,.126,.081),2)
                depth = np.clip((1.6-z)/.202,0.,1.)
                y[:] = np.maximum(y,-.031+.232*depth-.121*np.minimum(1.,(x/.302)**2))

        # Same four pinned scalp handles and 120 Hz length constraints as
        # the close-up. A short, clumped beard is stiffer than head hair.
        def matrices(t):
            return take.place(t).matrices()
        def breeze(t, exposure, phase):
            # Air pressure levels off behind the shield at impact.
            raw = take.place(max(0.,t)).gust
            gust = raw/(1.+.069*raw)
            out = np.zeros((len(phase), len(exposure),3))
            out[:,:,0] = exposure*(-(1.28 if take.role=='study' else .66)*gust+1.64*np.sin(4.71*t+phase)+.32*cos(1.6*t))
            out[:,:,1] = exposure*((2.45 if take.role=='study' else 1.4)*gust+1.23*np.cos(4.13*t+phase))
            out[:,:,2] = exposure*((1.511 if take.role=='study' else .51)*gust+.55*np.sin(4.37*t+phase))
            return out*(.15 if front else 1.)
        frames = guide_motion(groom.rest*self.scale,take.count,matrices,contacts=collide,
                               breeze=breeze,stiffness=1.64 if front else .76,
                               drag_rate=10.54 if front else 8.4)
        frames /= self.scale
        frames[:,:,:4] = groom.rest[None,:,:4]
        # At the limit of the bow the collar may be closer than the
        # guide's contact radius. Preserve length and let the roots pass
        # inside the satin instead of stretching hair to meet the collar.
        lengths = np.linalg.norm(np.diff(groom.rest,axis=1),axis=2,keepdims=True)
        for k in range(4,9):
            origin = frames[:,:,k-1]
            frames[:,:,k] = origin+unit(frames[:,:,k]-origin)*lengths[:,k-1]
        self.bundles.append((groom,frames))

    def pose(self,n,muscles):
        if self.bundles:
            ob, frames = self.bundles[0]
            ob.set_guide(frames[n])
        for i,(ob,weights) in enumerate(self.whiskers):
            d = sum(muscles[k].value*shift for k,shift in weights.items())
            follow = np.array([1.,1.,1.,1.,.94,.76,.52,.23,.08]) if i==0 else 1.
            ob.set_guide((self.bundles[1][1][n] if i==0 else ob.rest)+d*np.asarray(follow).reshape(1,-1,1))
