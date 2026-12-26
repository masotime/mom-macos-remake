"""Draw original brocade patterns in the garment's own UV space.

The loom produces a scalar relief and a second dye mask for Cycles. Nothing
is projected from the camera. A leaf stays on the same patch of velvet
through the turn, inside a pleat and around the back of the same sleeve.
"""
from math import cos, pi, sin, tau

import bpy
import cv2
import numpy as np

from craft import (bsdf, grid, mix, paint, relief, rgb_ramp, shader_node, subdiv,
                   surface, thicken, variation)


class Loom:
    """Coordinates are arbitrary pattern units. V runs upwards from the hem."""
    def __init__(self, width, height, samples=2):
        self.size = width, height
        self.density = samples
        self.work = np.zeros((height*samples, width*samples), np.uint8)
        self.dye = np.zeros_like(self.work)

    def stitch(self, path, width=None, strength=1., *, silk=False):
        cloth = self.dye if silk else self.work
        shade = round(255*strength)
        curve = np.rint(np.asarray(path)*(self.density*16)).astype(np.int32)
        if width:
            cv2.polylines(cloth, [curve], False, shade, max(1, round(width*self.density)),
                          cv2.LINE_AA, shift=4)
        else:
            cv2.fillPoly(cloth, [curve], shade, cv2.LINE_AA, shift=4)

    def band(self, left, low, right, high, density=1., *, silk=False):
        self.stitch([(left, low), (right, low), (right, high), (left, high)],
                    strength=density, silk=silk)

    def drop(self, x, y, dx, dy, radius, shade=1.):
        """A twisted leaf with a fine exposed vein."""
        length = max(.01, (dx**2+dy**2)**.5)
        a, b = -dy*radius/length, dx*radius/length
        def point(t, k):
            curve = sin(t*pi)**.77*(1.-.39*t)*k+.4*sin(t*pi*.98)
            return (x+dx*t+a*curve, y+dy*t+b*curve)
        wing = [point(i/10, k) for k in (1., -1.) for i in
                (range(11) if k == 1. else range(10, -1, -1))]
        self.stitch(wing, strength=shade)
        if radius > 3.2:
            self.stitch([point(i/10, -.16) for i in range(8)], radius*.24, shade*.28)

    def flare(self, x, y, r, n=8, shade=1.):
        p = []
        for j in range(2*n):
            a = pi*j/n
            h = r*(.227 if j%2 else .69 if j%4 else 1.)
            p.append((x+h*cos(a), y+h*sin(a)))
        self.stitch(p, strength=shade)
        if r > 7.:
            self.disc(x, y, r*.175, 0.)
            self.disc(x, y, r*.087)

    def disc(self, x, y, r, shade=1.):
        self.stitch([(x+r*cos(k*pi/8), y+r*sin(k*pi/8)) for k in range(16)], strength=shade)

    def scroll(self, x, y, scale, sign=1, height=1., motif='vine'):
        """An acanthus shoot curling up to a rosette, with offshoots."""
        def at(t):
            theta = 6.45*t
            r = 1.-.89*t
            return (x+sign*scale*(1.-r*cos(theta)), y+height*scale*r*sin(theta))
        self.stitch([at(i/60) for i in range(61)], 1.15+scale*.068)
        for j in range(7):
            t = .019+.078*j
            a, b = at(t)
            u, v = at(t+.09)
            dx, dy = u-a, v-b
            w = .9-.045*j
            which = -1. if j%3==1 else 1.
            dx, dy = w*(dx-.9*sign*dy*which), w*(dy+.9*sign*dx*which)
            length = .34 if motif == 'thorn' else .78
            self.drop(a,b,dx,dy,scale*.186*length)
            if j%2 == 0:
                self.disc(a+dx*1.19,b+dy*1.24,scale*.051)
        a,b = at(1.)
        self.disc(a,b,scale*.132)
        if motif == 'oak':
            for side in (-1.,1.):
                self.drop(x,y,side*scale*.22,scale*.56,.119*scale)
            self.drop(x,y,0.,scale*.88,.149*scale)

    def ornament(self, x, y, width, height, motif, parity=1):
        """A cartouche on the end of a stalk. Width and height are half axes."""
        def sprig(a, b, u, v, w=.117):
            self.drop(x+width*a, y+height*b, width*u, height*v, width*w)
        if motif in ('step', 'sun'):
            for k in (-1,1):
                self.stitch([(x+k*width*u,y+v*height) for u,v in (
                    (0,-.96),(.42,-.96),(.42,-.65),(.75,-.65),(.75,-.33),(1.,-.33),
                    (1.,.36),(.68,.36),(.68,0),(.44,0),(.44,.67),(0,.67))], width*.122)
            self.flare(x,y-.37*height,width*.32,4)
        elif motif in ('wing','feather','ice','flame'):
            self.stitch([(x,y-.94*height),(x,y+height*.9)], max(.8,width*.095))
            for k in (-1,1):
                for j in range(5):
                    w = .9-.132*j
                    up = .41 if motif=='wing' else .51+.03*j
                    sprig(0.,-.88+.286*j,k*w,up,.13 if motif=='ice' else .174)
                    if motif == 'ice':
                        sprig(k*w*.62,-.88+.286*j+up*.62,k*.28,.033,.06)
            if motif == 'ice':
                self.flare(x,y+height*.881,width*.31,6)
        elif motif in ('lotus','bud'):
            for k in (-1,1):
                self.scroll(x,y-.48*height,width*.59,k)
                sprig(0,-.39,k*.79,.94,.202)
                sprig(0,-.32,k*.34,1.04,.21)
            self.flare(x,y+.91*height,width*.25,4)
        else:
            self.scroll(x,y-.56*height,width*.52,parity,motif=motif)
            self.scroll(x,y+.14*height,width*.54,-parity,motif=motif)
            sprig(0.,.28,0.,.6,.12)
            self.flare(x,y+.88*height,width*.24)

    def tree(self, x, y, height, width, side, motif):
        """A winding stem with alternating leaves and chalices of stars.

        The base of the skirt is much wider than the waist. Give each
        shoot more of the pattern toward the belt to counter the taper.
        """
        def branch(t):
            return (x+side*width*(.253*sin(3.6*t*pi+.2)+.061*t),
                    y+height*t)
        def weight(t):
            return width*(.812+.28*t)
        self.stitch([branch(t) for t in np.linspace(0.,.99,117)], .051*width)
        for i in range(15):
            t = .024+i*.063
            cx, cy = branch(t)
            s = (-1)**i*side
            a = .73+.37*cos(9.4*t)
            w = weight(t)
            if i%3:
                self.drop(cx,cy,s*w*.362*a,w*.57,.074*w)
                self.drop(cx+s*.073*w,cy+w*.084,s*w*.59*a,w*.371,.084*w)
                self.disc(cx+s*w*.54*a,cy+w*.315,.032*w)
            else:
                self.scroll(cx,cy,.429*w,s,1.31,motif)
                self.flare(cx+.416*w*s,cy+w*.472,.205*w)
                self.disc(cx+.681*w*s,cy-.148*w,.044*w)
        a,b = branch(.983)
        self.flare(a,b,.287*width)
        for k in (-1,1):
            self.drop(a,b-.131*width,.272*k*width,.095*width,.053*width)

    def lace(self, x, r, repeats, motif, *, horizontal=False):
        """Metal picot, twin braids and a linked garland."""
        w, h = self.size
        length = w if horizontal else h
        def line(t):
            return [(0,t),(length,t)] if horizontal else [(t,0),(t,length)]
        if horizontal:
            self.band(0,x-r,w,x+r,.135,silk=True)
        else:
            self.band(x-r,0,x+r,h,.026 if motif=='star' else .13,silk=True)
        for s in (-1,1):
            for k, t in [(1.,.113),(.78,.044)]:
                self.stitch(line(x+s*r*k), max(1.,r*t))
            for i in range(repeats*5):
                a, b = x+s*r*.894, (i+.5)*length/(repeats*5)
                self.disc(b if horizontal else a, a if horizontal else b, max(.54,.044*r))
        for i in range(-1,repeats+1):
            run = length/repeats
            c = i*run
            s = 1. if i%2==0 else -1.
            if motif in ('step','sun'):
                path = [(x+s*k*r,c+u*run) for k,u in
                        ((0,0),(0,.19),(-.57,.19),(-.57,.82),(.53,.82),
                         (.53,.38),(.068,.38),(.068,.57))]
                self.stitch([p[::-1] if horizontal else p for p in path], .17*r)
            else:
                arc = [(x+s*r*.49*sin(pi*j/24), c+j*run/24) for j in range(25)]
                self.stitch([p[::-1] if horizontal else p for p in arc], .049*r if motif=='star' else .097*r)
                for j in (3,9,15):
                    a,b = arc[j]
                    da, db = -.77*r*s, run*.291
                    if j==3:
                        da *= -.56
                    if horizontal:
                        a,b,da,db=b,a,db,da
                    self.drop(a,b,da,db,.081*r if motif=='star' else .183*r)
                if motif in ('star','ice','thorn'):
                    x1,y1=x-.465*r*s,c+run*.655
                    self.flare(y1 if horizontal else x1,x1 if horizontal else y1,r*.263,6)

    def field(self, xstep, ystep, motif, strength=.59):
        """Small scattered woven emblems underneath the heavier gold work."""
        w, h = self.size
        for i,y in enumerate(range(0,h+ystep,ystep)):
            for x in range((i%2)*xstep//2,w+xstep,xstep):
                if motif in ('bud','lotus','oak'):
                    for j in range(5):
                        a = tau*j/5
                        self.drop(x,y,ystep*.112*cos(a),ystep*.112*sin(a),.032*ystep,strength)
                else:
                    n = 4 if motif in ('sun','step','feather','ember') else 6 if motif=='ice' else 8
                    self.flare(x,y,ystep*(.197 if i%2 else .15),n,strength)
                self.disc(x+xstep*.48,y,ystep*.019,strength)

    def shader(self, title, ground, trim, metal, *, velvet=False, dress=False, lining=None):
        # Two 8-bit weaving plans in one linear texture. The third channel
        # holds stable warp and weft variation rather than object-space noise
        # sliding over the moving garment.
        h, w = self.work.shape
        tex = bpy.data.images.new(title, width=w, height=h, alpha=False, is_data=True)
        values = np.ones((h,w,4), np.float32)
        values[:,:,0] = self.work/255.
        values[:,:,1] = self.dye/255.
        values[:,:,2] = .5+.175*np.cos(np.arange(w)*1.09)+.25*np.sin(np.arange(h)[:, None]*1.77)
        tex.pixels.foreach_set(values.ravel())
        tex.update()
        # Dull the underside of the bullion to separate pearl and
        # ivory silks in the same key as the navy robes.
        light = .25*ground[0]+.68*ground[1]+.07*ground[2]
        if light>.27 and not dress:
            metal = tuple(x*y for x,y in zip(metal,(.743,.414,.163) if metal[2]<.84
                                              else (.31,.451,.737)))
        m = surface(title, ground, .59, sheen=.069 if velvet else .126)
        uv = shader_node(m,'TexCoord').outputs['UV']
        fabric = shader_node(m, 'TexImage', image=tex, extension='EXTEND')
        paint(m, fabric.inputs[0], uv)
        thread = fabric.outputs['Color']
        if lining is not None:
            # Give each side its own weave on the very same solver triangle.
            # Offsetting a second copy can cut through the front at a crease.
            back = shader_node(m,'NewGeometry').outputs['Backfacing']
            facing = shader_node(m,'TexImage',image=lining,extension='EXTEND')
            paint(m,facing.inputs[0],uv)
            thread = mix(m,thread,facing.outputs['Color'],back)
            ground = mix(m,ground,tuple(.835*x+.009 for x in trim),back)
        separate = shader_node(m, 'SeparateColor')
        paint(m, separate.inputs[0], thread)
        gold, facing, weft = separate.outputs[:3]
        dye = mix(m, ground, trim, facing)
        # A finer, less reflective velvet separates the gold stems from the
        # star field under the warm light on the silver hair.
        if velvet:
            glaze = variation(m, 41, 5, uv, distortion=.152)
            slub = variation(m, 177, 3, uv, distortion=.45)
            pile = rgb_ramp(m, glaze, [(.29,(.23,)*3),(.72,(1.965,)*3)])
            dye = mix(m, dye, pile, .82, 'MULTIPLY')
            glint = rgb_ramp(m, slub, [(.33,(.46,)*3),(.64,(1.48,)*3)])
        else:
            glaze = variation(m, 107, 3, uv, distortion=.152)
            slub = variation(m, 717, 2, uv)
            pile = rgb_ramp(m, glaze, [(.29,(.27,)*3),(.72,(1.85,)*3)])
            dye = mix(m, dye, pile, .79, 'MULTIPLY')
            glint = rgb_ramp(m, slub, [(.31,(.69,)*3),(.66,(1.34,)*3)])
        wire = mix(m, metal, glint, .94, 'MULTIPLY')
        # A narrow dark thread follows the outline of pale brocade.
        if light>.27:
            stitch = rgb_ramp(m,gold,[(0.,(1.,)*3),(.284,(.23 if dress else .56,)*3),(.95,(1.,)*3)])
            dye = mix(m,dye,stitch,1.,'MULTIPLY')
        bsdf(m, 'Base Color', mix(m, dye, wire, gold))
        cloth, wire = (.59, .43) if velvet else (.63, .32)
        bsdf(m, 'Roughness', mix(m, (cloth,)*3, (wire,)*3, gold))
        bsdf(m, 'Metallic', mix(m, (.021,)*3, (.579,)*3, gold))
        bsdf(m, 'Emission Color', mix(m, (0.,0.,0.), metal, gold))
        bsdf(m, 'Emission Strength', .047 if velvet else .066)
        low = relief(m, glaze, .0011, .63)
        raised = relief(m, gold, .00165, .88, low)
        relief(m, weft, .00024, .29, raised)
        return m


def patterned(title, part, motif, ground, trim, metal, *, dress=False, lining=None):
    # Broad central field, twin leaf sprays and the split front of the robe.
    if part == 'skirt' and motif=='star':
        fabric = Loom(1536, 900)
        fabric.field(47,48,motif,.74)
        for sign in (-1,1):
            fabric.tree(768+sign*167,57,749,101,sign,motif)
            fabric.lace(768+sign*67,17,14,motif)
            fabric.lace(768+sign*259,12,29,motif)
            fabric.tree(768+sign*327,63,747,54,sign,motif)
        fabric.band(720,0,816,900,.939,silk=True)
        fabric.lace(768,38,12,motif)
        fabric.lace(27,22,28,motif,horizontal=True)
    elif part == 'skirt' and dress:
        fabric = Loom(1536,900)
        fabric.field(49,56,motif,.91)
        for s in (-1,1):
            fabric.tree(768+s*171,57,732,105,s,motif)
            fabric.lace(768+s*78,17,25,motif)
            fabric.lace(768+s*267,18,21,motif)
            fabric.tree(768+s*342,64,731,72,s,motif)
        fabric.band(720,0,816,900,.937,silk=True)
        fabric.lace(768,36,25,motif)
        fabric.lace(24,19,31,motif,horizontal=True)
    elif part == 'skirt':
        fabric = Loom(1536, 768)
        fabric.field(81,54,motif,.87)
        for sign in (-1,1):
            for j in range(7):
                k = 1 if j%2==0 else -1
                x = 768+sign*(137+36*cos(j*.567))
                y = 82+96*j
                fabric.scroll(x,y,42.-2*j,sign*k,motif=motif)
                fabric.drop(x,y,sign*28*k,49,8)
                if j<6:
                    fabric.stitch([(x,y),(x-sign*k*11,y+51),
                                   (768+sign*(137+36*cos((j+1)*.567)),y+96)],3.)
            fabric.lace(768+sign*64,18,14,motif)
            fabric.lace(768+sign*245,9,27,motif)
            for j in range(6):
                fabric.ornament(768+sign*(102+8*cos(2*j)),105+111*j,19,52,motif,sign)
                fabric.ornament(768+sign*201,115+106*j,19,37,motif,-sign)
        fabric.band(724,0,812,768,.86,silk=True)
        fabric.lace(768,40,12,motif)
        fabric.lace(28,24,22,motif,horizontal=True)
    elif part == 'orphrey':
        fabric = Loom(152, 1024)
        ground = tuple(.59*v+.012 for v in trim)
        fabric.field(41,39,motif,.75)
        for x in (21,131):
            fabric.lace(x,16,27,motif)
        for i in range(9):
            fabric.ornament(76,74+i*111,33,44,motif,(-1)**i)
        if motif == 'star' or dress:
            fabric.tree(76,21,981,86,1,motif)
            ground = tuple(c*t for c,t in zip(trim,(.393,.294,.345)))
        fabric.lace(18,15,5,motif,horizontal=True)
    elif part=='near sleeve':
        fabric = Loom(1024,512)
        fabric.field(47,49,motif,1.06)
        for y,r,count in ((64,18,24),(103,8,30),(386,8,29),(446,37,20),(502,8,31)):
            fabric.lace(y,r,count,motif,horizontal=True)
        for x in (240,768):
            fabric.tree(x,64,276,41,1,motif)
    elif part in ('mantle','cloak'):
        fabric = Loom(1024, 640)
        fabric.field(54,44,motif,.82)
        for side in (-1,1):
            x = 512+side*465
            fabric.lace(x,40,10,motif)
            for i in range(6):
                fabric.ornament(x-side*92,72+i*99,38,49,motif,side)
                fabric.scroll(x-side*95,83+i*99,27,-side,motif=motif)
        fabric.lace(29,19,26,motif,horizontal=True)
    elif part == 'facing':
        fabric = Loom(1024,512)
        ground = tuple(.835*x+.009 for x in trim)
        fabric.field(49,39,motif,.74)
        fabric.lace(474,27,26,motif,horizontal=True)
        for k in range(16):
            fabric.ornament((k+.5)*64,371,27,58,motif,(-1)**k)
    elif part in ('sleeve', 'bell'):
        fabric = Loom(1024, 512)
        if motif=='star':
            fabric.field(73,62,motif,1.12)
            fabric.lace(419,64,29,motif,horizontal=True)
            if part == 'bell':
                fabric.lace(318,19,29,motif,horizontal=True)
                fabric.lace(109,21,27,motif,horizontal=True)
                fabric.lace(67,6,21,motif,horizontal=True)
        else:
            if dress:
                fabric.lace(74,16,29,motif,horizontal=True)
                fabric.lace(302,22,31,motif,horizontal=True)
                fabric.lace(427,24,31,motif,horizontal=True)
            fabric.field(59,44,motif,.984)
            for i in range(10):
                fabric.ornament(51.+102.4*i,344,36,71,motif,(-1)**i)
            fabric.lace(451,48,13,motif,horizontal=True)
        fabric.lace(503,7,31,motif,horizontal=True)
    elif part=='surcoat':
        # Make a continuous embroidered chest with a deep, curved yoke.
        # The two vertical braids run to the girdle under its lower border.
        fabric = Loom(1280,1024)
        fabric.field(68,51,motif,.86)
        for s in (-1,1):
            fabric.tree(640+s*185,12,506,93,s,motif)
            fabric.lace(640+s*62,17,24,motif)
            fabric.lace(640+s*310,14,24,motif)
        fabric.band(0,585,1280,1024,.072,silk=True)
        for y,r in ((573,38),(662,14),(897,21),(977,32)):
            fabric.lace(y,r,28,motif,horizontal=True)
        for j in range(11):
            fabric.ornament(1280*(j+.5)/11,775,51,82,motif,(-1)**j)
    elif part=='yoke':
        fabric = Loom(1536, 184)
        fabric.field(56,32,motif,.563)
        for i in range(34):
            fabric.ornament((i+.5)*1536/34,101,19,28,motif,(-1)**i)
        fabric.lace(159,10,43,motif,horizontal=True)
        fabric.lace(47,9,53,motif,horizontal=True)
    elif part == 'brooch collar':
        fabric = Loom(1536,384)
        fabric.field(46,55,motif,1.15)
        for y in (15,102,193,285,370):
            fabric.lace(y,17,29,motif,horizontal=True)
    elif part == 'collar':
        fabric = Loom(1024, 256)
        fabric.field(48,35,motif,.83)
        if motif=='star':
            fabric.lace(96,11,31,motif,horizontal=True)
            fabric.lace(166,7,35,motif,horizontal=True)
        else:
            for i in range(12):
                fabric.ornament((i+.5)*1024/12,96,34,65,motif,(-1)**i)
        for f in (16,221):
            fabric.lace(f,13,32,motif,horizontal=True)
    elif part in ('veil','nemes'):
        fabric = Loom(1024, 768)
        if part=='nemes':
            for j in range(20):
                y = 19.+38*j
                fabric.band(0,y,1024,y+12)
                fabric.band(0,y+14,1024,y+16,.83)
        else:
            fabric.field(49,45,motif,.79)
            for side in (-1,1):
                x = 512+side*438
                for j in range(8):
                    fabric.ornament(x,45+93*j,27.,43.,motif,side)
        for x in (24,1000):
            fabric.lace(x,22,21,motif)
        fabric.lace(738,20,24,motif,horizontal=True)
    elif part == 'belt':
        fabric = Loom(768,96)
        fabric.band(0,0,768,96,.87,silk=True)
        fabric.lace(48,39,29,motif,horizontal=True)
    else:
        fabric = Loom(960,512)
        fabric.field(80,64,motif,.51)
        for s in (-1,1):
            fabric.lace(480+s*59,28,12,motif)
    return fabric.shader(title, ground, trim, metal, velvet=motif=='star' or dress, dress=dress, lining=lining)


def fabric_mesh(name, points, mat, parent, *, inside=None, closed=True, reverse=False,
                thickness=.0025, smooth=1, uv=None):
    """Smooth a sewn panel with its UV seam running between last and first."""
    rows, cols, _ = points.shape
    ob = grid(name, points.reshape(-1,3), cols, mat, parent, closed, reverse)
    m = ob.data
    w = cols if closed else cols-1
    i,j = np.meshgrid(np.arange(w), np.arange(rows-1))
    if uv is None:
        uv = np.dstack(np.meshgrid(np.linspace(0.,1.,w+1),np.linspace(0.,1.,rows)))
    offsets = ((0,0),(0,1),(1,1),(1,0)) if reverse else ((0,0),(1,0),(1,1),(0,1))
    loops = np.stack([uv[j+dy,i+dx] for dx,dy in offsets],axis=2)
    m.uv_layers.new(name='Cut').data.foreach_set('uv',loops.astype(np.float32).ravel())
    if smooth:
        subdiv(ob,smooth)
        # Preserve the weave up to the very edge of a cut panel.
        ob.modifiers[-1].uv_smooth = 'PRESERVE_BOUNDARIES'
    if thickness:
        thicken(ob,thickness)
    if inside:
        m.materials.append(inside)
        ob.modifiers[-1].material_offset = 1
        ob.modifiers[-1].material_offset_rim = 1
    return ob


def fit(ob, points):
    ob.data.vertices.foreach_set('co',np.ascontiguousarray(points, np.float32).ravel())
    ob.data.update()


def indigo(section, blue, lining):
    """Merlin's blue velvet has two plain green facings and no goldwork."""
    # The front is one half of the surcoat. In the aperture the simplified
    # chest has one continuous wrap, like the train below the belt.
    p = Loom(768,512,1)
    green = (.012,.36,.117)
    if section in ('surcoat','belt','coat','skirt'):
        for side in (-1.,1.):
            if section=='skirt':
                # Flare into a short over-robe below the knotted belt.
                strokes = [(384+side*(30+130*t**1.4),512-101*t**.87)
                           for t in np.linspace(0.,1.,57)]
                width = 18.
            elif section=='coat':
                strokes = [(384+side*(36+51*t**4),512*t)
                           for t in np.linspace(0.,1.,29)]
                width = 19.
            else:
                strokes = [(384+side*(64+(98*t**3+42*t if section=='surcoat' else 0)),512*t)
                           for t in np.linspace(0.,1.,29)]
                width = 42.
            p.stitch(strokes,width, .88,silk=True)
            p.stitch(strokes,width*.67,1.,silk=True)
        return p.shader('Emerald binding', blue, green, green, velvet=True)
    p.band(0,492,768,512,.92,silk=True)
    p.band(0,488,768,489,.58,silk=True)
    return p.shader('Turned indigo',blue,(.007,.013,.107),(.06,.14,.51),velvet=True,lining=lining)
