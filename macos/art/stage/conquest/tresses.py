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
from craft import link, mix, paint, rgb_ramp, shader_node, surface
from hairfall import guide_motion, _outside
from wardrobe import rgb


def lustre(name, color):
    m = surface(name,color,.47)
    hair = shader_node(m,'HairInfo')
    dark = tuple(max(.002,v*(.134 if name=='Silver' else .081)) for v in color)
    full = tuple(min(1.,v*1.27+.014) for v in color)
    varied = rgb_ramp(m,hair.outputs['Random'],[(.1,dark),(.57,tuple(.59*v for v in color)),(.92,full)])
    if name=='Pearl':
        # Oberic's white waves carry a cool highlight at the crest, even
        # where the bronze of the crown cuts off the direct key light.
        dark = (.38, .359, .434)
        varied = rgb_ramp(m, hair.outputs['Random'], [(.056, (.205, .156, .171)),
                          (.227, (.749, .693, .722)), (.481, (.941, .926, .957)),
                          (.893, (1., .998, .991))])
    dye = mix(m, dark, varied, rgb_ramp(m,hair.outputs['Intercept'],
                                       [(0.,(.32,)*3),(.24,(1.,)*3),(.98,(1.,)*3)]))
    strands = shader_node(m,'BsdfHairPrincipled')
    paint(m, strands.inputs['Color'], dye)
    if name == 'Jet':
        strands.inputs['IOR'].default_value = 1.183
    strands.inputs['Roughness'].default_value = .39
    strands.inputs['Radial Roughness'].default_value = .464
    strands.inputs['Random Roughness'].default_value = .18
    paint(m, m.node_tree.nodes['Material Output'].inputs['Surface'], strands.outputs[0])
    return m


class Curl:
    """Flex a dressed wave without unrolling it into a straight lock.

    One damped world-space response per side. The combed shape already
    includes its own weight on an upright head, so only the new tilt of
    gravity and the lag behind the moving root bend the lower arc.
    """
    def __init__(self, take, rest, scale, softness, face=None):
        from regalia import spring

        self.rest = rest
        clearance = self.contact(face) if face is not None else None
        self.delta = np.diff(rest, axis=1)
        self.length = np.linalg.norm(self.delta, axis=2, keepdims=True)
        self.weight = np.clip((np.linspace(0., 1., len(self.delta[0]))-.29)/.71, 0., 1.)**.64
        _, self.side = np.unique(np.sign(rest[:, -1, 0]), return_inverse=True)
        anchors = np.array([rest[self.side == side, -1].mean(axis=0)
                            for side in range(self.side.max()+1)])*scale
        world, basis = [], []
        for pose in take.poses:
            neck, eye, body, feet = pose.matrices()
            basis.append(body@neck)
            world.append((anchors@neck.T+eye)@body.T+feet)
        world, basis = np.asarray(world), np.asarray(basis)
        lag = (spring(take, world, 116./softness, 15.)-world)@basis
        down = -basis[:, 2:3]
        lean = (.62*down+lag/.024)*softness
        tilt = .089*np.tanh(lean[:, :, :2]/.089)
        # Limit recoil as the actor changes direction on impact.
        tilt = spring(take, tilt, 385., 34.)
        self.turn = np.stack((tilt[:, :, 1], -tilt[:, :, 0],
                              np.zeros(tilt.shape[:2])), axis=2)
        self.limit = None
        if clearance is not None:
            # Each bend moves its endpoint at most length × angle.
            # Limit the whole curl together instead of stopping just
            # its last point when the tip would cross the skin.
            arm = np.cumsum(self.length[:, 3:, 0]*self.weight[None, 3:], axis=1)
            self.limit = np.min(clearance/arm, axis=1, keepdims=True)

    def contact(self, face):
        # Rest each wave on the outside of the cheek and ear. Then
        # measure in the direction of the closest skin, which may be
        # much nearer than the scalp along a radius through the skull.
        free = self.rest[:, 4:]
        centre = np.array([0., 76., 22.])
        margin = np.empty(free.shape[:2])
        for j, row in enumerate(free):
            for k, pt in enumerate(row):
                ray = unit(pt*1000.-centre)
                hit = face.ray_cast(centre+190.*ray, -ray)[0]
                if hit is not None:
                    d = np.dot(pt*1000.-hit, ray)
                    pt += ray*max(0., 4.2-d)*.001
                hit, normal, _, gap = face.find_nearest(pt*1000.)
                if gap < 3.5:
                    pt += (3.5-gap)*.001*np.asarray(normal)
                    gap = face.find_nearest(pt*1000.)[3]
                margin[j, k] = max(0., gap-1.35)*.001
        return margin

    def points(self, n):
        # Rotate the tangents progressively, keeping each segment's
        # exact length. The first three guide spans stay on the scalp.
        turn = self.turn[n, self.side]
        if self.limit is not None:
            angle = np.linalg.norm(turn, axis=1, keepdims=True)
            turn *= self.limit/np.maximum(1.e-9, (self.limit**4+angle**4)**.25)
        axis = turn[:, None]*self.weight[None, :, None]
        bend = self.delta+np.cross(axis, self.delta)
        points = self.rest.copy()
        points[:, 1:] = self.rest[:, :1]+np.cumsum(self.length*unit(bend), axis=1)
        return points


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
            self.jitter[:,:,:1] += (.0012 if name=='Beard' else .0114)*fall*ripple
            self.jitter[:,:,1:2] += (.003 if name=='Beard' else .0069)*fall*np.cos(49.*arc+.41*phase)
        if loose and name=='Waves':
            arc = self.distance(t)
            group = self.guides[:,None,None]
            turn = (65.+4.*np.sin(.43*group))*arc+.45*phase+.86*np.sin(.31*group)
            curl = (.0039+.006*t)*np.clip((t-.193)/.563, 0., 1.)**1.62
            self.crest = curl*np.sin(turn)*.711
            self.jitter *= .728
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

    shoulder = None

    def set_guide(self, points):
        if self.shoulder:
            points = self.shoulder.drape(points, self.front, self.allowance)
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
        if self.shoulder:
            pos = self.shoulder.drape(pos, self.front[self.guides], .0057, fibres=True)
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


