"""Layered mountain ridges and fractured ground in the storm valley."""
import numpy as np

from craft import grid, link, surface, bsdf, relief, variation, rgb_ramp, shader_node, paint, mix


def noise(x, y, seed=393):
    """Deterministic, smooth, signed two-dimensional value noise."""
    lut = np.random.default_rng(seed).uniform(-1., 1., (256, 256))
    i, j = np.floor(x).astype(np.int32), np.floor(y).astype(np.int32)
    u, v = x-i, y-j
    u, v = u*u*(3-2*u), v*v*(3-2*v)
    def row(r):
        return (1-u)*lut[r % 256, i % 256]+u*lut[r % 256, (i+1) % 256]
    return (1-v)*row(j)+v*row(j+1)


def crags(x, y, seed, octaves=7):
    """Ridges displaced along faults. Compress the finer bands near the valleys."""
    n = 0.
    a = 1.
    x = x+.48*noise(x*1.09, y*1.26, seed+1)
    y = y+.41*noise(y*1.61, x*2.41, seed+2)
    for i in range(octaves):
        v = noise(x, y, seed+3+i)
        r = (.84-np.abs(v))**2
        n += (r-.24)*a
        a = a*(.36+.48*r)
        x, y = 1.73*x+.984*y+2.45, -.984*x+1.73*y-1.87
    return n


def mountains(cam, skyline, depth=120., seed=1, scale=1.):
    """Sculpt successive folds of mountains behind a given camera position.

    The horizon guide is specified as screen-space (u, v) samples at the start
    of the shot. The terrain stays in world space as the camera moves.
    """
    anchor = link('Far pass', pos=cam.location, rot=cam.rotation_euler)
    w, h = 451, 78
    cols = np.linspace(-.31, 1.31, w)
    x, y = np.meshgrid(cols, np.linspace(-1., 1., h))
    u, v = np.array(skyline).T
    base = np.interp(cols, u, v)
    for i, mist in enumerate(((.079, .073, .076), (.043, .046, .057), (.014, .019, .027))):
        d = depth*(1.6-.43*i)
        width = 36*d/cam.data.lens
        z = -d*(1+.143*y)
        slope = np.abs(y+.135*np.cos(x*13.+i))**1.34
        rough = crags(6.67*x, y*.865, seed+121*i)
        top = base+(.062*i-.03)*scale+.059*np.cos(18*x+i*1.8)*scale
        height = (.5-top+(.093*rough-.106*slope)*scale)-.205*np.maximum(0., -y-.5)
        vs = np.stack(((x-.5)*width, height*width*9/16, z), axis=-1)
        granite = surface('Haze', (.103, .109, .087), .94)
        # A raking moon only catches the upper facets of distant crags.
        normal = shader_node(granite, 'NewGeometry').outputs['Normal']
        facing = shader_node(granite, 'VectorMath', operation='DOT_PRODUCT')
        paint(granite, facing.inputs[0], normal)
        paint(granite, facing.inputs[1], (-.685, .31, .66))
        rim = rgb_ramp(granite, facing.outputs['Value'], [
            (.15, (.0, .0, .0)), (.63, (.021, .024, .033)), (.97, (.074, .077, .073))])
        bsdf(granite, 'Emission Color', mix(granite, mist, rim, .74, 'ADD'))
        bsdf(granite, 'Emission Strength', .65)
        veins = variation(granite, .58, detail=6)
        bsdf(granite, 'Base Color', rgb_ramp(granite, veins, [
            (.24, (.018, .021, .015)), (.57, (.122, .128, .083)), (.79, (.361, .34, .267))]))
        relief(granite, veins, .58, .62)
        grid('Sawtooth ridge', vs.reshape((-1, 3)).tolist(), w, granite, anchor)
