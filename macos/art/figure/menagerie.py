"""Running, swimming, burrowing and flying silhouettes for the tactical view."""
from atelier import *
from companies import Company

COATS={
    "beastmen-manticores":(rust,beard,garnet),
    "gnoll-wolfriders":(ash,slate,tan),
    "lizardmen-dragonturtle":(jade,moss,bronze),
    "nomad-griffins":(tan,pearl,brass),
    "troll-warmammoths":(rust,darkfur,tan),
    "hellhounds":(raven,flame,sun),
    "chimeras":(bronze,umber,wine),
    "unicorns":(pearl,silver,gilt),
    "basilisk":(olive,jade,gilt),
    "behemoth":(plum,slate,ash),
    "phantombeast":(azure,cyan,pearl),
}


def animal_head(b,p,kind,colour,ruff,accent,hit,phase):
    """Moving jaw, cheeks, brow, ears, snout and species-specific features."""
    muzzle=.34 if kind in ("wolf","elephant","reptile") else .268
    b.orb(p,(.359,.326,.354),colour)
    b.orb(p+V((0,-muzzle,.005)),(.205,.253,.113),colour)
    chin=p+V((0,-muzzle,-.122-.118*hit))
    b.orb(chin,(.21,.243,.097),ink)
    b.orb(chin+V((0,0,-.064)),(.208,.222,.074),colour)
    if kind=="eagle":
        pipe(b,[p+V((0,-.219,.094)),p+V((0,-.503,.042)),p+V((0,-.569,-.198))],
             [.168,.131,.003],tan)
    elif kind=="elephant":
        pts=[p+V((.115*sin(j*.64+phase),-.443-.101*j-.249*hit,-.714*sin(.43*j)+.56*hit*j/8)) for j in range(9)]
        pipe(b,pts,[.18-.014*j for j in range(9)],slate)
        for j in range(7):
            b.band(pts[j],pts[j+1],.63,.87,.182-.014*j,ash)
    else:
        b.orb(p+V((0,-muzzle-.196,.031)),(.128,.071,.072),ink)
    for s in (-1,1):
        q=p+V((s*.157,-.283,.092))
        b.orb(q,(.093,.067,.079),ink)
        b.orb(q+V((s*.016,-.058,.003)),(.055,.028,.042),accent)
        b.rod(q+V((.112*s,.048,.117)),q+V((-.112*s,-.076,.042)),.058,.026,ruff)
        if kind=="elephant":
            b.orb(p+V((s*.316,.064,-.085)),(.225,.148,.41),slate)
            points=[p+V((s*.208,-.285,-.162)),p+V((s*.375,-.516,-.304)),
                    p+V((s*.453,-.913,-.153)),p+V((s*.389,-1.086,.232))]
            pipe(b,points,[.112,.095,.069,.003],pearl,14)
        elif kind=="eagle":
            for j in range(6):
                q=p+V((s*.258,.073*j-.094,.186-.069*j))
                b.rod(q,q+V((s*.159,.187,.297-.121*j)),.11,.002,pearl)
        else:
            ear=p+V((.205*s,.076,.157))
            b.rod(ear,ear+V((s*.171,.157,.328)),.137,.005,ruff)
            for j in range(3):
                a=p+V((s*(.153-.014*j),-.241-.091*j,-.047))
                b.rod(a,a+V((0,-.055,-.114-.118*(j==2))),.044,.002,bone)
        if kind in ("lion","demon","goat","cat"):
            for j in range(8):
                a=j*pi/7
                root=p+V((s*.302*sin(a),.128,.274*cos(a)))
                end=root+V((s*.24*sin(a),.293+.083*cos(j+phase),.287*cos(a)-.147))
                b.rod(root,end,.144,.012,ruff if j%2 else colour)
        if kind in ("goat","demon","reptile"):
            horn(b,p+V((s*.278,.063,.109)),s,1.34)
        if kind=="behemoth":
            points=[p+V((s*.211,-.291,-.132)),p+V((s*.292,-.541,-.158)),p+V((s*.357,-.614,.287))]
            pipe(b,points,[.134,.131,.006],bone)
    b.stack(p,[(.166,.341,.339),(.202,.322,.327),(.225,.295,.296)],[dye,brass])
    b.orb(p+V((0,-.291,.202)),(.077,.047,.081),accent)


