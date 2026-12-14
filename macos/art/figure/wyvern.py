"""Saddle wyvern. Shared Blender camera and shader conventions in spearmen.py.

The shoulder and wrist lift first. Five fingers fan out and flex on a
delayed beat. Each membrane bay balloons between its own pair of spars.
The hind claws, lashing tail, jaw, reins and rider follow the same pose.
"""
from math import cos, sin, tau, pi

from spearmen import (
    V, Sculpt, mat, ink, leather, brass, gilt, steel, silver, pearl,
    midnight, dye, highlight, render
)
from spirits import contact

hide = mat("Rust scales", (.55, .085, .019))
crest = mat("Copper ridge", (.92, .23, .037), .22)
under = mat("Ocher belly", (.90, .46, .115))
umber = mat("Umber tendons", (.21, .034, .009))
edge = mat("Bronze wing edge", (.51, .104, .018), .15)
silk = mat("Vermilion membrane", (.74, .142, .021))
sun = mat("Sunlit membrane", (.94, .28, .043))
sable = mat("Velvet wing tips", (.102, .011, .006))
horn = mat("Horn", (.83, .65, .37))
fang = mat("Fangs", (1, .97, .75))
olive = mat("Olive skin", (.36, .29, .065))
iris = mat("Amber eye", (1.6, .74, .033))
hair = mat("Braids", (.042, .012, .009))


def web(b, carpus, a, d, camber):
    """Triangular sail panel with a scalloped trailing edge."""
    def point(t, u):
        p = carpus.lerp(a.lerp(d, u), t)
        bulge = sin(pi*u)*t
        p += V((0, 0, camber*bulge*(1.4-t)))
        return p.lerp(carpus, .13*bulge*t)
    cuts = [0, .26, .52, .77, .94, 1]
    for i in range(5):
        for j in range(5):
            x, y = cuts[i:i+2]
            u, v = j/5, (j+1)/5
            r = [point(x, u), point(y, u), point(y, v), point(x, v)]
            b.slab(r[:-1] if i == 0 else r, (silk, sun, silk, edge, sable)[i])


def wing(b, root, s, lift, trail, reach, guard):
    def p(x, y, z):
        return root + V((x*s, y, z))
    joint = p(.31, -.40, .12)
    elbow = p(.78, .02, .20+.35*lift)
    wrist = p(1.33-.18*guard, -.58+.44*reach, .36+.65*lift)
    b.rod(joint, elbow, .18, .112, hide)
    b.rod(elbow, wrist, .13, .067, crest)
    b.orb(elbow, (.125,.14,.11), hide)
    b.orb(wrist, (.109,.107,.094), crest)
    b.rod(wrist, wrist+V((s*.16,-.22,.16)), .073, .002, horn)
    b.slab([joint, elbow, wrist, p(.27,.49,.02)], hide)

    sweep = .17*lift*lift+.17*reach+.26*guard
    fingers = [
        p(2.44-sweep, -.2+.66*reach, .11+.86*trail),
        p(2.13-sweep, .53+.47*reach, .04+.82*trail),
        p(1.60-sweep*.70, .99+.22*reach, -.01+.77*trail),
        p(1.01-sweep*.30, 1.19+.13*reach, -.08+.74*trail),
        p(.56, 1.07, -.08+.53*trail),
        p(.26,.49,.03)]
    for i, digit in enumerate(fingers):
        if i:
            web(b, wrist, fingers[i-1], digit, .19+.10*(lift-trail))
        b.rod(wrist, digit, .047 if i else .07, .014, umber, 8)
        if i < 5:
            b.rod(digit, digit+(digit-wrist).normalized()*.097, .032, .001, horn, 7)
        if i==0:
            b.band(wrist,digit,.28,.38,.065,under)
    return elbow,wrist


