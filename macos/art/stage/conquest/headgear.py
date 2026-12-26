"""Fitted headdresses. Only metal and the fitted part of a hat follow the skull.

The collar anchors the lower part of a drape. Its loose edges follow the same
gravity solver as the sleeves. The garment is built in eye coordinates, in
metres, then evaluated in world space while the wizard lifts or bows.
"""
from functools import lru_cache
from math import cos, sin, pi, tau
from random import Random

import numpy as np
from scipy.interpolate import CubicSpline

from blocking import FPS
from brocade import fabric_mesh, fit
from craft import block, cord, ellipsoid, grid, lathe, link, strands, subdiv, surface, thicken
from drape import suspend
from vestments import heraldry
from wardrobe import rgb


def mix(a,b,t):
    return a+(b-a)*t


class Fall:
    """Hood, veil or lappets, with a pleated arch feeding a free edge."""
    top = 16
    step = 5
    rings = 11
    cols = 121

    def __init__(self,head,take,c):
        self.c, self.take, self.scale = c, take, head.scale.x
        self.index = c.index
        # Rjak has a closed dome. Sharee and Kali's long veils are open
        # at the temples. Other variants button into the collar further back.
        self.drop, self.width, self.open = {
            2:(.58,.132,.334), 3:(.344,.089,.99), 4:(.436,.117,.36),
            6:(.386,.126,-.075), 10:(.339,.141,-.328), 13:(.564,.133,.376),
        }[self.index]
        self.u = np.linspace(-1.,1.,self.cols)[None,:]
        self.v = np.arange(1+self.step*self.rings)[:,None]/(self.step*self.rings)
        self.anchor = self.arch()
        # Simulate one in five seams and interpolate small folds on top.
        @lru_cache(maxsize=4)
        def support(t):
            pose = take.place(max(0.,t))
            r, at, spine, waist = pose.matrices()
            world = r.T@spine.T
            centre = at@spine.T+waist
            base = self.pattern(r,at,self.u[:,::5],self.v[::5])
            p = (base*self.scale)@world+centre
            return p,spine,waist

        def wind(t):
            gust = take.place(max(0.,t)).gust
            bias = 1.4 if self.index in (2,13) else .79
            force = np.array([-.76*gust,1.64*gust,.186*gust])
            return self.v[::5,:,None]*np.ones((1,self.u[:,::5].size,1))*bias*force

        def collide(t,points):
            base,spine,waist = support(t)
            f = self.v[self.step::self.step]
            # The edges are loose beyond the shoulders. Over the skull,
            # resist compression against the hard lining and the neck.
            spread = (.003+.113*f**1.73)[...,None]
            np.clip(points,base[1:]-spread,base[1:]+spread,out=points)
            local = (points-waist)@spine
            # Interpolate a shoulder hull. Keep a passage open in front of
            # each ear for the earrings. Push the hem gently over the back.
            x,y,z = local.transpose(2,0,1)
            shoulder = np.clip((1.605-z)/.23,0.,1.)
            edge = .17*shoulder+.047-.281*np.minimum(1.,(x/.288)**2)
            y[:] += .38*np.maximum(0.,edge-y)*shoulder
            points[:] = local@spine.T+waist

        disp = suspend(lambda t:support(t)[0],take.count,wind=wind,contacts=collide,drag=7.1)
        cols = CubicSpline(np.arange(0,self.cols,5),take.settle(disp),axis=2)(np.arange(self.cols))
        self.moves = CubicSpline(self.v[::5,0],cols,axis=1)(self.v[:,0]).astype(np.float32)
        self.drape = fabric_mesh('Falling silk',self.points(0),c.fabric(
            'nemes' if self.index==10 else 'veil'),head,inside=c.outer,closed=False,
            reverse=False,thickness=.0033)
        support.cache_clear()

    def arch(self):
        # A rounded hood sweeps from a central point on the brow around
        # the skull, with a small dip between two folds over each temple.
        u = self.u
        v = np.linspace(0.,1.,self.top+1)[:,None]
        deep = self.index == 6
        # The top seam runs from nape to brow. The two mirrored sides
        # meet at that seam and widen toward the level of the ears.
        b = self.pattern(np.eye(3),np.zeros(3),u,self.v[:1])[0]
        side = u**2
        # Round the back seam before it meets the shoulder rather than
        # letting the fabric make a peak behind the head on the bow.
        y = (.179-.246*side if deep else .174-(.217 if self.index==10 else .186)*side)
        z = .172-.057*side**2-.046*(1.-side)**7
        x = np.zeros_like(y)
        if self.index in (3,4,10):
            z -= .025
        peak = np.stack((x,y,z),axis=2)
        r = np.sin(v*pi*.5)
        p = mix(peak,b,r[...,None])
        p[:,:,2] = mix(z,b[:,2],1.-np.cos(v*pi*.5))
        p[:,:,1] = mix(y,b[:,1],v**1.37)+.014*np.sin(v*pi)*(1.-side*2.)
        p[:,:,0] *= 1.+.064*np.sin(pi*v)
        p[:,:,2] += .011*np.sin(18*u+v)*np.sin(pi*v)
        p[:,:,1] += .004*np.cos(27*u+v*2)*np.sin(pi*v)
        p[:,:,0] += .008*np.sin(12*u+v*4)*np.sin(pi*v)
        p[:,:,2] += .011*np.cos(6*u)**2*np.sin(pi*v)
        return p[:-1]

    def pattern(self,r,at,u,v):
        deep = self.index==6
        nemes = self.index==10
        angle = u*(pi/2-self.open+.292*np.exp(-v*9))
        x = self.width*np.sin(angle)
        y = .073+(.147 if deep else .167)*np.cos(angle)
        z = .016+.017*np.cos(pi*u)-.006*np.sin(17*u)
        z += .019*(1. if nemes else 0.)
        anchor = np.stack((x,y,z+0*v),axis=2)
        a = (anchor*self.scale)@r.T+at
        # The lower drape is supported by shoulders and collar. Interpolate
        # in body coordinates so the base can stay behind a nodding head.
        side = np.sin(1.82*u)
        wave = np.sin(29*u+.82*np.sin(v*6.1+u*11.4))+.61*np.sin(59*u-1.16*v)
        skirt = .03+.05*np.sin(.85*pi*v)+.071*v
        if nemes:
            skirt *= 1.47
        bottom = a.copy()
        bottom[:,:,0] = side*(self.width+skirt+.016*wave)
        bottom[:,:,1] = .126+.14*np.cos(pi*.81*u)+.018*wave-.049*v
        bottom[:,:,2] = 1.656-v*self.drop+.047*np.cos(8*u)*v**2
        f = np.clip(2.04*v,0.,1.)
        downward = (1.-f)*self.drop*v
        shoulder = a.copy()
        shoulder[:,:,2] -= downward+.5*f*self.drop*v
        f = f*f*(3.-2.*f)
        p = mix(shoulder,bottom,f[...,None])
        p[:,:,0] += .021*side*wave*np.sin(v*pi)
        p[:,:,1] += .017*wave*np.sin(v*pi)
        return ((p-at)@r)/self.scale

    def points(self,n):
        r,at,spine,_ = self.take.poses[n].matrices()
        garment = self.pattern(r,at,self.u,self.v)
        garment += self.moves[n]@spine@r/self.scale
        return np.concatenate((self.anchor,garment),axis=0)

    def pose(self,n):
        fit(self.drape,self.points(n))


