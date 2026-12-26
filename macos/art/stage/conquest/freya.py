"""Freya's amber hair, beadwork, fur and two articulated falcon wings."""
from math import cos, pi, sin, tau
from random import Random

from mathutils import Matrix
import numpy as np

from anatomy import smooth, turn
from brocade import fabric_mesh, fit
from craft import cord, ellipsoid, grid, lathe, link, subdiv, surface
from drape import unit
from plumage import vane
from regalia import Bands, Fleece, Wrap, spring
from tresses import lustre


def likeness(v,neutral,flush,stubble,*,close=False):
    """Shape the jaw and cheeks from the neutral scan, retaining the eyelids."""
    from faces import flesh, gauss, unit
    x,y,z = neutral.T
    ax = np.abs(x)
    front = unit((52.-y)/48.)
    lip = gauss(z,-72.,11.)*unit((-y-7.)/14.)
    nose = gauss(ax,0.,16.)*gauss(z,-35.,21.)*front
    cheek = gauss(ax,39.,21.)*gauss(z,-35.,21.)*front
    sweep = gauss(z,-89.,32.)*unit((116.-y)/91.)
    corners = gauss(ax,24.,14.)*gauss(z,-72.,14.)*front
    temple = gauss(ax,52.,18.)*gauss(z,8.,21.)*front
    eyes = gauss(ax,32.,21.)*gauss(z,-1.,12.)*front
    v[:] = neutral
    v[:,0] *= 1.-.236*sweep-.131*nose+.197*corners+.021*cheek
    v[:,1] += 3.61*nose-4.13*cheek+.81*temple
    v[:,1] -= 3.28*gauss(ax,41.,22.)*gauss(z,-59.,21.)*front
    v[:,1] += .56*corners-2.12*lip*gauss(ax,0.,19.)
    v[:,2] += 15.42*unit((-z-26.)/69.)*unit((119.-y)/87.)
    v[:,2] += (4.34+.841*np.sign(x))*corners+nose*3.57+temple*1.23
    v[:,2] += (z+72.)*.589*lip*gauss(ax,0.,23.)
    v[:,2] += (.74-1.51*unit((z+2)/3))*eyes
    v[:,2] += (.42*gauss(ax,0.,11.)+.26)*gauss(z,-65.,5.)*front
    v[:,1] -= 1.7*gauss(ax,2.,7.)*gauss(z,-30.,11.)*front
    v[:,1] += 2.21*gauss(ax,11.,5.)*gauss(z,-39.,6.)*front
    v[:,1] += 1.53*eyes
    v[:,1] -= 1.16*gauss(ax,23.,20.)*gauss(z,16.,12.)*front
    stubble[:] = .642*gauss(z,6.,6.)*gauss(ax,35.,16.)*front+.16*eyes
    stubble += .17*gauss(z,8.3+.131*(ax-32.),2.9)*gauss(ax,33.,17.)*front
    v[:,1] += .93*gauss(z,9.,3.)*gauss(ax,34.,15.)*front
    v[:,1] -= 1.42*gauss(ax,34.,18.)*gauss(z,-10.,5.)*front
    stubble += .371*gauss(ax,9.,5.)*gauss(z,-42.,3.8)*front
    stubble += .203*gauss(z,-8.,2.)*gauss(ax,34.,16.)*front
    edge = 8.32-4.87*(ax/22.)**2
    edge += 1.1*gauss(ax,6.,3.)-1.52*gauss(ax,0.,3.6)
    lipstick = unit((edge-np.abs(z+72.3)+1.3)*.82)*unit((25.-ax)/4.)*unit((-y-10.)/5.)
    flush[:] = unit(.32*cheek+.083*nose+.897*lipstick)
    if close:
        # Round the jaw below the smiling cheek. Lift the centre
        # of the upper lip to expose the lower edge of the incisors.
        chin = gauss(z,-101.,23.)*unit((99.-y)/75.)
        apple = gauss(ax,35.,23.)*gauss(z,-50.,27.)*front
        cheek_line = gauss(ax,28.,21.)*gauss(z,-80.,21.)*front
        v[:,0] *= 1.-.084*chin+.011*apple+.046*cheek_line
        v[:,1] += 1.1*chin-2.1*apple-2.43*cheek_line
        v[:,2] += 3.99*chin+1.07*apple+1.46*corners
        v[:,2] += 1.68*gauss(ax,2.,10.)*gauss(z,-70.,5.)*front
        v[:,1] -= 1.87*gauss(ax,11.,5.)*gauss(z,-68.,5.)*front
        v[:,2] -= 1.27*gauss(ax,0.,12.)*gauss(z,-30.,14.)*front
        v[:,2] += 1.37*gauss(ax,44.,9.)*gauss(z,1.,8.)*front
        flush[:] = unit(flush-.033*lipstick+.137*cheek)
        stubble[:] = unit(stubble+.219*gauss(ax,36.,17.)*gauss(z,7.,5.)*front)
    # The lower edge fits inside the animated throat.
    taper = unit((-z-111.)/39.)
    v[:,0] *= 1.-.95*taper
    v[:,1] += (56.-v[:,1])*.97*taper
    v[:,2] += np.maximum(0.,-v[:,2]-130.)*.981
    return flesh(False,skin=(.692,.335,.188),lips=(.328,.039,.053))