def at_temples(look):
    """Short comb under the parted silver hair, sweeping back above the ear."""
    rng = np.random.default_rng(28)
    for s in (-1., 1.):
        for i in range(177):
            a = .907+.991*rng.random()
            z = 20.+rng.random()*49.
            seed = rng.normal(0., 1.37)
            guide = []
            for t in np.linspace(0., 1., 9):
                h = a+t*.686
                el = (z-22.+8.1*sin(t*pi)-28.*t*t)/99.
                ray = unit(np.array([s*81.*sin(h), -96.*cos(h), 96.*el]))
                hit = look.bvh.ray_cast((0., 76., 22.), ray)[0]
                rise = -1.4+8.7*min(1., t*3.)+seed*t
                guide.append(np.asarray(hit)+ray*rise)
            yield guide


def elder_beard(look, length, *, speaking=False):
    """The moustache flows into a compact mass, broad at the cheekbones."""
    rng = Random(137)
    for i in range(124):
        s = (i+rng.random())/62.-1.
        x = s*62.
        f = abs(s)
        z = -72.+21.*f*f+rng.uniform(-9.,7.)
        outset = z
        if speaking:
            # Clear the lower lip at the corners of the reply. Preserve
            # the higher roots on the cheeks and the length of the tip.
            z -= 14.82*np.exp(-(x/24.3)**4)
        # Carry the raised or lowered root smoothly into the outer curls.
        drop = outset-z
        y = look(x,z)
        # A ray can pass through parted lips and hit the back of the
        # skull. Plant that guide just below the lower lip instead.
        if abs(x)<26. and y>0.:
            z -= 8.
            y = look(x,z)
        d = rng.uniform(-9.,11.)
        end = length*(1.-.37*f**3)*rng.uniform(.92,1.06)
        if i%4==0:
            end *= .68
        yield [(x,y+1.,z),
               (x*.996,y-8.,z-8.),
               (x*1.04,y-15.+.23*d,z-17.),
               (x*1.03,-44.+52.*f*f+d,z-30.+.23*drop),
               (x*1.04,-49.+42.*f*f+d,-102.+13.*f-.75*drop),
               (x*.98,-59.+38.*f*f+d,-125.+9.*f-.28*drop),
               (x*.823,-61.+27.*f*f+d,-(88.+end*.321)),
               (x*.627,-65.+23.*f*f+d,-(47.+end*.684)),
               (x*.411,-69.+21.*f*f+d,-end)]


