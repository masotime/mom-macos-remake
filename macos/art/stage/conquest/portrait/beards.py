"""A trailing moustache, a clipped salt beard and a sharp Van Dyke.

Each group starts in the moving skin. The long tails have their own breeze
and chest contact, separate from the short stubble around the upper lip.
"""
import numpy as np

from regalia import path
from tresses import lustre


def whiskers(style, i):
    rng = style.rng
    salt = lustre('Pewter', (.391, .329, .263)) if i == 4 else None
    for side in (-1., 1.):
        if i == 8:
            handlebar(style, rng, side)
        else:
            moustache(style, i, rng, side)
        if i != 3:
            cheeks(style, i, rng, side, salt)
            jawline(style, i, rng, side)
        chin(style, i, rng, side, salt)
    if i == 4:
        stubble(style, rng, salt)


def stubble(style, rng, salt):
    """A graduated hairline across the cheeks, with silver tips."""
    dark, light = [], []
    for side in (-1., 1.):
        for j in range(864):
            y = rng.uniform(-22., 34.)
            line = np.interp(y, [-22., -13., 8., 21., 34.], [-62., -46., -34., -21., -11.])
            z = line+rng.normal(2., 6.9)
            hit = style.look.bvh.ray_cast((side*140., y, z), (-side, 0., 0.))[0]
            if not hit or abs(hit.x) < 23.:
                continue
            length = rng.uniform(3., 10.)*np.clip(1.-(z-line)*.04, .41, 1.)
            # Turn towards the chin at the front of the cheek.
            v = np.array((side*rng.uniform(.13, .45), rng.uniform(-.81, -.43), -1.))
            strand = np.asarray(hit)+np.linspace(0., length, 9)[:, None]*v
            strand[:, 0] += side*np.array([-.45, .04, .19, .47, .62, .55, .46, .19, -.07])
            (light if rng.random() < .157 else dark).append(strand)
        # The short growth beneath the lower lip grades into the beard
        # at the corners. Leave a small bare arc below the centre.
        for _ in range(172):
            a = rng.uniform(3., 30.)
            z = -70.64+6.52*(a/30.)**1.65+rng.normal(-.46, 1.39)
            x = side*a
            y = style.look(x, z)
            if y > -5.:
                continue
            v = np.array((side*rng.uniform(-.24, .33), rng.uniform(-.88, -.44), -1.))
            t = np.linspace(0., rng.uniform(3.53, 8.1), 9)
            strand = (x, y+.19, z)+t[:, None]*v
            (light if rng.random() < .127 else dark).append(strand)
    style.draw('Fine growth', dark, 4, radius=.07, bend=.29, spread=.94, kink=10., skin=True)
    style.draw('Guard hair', light, 3, mat=salt, radius=.067, bend=.24, spread=.69, skin=True)


def handlebar(style, rng, side):
    # The short hairs at the centre grow downwards. Comb the longer
    # bristles around the lip corners in a narrow, pointed sweep.
    guides = []
    for _ in range(293):
        x = rng.uniform(.82, 38.61)
        u = x/44.
        length = 2.41+4.75*np.sin(np.pi*u)
        end = min(rng.uniform(41.3, 47.6), x+length*rng.uniform(.73, 1.32))
        shade = rng.uniform(-1., 1.)
        taper = rng.normal(0., .977)
        weight = rng.uniform(.74, 1.62)
        guide = []
        for t in np.linspace(0., 1., 9):
            q = x+(end-x)*t
            u = q/45.
            thick = (1.68+1.46*np.sin(u*np.pi))*(1.-.69*u*u)
            z = -53.39-16.82*u**2.83-1.47*np.exp(-(u/.162)**2)
            z += thick*shade+taper*(.74+.39*u)+4.01*(.5-t)
            at = side*q
            skin = min(style.look(at, z), -30.43+.0128*q*q)
            y = skin+.52-weight*(1.-np.exp(-9.*t))*(1.74-.69*u)
            guide.append((at, y, z))
        guides.append(guide)
    style.draw('Van Dyke', guides, 3, radius=.08, bend=.64, spread=.95, kink=13., skin=True)