def gait(b,chest,rump,phase,walking,hit,coat,width,weight,legs=2):
    for s in (-1,1):
        for n in range(legs):
            f=n/(legs-1)
            stride=phase+pi*(n+(s<0))+.4*f
            shoulder=chest.lerp(rump,f)+V((s*width,0,-.066))
            b.orb(shoulder,(.225*weight,.295*weight,.309*weight),coat)
            paw=V((s*(width+.129),shoulder.y+(.357*cos(stride) if walking else s*.1)-hit*.275*(1-f),
                    .113+max(0,sin(stride))*.234*walking+.183*hit*(1-f)))
            elbow=shoulder.lerp(paw,.54)+V((s*.095,.241*(1-2*f),.048))
            b.rod(shoulder,elbow,.207*weight,.149*weight,coat)
            b.rod(elbow,paw,.134*weight,.106*weight,coat)
            b.band(elbow,paw,.58,.778,.144*weight,bronze)
            b.orb(paw,(.142*weight,.197*weight,.118*weight),coat)
            for j in (-1,0,1):
                a=paw+V((.083*j,-.138*weight,0))
                b.rod(a,a+V((.021*j,-.131,-.067)),.059,.005,bone)


def harness(b,origin,width,length,depth):
    """Dyed cloth hung over the barrel. Scalloped ends carry metal stars."""
    def point(j,k):
        theta=pi*(k/14-.5)
        f=j/5-1
        side=1-.114*f*f
        fall=depth*.38*(1-abs(f))*(2*k/14-1)**4
        return origin+V((width*side*sin(theta),length*f,depth*(1.21*cos(theta)-.42)-fall))
    for j in range(10):
        for k in range(14):
            b.slab([point(j,k),point(j+1,k),point(j+1,k+1),point(j,k+1)],
                   brass if j in (0,9) or k in (0,13) else dye)
    for s in (-1,1):
        clasp=origin+V((s*width,0,.055*depth))
        b.orb(clasp,(.057,width*.188,depth*.19),gilt)
        b.orb(clasp+V((s*.038,0,0)),(.044,width*.122,depth*.128),midnight)


def flight_bands(b,elbow,wrist):
    # Bindings move with the joint so the banner is visible through the beat.
    b.rod(elbow,wrist,.153,.113,dye)
    b.band(elbow,wrist,.04,.131,.163,brass)
    b.orb(wrist,(.137,.153,.14),gilt)
    b.orb(wrist+V((0,-.074,.044)),(.11,.126,.11),dye)


