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
    dark = tuple(max(.002,v*(.134 if name=='Silver' else .081)) for v in color)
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

    def __init__(self, name, parent, mat, guides, seed, count, bend, spread, radius, kink,
                 *, silver=False, loose=False):
        rng = np.random.default_rng(seed)
        self.rest = np.asarray(guides)*.001
        self.particles = len(guides)*count
        self.comb = name in ('Waves','Beard')
        self.guides = np.repeat(np.arange(len(guides)), count)
        t = np.linspace(0.,1.,self.samples)[None,:,None]
        length = rng.uniform(.977 if silver and name=='Waves' else .958 if silver else .861,1.,(self.particles,1,1))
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
        width = (.47+.58*np.sin(.91*pi*t))*spread*.001
        self.jitter = (wobble*curl+width*(scatter*.57+.249*stray)*(.73+1.34*loft)).astype(np.float32)
        self.crest = None
        if silver:
            # A soft bend carried along the growing hair. Keep the peak
            # sharply parted and comb the beard straight down to one point.
            arc = self.distance(t)
            ripple = np.sin(45.*arc+.27*phase+.22*np.sin(23.*arc))
            self.jitter *= .77 if name=='Beard' else .75
            if name=='Waves':
                # Flatten flyaways along the roots before the part turns.
                self.jitter *= .48+.52*np.minimum(1.,4.*t)**2
            fall = np.minimum(1., t*2.14)**2
            self.jitter[:,:,:1] += (.0012 if name=='Beard' else .008)*fall*ripple
            self.jitter[:,:,1:2] += .003*fall*np.cos(43.*arc+.41*phase)
        if loose and name=='Waves':
            arc = self.distance(t)
            group = self.guides[:,None,None]
            turn = (65.+4.*np.sin(.43*group))*arc+.45*phase+.86*np.sin(.31*group)
            curl = (.009+.0097*t)*np.minimum(1.,t*2.77)**1.47
            self.crest = curl*np.sin(turn)*1.15
            self.jitter *= .469
            self.jitter[:,:,:1] += curl*.79*np.sin(turn+.77)
            self.jitter[:,:,1:2] += curl*.77*np.cos(turn)
            self.jitter += width*(.128*stray+.177*scatter)*t
        if name=='Waves':
            # A lock retains its curl as it streams away from the temple.
            # Keep the hairs of each lock together at the exposed ends.
            self.jitter *= 1.-.144*t**2
        self.jitter *= (.081+.919*np.minimum(1.,t*5.2))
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

    def distance(self, t):
        """Distance from each hair root along the undeformed guide."""
        arc = np.linalg.norm(np.diff(self.rest,axis=1),axis=2).cumsum(axis=1)
        arc = np.pad(arc, ((0,0),(1,0)))
        segment = np.minimum((8*t[0,:,0]).astype(int),7)
        dist = arc[self.guides[:,None],segment]
        ds = np.diff(arc,axis=1)[self.guides[:,None],segment]
        return dist[:,:,None]+ds[:,:,None]*(8*t-segment[None,:,None])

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
        if self.crest is not None:
            pos[:,:,2:] += self.crest
            pos[:,:,:1] -= .786*self.crest
        self.curves.position_data.foreach_set('vector', pos.ravel())
        self.curves.update_tag()


