"""Animated forest sprites and winged guardian lions for the tactical view.

Run with the same Blender Python as spearmen.py, e.g. spirits.py sprite --preview.
The two wing pairs articulate at the thorax, with different phases. The
guardian folds its pinions against its flanks as it walks on all four paws.
"""
from math import cos, sin, tau, pi
from sys import argv
from spearmen import (
    V, Sculpt, mat, ink, leather, amber, brass, gilt, steel, silver, pearl,
    midnight, dye, highlight, shadow, render
)

skin = mat("Freckled", (.92,.48,.25))
copper = mat("Copper hair", (.57,.105,.018))
aqua = mat("Opal veins", (.13,.62,.84),.32)
ice = mat("Moonstone", (.67,1.05,1.22),.18)
teal = mat("Turquoise", (.015,.31,.39),.23)
bright = mat("Green magic", (.29,1.81,1.94))
wheat = mat("Pale gold", (.56,.295,.074))
cream = mat("Moonlight", (.58,.64,.77))
dusk = mat("Cool gray", (.19,.22,.31))


def contact(b, x, y):
    for i, m in enumerate(shadow):
        k = 1-.16*i
        b.slab([(x*k*cos(j*tau/24),y*k*sin(j*tau/24),.002+i*.003)
                for j in range(24)],m)


def faerie_wing(b, joint, side, bend, length, angle):
    lateral=V((side*cos(bend),sin(bend),0))
    up=V((0,0,1))
    spine=(lateral*cos(angle)+up*sin(angle))*length
    across=(-lateral*sin(angle)+up*cos(angle))
    def point(t, w):
        return joint+t*spine+w*across+V((0,.18*t*(1-t)+.088*w,-.06*t*t))
    rows=[(0,.009),(.26,.123),(.5,.184),(.76,.166),(.925,.091),(1,.003)]
    for i,((t,w),(u,d)) in enumerate(zip(rows,rows[1:])):
        p,q=point(t,0),point(u,0)
        b.rod(p,q,.017,.013,gilt,6)
        for s in (-1,1):
            edge,end=point(t,s*w),point(u,s*d)
            b.slab([p,edge,end],ice if i%2 else aqua)
            b.slab([end,q,p],aqua if s==1 else teal)
            b.rod(edge,end,.025,.017,ice if s>0 else teal,6)
            b.rod(p,end,.012,.008,pearl,5)


def sprite(step=0,hit=0,march=False,guard=0):
    b=Sculpt()
    contact(b,.31,.26)
    sway=sin(step)*march
    root=V((.051*sway,.05-.22*hit,1.28+.105*cos(step)*march-.22*guard))
    chest=root+V((0,-.05-.11*march-.18*hit,.407))
    head=chest+V((0,-.091,.306))
    b.stack(root,[(-.243,.299,.264,.069),(-.061,.241,.216),(.079,.159,.138),(.14,.149,.126),
                  (.36,.204,.177,chest.y-root.y),(.425,.22,.156,chest.y-root.y),
                  (.526,.107,.098,chest.y-root.y)],
            [gilt,dye,brass,dye,highlight,teal],14, .085)
    b.orb(chest+V((0,-.16,-.023)),(.074,.038,.078),gilt)
    b.orb(head,(.212,.196,.232),skin)
    b.orb(head+V((0,.046,.106)),(.235,.232,.209),copper)
    b.orb(head+V((0,.207,.263+.038*sway)),(.165,.15,.129),amber)
    b.orb(head+V((0,.242,.305+.038*sway)),(.143,.142,.134),copper)
    b.stack(head,[(.093,.232,.208,.009),(.126,.236,.219,.01)],gilt,14)
    for s in (-1,1):
        b.rod(head+V((s*.176,0,0)),head+V((s*.322,.111,.129)),.074,.005,skin)
        b.orb(head+V((s*.082,-.18,.008)),(.041,.021,.028),ink)
        b.rod(head+V((s*.15,-.148,.144)),head+V((s*.234,.135,.349)),.065,.002,highlight)
        # The back pair trail the forward wing during the downstroke.
        q=chest+V((s*.088,.11,.008))
        faerie_wing(b,q,s,.6+.586*sway+.31*guard,1.443,.522+.235*cos(step)*march+.19*hit)
        faerie_wing(b,q,s,.73+.461*sin(step-.72)*march+.38*guard,1.034,-.217+.142*sway)
        phase=s*sin(step)*march
        hip=root+V((s*.126,0,-.068))
        knee=hip+V((s*.076,-.154-.184*s-.116*phase,-.327+.085*s))
        heel=knee+V((.037*s,.323+.073*phase,-.239-.106*s))
        b.rod(hip,knee,.11,.083,teal)
        b.rod(knee,heel,.098,.061,leather)
        b.band(knee,heel,0,.136,.108,brass)
        b.rod(heel,heel+V((.021*s,-.095,-.181)),.071,.027,amber)
        shoulder=chest+V((s*.177,0,0))
        cast=hit if s<0 else 0
        elbow=shoulder+V((s*(.259-.107*cast),-.097-.281*cast,-.217+.145*cast+.29*guard))
        hand=elbow+V((s*(.116-.15*cast-.334*guard),-.201-.18*cast,
                      .192-.087*cast+.048*sway if s<0 else -.12+.341*guard))
        b.orb(shoulder,(.131,.118,.122),dye)
        b.rod(shoulder,elbow,.119,.071,dye)
        b.rod(elbow,hand,.072,.054,teal)
        b.band(elbow,hand,.55,.96,.076,brass)
        b.orb(hand,(.074,.083,.073),skin)
        if s<0:
            magic=hand+V((0,-.054-.24*cast,.149))
            b.orb(magic,(.078+.122*cast,)*3,bright)
            for i in range(6):
                t=i*tau/6+step
                b.orb(magic+V((.153*cos(t),-.107*cast,.15*sin(t))),(.026,)*3,ice)
    return b


