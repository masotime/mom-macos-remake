"""One set of cut, lined and embroidered garments for all three camera angles."""
from math import cos, pi, sin, tau

from mathutils import Vector
import numpy as np

from balcony import Sleeve
from blocking import FPS, HIP, response
from brocade import fabric_mesh, patterned, fit
from craft import (cord, ellipsoid, grid, lathe, link, strands, subdiv, surface)
from drape import suspend, unit
from wardrobe import CAST, rgb
from weave import simulate


# Base, reverse, embroidery style, inset stone. Each name refers to a cut
# in brocade.py. The same metal is picked up in the clasp and the crown.
SILKS = (
    (0x20165c, 0xf5b451, 'star',    0x12298f),
    (0x180f2b, 0x572773, 'feather', 0x980cac),
    (0x074539, 0x176e5b, 'lotus',   0x009353),
    (0x7b050b, 0xffbd58, 'sun',     0x00a58f),
    (0xe2b978, 0x8e2113, 'lotus',   0xb40806),
    (0x0c3a23, 0x87500f, 'oak',     0x07aa42),
    (0x300e58, 0x791995, 'thorn',   0xb51cf1),
    (0x0d4948, 0xab682c, 'wing',    0x00ae88),
    (0x7e0916, 0xbd5129, 'flame',   0xe83808),
    (0x728aca, 0xd5ecff, 'ice',     0x42bfff),
    (0x142f77, 0xcf8626, 'wing',    0x1694b2),
    (0xffe9c2, 0xd2a54f, 'sun',     0xd57615),
    (0x114b56, 0xbc3022, 'step',    0x12855e),
    (0x6f0828, 0xca441c, 'bud',     0xce0820),
)


def heraldry(parent, pos, radius, c, angle=0., point=1., rays=8):
    """Fluted bezel, a faceted eye, leaf settings and a twist of fine wire."""
    holder = link('Clasp', pos=pos, parent=parent, rot=(0,0,angle))
    holder.scale = (radius, radius, radius*point)
    ellipsoid('Chased rim', (0,0,0), (1.,.223,1.), c.metal, holder, 32)
    ellipsoid('Recess', (0,-.174,0), (.736,.144,.737), c.dark, holder, 24)
    ellipsoid('Cabochon', (0,-.268,0), (.565,.365,.565), c.gem, holder, 28)
    for r,y,depth in [(.623,-.321,.053),(.94,-.102,.049)]:
        cord('Bezel',[(r*cos(a),y,r*sin(a)) for a in np.linspace(0,tau,75)],depth,
             c.gimp,holder,sides=1)
    petals = []
    for i in range(rays*2):
        a = i*pi/rays
        ellipsoid('Boss',(.813*cos(a),-.217,.813*sin(a)),(.087,)*3,c.gimp,holder,10)
        if i%2==0:
            for side in (-1.,1.):
                petals.append([((.89+f*.452)*cos(a+side*.132*sin(pi*f)),-.065-.117*sin(f*pi),
                                (.89+f*.452)*sin(a+side*.132*sin(pi*f)),.14+sin(f*pi))
                               for f in np.linspace(0.,1.,11)])
    strands('Petals',petals,.053,c.metal,holder,res=2,sides=1)
    return holder


class Silks:
    def __init__(self, index, build):
        d = self.pattern = CAST[index]
        self.index, self.build = index, build
        dye, facing, self.motif, stone = SILKS[index]
        self.ground = rgb(dye)
        self.trim = rgb(facing)
        self.gold = tuple(c*1.26 for c in rgb(d.metal))
        self.outer = surface('Pile', self.ground, .56, sheen=.17, grain=57, depth=.00126, bruise=.51)
        self.inner = surface('Shot silk',self.trim,.395,.19,grain=74,depth=.0018,sheen=.21)
        self.skin = surface('Complexion',tuple(.584*v for v in rgb(d.skin)),.54,grain=90,depth=.00053)
        self.gimp = surface('Bullion',self.gold,.32,.61,grain=218,depth=.00022,glow=.065)
        self.metal = surface('Repoussé', self.gold, .255, .83, grain=75, depth=.00048)
        self.gem = surface('Jewel',rgb(stone),.122,.38,glow=.18)
        self.dark = surface('Patina',(.035,.013,.007),.63)
        self.parts = {}

    def fabric(self, section):
        if section not in self.parts:
            self.parts[section] = patterned(self.pattern.name+' '+section, section,
                                             self.motif, self.ground, self.trim, self.gold)
        return self.parts[section]