def ridge(b, points, material):
    # Longitudinal sections of the neck, spine and tapering tail.
    b.forms([[V((x+dx*cos(j*tau/14), y, z+dz*sin(j*tau/14)))
              for j in range(14)] for (x, y, z), dx, dz in points], material)


def pilot(b, seat, beat, hit, guard):
    b.orb(seat, (.35,.38,.16), leather)
    body = seat + V((0, .004-.16*hit+.073*guard, .33-.063*guard))
    b.rod(seat, body, .21, .25, steel)
    b.band(seat,body,.23,.34,.226,brass)
    b.orb(body, (.30,.187,.182), midnight)
    face = body + V((0, -.07-.06*hit, .266))
    b.orb(face, (.221, .204, .224), olive)
    b.orb(face+V((0, -.13,-.070)), (.17, .120,.108), olive)
    b.orb(face+V((0, .028,.1)), (.239,.218,.162), steel)
    b.rod(face+V((0, .028,.086)),face+V((0, .028,.126)),.241,.236,brass)
    b.orb(face+V((0,-.175,.106)), (.064, .04,.067), dye)
    for i in range(4):
        p = face + V((0,.17+.10*i,.11-.064*i+.03*beat))
        b.orb(p,(.069,.078,.080-.008*i),hair)
    for s in (-1,1):
        eye = face + V((s*.097,-.183,.01))
        b.orb(eye, (.052,.041,.031),ink)
        b.orb(eye+V((0,-.027,0)), (.019,.021,.013),iris)
        b.rod(face+V((s*.118,-.181,-.145)), face+V((s*.164,-.242,-.001)),.041,.002,fang)
        b.rod(face+V((s*.17,.016,-.015)), face+V((s*.317,.11,.064)),.058,.001,olive)
        knee = seat + V((s*.37,-.17,-.187))
        boot = seat + V((s*.371,.07,-.434))
        b.rod(seat+V((s*.12,0,.03)), knee, .119,.097,dye)
        b.rod(knee, boot, .091, .067,leather)
        b.orb(knee,(.093,.093,.091),brass)
        b.orb(boot+V((0,-.043,0)),(.081,.132,.08),leather)

        shoulder = body + V((s*.243,.003,.009))
        elbow = shoulder + V((s*.096,-.057,-.188))
        hand = seat + V((s*.20,-.394-.08*hit,.134))
        b.rod(shoulder, elbow,.101,.081,olive)
        b.rod(elbow, hand,.083,.064,steel)
        b.orb(hand,(.088,.073,.083),leather)
        b.orb(shoulder,(.137,.145,.125),brass)
        b.orb(shoulder+V((0,0,.04)),(.139,.145,.115),dye)

    # Banner cloth fastened to both shoulders.
    strips = []
    for i in range(6):
        t = i/5
        strips.append([body + V((x*(.209+.112*t), .114+.80*t, .098-.26*t+.083*sin(5*t+beat)+.041*x*x))
                       for x in (-1,-.83,0,.83,1)])
    for i in range(5):
        for j in range(4):
            b.slab([strips[i][j],strips[i][j+1],strips[i+1][j+1],strips[i+1][j]],
                   gilt if j in (0,3) else dye if j==1 else highlight)


