"""Sculpting helpers shared by the extended companies and bestiary."""
from math import sin, cos, tau, pi
from sys import argv
from functools import partial
from spearmen import (V, Sculpt, mat, ink, leather, amber, brass, gilt, steel,
                       silver, pearl, midnight, dye, highlight, shadow, render, pose)
from formation import (bronze, beard, skin, copper, moss, bone, jade, raven,
                       violet, frost, wine, tan, horn, skull, blade, Outfit, rider,
                       fur, rust, darkfur)
from spirits import contact

ash = mat("Ash", (.245,.260,.309),.11)
aqua = mat("Turquoise",(.041,.443,.512),.28)
garnet = mat("Garnet",(.71,.023,.048),.24)
flame = mat("Fire",(2.3,.30,.046))
sun = mat("Sun",(2.73,1.11,.08))
azure = mat("Ultramarine",(.036,.132,.46),.32)
umber = mat("Walnut",(.19,.074,.021))
lilac = mat("Twilight",(.44,.318,.554))
orchid = mat("Sorcerous light",(1.2,.19,1.99))
cyan = mat("Aether",(.13,1.45,2.17))
cream = mat("Alabaster",(.96,.634,.39))
slate = mat("Slate",(.11,.144,.189))
olive = mat("Lichen",(.21,.194,.079))
plum = mat("Plum",(.23,.034,.094))


def export(factory):
    name = argv[1]
    render(name, partial(factory,name),fit=True)


def merge(b, other, transform, palette=None):
    offset=len(b.verts)
    b.verts.extend(V(transform(V(p))) for p in other.verts)
    for face, paint in zip(other.faces,other.colors):
        if paint in shadow:
            continue
        b.faces.append(tuple(offset+i for i in face))
        b.colors.append(palette.get(paint,paint) if palette else paint)


def tint(b, palette, start=0):
    b.colors[start:]=[palette.get(p,p) for p in b.colors[start:]]


def resize(b, x, y, z):
    b.verts=[V((a*x,c*y,d*z)) for a,c,d in b.verts]


def pipe(b,points,radii,material,n=10):
    # Tangent frame remains parallel as a horn, tail or streamer flexes.
    rings=[]
    side=V((1,0,0))
    for i,(p,r) in enumerate(zip(points,radii)):
        tangent=(points[min(len(points)-1,i+1)]-points[max(0,i-1)]).normalized()
        axis=tangent.cross(side)
        if axis.length<.01:
            axis=tangent.cross(V((0,0,1)))
        axis.normalize()
        side=axis.cross(tangent).normalized()
        rings.append([p+r*(side*cos(j*tau/n)+axis*sin(j*tau/n)) for j in range(n)])
    b.forms(rings,material)


def feathers(b, origin, side, phase, span, primary, secondary, guard=0):
    """Jointed pinions with overlapping primary and covert feathers."""
    lift=sin(phase)
    trail=sin(phase-.92)
    def at(x,y,z):
        return origin+span*V((x*side*(1-.29*guard),y+.42*guard*x,z))
    joint=at(.39,.15,.21+.37*lift)
    wrist=at(.83,-.025,.45+.64*lift)
    b.rod(origin,joint,.146*span,.116*span,secondary)
    b.rod(joint,wrist,.128*span,.092*span,primary)
    for j in range(13):
        f=j/12
        root=wrist.lerp(joint,min(1,1.28*f))
        tip=at(1.62-1.45*f,.24+.78*sin(f*1.98),.27+.63*trail-.56*f+.12*sin(5*f))
        mid=root.lerp(tip,.58)+V((.06*side,.024,.12))*span
        width=span*V((.062*side,.11*(1-f),-.044))
        b.slab([root,mid-width,tip,mid+width],secondary if j%3==2 else primary)
        b.rod(root,mid,.085*span,.09*span,primary)
        b.rod(mid,tip,.09*span,.006*span,primary if j%3 else secondary)
        q=root.lerp(mid,.91)+V((0,0,.035*span))
        b.rod(root,q,.114*span,.026*span,secondary)
    b.orb(wrist,(.15*span,.14*span,.15*span),brass)
    b.orb(wrist+V((0,-.107*span,.008)),(.086*span,.063*span,.084*span),dye)
    return joint,wrist


def membrane(b, origin, s, phase, span, paint, frame, guard=0):
    """Bowed skin between five separately posed fingers."""
    def p(x,y,z):
        return origin+span*V((s*x*(1-.19*guard),y+.28*guard*x,z))
    elbow=p(.44,.12,.39+.29*sin(phase))
    carpus=p(.88,-.16,.54+.48*sin(phase))
    b.rod(origin,elbow,.141*span,.082*span,frame)
    b.rod(elbow,carpus,.094*span,.066*span,frame)
    b.rod(carpus,carpus+span*V((s*.097,-.18,.09)),.08*span,.003,bone)
    ribs=[p(x,y,z+k*sin(phase-.72-.16*j)) for j,(x,y,z,k) in enumerate([
        (1.67,.44,.22,.66),(1.45,.95,.064,.64),(1.07,1.22,-.09,.56),
        (.62,1.17,-.22,.4),(.23,.77,-.28,.29),(.03,.07,-.18,.09)])]
    for j,tip in enumerate(ribs):
        b.rod(carpus,tip,.055*span,.011*span,frame)
        if j==0:
            continue
        corner=ribs[j-1]
        mid=corner.lerp(tip,.5).lerp(carpus,.19)
        raised=mid.lerp(carpus,.46)+V((0,0,span*.155))
        for a,d in ((corner,mid),(mid,tip),(tip,carpus),(carpus,corner)):
            b.slab([a,d,raised],paint)
    b.slab([origin,elbow,carpus,ribs[-1]],frame)
    return elbow,carpus