def band(head,c,r,z,depth=None,relief=.007,offset=.072,metal=None,profile=0.):
    """Circlet fitted to the brow, with two rails and a repousse edge."""
    a = np.linspace(0.,tau,129)[None,:]
    w = np.linspace(-1.,1.,8)[:,None]
    d = depth or 1.18*r
    v = z-.012*np.cos(a)+profile*np.cos(6*a)
    x = r*np.sin(a)
    y = -d*np.cos(a)
    pts = np.stack((x*(1.-.018*w*w),offset+y*(1.-.018*w*w),v+w*relief),axis=2)
    metal = metal or c.metal
    fabric_mesh('Fillet',pts[:,:-1,:],metal,head,thickness=.0024)
    for sign in (-1.,1.):
        cord('Edge',np.stack((x,offset+y,v+sign*relief),axis=2)[0],.0024,c.gimp,head)
    return pts


def drops(parent,c,pos,kind,side):
    # Fixed stud and loose, bottom-weighted pendants.
    hook = link('Post',pos=pos,parent=parent,rot=(0.,0.,side*.774))
    pivot = link('Drop',parent=hook)
    if kind=='jade':
        ellipsoid('Disk',(0.,0.,-.016),(.037,.007,.037),c.gem,hook)
        for r in (.009,.026,.032):
            cord('Carving',[(r*cos(a),-.007,-.016+r*sin(a)) for a in np.linspace(0.,tau,40)],.0017,c.gimp,hook)
        for i in (-1,0,1):
            cord('Strings',[(i*.018,0.,-.044),(i*.019,0.,-.082)],.0028,c.metal,pivot)
            for k in (0,1):
                ellipsoid('Jade',(i*.019,0.,-.058-.019*k),(.007,.007,.0085),c.gem,pivot,n=12)
        return pivot
    ellipsoid('Stud',(0.,0.,0.),(.008,.006,.009),c.gimp,hook)
    ellipsoid('Stud stone',(0.,-.004,0.),(.006,.005,.006),c.gem,hook)
    if kind=='chain':
        cord('Mail',[(0.,0.,-.003),(0.,-.004,-.041)],.0014,c.gimp,pivot)
        for j in range(3):
            ellipsoid('Beads',(0.,-.004,-.009-.012*j),(.0044,)*3,c.metal,pivot,n=13)
        heraldry(pivot,(0,-.004,-.048),.012,c,point=1.63,rays=6)
        ellipsoid('Pendant',(0.,-.004,-.074),(.005,.005,.013),c.gem,pivot,n=14)
    elif kind=='snow':
        for k in range(6):
            twig = link('Frost',parent=pivot,pos=(0.,0.,-.034),rot=(0.,k*pi/3.,0.))
            cord('Flake',[(0.,0.,.026),(0.,0.,.0)],.0018,c.gimp,twig)
            for s in (1,-1):
                cord('Frond',[(0.,0.,.011),(s*.008,0.,.018)],.0016,c.gimp,twig)
        ellipsoid('Sapphire',(0.,-.002,-.034),(.007,)*3,c.gem,pivot,n=16)
    else:
        cord('Hoop',[(.012*cos(a),0.,-.019+.016*sin(a)) for a in np.linspace(0,tau,41)],.0028,c.gimp,pivot)
        for i in range(5):
            x,z = (i-2)*.006,-.044+.002*(i-2)**2
            ellipsoid('Pearl',(x,0.,z),(.004,.004,.011),c.gem,pivot,n=14)
    return pivot


