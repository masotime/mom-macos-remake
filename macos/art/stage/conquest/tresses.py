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
                 *, silver=False, close=False, ritual=False, study=False, reverse=False, book=False, loose=False):
        rng = np.random.default_rng(seed)
        self.rest = np.asarray(guides)*.001
        if close and silver and name=='Waves':
            high = np.maximum(0.,self.rest[:,:,2]-.069)
            self.rest[:,:,2] -= high*.293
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
        self.crest = self.beard_s = None
        if silver and name=='Waves':
            # The widest bunched waves start at the temples. Neighbouring
            # hairs retain common curvature all the way to the highlighted tips.
            swell = np.sin(t*21.+phase)+.43*np.sin(t*15.18+phase*.487)
            self.jitter[:,:,0:1] += (.006+.014*t)*swell
            self.jitter *= (.384+.256*t) if ritual else (.314+.238*t)
            # Expose soft S-shaped waves along the silhouette. Keep
            # neighbouring hairs close to the same comb path.
            family = np.sin(np.floor(self.guides[:,None,None]/5.)*1.31)
            curls = 29.41*t+.985*family+(.584 if ritual else .329)*phase
            self.jitter[:,:,1:2] += (.007+.01*t)*np.cos(curls)
            self.jitter[:,:,:1] += (.006+.008*t)*np.sin(curls)
            # Wave crests follow scalp distance. At the ends the locks
            # have already met the shoulders and peel into the breeze.
            length_along = self.distance(t)
            shift = .29*phase+self.rest[self.guides,:1,2:]*13.5
            angle = 58.44*length_along+.565*shift+.39*np.sin(19.46*length_along)
            self.crest = (.0185 if ritual else .0196)*np.sin(angle)*np.minimum(1.,t*2.49)**1.437
            if reverse:
                # The view over the caster's shoulder is nearly tangent to
                # the curl. Avoid bands of identical highlights by keeping
                # phase and diameter per lock, not per horizontal course.
                arc = self.distance(t)
                group = self.guides[:,None,None]
                turning = (42.+5.1*family+6.7*speed)*arc + .422*phase + 1.281*family+1.21*np.sin(group*.185)
                bend = .017*np.minimum(1., t*2.71)**1.26
                self.crest = .30*self.crest+.38*bend*np.sin(turning)
                self.crest *= 1.-.44*np.maximum(0.,1.-3.16*t)
                self.jitter *= .72
                self.jitter[:,:,:1] += bend*np.sin(turning+.233*np.sin(group*.213))
                self.jitter[:,:,1:2] += bend*np.cos(turning)
                self.jitter += width*(.108*stray+.172*scatter)
            if close or study:
                crown = np.clip((self.rest[self.guides,:1,2:]-.036)/.041,0.,1.)
                self.crest *= 1.-(.854 if study else .86)*crown
                self.jitter *= 1.-.327*crown
                if close:
                    self.crest += .004*np.sin(53.*length_along+.17*phase)*np.minimum(1.,t*2.1)
                    self.crest += t*.009*np.sin(35.46*t-.163*phase)
                    self.jitter[:,:,1:2] += .005*t*np.cos(54.3*length_along+.19*phase)
                    self.jitter += width*(.096*stray+.094*scatter)
                if study:
                    self.crest += .011*np.sin(49.*length_along+.232*phase)*np.minimum(1.,t*1.7)
                    self.crest *= 1.-.49*crown*(1.-t)
                    self.crest += .014*t*np.sin(32.43*t-.311*phase)
                    self.jitter *= .77
                    self.crest *= .853+.228*t
                    if book:
                        self.crest *= .649+.219*t
                        k = self.guides[:,None,None]
                        ripple = 79.*length_along+.318*phase+.59*np.sin(k*.22)
                        strength = .00561*np.minimum(1.,t*2.76)**2
                        self.jitter[:,:,:1] += strength*np.sin(ripple)
                        self.jitter[:,:,1:2] += strength*np.cos(ripple)
                        self.jitter += width*(.043*stray+.053*scatter)
                        self.jitter *= .863
                        self.crest += .005*(.4+t)*np.sin(62.71*length_along+.093*phase)
                    self.crest += .0093*np.sin(72.*length_along+family*.29+phase*.27)*t**.94
                    self.jitter[:,:,1:2] += .013*t*np.cos(65.3*length_along+.268*phase)
                self.jitter += width*(.105*stray+.125*scatter) if book else width*(.172*stray+.163*scatter)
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
        if silver and name=='Beard':
            # Vary the pitch by lock rather than imposing the same curls
            # on the short hair of the cheek and the long silver beard.
            root = np.abs(self.rest[self.guides,:1,0:1])
            side = np.clip((root-.025)/.031,0.,1.)
            self.jitter *= (.327+.327*t-.095*side)
            twist = .17*phase+.71*np.sin(6.97*t)+29.17*t+2.137*np.sin(self.guides[:,None,None]*.413)
            sway = (.01+.022*t)*(1.-.616*side)
            if close:
                sway *= .589
                twist += t*(phase*1.9-4.91)+1.33*np.sin(15.*t+phase)
                self.jitter *= .842
                self.jitter += width*(.181*stray+.219*scatter)
                helix = self.distance(t)*72.+.136*phase+.37*side+2.91*np.sin(self.guides[:,None,None]*.185)
                curve = (.006+.011*t)*np.minimum(1.,t*3.4)*(1.-.34*side)
                self.crest = curve*.49*np.cos(helix-.08)
                self.jitter[:,:,:1] += curve*.71*np.sin(helix)
                self.jitter[:,:,1:2] += curve*.78*np.cos(helix)
            if ritual:
                # Shape smaller, tighter cheek curls and longer ringlets
                # at the tip under the much brighter grazing light.
                sway = (.00444+.00991*t)*(1.-.427*side)
                twist = .213*phase+5.55*np.sin(self.guides[:,None,None]*.316)+31.77*t
                self.jitter *= .495
                self.jitter += width*(.141*stray+.136*scatter)
                distance = self.distance(t)
                loop = 82.3*distance+phase*.135+side*1.03
                gate = np.minimum(1.,t*1.98)**1.5*(1.-.27*side)
                if study:
                    # Cluster neighbouring root guides to keep separate
                    # waves visible at the size of the game viewport.
                    lock = np.floor(self.guides[:,None,None]/7.)
                    width *= .7
                    gate *= .417+.778*t
                    self.jitter *= .654
                    loop = 76.2*distance+phase*.154+np.sin(lock*.588)*1.44+side*.19+.69*np.sin(31.7*distance+.13*phase)
                    gate = (.24+.804*gate)*np.minimum(1.,t*4.29)*(1.-.442*side)
                    sway *= .581
                self.jitter[:,:,1:2] += .009*gate*np.sin(loop)
                self.jitter[:,:,:1] += .0082*gate*np.cos(loop+.34*t)
                self.crest = .0123*np.sin(loop+.34)*gate
                self.beard_s = .0182*np.cos(loop+.79)*gate
                self.beard_c = .022*np.sin(loop+.79)*gate
                if study:
                    self.crest *= .335
                    self.beard_s *= .987
                    self.beard_c *= 1.09
                    self.jitter += .163*width*stray
                    # Separate locks along the cheek from free strands at the chin.
                    lock = self.guides[:,None,None]//5.
                    helix = distance*84.+lock*1.95+.091*phase
                    amplitude = (.005+.013*t)*gate
                    self.beard_c = .624*self.beard_c+amplitude*np.sin(helix)
                    self.beard_s = .43*self.beard_s+amplitude*np.cos(helix)
                    self.crest = .53*self.crest+amplitude*.21*np.sin(helix+.38)
                    self.jitter *= .602+.32*side
                    if book:
                        # Vary the wave at the scale of small locks. Keep a
                        # quiet undercoat behind loose silver curls.
                        cluster = self.guides[:,None,None]
                        outer = (cluster%3==1)
                        strand = np.clip(distance*14.,0.,1.)
                        fig = (distance*(68.21+11.23*np.cos(.57*cluster))+.226*phase+side*.547
                               +1.61*np.sin(.29*cluster)+.56*np.sin(43.1*distance))
                        strength = (.0085+.0068*t)*strand*(1.-.33*side)*(.68+.66*outer)
                        self.beard_s = .733*self.beard_s + .84*strength*np.cos(fig)
                        self.beard_c = .342*self.beard_c + .811*strength*np.sin(fig+.216*np.cos(cluster))
                        self.crest *= .43
                        self.jitter *= .752
                        self.jitter += width*(.089*stray+.117*scatter)*strand
                        sway *= .842
                        # Keep the silhouette taper but break up a flat rim.
                        self.jitter[:,:,2:] -= .009*side*strand*t**.6
            self.jitter[:,:,:1] += sway*np.cos(twist)
            self.jitter[:,:,1:2] += sway*np.sin(twist)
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
        if self.beard_s is not None:
            pos[:,:,:1] += .754*self.beard_c
            pos[:,:,1:2] -= .852*self.beard_s
            pos[:,:,2:] += .119*self.beard_c
        self.curves.position_data.foreach_set('vector', pos.ravel())
        self.curves.update_tag()