def parted_hair(look, length):
    """Centre part, receding temples and long wavy locks over the collar.

    The two arcs over the brow meet low on the forehead. The roots are
    seated on the head scan, including the steep return by the temples.
    """
    roll = Random(217)
    for side in (-1.,1.):
        for i in range(43):
            u = (i+roll.random())/43.
            x = 68.*u
            z = 39.+35.*sin(1.12*pi*u) if u<.86 else 42.-144.*(u-.86)
            y = look(side*x,z)
            height = length*(.67+.36*roll.random())
            drift = roll.uniform(-5.,9.)
            # The first four stations stay attached to the moving head.
            yield [(side*x, y+1.7, z),
                   (side*(x+6.), y-4., z+14.-11.*u),
                   (side*(x*.79+24.), y-5.+8.*(1.-u), z+37.-37.*u),
                   (side*(x*.46+53.), y-2.+11.*(1.-u), z+30.-55.*u),
                   (side*(81.+10.*u+drift), y+6., z-12.-34.*u),
                   (side*(91.+7.*u+drift), y+7., 12.-98.*u),
                   (side*(86.+drift), y-2., -73.-63.*u),
                   (side*(101.+drift), y-34., -113.-41.*u),
                   (side*(124.+drift), y-64., -height)]
        for i in range(29):
            # Cross the part with a few short roots. The outer sections
            # still turn away from one another over the brow.
            u = (i+.12)/29.
            y = -24.+84.*u
            z = 39.+70.*sin(pi*.5*u)**.73
            k = 3.6*sin(i*1.2)
            yield [(-side*2.1,y+1.,z),
                   (side*3.,y-3.,z+23.+k),
                   (side*(24.+k),y-2.,102.+21.*u-14.*(1.-u)**3),
                   (side*(68.+k),y+7.,80.+10.*u),
                   (side*88.,y+23.,46.+k),
                   (side*86.,y+23.,-14.+k),
                   (side*(92.+k),y+17.,-67.+k),
                   (side*(102.+k),y+6.,-125.+k),
                   (side*(111.+k),y-3.,-189.+19.*u+k)]
        for i in range(81):
            # Each course starts at the centre part, from the peak all
            # the way back over the crown. Sweep across the hairline to
            # meet the nape behind the ear, without a break in profile.
            u = (i+roll.random())/81.
            v = u**1.65
            y = -19.+106.*v
            h = np.interp(y,[-19.,-10.,4.,19.,44.,78.],[42.,64.,84.,97.,107.,113.])
            k = roll.uniform(-3.,5.)
            j = roll.uniform(-6.,5.)
            height = length*roll.uniform(.72,1.06)
            yield [(side*roll.uniform(0.,2.),y+2.,h-2.),
                   (side*(8.+11.*v),y-9.,h+min(19.,130.-h)+k),
                   (side*(33.+8.*v),y-6.,104.+13.*v+k-11.*(1.-u)**4),
                   (side*(67.+12.*v),y+3.+4.*u,81.+k-14.*v),
                   (side*(88.+4.*v+j),y+12.+8.*u,26.+k),
                   (side*(98.+j),y+11.,-31.+k),
                   (side*(92.+j),y+9.,-96.+k),
                   (side*(112.+j),y+7.,-149.+k),
                   (side*(121.+j),y-24.+37.*v,-height)]
        for i in range(72):
            # Overlapping courses across the crown and behind the ears.
            u = (i+roll.random())/72.
            a = u*pi*.5
            x = side*sin(a)
            h = cos(a)
            z = 112.*h
            k = roll.uniform(-3.,12.)
            v = roll.uniform(0.,1.)
            y = 15.+39.*v+19.*u
            yield [(x*76.,y,z-9.),
                   (x*83.,y+12.,z+6.+k),
                   (x*87.,88.+27.*v,z+14.+k),
                   (x*95.,94.+(63.+v*19.)*h,z*.67+6.+k),
                   (x*98.,99.+91.*h+8.*v,27.+k),
                   (x*103.,94.+90.*h+16.*v,-39.+k),
                   (x*109.,97.+86.*h+9.*v,-96.+k),
                   (x*119.,114.+82.*h+17.*v,-151.+k),
                   (x*122.,126.+87.*h+29.*v,-length*(.72+.32*v))]