def regent(head,c):
    """Temple-shaped diadem, inset stones and an open sun or ice crown."""
    band(head,c,.115,.061,.119,profile=.0093)
    sun = c.index==11
    length = .132 if sun else .070
    count = 24 if sun else 18
    for i,a in enumerate(np.arange(count)*tau/count):
        x,y = .114*sin(a),.072-.124*cos(a)
        h = .051+.009*cos(a*6)
        ray = link('Ray',pos=(x,y,h),parent=head,rot=(.965 if sun else .32,0.,a))
        reach = length*(1. if not i%2 else .669)*(.84+.16*cos(a))
        lathe('Blade',(0.,0.,0.),[(0.,.008,.007),(.017,.013,.011),
              (reach*.46,.007,.005),(reach,.0005,.0008)],c.metal,ray,n=18,flutes=6)
        ellipsoid('Ice' if not sun else 'Amber',(0.,-.008,.019),(.006,.008,.011),c.gem,ray,n=12)
        for sign in (-1.,1.):
            cord('Crochet',[(0.,-.008,.017),(sign*.014,-.01,.042),
                            (sign*.024,.006,.009)],.0023,c.gimp,ray)
    heraldry(head,(0.,-.055,.058),.022 if sun else .0154,c,point=1.18 if sun else 1.72,rays=9)
    if sun:
        for j in range(13):
            th = pi*j/12
            cord('Flare',[(.014*cos(th),-.057,.059+.014*sin(th),1.3),
                         (.054*cos(th),-.065,.063+.054*sin(th),.02)],.0021,c.metal,head)