def silver():
    """The elder's hair is swept back, with lighter curls crossing the pinna.

    The first four knots comb around the skull, with the line below the
    diadem open all the way to the ear. Longer locks relax over the cape.
    """
    rnd = Random(217)
    for s in (-1.,1.):
        # Undercoat from the part to the temple. In the raised chin
        # view we see underneath the longer sweeps, behind the diadem.
        for i in range(53):
            a = (i+rnd.random())/53.
            h = 88.-55.*a**1.91
            x = s*79.*a
            yield [(x*.941,-19.+61.*a*a,h-13.),
                   (x,-8.+55.*a*a,h+2.),
                   (x+.006*s,8.+59.*a*a,h+12.),
                   (x*1.05+s*11.,35.+53.*a*a,h+14.),
                   (x*1.1+s*17.,79.+33.*a*a,h+3.),
                   (x*1.18+s*24.,118.+22.*a*a,h-21.),
                   (x*1.28+s*31.,179.+33.*a*a,h-38.),
                   (x*1.38+s*34.,213.+41.*a*a,h-76.),
                   (x*1.43+s*38.,245.+41.*a*a,h-110.)]
        for i in range(58):
            # Part, crown and nape. The outer courses follow the circlet.
            t = (i+rnd.random())/58.
            a = t*pi*.5
            b = sin(a)
            side = cos(a)
            q = rnd.uniform(-1.,1.)
            wave = sin(3.*i)*6.
            x = s*(99.+q*9.)*side
            y = 85.+109.*b
            h = 313.+65.*q+31.*b+wave*1.82
            yield [(s*(13.*side-5.),-6.+90.*t,71.+34.*b),
                   (s*(46.*side-2.),11.+119.*t,87.+32.*b+wave),
                   (x*.91,36.+144.*b,73.+9.*b+wave),
                   (x*1.07,y+5.,52.-35.*b+wave),
                   (x*1.29,y+63.,14.-71.*b+wave),
                   (x*1.47,y+82.+31.*q,-.318*h+wave),
                   (x*1.72,y+138.+11.*q,-.561*h),
                   (x*1.92,y+172.+11.*q,-.794*h+wave),
                   (x*2.,y+216.+17.*q,-h)]
        for i in range(18):
            q = rnd.uniform(-1.,1.)
            x = s*(3.+1.81*i)
            yield [(x*.94,-11.,58.+3.*q),(x*.71,-9.+8.*q,87.+9.*q),
                   (x*1.29,26.,108.+10*q),(x*1.83,116.,112.+12.*q),
                   (x*2.2,182.,41.+8.*q),(x*2.44,233.,-42.),
                   (x*3.51,272.,-128.),(x*3.18,338.,-185.),(x*3.39,392.,-268.+51.*q)]
        for i in range(45):
            # Feather from the temple to the back. Stagger lock ends so
            # the under-layer peeks through during a change of direction.
            f = (i+rnd.random())/45.
            q = rnd.uniform(-1.,1.)
            z = -29.+81.*f+q*6.
            h = 217.+61.*q+22.*f
            x = s*(92.+6.*q)
            y = 12.+34.*f
            yield [(x*.67,y+4.,z+14.),(x*.854,y+8.,z+13.),
                   (x*1.124,y+42.,z+11.),(x*1.251,y+94.,z+13.),
                   (x*1.326,y+154.,z-4.37),
                   (x*1.636,y+205.+q*16.,z-.238*h),
                   (x*1.993,y+219.+13.*q,z-.554*h),
                   (x*2.167,y+286.+13.*q,z-.881*h),
                   (x*2.24,y+371.+11.*q,z-h)]
        # Soft layers from the sideburn to the nape fill the light gap
        # under the ear when the head tilts into the column.
        for j in range(29):
            f = (j+.5)/29.
            x = s*(61.+5.*sin(j*.46))
            y = 43.+49.*f
            h = 153.+23.*sin(j*2.1)
            yield [(x*.793,y,12.),(x*.973,y+1.,-1.),
                   (x*1.08,y+5.,-28.),(x*1.197,y+11.,-48.),
                   (x*1.254,y+24.,-86.),(x*1.33,y+34.,-95.),
                   (x*1.414,y+48.,-112.),(x*1.654,y+66.,-131.),
                   (x*1.76,y+84.,-h)]
        for i in range(13):
            # Fine, relatively still locks under the moving top layer.
            q = rnd.uniform(-1.,1.)
            y = 97.+87.*i/13.
            x = (87.+12.*q)*s
            h = rnd.uniform(272.,365.)
            yield [(x*.53,y,42.),(x*.812,y,23.),(x,y+8.,-3.),
                   (x*1.31,y+31.,-43.),(x*1.46,y+48.,-.274*h),
                   (x*1.67,y+52.,-.416*h),(x*1.941,y+76.,-.68*h),
                   (x*2.08,y+111.,-.837*h),(x*2.366,y+143.,-h)]


