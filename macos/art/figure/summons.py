"""Animated manifestations, giants, celestial and infernal companies."""
from atelier import *
from menagerie import animal_head


STONE={
    "dwarf-golem":(slate,ash,brass,cyan),
    "stonegiant":(ash,slate,rust,bone),
    "earthelemental":(umber,ash,olive,gilt),
    "colossus":(bronze,brass,jade,sun),
    "firegiant":(raven,wine,beard,flame),
    "stormgiant":(ash,silver,pearl,cyan),
}


def facet(b,p,r,c):
    b.stack(p,[(-.93*r,.59*r,.66*r),(-.49*r,1.02*r,.99*r),(.32*r,.952*r,.92*r),
               (.77*r,.72*r,.711*r),(.94*r,.492*r,.48*r)],c,7,.117)


def massive(name,step,hit,march,guard):
    b=Sculpt()
    contact(b,.87,.616)
    plate,edge,trim,eye=STONE[name]
    chest=V((.067*sin(step),-.226*hit,1.829-.295*hit-.26*guard-.116*abs(cos(step))*march))
    hip=V((0,.126,1.109-.131*hit-.108*guard-.126*abs(sin(step))*march))
    b.rod(hip,chest,.433,.661,plate,10)
    b.stack(hip,[(-.311,.598,.463),(-.249,.592,.451),(-.073,.469,.404),
                 (.048,.499,.412),(.126,.465,.391)],[trim,dye,leather,brass],14,.066)
    b.orb(hip+V((0,-.423,-.015)),(.112,.063,.108),edge)
    head=chest+V((0,-.151,.481-.071*hit))
    b.stack(chest,[(-.467,.493,.412),(-.272,.698,.466),(.008,.772,.527),(.168,.624,.46),
                   (.249,.386,.372)],[plate,edge,plate,trim],10)
    b.orb(head,(.383,.395,.399),plate)
    rocky=name in ("dwarf-golem","earthelemental")
    if rocky or name=="colossus":
        b.stack(head,[(-.263,.281,.315),(-.142,.37,.402),(.041,.389,.404),(.112,.44,.447),
                      (.321,.372,.353),(.384,.207,.229)],[edge,midnight,trim,edge,plate],10)
        for j in range(10):
            a=j*tau/10
            q=head+V((.356*sin(a),.357*cos(a),.203))
            t=q+V((.116*sin(a),.125*cos(a),.412 if name=="colossus" else .192+.086*cos(j*3)))
            b.rod(q,t,.087,.061 if name=="colossus" else .006,edge if j%2 else trim,5)
        for k in range(-2,3):
            q=head+V((k*.092,-.389,-.146))
            b.rod(q,q+V((.034*k,-.121,-.36+.074*abs(k))),.07,.049,trim)
        b.orb(chest+V((0,-.479,-.13)),(.177,.097,.183),trim)
        b.orb(chest+V((0,-.564,-.13)),(.097,.052,.106),eye)
    else:
        b.orb(head+V((0,.106,.098)),(.429,.433,.388),trim)
        b.orb(head+V((0,-.383,-.076)),(.101,.131,.092),edge)
        for j in range(-5,6):
            q=head+V((j*.056,-.318+.017*abs(j),-.147))
            pipe(b,[q,q+V((.015*j,-.186,-.261)),
                    q+V((.034*j,-.295+.016*abs(j),-.79+.091*abs(j)+.062*sin(j+step)))],
                 [.115,.11,.009],eye if j%3==0 else trim)
            p=head+V((.116*sin(j),.114+.128*cos(j),.236+.057*sin(j+step)))
            b.rod(p,p+V((.066*j,.314,.347-.027*abs(j))),.147,.003,trim if j%3 else eye)
    for s in (-1,1):
        q=head+V((s*.141,-.366,.013))
        b.orb(q,(.113,.057,.064),ink)
        b.rod(q+V((s*-.071,-.063,-.015)),q+V((s*.101,-.024,.041)),.036,.027,eye)
        boot=V((s*.364,-s*(.455*cos(step) if march else .174+.119*hit),
                .201+max(0,-sin(step)*s)*.262*march))
        knee=hip.lerp(boot,.584)+V((s*.201,-.291,.064))
        b.rod(hip+V((s*.253,0,0)),knee,.266,.202,plate,8)
        b.rod(knee,boot,.232,.179,plate,8)
        b.band(knee,boot,.491,.741,.254,edge)
        b.stack(boot,[(-.192,.242,.361,-.105),(-.105,.264,.391,-.113),(.121,.237,.28,-.079)],
                [ink,edge],8)
        facet(b,knee,.247,edge)
        shoulder=chest+V((s*.702,-.061,.006))
        elbow=shoulder+V((s*.279,.151-.451*hit,-.541+.196*hit))
        hand=elbow+V((-.074*s,-.645+.116*s*cos(step)*march,-.267+.498*hit+.304*guard))
        b.rod(shoulder,elbow,.268,.212,plate,9)
        b.rod(elbow,hand,.284,.169,edge,8)
        b.band(elbow,hand,.552,.752,.254,dye)
        b.band(elbow,hand,.742,.841,.264,brass)
        facet(b,shoulder,.386,edge)
        facet(b,hand,.248,plate)
        for j in range(3):
            finger=hand+V(((j-1)*.106,-.177,.014))
            b.rod(finger,finger+V((0,-.066,-.183)),.09,.071,edge)
        if rocky:
            for j in range(5):
                q=shoulder+V((s*.078*j,.177*cos(j*1.54),.163))
                if name=="earthelemental":
                    facet(b,q,.186,trim if j%2 else olive)
                else:
                    b.rod(q,q+V((s*.16,.079,.291)),.114,.013,brass,6)
        elif s<0:
            stone=hand+V((0,-.235,.253))
            facet(b,stone,.334,eye if name=="stormgiant" else slate)
            for j in range(6):
                a=tau*j/6+step
                b.rod(stone,stone+V((.397*sin(a),-.372,.413*cos(a))),.046,.003,eye)
    return b