def smile(head):
    # The two front teeth continue behind the upper lip. Only their lower
    # edges catch the light when the lip seal releases on a breath.
    enamel = surface('Ivory',(.331,.281,.24),.365,glow=.033)
    for side in (-1,1):
        for j in range(3):
            centre = (side*(.0033+.0061*j),-.0256+.00204*j*j,-.0614+.00084*j)
            ellipsoid('Incisor',centre,(.0048,.002,.0077),enamel,head,n=16)


def waves(look,length,*,tucked=False):
    """A low side part, the right ear tucked back and loose front locks.

    Knot three separates the locks that fall over the front of the shoulder
    from those combed behind the ears. The roots turn with the skull.
    """
    # Turning to the incoming creature brings the near temple across her
    # eye. Comb that side back too, leaving the cheek locks free.
    loose = 0 if tucked else 36
    rng = Random(335)
    for side in (-1,1):
        # Sweep from the part to a broad wave that turns over the ear.
        for i in range(111):
            u = (i+rng.random())/111.
            h = rng.uniform(-3.,4.)
            jitter = rng.uniform(-5.,5.)
            y = -18.+123.*u**1.47
            z = np.interp(y,[-16.,-8.,5.,19.,44.,78.],[52.,68.,85.,96.,106.,112.])
            part = -26.+14.*u
            end = length*rng.uniform(.89,1.16)
            ahead = i<(loose if side<0 else 3)
            x = 87.+jitter+6.*u
            if ahead:
                tail = [(side*x,-22.+.46*y,19.+h),
                        (side*(x-4.),-34.+.7*y,-48.+jitter),
                        (side*(x-19.),-32.+.73*y,-118.+jitter),
                        (side*(x-24.),-61.+.69*y,-185.+h),
                        (side*(x-37.),-94.+.8*y,-end)]
            else:
                depth = 47.+.78*y
                tail = [(side*(x-6.),depth,41.+h),
                        (side*(x+2.),depth+12.,-39.+jitter),
                        (side*(x+4.),depth+4.,-119.+jitter),
                        (side*(x+29.),depth+19.,-191.+h),
                        (side*(x+44.),depth+59.,-end)]
            yield [(part,y+1.,z+6.),
                   (part+side*(10.+7.*u),y-14.,min(z+24.,126.)+h),
                   (side*(29.+12.*u),y-10.,108.+16.*u-16.*(1.-u)**3+h),
                   (side*(64.+14.*u),min(-4.,y) if ahead else max(10.,y+13.),77.+h-14.*u)]+tail
        # Fill the temple with a return behind the post of the earring.
        for i in range(44):
            u = (i+rng.random())/44.
            x = -26.+(68.*side+26.)*u
            z = 51.+11.*sin(1.14*pi*u)-16.*u**3
            y = look(x,z)
            k = rng.uniform(-4.,4.)
            d = 20.*u+k
            yield [(x,y+2.,z),
                   (x+side*12.,y-6.,z+14.-21.*u),
                   (side*(47.+25.*u),-7.+d,z+22.-34.*u),
                   (side*(74.+6.*u),23.+d,61.-49.*u),
                   (side*83.,55.+d,19.-39.*u),
                   (side*(93.+k),73.+d,-46.+k),
                   (side*(95.+k),68.+d,-103.+k),
                   (side*(127.+k),75.+d,-179.+k),
                   (side*(154.+k),111.+d,-length*(.77+.21*u))]
        # Two sweeps come out of the part. The long right sweep opens
        # over the ruby earring. The short left one crosses the temple.
        for i in range(34):
            t = (i+rng.random())/34.
            h = rng.uniform(-3.,3.)
            x = -15.+6.*t
            root = (x,-13.+10.*t,56.+22.*t+h)
            if side==1:
                yield [root,(-3.+7.*t,-39.+8.*t,76.+20.*t+h),
                       (35.+12.*t,-36.+5.*t,39.+38.*t+h),
                       (76.+12.*t,22.+16.*t,13.+41.*t+h),
                       (88.+11.*t,68.+18.*t,2.+33.*t+h),
                       (97.+10.*t,85.+21.*t,-29.+41.*t+h),
                       (106.+4.*t,66.+18.*t,-79.+21.*t+h),
                       (143.+12.*t,68.+24.*t,-147.+12.*t),
                       (184.+17.*t,113.+24.*t,-length*(.77+.08*t))]
            else:
                yield [root,(-36.+3.*t,-34.-4.*t,61.+19.*t+h),
                       (-55.+3.*t,-36.-3.*t,42.+27.*t+h),
                       (-62.-14.*t,-34.+5.*t,9.+32.*t+h),
                       (-73.-17.*t,-36.+7.*t,-32.+15.*t+h),
                       (-85.-14.*t,-30.+4.*t,-72.+14.*t+h),
                       (-82.-16.*t,-31.+13.*t,-118.+21.*t+h),
                       (-92.-18.*t,-52.+29.*t,-177.+12.*t),
                       (-85.-17.*t,-78.+38.*t,-length*(.84+.11*t))]
        # Layered back of the head. These ends are free to lift in the gust.
        for i in range(62):
            q = (i+rng.random())/62.*pi*.5
            x,y = side*sin(q),cos(q)
            z = 112.*y
            k = rng.uniform(-6.,9.)
            j = rng.uniform(-7.,8.)
            yield [(x*74.,68.+k,z-8.),(x*79.,83.+k,z+7.+j),
                   (x*87.,110.+k,z+10.+j),(x*96.,99.+81.*y+k,z*.68+6.+j),
                   (x*101.,105.+85.*y+k,26.+j),(x*111.,97.+109.*y+k,-46.+j),
                   (x*115.,105.+103.*y+k,-115.+j),(x*143.,114.+106.*y+k,-194.+j),
                   (x*148.,121.+124.*y+k,-length*rng.uniform(.89,1.18))]