def mane(c):
    """Comb over the whole crown. Let side locks sweep past the ears."""
    if c.index==0:
        yield from silver()
        return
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


def chin(roots,look):
    """Shorter overlapping curls under the lower lip and along the jaw."""
    rng = Random(684)
    for j in range(42):
        x = -53.+106.*(j+rng.random())/42.
        side = abs(x/53.)
        z = -81.+20.*side**2 + rng.uniform(-5.,5.)
        y = look(x,z)
        length = rng.uniform(94.,247.)
        extra = rng.uniform(-8.,11.)
        roots.append([(x*(1.+.427*p+.285*sin(pi*p)),
                        y+1.-7.*sin(2.71*p)-(9.+extra)*p,
                        z-p*length) for p in np.linspace(0.,1.,9)])
    return roots


def whiskers(c,look,ritual=False,close=False):
    rnd = Random(137+c.index)
    thin = c.index == 3
    length = c.pattern.beard*(919. if c.index==0 else 861.)
    for k in range(45):
        u = ((k+rnd.random())/22.5-1.)*(.52 if thin else 1.)
        f = abs(u)
        x = (54. if c.index==0 else 66.)*u
        z = -88.+(33. if c.index==0 else 37.)*f*f+rnd.uniform(-4.,4.)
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
        scale = .71 if thin else 1.071 if c.index==0 else 1.04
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
                h = 117.+53.*sin(a*4.1)+19.*sin(j*2.137)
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
            h = (75.+43.*t) * (1.36 if c.index==0 else 1.)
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
            if close:
                # Brush across the upper lip before turning along the fold.
                if not silver:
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
                shift = 5.1*sin(k*2.19)+1.7*sin(k*5.91*side)
                yield [(side*1.,look(side,-53.-d),-53.-d),
                       (side*4.,-37.-d,-56.-d),
                       (side*11.,-42.-d+shift,-62.-d),
                       (side*17.,-44.-d+shift,-64.-d+.34*shift),
                       (side*23.,-45.-d,-67.-d+.67*shift),
                       (side*31.,-42.-d,-72.-d+.91*shift),
                       (side*37.,-41.-d+shift,-79.-d+shift),
                       (side*41.,-38.-d+shift,-88.-d+shift),
                       (side*46.,-36.-d,-105.-d+shift)]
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
        base = (.331,.263,.272) if study else (.569,.514,.496)
        mat = lustre('Silver',base) if c.index==0 else lustre('Dressed hair',color)
        silver = (.628,.493,.437) if take.role=='study' and c.index==0 else (.565,.447,.329) if study else (.781,.587,.428) if take.ritual else (.856,.703,.586) if take.role=='vision' else (1.,.82,.69)
        beard = lustre('Silver',silver) if c.index==0 else mat
        if c.index==3:
            tone = (.129,.098,.083) if take.role=='vision' else (.232,.188,.159)
            beard = lustre('Salt and pepper',tone)
        self.take = take
        self.merlin = c.index == 0
        self.ritual = self.merlin and take.ritual
        book = self.merlin and take.role=='study'
        self.scale = head.scale.x
        curl = {0:16.91,1:12.,2:13.,3:4.,4:6.,5:17.,8:16.,9:16.,11:19.,12:6.,13:13.}[c.index]
        # Fill only the inside of the groom, below the moving surface.
        scalp = surface('Scalp',tuple(t*.21 for t in color),.76)
        ellipsoid('Scalp',(0,.081,.043),(.083,.093,.075),scalp,head,n=44)
        groom = pinned if c.index in (2,3,4,12,13) else mane
        close = take.role == 'vision'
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
        back = Groom('Waves',head,mat,guides,146+c.index,88 if c.index==0 else 112 if take.ritual else 56,curl,7.9 if c.index==0 else 8.43,
                     .154 if study else .14 if self.ritual else .135 if c.index==0 else .294 if take.ritual else .477,
                     29. if self.merlin else 31.9 if curl>12. else 23.,
                     silver=c.index==0,close=close,ritual=self.ritual,study=study,book=book,reverse=take.role=='cast',loose=take.ritual and c.index in (1,5,8,9,11))
        self.prepare(back,False)
        if c.pattern.beard:
            roots = list(whiskers(c,look,self.ritual,close)) + list(cheeks(c,look,close))
            if book:
                roots = chin(roots,look)
            hair = Groom('Beard',head,beard,roots,91+c.index,85 if book else 112 if c.index==0 else 72,
                         curl*(.539 if c.index in (5,8) else .826 if c.index==0 else .799),6.42,
                         .127 if book else .131 if self.ritual else .157 if c.index==0 else .26 if close else .439,
                         24.78 if self.ritual else 21.41 if c.index==0 else 9.16 if close else 17.,
                         silver=c.index==0,close=close,ritual=self.ritual,study=study,book=book)
            self.prepare(hair,True)
            upper = Groom('Moustache',head,beard,list(moustache(look,close,self.merlin)),87,37,2.53,4.77,.273 if close else .434 if self.ritual else .518,9.)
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
                wisps = Groom('Cheek down',head,beard,roots,501+c.index,10,2.68,3.1,.093,4.63,
                              close=True)
                jaw.append(wisps)
            self.whiskers = [(ob,root_weights(ob,muscles)) for ob in jaw]

    def prepare(self, groom, front):
        take = self.take
        def collide(points, shoulders):
            x,y,z = points.transpose(2,0,1)
            if front:
                # Rest against the sloping front of the embroidered cloak.
                depth = np.clip((1.612-z)/.103,0.,1.)
                y[:] = np.minimum(y,-.082-.151*depth+.051*np.minimum(1.,(x/.18)**2))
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
