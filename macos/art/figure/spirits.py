"""Animated forest sprites and floating spirits for the tactical view.

Run with the same Blender Python as spearmen.py, e.g. spirits.py guardian --preview.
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


# The same continuous shroud forms a narrow wandering spirit and its
# larger guardian. The shoulders lead the motion, the hem trails it.
linen = mat("Moonlit linen", (.56, .623, .74))
edge = mat("Folded hem", (.40, .52, .74))
veil = mat("Inner veil", (.103, .154, .27))
hollow = mat("Hollow eyes", (.003, .006, .022))
spark = mat("Wisp", (.25, 1.45, 2.8))


def spirit(guardian, step=0, hit=0, march=False, guard=0):
    b = Sculpt()
    height, width = (2.46, .88) if guardian else (1.97, .57)
    phase = step + pi/6 if march else 0
    sway = sin(phase)
    lift = .51 + .12*cos(phase) + .06*hit - .18*guard
    contact(b, width*.92, width*.69)
    # z, horizontal radius, depth, fold amplitude. Keep the hood taut.
    sections = [(0, 1.04, .91, .185), (.025, 1.035, .90, .18),
                (.046, 1.015, .89, .175), (.105, .98, .865, .166),
                (.21, .95, .845, .145), (.36, .944, .81, .125),
                (.46, .916, .783, .109), (.54, .86, .746, .081),
                (.61, .821, .717, .046), (.69, .806, .71, .02),
                (.76, .795, .696, .017), (.83, .758, .658, .01),
                (.89, .677, .598, .006), (.94, .543, .483, .005),
                (.979, .334, .305, .004), (1, .076, .068, 0)]

    def center(h):
        lag = (1-h)**2
        return V((.09*sin(phase-lag*1.75),
                  .38*lag - .18*h - .76*hit*h + .25*guard*h,
                  lift+height*h + .10*hit*sin(pi*h) - .19*guard*h))

    rings = []
    for h, rx, ry, pleat in sections:
        ring = []
        for j in range(64):
            a = tau*j/64
            lag = (1-h)**3
            fold = pleat*(sin(9*a+2*h-.31*sway)+.4*cos(5*a-2*h+phase))
            scallop = .17*sin(5*a+phase) + .093*cos(9*a+1.2*phase)
            side = abs(sin(a))**10
            shoulder = side*max(0, 1-abs(h-.47)/.38)**1.6
            spread = shoulder*(.48+.33*hit+.08*sin(a+phase)-.18*guard)
            x = width*(rx+fold+spread)*sin(a)
            y = -width*(ry+fold)*cos(a) - (hit*.59+.22)*shoulder
            z = lag*(scallop+.15*side) + spread*(.09+.50*hit+.08*sway)
            ring.append(center(h) + V((x,y,z)))
        rings.append(ring)
    b.forms(rings, [edge, gilt if guardian else linen] + [linen]*(len(rings)-3), caps=False)
    b.slab(rings[-1], linen)
    b.forms([rings[0],[p+V((0,0,.18)) for p in rings[0]]], veil, caps=False)
    # A dark oval opening curves into the linen on each side of the face.
    for side in (-1, 1):
        eye = center(.722) + V((side*.304*width,-.65*width,.012))
        b.orb(eye, (.127*width,.103*width,.081*height), hollow)
        b.orb(eye+V((side*.017,-.09*width,-.022)),(.044*width,.037*width,.032*height),spark)
    if guardian:
        # A small gilt clasp, leaving the white silhouette uninterrupted.
        pin = center(.44) + V((0,-width*.923,0))
        for side in (-1, 1):
            last = pin
            for j in range(1, 13):
                t = j/12
                link = center(.44+.13*t) + V((side*.64*width*t, -width*(.925-.32*t*t),0))
                b.rod(last, link, .022, .022, gilt, 6)
                last = link
        b.orb(pin,(.12,.072,.16),brass)
        b.orb(pin+V((0,-.048,0)),(.08,.063,.114),dye)
    return b


if __name__ == "__main__":
    name = argv[1]
    if name == "sprite":
        render(name, sprite)
    elif name in ("guardian", "magicspirit"):
        render(name, lambda *args, **kw: spirit(name == "guardian", *args, **kw), fit=True)
    else:
        raise ValueError(name)