def jewels(head,c,look):
    """Tiers of stones, swags, and the drop on the forehead."""
    x0,y0,z0 = (.104,.126,.071)
    band(head,c,x0,z0,y0,relief=.0056)
    for i in range(-5,6):
        t = .248*i
        x,y = (x0+.003)*sin(t),.072-(y0+.003)*cos(t)
        z = z0-.011*cos(t)+.004*sin(i*2)
        jewel = link('Temple',parent=head,pos=(x,y,z),rot=(0.,0.,t))
        ellipsoid('Setting',(0.,0.,0.),(.012,.009,.013),c.metal,jewel,n=16)
        ellipsoid('Ruby',(0.,-.007,0.),(.008,.007,.009),c.gem,jewel,n=16)
    heraldry(head,(0.,-.052,.062),.017,c,point=1.08)
    for side in (-1.,1.):
        for k in range(2):
            line = []
            for j in range(31):
                f = j/30
                t = f*1.497*side
                x,y = .098*sin(t),.079-.128*cos(t)
                z = .053+.005*f+.006*k-.023*sin(pi*f)
                line.append((x,y,z))
                if j%3==0:
                    ellipsoid('Beading',(x,y,z),(.0029,)*3,c.gimp,head,n=10)
            cord('Swag',line,.0016,c.metal,head)
    ellipsoid('Tear',(0.,-.037,.031),(.006,.006,.013),c.gem,head,n=16)
    if c.index==13 and look is not None:
        # Fit the loop to the nostril on the current sculpt. Wrap the
        # hoop behind it and lead the chain out over the cheek.
        anchor = (-.013,look(-13.,-40.)*.001,-.04)
        x,y,z = anchor
        ring = [(x-.0107+.0111*cos(a),y-.0082+.0086*cos(a),
                 z-.0041+.0118*sin(a+.359)) for a in np.linspace(0,tau,49)]
        cord('Nose ring',ring,.00089,c.gimp,head)
        cord('Chain',[ring[24],(-.063,-.046,-.068),(-.081,-.021,-.063),
                      (-.092,.016,-.035)],.00059,c.metal,head)
        for j in range(33,39):
            ellipsoid('Wire',ring[j],(.00143,)*3,c.gimp,head,n=10)
        ellipsoid('Inlay',ring[36],(.0023,)*3,c.gem,head,n=14)
    elif c.index==13:
        ring = [(-.028+.015*cos(a),-.043,-.058+.015*sin(a)) for a in np.linspace(0,tau,49)]
        cord('Nose ring',ring,.00143,c.gimp,head)
        cord('Chain',[ring[22],(-.061,-.042,-.088),(-.093,-.008,-.073),(-.093,.011,-.045)],.00088,c.metal,head)


def solar(head,c):
    """Horus. Gold collar at the base of the striped linen, with a small cobra."""
    cap = lathe('Pleated linen',(0.,.072,0.),[
        (.026,.078,.084),(.032,.085,.094),(.047,.126,.133),
        (.079,.128,.13,.018),(.113,.111,.125,.025),(.143,.09,.108,.023),
        (.16,.035,.044),(.159,0.,0.)],c.outer,head,n=128,flutes=23)
    subdiv(cap,1)
    band(head,c,.129,.062,.137,relief=.012)
    hood = link('Uraeus',parent=head,pos=(0.,-.061,.051),rot=(.1,0.,0.))
    ax = [(0.,0.,0.,1.25),(0.,-.004,.042,1.19),(0.,-.003,.08,1.63),
          (0.,-.021,.099,1.23),(0.,-.038,.09,.872)]
    cord('Cobra',ax,.0089,c.metal,hood)
    for sign in (-1,1):
        ellipsoid('Hood',(sign*.012,0.,.061),(.013,.008,.026),c.gimp,hood,n=16,
                  rot=(0.,sign*.224,0.))
        ellipsoid('Eye',(sign*.006,-.034,.094),(.003,)*3,c.gem,hood,n=12)
    heraldry(hood,(0.,-.018,.016),.019,c,point=1.12)
    for i,a in enumerate(np.arange(28)*tau/28):
        ellipsoid('Lapis',(.131*sin(a),.072-.14*cos(a),.062-.012*cos(a)),
                  (.008,.004,.009),c.gem,head,n=14,rot=(0,0,a))