def earrings(head,c):
    red = surface('Ruby',(.643,.003,.036),.23,.299,glow=.046)
    blue = surface('Lapis',(.012,.173,.968),.21,.266,glow=.122)
    for side in (-1,1):
        hook = link('Ear wire',pos=(side*.077,.036,-.034),rot=(0.,0.,side*.644),parent=head)
        ellipsoid('Setting',(0.,.002,.006),(.006,.005,.007),c.gimp,hook,n=16)
        cord('Wire',[(0.,.019,.014),(0.,.002,.006),(0.,-.01,-.009)],.0018,c.gimp,hook)
        pivot = link('Drop',pos=(0.,-.01,-.007),parent=hook)
        for j in range(3):
            ellipsoid('Ruby',(0.,0.,-.012*j),(.0074,.007,.0074),red,pivot,n=18)
        for h in (-.032,-.078):
            ellipsoid('Cap',(0.,0.,h),(.0082,.0082,.0033),c.gimp,pivot,n=16)
        lathe('Lapis drop',(0.,0.,-.079),[(0.,.004,.004),(.006,.009,.009),
              (.039,.007,.007),(.05,.003,.003)],blue,pivot,n=12)
        yield pivot


def collar(body,gold):
    colors = [surface('Gem',rgb,.24,.312,glow=.066) for rgb in (
        (.017,.355,.059),(.911,.836,.697),(.009,.426,.941),(.021,.197,.834),(.817,.001,.036))]
    for row,mat in enumerate(colors):
        for j in range(23-2*row):
            t = -1.+2*j/(22-2*row)
            x = t*(.098-.004*row)
            y = -.093+.134*abs(t)**2.62-.008*row
            z = 1.526-.013*row+(.028+.008*row)*abs(t)**1.1
            stone = colors[2+((row+j)%2)] if abs(t)<.366 and row<4 else mat
            ellipsoid('Bead',(x,y,z),(.0071,)*3,stone,body,n=12)
    crystal = surface('Quartz',(.574,.76,.941),.21,.232,glow=.061)
    drop = link('Drop',pos=(0.,-.137,1.48),rot=(.261,0.,0.),parent=body)
    ellipsoid('Socket',(0.,0.,-.005),(.009,.008,.008),gold,drop,n=14)
    lathe('Pendant',(0.,0.,-.047),[(0.,.001,.001),(.009,.009,.009),
          (.032,.011,.011),(.043,.003,.003)],crystal,drop,n=9,flutes=5)