def shoes(root, c):
    leather = surface('Suede', (.099,.036,.015),.73,grain=267,depth=.00074)
    for side in (-1,1):
        foot = link('Foot',pos=(side*.193,-.102+.006*side,.0),rot=(0,0,side*.31),parent=root)
        n = 56
        a = np.arange(n)*tau/n
        rows = [(0.,.082,.186,-.101), (.013,.086,.202,-.104),
                (.025,.088,.202,-.104), (.045,.087,.216,-.112),
                (.06,.083,.201,-.104), (.096,.081,.156,-.077),
                (.137,.075,.11,-.032),(.32,.072,.076,-.01)]
        for pairs, material in [(rows[:3],leather),(rows[2:], c.inner)]:
            vs = [(w*cos(t),y+d*sin(t),z) for z,w,d,y in pairs for t in a]
            subdiv(grid('Slipper', vs, n, material, foot, closed=True),2)
        for t in np.linspace(-2.46,-.68,5):
            cord('Braid',[(w*cos(t)*1.021,y+1.023*d*sin(t),z) for z,w,d,y in rows[2:-1]],
                 .0019,c.gimp,foot)


def bodice(body, c):
    """Gather the surcoat under the belt. Keep the collar outside the neck."""
    width = c.build
    a = (pi/2+tau*np.arange(160)/160)[None,:]
    z = np.linspace(1.02,1.554,51)[:,None]
    profile = [1.02,1.115,1.19,1.341,1.432,1.489,1.523,1.54,1.56]
    r = width*np.interp(z,profile,[.178,.174,.192,.208,.223,.235,.207,.124,.092])
    depth = np.interp(z,profile,[.153,.146,.16,.178,.173,.156,.132,.103,.091])
    front = np.maximum(0.,-np.sin(a))
    dx = np.cos(a)
    yoke = np.exp(-((z-1.342)/.076)**2)
    gather = np.sin(17*a-1.91*z)+.48*np.sin(26*a+3.25*z)
    diagonal = np.sin(46*z-8*np.cos(a)+.51*np.sin(11*z))
    factor = 1.+.038*gather+.035*diagonal
    y = depth*factor*np.sin(a)+.018-.033*yoke*front**2
    if c.index in (2,9,11,13):
        y -= .031*front*yoke*np.exp(-((abs(dx)-.435)/.347)**2)
    vs = np.stack((r*dx*factor,y,z+0*a),axis=2)
    fabric_mesh('Surcoat',vs,c.fabric('coat'),body)
    h = 1.112+.021*front**4
    for i in range(3):
        wide, mat = ((.052,c.fabric('belt')),(.005,c.gimp),(.004,c.gimp))[i]
        t = np.linspace(-1.,1.,7)[:,None]
        f = .985+.019*t*t if not i else 1.012
        pts = np.stack((.199*width*f*dx+0*t,.015+.181*f*np.sin(a)+0*t,
                        h+wide*t+(.05*(-1)**i if i else 0)),axis=2)
        fabric_mesh('Girdle',pts,mat,body)
    heraldry(body,(0,-.171,1.135),.047,c,point=1.097)
    for sign in (-1.,1.):
        # Looped chain disappears under each side of the belt.
        line = []
        for k in range(32):
            f = k/31
            a = .19+.977*f
            pos = (width*.202*sin(a)*sign,.011-.183*cos(a),1.123-.054*sin(f*pi))
            line.append(pos)
            if k%2==0:
                ellipsoid('Beading',pos,(.005,)*3,c.metal,body,8)
        cord('Chain',line,.0018,c.gimp,body)
    lathe('Collar',(0,-.005,0),[(1.483,.176,.158),(1.54,.116,.107),
          (1.568,.094,.093),(1.565,.078,.083),(1.53,.058,.062),(1.523,.029,.039)],c.outer,body,n=80)