def face(b,p,flesh,hair,eye=ink,style="crop",sway=0):
    b.orb(p+V((0,-.037,-.021)),(.189,.184,.221),flesh)
    b.orb(p+V((0,-.204,-.047)),(.037,.04,.041),flesh)
    b.rod(p+V((-.057,-.195,-.115)),p+V((.057,-.195,-.115)),.009,.009,leather)
    if style!="bare":
        b.orb(p+V((0,.042,.064)),(.224,.213,.206),hair)
    for s in (-1,1):
        q=p+V((.074*s,-.214,-.01))
        b.orb(q,(.029,.015,.022),eye)
        b.rod(q+V((-.035*s,0,.021)),q+V((.07*s,.026,.057)),.017,.006,hair)
        b.orb(p+V((s*.18,-.028,-.03)),(.039,.042,.063),flesh)
        if style in ("long","braid","flow","wild"):
            for j in range(5):
                a=p+V((s*(.16+.029*sin(j)),j*.051-.056,.088-j*.033))
                end=a+V((s*(.025+.03*j),.108+.09*j+sway,
                         -.32-.27*(style!="wild")+.08*cos(j)))
                mid=a.lerp(end,.5)+V((s*.061,.06,.104))
                pipe(b,[a,mid,end],[.092,.092,.007],hair)
                if style=="braid":
                    b.orb(mid,(.095,.093,.045),brass)
        if style in ("beard","wild"):
            for j in range(4):
                q=p+V((s*.041*j,-.196+.015*j,-.123))
                b.rod(q,q+V((s*.02,-.135,-.36+.069*j)),.076,.016,hair)


def crest(b,p,paint,gem):
    b.stack(p,[(.024,.225,.226),(.068,.24,.238),(.088,.233,.228)],[brass,paint])
    b.orb(p+V((0,-.231,.071)),(.055,.036,.061),gem)
    for j in range(7):
        a=tau*j/7
        q=p+V((.217*sin(a),-.217*cos(a),.053))
        b.rod(q,q+V((.065*sin(a),-.065*cos(a),.23+.094*cos(a*3))),.071,.003,paint)


def mantle(b,p,material,border,motion,depth=1.32):
    b.stack(p,[(-depth,.445,.393,.12+motion),(-depth+.046,.448,.393,.12+motion),
               (-depth+.10,.437,.375,.104+motion),(-.52,.305,.26,.042),
               (-.368,.248,.21)], [border,dye,material,material],28,.085)


def field_pack(b,chest,step):
    p=chest+V((0,.273,-.285))
    b.stack(p,[(-.312,.251,.194),(-.234,.329,.217),(.22,.337,.246),(.258,.258,.191)],
            [umber,leather,bronze],8)
    b.rod(p+V((-.437,0,.25)),p+V((.437,0,.25)),.153,.153,bone,16)
    for s in (-1,1):
        b.rod(p+V((s*.225,0,-.32)),p+V((s*.225,0,.25)),.06,.063,amber)
        b.rod(p+V((s*.184,0,.25)),p+V((s*.231,0,.25)),.161,.161,leather)
        b.orb(p+V((s*.337,.042,-.16)),(.138,.138,.16),tan)
        b.rod(p+V((s*.337,.042,-.075)),p+V((s*.33,.04,.081)),.059,.039,gilt)
    b.rod(p+V((0,.215,-.249)),p+V((0,.235,.204)),.073,.059,dye)


def pole(b,h,hit,kind):
    up=V((-.094,-sin(.191+1.24*hit),cos(.191+1.24*hit))).normalized()
    tip=h+up*{"pike":1.65,"javelin":1.02,"stick":1.04}.get(kind,1.34)
    b.rod(h-up*.982,tip,.041,.032,leather)
    b.rod(tip-.146*up,tip,.053,.048,brass)
    if kind=="stick":
        b.orb(tip,(.075,)*3,bronze)
    else:
        b.rod(tip,tip+.31*up,.079,.002,pearl)
        b.pennon(tip-.121*up,up,1)


def axe(b,h,hit,side=-1,size=1):
    axis=V((.26*side,-sin(.15+1.61*hit),cos(.15+1.61*hit))).normalized()
    tip=h+axis*.767*size
    edge=axis.cross(V((1,0,0))).normalized()
    b.rod(h-axis*.27*size,tip+axis*.119*size,.051,.046,leather)
    for k in (-1,1):
        a=tip+edge*k*.28*size
        b.slab([tip-axis*.093,a-axis*.25*size,a+edge*k*.083,a+axis*.14*size,tip+axis*.085],silver)
        b.rod(a-axis*.25*size,a+edge*k*.083,.027,.014,pearl)
        b.rod(a+edge*k*.083,a+axis*.14*size,.017,.012,pearl)
        b.rod(tip,a,.064,.037,steel)
    b.orb(tip,(.103,)*3,brass)

def levitate(b,height):
    # Move all of the figure, including soles that rest below the floor
    # plane. Only the three translucent contact polygons stay on the ground.
    floor={i for face,paint in zip(b.faces,b.colors) if paint in shadow for i in face}
    b.verts=[V((x,y,z if i in floor else z+height)) for i,(x,y,z) in enumerate(b.verts)]