class Regalia:
    """Only the upper fitting follows head rotations without a delay."""
    def __init__(self,head,take,c,look=None):
        self.pendants = []
        self.hanging = []
        self.index = c.index
        if c.index in (2,3,4,10,13):
            self.hanging.append(Fall(head,take,c))
        if c.index in (2,13):
            jewels(head,c,look)
        if c.index in (9,11):
            regent(head,c)
        if c.index==10:
            solar(head,c)
        if c.index==1:
            from raven import Pelt
            self.hanging.append(Pelt(head,take))
        if c.index==12:
            from plumage import Plumes
            self.hanging.append(Plumes(head,take,c))
        if c.index==3:
            self.pendants.extend(court(head,c))
        if c.index==4:
            turban(head,c)
        if c.index==5:
            antlers(head,c)
        if c.index==8:
            circlet(head,c)
        drop = {2:'chain',9:'snow',10:'hoop',11:'hoop',12:'jade',13:'chain'}.get(c.index)
        if drop:
            for s in (-1,1):
                pos = (s*.094,.014,-.033) if c.index!=10 else (s*.087,.04,-.036)
                self.pendants.append(drops(head,c,pos,drop,s))
        # The stone has inertia when the wizard draws back. Integrate a
        # damped pendulum around each ear with world gravity as its target.
        velocity = 0.
        self.swing = []
        for j in range(-24,take.count*4):
            p = take.place(max(0.,j/(4*FPS)))
            aim = -p.spine.x-p.neck.x
            if j==-24:
                tilt = aim
            velocity += ((aim-tilt)*167.-13.4*velocity+.62*p.gust)/(4*FPS)
            tilt += velocity/(4*FPS)
            if j>=0 and j%4==0:
                self.swing.append(tilt)
        take.settle(self.swing)

    def pose(self,n):
        for layer in self.hanging:
            layer.pose(n)
        for drop in self.pendants:
            h = drop.parent.rotation_euler.z
            drop.rotation_euler = (self.swing[n]*cos(h),-self.swing[n]*sin(h),.0)