def four(name,step,hit,march,guard):
    b=Sculpt()
    coat,ruff,detail=COATS[name]
    wolf=name=="gnoll-wolfriders"
    mammoth=name=="troll-warmammoths"
    reptile=name in ("basilisk","lizardmen-dragonturtle")
    airborne=name in ("chimeras","beastmen-manticores","nomad-griffins")
    w=.558 if mammoth or reptile else .519 if name=="behemoth" else .381
    contact(b,w*1.39,1.17)
    level=(.71 if reptile else 1.005)-.156*guard+.054*sin(2*step)*march
    rump=V((.066*sin(step),.563,level-.073))
    chest=V((-.058*sin(step),-.457-.16*hit,level+.046+.096*hit))
    b.rod(rump,chest,w*1.033,w*1.18,coat,16)
    b.orb(chest,(w*1.26,.49,w*1.34),coat)
    b.orb(rump,(w*1.043,.49,w*1.123),coat)
    gait(b,chest,rump,step,march,hit,coat,w*.615,1.24 if mammoth else 1.10 if reptile else .966,4 if name=="basilisk" else 2)
    seat=rump.lerp(chest,.475)
    b.stack(seat,[(-w*.894,w*1.094,.36),(-w*.746,w*1.16,.364),(.22,w*1.183,.347),
                  (.333,w*.969,.299)],[brass,dye,bronze])
    if name in ("hellhounds","phantombeast","basilisk"):
        harness(b,seat,w*1.284,.427,w*1.563)
    # Spine and balancing tail.
    sting=name=="beastmen-manticores"
    pts=[rump+V((.168*sin(j*.52+step),.15+.146*j,.167-.068*j)) for j in range(9)]
    if sting:
        pts=[rump+V((.129*sin(step+j*.39),.2+.758*sin(j*.385),.112+.158*j)) for j in range(9)]
    pipe(b,pts,[.147-.013*j for j in range(9)],ruff)
    if sting:
        b.orb(pts[-1],(.148,.233,.151),garnet)
        b.rod(pts[-1],pts[-1]+V((0,-.304,-.226)),.126,.004,ink)
    if name=="chimeras":
        for i,kind in enumerate(("goat","lion","reptile")):
            q=chest+V(((i-1)*.493,-.412-.094*hit,.256+.262*(i==1)+.047*cos(i+step)))
            b.rod(chest,q,.245,.17,coat)
            other=Sculpt()
            animal_head(other,V((0,0,0)),kind,[ash,tan,jade][i],[bone,beard,aqua][i],gilt,hit,step)
            merge(b,other,lambda p:q+p*(.766 if i==1 else .648))
    else:
        kind={"gnoll-wolfriders":"wolf","hellhounds":"demon","troll-warmammoths":"elephant",
              "nomad-griffins":"eagle","behemoth":"behemoth","beastmen-manticores":"lion",
              "phantombeast":"cat"}.get(name,"reptile")
        q=chest+V((.056*sin(step*2),-.559-.243*hit,.199+.258*(kind=="eagle")-.159*hit+.061*cos(step)))
        b.rod(chest,q,.37,.238,coat)
        other=Sculpt()
        animal_head(other,V((0,0,0)),kind,ruff if kind=="eagle" else coat,ruff,detail,hit,step)
        merge(b,other,lambda p:q+p*(1.271 if mammoth or kind=="behemoth" else 1))
    if airborne:
        for s in (-1,1):
            if name=="nomad-griffins":
                joints=feathers(b,seat+V((s*.175,-.227,.32)),s,step+.41 if march else .62-hit,1.163,pearl,bronze,guard)
            else:
                joints=membrane(b,seat+V((s*.172,-.107,.264)),s,step+.44 if march else .51-hit,1.18,detail,ruff,guard)
            flight_bands(b,*joints)
        levitate(b,.335+.089*sin(step))
    if wolf or mammoth:
        troop=pose(step,hit,march,guard,Company("troll" if mammoth else "gnoll","spearmen"))
        def saddle(p):
            f=max(0,min(1,(1.06-p.z)*1.97))
            return seat+V((.71*p.x+(.33 if p.x>0 else -.33)*f,.622*p.y-.053,.712*p.z-.286+.148*f))
        merge(b,troop,saddle)
        if mammoth:
            for s in (-1,1):
                b.orb(seat+V((s*.621,.081,.061)),(.082,.276,.271),brass)
                b.orb(seat+V((s*.693,.081,.061)),(.067,.171,.172),wine)
    if name=="lizardmen-dragonturtle":
        b.orb(seat+V((0,0,.326)),(.926,1.016,.488),olive)
        for j in range(3):
            for i in range(7):
                a=i*tau/7+j*.41
                q=seat+V(((.771-j*.283)*sin(a),(.878-j*.31)*cos(a),.548+.122*j))
                b.orb(q,(.229,.245,.122),dye if j==1 or i%3==0 else bronze)
                b.rod(q,q+V((.069*sin(a),.088*cos(a),.232)),.109,.007,bone)
    if name in ("hellhounds","phantombeast","behemoth","basilisk"):
        for j in range(9):
            q=seat+V((.079*sin(step+j),-.671+.177*j,w-.064*cos(j*.724)))
            length=.243+.157*sin(j*1.39+step)
            b.rod(q,q+V((0,.249,length)),.129,.003,ruff if j%2 else detail)
    if mammoth or name=="behemoth":
        resize(b,1.151,1.079,1.124)
    return b


