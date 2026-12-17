"""Ceremonial headwear and the winged wizard, viewed across the firing arm."""
from math import cos, pi, sin, tau

from craft import (block, cord, ellipsoid, grid, lathe, link, strands,
                   subdiv, surface, thicken)


def feather(pivot, pos, turn, length, width, fabric, gold):
    root = link('Quill', pos=pos, parent=pivot, rot=turn)
    def point(t, u):
        return (u*width*sin(t*pi)**.68, .09*t*t+.025*u*u*sin(t*pi), length*t)
    pen = [point(i/32, j/4-1) for i in range(33) for j in range(9)]
    thicken(grid('Vane', pen, 9, fabric, root), .001)
    cord('Rachis', [point(i/32, 0) for i in range(33)], .002, gold, root)
    paths = []
    for i in range(32):
        t = i/36
        for s in (-1,1):
            paths.append([point(t+.09*u/5, s*u/5) for u in range(6)])
    strands('Barbs', paths, .00061, gold, root, sides=1)


def stars(head, c, number, radius, length, height):
    for i in range(number):
        a = tau*i/number
        pos = (radius*cos(a), .02+radius*sin(a), height)
        torch = link('Spire', pos=pos, parent=head, rot=(0., .43, a))
        z = length*(.65 if i%2 else 1.)
        lathe('Ray', (0,0,0), [(0,.014),(.024,.016),(z*.8,.004),(z,.0004)],
              c.metal, torch, 20, 6)
        ellipsoid('Enamel', (.015,0,.019), (.009,.008,.013), c.gem, torch, 18)


def shroud(head, c, high):
    # A single lined hood cut around the face, falling on either side
    # of the neck and onto the mantle, or an open, transparent-edged veil.
    def edge(t, a):
        fall = .51 if high else .63
        depth = max(0., sin(a))
        over = .5-.5*cos(pi*min(1., max(0., (t-.13)/.65)))
        fold = .011*cos(14*a+3*t)+.007*sin(9*a-4*t)
        r = .139+.036*over+fold
        y = .029+.063*over+.056*depth*over
        z = .109+.046*sin(a)-fall*t+.052*sin(4*a+.7)*t**2+.047*depth*t
        return (r*cos(a), y+r*1.17*sin(a), z)
    n = 128
    start = -.39 if high else .26
    angles = [start+(pi-2*start)*i/(n-1) for i in range(n)]
    shape = [edge(j/29,a) for j in range(30) for a in angles]
    thicken(subdiv(grid('Silk fall', shape, n,c.outer,head,reverse=True),1),.004)
    if high:
        lathe('Raised hood', (0,.015,0),
              [(.016,.139,.162),(.129,.151,.18),(.204,.09),(.249,.031),(.27,0.)],
              c.outer,head,80,12,2.)
        for j in range(3):
            arch = [(.14*cos(a),-.071-.022*sin(a)+.009*j,.086+.133*sin(a))
                    for a in (pi*i/60 for i in range(61))]
            cord('Hood ribbon',arch,.004,c.gimp,head)
        stars(head,c,14,.148,.112,.111)
    else:
        lathe('Headdress', (0,.019,0),
              [(.074,.158),(.122,.152),(.166,.131),(.199,.07),(.206,0.)],
              c.outer,head,80,12,2.)
        for j in range(3):
            cord('Veil braid', [(.155*cos(a),.019+.156*sin(a),.081+.013*j+.008*cos(a*12))
                               for a in (tau*i/180 for i in range(181))], .004,c.gimp,head)
    for line in (0,3,n-4,n-1):
        cord('Embroidered border',[edge(j/29,angles[line]) for j in range(30)],
             .005,c.gimp,head)
    cord('Hem',[edge(1,a) for a in angles],.006,c.gimp,head)
    for a in angles[::6]:
        x,y,z = edge(.96,a)
        ellipsoid('Tear drop',(x,y,z-.03),(.008,.008,.016),c.metal,head,16)


def court(head, c):
    lathe('Black court hat', (0,.02,.047),
          [(0,.144),(.036,.155),(.058,.141),(.166,.119),(.172,0)],
          c.dark,head,n=80)
    block('Mandarin tablet',(0,.013,.239),(.311,.37,.032),c.dark,head,.007)
    block('Gilded upper edge',(0,.013,.248),(.314,.373,.007),c.metal,head,.003)
    for side in (-1,1):
        for i in range(9):
            x = side*(.133+.007*sin(i))
            y = -.165+.045*i
            cord('Cord',[(x,y,.235),(x,y,.046)],.0013,c.metal,head)
            for j in range(7):
                ellipsoid('Lacquer beads',(x,y,.2-.026*j),(.005,.005,.007),
                          c.gem if j%2 else c.gimp,head,12)