def moustache(style, i, rng, side):
    sweep, train = [], []
    # Fan short hairs away from the philtrum. Their length diminishes
    # approaching the corners, where the hair turns down the jaw.
    for _ in range(356):
        u = rng.random()
        x = side*(.15+u*24.1)
        z = {3: -48.83, 4: -48.52}[i]-u**1.53*(10.37 if i != 4 else 9.71)-rng.uniform(.0, 4.12)
        z -= .73*np.exp(-(u/.18)**2)
        if i == 3:
            z += 1.17*np.sin(np.pi*u)-4.21*u**4
        else:
            z -= 1.76*(1.-u)
        y = style.look(x, z)+.56
        length = rng.uniform(.53, 1.31)
        dx = side*(6.67+3.8*np.sin(u*np.pi))*length
        dz = (4.11+5.7*u**3)*length
        if i == 3:
            # Follow the long philtrum down. The short hairs comb
            # together above the lip before the two ends separate.
            dz += (1.67+2.82*(1.-u))*length
            dx *= 1.04
        if i == 4:
            dz *= 1.83-.74*u
            dx *= .854
        a = rng.uniform(.61, 2.77)
        line = []
        for t in np.linspace(0., 1., 9):
            q = x+t*dx
            h = z-dz*(.48*t+.52*t*t)
            p = style.look(q, h)-a*(1.35-np.exp(-t*11.))
            line.append((q, p if t else y, h))
        sweep.append(line)
    for _ in range(147):
        u = rng.random()
        x = side*((3.23 if i == 3 else 1.27)+u*20.1)
        z = {3: -48.83, 4: -49.36}[i]-8.51*u+rng.uniform(-2., 1.24)
        if i == 3:
            z += .94*np.sin(np.pi*u)-2.92*u**4
        y = style.look(x, z)+.36
        q = rng.normal(0., 1.)
        a = side*(1.58*q+22.8)
        b = side*(2.17*q+33.86)
        c = rng.normal(0., 1.62)
        if i == 3:
            # Overlapping fine strands spread just before the turn and
            # come together again at the tips. Four handles stay stiff.
            drop = rng.uniform(-13., 12.)
            line = [(x, y, z), (x*.45+.55*a, y-3.91, z-3.14),
                  (b*.742, -30.19+c, -59.89+q*1.31-2.17*u),
                  (b*.964, -25.18+c, -74.67+drop*.411),
                  (b*1.035, -22.43+c, -94.4+drop),
                  (b*1.016, -18.34+c, -119.+drop),
                  (b*.97, -18.81+c, -142.+drop),
                  (b*.914, -17.81+c, -168.+drop*1.22),
                  (side*(32.+q), -20.1+c, rng.uniform(-245., -175.))]
        else:
            line = path([(x, y, z), (x*.56+a*.44, y-3.1, z-3.15),
                       (a*.984, -26.63+c, -56.41+q*2.17),
                       (b*.928, -22.61+c, -62.93+q*1.79),
                       (b*1.03, -18.+c, -76.1+q*2.84)], 9)
        if i == 3:
            line = np.asarray(line)
            line[2:, 0] *= .971
            line[4:, 0] *= 1.-.155*np.linspace(.0, 1., 5)
            line[4:, 1] += rng.uniform(-3.6, 3.6, 5)
            line[2:, :2] += rng.normal(0., 1.79, (7, 2))
            line[4:, 0] += side*rng.uniform(-2.76, 1.29)
            line[4:, 2] = line[3, 2]+(line[4:, 2]-line[3, 2])*rng.uniform(.31, 1.12)
        train.append(line)
    style.draw('Philtrum', sweep, 4, radius=.057 if i == 3 else .073,
               bend=.71 if i == 3 else .79, spread=1.21, kink=8., skin=True)
    style.draw('Brush', train, 2 if i == 3 else 4, radius=.062 if i == 3 else .075,
               bend=1.36 if i == 3 else .539, spread=2.37 if i == 3 else 1.53,
               kink=17.1 if i == 3 else 9., skin=True, free=i == 3, front=True)


def cheeks(style, i, rng, side, salt):
    dark, grey = [], []
    # Sample the surface from the side, following the angle of the jaw
    # right up to the ear instead of trying to project it onto the face.
    rows = 1142 if i == 4 else 522
    for _ in range(rows):
        u = rng.random()
        y = -20.+u*77.
        if i == 4:
            high = np.interp(y, [-20., -10., 8., 21., 41., 57.], [-63., -46., -34., -21., -6., -1.])
            low = np.interp(y, [-20., -10., 6., 37., 57.], [-90., -86., -80., -73., -61.])
            length = rng.uniform(11., 23.)
        else:
            high = np.interp(y, [-20., -6., 13., 27., 41., 57.], [-85., -79., -73., -64., -26., -2.])
            low = np.interp(y, [-20., -10., 6., 37., 57.], [-93., -91., -86., -74., -57.])
            length = rng.uniform(7., 15.)
        z = rng.uniform(low, high)+rng.normal(0., 3.31)
        hit = style.look.bvh.ray_cast((side*140., y, z), (-side, 0., 0.))[0]
        if not hit or abs(hit.x) < 14.:
            continue
        x = hit.x
        edge = min(1., max(.0, (-z-19.)/51.))
        dx = side*rng.uniform(1.39, 4.57 if i == 4 else 3.01)
        dy = -length*(.29+.55*edge)
        dz = -length*(1.-.29*edge)
        line = path([(x-.82*side, y, z), (x+.81*dx, y+.26*dy, z+.21*dz),
                   (x+dx, y+.46*dy, z+.57*dz),
                   (x+.86*dx-edge*6.2*side, y+dy, z+dz)], 9)
        (grey if i == 4 and rng.random() < .216 else dark).append(line)
    if i == 8:
        # Clipped guard hairs turn the corner between the combed
        # sideburn and the short beard below the ear.
        for _ in range(183):
            z = rng.uniform(-61., -28.)
            y = rng.uniform(38., 53.)-.1*abs(z+37.)
            hit = style.look.bvh.ray_cast((side*130., y, z), (-side, 0., 0.))[0]
            x = hit.x
            d = rng.uniform(5., 11.)
            dark.append(path([(x-.7*side, y, z), (x+1.8*side, y-.08*d, z-.4*d),
                              (x+side, y-.38*d, z-.81*d), (x-.83*side, y-.63*d, z-d)], 9))
    style.draw('Jaw', dark, 10, radius=.081, bend=.64, spread=2.51, kink=10., skin=True)
    style.draw('Silver guard hairs', grey, 6, mat=salt, radius=.081, bend=.68, spread=2.17, skin=True)