def unicorn(step,hit,march,guard):
    b=Sculpt()
    contact(b,.527,1.122)
    seat=V((0,.076,1.146+.087*sin(step)*march-.1*guard+.106*hit))
    b.orb(seat,(.383,.829,.401),pearl)
    for s in (-1,1):
        for f in (-1,1):
            shoulder=seat+V((s*.195,f*.526,0))
            b.orb(shoulder,(.196,.313,.349),pearl)
            phase=step+pi*(s*f<0)
            foot=V((s*.212,f*.604+.255*cos(phase)*march,.10+.325*max(0,sin(phase))*march+hit*.511*(f<0)))
            joint=shoulder.lerp(foot,.563)+V((s*.045,f*.161,0))
            pipe(b,[shoulder,joint,foot],[.172,.083,.068],pearl)
            b.band(foot,joint,.081,.24,.089,brass)
            b.orb(foot,(.094,.126,.086),silver)
    p=seat+V((0,-.859-.214*hit,.799-.496*hit+.053*sin(step)))
    b.rod(seat+V((0,-.439,.047)),p,.366,.151,pearl)
    harness(b,seat,.459,.451,.574)
    end=p+V((0,-.431,-.221))
    b.rod(p,end,.214,.131,pearl)
    b.band(p,end,.173,.255,.216,dye)
    for i in range(11):
        q=p+V((.074*sin(i),.057*i,.039-.056*i))
        b.rod(q,q+V((.151*cos(i+step),.492,.145*sin(i+step))),.112,.004,silver if i%2 else frost)
        t=seat+V((.066*sin(i),.682,.127))
        b.rod(t,t+V((.096*cos(i+step),.673,-.637+.196*sin(i+step))),.104,.012,silver if i%2 else pearl)
    for s in (-1,1):
        b.rod(p+V((s*.144,0,.092)),p+V((s*.206,.011,.311)),.064,.003,pearl)
        b.orb(p+V((s*.179,-.157,-.014)),(.038,.051,.045),azure)
    tip=p+V((0,-.549,.644-.621*hit))
    b.rod(p,tip,.077,.002,brass)
    for j in range(6):
        b.band(p,tip,j/7,j/7+.062,.083-.011*j,gilt)
    return b


def drake(name,step,hit,march,guard):
    import wyvern as w
    b=Sculpt()
    sky=name=="skydrake"
    doom=name=="draconian-doomdrake"
    hide,crest,light,belly,shade=(
        (azure,frost,cyan,pearl,midnight) if sky else
        (midnight,wine,flame,slate,raven) if doom else (garnet,brass,sun,tan,wine))
    contact(b,.799,1.232)
    phase=step if march else .356-.844*hit
    base=V((0,-.144*hit,1.24-.149*guard-.116*cos(phase)))
    b.orb(base,(.493,.927,.508),hide)
    b.orb(base+V((0,-.227,-.176)),(.405,.724,.404),belly)
    tail=[base+V((.317*sin(.51*j+phase),.534+.16*j,.12-.515*sin(.299*j))) for j in range(12)]
    pipe(b,tail,[.313-.027*j for j in range(12)],hide,16)
    for i,p in enumerate(tail):
        b.rod(p,p+V((0,.134,.536-.034*i)),.141-.011*i,.004,crest)
    b.orb(tail[-1],(.122,.116,.123),light)
    head=base+V((.078*sin(phase),-1.197-.328*hit,.548-.417*hit-.124*guard))
    pts=[base,base+V((0,-.481,.025)),base+V((0,-.677,.376)),head]
    pipe(b,pts,[.45,.421,.335,.258],hide,16)
    for j in range(6):
        q=head+V((0,.157*j,.095-.042*j))
        b.rod(q,q+V((0,.267,.395-.036*j)),.142,.004,crest)
    animal_head(b,head,"reptile",hide,crest,light,hit,phase)
    b.band(pts[2],head,.025,.443,.374,dye)
    for k in (0,.425):
        b.band(pts[2],head,k,k+.084,.391,brass)
    for s in (-1,1):
        start=len(b.faces)
        joints=w.wing(b,base,s,sin(phase),sin(phase-.56),hit,guard)
        tint(b,{w.hide:hide,w.crest:crest,w.under:belly,w.umber:shade,w.edge:crest,
                w.silk:hide,w.sun:crest if not doom else wine,w.sable:shade},start)
        flight_bands(b,*joints)
        for j in (-1,1):
            up=base+V((s*.306,.43*j,-.115))
            knee=up+V((s*.198,-.189*j,-.233))
            foot=knee+V((s*.153,-.195+.161*j-.145*hit,-.31+.082*sin(phase+j)))
            pipe(b,[up,knee,foot],[.198,.141,.111],hide)
            b.band(knee,foot,.526,.813,.151,dye)
            for i in (-1,0,1):
                q=foot+V((.098*i,-.126,-.043))
                b.rod(foot,q,.079,.049,crest)
                b.rod(q,q+V((.048*i,-.113,-.115)),.046,.002,pearl)
        for j in range(4 if sky else 2):
            q=head+V((s*.205,.14*j,.125-.058*j))
            b.rod(q,q+V((s*.247,.493,.327+.091*j)),.097,.004,light if sky else bronze)
    return b