def vortex(b,top,phase,c1,c2,up=False):
    for j in range(9):
        prev=None
        for k in range(14):
            t=k/13
            a=j*tau/9+phase+4.68*t
            base=top+V((.28*t*sin(5*t+phase),.139*t*cos(phase+t*4),t*(1.36 if up else -1.24)))
            r=.081+(.33+.058*sin(a*4+phase))*(1-t)
            pts=[base+V((r*cos(a+d),r*sin(a+d),.084*sin(a+j)+.061*sin(t*9))) for d in (-.414,.414)]
            if prev:
                b.slab([*prev,*reversed(pts)],c2 if (k//5+j)%3==0 else c1)
                b.rod(prev[0],pts[0],.037-.026*t,.033-.026*t,c2 if j%3 else dye)
            prev=pts


def elemental(name,step,hit,march,guard):
    b=Sculpt()
    contact(b,.61,.472)
    flamebody=name in ("fireelemental","efreet")
    spirit=name=="magicspirit"
    wind=name=="airelemental"
    genie=name in ("djinn","efreet")
    h,tint1,light=(wine,flame,sun) if flamebody else (violet,orchid,pearl) if spirit else (azure,frost,cyan)
    if wind:
        h,tint1,light=ash,silver,pearl
    theta=step+.34*hit-.47*guard
    p=V((.135*sin(theta),-.216*hit,1.375+.084*cos(theta)-.124*guard))
    vortex(b,p,theta,h,tint1)
    if spirit:
        b.orb(p,(.356,.371,.391),tint1)
        b.orb(p+V((0,-.312,.031)),(.193,.146,.196),light)
        for j in range(16):
            a=tau*j/16+theta
            q=p+V((.305*sin(a),.245*cos(a),.081*sin(3*a)))
            mid=q+V((.412*sin(a),.284*cos(a),.464+.29*cos(3*a)))
            pipe(b,[q,mid,mid+V((.173*cos(a),.172,.537*sin(4*a)))],[.096,.06,.003],violet if j%2 else orchid)
            b.orb(mid,(.037,)*3,gilt)
        return b
    chest=p+V((0,-.065,.256))
    b.rod(p+V((0,0,-.176)),chest,.266,.477,h)
    b.orb(chest,(.54,.392,.362),h)
    head=chest+V((0,-.142,.461))
    if wind:
        vortex(b,head+V((0,0,.356)),-theta,silver,frost)
    b.orb(head,(.267,.287,.323),h)
    if genie:
        b.stack(p,[(-.166,.341,.31),(-.081,.396,.348),(-.035,.417,.365)],[dye,brass])
        for i in range(4):
            b.orb(head+V((.012*i,0,.192+.058*i)),(.323,.298,.142),dye if i%2 else tan)
        b.orb(head+V((0,-.288,.252)),(.071,.054,.094),light)
        for j in range(5):
            q=head+V(((j-2)*.058,-.21,-.121))
            b.rod(q,q+V((.018*j,-.153,-.379+.058*abs(j-2))),.098,.009,ink)
    else:
        for j in range(13):
            a=tau*j/13
            q=head+V((.235*sin(a),.239*cos(a),.052))
            mid=q+V((.166*sin(a+theta),.112*cos(a+theta),.309))
            pipe(b,[q,mid,mid+V((-.142*sin(a+theta),.157,.252+.111*sin(j+theta)))],
                 [.128,.09,.006],light if j%3==0 else tint1)
    for s in (-1,1):
        b.rod(head+V((s*.047,-.292,.031)),head+V((s*.183,-.216,.086)),.037,.049,light)
        shoulder=chest+V((s*.505,0,.012))
        elbow=shoulder+V((s*.234,.051-.455*hit,-.344+.168*sin(theta+s)))
        hand=elbow+V((-.046*s,-.452-.224*hit,.266+.266*hit+.112*guard))
        b.rod(shoulder,elbow,.21,.146,h)
        b.orb(shoulder,(.266,)*3,h)
        b.rod(elbow,hand,.176,.128,tint1 if not genie else h)
        b.band(elbow,hand,.64,.88,.161,brass if genie else dye)
        b.orb(hand,(.172,.134,.159),h)
        for j in range(6):
            q=hand+V((.057*(j-2),-.061,.053))
            tip=q+V((.071*sin(j+theta),-.172-.271*hit,.24+.146*sin(j+theta)))
            b.rod(q,tip,.069,.003,light if j%2 else tint1)
        b.orb(hand+V((0,-.14-.318*hit,.158)),(.107+.095*hit,)*3,light)
    return b


def spawn(step,hit,march,guard):
    b=Sculpt()
    contact(b,.671,.486)
    base=V((0,-.167*hit,1.419-.172*guard+.094*sin(step)))
    b.orb(base,(.646,.546,.546),wine)
    for j in range(15):
        a=tau*j/15
        points=[]
        for i in range(10):
            t=i/9
            phase=step+t*4+.36*j
            r=.367+.531*sin(t*pi*.75)+.54*t
            q=base+V((r*cos(a)+.235*t*sin(phase),
                      .354*sin(t*5+j*3+step)-t*(.238+.657*hit),
                      r*.687*sin(a)+.256*t*cos(phase)))
            points.append(q)
            if i in (4,7,9):
                b.orb(q,(.081,.093,.081),garnet)
        pipe(b,points,[.145-.0141*i for i in range(10)],plum if j%2 else garnet)
        b.band(points[4],points[5],.12,.74,.119,dye)
    for j in range(5):
        q=base+V((.426*sin(j*tau/5),-.443,.312*cos(j*tau/5)))
        b.orb(q,(.155,.113,.16),pearl)
        b.orb(q+V((0,-.109,0)),(.079,.078,.101),azure)
    b.orb(base+V((0,-.512,0)),(.317,.197,.311),frost)
    b.orb(base+V((.041*sin(step),-.679,0)),(.085,.087,.231),midnight)
    return b


ember_hide=mat("Obsidian",(.173,.047,.078),.13)


class Envoy(Outfit):
    def __init__(self,name):
        super().__init__("knight" if name=="demonlord" else "blade")
        self.name=name
        self.serpent=name=='nagas'

    def head(self,b,p,sway):
        name=self.name
        if name=="werewolves":
            animal_head(b,p,"wolf",ash,slate,sun,.31,sway)
            return
        if name in ("zombies","gargoyles"):
            skull(b,p,olive if name=="zombies" else ash,sun)
        elif name in ("angel","archangel","demon","demonlord","nagas","gorgons"):
            hair={"angel":tan,"archangel":tan,"demon":raven,"demonlord":wine,
                  "nagas":azure,"gorgons":moss}[name]
            flesh={"gorgons":olive,"demonlord":ember_hide,"demon":garnet}.get(name,skin)
            face(b,p,flesh,hair,
                 flame if "demon" in name else azure,"long",sway)
            if name in ("angel","archangel"):
                for j in range(20):
                    a=tau*j/20
                    start=p+V((.354*cos(a),.168,.332*sin(a)+.068))
                    end=p+V((.513*cos(a),.15,.482*sin(a)+.068))
                    b.rod(start,end,.061,.003,gilt if j%2 else sun)
                if name=="archangel":
                    crest(b,p,gilt,frost)
                    # Long and short rays let the crown read even at field size.
                    for j in range(17):
                        a=pi*j/16
                        ray=V((cos(a),0,sin(a)))
                        base=p+V((0,.056,.092))
                        b.rod(base+.415*ray,base+(.908 if j%2==0 else .703)*ray,
                              .063,.005,sun if j%2==0 else frost)
                    b.orb(p+V((0,-.232,.159)),(.049,.048,.113),frost)
            if name=="nagas":
                for s in (-1,1):
                    for i in range(7):
                        q=p+V((s*.194,.109,.19-.076*i))
                        b.rod(q,q+V((s*(.387-.027*i),.032,.135-.101*i)),.096,.027,
                              brass if i%2 else jade)
                crest(b,p,brass,jade)
            if name=="gorgons":
                for j in range(10):
                    a=tau*j/10
                    q=p+V((.112*cos(a),.091+.141*sin(a),.143))
                    mid=q+V((.271*cos(a),.271*sin(a),.21))
                    end=mid+V((.127*cos(a+sway),-.123,.227*sin(j*3+sway)))
                    pipe(b,[q,mid,end],[.086,.074,.041],olive if j%2 else moss)
                    b.orb(end,(.068,.113,.071),jade)
                    b.orb(end+V((0,-.09,.032)),(.033,)*3,flame)
        else:
            b.helmet(p,sway)
        if name in ("demon","demonlord","gargoyles"):
            for s in (-1,1):
                if name=="demonlord":
                    q=p+V((s*.169,.023,.073))
                    pipe(b,[q,q+V((s*.227,.079,.111)),q+V((s*.363,.009,.293)),
                            q+V((s*.333,-.138,.457)),q+V((s*.236,-.171,.529))],
                         [.143,.106,.084,.05,.006],brass)
                else:
                    horn(b,p+V((s*.157,.033,.109)),s,1.09)
        if name=="demonlord":
            crest(b,p,brass,flame)
            for i in range(7):
                a=tau*i/7
                q=p+V((.178*sin(a),-.189*cos(a),.091))
                b.rod(q,q+V((.083*sin(a),-.065*cos(a),.428-.096*(i%2))),.098,.003,
                      flame if i%2==0 else gilt)

    def hand(self,b,s,h,hit,guard,step,march):
        if self.name in ("zombies","werewolves","gargoyles","gorgons"):
            for j in range(4):
                q=h+V(((j-1.5)*.053,-.067,.018))
                mid=q+V(((j-1.5)*.027,-.185,-.136+.19*hit))
                b.rod(q,mid,.036,.027,ash)
                b.rod(mid,mid+V((0,-.086,-.101)),.034,.003,bone)
        elif self.name=="nagas":
            blade(b,h,hit,step,march,True)
        else:
            super().hand(b,s,h,hit,guard,step,march)

    def grip(self,chest,s,original,hit):
        if self.name in ("zombies","werewolves","gargoyles","gorgons"):
            return chest+V((s*(.436+.202*(1-hit)),-.469-.413*hit,-.331+.317*hit+.043*s))
        return original

    def finish(self,b,chest,step,hit,march):
        name=self.name
        phase=step+.23 if march else .671-hit
        if name in ("angel","archangel","gargoyles","gorgons","demon","demonlord"):
            holy=name in ("angel","archangel")
            for s in (-1,1):
                origin=chest+V((s*.126,.114,.026))
                if holy:
                    if name=="archangel":
                        feathers(b,origin,s,phase+.165,1.156,pearl,frost)
                        feathers(b,origin+V((0,.046,-.284)),s,phase-1.06,.943,frost,azure)
                    else:
                        feathers(b,origin,s,phase,1.136,pearl,gilt)
                        tint(b,{steel:brass,silver:gilt,ink:bronze,leather:tan})
                elif name=="demonlord":
                    membrane(b,origin,s,phase+.19,1.162,raven,flame)
                    q=chest+V((s*.274,-.008,.041))
                    b.orb(q,(.182,.225,.159),raven)
                    for i in range(3):
                        start=q+V((s*(.105-.045*i),-.077*i,.036))
                        b.rod(start,start+V((s*(.217-.034*i),-.048,.274-.052*i)),.091,.005,gilt)
                else:
                    membrane(b,origin,s,phase,1.016,
                             {"gorgons":olive,"gargoyles":ash}.get(name,garnet),midnight)
                    if name=="gargoyles":
                        tint(b,{ink:slate,silver:ash,steel:slate,brass:ash,leather:slate})
                    elif name=="gorgons":
                        tint(b,{steel:jade,silver:brass,leather:olive})
                    else:
                        tint(b,{steel:midnight,silver:wine,brass:amber,frost:flame})
            if name=="archangel":
                tint(b,{steel:gilt,silver:pearl,ink:azure,leather:tan})
                mantle(b,chest,pearl,brass,.102*sin(phase),1.363)
            elif name=="demonlord":
                tint(b,{steel:raven,silver:brass,leather:wine,frost:flame})
                mantle(b,chest,raven,flame,.124*sin(phase),1.178)
            levitate(b,.37+.096*sin(step))
        if name in ("demonlord","archangel"):
            resize(b,1.129,1.122,1.144)
        if name=="phantomwarriors":
            tint(b,{steel:azure,silver:frost,brass:cyan,leather:azure,ink:midnight,pearl:cyan})
            for j in range(13):
                q=chest+V((.346*cos(j),.141,-.066*j))
                b.rod(q,q+V((.144*cos(j+step),.659+.188*sin(j+step),-.136)),.084,.003,cyan)
        if name in ("werewolves","zombies"):
            beast=name=="werewolves"
            tint(b,{ink:slate if beast else olive,leather:umber,brass:slate if beast else olive,
                    steel:ash if beast else olive,silver:slate if beast else umber})
            for s in (-1,1):
                for j in range(6):
                    q=chest+V((s*.333,.057*j-.131,.043))
                    b.rod(q,q+V((s*.234,.042,-.247-.084*cos(step+j))),.097,.004,
                          slate if beast else olive)
            if beast:
                resize(b,1.142,1.132,1.051)
        if name=="nagas":
            # Attach a continuous, animated coil at the waist.
            pts=[]
            for j in range(22):
                t=j/21
                a=t*8.87+.281*sin(step)
                pts.append(V((.89*t**.52*sin(a),.85*t**.57*cos(a),max(.123,1.18-2.136*t)+.071*sin(a+step))))
            pipe(b,pts,[.31-.268*(j/21)**2 for j in range(22)],jade)
            for j in range(0,21,2):
                b.band(pts[j],pts[j+1],.071,.398,.316-.268*(j/21)**2,brass)
            tint(b,{silver:brass,steel:jade})


def island(step,hit,march,guard):
    b=Sculpt()
    contact(b,.973,.629)
    p=V((.072*sin(step),-.231*hit,1.13-.123*guard+.111*cos(step)-.213*hit))
    b.stack(p,[(-.95,.105,.103),(-.35,.671,.683),(.053,1.087,.939),
               (.199,1.028,.893),(.229,.806,.766)],[slate,ash,olive,moss],11,.134)
    for j in range(13):
        a=j*tau/13
        q=p+V((.816*sin(a),.697*cos(a),-.042+.051*sin(j+step)))
        b.rod(q,q+V((-.176*sin(a),-.176*cos(a),-.34-.191*sin(j*3+step))),.184,.043,slate if j%2 else ash,6)
        if j%4==0:
            for k in range(3):
                root=q+V((.071*k,.079*k,.168))
                pipe(b,[root,root+V((.162*sin(a),.218*cos(a),-.278)),
                        root+V((.247*sin(a),.281*cos(a),-.701+.176*sin(j+step)))],
                     [.081,.046,.012],frost if k%2 else aqua)
        elif j%3:
            q.z+=.216
            b.rod(q,q+V((0,0,.372)),.053,.035,leather)
            for i in range(3):
                b.rod(q+V((0,0,.107*i)),q+V((0,0,.303+.131*i)),.201-.035*i,.004,olive if i%2 else moss)
    for i in (-1,0,1):
        q=p+V((.317*i,.044,.158))
        height=.96-.364*abs(i)
        b.rod(q,q+V((0,0,height)),.204,.157,pearl,8)
        b.rod(q+V((0,0,height)),q+V((0,0,height+.315)),.214,.004,dye,8)
        b.band(q,q+V((0,0,height)),.228,.412,.208,dye)
        for k in range(4):
            a=k*pi/2
            b.orb(q+V((.163*sin(a),.163*cos(a),height-.124)),(.041,.041,.076),midnight)
    pole=p+V((0,0,1.364))
    b.rod(pole,pole+V((0,0,.412)),.032,.022,brass)
    b.pennon(pole+V((0,0,.41)),V((0,0,1)),1.761+.417*sin(step))
    return b


def apparitions(name,step,hit,march,guard):
    from wraiths import shadow as apparition, mantle as dusk, shade, glow, amethyst
    b=apparition(step,hit,march,guard)
    stalker=name=="nightstalker"
    tint(b,{dusk:midnight,shade:azure if stalker else ash,raven:ink,
            violet:slate,glow:cyan if stalker else flame,amethyst:frost if stalker else silver})
    p=V((.044*cos(step),-.176*hit-.079,1.726+.079*sin(step)-.164*guard-.115*hit))
    if stalker:
        animal_head(b,p,"cat",midnight,azure,cyan,hit,step)
        resize(b,1.331,1.29,1.145)
    else:
        b.stack(p,[(.015,.275,.281),(.174,.259,.263),(.316,.179,.202,.097),
                   (.457,.029,.051,.303)],[slate,midnight,slate],16)
        for s in (-1,1):
            b.rod(p+V((s*.22,-.031,.021)),p+V((s*.377,-.115,-.571)),.127,.071,slate)
    return b


def build(name,step=0,hit=0,march=False,guard=0):
    # Hovering and swirling bodies have no separate walking feet. Offset
    # their six airborne keys half a step from the grounded neutral pose.
    if march and name in ("magicspirit","airelemental","fireelemental","efreet",
                          "djinn","chaosspawn","floatingisland"):
        step+=pi/6
    args=step,hit,march,guard
    if name in STONE:return massive(name,*args)
    if name in ("magicspirit","airelemental","fireelemental","efreet","djinn"):
        return elemental(name,*args)
    if name in ("wraiths","nightstalker"):return apparitions(name,*args)
    if name=="chaosspawn":return spawn(*args)
    if name=="floatingisland":return island(*args)
    if name in ("gargoyles","werewolves","demon","demonlord","zombies","angel",
                "archangel","gorgons","phantomwarriors","nagas"):
        return pose(step,hit,march,guard,Envoy(name))
    raise ValueError(name)


if __name__=="__main__":
    export(build)