def bodice(body,hide,fur):
    a = (pi/2-np.arange(128)*tau/128)[None,:]
    t = np.linspace(0.,1.,31)[:,None]
    s,c = np.sin(a),np.cos(a)
    front = np.maximum(0.,-s)
    dip = front**14
    scallop = np.sin(2.*a)**2*front
    upper = 1.405+.038*front-.049*dip+.017*scallop
    lower = 1.28+.029*c*c+.012*dip-.019*scallop
    level = upper*(1.-t)+lower*t
    u = (.154+.004*np.sin(t*4.)-.015*t)*c
    x = u*(1.+.036*np.cos(11.*a+1.7*t))
    depth = .108+.013*np.sin(t*pi)+front*(.021+.023*np.sin(t*pi)-.032*dip+.019*scallop)
    y = -.008+s*depth*(1.+.103*c*c)+.006*np.sin(13.*a+3.*t)
    form = np.stack([x,y,level],axis=-1)
    fabric_mesh('Fur bodice',form,hide,body,thickness=.009)
    Fleece(body,fur,form,14411,.025,.00034,567)
    Fleece(body,fur,form[:8],4401,.029,.00035,378,reverse=True)


class Skirt(Wrap):
    """Fit the gold belt and its nine hammered scales to the fur waist."""
    def __init__(self,root,figure,hide,fur,gold,edge):
        super().__init__(root,figure,hide,1.052,.186,fur=fur)
        net = self.band(0,self.points(0))
        self.girdle = fabric_mesh('Girdle',net,gold,root,thickness=.006)
        self.scales = []
        for j in range(9):
            scale = lathe('Belt scale',(0.,0.,0.),[(-.032,.002,.002),(-.021,.014,.01),
                          (.017,.012,.008),(.023,.005,.005)],edge,root,n=14)
            scale.rotation_mode = 'QUATERNION'
            self.scales.append((40+6*j,scale))

    def band(self,n,net):
        # Follow the low V in the front of the wrap. Turn back both edges,
        # keeping the lower lip above the guard hairs as the hips rotate.
        spin = self.figure.poses[n].spin
        a = pi/2-np.arange(net.shape[1])*tau/net.shape[1]
        out = np.stack([np.cos(a),np.sin(a),np.zeros_like(a)],axis=1)@spin.T
        h = np.linspace(0.,1.,13)[:,None,None]
        band = net[0]+(net[3]-net[0])*h+(.031-.031*h)*spin[:,2]
        band += out*(.001+.011*h)
        band[[0,1,-2,-1]] += .0035*out
        return band

    def pose(self,n):
        net = self.points(n)
        fit(self.wrap,net)
        self.pile.fit(net)
        band = self.band(n,net)
        fit(self.girdle,band)
        for i,scale in self.scales:
            z = unit(band[0,i]-band[-1,i])
            y = unit(np.cross(band[6,i+2]-band[6,i-2],z))
            scale.location = band[6,i]-.008*y
            scale.rotation_quaternion = Matrix(np.column_stack([np.cross(y,z),y,z])).to_quaternion()


def lining(figure,hide,leather):
    """Continuous leather lining below the pile, including in silhouette."""
    figure.skin.data.materials.append(hide)
    figure.skin.data.materials.append(leather)
    arm = figure.weights[:,[1,2,6,7]].sum(axis=1)
    ids = []
    for face in figure.faces:
        k = list(face)
        z = figure.neutral[k,2].mean()
        layer = 0
        if arm[k].mean()<.24:
            x,y = figure.neutral[k,:2].mean(axis=0)
            radius = max(.001,np.hypot(x,y))
            front = max(0.,-y/radius)
            side = abs(x/radius)
            if 1.293<z<1.392 or .813+.097*side**3<z<1.024-.072*front**4:
                layer = 1
            if z<.433:
                layer = 2
        ids.append(layer)
    figure.skin.data.polygons.foreach_set('material_index',np.asarray(ids,np.int32))


