"""One set of cut, lined and embroidered garments for all three camera angles."""
from math import cos, pi, sin, tau

from mathutils import Vector
import numpy as np

from balcony import Sleeve
from blocking import BREATH, FPS, HIP, response
from brocade import fabric_mesh, patterned, fit
from craft import (cord, ellipsoid, grid, lathe, link, strands, subdiv, surface)
from drape import suspend, unit
from wardrobe import CAST, rgb
from weave import simulate
import tailoring


# Base, reverse, embroidery style, inset stone. Each name refers to a cut
# in brocade.py. The same metal is picked up in the clasp and the crown.
SILKS = (
    (0x111dae, 0x101658, 'plain',   0x12298f),
    (0x180f2b, 0x572773, 'feather', 0x980cac),
    (0x8d0c15, 0xef2316, 'lotus',   0x009353),
    (0x203e97, 0xc51c0b, 'sun',     0x00a58f),
    (0xac1723, 0xffe4dd, 'lotus',   0xb40806),
    (0xe49928, 0xfff0d8, 'oak',     0x07aa42),
    (0x250e32, 0x6f267b, 'thorn',   0xb51cf1),
    (0xd2c1a1, 0x792035, 'wing',    0x00ae88),
    (0x7e0916, 0xbd5129, 'flame',   0xe83808),
    (0x728aca, 0xd5ecff, 'ice',     0x42bfff),
    (0x85461c, 0xebe2d2, 'wing',    0x1694b2),
    (0x77cc99, 0xfdf3df, 'sun',     0xd57615),
    (0x114b56, 0xbc3022, 'step',    0x12855e),
    (0x1a101e, 0xa41024, 'bud',     0xce0820),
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
    def __init__(self, index, build, ceremony=False):
        self.ceremony = ceremony
        d = self.pattern = CAST[index]
        self.index, self.build = index, build
        dye, facing, self.motif, stone = SILKS[index]
        self.ground = rgb(dye)
        self.trim = rgb(facing)
        self.gold = tuple(c*1.26 for c in rgb(d.metal))
        self.outer = surface('Pile', self.ground, .56, sheen=.17, grain=57, depth=.00126, bruise=.51)
        self.inner = surface('Shot silk',self.trim,.395,.19,grain=74,depth=.0018,sheen=.21)
        self.skin = surface('Complexion',tuple((.53 if self.index==0 else .525)*v for v in rgb(d.skin)),.54,grain=90,depth=.00053)
        # The sculpt carries its complexion as a mesh attribute. Use
        # a matched material on the independent moving throat and hands.
        if index == 0:
            self.tone = (.382, .15, .084)
            self.skin = surface('Warm ochre', self.tone, .547, grain=176, depth=.00023, bruise=.096)
        if index in (2,3,4,5,8,10,11,13):
            from portrait.sittings import FITS
            self.tone=tuple(.818*x for x in FITS[index].complexion)
            self.skin=surface('Complexion',self.tone,.547,grain=176,depth=.00023,bruise=.096)
        # Keep one description of the skin over the jaw and the throat.
        if index in (1, 9, 12):
            name, self.tone, rough, grain, depth, bruise = {
                1: ('Tanned', (.362, .112, .039), .515, 157, .00032, .161),
                9: ('Peach', (.607, .285, .146), .547, 176, .00023, .096),
                12: ('Copper', (.369, .121, .042), .507, 128, .00044, .187),
            }[index]
            self.skin = surface(name, self.tone, rough, grain=grain, depth=depth, bruise=bruise)
            self.finish = rough, grain, depth, bruise
        if self.index==6:
            self.skin = surface('Wraith',(.018,.064,.251),.43,.29,grain=81,depth=.00037,glow=1.13)
        if self.index==7:
            from drake import hide
            self.skin = hide('Serpent',(.013,.039,.011),(.114,.231,.082),128.)
        self.glove = (surface('Black kidskin', rgb(0x201c31), .461, grain=194, depth=.00022, sheen=.082)
                      if index == 13 else self.skin)
        self.gimp = surface('Bullion',self.gold,.32,.61,grain=218,depth=.00022,glow=.065)
        self.metal = surface('Repoussé', self.gold, .255, .83, grain=75, depth=.00048)
        self.gem = surface('Jewel',rgb(stone),.122,.38,glow=.18)
        self.dark = surface('Patina',(.035,.013,.007),.63)
        self.parts = {}

    def light_needlework(self, role):
        """Balance dyed cloth, thread and the lining under light from the book.

        Only the patterned outer layer changes. Keep the fold highlights
        of the plain silk and the metalwork on the belt independent.
        """
        book = role in ('study','summon')
        index = self.index
        if index==0:
            return
        if index==1:
            self.gold = (.315,.236,.231)
            self.ground = (.016,.008,.026)
            self.trim = (.104,.028,.131)
        elif index in (4,11):
            self.ground = (.604,.408,.276) if index==4 else (.734,.614,.469)
            self.gold = (.34,.132,.016) if index==4 else (.391,.181,.029)
            self.trim = (.237,.038,.025) if index==4 else (.276,.126,.022)
        elif index==9:
            self.ground = (.067,.099,.219)
            self.gold = (.923,.859,.616)
            self.trim = (.57,.554,.493)
        else:
            if book:
                self.gold = tuple(x*f for x,f in zip(self.gold,(.912,.868,.772)))
            self.gold = tuple(x*y for x,y in zip(self.gold,(.664,.622,.617)))
            if index in (3,8,13):
                self.ground = tuple(x*y for x,y in zip(self.ground,(.474,.363,.681)))
                self.trim = (.291,.116,.045) if index==3 else (.143,.024,.026)

    def fabric(self, section, *, lined=False):
        key = (section,lined)
        if key not in self.parts:
            facing = None
            if lined:
                nodes = self.fabric('facing').node_tree.nodes
                facing = next(n.image for n in nodes if n.type=='TEX_IMAGE')
            if self.index==0:
                from brocade import indigo
                self.parts[key] = indigo(section,self.ground,facing)
                return self.parts[key]
            self.parts[key] = patterned(self.pattern.name+' '+section,section,
                                        self.motif,self.ground,self.trim,self.gold,
                                        dress=self.ceremony and self.index!=0,lining=facing)
        return self.parts[key]


def shoes(root, c):
    leather = surface('Suede', (.099,.036,.015),.73,grain=267,depth=.00074)
    for side in (-1,1):
        foot = link('Foot',pos=(side*.174,-.121-.019*side,.0),rot=(0,0,side*.373),parent=root)
        if c.index==7:
            from drake import feet
            feet(foot,c)
            continue
        n = 56
        a = np.arange(n)*tau/n
        rows = [(0.,.082,.186,-.101), (.013,.086,.202,-.104),
                (.025,.088,.202,-.104), (.045,.087,.216,-.112),
                (.06,.083,.201,-.104), (.096,.081,.156,-.077),
                (.137,.072,.105,-.036),(.234,.071,.077,.005),(.32,.064,.069,.026)]
        for pairs, material in [(rows[:3],leather),(rows[2:], c.inner)]:
            vs = [(w*cos(t),y+d*sin(t),z) for z,w,d,y in pairs for t in a]
            subdiv(grid('Slipper', vs, n, material, foot, closed=True),2)
        if c.index==0:
            continue
        # A stitched toe cap rolls up into the vamp.
        ellipsoid('Piping', (0.,-.309,.054),(.027,.018,.013),c.metal,foot)
        for t in np.linspace(-2.46,-.68,5):
            cord('Braid',[(w*cos(t)*1.021,y+1.023*d*sin(t),z) for z,w,d,y in rows[2:-1]],
                 .0019,c.gimp,foot)


def bodice(body, c, close=False, joined=False):
    """Gather the surcoat under the belt. Keep the collar outside the neck."""
    if joined:
        if c.index==0:
            return
        heraldry(body,(0.,-.181,1.133),.048,c,point=1.098)
        return
    width = c.build
    a = (pi/2+tau*np.arange(160)/160)[None,:]
    z = np.linspace(1.02,1.554,51)[:,None]
    profile = [1.02,1.115,1.19,1.341,1.432,1.489,1.523,1.54,1.56]
    r = width*np.interp(z,profile,[.178,.174,.192,.208,.223,.235,.207,.124,.092])
    depth = np.interp(z,profile,[.153,.146,.16,.178,.173,.156,.132,.103,.091])
    if close and c.index==0:
        # Continue both green facings over the shoulders inside the disc.
        r = np.interp(z,profile,[.18,.18,.205,.305,.296,.257,.197,.124,.092])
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
    chest = fabric_mesh('Surcoat',vs,c.fabric('coat'),body)
    if c.index==0:
        from turnbacks import still
        facings = still(body, c, vs)
        # The mantle folds inward at the neck. Close its top inside the skin.
        collar = lathe('Cowl',(0.,.01,0.),[(1.531,.106,.084),(1.55,.086,.076),
              (1.555,.074,.069),(1.54,.054,.049)],c.outer,body,n=80)
        return [chest, collar, *facings]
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
    if close and c.index not in (6,7):
        # At the aperture the collar is several hundred pixels wide.
        # Wrap a high row of embroidered silk, edged with two cords.
        neckline(body, c)
        return
    lathe('Collar',(0,-.005,0),[(1.483,.176,.158),(1.54,.116,.107),
          (1.568,.094,.093),(1.565,.078,.083),(1.53,.058,.062),(1.523,.029,.039)],c.outer,body,n=80)


def neckline(body,c):
    length = 172
    a = (pi/2+tau*np.arange(length)/length)[None,:]
    front = np.maximum(0.,-np.sin(a))
    roll = np.linspace(0.,1.,29)[:,None]
    r = np.interp(roll,[0,.22,.34,.52,.69,.9,1],[.165,.193,.169,.131,.106,.088,.070])
    d = np.interp(roll,[0,.22,.34,.52,.69,.9,1],[.120,.157,.15,.118,.107,.104,.095])
    gather = np.cos(a*13 + 9.1*roll)*.0023+.00154*np.sin(31.*a+6.2*roll)
    x = (r+gather)*np.cos(a)
    y = -.029+(d+gather)*np.sin(a)
    z = 1.457+.124*roll**.67-.018*roll**9-.016*front**4-.008*np.cos(3.*a)*np.sin(roll*pi)
    z += .0024*np.sin(19.*a+roll*2.68)+.0038*np.sin(7.*a)
    x += .0042*np.exp(-((roll-.745)/.048)**2)*np.cos(a)
    y += .0032*np.exp(-((roll-.745)/.062)**2)*np.sin(a)
    if c.index in (2,12,13):
        # Two stone settings round the throat. A second, lighter row
        # follows the V of the brocade beneath it.
        peak = np.maximum(-np.sin(a),0.)**4
        z -= .014*peak
        pts = np.stack((x,y,z),axis=2)
        for j,rx,rz,count in [(23,.0042,.0054,20),(16,.0033,.0027,25)]:
            strand = pts[j]*[1.019,1.023,1.]
            cord('Necklet',[tuple(p) for p in list(strand)+[strand[0]]],.00195,
                 c.metal,body,sides=2)
            for i in range(count):
                p = strand[int(len(strand)*(.55+.418*i/(count-1)))]
                k = 1.49 if c.index==12 else 1.02
                ellipsoid('Setting',p,(rx*k,.005,rz*k),c.gimp,body,n=20)
                ellipsoid('Drop',p*[1.02,1.019,1.],(rx*k*.78,.0038,rz*k*.833),c.gem,body,n=20)
    elif c.index in (3,4,11):
        fold = np.cos(a)*np.square(np.sin(a))
        z += roll**1.741*(.022-.029*front**2+.046*fold)
    elif c.index==9:
        z += .007*np.sin(8.*a+.51*roll)*roll
    pts = np.stack((x,y,z),axis=2)
    fabric_mesh('Revers',pts,c.fabric('yoke'),body,thickness=.002)
    for j in (11,19,23,25):
        pts[j,:,0]*=1.014
        pts[j,:,1]=pts[j,:,1]*1.014+.00038
        cord('Gilt piping',[tuple(p) for p in list(pts[j])+[pts[j][0]]],
             .00119 if j in (11,23) else .00062,c.gimp,body,sides=1)
    for j in range(1,length,3):
        p = pts[21,j]
        x,y,z = p
        if y<-.025:
            ellipsoid('Drop',(x*1.025,y*1.025+.001,z),(.0021,.0019,.0025),
                      c.metal if j%2 else c.gem,body,n=12)


def shoe_contact(points):
    """Keep each pleat outside the instep under the long train.

    The floor does not move. Resolve the ankle and the arch in polar
    coordinates about it, with a soft margin for subdividing the mesh.
    The edge can settle on the toe or ride up it, leaving the sole visible.
    """
    x, y, z = points.transpose(3,0,1,2)
    r = np.maximum(.01,np.hypot(x,y))
    toe = (np.abs(x)*.586-y*.810)/r
    normal = np.clip((toe-.825)/.131,0.,1.)
    normal = normal*normal*(3.-2.*normal)
    clear = np.interp(z,[.0,.054,.083,.113,.159,.254,.333,.45],
                      [.405,.443,.429,.407,.353,.301,.258,0.])
    clear -= .018-.018*np.clip(x/.083,-1.,1.)
    d = np.maximum(.0,clear-r+.026)
    d = np.where(d<.052,d*d/.104,d-.026)
    points[:,:,:,:2] *= (1.+normal*d/r)[...,None]


class Train:
    """The pleated base garment, also used when fitting sleeves offline."""
    rows, cols = 49, 192

    def __init__(self, take, *, joined=False):
        self.build = take.build
        self.role = take.role
        targets = np.stack([self.form(p,i/FPS) for i,p in enumerate(take.poses)])
        self.frames = take.settle(simulate(targets))
        shoe_contact(self.frames)
        if joined:
            # Gather the tops of the pleats under the sash. The pelvis
            # turns further than the chest during the defensive bow.
            # Leave the part that collides with the sleeves untouched.
            fold = self.frames[:,-4:]
            center = fold.mean(axis=2,keepdims=True)
            tuck = np.array([.025,.073,.121,.146])[None,:,None,None]
            fold += (center-fold)*tuck
        self.frames[:,:,:,2] = np.maximum(.001,self.frames[:,:,:,2])
        if take.ritual and take.index==0:
            # Lift at the foot in front, draw the deep folds into the train.
            self.frames[:,:,:,2] += .033*(np.maximum(0.,-self.frames[:,:,:,1])/.515)**2
            x,y,z = self.frames.transpose(3,0,1,2)
            lower = np.maximum(0.,1.-z)
            x += .211*np.minimum(0.,x-.067)*lower
            tail = np.maximum(0.,(y-.363*x))**1.47*lower**2
            x -= .423*tail
            y += .447*tail

    def form(self,p,t):
        a = (pi/2+np.arange(self.cols)*tau/self.cols)[None,:]
        v = np.linspace(0.,1.,self.rows)[:,None]
        knee = np.exp(-((v-.42)*4.9)**2)
        g = response(t)[1] if self.role=='defend' else 0.
        if self.role=='surrender':
            g = response(min(t,185./60.))[1]
        flare = (1.-v)**1.38
        front, back = np.maximum(0.,-np.sin(a)),np.maximum(0.,np.sin(a))
        f = (1-v)
        # Soft irregular pleats leading up from the shoes. Their angular
        # phase stays anchored at the waist as the robe swings out.
        ripple = .064*np.sin(7*a-.76*v)+.104*np.sin(3*a+1.64*v)
        u = a+.87*ripple*f+.022*np.sin(6*v+3*a)+.021*p.gust*f*np.sin(v*pi)*np.cos(2*a)
        pleat = np.sin(16*u+.64*v)+.731*np.sin(11*u-1.8*v)+.368*np.cos(29*u+3*v)
        tension = g*knee*(.028*np.sin(32*v+4*np.cos(a*2))+.021*np.cos(14*v+7*a))
        radius = 1.+(.119-.082*v)*pleat+tension
        # Push two narrow rolls out of each deep pleat near the floor.
        radius += f**4*.034*np.cos(32*u+.75)
        x = (.177+.309*flare)*self.build*radius*np.cos(a)
        y = (.153+.342*flare+.137*back*flare-.045*front*flare)*radius*np.sin(a)
        # Lift only the front edge above the embroidered slippers.
        toe = np.exp(-((np.abs(np.cos(a))-.591)/.184)**2)*front
        z = .006+(.011+.017*np.sin(10*a+1.)+.096*toe+.011*front**5)*f**6
        z = np.maximum(.001,z)+v*(p.hip.z+.069)
        if self.role in ('study','vortex','summon'):
            z += .005*f**3*front**3
        z += (.018+.023*g)*knee*np.sin(4*a+4*v)*front
        w = np.clip((v-.4)/.6,0.,1.)
        w = w*w*(3.-2.*w)
        offset = np.stack((x,y,np.zeros_like(x)),axis=2)
        mov = np.asarray(p.spine.to_matrix())
        crossing = offset+(offset@mov.T-offset)*w[...,None]
        shift = np.clip((v-.16)/.84,0.,1.)
        shift = shift*shift*(3.-2.*shift)
        x = p.hip.x*shift-(.008+.00046*p.gust+.002*sin(2*t))*f**2
        y = .018+(p.hip.y-.018)*shift-.047*g*knee+.00071*p.gust*f**2
        y = y-.039*np.cos(a)*f**2-.044*front**3*knee
        return (crossing+np.stack((x+0*a,y,z),axis=2)).astype(np.float32)


class Rope:
    """Two courses of twisted brown cord, a fixed knot and two free ends."""
    def __init__(self, root, coat, lapels, take):
        from cincture import Ends
        from surcoat import PANELS

        self.waist = coat.cloth[:, PANELS[:, 1]]
        self.ends = Ends(take, self.waist, lapels).simulate()
        hemp = surface('Hemp', (.317, .086, .023), .64, grain=119, depth=.0008)
        light = surface('Flax', (.516, .188, .043), .59, grain=215, depth=.0011)
        self.cords = []
        for i, path in enumerate(self.paths(0)):
            size = .0058 if i<4 else .009
            self.cords.append(cord('Cincture', path, size, hemp if i%2 else light, root, sides=1))

    def paths(self, n):
        from cincture import Ends, belt, finish

        center, high, axis, knot = belt(self.waist[n])
        a = np.linspace(0., 33*tau, len(center))[:, None]
        twist = .0043*(np.cos(a)*high+np.sin(a)*axis)
        for sign in (-1., 1.):
            for dy in (-1., 1.):
                yield center+sign*.008*high+dy*twist
        for part in np.split(self.ends[n], [Ends.count[0]]):
            yield finish(part)
        for sign in (-1., 1.):
            a = np.linspace(-pi, pi, 24)[:, None]
            yield knot+.017*high*np.cos(a)+.019*axis[len(axis)//4]*np.sin(a)+[sign*.009, 0., 0.]

    def pose(self,n):
        for ob,points in zip(self.cords,self.paths(n)):
            line = ob.data.splines[0].points
            line.foreach_set('co',np.c_[points,np.ones(len(points))].astype(np.float32).ravel())
            ob.data.update_tag()


class Skirt(Train):
    def __init__(self, root, c, take, folder=tailoring.CLOTH):
        motion = tailoring.read(take,folder,full=True)
        self.joined = motion.ndim==3
        super().__init__(take,joined=self.joined)
        shoes(root,c)
        self.sleeves = tailoring.sleeves(motion)
        if self.joined:
            from surcoat import Coat
            self.coat = Coat(root,c,motion)
        self.cloth = fabric_mesh('Train',self.frames[0],c.fabric('skirt'),root,inside=c.inner)
        self.rope = None
        if c.index==0:
            from turnbacks import Front
            self.lapels = Front(root, c, self.coat.cloth, self.frames)
            self.rope = Rope(root, self.coat, self.lapels, take)
            self.front = []
            return
        # Two turned front edges above the skirt. Follow the deflection of
        # each pleat of the underskirt and let the shorter leaf show its gold
        # lining as the long one rolls over it at the bottom.
        self.front = [fabric_mesh('Orphrey',self.panel(0,s),c.fabric('orphrey'),
                                   root,inside=c.inner,closed=False,reverse=s<0,thickness=.003)
                      for s in (-1,1)]

    def panel(self,n,sign):
        f = np.linspace(0.,1.,61)[:,None]
        x = np.linspace(0.,1.,22)[None,:]
        angle = .004+.206*x-.032*(1.-f)**3
        height = (.112 if sign<0 else .038)+.037*np.cos(x*4.-2.)+.011*np.sin(x*11.+.8)
        v = (f+(1.-f)*height)*(self.rows-1)
        u = (self.cols/2.+sign*angle*(self.cols/tau))
        row = np.minimum(v.astype(int),self.rows-2)
        col = u.astype(int)
        frame = self.frames[n]
        def line(i):
            return frame[i,col]+(frame[i,col+1]-frame[i,col])*(u-col)[...,None]
        ribbon = line(row)+(line(row+1)-line(row))*(v-row)[...,None]
        bend = np.sin(x*6.21+.97*f+sign*1.04)
        margin = (.024+.022*(1-f)*bend+.026*(1.-f)**3)
        ribbon[:,:,1] -= margin*(.23+.77*np.sin(f*pi*.79+.701))
        ribbon[:,:,1] -= (.018 if sign<0 else .006)*(1.-f**2)
        ribbon[:,:,1] += .022*f**9
        return ribbon

    def pose(self,index):
        if self.joined:
            self.coat.pose(index)
        if self.rope:
            self.lapels.pose(index)
            self.rope.pose(index)
        fit(self.cloth,self.lapels.lining(index) if self.rope else self.frames[index])
        for cut,sign in zip(self.front,(-1,1)):
            fit(cut,self.panel(index,sign))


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
    short = not take.ritual
    depth = .33+(.205 if short else .537 if side<0 else .757)*v**1.47
    depth += .114*np.sin(pi*v)
    if take.index==0 and not short:
        depth += .039*np.sin(pi*v)**2-.052*v**2 if side<0 else .039*np.sin(pi*v)**2+.042*v**2
    if take.index==0 and take.ritual:
        if side<0:
            depth -= .343*v**1.6+.283*np.sin(pi*v)**1.36
        else:
            depth -= .215*v**1.12+.31*np.sin(pi*v)**1.3
    if take.role == 'summon' and side > 0:
        # The casting palm passes lower than it does above the book.
        # Cut a shorter bell so the hem clears the paving at rest.
        depth -= .151*v**1.91
    p = take.place(t)
    m = np.asarray(p.spine.to_matrix())
    return centre@m.T+np.asarray(p.chest()),depth


def tailored_mesh(name,points,mat,parent,inside):
    """Keep the exact simulated diagonals, including at a sharp fold.

    The high-resolution weave and the smooth normals are continuous
    across the seam. Geometry and UVs use exactly the same triangles.
    """
    from craft import mesh, thicken
    rows,cols = points.shape[:2]
    faces = tailoring.tube(rows,cols)
    ob = mesh(name,points.reshape(-1,3),faces.tolist(),mat,parent)
    # Around a tapered sleeve equal angles cover very different distances.
    # Measure before the first exposure and let the lace follow that cut.
    closed = np.concatenate((points,points[:,:1]),axis=1)
    width = np.linalg.norm(np.diff(closed,axis=1),axis=-1).mean(axis=0)
    u = np.r_[0.,np.cumsum(width)/width.sum()]
    v = np.linspace(0.,1.,rows)
    row,col = divmod(faces,cols)
    wrap = (col==cols-1).any(axis=1,keepdims=True)
    uv = np.stack((u[np.where(wrap & (col==0),cols,col)],v[row]),axis=-1)
    ob.data.uv_layers.new(name='Cut').data.foreach_set('uv',uv.astype(np.float32).ravel())
    thicken(ob,.0014)
    lining = ob.modifiers[-1]
    lining.offset = 0.
    ob.data.materials.append(inside)
    lining.material_offset = lining.material_offset_rim = 1
    return ob


def spread_fingers(palm, side):
    """Let the outside fingers fold first. Keep the thumb and index open."""
    mesh = palm.hand.data
    rest = mesh.shape_keys.key_blocks['Rest']
    v = np.array([tuple(p.co) for p in rest.data])
    x, y, z = v.T
    x = -x*side
    flex = np.clip((-z-.078)/.093,0.,1.)
    little = np.clip((.041-x)/.084,0.,1.)
    thumb = np.clip((x-.054)/.014,0.,1.)
    t = np.maximum(-z-.094,0.)*(1.-thumb)
    r = .083-.044*little
    arc = t/r
    hand = v.copy()
    hand[:,1] += (r-y)*(1.-np.cos(arc))
    hand[:,2] += t-(r-y)*np.sin(arc)
    hand[:,0] *= 1.-(.13+.24*little)*flex
    hand[:,1] += .018*thumb*flex
    hand[:,0] -= side*.036*thumb*flex
    for pt, co in zip(palm.curl.data,hand):
        pt.co = co
    return x,y,z


class Bell(Sleeve):
    """The same hand, fingers and inner sleeve as the tower performance."""
    rows, cols = 57, 104

    def __init__(self,side,library,body,c,take,skirt):
        self.skirt = skirt
        self.take, self.c = take,c
        braid = c.gimp
        lining = c.inner
        if c.index==0:
            braid = c.fabric('binding') if skirt and skirt.joined else c.outer
        super().__init__(side,library,body,c.outer,lining,braid,c.skin)
        self.digits = None
        if c.index == 0 and take.role=='vortex' and side>0:
            self.hand.active_material = surface('Upturned palm',(.284,.073,.034),.76,grain=93,depth=.00073)
        if c.index not in (6,7) and take.role in ('study','summon'):
            self.palm(side)
        if c.index==6:
            from ossuary import Bones
            self.digits = Bones(self)
        if c.index==7:
            from drake import Talons
            self.digits = Talons(self)

    def palm(self, side):
        from craft import bsdf, mix, rgb_ramp, shader_node, variation
        x,y,z = spread_fingers(self,side)
        mesh = self.hand.data
        if self.c.index != 0:
            base = rgb(self.c.pattern.skin)
            self.hand.active_material = surface('Open hand',tuple(x*(.424 if self.c.index in (9,11) else .332) for x in base),.587,grain=57,depth=.00072)
            return
        # Crease the palms along the knuckles and thumb pad.
        pad = np.clip((y+.006)*46.,0.,1.)
        thenar = np.exp(-((x-.004+.5*(z+.068))/.011)**2-((z+.064)/.036)**2)
        crease = np.exp(-((z+.086-.18*x)/.007)**2)
        crease += .67*np.exp(-((z+.069+.32*x)/.006)**2)
        fold = sum(np.exp(-((z+base-.32*np.abs(x-.017))/.005)**2) for base in (.126,.153,.181))
        weight = .57-.47*pad*(thenar+crease)-.24*fold
        weight += .24*pad*np.sin(123.*z-21.*x)
        channel = mesh.attributes.new('Palm','FLOAT','POINT')
        channel.data.foreach_set('value',weight.astype(np.float32))
        skin = surface('Palm',(.277,.083,.037),.54,grain=57,depth=.00083)
        f = shader_node(skin,'Attribute',attribute_name='Palm').outputs['Fac']
        hue = rgb_ramp(skin,f,[(.04,(.095,.024,.008)),(.56,(.37,.122,.052)),(.95,(.647,.263,.119))])
        bsdf(skin,'Base Color',mix(skin,hue,(.751,.69,.604),variation(skin,29.),'MULTIPLY'))
        self.hand.active_material = skin

    def tailor(self,body,cloth,lining,braid):
        c = self.c
        if self.skirt:
            self.move = self.skirt.sleeves[tailoring.SIDES.index(self.side)]
            if self.skirt.joined:
                self.outer = None
                return
            near = c.index==0 and self.take.role=='study' and self.side<0
            section = 'near sleeve' if near else 'bell' if c.index==0 and self.take.ritual else 'sleeve'
            self.outer = tailored_mesh('Hanging bell',self.cloth(0),c.fabric(section),
                                       body,c.fabric('facing'))
        else:
            # Only the head and shoulder line appear in the vision aperture.
            self.move = self.short_sleeve()
            if c.index==0:
                self.outer = None
                return
            self.outer = fabric_mesh('Shoulder',self.cloth(0),c.fabric('sleeve'),
                                     body,inside=c.fabric('facing'),thickness=.0039)

    def short_sleeve(self):
        """Gathered defensive and court sleeves use the tower's drape guides."""
        side = self.side
        frames = self.take.count
        layers = np.linspace(0.,1.,9)[:,None,None]
        v = np.linspace(0.,1.,self.rows)[:,None]
        def pattern(t):
            center,drop = fall(self.take,max(0.,t),side,self.rows)
            return center[None]-layers*drop*np.array([0.,0.,1.])
        def wind(t):
            gust = self.take.place(max(0., t)).gust
            # A slight updraft catches the outer silk. The free edge
            # folds back towards the wizard as the light grows.
            return layers*v*np.array([-.37*gust,.644*gust,.059*gust])
        return self.take.settle(suspend(pattern,frames,wind=wind,drag=6.))

    def cloth(self, index):
        pose = self.take.poses[index]
        if self.skirt:
            points = self.move[index]
            return (points-np.asarray(pose.chest()))@np.asarray(pose.spine.to_matrix())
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
        along += ((-.057 if self.side>0 else .051)*v-.011)*loose*np.sin(a)+.009*v*np.sin(8*a)
        along += .028*v**3*(1.-q)
        height = crown-q*(crown+depth)
        height += .007*pleats*(1.-q)+loose*(.029*np.sin(5*a+1.1)+.014*ribs)*v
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
        hand = 1.138 if self.c.index==0 else 1.151
        self.wrist.scale = (hand if self.take.ritual else 1.066,)*3
        self.curl.value = curl
        if self.digits:
            self.digits.pose(curl)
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
        i = int(.84*(len(cloth)-1))
        j = round(cloth.shape[1]*.135)
        point = .68*cloth[i,0]+.16*(cloth[i,j]+cloth[i,-j])
        tube += (point-p)[None,None,:]*(.68*radii**1.48)[...,None]
        fit(self.forearm,tube)
        if self.outer is not None:
            fit(self.outer,cloth)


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
        if take.ritual and c.index:
            heraldry(body,(-.202,-.312,1.427),.043,c,-.13,point=1.16)
        for s in (-1.,1.):
            pos = (s*.163*c.build,-.236,1.432)
            self.pins.append(heraldry(body,pos,.042 if s<0 else .022,c,s*.237))
        self.cape = fabric_mesh('Shoulder cloak',self.tippet(0),c.fabric('brooch collar' if c.index==0 and take.role=='study' else 'collar'),body,
                                inside=c.inner,thickness=.004)
        self.train = fabric_mesh('Mantle',self.gores(0),c.fabric('mantle'),root,
                                 inside=c.inner,closed=False,reverse=True,thickness=.0046)
        for i in (range(2) if c.index not in (0,9,11) and not take.ritual else ()):
            cord('Swag',[((.156*c.build)*cos(a),-.23-.015*sin(a),1.437-(.117+i*.023)*sin(a))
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
        crease = (.983*np.sin(20*v+3.1*dist+3*front)+.53*np.cos(37*v+2.1*dist)
                  +.33*np.sin(67*v+4.71*dist))
        fillet = .013*crease*np.sin(pi*v)**.69
        if self.c.index==0 and self.take.role=='study':
            shoulder = np.clip((-side-.17)/.61,0.,1.)
            fillet += .015*shoulder*crease*np.sin(pi*v)**.52
        x = .083+(.185+.063*dist)*np.sin(drape*pi*.477)+fillet
        y = .099+(.113+.044*behind)*np.sin(drape*pi*.59)+fillet
        # The two sleeves can move to different heights. Sample the upper
        # fold at each shoulder and carry the tippet up with it.
        wrists = [self.take.arm(s,n/FPS)[2][2] for s in (-1,1)]
        lifted = np.where(side<0,wrists[0],wrists[1])-1.31
        z = 1.566-drape*(.164+.08*behind+.139*behind**2+.017*dist**6)-.034*front
        z += (.241*lifted+.012)*dist**5*drape
        z += (.023*np.cos(11*a+v*6.)+.033*np.cos(5*a+v*4.))*drape**2*behind
        z += (.017*crease+.018)*dist**2*np.sin(pi*v)+.05*dist**4*np.sin(pi*drape)
        z -= .009*front**2*np.sin(pi*v)
        z += front*drape*(.034-.048*gather)
        z -= .021*front**5*np.sin(drape*pi*.6)
        x = x*side*(.68+.32*self.c.build)
        y = .02+y*np.sin(a)-.026*front*drape-.023*front**2
        if self.c.index==0 and self.take.role=='study':
            # Let the folds spring out over the sleeve head and fall below the pin.
            mantle = shoulder*np.sin(pi*drape)**.441
            x -= mantle*.031
            y -= mantle*.037
            z += .017*mantle-.043*front*drape*(side+.41)**2
        return np.stack((x,y,z),axis=2)

    def gores(self,n):
        p = self.take.poses[n]
        t = n/FPS
        f = np.linspace(0.,1.,81)[:,None]
        w = np.linspace(0.,1.,self.cols)[None,:]
        # Open the mantle in front, restrained at each brooch.
        d = 1.-f
        span = 1.148+.377*d+.059*np.sin(pi*f)**2
        a = np.pi/2+(np.pi-span)*(1.-2.*w)
        side = np.cos(a)
        back = np.maximum(0.,np.sin(a))
        r = .062*np.sin(a*17.+6*f)+.044*np.cos(11*a-2.8*f)+.021*np.sin(29*a+f*2.9)
        sweep = .124*f*(1.-f)
        k = d**2.011
        x = (.187+.336*k+.117*d+.023*np.sin(7*f))*self.c.build
        y = .193+.266*k+.141*d+.129*back*k
        x = (x*(1.+r)+sweep)*side
        y = .041+(y*(1.+r)+sweep)*np.sin(a)
        z = .001+(.021+.014*np.sin(12*a)+.014*np.sin(21*a))*k
        z += .023*(1-back)**3*d
        z += f*(p.hip.z+.315)+.029*np.sin(4*a+1.2*f)*d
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
        rate = tau*FPS/BREATH if self.take.role=='vision' else 2.51
        if self.take.role=='vortex':
            rate = 4.*tau/9.
        pts[:,:,1] += d**2*(.009*p.gust+.015*sin(t*rate))
        pts[:,:,2] = np.maximum(.002,pts[:,:,2])
        return pts

    def pose(self,n):
        fit(self.cape,self.tippet(n))
        fit(self.train,self.gores(n))