def court(head,c):
    """Red lacquered court cap with knotted silk tassels."""
    hat = link('Court dress',parent=head,pos=(0.,.067,.028),rot=(.054,.062,.008))
    velvet = surface('Vermilion',(.271,.004,.012),.432,sheen=.38,grain=69,depth=.0006)
    crown = lathe('Silk crown',(0.,0.,0.),[
        (0.,.078,.084),(.013,.106,.115),(.025,.11,.117),
        (.108,.133,.147,.013),(.127,.149,.155,.017),
        (.132,.148,.152),(.142,.121,.138),(.149,.016,.018),(.149,0.,0.)
    ],velvet,hat,n=150,flutes=16)
    subdiv(crown,1)
    for i in range(16):
        a=i*tau/16
        line = [((.109+.04*t)*sin(a),-(.117+.038*t)*cos(a),.018+.112*t) for t in (0.,.52,1.)]
        cord('Seam',line,.00162,c.metal,hat)
    for r,d,z in ((.109,.118,.017),(.15,.157,.127)):
        for k in (-1,1):
            cord('Piping',[(r*sin(a),-d*cos(a),z+k*.004) for a in np.linspace(0,tau,96)],.00258,c.gimp,hat)
    # A separate seal at the front of the cap.
    panel = link('Seal',parent=hat,pos=(0.,-.134,.071),rot=(.27,0.,0.))
    block('Tablet',(0.,0.,0.),(.053,.012,.102),c.dark,panel,radius=.006)
    for side in (-1.,1.):
        cord('Edge',[(.024*side,-.007,z) for z in (-.048,.048)],.002,c.metal,panel)
    heraldry(panel,(0.,-.016,0.),.031,c,point=1.05)
    rng = Random(21)
    tips = []
    for s in (-1.,1.):
        wing = link('Ear',pos=(.14*s,.018,.082),parent=hat,rot=(.48,s*.46,0.))
        block('Wing',(0.,0.,0.),(.06,.176,.044),velvet,wing,radius=.015)
        cord('Braid',[(.03*s,-.072,.0),(.032*s,.0,.02),(.03*s,.068,.0)],.00234,c.metal,wing)
        # Tie the tassel to the end of the piping. Its pivot must follow
        # the wing's local tilt even when the wizard bows out of the light.
        hook = link('Tie',pos=(.028*s,-.069,.002),parent=wing)
        ellipsoid('Clasp',(0.,0.,0.),(.008,.009,.008),c.gimp,hook,n=16)
        hook.rotation_euler = wing.rotation_euler.to_quaternion().inverted().to_euler()
        fringe = link('Tassel',parent=hook)
        cord('Thread',[(0.,0.,0.),(0.,0.,-.057)],.0021,c.metal,fringe)
        for z in (-.023,-.038,-.055):
            ellipsoid('Boss',(0.,0.,z),(.006,.006,.007),c.gimp,fringe,n=12)
        paths = []
        for i in range(45):
            a = rng.random()*tau
            w = rng.uniform(.002,.012)
            h = rng.uniform(.12,.151)
            paths.append([((w+.004*t)*sin(a),w*cos(a)+.021*t*t,-.061-h*t,1.-.57*t) for t in (0.,.43,.72,1.)])
        strands('Fringe',paths,.00194,velvet,fringe,res=2,sides=1)
        tips.append(fringe)
    return tips


def turban(head,c):
    """Crossed bias wraps. Each band is gathered into three smaller folds."""
    cap = link('Cap',pos=(0.,.068,.059),parent=head,rot=(.016,-.024,.03))
    ellipsoid('Crown',(0.,.011,.043),(.117,.132,.097),c.outer,cap,n=48)
    cream = surface('Ivory damask',(.77,.52,.251),.48,sheen=.375,grain=129,depth=.00028)
    u = np.arange(128)[None,:]*tau/128
    v = np.linspace(0.,1.,26)[:,None]
    for i in range(6):
        a = u+.071*i
        sign = (-1.)**i
        # Cross at the brow so a gold brooch can hold the loose end.
        pleats = .0038*np.sin(v*17+.46*np.sin(11*a))
        arch = .043*np.cos(a)-sign*.063*np.sin(a)
        z = .031+.012*i+.054*(v-.36)+arch*(1.-.086*i)
        w = .139+.009*np.sin(i*.776)-.01*i+.012*np.sin(pi*v)+pleats
        x = w*np.sin(a)
        y = -(w+.017)*np.cos(a)
        cloth = np.stack((x,y,z),axis=2)
        fabric_mesh('Fold',cloth,cream if i%2 else c.outer,cap,thickness=.0037)
        if i in (0,2,5):
            for k in (1,4):
                cord('Hem',np.vstack((cloth[k],cloth[k,0])),.0023,c.metal,cap)
    for k in (-1.,1.):
        for i in range(6):
            a = i*.201
            ellipsoid('Beading',(k*.157*sin(a),-.175*cos(a),.055-.048*sin(a)),
                      (.008,.008,.009),c.gimp,cap,n=12)
    heraldry(cap,(0.,-.178,.054),.033,c,point=1.28)