def foot(parent,side,heel,leather,welt):
    """Soft leather upper closed over the toe. The sole rests on the floor."""
    # Each section runs from the toe to the heel around the shoe's last.
    outlines = np.array([
        [-215, 24, 2, 26, 24],[-207,24,26,37,12],[-188,30,42,47,3],[-152,36,52,56,0],
        [-114,34,52,68,0],[-85,30,52,92,0],[-48,19,48,133,0],[-22,13,45,148,0],
        [ 3,7,44,151,0],[31,4,42,124,0],[49,1,37,93,0],[65,1,21,74,2],[69,0,2,49,27]])*.001
    a = (np.arange(52)*tau/52)[None,:]
    y,offset,r,top,bottom = outlines.T[:,:,None]
    c,s = np.cos(a),np.sin(a)
    x = offset*side+r*c*(1.-.056*s)
    arc = np.clip(1.34*(s+.94)/2.51,0.,1.)
    arc = np.where(s<-.63,0.,arc)
    z = bottom+(top-bottom)*arc-heel+.002
    form = np.stack([x,y+0.*a,z],axis=2)
    subdiv(grid('Moccasin',form.reshape(-1,3),52,leather,parent,closed=True,reverse=True),2)
    outline = []
    for k in (-1,1):
        outline.extend([(u*side+k*r,y,b-heel+.013) for y,u,r,h,b in outlines[::k]])
    cord('Sole',outline+[outline[0]],.005,welt,parent,sides=3)