def elder_beard(look, length):
    """The moustache flows into a compact mass, broad at the cheekbones."""
    rng = Random(137)
    for i in range(124):
        s = (i+rng.random())/62.-1.
        x = s*62.
        f = abs(s)
        z = -72.+21.*f*f+rng.uniform(-9.,7.)
        y = look(x,z)
        d = rng.uniform(-9.,11.)
        end = length*(1.-.37*f**3)*rng.uniform(.92,1.06)
        if i%4==0:
            end *= .68
        yield [(x,y+1.,z),
               (x*.996,y-8.,z-8.),
               (x*1.04,y-15.+.23*d,z-17.),
               (x*1.03,-44.+52.*f*f+d,z-30.),
               (x*1.04,-49.+42.*f*f+d,-102.+13.*f),
               (x*.98,-59.+38.*f*f+d,-125.+9.*f),
               (x*.823,-61.+27.*f*f+d,-(88.+end*.321)),
               (x*.627,-65.+23.*f*f+d,-(47.+end*.684)),
               (x*.411,-69.+21.*f*f+d,-end)]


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
            if c.index in (3,4):
                h *= .6
            # Resolve the part high on one side. The first few locks come
            # from the temple and loop around the ear. The rest cover the
            # crown in successively longer waves over the nape.
            lift = 6.*sin(38*f+side)
            short = max(0.,1.-f*5.)
            start = (s*(31.*short-3.)-6.,-8.+94.*f,68.+37.*sin(f*pi*.43)-18.*short)
            roll = (s*(37.+22*short), -.5+132.*f,91.+35.*sin(f*pi*.88)-35.*short+lift)
            upper = (s*89.*cos(a*.83),19.+164.*sin(a),65.+z+32.*f-47.*short)
            # Keep the temple open, especially when an ear carries jewelry.
            next_lock = (x+19*s,y+63.,29.+z+25.*f-16.*short)
            yield [start,roll,upper,next_lock,
                   (x*1.37,y+76.+z,-.191*h-7.),
                   (x*1.62,y+92.+z,-.39*h+.6*z),
                   (x*1.84,y+97.,-.636*h+z),
                   (x*1.97,y+129.,-.796*h+z),
                   (x*2.03,y+146.,-h+z)]
        for j in range(12):
            f = (j+rnd.random())/12.
            q = 11.*cos(34*f+side)
            y = 49+118*f
            h = length*(.635+.28*f+.081*side+.09*sin(j*3.4))
            yield [(side*61.,y,49.+q),(side*77.,y,36.+q),
                   (side*(89.+q),y,-3.),(side*102.,y+18.,-46.),
                   (side*116.,y+12.,-64.+q),(side*(169+q),y+23.,-.41*h),
                   (side*197.,y+26.,-.61*h),(side*230.,y+41.,-.79*h),
                   (side*246.,y+55.,-h)]
        # On each side the shorter curls follow the line of the ear
        # instead of taking the full force of the air on the nape.
        for i in range(15):
            h = length*(.65+.106*cos(i*1.641))
            x = side*(93.+7.*sin(1.72*i))
            y = 62.+i*5.53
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


def pinned(c):
    """Hair dressed under a cap or bound up beneath a veil."""
    rng = Random(31+c.index)
    for s in (-1.,1.):
        for j in range(31):
            f = j/31
            x = s*(83.+4.*sin(67*f))
            y = 23.+132.*f
            height = 241.+rng.uniform(-68.,31.)+56.*f
            if c.index==3:
                height *= .74
                y = max(96.,y)
                x *= .741
            yield [(x*.76,y,43.), (x*.842,y+3.,28.), (x*.938,y-4.,10.),
                   (x,y,-13.), (x*.97,y+4.,-41.),
                   (x*1.218,y+13.,-65.), (x*1.677,y+31.,-height*.603),
                   (x*1.832,y+32.,-height*.726), (x*1.869,y+36.,-height)]
        if c.index in (2,13):
            for j in range(11):
                q = rng.uniform(0.,1.)
                x = s*(69.+4.*q)
                height = 113.+56.*q
                yield [(s*8.,-6.,76.+j),(.472*x,-13.,66.+7*q),
                       (x*.851,-9.,41.),(x,2.,12.),
                       (x*1.13,6.,-21.),(x*1.18,12.,-56.),
                       (x*1.22,12.,-.581*height),(x*1.39,6.,-.79*height),
                       (x*1.49,13.,-height)]