def arthropod(beetle,step,hit,march,guard):
    b=Sculpt()
    contact(b,1.01,1.122)
    length=3 if beetle else 4
    color=violet if beetle else leather
    top=V((.063*sin(step),.114-.244*hit,.689+.07*abs(sin(step))+.159*hit-.151*guard))
    b.orb(top,(.611,.718,.447),midnight)
    b.orb(top+V((0,.613,.135)),(.618,.763,.553),color)
    head=top+V((0,-.789,.061-.144*hit))
    b.orb(head,(.436,.403,.345),color)
    for s in (-1,1):
        for n in range(length):
            frac=n/(length-1)-.5
            phase=step+(n+s*.5)*pi
            q=top+V((s*.416,frac*.807,.028))
            knee=q+V((s*(.627+.108*cos(frac*5)),.94*frac,.517+.091*cos(phase)))
            joint=knee+V((s*.409,.263*frac,.103))
            toe=V((s*(1.67-.136*abs(frac)),frac*2.247+.286*cos(phase)*march,.032+.295*max(0,sin(phase))*march))
            b.rod(q,knee,.139,.086,color)
            b.rod(knee,joint,.134,.079,brass if beetle else umber)
            b.rod(joint,toe,.103,.012,raven)
            b.band(joint,toe,.12,.26,.107,dye)
            for j in range(3):
                p=knee.lerp(q,j*.29)
                b.rod(p,p+V((s*.081,.153,.164)),.053,.002,bronze)
        for j in range(3):
            q=head+V((s*(.107+.109*j),-.366+.041*j,.106+.066*j))
            b.orb(q,(.077,.068,.082),sun if beetle else flame)
        if beetle:
            pts=[head+V((s*.206,-.119,.012)),head+V((s*.514,-.617,.135)),
                 head+V((s*.559,-.873,.414)),head+V((s*(.239-.159*hit),-1.193,.691))]
            pipe(b,pts,[.144,.126,.104,.003],midnight)
            for j in range(3):
                q=pts[1].lerp(pts[2],.356*j)
                b.rod(q,q+V((-.235*s,-.162,.137)),.084,.005,silver)
            b.orb(top+V((s*.308,.339,.258)),(.41,.919,.397),jade if s>0 else azure)
        else:
            q=head+V((s*.181,-.284,-.053))
            b.rod(q,q+V((s*.168,-.221,.113)),.124,.092,bronze)
            b.rod(q+V((s*.168,-.221,.113)),q+V((.072*s,-.279,-.279)),.093,.003,bone)
    for j in range(5):
        p=top+V((.19*sin(j*pi/2),.428+j*.106,.635-.064*abs(2-j)))
        b.orb(p,(.134,.161,.095),garnet if not beetle else brass)
    return b


def wyrm(step,hit,march,guard):
    if march:
        step+=pi/6
    b=Sculpt()
    contact(b,.651,.573)
    pts=[]
    for j in range(13):
        f=j/12
        q=V((.236*sin(7*f+step),.296*sin(6*f)-(.511+.644*hit)*f*f+.296,
             .111+f*(2.119-.583*hit-.294*guard)+.071*sin(step+f*4)))
        pts.append(q)
        if j<11:
            b.orb(q,(.409-.009*j,.409-.009*j,.276),dye if j in (4,5,9) else olive)
            b.orb(q+V((0,-.216,.012)),(.298-.006*j,.231,.171),dye if j in (4,5,9) else bronze)
            b.rod(q,q+V((0,.521,.235)),.138,.006,bone)
    pipe(b,pts,[.331-.006*j for j in range(13)],moss)
    animal_head(b,pts[-1],"reptile",olive,moss,sun,hit,step)
    for s in (-1,1):
        for j in range(6):
            q=pts[-1]+V((s*.167,j*.094,.15-.088*j))
            b.rod(q,q+V((s*.722,.296,.278-.109*j)),.157,.002,olive if j%2 else tan)
    for j in range(10):
        a=j*tau/10
        p=V((.681*sin(a),.681*cos(a),.083+.052*sin(j+step)))
        b.orb(p,(.212,.228,.133),ash if j%2 else slate)
    resize(b,1.261,1.19,1.141)
    return b