def cheeks(look):
    """Curve Merlin's sideburns into his beard."""
    for s in (-1.,1.):
        # Stagger the shorter whiskers below the ear and comb them
        # toward the jaw. Their roots deform with the cheek.
        for j in range(23):
            a = j/22.
            # Stay on the cheek. A ray grazing the jaw can pass the
            # cheek altogether and root the outer tuft on the earlobe.
            x = s*(57.1+13.2*a)
            z = -41.+22.*a+3.*cos(j*2.43)
            y = look(x,z)
            h = 97.+34.*sin(a*4.1)+13.*sin(j*2.137)
            yield [(x*(.984+.104*sin(p*pi)-.187*p*p)+s*4.*p,
                    y+.7+5.*p-2.*sin(2.84*p)-46.*p**2,z-h*p)
                   for p in np.linspace(0.,1.,9)]
        for i in range(13):
            t = i/13.
            x = (55.+15.1*t)*s
            z = -21.-28.*(1.-t)+6.*cos(1.72*i)
            z -= 3.-4*t
            x += s*.61
            y = look(x,z)
            h = (75.+43.*t)*1.18
            yield [(x*(1.+.113*sin(p*pi)-.34*p*p),
                    y+1.-(28.+.47*y)*p-(13.+7.*t)*sin(p*2.54),z-h*p)
                   for p in np.linspace(0.,1.,9)]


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
    names = ('open', 'wide', 'round', 'sneer', 'seal')
    if 'corners' in muscles:
        names += ('corners',)
    return {name: np.sum((points(muscles[name])-head)[idx]*weights[:,:,None],axis=1)[:,None,:]
            for name in names}