class Skirt:
    rows, cols = 49, 192

    def __init__(self, root, c, take):
        self.build = c.build
        self.role = take.role
        shoes(root,c)
        targets = np.stack([self.form(p,i/FPS) for i,p in enumerate(take.poses)])
        self.frames = simulate(targets)
        self.cloth = fabric_mesh('Train',self.frames[0],c.fabric('skirt'),root,inside=c.inner)

    def form(self,p,t):
        a = (pi/2+np.arange(self.cols)*tau/self.cols)[None,:]
        v = np.linspace(0.,1.,self.rows)[:,None]
        knee = np.exp(-((v-.42)*4.9)**2)
        g = response(t)[1] if self.role=='defend' else 0.
        flare = (1.-v)**1.38
        front, back = np.maximum(0.,-np.sin(a)),np.maximum(0.,np.sin(a))
        f = (1-v)
        # Soft irregular pleats leading up from the shoes. Their angular
        # phase stays anchored at the waist as the robe swings out.
        ripple = .064*np.sin(7*a-.76*v)+.104*np.sin(3*a+1.64*v)
        u = a+ripple*f+.022*np.sin(6*v+3*a)+.021*p.gust*f*np.sin(v*pi)*np.cos(2*a)
        pleat = np.sin(16*u+.64*v)+.731*np.sin(11*u-1.8*v)+.368*np.cos(29*u+3*v)
        tension = g*knee*(.028*np.sin(32*v+4*np.cos(a*2))+.021*np.cos(14*v+7*a))
        radius = 1.+(.119-.082*v)*pleat+tension
        # Push two narrow rolls out of each deep pleat near the floor.
        radius += f**4*.031*np.cos(32*u+.75)
        x = (.177+.411*flare)*self.build*radius*np.cos(a)
        y = (.153+.342*flare+.139*back*flare-.032*front*flare)*radius*np.sin(a)
        # Lift only the front edge above the embroidered slippers.
        toe = np.exp(-((np.abs(np.cos(a))-.361)/.179)**2)*front
        z = .006+(.011+.019*np.sin(10*a+1.)+.067*toe+.013*front**5)*f**6
        z = np.maximum(.001,z)+v*(p.hip.z+.069)
        z += (.018+.023*g)*knee*np.sin(4*a+4*v)*front
        w = np.clip((v-.4)/.6,0.,1.)
        w = w*w*(3.-2.*w)
        offset = np.stack((x,y,np.zeros_like(x)),axis=2)
        mov = np.asarray(p.spine.to_matrix())
        crossing = offset+(offset@mov.T-offset)*w[...,None]
        shift = np.clip((v-.16)/.84,0.,1.)
        shift = shift*shift*(3.-2.*shift)
        x = p.hip.x*shift-(.008+.00046*p.gust+.002*sin(2*t))*f**2
        y = .031+(p.hip.y-.031)*shift-.047*g*knee+.00071*p.gust*f**2
        y = y-.039*np.cos(a)*f**2-.044*front**3*knee
        return (crossing+np.stack((x+0*a,y,z),axis=2)).astype(np.float32)

    def pose(self,index):
        fit(self.cloth,self.frames[index])


def fall(take,t,side,n):
    shoulder, elbow, wrist, turn, _ = take.arm(side,t)
    shoulder = shoulder.copy()
    shoulder[0] *= .78
    shoulder[2] += .038
    # Place the sleeve opening at the back rim of the bracelet. The
    # bracelet can turn toward the face independently of the forearm.
    basis = take.wrist(side, turn).to_matrix()
    cuff = wrist+np.asarray(basis@Vector((0.,-.0035,.042)))
    v = np.linspace(0.,1.,n)[:,None]
    # A bias-cut outer sleeve skims the elbow instead of making a hard
    # angle. The close-fitting inner sleeve always terminates at the cuff.
    centre = (1.-v)**2*shoulder+v*v*cuff+2*v*(1.-v)*(.099*shoulder+.71*elbow+.191*cuff)
    short = take.role != 'study'
    depth = .339+(.205 if short else .341 if side<0 else .566)*v**1.47
    depth += .114*np.sin(pi*v)
    p = take.place(t)
    m = np.asarray(p.spine.to_matrix())
    return centre@m.T+np.asarray(p.chest()),depth