def jawline(style, i, rng, side):
    short = []
    for _ in range(541 if i == 4 else 307):
        x = side*rng.uniform(1., 49.)
        a = abs(x)
        h = 75.6-.67*max(0., a-24.) if i == 4 else 89.1-.42*max(0., a-19.)
        z = -rng.uniform(h, h+13.)+rng.normal(0., 2.02)
        y = style.look(x, z)
        if y > 29. or not y:
            continue
        dx = side*rng.uniform(-5., 1.)
        length = rng.uniform(4.37, 13.6)
        short.append(path([(x, y+1., z), (x+dx*.43, y-2.67, z-length*.44),
                           (x+dx, y-1.52, z-length)], 9))
    style.draw('Stubble', short, 6, radius=.082, bend=.69, spread=1.87, skin=True)


def chin(style, i, rng, side, salt):
    dark, grey = [], []
    for _ in range(468 if i == 4 else 357):
        w = rng.random()
        if i == 4:
            x = side*(w*33.)
            z = -70.96-rng.random()*20.37+6.7*w*w
            # Feather the roots up under the lower lip and carry the
            # corners into the sideburns along the mandibular ridge.
            z += 1.21*np.sin(w*11.8)-1.67*np.exp(-((w-.31)/.19)**2)
            if abs(x) < 17. and z > -71.65:
                z -= 1.34
            point = -121.5+18.*w**1.61+rng.uniform(-3., 7.)
        else:
            x = side*w*(11.9 if i == 3 else 9.88)
            z = (-73.22 if i == 3 else -71.23)-rng.random()*23.83+1.-2.*w+rng.normal(0., 1.)
            point = (-262.+rng.uniform(-42., 94.) if i == 3 else -137.+rng.uniform(-8., 21.)+8.*w)
        if i == 3:
            z += 1.79-4.16*w*w
        if i == 8:
            z -= 4.84*w*w+3.73
            x *= 1.073
        y = style.look(x, z)+.55
        if y > -4.:
            continue
        spread = rng.uniform(1., 8.)
        if i == 3:
            line = [(x, y, z), (x*1.07, y-2.4, z-5.4), (x*1.19, -27.42-spread, z-15.1),
                  (x*1.269, -29.67-spread, -113.), (x*1.16, -28.45-spread, -136.),
                  (x*.95, -31.6-spread, -175.), (x*.73, -31.2-spread, -213.),
                  (x*.55, -28.6-spread, point*.875), (x*.36, -27.8-spread, point)]
            line = np.asarray(line)
            line[2:, 0] += rng.normal(.0, 2.57, (7,))
            line[3:, :2] += rng.uniform(-5.18, 5.18, 2)
            line[5:, 0] += side*rng.uniform(-9.87, 6.67)
            # Stagger the ends in two feathery points, with a few longer
            # central wisps surviving below the edge of the red panel.
            pull = rng.uniform(.38, 1.13)
            line[3:, 2] = line[2, 2]+(line[3:, 2]-line[2, 2])*pull
        else:
            wide = .91 if i == 4 else .31
            line = path([(x, y, z), (x*1.06, y-4., z-5.),
                       (x*1.21, -29.-spread+12.*w*w, z*.67+point*.33),
                       (x*1.18, -26.4-spread+10.*w*w, z*.34+point*.66),
                       (x*wide, -20.9-spread+8.*w*w, point)], 9)
        (grey if i == 4 and rng.random() < .46-.21*w else dark).append(line)
    style.draw('Point', dark, 3 if i == 3 else 11, radius=.059 if i == 3 else .093,
               bend=1.26 if i == 3 else .984, spread=2.27, kink=19. if i == 3 else 10.6,
               skin=True, free=i == 3, front=True)
    style.draw('Pewter tips', grey, 9, mat=salt, radius=.093, bend=.869, spread=2.2, skin=True)