def oak(parent,c,leaf,scale=1.):
    """Three-lobed leaf folded on a curved midrib."""
    t = np.linspace(0.,1.,33)[:,None]
    v = np.linspace(-1.,1.,7)[None,:]
    x = .029*v*(.815-.26*np.cos(7*pi*t))*(np.sin(pi*t)**.62)
    y = .008*v*v+.037*t*t+.006*np.sin(v*t*11)
    z = .106*t-.016*t**3+.001*v
    points = np.stack((x,y,z),axis=2)*scale
    fabric_mesh('Oak leaf',points,leaf,parent,closed=False,thickness=.0011)
    cord('Midrib',points[:,3,:]-(0.,.001,0.),.0013*scale,c.metal,parent)


def antlers(head,c):
    base = surface('Tine',(.237,.117,.048),.44,grain=129,bruise=.59,depth=.0026)
    leaves = [surface('Autumn',color,.48,grain=213,depth=.001)
              for color in ((.074,.164,.023),(.136,.199,.023),(.537,.334,.047))]
    band(head,c,.114,.068,.125,profile=.009)
    for s in (-1.,1.):
        # The main beam curves behind the ear. Brow, bez and trez tines
        # narrow to polished points on three different axes.
        root = link('Beam',parent=head,pos=(.115*s,.074,.067))
        root.scale = (.845,)*3
        beam = [(0.,0.,0.,1.4),(.067,.025,.032,1.16),
                (.134,.066,.081,.771),(.163,.122,.172,.497),
                (.139,.173,.249,.061)]
        branches = [beam,[(.065,.033,.039,.954),(.139,-.018,.072,.604),
                 (.152,-.044,.139,.334),(.135,-.071,.197,.032)],
                 [(.085,.036,.049,.927),(.089,.075,.111,.547),(.051,.117,.208,.051)],
                 [(.144,.093,.103,.661),(.215,.121,.149,.271),(.218,.181,.195,.02)]]
        for b in branches:
            cord('Tine',[(x*s,y,z,r) for x,y,z,r in b],.024,base,root,res=8)
        for k in range(3):
            cord('Growth ring',[(s*.023*(1+k*.44)+s*.014*cos(a),
                      .022+.031*sin(a),.012+k*.008-.021*cos(a))
                      for a in np.linspace(0.,tau,44)],.0031,c.metal,root)
        for i in range(13):
            a = (.116+.162*i)*s
            stem = link('Sprig',parent=head,pos=(.129*sin(a),.072-.134*cos(a),.06+.008*sin(4.*a)),
                        rot=(.324, (.31+.28*(i%3))*s,a))
            oak(stem,c,leaves[(i*2)%3],.611+.238*sin(i*2.71))
            if i%3==1:
                ellipsoid('Acorn',(0.,-.006,-.007),(.008,.011,.016),c.metal,stem,n=16)
    heraldry(head,(0.,-.064,.06),.019,c,point=1.23)


def circlet(head,c):
    """A narrow brow band in dark copper, rising into hammered flames."""
    copper = surface('Fire gilding',(.412,.14,.031),.243,.76,grain=144,depth=.00071)
    band(head,c,.117,.061,.117,metal=copper,profile=.0057)
    for j in range(26):
        a = j*tau/26
        point = link('Flames',pos=(.119*sin(a),.072-.121*cos(a),.062-.014*cos(a)),
                     parent=head,rot=(.581,.114*sin(4.*a),a))
        height = .049+.015*cos(13*a)
        u = np.linspace(0.,1.,22)[:,None]
        v = np.linspace(-1.,1.,9)[None,:]
        x = .007*np.sin(8.*u)+.018*v*(1.-u**1.71)
        y = .013*v**2-.021*np.sin(4.*u)
        z = height*u+0*v
        blade = np.stack((x,y,z),axis=2)
        fabric_mesh('Tongue',blade,c.metal,point,closed=False,thickness=.0018)
        if j%2==0:
            ellipsoid('Ember',(0.,-.019,.006),(.007,.006,.009),c.gem,point,n=12)
    heraldry(head,(0.,-.062,.059),.026,c,point=1.3,rays=7)
