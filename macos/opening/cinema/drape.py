"""Tower costume, in metres. The sleeve is supported from above by the arm."""
from functools import lru_cache
from math import exp, pi
import numpy as np

from edit import FPS, SHOTS, envelope, ramp


def unit(v):
    return v/np.linalg.norm(v, axis=-1, keepdims=True)


def casting_arm(side, t):
    """Place the hand, then solve the two rigid arm segments toward a bent elbow."""
    shoulder = np.array([side*.184, .035, 1.454])
    lift = envelope(t, (0., 0.), (.19, .025), (1.22, .82), (1.67, .93),
                    (2.31, .74), (3.25, .78), (4.08, 1.), (5.56, .71))
    reach = ramp(t, 3.31, 4.07)
    if side < 0:
        wrist = np.array([-.241+.012*lift, -.538-.011*lift-.009*reach, 1.649+.048*lift])
        pole = np.array([-.22, .09, -1.])
        turn = (-1.946-.086*lift+.046*reach, .16-.031*lift, -.163+.024*reach)
        curl = .32-.128*lift-.07*reach
    else:
        wrist = np.array([.673+.013*lift, .207+.018*lift, 1.329+.026*lift-.012*reach])
        pole = np.array([0., .77, -.46])
        turn = (-1.389-.073*lift, -.44, 1.55-.057*reach)
        curl = .41-.133*lift
    # The pole resolves which side of the shoulder-wrist line the elbow takes.
    d = np.linalg.norm(wrist-shoulder)
    upper, lower = .342, .306
    along = (d*d+upper*upper-lower*lower)/(2*d)
    axis = (wrist-shoulder)/d
    bend = unit(pole-axis*np.dot(pole, axis))
    elbow = shoulder+along*axis+np.sqrt(upper**2-along**2)*bend
    return shoulder, elbow, wrist, turn, curl


def supports(side, t, rows, arm=casting_arm):
    """Smooth the elbow join without lifting the cuff off the fitted sleeve."""
    shoulder, elbow, wrist, _, _ = arm(side, t)
    cuff = wrist-.077*unit(wrist-elbow)
    f = np.linspace(0., 1., rows)[:, None]
    a, b = (elbow-shoulder)/.6, (cuff-elbow)/.4
    # Rounded positive part of f-.6, with a straight section either side.
    arc = np.where(f < .8, np.maximum(f-.4, 0.)**2/.8, f-.6)
    spine = shoulder+a*f+(b-a)*arc
    direction = unit(a+(b-a)*np.clip((f-.4)/.4, 0., 1.))
    # Flatten the opening in world space. Only the shoulder cap follows
    # the full tilt of the upper arm.
    direction[:, 2] *= (1.-np.clip(f[:, 0]/.52, 0., 1.))**2
    direction = unit(direction)
    width = unit(np.cross(direction, (0., 0., 1.)))
    down = np.cross(direction, width)
    return spine, width, down


def measure(rows):
    """Distance from the centre of the fitted arm to the top and hanging hem."""
    f = np.linspace(0., 1., rows)[:, None]
    ease = f*f*(3.-2.*f)
    return .108-.025*ease, .108+.211*ease**2+.049*f**4


@lru_cache(maxsize=2)
def cloth(side, rows, arm=casting_arm):
    """A strip of hanging panels, solved at 120 Hz with gravity and drag.

    Pin the top row to the moving arm. Constrain vertical and crosswise
    distances, with softer bias threads resisting shear. Only the displacement
    from the tailored drape is transferred to the detailed surface. Simulate
    once per take so rendering frame N alone gives the same hem as playback.
    """
    substeps, layers = 4, 6
    height = measure(rows)[1]
    z = np.linspace(0., 1., layers)[:, None, None]
    def pattern(t):
        spine, _, _ = supports(side, t, rows, arm)
        return spine[None, :, :]-z*height*np.array([0., 0., 1.])

    return suspend(pattern, SHOTS[10].count, substeps)