def hydra(step,hit,march,guard):
    b=Sculpt()
    contact(b,.89,1.18)
    center=V((0,.027,.588+.054*cos(step*2)-.171*guard))
    b.orb(center,(.867,.765,.537),jade)
    gait(b,center+V((0,-.46,0)),center+V((0,.366,0)),step,march,hit,jade,.513,.964)
    pipe(b,[center,center+V((.29,.882,-.18)),center+V((.419,1.37,-.127)),
            center+V((.385*cos(step),1.809,.312))],[.361,.223,.154,.032],azure)
    # Stagger in all three axes. The common sight line is 28 degrees
    # above the horizon, so rows at regular intervals hide each other.
    heads=[(-.993,-1.575,.975),(.091,-1.290,.974),(1.353,-.785,.683),
           (-1.446,-.533,1.063),(-.322,-.190,1.196),(1.425,-.709,1.490),
           (-.884,1.028,1.618),(-.362,-.134,2.049),(.962,.419,1.698)]
    for j,(x,y,z) in enumerate(heads):
        col=j%3
        off=j*2.15+step
        q=center+V((x+.052*sin(off),y-.594*hit+.062*cos(off),z-.263*hit+.076*sin(off)))
        start=center+V((x*.373,y*.37,0))
        pivot=start.lerp(q,.581)+V((.314*(col-1)+.161*sin(off),.343,.227))
        pipe(b,[start,pivot,q],[.204,.147,.124],jade if j%2 else azure)
        for k in range(3):
            p=pivot.lerp(q,k/3)
            b.rod(p,p+V((.057*(col-1),.186,.133)),.072,.002,tan)
        b.orb(q,(.197,.209,.187),jade)
        b.orb(q+V((0,-.178,-.021)),(.149,.196,.087),moss)
        b.orb(q+V((0,-.159,-.118-.113*hit)),(.141,.154,.053),tan)
        for s in (-1,1):
            b.orb(q+V((s*.102,-.16,.068)),(.049,.05,.044),sun)
            b.rod(q+V((s*.133,0,.081)),q+V((s*.282,.134,.233)),.064,.002,brass)
            b.rod(q+V((s*.082,-.294,-.039)),q+V((s*.09,-.312,-.141)),.027,.002,bone)
        b.band(pivot,q,.37,.78,.167,dye)
        b.band(pivot,q,.348,.407,.183,brass)
        b.band(pivot,q,.747,.82,.178,brass)
    return b

def flier(bat,step,hit,march,guard):
    b=Sculpt()
    contact(b,.549,.426)
    phase=step+.36 if march else .48-hit
    body=V((0,-.27*hit,1.318-.16*cos(phase)-.147*guard))
    b.orb(body,(.327,.664,.442),raven if bat else olive)
    for s in (-1,1):
        if bat:
            joints=membrane(b,body,s,phase,1.347,garnet,midnight,guard)
        else:
            joints=feathers(b,body,s,phase,.955,ash,tan,guard)
        flight_bands(b,*joints)
        q=body+V((s*.142,.232,-.242))
        end=q+V((s*.123,-.229-.27*hit,-.257-.101*cos(phase)))
        b.rod(q,end,.095,.056,raven if bat else brass)
        for j in (-1,0,1):
            b.rod(end,end+V((.095*j,-.145,-.169)),.038,.002,bone)
    q=body+V((0,-.541-.112*hit,.097 if bat else .416-.294*hit))
    b.rod(body,q,.251,.194,raven if bat else moss)
    animal_head(b,q,"wolf" if bat else "eagle",raven if bat else tan,slate if bat else pearl,flame,hit,phase)
    if bat:
        for s in (-1,1):
            b.rod(q+V((s*.181,-.091,.074)),q+V((s*.412,.024,.759)),.157,.009,wine)
    else:
        for j in range(4):
            b.orb(q+V((0,-.168+.123*j,.324)),(.083,.138,.185-j*.016),garnet)
            base=body+V((0,.394,.021))
            lng=.71+j*.191
            pipe(b,[base,base+V((.076*j,.321,.529)),base+V((.111*j,lng,.154+.219*cos(phase+j)))],
                 [.124,.135,.015],jade if j%2 else azure)
    return b


def build(name,step=0,hit=0,march=False,guard=0):
    args=step,hit,march,guard
    if name=="unicorns":return unicorn(*args)
    if name in COATS:return four(name,*args)
    if name in ("draconian-doomdrake","skydrake","greatdrake"):return drake(name,*args)
    if name in ("giantspiders","klackon-stagbeetle"):return arthropod(name!="giantspiders",*args)
    if name=="hydra":return hydra(*args)
    if name=="greatwyrm":return wyrm(*args)
    if name in ("doombat","cockatrices"):return flier(name=="doombat",*args)
    raise ValueError(name)


if __name__=="__main__":
    export(build)