class Tresses:
    def __init__(self, head, take, c, look, muscles, *, speaking=False):
        self.bundles = []
        self.whiskers = []
        if not c.pattern.length:
            return
        color = rgb(c.pattern.hair)
        study = take.role in ('study','summon') and c.index==0
        base = (.207,.184,.201) if study else (.192,.17,.189)
        mat = lustre('Silver',base) if c.index==0 else lustre('Dressed hair',color)
        silver = (.776,.75,.739) if study else (.952,.931,.902)
        if c.index==0 and take.role=='vision':
            silver = (.777,.731,.71)
        beard = lustre('Silver',silver) if c.index==0 else mat
        self.take = take
        self.merlin = c.index == 0
        self.freya = c.index == 9
        self.ritual = self.merlin and take.ritual
        book = self.merlin and take.role=='study'
        self.scale = head.scale.x
        curl = 6.124 if self.freya else 3.71
        close = take.role == 'vision'
        if self.freya:
            from freya import forelocks, hang, waves
            guides = list(waves(look, c.pattern.length*1000))
            # Turn the long back locks down beyond the trapezius.
            for i, guide in enumerate(guides):
                for k in range(5, 9):
                    x, y, z = guide[k]
                    taper = ((k-4.)*.25)**1.58
                    x *= 1.-.111*taper
                    y -= taper*(18.+.163*max(.0, y-101.))
                    z -= taper*(36.+15.*cos(.77*i))
                    guide[k] = x, y, z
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
                            x *= 1.+.027*sin(3.74*k-.21*(abs(x)-90.))
                        if k<3 and abs(x)<6.:
                            x *= .38
                        guide[k] = (x,y,z)
                mat = lustre('Ash', (.179, .155, .166))
            # Carry the back courses over the shoulder. Give them
            # enough spare length to turn down after the scapula,
            # staggering the ends so they fall in separate waves.
            for i, guide in enumerate(guides):
                if guide[3][1] < 71.:
                    continue
                extra = 42.+11.*sin(.71*i)+7.*sin(2.31*i)
                for k in range(5, 9):
                    x, y, z = guide[k]
                    f = ((k-4)/4.)**1.48
                    guide[k] = x-5.*np.sign(x)*f, y-18.*f, z-extra*f
            # Comb the front curtains outward at the cheek, then lay
            # them over the shoulder instead of over the ends of the beard.
            for guide in guides:
                for k in range(4, 9):
                    x, y, z = guide[k]
                    if y < 74. and abs(x) > 53.:
                        flare = np.clip((-z+11.)/91., 0., 1.)
                        y += 8.+7.*flare
                        x += np.sign(x)*flare*(9.+6.*np.cos(z*.052))
                        guide[k] = (x, y, z)
        else:
            raise ValueError(f'Missing hairstyle for {c.pattern.name}')
        back = Groom('Waves', head, mat, guides, 146+c.index, 88, curl,
                     6.2 if self.merlin else 8.43,
                     .147 if self.freya else .154 if study else .14 if self.ritual else .135,
                     29. if self.merlin else 20.46, silver=self.merlin, loose=self.freya)
        self.prepare(back, False)
        if self.freya:
            short = Groom('Waves', head, mat, list(forelocks()), 729, 43, 2.64,
                          4.02, .114, 16.2)
            curl = Curl(take, short.rest, self.scale, 1.18, look.bvh)
            self.bundles.insert(0, (short, hang(take, curl)))
        if self.merlin:
            from portrait import whiskers
            Groom('Temple comb', head, mat, list(at_temples(look)), 151, 25, .92, 2.36, .108, 10.)

            roots = list(elder_beard(look, c.pattern.beard*1000, speaking=speaking))
            if close:
                # Bring the front of the beard up to the moustache.
                # The last stations taper inside the round aperture.
                depth = (0., 3., 6., 8., 7., 6., 5., 4., 1.)
                for guide in roots:
                    for k,(x,y,z) in enumerate(guide):
                        guide[k] = (x*1.023,y-depth[k]*(1.-.37*abs(x)/62.),z+.099*max(0.,-z-96.))
            roots.extend(cheeks(look))
            # The short hair at the sides hugs the jaw. Start the long
            # locks under the chin. Give the tip a definite central fall.
            for guide in roots:
                for k in range(1, 9):
                    x, y, z = guide[k]
                    u = np.clip((-z-29.)/86., 0., 1.)*min(.99, k*.328)
                    x *= 1.-u*(.084+.087*k/8.)
                    if k > 3:
                        y += np.clip((k-3.)/4., 0., 1.)*9.
                    guide[k] = (x, y, z)
            hair = Groom('Beard', head, beard, roots, 91, 85 if book else 112,
                         curl*.69, 5.4, .127 if book else .131 if self.ritual else .157,
                         24.78 if self.ritual else 21.41, silver=True)
            self.prepare(hair, True)
            self.flare = None
            if speaking:
                guides, self.flare = whiskers.speaking(look)
                # The chamber looks straight on. Bring the bottom tuft
                # up to meet the lower lip in the head-on view.
                for guide in guides[:231]:
                    guide[:, 2] += np.linspace(2.84, 0., 9)
                    guide[0, 1] = look(guide[0, 0], guide[0, 2])+.9
            else:
                guides = np.asarray(list(whiskers.moustache(look, close, True)))
                # The beard drops back to the jaw when the wizard tips
                # his head. Let the ends of each wing follow its curve.
                q = np.linspace(0., 1., 9)
                guides[231:, :, 1] += q*(13.7+3.8*np.sin(pi*q))
                guides[231:, :, 2] -= 5.34*q**2
                guides[231:, :, 0] *= 1.-.062*q
            # The small tuft under the mouth runs into the living
            # beard. Attach its ends to the long guides below the jaw
            # rather than leaving a flat shelf in front of the chin.
            q = np.linspace(0., 1., 9)
            guides[:231, :, 1] += 8.2*q
            guides[:231, :, 0] *= 1.-.281*q**2
            guides[:231, :, 2] += 11.6*np.sin(np.arange(231)[:, None]*2.83)*q**2
            longest = np.flatnonzero(hair.rest[:124, -1, 2] < -.18)
            tip = .001*guides[:231, -1, 0]
            self.jaw = longest[np.abs(tip[:, None]-hair.rest[longest, 5, 0]).argmin(axis=1)]
            upper = Groom('Moustache', head, lustre('Upper lip • pearl', (.946,.832,.743)),
                          guides, 87, 23, 1.41, 3.31, .119, 15.)
            self.whiskers = [(ob,root_weights(ob,muscles)) for ob in (hair,upper)]

    def prepare(self, groom, front):
        take = self.take
        if self.merlin and not front:
            face = (groom.rest[:, 3, 1:2] < .071)
            offset = np.sin(np.arange(len(face))[:, None]*.31)
            side_sign = np.sign(groom.rest[:, 3, :1])
        if take.index == 5 and not front:
            side = np.clip((abs(groom.rest[:, 3, 1:2])-.098)/.061, 0., 1.)
            crest = (1.-side)**2
        if take.index == 11:
            from shoulders import plait_support
            cloth = plait_support()
        def collide(points, shoulders):
            x,y,z = points.transpose(2,0,1)
            if self.merlin:
                # The close yoke narrows rapidly at the neck. Using the
                # breadth of the upper robe here holds the beard far out
                # in front when the head tips back.
                h = np.clip((1.557-z)/.166, 0., 1.)
                throat = -.094-.102*h*(1.74-.74*h)+.023*np.minimum(1., (x/.119)**2)
                if front:
                    y[:] = np.minimum(y, throat)
                else:
                    reach = np.clip((1.66-z)/.166, 0., 1.)
                    limit = .078+.033*reach+.009*offset
                    chest = np.minimum(y, throat+.015+.011*offset)
                    x_floor = np.where(face, side_sign*np.maximum(abs(x), limit), x)
                    _outside(points, (0., .045, 1.451), (.202, .138, .096), 4)
                    _outside(points, shoulders, (.112, .093, .081), 2)
                    back = .041+.147*np.clip((1.604-z)/.169, 0., 1.)
                    back -= .069*np.minimum(1., (x/.207)**2)
                    x[:] = np.where(face, x_floor, x)
                    y[:] = np.where(face, chest, np.maximum(y, back))
                return
            if front:
                # Rest against the sloping front of the chest.
                depth = np.clip((1.612-z)/.103,0.,1.)
                if take.index==5:
                    # The silver hair swings below the earlobe, then
                    # turns over the fastening on the forward shoulder.
                    q=np.clip((1.608-z)/.181,0.,1.)
                    y[:]=np.minimum(y,.041-q*(2.-q)*(.211-.073*np.minimum(1.,(x/.205)**2)))
                elif take.index==11:
                    # The braid drops almost vertically from the temple
                    # to the crossing of the two layers of the fichu.
                    q = np.clip((1.532-z)/.211, 0., 1.)
                    bust = .028+.134*q*(1.43-.43*q)
                    y[:] = np.minimum(y, -np.maximum(bust, cloth(x, z)))
                elif take.index==3:
                    # The short beard follows the silk standing collar,
                    # which is much closer to the throat than the robe.
                    y[:] = np.minimum(y,-.076-.069*depth+.016*np.minimum(1.,(x/.18)**2))
                else:
                    y[:] = np.minimum(y,-.082-.151*depth+.051*np.minimum(1.,(x/.18)**2))
            elif take.index==5:
                # The long white waves lie on the back of the cape. A
                # radial push from the shoulder centre can flip a lock
                # forward when the high collar crosses that centre.
                q=np.clip((1.626-z)/.19,0.,1.)
                behind = .027+q*(2.-q)*(.139-.035*np.minimum(1., (x/.22)**2))
                # Let the locks above the ear bridge the gap to the
                # shoulder. The final section rests on the sloping seam.
                y[:] = np.maximum(y, behind-.152*crest)
                z[:] = np.maximum(z, 1.529-.034*(y/.083)**2-.182*(1.-crest))
            else:
                if self.freya:
                    _outside(points,(0., .054, 1.438),(.182, .137, .095),4)
                    _outside(points,shoulders,(.114, .104, .079),2)
                    upper = np.clip((1.608-z)/.154, 0., 1.)
                    behind = .051+.142*upper-.073*np.minimum(1., (x/.222)**2)
                    y[:] = np.maximum(y, behind)
                    return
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
            if self.merlin:
                # The shaft and tip respond to the wearer's motion,
                # with a small amount of drag in an exposed lock.
                out = np.zeros((len(phase), len(exposure), 3))
                out[:, :, 0] = exposure*(.147*np.sin(2.38*t+phase)-.164*raw)
                out[:, :, 1] = exposure*(.108*np.cos(1.76*t+phase)+.116*raw)
                return out*(.22 if front else .35 if take.role == 'vision' else .91)
            gust = raw/(1.+.069*raw)
            out = np.zeros((len(phase), len(exposure),3))
            out[:,:,0] = exposure*(-(1.28 if take.ritual else .66)*gust+1.64*np.sin(4.71*t+phase)+.32*cos(1.6*t))
            out[:,:,1] = exposure*((2.45 if take.ritual else 1.4)*gust+1.23*np.cos(4.13*t+phase))
            out[:,:,2] = exposure*((1.338 if take.ritual else .51)*gust+.58*np.sin(4.37*t+phase))
            if self.ritual and front and take.index!=3:
                out[:,:,1] -= exposure*(2.34+3.07*gust+1.89*np.sin(phase))
                out[:,:,0] += exposure*(1.62+2.14*gust+2.69*np.cos(.33*phase))
            if self.ritual and not front:
                out[:,:,0] -= exposure*(.284+.467*gust)
                out[:,:,1] += exposure*(-.03-.03*gust)
                out[:,:,2] -= exposure*(1.011+.254*gust)
            if not front and take.ritual:
                out[:,:,0] -= exposure*(.839+.334*gust)
                out[:,:,1] += exposure*(.645+.216*gust)
                out[:,:,2] += exposure*(.155+.171*gust)
            if take.role=='summon':
                # Lower shoulders and a slower hand guide a small current
                # across the cheek, falling away after the guest arrives.
                out *= .766
            if self.freya:
                return out*(.091 if take.role == 'vision' else .37)
            if take.index == 11:
                return out*(.054 if take.role == 'vision' else .193)
            if front:
                return out*(.276 if take.index==3 else .51 if self.ritual else .254)
            return out*(.901 if take.ritual else .704)
        frames = guide_motion(groom.rest*self.scale,take.count,matrices,contacts=collide,
                               breeze=breeze,stiffness=(.636 if front else .501) if self.merlin else 1.64 if front else .76,
                               drag_rate=17.9 if self.merlin else 16.73 if self.freya or take.index == 11 else 10.54 if front else 8.4,
                               passes=10 if take.index == 11 else 5)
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
        if self.bundles and self.freya:
            for ob, frames in self.bundles:
                ob.set_guide(frames[n])
            return
        if self.bundles:
            ob, frames = self.bundles[0]
            ob.set_guide(frames[n])
        for i,(ob,weights) in enumerate(self.whiskers):
            d = sum(muscles[k].value*shift for k,shift in weights.items())
            if i:
                target = self.bundles[1][1][n, self.jaw, 5]
                offset = target-ob.rest[:231, -1]
                offset[:, 2] = 0.
                offset[:, 1] -= .0028
                d = np.broadcast_to(d, ob.rest.shape).copy()
                d[:231] += offset[:, None]*np.linspace(0., 1., 9)[None, :, None]**2
            if i and self.flare is not None:
                amount = min(.278, .038+muscles['open'].value*.62)
                d = d+.001*self.flare*amount
            follow = (np.array([1., 1., 1., .87, .73, .54, .39, .18, .06]) if i == 0 else
                      np.array([1., .97, .89, .81, .72, .651, .57, .51, .49]))
            ob.set_guide((self.bundles[1][1][n] if i==0 else ob.rest)+d*np.asarray(follow).reshape(1,-1,1))