def suspend(pattern, count, substeps=4, *, wind=None, contacts=None, drag=3.4):
    """Settle and integrate a cut of cloth in world coordinates.

    The top edge follows the support. Rows below it are free to lag, even
    after the driving joints stop. Return displacements at camera times.
    """
    rest = pattern(0.)
    layers, rows, _ = rest.shape
    dt = 1./(FPS*substeps)
    ids = np.arange(layers*rows).reshape(layers, rows)
    # In each set the pairs are disjoint, so each constraint pass can
    # update all its edges together without order-dependent writes.
    edges = []
    for offset in range(2):
        for group, strength in ((ids, 1.), (ids.T, .62)):
            edges.append((group[offset:-1:2].ravel(), group[offset+1::2].ravel(), strength))
        edges.append((ids[offset:-1:2, :-1].ravel(), ids[offset+1::2, 1:].ravel(), .19))
        edges.append((ids[offset:-1:2, 1:].ravel(), ids[offset+1::2, :-1].ravel(), .19))
    inv_mass = np.ones((layers*rows, 1))
    inv_mass[:rows] = 0.
    inv_mass[-rows:] = .71  # heavier embroidered hem
    links = []
    for i, j, k in edges:
        weights = inv_mass[i]+inv_mass[j]
        live = weights[:, 0] > 0.
        i, j, weights = i[live], j[live], weights[live]
        links.append((i, j, k*inv_mass[i]/weights, k*inv_mass[j]/weights))

    x = rest.reshape(-1, 3).copy()
    prev = x.copy()
    # Settle under its own weight before exposing the first frame.
    frames = []
    for step in range(-FPS*substeps, (count-1)*substeps+1):
        t = step*dt
        target = pattern(t).reshape(-1, 3)
        x, prev = x+(x-prev)*exp(-drag*dt), x
        x[:, 2] -= 9.81*dt*dt
        if wind:
            x += wind(t).reshape(-1, 3)*dt*dt
        x[:rows] = target[:rows]
        # Crosswise distances change slightly where the sleeve rides
        # up over the elbow. The length of each drop stays constant.
        lengths = [np.linalg.norm(target[j]-target[i], axis=1, keepdims=True)
                   for i, j, _, _ in links]
        for _ in range(4):
            for (i, j, a, b), length in zip(links, lengths):
                v = x[j]-x[i]
                shift = v*(1.-length/np.linalg.norm(v, axis=1, keepdims=True))
                x[i] += a*shift
                x[j] -= b*shift
            if contacts:
                contacts(t, x.reshape(rest.shape)[1:])
        if step >= 0 and step % substeps == 0:
            frames.append((x-target).reshape(rest.shape))
    return np.stack(frames)


def hanging_sleeve(side, t, rows, cols, cap, arm=casting_arm):
    """Drape a rounded cap, a fitted upper arm and a vertical, folded bell."""
    spine, width, down = supports(side, t, rows, arm)
    top, drop = measure(rows)
    f = np.linspace(0., 1., rows)[:, None]
    # Room over the bent elbow and the upward slant of the forearm.
    top += .013*np.exp(-((f-.75)/.19)**2)
    a = (np.arange(cols)*2*pi/cols)[None, :]
    q = .5+.5*np.sin(a)
    weight = f*f*(3.-2.*f)
    # The upper edge rests just outside the undersleeve. Taper the hanging
    # folds into a soft point under the hand, keeping room for the wrist.
    lateral = (.108-.031*weight)*np.cos(a)*(1.+weight*.51*(1.-2.*q))
    tension = np.sin(9*a-5*f+.3*side)+.54*np.sin(15*a-9*f)
    lateral *= 1.+weight*.059*tension
    lateral += q*weight*(.018*np.sin(31*f+3*q+side)+.008*np.sin(46*f-2*q))
    # A ridge with a tucked shadow to one side. Tension from the shoulder
    # band fans into the elbow. Below the elbow the pleats turn vertical.
    def crease(d):
        return np.exp(-d*d)-.72*np.exp(-1.6*(d-1.39)**2)
    pinch = (.006*crease((q-.31+.143*f)/.063)
             +.004*crease((q-.56-.32*f)/.069)*(1.-f))
    pleat = (.006*crease((f-.32-.23*q+.07*q*q)/.055)*(1.-q)
             +.011*crease((f-.46-.37*q+.136*q*q)/.046)
             +.006*crease((f-.79+.145*q-.162*q*q)/.039)*q)
    lateral += np.cos(a)*(pinch*np.sin(pi*f)+pleat*np.sin(q*pi)**.91)
    depth = q*(top+drop)-top
    depth += (1.-q)*weight*(.003*tension+.005*q*np.sin(5*a+.32*side))
    axis = np.cross(width, down)
    seam = -.016*q**2*weight+.007*weight*(1.-q)*np.cos(5*a+f)
    points = (spine[:, None]+lateral[:, :, None]*width[:, None]+depth[:, :, None]*down[:, None]
              +seam[:, :, None]*axis[:, None])

    # Interpolate the mesh simulation down each pleat, with the portion
    # above the arm fully supported. The lining and braid use the same rings.
    motion = cloth(side, rows, arm)[round(t*FPS)]
    at = np.clip(depth/drop, 0., 1.)*(len(motion)-1)
    j = np.minimum(at.astype(int), len(motion)-2)
    k = np.arange(rows)[:, None]
    points += (motion[j, k]+(at-j)[:, :, None]*(motion[j+1, k]-motion[j, k]))

    centers = spine+.5*(drop-top)*down
    rings = points-centers[:, None]
    arc = np.arange(-cap, 0)*1.56/cap
    cap_centers = spine[0]+.1*np.sin(arc[:, None])*axis[0]
    cap_rings = np.cos(arc[:, None, None])*rings[0]
    return np.vstack((cap_centers, centers))[:, None], np.vstack((cap_rings, rings))