def nemes(head, c):
    lathe('Hood of the sun',(0,.02,0),
          [(.051,.142,.17),(.099,.141,.172),(.151,.122),(.182,.064),(.188,.0)],
          c.outer,head,80)
    for side in (-1,1):
        def pt(t,u):
            return (side*(.119+.128*t-.031*u-.018*u**2),.031+(.167-.046*t)*u,
                    .119-.432*t-.047*u*u)
        vs = [pt(j/36,i/16-1.) for j in range(37) for i in range(33)]
        scarf = thicken(grid('Lappet',vs,33,c.outer,head),.005)
        scarf.data.materials.append(c.metal)
        for poly in scarf.data.polygons:
            if poly.index//32%3==0:
                poly.material_index=1
        for u in (-1,1):
            cord('Piping',[pt(i/32,u) for i in range(33)],.005,c.metal,head)
    cord('Cobra',[(0,-.148,.064,1.2),(0,-.15,.146,1),(0,-.166,.194,1.36),
                 (0,-.214,.18,.17)],.018,c.metal,head)


def regalia(head, c):
    kind = c.pattern.crown
    if kind in ('veil','cowl'):
        shroud(head,c,kind=='cowl')
    elif kind=='mandarin':
        court(head,c)
    elif kind=='nemes':
        nemes(head,c)
    elif kind=='turban':
        for i in range(6):
            r = .148-.0017*i*i
            lathe('Wrapped silk',(0,.018,.078+i*.022),
                  [(-.016,r*.81),(-.007,r),(.011,r+.01),(.042,r*.97),(.05,.03)],
                  c.inner if i==2 else c.outer,head,84).rotation_euler.y=.145*cos(2*i)
        feather(head,(0,-.136,.119),(-.23,.26,0),.192,.039,c.inner,c.gimp)
    elif kind=='antlers':
        horn=surface('Horn',(.372,.157,.054),.44,grain=64,depth=.002)
        for side in (-1,1):
            fork=[(.066,.021,.062,1.1),(.125,.054,.176,.9),(.214,.078,.211,.78),
                  (.289,.112,.261,.47),(.318,.135,.35,.015)]
            for i in range(3):
                x,y,z,r=fork[i+1]
                forklet=[(x,y,z,.94*r),(x-.02,y-.037,z+.072,.54*r),
                         (x+.022,y-.056,z+.135,.024)]
                cord('Tine',[(side*x,y,z,r) for x,y,z,r in forklet],.024,horn,head)
            cord('Antler',[(side*x,y,z,r) for x,y,z,r in fork],.034,horn,head)
    elif kind=='plumes':
        number = 4 if c.pattern.name=='Sharee' else 8
        for i in range(-number, number+1):
            pos=(.124*sin(i/5),.034-.136*cos(i/5),.094)
            feather(head, pos,(-.29-.07*cos(i),i*.162,0),
                    .038*number+.067*cos(i*.47),.046,c.outer if i%3 else c.inner,c.gimp)
        stars(head,c,23,.143,.094,.062)
    elif kind=='rays':
        stars(head,c,24,.113,.22,.077)
    elif kind=='ice':
        stars(head,c,16,.117,.13,.053)
        for side in (-1,1):
            for i in range(4):
                feather(head,(side*.119,-.008,.04),(-.57-.32*i,side*.43,0),
                        .17,.026,c.inner,c.metal)
    elif kind=='volcanic':
        for s in (-1,1):
            path=[(s*.081,.02,.057,1.),(s*.143,.107,.099,.9),
                  (s*.19,.118,.169,.51),(s*.194,.068,.229,.23),
                  (s*.17,-.018,.262,.012)]
            cord('Horn',path,.047,c.dark,head)
            lathe('Horn mount',(s*.105,.04,.051),
                  [(0,.052),(.013,.061),(.036,.051)],c.metal,head).rotation_euler.x=-.7
    elif kind=='torc':
        for i in range(3):
            feather(head,(.112,.012,.047),(-.74-.36*i,.25,0),.15,.028,c.outer,c.gimp)