def wyvern(step=0, hit=0, march=False, guard=0):
    b = Sculpt()
    lift = sin(step)*march + .36*(not march) - .8*hit + .45*guard
    trail = sin(step-.48)*march + .24*(not march) - .64*hit + .53*guard
    beat = -cos(step)*march
    root = V((0, -.18*hit+.135*guard, 1.33+.086*beat-.13*hit-.113*guard))
    contact(b, .60+.06*beat,.43+.044*beat)
    flip = .27*sin(step+.65)*march+.14
    tail = []
    for i in range(9):
        t = i/8
        pt = root + V((flip*(1-cos(3.5*t)), .47+1.82*t,
                       -.12-.28*sin(pi*t)+.30*t*t+.155*t*sin(3*t-step)))
        tail.append((pt,.206-.17*t,.18-.141*t))
        if i%2==0:
            b.rod(pt,pt+V((0,.116,.26-.123*t)),.081-.022*t,.001,crest,7)
    ridge(b,tail,hide)
    tip=tail[-1][0]
    b.rod(tip,tip+V((.035,.12,.021)),.049,.115,under)
    b.rod(tip+V((.035,.12,.021)),tip+V((.036,.28,.072)),.115,.001,sable)
    b.orb(root,(.43,.82,.386),hide)
    b.orb(root+V((0,-.225,-.136)),(.343,.60,.312),under)
    head = root+V((0,-1.162-.24*hit+.211*guard,.128+.16*guard-.145*hit-.061*beat))
    neck = [(root+V((0,-.29,.02)),.352,.36),
            (root+V((0,-.59,.13)),.29,.266),
            (head+V((0,.308,-.02)),.204,.232),
            (head,.293,.251)]
    ridge(b,neck,crest)
    ridge(b,[(p+V((0,0,-d*.57)),w*.77,d*.56) for p,w,d in neck],under)
    for j in range(4):
        p = head+V((0,.17+.141*j,.16))
        b.rod(p,p+V((0,.19,.23-.025*j)),.105,.004,umber)
    b.orb(head,(.341,.349,.272),hide)
    jaw = head+V((0,-.31,-.144-.142*hit))
    b.orb(jaw,(.216,.342,.091),under)
    b.orb(jaw+V((0,-.046,.05)),(.198,.295,.049),sable)
    b.orb(head+V((0,-.31,.012)),(.248,.414,.139),crest)
    seat = root+V((0,.015,.339))
    for s in (-1,1):
        wing(b,root,s,lift,trail,hit,guard)
        hip = root+V((s*.209,.30,-.11))
        knee = hip+V((s*.177,-.241,-.252))
        ankle = knee+V((s*.061,.457-.31*hit,-.154+.028*beat))
        foot=ankle+V((s*.023,-.061-.225*hit,-.204-.05*hit))
        b.rod(hip,knee,.213,.139,hide)
        b.rod(knee,ankle,.14,.084,crest)
        b.rod(ankle,foot,.088,.09,umber)
        for j in (-1,0,1):
            toe=foot+V((j*.106,-.102,.003))
            b.rod(foot,toe,.062,.037,hide)
            b.rod(toe,toe+V((0,-.063,-.101)),.051,.001,horn)
        eye=head+V((s*.243,-.192,.079))
        b.orb(eye,(.077,.085,.07),sable)
        b.orb(eye+V((s*.026,-.036,.002)),(.054,.064,.047),iris)
        b.rod(eye+V((s*.103,.105,.089)),eye+V((-s*.097,-.136,.009)),.089,.038,crest)
        b.orb(head+V((s*.124,-.61,.093)),(.051,.062,.035),umber)
        for j in range(3):
            tooth=head+V((s*(.195-.018*j),-.304-.127*j,-.047))
            b.rod(tooth,tooth+V((0,.019,-.127-.069*(j==2))),.055,.002,fang,7)
        base = head+V((s*.19,.066,.11))
        crook = base+V((s*.145,.21,.151))
        b.rod(base,crook,.131,.075,horn)
        b.rod(crook,crook+V((s*.061,.201,.171)),.079,.002,pearl)
        for i in range(2):
            root_spur=head+V((s*.248,.06,.019-.11*i))
            b.rod(root_spur,root_spur+V((s*.24,.191,-.09*i)),.089,.004,crest)
        bit=head+V((s*.309,-.02,-.054))
        b.orb(bit,(.055,.054,.051),brass)
        b.rod(bit,seat+V((s*.20,-.394-.08*hit,.134)),.022,.028,leather,6)
    pilot(b,seat,beat,hit,guard)
    return b


if __name__ == "__main__":
    render("wyvern", wyvern)