def whiskers(c,look,ritual=False,close=False):
    rnd = Random(137+c.index)
    thin = c.index == 3
    length = c.pattern.beard*861.
    for k in range(45):
        u = ((k+rnd.random())/22.5-1.)*(.52 if thin else 1.)
        f = abs(u)
        x = 66.*u
        z = -88.+37.*f*f+rnd.uniform(-4.,4.)
        y = look(x,z)
        h = length*rnd.uniform(.758,.99)*(1.-.077*f*f)
        extra = rnd.uniform(-12.,10.)
        # Cheek locks fill the space below the moustache. A shorter
        # fringe is interleaved with the long locks on the chin.
        if k%5==1:
            h *= .63
        if ritual:
            h *= .941+.076*sin(k*1.7)
            extra *= 1.32
            if k%3==0:
                h *= .769
        scale = .71 if thin else 1.04
        if c.index in (4,8,5):
            # Crop the beard at the throat, growing down the line of the
            # cheek. Hold the tips closer to the jaw for Jafar's close cut.
            h *= {4:.326,8:.426,5:.55}[c.index]
            h += 25.+22.*f
            flow = .69 if c.index!=4 else .38
            if close:
                flow *= .624
                h *= ((.942 if c.index==5 else 1.16)-.34*f)*rnd.uniform(.77,1.21)
            yield [(x*(1.+.108*sin(pi*t)-.23*t*f),
                    y+2.-flow*(22.*sin(3.*t)+t*(44.+extra)),
                    z-t*h) for t in np.linspace(0.,1.,9)]
            continue
        yield [(x,y+2.,z),
               (x*1.014,y-9.,z-10.),
               (x*.992,y-14.+extra*.34,z-21.),
               (x*1.036,y-18.+extra*.54,z-34.),
               (x*1.25,y-25.+extra,z-38.-h*.114),
               (x*1.39,-86.+extra+36*f-19*ritual,z-26.-h*.287),
               (x*1.38*scale,-97.+extra+31*f+8*ritual,z-h*.555),
               (x*scale,-103.+extra+31*f-21*ritual,z-h*.753),
               (x*1.069*scale,-112.+1.74*extra+22*f,z-h)]


def cheeks(c,look,close=False):
    """Curved sideburns meet the chin halfway down each cheek."""
    if c.index not in (4,5,8,0):
        return
    for s in (-1.,1.):
        if c.index==0:
            # Stagger the shorter whiskers below the ear and comb them
            # toward the jaw. Their roots deform with the cheek.
            for j in range(23):
                a = j/22.
                x = s*(57.1+16.7*a)
                z = -41.+22.*a+3.*cos(j*2.43)
                y = look(x,z)
                h = 97.+34.*sin(a*4.1)+13.*sin(j*2.137)
                yield [(x*(.984+.104*sin(p*pi)-.187*p*p)+s*4.*p,
                        y+.7+5.*p-2.*sin(2.84*p)-46.*p**2,z-h*p)
                       for p in np.linspace(0.,1.,9)]
        for i in range(13):
            t = i/13.
            x = (55.+17.*t)*s
            z = -21.-28.*(1.-t)+6.*cos(1.72*i)
            if c.index==0:
                z -= 3.-4*t
                x += s*.61
            y = look(x,z)
            h = (75.+43.*t) * (1.18 if c.index==0 else 1.)
            if close and c.index:
                h *= .707+.16*cos(2.93*i)
                yield [(x*(1.+.121*sin(4.*p)-.032*p*p),
                        y+1.-(7.+.248*y)*p-12.*sin(p*2.54),z-h*p)
                       for p in np.linspace(0.,1.,9)]
                continue
            yield [(x*(1.+.113*sin(p*pi)-.34*p*p),
                    y+1.-(28.+.47*y)*p-(13.+7.*t)*sin(p*2.54),z-h*p)
                   for p in np.linspace(0.,1.,9)]