class Bell(Sleeve):
    """The same hand, fingers and inner sleeve as the tower performance."""
    rows, cols = 57, 104

    def __init__(self,side,library,body,c,take):
        self.take, self.c = take,c
        super().__init__(side,library,body,c.outer,c.inner,c.gimp,c.skin)

    def tailor(self,body,cloth,lining,braid):
        side = self.side
        frames = self.take.count
        layers = np.linspace(0.,1.,9)[:,None,None]
        v = np.linspace(0.,1.,self.rows)[:,None]
        def pattern(t):
            center,drop = fall(self.take,max(0.,t),side,self.rows)
            return center[None]-layers*drop*np.array([0.,0.,1.])
        def wind(t):
            gust = self.take.place(max(0., t)).gust
            return layers*v*np.array([-.41*gust,.721*gust,.06*gust])

        self.move = suspend(pattern,frames,wind=wind,drag=6.)
        self.outer = fabric_mesh('Hanging bell', self.cloth(0),self.c.fabric('sleeve'),
                                 body,inside=self.c.fabric('facing'),thickness=.0039)

        self.over = None
        if self.take.role == 'study' and side<0:
            self.over = fabric_mesh('Hanging tabard', self.tabard(0),self.c.fabric('mantle'),
                                    body,inside=lining,closed=False,reverse=side<0,thickness=.003)

    def tabard(self,index):
        cloth = self.cloth(index)
        # Outer fall of the cope, clasped at the breast. One edge
        # runs over the arm. The bias-cut edge hangs under the elbow.
        f = np.linspace(0.,1.,69)[:,None]
        u = np.linspace(0.,1.,105)[None,:]
        v = .01+.849*u**.84
        a = (.911-f*.971)*.431
        s = self.side
        row = np.broadcast_to(v*(self.rows-1),(len(f),u.size))
        k = np.broadcast_to(s*a*self.cols,row.shape)
        i = row.astype(int)
        j = np.floor(k).astype(int)
        def pick(h):
            return cloth[h,j%self.cols]+(k-j)[...,None]*(cloth[h,(j+1)%self.cols]-cloth[h,j%self.cols])
        pts = pick(i)+(row-i)[...,None]*(pick(i+1)-pick(i))
        delta = pts[1:]-pts[:-1]
        edge = np.concatenate((delta[:1],delta))
        delta = pts[:,1:]-pts[:,:-1]
        tangent = np.concatenate((delta[:,:1],delta),axis=1)
        normal = unit(np.cross(tangent,edge))*s
        p = pts+.012*normal
        drop = 1.-f
        bell = np.sin(u*pi)
        # Fullness at the free edge, drawn back to the clasp.
        profile = np.sin(18*u-9*f+2.1*np.sin(f*5))+.37*np.cos(35*u+5*f)
        p[:,:,0] += s*(.018-.029*drop*bell)
        p[:,:,1] -= (.028+.009*profile)*(.31+.69*bell)
        p[:,:,2] += .018*f+.014*np.sin(15*f+4*u)-.187*drop*bell
        radial = np.sin(39*f-15*u+2*np.sin(4*u))
        p[:,:,1] -= .028*radial*np.clip(u*4.,0.,1.)*(1.-.8*drop)
        p[:,:,2] += .011*radial*f
        p[:,:,0] += .014*drop*u**3
        p[:,:,1] -= .016*np.sin(29*f-5*u+profile)*bell
        p[:,:,0] += .014*np.cos(30*f+7*u)*bell
        corner = np.clip((.495-u)*2.2,0.,1.)
        blend = corner*corner*(3.-2.*corner)
        pin = np.array([s*.154*self.c.build,-.223,1.435])
        q = p+(pin-p)*blend[...,None]
        q[:,:,1] -= (.079+.026*profile)*bell*corner
        return q

    def cloth(self, index):
        pose = self.take.poses[index]
        axis, depth = fall(self.take,index/FPS,self.side,self.rows)
        edge = unit(axis[-1]-axis[0])
        width = unit(np.cross(edge,(0.,0.,1.)))
        forward = np.cross((0.,0.,1.),width)
        v = np.linspace(0.,1.,self.rows)[:,None]
        a = tau*np.arange(self.cols)[None,:]/self.cols
        q = .5-.5*np.cos(a)
        # Pin the narrow fold above the hand. Gather toward the wrist,
        # opening a long trailing slit to expose the satin lining.
        w = .14-.064*v+.042*v*np.sin(q*pi)
        crown = .085-.046*v+.021*np.sin(pi*v)
        pleats = .51*np.sin(9*a-7*v)+.34*np.sin(17*a-9*v)+.31*np.sin(4*a-11*v)
        ribs = np.sin(33*v+4*q)+.48*np.sin(48*v-5*q)+.37*np.sin(57*v+6*q)
        loose = q**.81
        lateral = w*np.sin(a)*(1.+.164*pleats)
        lateral += (.022+.011*v)*loose*ribs+.012*q*np.sin(7*q+4*v)
        along = q*(.051+.023*np.sin(7*q+1.)-.066*q)*v
        along += ((-.057 if self.side>0 else .035)*v-.011)*loose*np.sin(a)+.009*v*np.sin(8*a)
        if self.take.role=='study':
            # Twist and gather the cutting line around the wrist.
            f = v**2 * loose
            # Hold the near sleeve almost edge-on to the camera. The far
            # one opens so the reflected light can reach the gold lining.
            pull = -.09 if self.side<0 else .013
            along += f*(pull-.061*np.sin(4*a+5.1*v)-self.side*.047*np.sin(a))
            along += .039*f*np.cos(6*a+.3)*np.sin(a)
            lateral += f*(.031*np.sin(5*a+.81)+.026*np.cos(7*a-3.))
            lateral += (-.032 if self.side<0 else -.012)*f
            if self.side<0:
                # Bias-cut opening turns the inner edge toward the elbow.
                # Ease the excess further down into a fold at the point.
                along -= .089*v**2.8*loose**.39*np.sin(a)
                along += .027*loose**.76*np.sin(5.3*pi*v+a)*v
                lateral *= 1.-.24*loose*v**2
            along -= f*(.022 if self.side>0 else .017)
            # A gathered wrist lets folds converge without tying the hem
            # to the forearm. Pleats run down the free edge of the facing.
            along += loose**.42*(v**2)*.036*np.sin(26*v-17*q+1.76*np.sin(4*q))
        along += .028*v**3*(1.-q)
        height = crown-q*(crown+depth)
        height += .007*pleats*(1.-q)+loose*(.041*np.sin(5*a+1.1)+.022*ribs)*v
        # Catenaries underneath the forearm. The scalloped edge and both
        # faces of the cloth are deformed by a single simulated cage.
        pleat = (1.-q)**1.93*np.sin(22*v+3*a+1.64*np.cos(a))
        height += .01*pleat+.01*np.sin(a)*np.sin(4*pi*v)
        p = axis[:,None,:]+lateral[...,None]*width+along[...,None]*forward
        p[:,:,2] += height
        motion = self.move[index]
        k = np.clip(-height/depth,0.,1.)*(len(motion)-1)
        lo = np.minimum(k.astype(int),len(motion)-2)
        j = np.arange(self.rows)[:,None]
        p += motion[lo,j]+(k-lo)[...,None]*(motion[lo+1,j]-motion[lo,j])
        return (p-np.asarray(pose.chest()))@np.asarray(pose.spine.to_matrix())

    def pose(self,index):
        _, _, wrist, turn, curl = self.take.arm(self.side,index/FPS)
        self.wrist.location = wrist
        self.wrist.rotation_euler = self.take.wrist(self.side,turn)
        self.wrist.scale = (1.066,)*3
        self.curl.value = curl
        cloth = self.cloth(index)
        # Tuck the inner lining into the moving tunnel of the outer sleeve.
        # End with a closed gather. An open cylinder can show through when
        # the near palm turns over or the far sleeve catches the wind.
        basis = self.wrist.rotation_euler.to_matrix()
        p = np.asarray(wrist)+np.asarray(basis@Vector((0.,-.0035,.031)))
        radii = np.linspace(0.,1.,13)[:,None]
        j = np.linspace(0.,1.,32,endpoint=False)[None,:]*tau
        rim = (np.cos(j)*.037)[...,None]*np.asarray(basis.col[0])
        rim += (np.sin(j)*.029)[...,None]*np.asarray(basis.col[1])
        cap = 1.-radii**5
        tube = (p+rim*cap[...,None]+(.026*radii)[...,None]*np.asarray(basis.col[2]))
        # Follow the fabric centre back away from the wrist. Reduce the
        # profile gradually as the fitted sleeve disappears into shadow.
        point = .68*cloth[-10,0]+.16*(cloth[-10,14]+cloth[-10,-14])
        tube += (point-p)[None,None,:]*(.68*radii**1.48)[...,None]
        fit(self.forearm,tube)
        fit(self.outer,cloth)
        if self.over:
            fit(self.over,self.tabard(index))


