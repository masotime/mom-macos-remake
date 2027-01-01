"""Raven's two pigments, in the head's resting millimetre coordinates."""
from craft import mix, paint, rgb_ramp, shader_node, variation


def stripe(m, base, coord, pores):
    def op(kind, *xs):
        n = shader_node(m, 'Math', operation=kind)
        for i, x in enumerate(xs):
            paint(m, n.inputs[i], x)
        return n.outputs[0]
    def add(a, b): return op('ADD', a, b)
    def sub(a, b): return op('SUBTRACT', a, b)
    def mul(a, b): return op('MULTIPLY', a, b)
    def minimum(a, b): return op('MINIMUM', a, b)
    def maximum(a, b): return op('MAXIMUM', a, b)
    def clamp(a): return minimum(1., maximum(0., a))
    def hat(v, lo, hi): return clamp(mul(sub(v, lo), 1./(hi-lo)))
    q = shader_node(m, 'SeparateXYZ')
    paint(m, q.inputs[0], coord)
    x, y, z = [mul(c, 1000.) for c in q.outputs[:]]
    dirt = variation(m, 215., 4, coord, distortion=1.4)
    bark = variation(m, 65., 3, coord, distortion=.63)
    a = add(op('ABSOLUTE', x), add(mul(sub(dirt, .5), 2.25), mul(sub(pores, .5), 2.71)))
    d = add(mul(z, -1.), add(add(mul(sub(bark, .5), 2.01), mul(sub(pores, .5), 1.98)), mul(sub(dirt, .5), 2.01)))
    def spline(v, px, py):
        s = py[0]
        for x1, x2, y1, y2 in zip(px, px[1:], py, py[1:]):
            s = add(s, mul(hat(v, x1, x2), y2-y1))
        return s
    def between(v, low, high):
        return mul(hat(sub(v, low), -.51, .51), hat(sub(high, v), -.51, .51))
    knots = [0, 7, 14, 23, 32, 36, 47, 56, 65]
    high = spline(a, knots, [15.8, 16.68, 18.71, 22.6, 23.83, 22.79, 18.81, 14.7, 10.99])
    low = spline(a, knots, [22.5, 23.42, 25.87, 29.31, 32.4, 31.67, 25.1, 18.72, 11.6])
    edge = mul(hat(a, 66., 60.), hat(y, 33., 11.))
    mask = mul(between(d, high, low), edge)
    earth = rgb_ramp(m, dirt, [(.15, (.026, .005, .001)), (.75, (.093, .034, .017))])
    stroke = mix(m, base, earth, mask)
    levels = [14., 20.3, 25., 29.6, 33.6, 37.8, 42., 48., 53.]
    inner = spline(d, levels, [60.1, 47.3, 38.4, 33.1, 36.9, 32.8, 36.9, 45.1, 52.8])
    outer = spline(d, levels, [60.2, 52.2, 47.5, 44.7, 41.3, 44.6, 44.18, 48.4, 52.8])
    chalk = mul(mul(between(a, inner, outer), between(d, 14.5, 54.)), edge)
    ivory = rgb_ramp(m, dirt, [(.17, (.362, .225, .133)), (.79, (.968, .878, .839))])
    return mix(m, stroke, ivory, mul(chalk, add(.69, mul(.49, dirt))))