def moustache(look, close=False, silver=False):
    for side in (-1.,1.):
        for k in range(19 if close else 12):
            d = k*.595
            if silver:
                u = k/(19. if close else 12.)
                v = 5.9+14.2*u if close else 18.*u
                shift = (6.5 if close else 3.9)*sin(k*2.19)+1.2*sin(k*5.91*side)
                yield [(-side*(3.4+shift*.43),look(side,-50.-v),-50.-v),
                       (side*(1.+shift*.43),-41.-v,-50.-v),
                       (side*14.,-44.-v+shift,-51.-v),
                       (side*22.,-47.-v+shift,-54.-v),
                       (side*32.,-46.-v,-59.-v),
                       (side*39.,-44.-v,-66.-v),
                       (side*45.,-43.-v+shift,-76.-v+shift),
                       (side*49.,-34.-v+shift,-94.-v+shift),
                       (side*51.,-28.-v,-123.-v+shift)]
                continue
            if close:
                # Brush across the upper lip before turning along the fold.
                shift = 3.*sin(k*2.19)
                yield [(side*1.,look(side,-53.-d),-53.-d),
                       (side*4.,-37.-d,-56.-d),
                       (side*11.,-42.-d+shift,-62.-d),
                       (side*16.,-44.-d+shift,-66.-d),
                       (side*21.,-45.-d,-68.-d),
                       (side*28.,-42.-d,-74.-d),
                       (side*34.,-41.-d+shift,-81.-d),
                       (side*39.,-38.-d+shift,-94.-d),
                       (side*45.,-36.-d,-109.-d+shift)]
                continue
            yield [(side*2.,look(side*2.,-57.-d),-57.-d),
                   (side*8.,-39.-d,-56.-d), (side*17.,-38.-d,-56.-d),
                   (side*25.,-35.-d,-59.-d),(side*33.,-33.-d,-62.-d),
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
        study = take.role in ('study','summon') and c.index==0
        base = (.319,.294,.315) if study else (.315,.288,.301)
        mat = lustre('Silver',base) if c.index==0 else lustre('Dressed hair',color)
        silver = (.776,.75,.739) if study else (.952,.931,.902)
        if c.index==0 and take.role=='vision':
            silver = (.777,.731,.71)
        beard = lustre('Silver',silver) if c.index==0 else mat
        if c.index==3:
            tone = (.129,.098,.083) if take.role=='vision' else (.232,.188,.159)
            beard = lustre('Salt and pepper',tone)
        self.take = take
        self.merlin = c.index == 0
        self.freya = c.index == 9
        self.ritual = self.merlin and take.ritual
        book = self.merlin and take.role=='study'
        self.scale = head.scale.x
        curl = {0:3.71,2:13.,3:4.,4:6.,5:17.,8:16.,9:6.124,11:19.,13:13.}[c.index]
        # Fill only the inside of the groom, below the moving surface.
        scalp = surface('Scalp',tuple(t*.21 for t in color),.76)
        if not (self.merlin or self.freya):
            ellipsoid('Scalp',(0,.081,.043),(.083,.093,.075),scalp,head,n=44)
        groom = pinned if c.index in (2,3,4,13) else mane
        close = take.role == 'vision'
        if self.freya:
            from freya import waves
            guides = list(waves(look,c.pattern.length*1000,tucked=take.role=='summon'))
            if take.role=='cast':
                # Tuck the near locks behind the ear so the eye stays
                # visible over the raised shoulder in the chamber.
                for guide in guides:
                    if guide[3][1]<8. and guide[3][0]>0.:
                        for k in range(3,len(guide)):
                            x,y,z = guide[k]
                            guide[k] = (x+10.,max(y,26.+15.*(k-3)),z)
        elif self.merlin:
            guides = list(parted_hair(look,c.pattern.length*1000))
            if close:
                # Flatten the crown a little in the portal. Keep the
                # temple roots attached to the face as the tips rise.
                for guide in guides:
                    for k,(x,y,z) in enumerate(guide):
                        if z>78.:
                            z = 78.+.623*(z-78.)
                        elif z>39. and y<0. and abs(x)<30.:
                            z += 12.6*(1.-(abs(x)/30.)**2)
                        if k>3:
                            x *= 1.+.084*sin(3.74*k-.21*(abs(x)-90.))
                        if k<3 and abs(x)<6.:
                            x *= .38
                        guide[k] = (x,y,z)
                mat = lustre('Ash',(.127,.113,.115))
        else:
            guides = list(groom(c))
        if close and c.index == 3:
            # Lo Pan's high hat covers the part. Comb individual wisps
            # past the ears with the tips tucked into the dark hair.
            for s in (-1.,1.):
                for i in range(37):
                    q = i/36.
                    h = 67.+33.*cos(4.*q)+14.*sin(36.*q)+114.*q*q
                    x, y = (71.+6.*q)*s, 5.+53.*q+3.*sin(i*1.69)
                    guides.append([(x*(.953+.137*sin(pi*p)+.125*p**3),
                                    y+10.*p+72.*p**3+13.*sin(p*4.+q*pi),
                                    41.-h*p) for p in np.linspace(0.,1.,9)])
        back = Groom('Waves',head,mat,guides,146+c.index,88 if c.index in (0,9) else 112 if take.ritual else 56,curl,7.9 if c.index==0 else 8.43,
                     .147 if self.freya else .154 if study else .14 if self.ritual else .135 if c.index==0 else .294 if take.ritual else .477,
                     29. if self.merlin else 31.9 if curl>12. else 20.46 if self.freya else 23.,
                     silver=c.index==0,loose=take.ritual and c.index in (5,8,11))
        self.prepare(back,False)
        if c.pattern.beard:
            if self.merlin:
                roots = list(elder_beard(look,c.pattern.beard*1000))
                if close:
                    # Bring the front of the beard up to the moustache.
                    # The last stations taper inside the round aperture.
                    depth = (0.,6.,15.,17.,16.,16.,13.,10.,6.)
                    for guide in roots:
                        for k,(x,y,z) in enumerate(guide):
                            guide[k] = (x*1.023,y-depth[k]*(1.-.37*abs(x)/62.),z+.099*max(0.,-z-96.))
            else:
                roots = list(whiskers(c,look,self.ritual,close))
            roots.extend(cheeks(c,look,close))
            hair = Groom('Beard',head,beard,roots,91+c.index,85 if book else 112 if c.index==0 else 72,
                         curl*(.539 if c.index in (5,8) else .826 if c.index==0 else .799),6.42,
                         .127 if book else .131 if self.ritual else .157 if c.index==0 else .26 if close else .439,
                         24.78 if self.ritual else 21.41 if c.index==0 else 9.16 if close else 17.,
                         silver=c.index==0)
            self.prepare(hair,True)
            upper = Groom('Moustache',head,beard,list(moustache(look,close,self.merlin)),87,60 if self.merlin else 37,2.53,4.77,.273 if close else .434 if self.ritual else .518,9.)
            jaw = [hair,upper]
            if close and c.index in (4,5,8):
                rng = Random(204+c.index)
                roots = []
                for sign in (-1.,1.):
                    for j in range(64):
                        u = (j+rng.uniform(-.2,.2))/64.
                        x = sign*(30.+u*38.)
                        z = -65.+u*32.+rng.uniform(-18.,9.)
                        y = look(x,z)
                        height = (26.+19.*u)*rng.uniform(.62,1.47)
                        roots.append([(x+sign*(6.*sin(t*pi)-3.*t),y+1.1-7.87*sin(t*2.6)-4.66*t,
                                        z-t*height) for t in np.linspace(0.,1.,9)])
                wisps = Groom('Cheek down',head,beard,roots,501+c.index,10,2.68,3.1,.093,4.63)
                jaw.append(wisps)
            self.whiskers = [(ob,root_weights(ob,muscles)) for ob in jaw]

    def prepare(self, groom, front):
        take = self.take
        # Separate the temple locks from the hair at the back. They fall
        # on opposite sides of the shoulder during the forward bow.
        temples = (groom.rest[:,3,1]<.075)[:,None]
        if self.freya:
            temples = (groom.rest[:,3,1]<.008)[:,None]
        def collide(points, shoulders):
            x,y,z = points.transpose(2,0,1)
            if front:
                # Rest against the sloping front of the chest.
                depth = np.clip((1.612-z)/.103,0.,1.)
                y[:] = np.minimum(y,-.082-.151*depth+.051*np.minimum(1.,(x/.18)**2))
            else:
                if self.merlin or self.freya:
                    depth = np.clip((1.622-z)/.116,0.,1.)
                    barrier = -.054-.126*depth+.048*np.minimum(1.,(x/.18)**2)
                    front_y = np.minimum(y,barrier)
                _outside(points,(0.,.082,1.455),(.208,.175,.104),4)
                _outside(points,shoulders,(.125,.126,.081),2)
                depth = np.clip((1.6-z)/.202,0.,1.)
                y[:] = np.maximum(y,-.031+.232*depth-.121*np.minimum(1.,(x/.302)**2))
                if self.merlin or self.freya:
                    y[:] = np.where(temples,front_y,y)

        # Same four pinned scalp handles and 120 Hz length constraints as
        # the close-up. A short, clumped beard is stiffer than head hair.
        def matrices(t):
            return take.place(t).matrices()
        def breeze(t, exposure, phase):
            # Air pressure levels off behind the shield at impact.
            raw = take.place(max(0.,t)).gust
            gust = raw/(1.+.069*raw)
            out = np.zeros((len(phase), len(exposure),3))
            out[:,:,0] = exposure*(-(1.28 if take.ritual else .66)*gust+1.64*np.sin(4.71*t+phase)+.32*cos(1.6*t))
            out[:,:,1] = exposure*((2.45 if take.ritual else 1.4)*gust+1.23*np.cos(4.13*t+phase))
            out[:,:,2] = exposure*((1.338 if take.ritual else .51)*gust+.58*np.sin(4.37*t+phase))
            if self.ritual and front:
                out[:,:,1] -= exposure*(2.34+3.07*gust+1.89*np.sin(phase))
                out[:,:,0] += exposure*(1.62+2.14*gust+2.69*np.cos(.33*phase))
            if self.ritual and not front:
                out[:,:,0] -= exposure*(.284+.467*gust)
                out[:,:,1] += exposure*(-.03-.03*gust)
                out[:,:,2] -= exposure*(1.011+.254*gust)
            if not front and self.merlin:
                # Long free locks share the updraft. Give the finest
                # hairs enough drag to follow their guide through the turn.
                across = np.sin(phase/2.86)
                out[:,:,1] -= exposure*(1.11+.41*gust)*np.sin(phase*.373+1.2)
                out[:,:,2] -= exposure*(.33+.214*gust)*across
            # The elevated arm exposes the chin but shelters the nape.
            if front and take.role=='study' and self.merlin:
                out[:,:,2] -= exposure*(.217+.18*gust)
                out[:,:,0] -= exposure*(.237+.111*gust)
                out[:,:,1] += exposure*(.087+.229*gust)
            if not front and take.role=='study' and self.merlin:
                out[:,:,0] += exposure*(.523+.472*gust)
                out[:,:,2] += exposure*(.094+.166*gust)
            if not front and not self.merlin and take.ritual:
                out[:,:,0] -= exposure*(.839+.334*gust)
                out[:,:,1] += exposure*(.645+.216*gust)
                out[:,:,2] += exposure*(.155+.171*gust)
            if take.role=='summon':
                # Lower shoulders and a slower hand guide a small current
                # across the cheek, falling away after the guest arrives.
                out *= .766
            if reverse:
                # A strong updraft catches the free part of the hair.
                # Once the charge falls the locks settle onto the mantle.
                out[:,:,0] += exposure*gust*(.36+.48*np.sin(phase*.521))
                out[:,:,1] += exposure*gust*(.37+.48*np.sin(phase*.241))
                out[:,:,2] += exposure*gust*(.303+.177*np.cos(phase*.502))
            if front:
                return out*(.51 if self.ritual else .254)
            return out*(.901 if take.ritual else .704)
        reverse = self.merlin and take.role=='cast' and not front
        frames = guide_motion(groom.rest*self.scale,take.count,matrices,contacts=collide,
                               breeze=breeze,stiffness=1.64 if front else .59 if reverse else .925 if self.merlin else .76,
                               drag_rate=10.54 if front else 7.39 if reverse else 9.56 if self.merlin else 8.4)
        take.settle(frames)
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