class Drape:
    """Gored mantle, closed at the two shoulders by jeweled fibulae.

    A short cape covers each sleeve head. A separate outer fall can move
    under it. The latter shares the waist and floor of the skirt, with a
    wind-exposed back edge and two sweeping bands descending from the pins.
    """
    cols = 151

    def __init__(self, root, body, take, c, arms):
        self.c, self.take, self.arms = c,take,arms
        self.pins = []
        for s in (-1.,1.):
            pos = (s*.156*c.build,-.246,1.435)
            self.pins.append(heraldry(body,pos,.042,c,s*.237))
        self.cape = fabric_mesh('Shoulder cloak',self.tippet(0),c.fabric('collar'),body,
                                inside=c.inner,thickness=.004)
        self.train = fabric_mesh('Mantle',self.gores(0),c.fabric('mantle'),root,
                                 inside=c.inner,closed=False,reverse=True,thickness=.0046)
        for i in range(2):
            cord('Swag',[((.156*c.build)*cos(a),-.202-.042*sin(a),1.437-(.052+i*.021)*sin(a))
                         for a in np.linspace(0,pi,51)], .0036-i*.0011,c.gimp,body)

    def tippet(self, n):
        a = (tau*np.arange(216)/216+pi/2)[None,:]
        v = np.linspace(0.,1.,65)[:,None]
        front = np.maximum(0.,-np.sin(a))
        side = np.cos(a)
        drape = 1.-v
        behind = np.maximum(0.,np.sin(a))
        dist = np.abs(side)
        gather = 1.-np.exp(-((dist-.54)/.34)**2)
        crease = (.94*np.sin(23*v+5.*dist+3*front)+.57*np.cos(37*v+2.1*dist)
                  +.33*np.sin(67*v+4.71*dist))
        fillet = .013*crease*np.sin(pi*v)**.69
        x = .083+(.202+.064*dist)*np.sin(drape*pi*.477)+fillet
        y = .099+(.108+.037*behind)*np.sin(drape*pi*.59)+fillet
        # The two sleeves can move to different heights. Sample the upper
        # fold at each shoulder and carry the tippet up with it.
        wrists = [self.take.arm(s,n/FPS)[2][2] for s in (-1,1)]
        lifted = np.where(side<0,wrists[0],wrists[1])-1.31
        z = 1.568-drape*(.177+.08*behind+.139*behind**2+.031*dist**6)-.041*front
        z += (.318*lifted+.024)*dist**5*drape
        z += (.023*np.cos(11*a+v*6.)+.033*np.cos(5*a+v*4.))*drape**2*behind
        z += (.0094*crease+.036)*dist**2*np.sin(pi*v)+.082*dist**4*np.sin(pi*drape)
        z += front*drape*(.048-.063*gather)
        x = x*side*(.61+.39*self.c.build)
        y = .02+y*np.sin(a)-.026*front*drape-.027*front**2
        return np.stack((x,y,z),axis=2)

    def gores(self,n):
        p = self.take.poses[n]
        t = n/FPS
        f = np.linspace(0.,1.,81)[:,None]
        w = np.linspace(0.,1.,self.cols)[None,:]
        # Open the mantle in front, restrained at each brooch.
        d = 1.-f
        span = .83+.302*d+.148*np.sin(pi*f)**2
        a = np.pi/2+(np.pi-span)*(1.-2.*w)
        side = np.cos(a)
        back = np.maximum(0.,np.sin(a))
        front = np.maximum(0.,-np.sin(a))
        r = .057*np.sin(a*17.+6*f)+.043*np.cos(11*a-2.8*f)+.021*np.sin(29*a+f*2.9)
        sweep = .06*f*(1.-f)
        k = d**1.875
        x = (.195+.352*k+.087*d+.029*np.sin(7*f))*self.c.build
        y = .198+.23*k+.15*d+.11*back*k
        x = (x*(1.+r)+sweep)*side
        y = .041+(y*(1.+r)+sweep)*np.sin(a)
        z = .018+(.037+.022*np.sin(12*a)+.015*np.sin(21*a))*k
        z += .047*(1-back)**3*d
        z += f*(p.hip.z+.304)+.034*np.sin(4*a+1.2*f)*d
        # A slit on either side frees the shoulders and fitted arm.
        hem = np.stack((x,y,z),axis=2)
        spin = np.asarray(p.spine.to_matrix())
        b = np.asarray(p.chest())
        shift = np.clip(2.7*(f-.5),0.,1.)
        weight = shift*shift*(3.-2.*shift)
        shoulder = np.stack((x,y,z+(HIP.z-p.hip.z)*f),axis=2)
        loc = shoulder@spin.T+b
        pts = hem+(loc-hem)*weight[...,None]
        pts[:,:,0] += d**2*(p.hip.x-.003*p.gust)
        pts[:,:,1] += d**2*(.009*p.gust+.015*sin(t*2.51))
        pts[:,:,2] = np.maximum(.001,pts[:,:,2])
        return pts

    def pose(self,n):
        fit(self.cape,self.tippet(n))
        fit(self.train,self.gores(n))