class Boot:
    """A fur cuff and crossed rawhide laces over the moving shin."""
    def __init__(self,root,figure,side,hide,fur,leather,welt):
        self.figure,self.side = figure,side
        angle = figure.shape.stance[(side+1)//2][2]
        ankle = figure.ankles[side]
        self.ahead = turn(angle)[:,1]
        shoe = link('Boot',pos=ankle,rot=(0.,0.,angle),parent=root)
        foot(shoe,side,ankle[2],leather,welt)
        self.upper = link('Shaft',parent=root)
        self.upper.rotation_mode = 'QUATERNION'
        a = np.arange(56)[None,:]*tau/56
        def section(z,a,r):
            d = side*(.008+.009*np.minimum(1.,z/.236))
            return np.stack([d+np.cos(a)*r,.008+np.sin(a)*r,
                             z+np.zeros_like(r)+0.*a],axis=-1)
        z = np.linspace(-.039,.397,93)[:,None]
        f = np.interp(z,[-.04,.03,.069,.14,.232,.294,.397],[.041,.043,.039,.045,.055,.061,.058])
        r = f+.003*np.sin(125.*z+3.*np.sin(2.*a))+.002*np.cos(9*a-25.*z)
        fabric_mesh('Leather',section(z,a,r),leather,self.upper,thickness=.004)
        for path in (-1.,1.):
            h = np.linspace(.013,.322,179)
            t = path*(h*62.+.22)-pi/2
            line = section(h,t,np.interp(h,z[:,0],f[:,0])+.004+.0012*path)
            cord('Rawhide',line,.0047,welt,self.upper,sides=2,res=1)
        u = np.linspace(0.,1.,22)[:,None]
        k = -a
        h = .394-.074*u+.012*np.sin(k)+.006*np.cos(4.*k-2*u)
        cuff = section(h,k,.061+.013*np.sin(u*2.2)+.003*np.cos(15*k+4.*u))
        fabric_mesh('Cuff',cuff,hide,self.upper,thickness=.007)
        Fleece(self.upper,fur,cuff,5385,.038,.00045,383)

    def pose(self,n):
        _,k,a = self.figure.poses[n].legs[self.side]
        z = unit(k-a)
        x = unit(np.cross(self.ahead,z))
        self.upper.location = a
        self.upper.rotation_quaternion = Matrix(np.column_stack([x,np.cross(z,x),z])).to_quaternion()


class Wing:
    """Two overlapping courses. Each socket follows the underside of the
    forearm or upper arm. The free tips swing under gravity and in the gust.
    """
    def __init__(self,root,figure,side,skin):
        rng = Random(713+side)
        take = figure.take
        self.sockets = []
        colors = [surface('Falcon',color,.452,sheen=.174,grain=166,depth=.00033)
                  for color in ((.135,.128,.151),(.192,.192,.209),(.241,.248,.268),(.153,.151,.176))]
        shaft = surface('Spine',(.213,.186,.147),.53)
        joints = np.array([p.arms[side] for p in figure.poses])
        gust = np.array([p.gust for p in take.poses])[:,None]
        if skin:
            # The far wrist already starts above the shoulder. Open each
            # fan over the remainder of its own upward sweep.
            lift = joints[:,2,2]-joints[:,0,2]
            high = smooth((lift-.012)/.292 if side<0 else (lift-.211)/.102)
        for tier in range(2):
            count = 13-tier*2
            for j in range(count):
                u = j/(count-1)
                distance = .098+.517*u
                if take.role=='cast' and side<0:
                    # Leave clearance for the bent wrist on the upswing.
                    distance -= .035*u*u
                if distance<.342:
                    a,b = joints[:,0],joints[:,1]
                    t,r = distance/.342,.05-.007*u
                else:
                    a,b = joints[:,1],joints[:,2]
                    t,r = (distance-.342)/.306,.042-.009*u
                axis = unit(b-a)
                # Roots run along a dark binding down the back of each arm.
                normal = np.array([0.,.813,-.747])
                radial = unit(normal-(axis@normal)[:,None]*axis)
                origin = a+(b-a)*t
                if skin:
                    # The quills pivot nearly horizontal in the updraft.
                    # Seat the roots 2 mm inside the moving skin.
                    hits = [body.ray_cast(p,d,.143)[3] for body,p,d in zip(skin,origin,radial)]
                    if None in hits:
                        raise ValueError(f'Unattached wing at {side}, tier {tier}, feather {j}')
                    line = origin+radial*(np.array(hits)[:,None]-.002)
                else:
                    line = origin+radial*(r-.009)
                delay = spring(take,line,84.+31.*tier,12.54)-line
                forward = np.clip(delay,-.166,.166)*1.73
                flare = .079+.327*u**2+rng.uniform(-.076,.075)
                drift = .026*gust+(.19 if not tier else .049)+.048*np.sin(3.*u)
                if skin:
                    angle = np.arctan(flare)+high*(.65+.541*u)
                    direction = np.column_stack([side*np.sin(angle)-.021*gust[:,0],
                                                 drift[:,0]*(1.-.51*high),-np.cos(angle)])
                    if tier:
                        # Fold the shorter coverts out around the elbow.
                        ease = .467+.51*np.exp(-((u-.647)/.153)**2)
                        direction[:,:2] += ease*radial[:,:2]
                else:
                    direction = np.column_stack([side*flare-.063*gust[:,0],drift[:,0],-np.ones(len(a))])
                down = unit(direction+forward)
                front = np.array([.16*side,-1.,-.121])
                right = unit(np.cross(front,down))
                basis = np.stack([right,np.cross(down,right),down],axis=2)
                linkpoint = link('Pinion',parent=root)
                linkpoint.rotation_mode = 'QUATERNION'
                self.sockets.append((linkpoint,line,basis))
                length = (.181+.191*u+.023*np.sin(u*7.))*(.63 if tier else 1.)
                shade = colors[(j+2*tier)%4]
                width = .043 if skin else .037 if tier else .035
                vane(linkpoint,shade,shaft,rng,length*rng.uniform(.87,1.079),width,False,arch=-.152)

    def pose(self,n):
        for quill,base,basis in self.sockets:
            quill.location = base[n]
            quill.rotation_quaternion = Matrix(basis[n]).to_quaternion()


class Freya:
    def __init__(self,root,body,c,figure):
        hide = surface('Sable',(.072,.023,.008),.85,sheen=.16,grain=147,depth=.0014)
        fur = lustre('Chestnut',(.132,.036,.016))
        leather = surface('Leather',(.143,.048,.021),.573,grain=187,depth=.00069)
        gold = surface('Gold',(.985,.504,.062),.332,.69,grain=192,depth=.00036)
        welt = surface('Laces',(.316,.156,.06),.68,grain=106,depth=.00056)
        lining(figure,hide,leather)
        collar(body,gold)
        bodice(body,hide,fur)
        self.parts = [Skirt(root,figure,hide,fur,gold,c.gimp)]
        skin = None
        if figure.take.role=='vortex':
            from mathutils.bvhtree import BVHTree
            skin = [BVHTree.FromPolygons(v,figure.faces) for v in figure.frames]
        for side in (-1,1):
            self.parts.extend([Boot(root,figure,side,hide,fur,leather,welt),Wing(root,figure,side,skin)])
            self.parts.append(Bands(root,figure,side,True,[
                (.113,.174,.051,gold),(.114,.122,.053,c.gimp),(.164,.173,.053,c.gimp)]))
            self.parts.append(Bands(root,figure,side,False,[
                (.262,.298,.033,gold),(.268,.279,.035,c.gimp)]))

    def pose(self,n):
        for piece in self.parts:
            piece.pose(n)
