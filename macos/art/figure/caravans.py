"""Covered settler wagons. All riders, cloth and draft teams are original meshes."""
from atelier import *
from companies import Company
from vessels import wheel

# Canvas, facing, type of wagon bow, coat and the color of the fittings.
guilds = {
    "barbarian": (bone, rust,    0, fur,     slate),
    "beastmen":  (cream, umber,  1, darkfur, bronze),
    "darkelf":   (lilac, violet, 2, raven,   silver),
    "draconian": (cream, garnet, 2, amber,   gilt),
    "dwarf":     (bone,  amber,  3, rust,    brass),
    "gnoll":     (tan,   leather,1, pearl,   steel),
    "halfling":  (cream, plum,   0, tan,     bronze),
    "highelf":   (pearl, aqua,   2, bone,    gilt),
    "highmen":   (pearl, steel,  0, bronze,  brass),
    "klackon":   (bone,  amber,  3, violet,  copper),
    "lizardmen": (bone,  jade,   0, jade,    silver),
    "nomad":     (cream, plum,   1, amber,   gilt),
    "orc":       (bone,  wine,   3, ash,     steel),
    "troll":     (tan,   slate,  1, ash,     bronze),
}
up=V((0,0,1))


def ox(b, origin, phase, moving, push, recoil, coat, trim):
    """The opposite diagonal hoof pairs bear weight alternately."""
    bob=.041*cos(2*phase)*moving
    rump=origin+V((0,.275,.636+bob))
    neck=origin+V((0,-.24,.719-bob*.75))
    b.rod(rump,neck,.313,.316,coat,16)
    b.orb(rump,(.297,.232,.272),coat)
    b.orb(neck,(.328,.248,.323),coat)
    b.band(rump,neck,.21,.296,.323,leather)
    b.band(rump,neck,.238,.257,.331,trim)
    muzzle=neck+V((0,-.423-.084*push,-.231+.146*recoil-.08*push-.06*moving*cos(phase)))
    brow=neck.lerp(muzzle,.692)+V((0,-.018,.214))
    b.rod(brow,muzzle,.218,.137,coat)
    b.orb(brow,(.206,.189,.21),coat)
    b.orb(muzzle,(.152,.12,.095),darkfur)
    b.band(brow,muzzle,.51,.62,.178,leather)
    b.rod(neck+V((-.491,0,.247)),neck+V((.491,0,.247)),.051,.051,umber)
    for side in (-1,1):
        q=brow+V((side*.152,-.118,.015))
        b.orb(q,(.035,.041,.038),ink)
        b.orb(q+V((side*.018,-.026,.013)),(.011,)*3,pearl)
        q=brow+V((side*.128,0,.129))
        pipe(b,[q,q+V((.189*side,0,.034)),q+V((.306*side,-.057,.112)),
                q+V((.35*side,-.09,.254))],[.083,.059,.044,.003],bone)
        b.rod(brow+V((.14*side,.097,.018)),brow+V((.334*side,.154,.096)),.077,.019,coat)
        b.rod(neck+V((.323*side,-.011,.236)),neck+V((.303*side,.105,-.135)),.04,.056,trim)
        for front,root in [(1,neck),(-1,rump)]:
            stride=phase+pi*(front!=side)
            hip=root+V((side*.158,0,-.047))
            foot=origin+V((side*.193,-front*.284-.16*moving*cos(stride)-.049*push,
                           .071+.117*moving*max(0,sin(stride))))
            knee=hip.lerp(foot,.56)+V((side*.026,-front*.102-.068*moving*sin(stride),.025))
            b.rod(hip,knee,.146,.078,coat)
            b.rod(knee,foot,.078,.056,coat)
            b.band(knee,foot,.61,.92,.071,bone)
            b.orb(foot,(.082,.107,.069),ink)
    return neck


def canopy(b,center,style,canvas,edge,trim,t):
    # Four profiles over five hoops. The middle of each span gathers
    # inwards slightly. Each end is left open to reveal the driver and cargo.
    def roof(i,j):
        s=pi*(i/16-.5)
        x=.569*sin(s)
        z=(.707*cos(s),.78*(1-abs(sin(s))*.82),.859*cos(s)**1.48,
           .655*min(1,1.69*cos(s)))[style]
        sag=.03*sin(j*pi/4)**2
        ripple=.023*cos(t+i*.75)*cos(s)
        return center+V((x*(1-sag),j/16*1.58-.79,z-sag+ripple))
    for j in range(16):
        for i in range(16):
            dye_edge=edge if i in (0,15) else canvas
            fill=trim if j in (0,15) else dye if i in (1,14) else dye_edge
            b.slab([roof(i,j),roof(i+1,j),roof(i+1,j+1),roof(i,j+1)],fill)
    for j in range(0,17,4):
        ridge=[roof(i,j) for i in range(17)]
        pipe(b,ridge,[.032 if j in (0,16) else .021]*17,edge,8)
        for i in (0,16):
            q=roof(i,j)
            b.rod(q,q-up*.313,.034,.044,trim)
    # Rear canvas with team-colored drapes framing the opening.
    for s in (-1,1):
        b.slab([roof(i,16) for i in (range(8,17) if s==1 else range(8,-1,-1))]+
               [center+V((s*.266,.81,.084))],canvas)
        b.rod(center+V((s*.276,.824,.049)),roof(8,16),.04,.023,dye)