def guardian(step=0,hit=0,march=False,guard=0):
    b=Sculpt()
    contact(b,.591,1.24)
    sway=sin(step)*march
    rump=V((.061*sway,.563,.866+.044*cos(step*2)*march))
    neck=V((-.049*sway,-.452-.128*hit,1.065+.142*hit-.167*guard+.086*cos(step*2)*march))
    b.rod(rump,neck,.38,.452,cream,16)
    b.band(rump,neck,.475,.725,.45,brass)
    b.band(rump,neck,.508,.684,.455,dye)
    b.orb(rump,(.42,.418,.395),cream)
    b.orb(neck,(.552,.436,.54),wheat)
    prev=rump+V((0,.26,0))
    for i in range(1,13):
        t=i/12
        p=rump+V((.34*sin(t*4+.63*sway),.26+.77*sin(t*pi*.83),.21*sin(t*6)+.936*t))
        b.rod(prev,p,.058,.049,pearl)
        prev=p
    b.orb(prev,(.093,.12,.165),wheat)
    for s in (-1,1):
        for fore,joint in ((1,neck),(-1,rump)):
            phase=step+(s+1)*pi/2+.61*(fore==-1)
            reach=hit if fore>0 and s<0 else 0
            upper=joint+V((s*.258,0,-.063))
            paw=V((s*(.313+.102*reach),-.614*fore+.379*cos(phase)*march-1.055*reach,
                   .104+.213*max(0,sin(phase))*march+.71*reach))
            k=upper.lerp(paw,.52)+V((s*.066,.161*fore-.179*reach,-.013))
            b.orb(upper,(.25,.235,.323),pearl)
            b.rod(upper,k,.211,.133,cream)
            b.rod(k,paw,.139,.088,pearl)
            b.orb(paw+V((0,-.064,0)),(.161,.189,.106),cream)
            b.band(k,paw,.46,.76,.132,brass)
            b.band(k,paw,.53,.694,.136,dye)
            for j in (-1,0,1):
                toe=paw+V((.078*j,-.182,-.015))
                b.orb(toe,(.059,.103,.066),pearl)
                b.rod(toe,toe+V((0,-.132,-.037)),.036,.004,brass)
        # Fan feathers attach to a curved leading edge above the shoulder.
        base=neck+V((s*.393,.056,.036))
        wrist=base+V((s*(.325+.485*hit),.375,.763-.155*guard+.124*sway))
        b.rod(base,wrist,.158,.091,dusk)
        for j in range(11):
            f=j/10
            anchor=wrist.lerp(base,f)
            far=anchor+V((s*(.238+.228*hit),1.046-.245*f,.53-1.03*f+.041*sway))
            lateral=V((0,-.101,.122))
            mid=anchor.lerp(far,.55)+V((0,.098,.11))
            b.slab([anchor,mid+lateral,far,mid-lateral],cream if j%2==0 else pearl)
            b.rod(anchor,mid,.087,.096,ice if j%3==0 else pearl)
            b.rod(mid,far,.096,.004,cream)
        b.orb(base,(.176,.163,.186),brass)
        b.orb(base+V((s*.112,0,.059)),(.091,.113,.125),dye)
    face=neck+V((0,-.442-.116*hit,.124+.056*sway-.087*guard))
    for j in range(17):
        t=j*tau/17
        v=V((.403*cos(t),.101,.415*sin(t)))
        b.rod(face+v*.71,face+v*1.534+V((0,.29,-.136)),.189,.007,wheat if j%2 else gilt)
    b.orb(face,(.404,.356,.402),cream)
    b.orb(face+V((0,-.372,-.146-.071*hit)),(.192,.152,.106),midnight)
    for s in (-1,1):
        b.orb(face+V((s*.29,-.027,.267)),(.109,.101,.117),pearl)
        b.orb(face+V((s*.147,-.323,.053)),(.071,.053,.042),teal)
        b.orb(face+V((s*.115,-.379,-.076)),(.137,.162,.115),pearl)
        b.rod(face+V((s*.129,-.459,-.101)),face+V((s*.116,-.479,-.226)),.041,.003,cream)
    b.orb(face+V((0,-.526,0)),(.108,.069,.063),ink)
    b.rod(face+V((-.305,-.216,.157)),face+V((.305,-.216,.157)),.055,.055,brass)
    b.orb(face+V((0,-.333,.179)),(.085,.082,.129),dye)
    return b


if __name__ == "__main__":
    name=argv[1]
    render(name,{"sprite":sprite,"guardian":guardian}[name])