def build(name,step=0,hit=0,march=False,guard=0):
    kind=name.split("-")[0]
    canvas,edge,style,coat,trim=guilds[kind]
    flying=kind=="draconian"
    b=Sculpt()
    contact(b,.773,1.65)
    moving=float(march)
    phase=step if march else .35*hit-.23*guard
    lift=.48+.106*sin(phase) if flying else 0.
    shift=-.182*hit+.149*guard
    roll=.038*sin(phase*2)*moving
    bed=V((roll,.593+shift if not flying else shift,.615+lift+.032*cos(2*phase)*moving))
    if not flying:
        neck=ox(b,V((0,-1.138+shift,0)),phase,moving,hit,guard,coat,trim)
    for side in (-1,1):
        for end in (-1,1):
            rim=bed+V((side*.567,.615*end,-.21))
            rim.z=.413+lift
            wheel(b,rim,-phase,trim)
        if flying:
            membrane(b,bed+V((.469*side,-.78,.452)),side,step+.1 if march else .39-.5*hit,
                     .999,garnet,amber,guard)
        else:
            b.rod(bed+V((.374*side,-.541,0)),neck+V((.409*side,0,.255)),.053,.04,umber)
        root=bed+V((.494*side,0,0))
        for i in range(4):
            p=root+up*.119*i
            b.rod(p+V((0,-.963,0)),p+V((0,1.015,0)),.081,.081,[umber,amber,leather,trim][i],8)
        for i in (-1,0,1):
            p=root+V((0,.828*i,0))
            b.rod(p,p+up*.397,.049,.045,trim)
    def sill(z,w,d):
        return [bed+V((s*w,v*d,z)) for s,v in
                [(-.87,-1),(.87,-1),(1,-.94),(1,.94),(.87,1),(-.87,1),(-1,.94),(-1,-.94)]]
    b.forms([sill(-.141,.411,.961),sill(-.034,.494,1.004),sill(.044,.461,.995)],
            [darkfur,umber])
    b.rod(bed+V((-.466,.732,.146)),bed+V((.466,.732,.146)),.134,.134,amber)
    b.rod(bed+V((-.456,.874,.373)),bed+V((.456,.874,.373)),.137,.137,edge)
    canopy(b,bed+V((0,.21,.42)),style,canvas,edge,trim,step+hit*.5)
    # The seated driver inherits the same profile and face as the troops.
    driver=Sculpt()
    clothing=Company(kind,"settlers")
    clothing.head(driver,V((0,0,0)),.081*sin(phase))
    seat=bed+V((0,-.706,.145))
    shoulders=seat+V((0,-.041*hit,.443-.073*guard))
    b.rod(seat,shoulders,.22,.245,dye)
    b.band(seat,shoulders,.813,.963,.256,edge)
    merge(b,driver,lambda p:p*.862+shoulders+V((0,-.019,.207)))
    for s in (-1,1):
        hand=shoulders+V((.146*s,-.252,-.168+.099*hit))
        b.rod(shoulders+V((.142*s,0,-.024)),hand,.089,.07,leather)
        b.orb(hand,(.071,.073,.067),tan)
        if not flying:
            b.rod(hand,neck+V((s*.256,.035,.243)),.013,.016,leather)
    # A broad pennant reads at the normal battlefield zoom.
    foot=bed+V((.489,.648,.328))
    mast=foot+V((0,.077*hit,1.489))
    b.rod(foot,mast,.026,.025,bronze)
    b.orb(mast,(.065,)*3,gilt)
    def flag(j,z):
        u=j/8
        return mast+V((.101*sin(phase+u*6),.664*u,-.075-.339*z+.089*u*sin(u*5+phase)
                       +.107*z*max(0,2*u-1)))
    for j in range(8):
        for i in range(3):
            b.slab([flag(j,i/3),flag(j+1,i/3),flag(j+1,(i+1)/3),flag(j,(i+1)/3)],
                   dye if i<2 else trim)
    return b


if __name__=="__main__":
    export(build)
