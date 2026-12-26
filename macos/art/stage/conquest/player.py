"""Faces, gaze and head dressing for the in-game performances."""
from functools import partial
from math import cos, sin, pi, tau
from random import Random

import numpy as np
from mathutils import Vector

from blocking import BREATH
from brocade import fit
from craft import cord, ellipsoid, grid, link, strands, subdiv, surface
from edit import ramp
from faces import age_lines, flesh, gauss, irises, sculpt, unit
from headgear import Fall, Regalia
from tresses import Tresses
from wardrobe import STANDING, rgb


# Jaw breadth, cheek width, nose projection and downward tip, brow relief,
# eye angle and relative colour of the lower lip. Displacements in mm.
PROFILES = {
    0: (1.05, 1.06,  2.,  .2,  2., -.3, .59),
    1: (1.19, 1.12,  1.,   2, 3.5,  .5, .62),
    2: (.78,  1.06, -6., -4., -3., 2.4, .34),
    3: (.89,  1.08, -4., -1.,  .3,  3., .62),
    4: (1.06, 1.02,  5.,  1.,  3.,  .9, .58),
    5: (1.09, 1.03,  1.,  1., 4.5, -.4, .65),
    8: (1.12, 1.07,  3.,  2., 4.9, .88, .58),
    9: (.74,   .99, -2., -4., -3., 1.5, .42),
    10:(.87,  1.04, -3., -3.,  .5, 2.6, .68),
    11:(.76,   .98, -3., -2., -2., 1.2, .38),
    12:(.978, 1.04, -3., -1., 1.2,  .4, .61),
    13:(.79,  1.01,  .7, -2., -2., 2.6, .31),
}


def eye_shadow(ax,z):
    return gauss(ax,34.,18.)*gauss(z,7.+.197*(ax-33.),7.4)


def likeness(c, close=False, book=False):
    """Sculpt in the opening rig's eye coordinates before skinning the jaw."""
    if c.index==9:
        from freya import likeness as freya
        return partial(freya,close=close)
    jaw, cheek, projection, tip, brow, tilt, blush = PROFILES[c.index]
    soft = c.index in (2,11,13)
    def shape(v, neutral, flush, stubble):
        x,y,z = neutral.T
        ax = np.abs(x)
        front = unit((33-y)/38.)
        mentum = unit((-z-48)/47)*front
        high = gauss(z,-26,26)*gauss(ax,47,26)*front
        v[:,0] *= 1.+(jaw-1.)*mentum+.86*(cheek-1.)*high
        v[:,1] -= projection*gauss(ax,0.,14)*gauss(z,-28.,21.)*front
        v[:,2] -= tip*gauss(ax,0.,18.)*gauss(z,-31.,13.)*front
        v[:,1] -= brow*gauss(z,13.,13.)*gauss(ax,23.,23.)*front
        v[:,2] += tilt*gauss(ax,44.,12.)*gauss(z,0.,12.)*front
        if soft:
            # Narrow chin, short lower third and a less hollow midface.
            v[:,2] += mentum*8.
            v[:,1] -= 6.*gauss(ax,42.,17.)*gauss(z,-54.,26.)*front
            v[:,1] += 3.5*gauss(ax,4.,26.)*gauss(z,-108.,12.)*front
            v[:,0] *= 1.-.072*gauss(z,-33.,15.)*gauss(ax,0.,32.)*front
            stubble *= .147
            stubble += .54*gauss(ax,36,15.)*gauss(z,5,5.)*front
        elif c.index in (10,12):
            stubble *= .38
        stubble[:] = unit(stubble+.64*gauss(ax,32,16)*gauss(z,4,5)*front)
        if c.index in (0,3):
            # Compressed lower lid and the fold at the side of the nose.
            hollow = gauss(ax,31.,21.)*gauss(z,-11.-.14*(ax-29.),3.)*front
            smile = gauss(ax,19.-(z+47)*.272,3.92)*gauss(z,-53.,18.)*front
            cheekbone = gauss(ax,46.,17.)*gauss(z,-23.,13.)*front
            v[:,1] += 5.47*hollow+6.24*smile-6.49*cheekbone
            plane = gauss(z,-28.+(ax-42.)*.2,10.)*gauss(ax,43.,16.)*front
            bag = gauss(z,-8.,3.1)*gauss(ax,32.,19.)*front
            v[:,1] -= bag*4.
            stubble[:] = unit(stubble+.26*bag+.113*gauss(z,-34.,41.)*front)
            flush[:] = unit(flush+.271*plane)
            v[:,2] += -2.6*gauss(z,12.,7.)*gauss(ax,26.,24.)*front
            socket = gauss(ax,31.,26.)*gauss(z,1.,12.)*front
            stubble[:] = unit(stubble+.477*hollow+.68*smile+.48*socket+.204*front)
        lip = gauss(ax,0.,26.)*gauss(z,-72.,8.)*front
        flush[:] = unit(flush*.61+.99*lip)
        color = rgb(c.pattern.skin)
        if c.index in (2,3,4,8,10,12,13):
            color = tuple(t*s for t,s in zip(color,(.731,.829,1.136)))
        if c.index == 1:
            color = (.571,.239,.094)
        if c.index==12:
            color = (.417,.141,.059)
        if c.index==0:
            color = (.633,.274,.172)
            # Sloping planes on the forehead, a hooked nose, compressed
            # upper eyelid and high, russet cheeks under the temples.
            temple = gauss(z,26.,32.)*gauss(ax,52.,25.)*front
            furrow = gauss(z,19.,21.)*gauss(ax,6.,3.7)*front
            lid = gauss(z,-3.,7.)*gauss(ax,32.,14.)*front
            v[:,1] += 3.27*temple+2.98*furrow
            v[:,1] -= 1.72*gauss(ax,2.,12.)*gauss(z,-28.,19.)*front
            v[:,1] -= 1.74*lid
            v[:,2] += 1.013*lid
            v[:,2] -= 1.427*gauss(ax,4.,19.)*gauss(z,-38.,17.)*front
            stubble[:] = unit(stubble+.168*temple+.491*furrow+.19*lid)
            if close:
                # Lift the brow ridge and deepen the lines down from
                # the cheekbone. Leave room for the eyelid on the turn.
                v[:,1] -= 3.18*gauss(ax,29.,19.)*gauss(z,16.,11.)*front
                v[:,1] += 2.81*gauss(ax,31.,16.)*gauss(z,-41.,17.)*front
                v[:,1] -= 3.5*gauss(ax,41.,18.)*gauss(z,-23.,12.)*front
                v[:,1] -= 3.88*gauss(ax,7.,14.)*gauss(z,-35.,21.)*front
                v[:,2] += .71*gauss(z,4.,6.)*gauss(ax,31.,24.)*front
                tint = gauss(ax,21.+.36*(-z-38.),3.)*gauss(z,-45.,16.)*front
                stubble[:] = unit(stubble+.32*tint+.109*socket)
                v[:,0] *= 1.+.058*gauss(z,25.,48.)*front
                v[:,1] += 1.54*gauss(ax,23.+.27*(-z-39.),2.1)*gauss(z,-42.,14.)*front
                v[:,1] -= 1.61*gauss(ax,13.,5.)*gauss(z,22.,11.)*front
            if book:
                # The high book light otherwise flattens the cheek and nostril.
                v[:,1] += 10.21*gauss(ax,2.,12.)*gauss(z,-29.,19.)*front
                v[:,1] -= 1.69*bag+.28*lid+2.03*cheekbone-.72*hollow
                v[:,2] -= 1.92*gauss(ax,4.,13.)*gauss(z,-52.,13.)*front
                stubble[:] = unit(stubble*.944+.116*hollow-.274*plane-.156*bag)
                color = (.642,.266,.139)
                v[:,1] -= 4.11*gauss(ax,9.,13.)*gauss(z,-49.,13.)*front
                v[:,2] += 2.02*gauss(ax,4.,24.)*gauss(z,-37.,12.)*front
                v[:,1] -= 2.48*gauss(ax,5.,5.)*gauss(z,-34.,7.)*front
                v[:,1] += 1.96*gauss(ax,9.,5.)*gauss(z,-38.,8.)*front
                v[:,1] -= 2.41*gauss(ax,29.5,12.)*gauss(z,-8.,7.)*front
        if c.index in (1,11):
            color = tuple(t*s for t,s in zip(color,(.789,.872,.921)))
        if book and c.index==11:
            color = tuple(t*s for t,s in zip(color,(.721,.676,.608)))
            stubble[:] = unit(stubble + .121*eye_shadow(ax,z))
        lips = (color[0]*(.635 if soft else (.506 if c.index==0 else .461)),color[1]*blush*.584,color[2]*blush*.89)
        # Reduce the lower third and open the top of the cheeks in the
        # young faces. Retain the eye anchors used by the blink rig.
        midface = gauss(z,-34.,37.)*front
        lipline = gauss(z,-72.,11.)*front
        jawline = gauss(z,-83.,29.)*front
        if soft:
            v[:,0] *= 1.-.106*jawline-.055*midface
            v[:,1] += 3.35*gauss(ax,0,29.)*midface
            v[:,2] += .74*gauss(ax,0,27.)*lipline+1.62*unit((-z-16)/40)*front
            v[:,1] -= (5.87 if c.index in (2,13) else 3.56)*lip
            v[:,1] -= 4.37*gauss(ax,44.,22.)*gauss(z,-28.,18.)*front
            v[:,1] += 1.71*eye_shadow(ax,z)*front
            stubble[:] = unit(stubble+.58*eye_shadow(ax,z)*front+.37*gauss(ax,34.,27.)*gauss(z,-7.,6.)*front)
        elif c.index == 1:
            # Long planes below high cheekbones and a hollow temple.
            v[:,1] += 7.58*gauss(z,-58.,18.)*gauss(ax,44.,19.)*front
            v[:,1] -= 4.97*gauss(z,-27.,14.)*gauss(ax,45.,18.)*front
            v[:,2] -= 3.8*gauss(ax,18.,17.)*gauss(z,9.,8.)*front
            v[:,0] *= 1.+.032*gauss(z,-60.,22.)*front
            stubble[:] = unit(stubble+.61*eye_shadow(ax,z)+.25*jawline)
        elif c.index == 10:
            v[:,1] -= 4.47*lip
            v[:,1] -= 1.87*gauss(ax,41.,14.)*midface
            v[:,0] *= 1.-.041*midface
        elif c.index == 12:
            v[:,1] -= 4.8*gauss(ax,53.,26.)*midface
            v[:,1] -= 3.62*lip
            v[:,0] *= 1.+.12*gauss(ax,4.,24.)*midface
            v[:,2] += 2.2*gauss(ax,40.,23.)*lipline
            v[:,2] += 4.62*gauss(ax,0.,49.)*gauss(z,-103.,21.)*front
            v[:,1] += 3.81*gauss(ax,41.,18.)*gauss(z,-53.,23.)*front
            v[:,1] -= 2.26*gauss(ax,3.,14.)*gauss(z,-31.,19.)*front
            v[:,1] -= 2.64*gauss(ax,46.,17.)*gauss(z,-31.,17.)*front
            stubble += .126*gauss(ax,32.,17.)*gauss(z,4.,9.)*front
            stubble += .192*gauss(ax,9.,6.)*gauss(z,-42.,4.)*front
            v[:,2] -= 2.35*gauss(ax,19.,15.)*gauss(z,12.,9.)*front
        elif c.index in (3,4):
            v[:,2] += 4.*gauss(ax,32.,21.)*jawline
            v[:,1] -= 4.*gauss(ax,3.,21.)*lipline
        if close:
            # The portal camera is close enough to see the eyelid margins.
            # Fade the stage makeup under its softer, frontal light.
            stubble *= .72 if c.index in (0,3) else .73 if soft else .668
            if c.index == 0:
                color = (.466,.184,.102)
                # Cut two grooves into the cheeks, curving below the lids.
                trough = z+13.-.023*(ax-33.)**2
                field = front*gauss(ax,33.,19.)
                crease = (gauss(trough,0.,1.43)+.62*gauss(trough,-5.,2.))*field
                v[:,1] += 1.521*crease
                furrows = gauss(ax,5.,3.31)*gauss(z,17.,12.)*front
                v[:,1] += 1.86*furrows
                v[:,1] += 1.71*gauss(ax,42.,25.)*gauss(z,-45.,19.)*front
                v[:,2] += 1.03*gauss(ax,7.,15.)*gauss(z,-33.,14.)*front
                v[:,1] -= 1.03*gauss(trough,2.9,2.7)*field
                stubble[:] = unit(stubble+.162*furrows+.272*crease)
                v[:,1] -= 2.41*gauss(ax,6.,12.)*gauss(z,-36.,13.)*front
                v[:,1] -= 2.44*gauss(ax,3.,14.)*gauss(z,-18.,19.)*front
                v[:,2] -= 2.03*gauss(ax,3.,15.)*gauss(z,-28.,13.)*front
                # Pinch the temple over the outer eye, then fill the lid.
                crow = gauss(ax,49.,9.)*gauss(z,-6.2,10.)*front
                v[:,1] += 2.17*crow
                v[:,1] += .89*cheekbone+1.21*bag+1.02*hollow-.87*lid
                v[:,2] -= .85*lid
                v[:,1] += 3.8*gauss(ax,3.,12.)*gauss(z,-29.,7.)*front
                stubble[:] = unit(stubble+.13*hollow-.092*bag+.124*furrow)
                v[:,1] -= 2.68*gauss(ax,5.,6.8)*gauss(z,-29.,13.)*front
                naris = gauss(ax,9.,4.1)*gauss(z,-42.,3.4)*front
                nasion = gauss(ax,14.,5.8)*gauss(z,-23.,21.)*front
                v[:,1] += 1.9*naris+3.28*nasion
                v[:,0] *= 1.-.133*gauss(ax,9.,13.)*gauss(z,-31.,18.)*front
                stubble[:] = unit(stubble+.394*naris+.23*nasion)
                stubble[:] = unit(stubble+.26*crow)
                # Soften the upturned mouth, deepen the philtrum.
                v[:,2] -= 1.52*gauss(ax,3.,18.)*gauss(z,-51.,14.)*front
                v[:,1] -= 1.38*gauss(ax,10.,12.)*gauss(z,-35.,9.)*front
            if soft:
                # Round the mandible into the throat all the way back to
                # the ear, not just the central portion visible in profile.
                chin = gauss(z,-99.,25.)*unit((91.-y)/63.)
                angle = gauss(z,-83.,27.)*gauss(ax,45.,23.)*unit((113.-y)/83.)
                v[:,0] *= 1.-.093*chin-.088*angle
                v[:,1] -= 2.16*gauss(ax,0.,4.)*gauss(z,-100.,11.)*front
                v[:,1] += 4.4*gauss(ax,4.,19.)*chin-2.24*angle
                v[:,2] += 4.1*chin+2.8*angle
                v[:,2] += 3.04*gauss(ax,23.,11.)*lipline
                v[:,0] *= 1.+.061*lipline
                v[:,1] -= 2.1*lip
                v[:,1] += 1.3*gauss(ax,11.,6.)*gauss(z,-28.,11.)*front
                lips = (color[0]*.502,color[1]*.136,color[2]*.28)
                v[:,2] += (z+72.)*.61*lip
                v[:,1] += 1.22*gauss(ax,23.,23.)*gauss(z,14.,19.)*front
                v[:,2] += .573*gauss(ax,31.,18.)*gauss(z,3.,3.)*front
                warmth = gauss(z,-27.,15.)*gauss(ax,45.,18.)*front
                flush[:] = unit(flush+.231*warmth)
                stubble[:] = unit(stubble+.18*gauss(z,9.,4.)*gauss(ax,37.,18.)*front)
            elif c.index in (0,3):
                # The heavy upper lid casts a real shadow. Keep the folds
                # below it shallow enough to take the reflected firelight.
                v[:,1] -= 3.12*hollow+3.48*smile
                v[:,1] += 1.74*bag
                v[:,2] += (5. if c.index == 0 else 4.)*gauss(ax,23.,10.)*lipline
                v[:,0] *= 1.-.133*lipline
                v[:,2] -= .28*(z+72.)*lip
                lips = tuple(a*.68+b*.32 for a,b in zip(lips,color))
                flush[:] = unit(flush+.18*plane)
            # Split the jaw from the hollow under the cheek. Leave the
            # midline free to follow the lips and the eye corners pinned.
            point = gauss(z,-104.,23.)*gauss(ax,7.,30.)*front
            ramus = gauss(z,-79.,29.)*gauss(ax,47.,28.)*unit((134.-y)/92.)
            arch = gauss(z,-35.,19.)*gauss(ax,51.,25.)*front
            hollow = gauss(z,-51.,23.)*gauss(ax,37.,18.)*front
            cupid = gauss(z,-66.,11.)*gauss(ax,0.,16.)*front
            corners = lipline*gauss(ax,24.,14.)
            mask = gauss(z,-16.,28.)*gauss(ax,28.,28.)*front
            if soft:
                chin = gauss(z,-104.,23.)*unit((108.-y)/94.)
                v[:,0] *= 1.-.136*ramus-.054*chin-.02*arch
                v[:,1] += 4.46*point+.26*hollow-.21*arch
                v[:,1] -= 1.35*cupid+1.46*lip
                v[:,1] -= 1.02*gauss(ax,7.,18.)*gauss(z,-80.,3.)*front
                v[:,1] += 1.06*gauss(ax,7.,15.)*gauss(z,-85.,4.)*front
                v[:,2] += 5.94*chin+1.86*ramus+.92*corners+.94*arch
                v[:,2] += -.99*lipline+1.06*cupid+(.241*(z+70.))*gauss(ax,7.,15.)*lipline-.16*gauss(ax,0.,14.)*gauss(z,-74.,5.)
                v[:,0] *= 1.+.085*lipline
                v[:,2] += .85*gauss(z,-39.,17.)*gauss(ax,0.,22.)*front
                v[:,0] *= 1.-.036*gauss(z,-32.,15.)*gauss(ax,0.,28.)*front
                t = gauss(ax,2.,17.)*gauss(z,-30.,21.)*front
                v[:,1] += .55*t
                stubble[:] = unit(.86*stubble+.139*ramus+.32*eye_shadow(ax,z)-.073*hollow)
                flush[:] = unit(flush+.065*cupid+.058*lipline+.054*arch)
                if c.index in (2,13):
                    color = tuple(k*v for k,v in zip(color,(.726,.912,1.115)))
                    lips = (.088,.018,.031)
                    stubble[:] = unit(stubble+.127*mask+.063*ramus)
                    v[:,1] -= .57*lip+1.02*arch
                elif c.index==11:
                    v[:,1] -= .12*point-2.45*hollow-2.92*arch
                    v[:,0] *= 1.-.021*ramus
                    lips = (.278,.077,.074)
            if c.index==1:
                # Raven's painted band crosses a shorter bridge. Give the
                # cheek a shelf above the white points and a full jaw below.
                v[:,0] *= 1.+.018*ramus+.037*point+.056*arch-.096*lipline
                v[:,1] += 1.53*gauss(ax,23.,13.)*gauss(z,-56.,16.)*front
                v[:,1] -= 2.53*gauss(ax,9.,17.)*gauss(z,-33.,12.)*front
                v[:,1] -= 2.32*gauss(ax,37.,15.)*gauss(z,-22.,13.)*front
                v[:,2] += (z+72.)*.21*lip
                v[:,1] += 2.6*point-3.88*hollow
                v[:,2] += 2.87*point+2.26*ramus-1.61*corners
                stubble[:] = unit(stubble+.074*mask+.18*eye_shadow(ax,z)+.08*ramus-.182*hollow)
                color = (.441,.183,.072)
            if c.index==12:
                # Define the high cheek and squared jaw below Tlaloc’s
                # helmet. Keep his eyes readable beneath the dark band.
                color = (.409,.134,.046)
                v[:,1] += 1.19*hollow-1.49*arch
                v[:,0] *= 1.-.081*gauss(ax,8.,13.)*gauss(z,-31.,23.)*front
                v[:,1] -= 2.14*gauss(ax,3.,9.)*gauss(z,-11.,16.)*front
                v[:,1] -= 1.15*gauss(ax,4.,27.)*gauss(z,-92.,8.)*front
                v[:,0] *= 1.-.046*ramus-.031*point+.021*arch-.032*hollow
                bridge = gauss(ax,5.,11.)*gauss(z,-25.,24.)*front
                highpoint = gauss(ax,34.,16.)*gauss(z,-21.,14.)*front
                v[:,1] -= 4.57*bridge+1.04*highpoint
                v[:,1] -= 1.2*gauss(z,6.,9.)*gauss(ax,34.,21.)*front
                v[:,0] *= 1.-.086*bridge
                v[:,2] -= 4.98*bridge
                v[:,0] *= 1.+.076*lipline
                furrow = gauss(ax,5.,3.)*gauss(z,11.,10.)*front
                v[:,1] += 2.36*furrow
                stubble[:] = unit(stubble+.34*furrow)
                v[:,2] += (z+72.)*.161*lip
                stubble[:] = unit(stubble+.084*hollow+.167*mask+.132*gauss(z,-40.,8.)*gauss(ax,9.,14.)*front)
                v[:,2] += 1.7*point-1.15*corners
                v[:,1] -= 5.88*gauss(ax,7.,13.)*gauss(z,-28.,19.)*front
                v[:,1] -= 3.16*gauss(ax,38.,19.)*gauss(z,-18.,13.)*front
                v[:,1] += 2.15*gauss(ax,4.,16.)*gauss(z,-80.,4.)*front
                v[:,2] -= 4.02*gauss(ax,5.,10.)*gauss(z,-28.,13.)*front
                stubble[:] = unit(stubble+.083*mask+.154*eye_shadow(ax,z)+.04*ramus+.096*hollow)
            if c.index==10:
                v[:,0] *= 1.-.062*ramus-.012*point
                v[:,1] += 3.84*point-3.7*arch-1.53*lip
                v[:,2] += 3.76*point+.59*corners
                color = tuple(k*v for k,v in zip(color,(.891,.96,.972)))
            if c.index in (4,5,8):
                # Pepper the cheeks with stubble in front of the curled locks.
                hairline = unit((ax-31.)/30.)*unit((-z-38.+.46*(ax-36.))/25.)*front
                stubble[:] = unit(stubble+.71*hairline+.146*mask+.52*eye_shadow(ax,z))
                if c.index in (5,8):
                    v[:,1] -= 6.*gauss(ax,2.,10.)*gauss(z,-21.,21.)*front
                    v[:,2] -= 3.5*gauss(ax,9.,18.)*gauss(z,-27.,14.)*front
                    stubble[:] = unit(stubble+.089*gauss(z,-24.,14.)*front)
                # Follow the cheek bone down to the laugh lines.
                malar = gauss(z,-19.,23.)*gauss(ax,42.,21.)*front
                trough = gauss(z,-10.,4.)*gauss(ax,31.,16.)*front
                v[:,1] -= 4.65*malar-2.29*trough
                stubble[:] = unit(stubble+.128*trough+.105*jawline)
                flush[:] = unit(flush+.094*malar)
                if c.index==5:
                    color = tuple(k*v for k,v in zip(color,(.737,.632,.64)))
            if c.index==3:
                v[:,2] -= gauss(z,-12.,21.)*gauss(ax,34.,14.)*front*2.37
                v[:,1] += 1.86*arch
                stubble[:] = unit(stubble+.157*mask-.063*ramus)
                color = tuple(k*v for k,v in zip(color,(1.04,1.064,.991)))
        # End the lower boundary of the head inside a flexible neck.
        # No flattened clavicles turning rigidly inside the collar.
        taper = unit((-z-116)/37.)
        v[:,0] *= 1.-.91*taper
        v[:,1] += (64.-v[:,1])*.915*taper
        v[:,2] += np.maximum(0.,-v[:,2]-130.)*.981
        if book and c.index==0:
            lips = (.233,.113,.063)
        finish = flesh(c.index in (0,3),skin=color,lips=lips)
        if close and c.index != 0:
            from craft import bsdf, mix, rgb_ramp, shader_node, variation
            # Separate the small reflections on the vermilion from
            # fine pores under broad reflected light on the cheeks.
            vermilion = shader_node(finish,'Attribute',attribute_name='flush').outputs['Fac']
            moisture = rgb_ramp(finish, vermilion, [(.28,(0.,)*3),(.79,(1.,)*3)])
            grain = variation(finish,184.,5,distortion=.419)
            satin = rgb_ramp(finish, grain, [(.24,(.408,)*3),(.853,(.632,)*3)])
            lacquer = rgb_ramp(finish,grain,[(.218,(.231,)*3),(.779,(.351,)*3)])
            bsdf(finish, 'Roughness', mix(finish,satin,lacquer,moisture))
            bsdf(finish, 'Specular IOR Level', .298 if soft else .264)
        return finish
    return shape


def tint_irises(eyes,index):
    """Tint the radial fibres in the eye mesh. Keep the pupil and limbus."""
    pigments = {0:(.323,.58,.091), 1:(1.12,.53,.38),
                10:(1.89,.87,.57), 11:(1.75,1.47,2.36)}
    pigments.update({2:(.984,.433,.31), 3:(.52,.24,.113), 4:(.846,.42,.32),
                     5:(1.243,1.57,1.18), 9:(.634,1.91,12.2), 11:(.78,.951,4.12),
                     12:(.983,.375,.146), 13:(1.41,.557,.584)})
    dye = pigments.get(index,(1.673,.73,.654))
    for eye in eyes:
        cornea = next(ob for ob in eye.children if ob.name.startswith('Radial filaments'))
        fibers = cornea.data.color_attributes['pigment'].data
        color = np.empty((len(fibers),4),np.float32)
        fibers.foreach_get('color',color.ravel())
        color[:,:3] *= np.array(dye)
        fibers.foreach_set('color',color.ravel())


def lash_keys(lines, muscles):
    """Carry lashes with the lid, including on oblique views of a blink.

    Bind each strand to the moving lid margin using the displacement of
    nearby vertices. Tips get the same movement as their individual root.
    """
    from scipy.spatial import cKDTree
    def surface_points(key):
        v = np.empty((len(key.data),3),np.float32)
        key.data.foreach_get('co',v.ravel())
        return v
    neutral = surface_points(muscles['blink'].relative_key)
    upper = np.where((neutral[:,2] > -.00034+.078*(np.abs(neutral[:,0])-.032)) &
                     (neutral[:,1] < .008))[0]
    bvh = cKDTree(neutral[upper])
    keys = []
    for ob, follow in lines:
        roots = []
        for path in ob.data.splines:
            for i,point in enumerate(path.points):
                roots.append(tuple(path.points[0 if follow else i].co[:3]))
        ob.shape_key_add(name='Rest',from_mix=False)
        d,idx = bvh.query(roots,4)
        weights = 1./(.000007+d*d)
        weights /= weights.sum(axis=1,keepdims=True)
        for name in ('blink','alarm','anger','raise'):
            shift = (surface_points(muscles[name])-neutral)[upper[idx]]
            move = np.sum(shift*weights[:,:,None],axis=1)
            block = ob.shape_key_add(name=name,from_mix=False)
            for v,offset in zip(block.data,move):
                v.co = Vector(v.co)+Vector(offset)
            keys.append((block,muscles[name]))
    return keys


def eyebrows(c, head, look, close=False):
    rng = Random(901+c.index)
    soft = c.index in (2,9,11,13)
    hue = tuple(max(.015,d*(.65 if c.index==0 else .48)) for d in rgb(c.pattern.hair))
    if close and soft:
        hue = tuple(t*(.39 if c.index==9 else .155) for t in hue)
    fiber = surface('Eyebrow',hue,.59)
    brow, lines = [], []
    for sign in (-1,1):
        arc = link('Brow',parent=head)
        paths = []
        count = {0:670,1:261,9:185,12:231}.get(c.index,101) if close else 101
        for i in range(count):
            t = i/count
            h = rng.uniform(-1.,1.)
            path = []
            for j in range(5):
                k = j*.25
                if close and c.index==0:
                    # Root the brows in two unequal arcs and comb outward.
                    # Break up the inside ends with stray silver guard hairs.
                    arc_top = sin(pi*.86*t)
                    x = 7.8+43.*t+2.51*h+2.3*sin(i*2.04)
                    x += k*(9.45+3.5*sin(i*.69))
                    x *= sign
                    z = 5.32+11.62*t+(5.97+1.6*sign)*arc_top
                    z += (1.-.56*t)*7.39*h+1.97*sin(i*1.759)
                    z += k*(5.87-15.36*t+3.27*cos(i*2.123))
                    z += 1.55*sin(pi*k)
                else:
                    x = sign*(11.+40*t+8*k)
                    z = 9.+(8.1 if soft else 5.)*sin(pi*t*.85)+h*(2.4 if soft else 3.84)*(1.-.51*t)
                    z += 4.*k*(1.-1.72*t)+(3. if soft else 0.)
                    if c.index==0:
                        # Heavy downward inside edges and one lifted arch.
                        z += -1.8+7.*t+4.84*(1.+.58*sign)*sin(t*pi*.96)+1.83*h
                        x += sign*(6.*k-4.)
                    if close:
                        z += 1.8+1.34*sin(4.3*t+.2)+1.03*h+.9*sin(i*2.7)*k
                        x += .85*sign*h
                        if soft and c.index!=9:
                            z -= .753*h+1.03*t+1.32*k*t-.66*sign*(1.-t)
                            z += .72*sin(6.72*t)
                        elif c.index==12:
                            z -= 4.14*(1.-t)+3.47*sin(t*pi)-.212*h-.58*k*sin(i*3.62)-4.18*t
                            x -= sign*(5.7*(1.-t)+1.46*k)
                        elif c.index==9:
                            z += .355*h+1.82*t-4.01*sin(pi*t)+.86*sin(i*2.89)*k+.811*sign*(1.-t)-2.77*(1.-t)
                            x += sign*(1.05*h-1.7*k)
                        elif c.index==1:
                            z -= .56*(1.-t)+.57*h+.311*sign
                            x += sign*(3.*k+1.64*h)
                            z += 1.46*sin(i*3.76)*k-3.72*sin(t*pi)+1.6-1.41*t-.75*h
                            h = .93*cos(i*1.74)
                            z += 1.07*h
                        z -= 2.71 if c.index==3 else 1.74
                path.append((x*.001,(look(x,z)-1.4-.65*k)*.001,z*.001,.7*(1.-k)+.06))
            paths.append(path)
        width = .00091 if soft else (.00153 if c.index==0 else .00184)
        strand = {1:.254,3:.632,9:.256,12:.261}.get(c.index,.534 if soft else .469)
        if close and c.index==0:
            grey = surface('Brow roots',(.026,.018,.012),.59)
            ash = surface('Ash',(.085,.075,.061),.557)
            for i, pigment in enumerate((grey,ash,fiber)):
                strands('Brow hair',paths[i::3],.000273,pigment,arc,sides=1)
        else:
            strands('Brow hair',paths,width*(strand if close else 1.),fiber,arc,sides=0)
        brow.append(arc)
        lid = []
        for j in range(31):
            t = j/30
            x = 17.9+29.*t
            z = -1.+4.*sin(t*pi)+PROFILES[c.index][5]*t
            if close and soft:
                z += .89*sin(pi*t)
            lid.append((x*.001*sign,min(-9.,look(x*sign,z)-1.)*.001,z*.001,.1+.91*sin(pi*t)))
        rim = cord('Waterline',lid,.00109 if c.index==9 else .00151 if soft or c.index==10 else .00049,c.dark,head,sides=1)
        lines.append((rim,False))
        if soft or c.index==10:
            lashes = [(x,y-.002,z+.0006,w) for x,y,z,w in lid]
            for j in range(1,4 if c.index==9 else 10):
                x = 47.+j
                z = -1.+PROFILES[c.index][5]+j*.438
                lashes.append((x*.001*sign,(look(x*sign,z)-.79)*.001,z*.001,1.-.1*j))
            ink = cord('Kohl',lashes,.00101 if c.index==9 else .0013,c.dark,head,sides=1)
            lines.append((ink,False))
            paths = []
            for j in range(6,31):
                x,y,z,w = lashes[j]
                l = .0032+.006*(j/30)**2
                paths.append([(x,y,z,.83),(x+.001*sign,y-.003,z,.59),
                              (x+.005*sign,y-l,z+.002,.18)])
            tufts = strands('Lashes',paths,.00051,fiber,head,sides=0)
            lines.append((tufts,True))
    return brow,lines


def grief(head,look,weight):
    """Broken creases and catchlights on the rim of each cheekbone."""
    fold = surface('Furrow',(.166,.06,.036),.587)
    rim = surface('Lid ridge',(.627,.338,.251),.502)
    for s in (-1.,1.):
        for j in range(3):
            for radius,depth,mat,dz in ((.00052,1.65,fold,0.),(.00043,1.84,rim,-1.24)):
                line = []
                for t in np.linspace(0.,1.,29):
                    x = s*(13.+49*t+3.1*j)
                    z = -4.-6.*sin(pi*t)-j*(2.54+2.*t)+6.*t**3+dz
                    line.append((x*.001,(look(x,z)-depth)*.001,z*.001,.124+.79*sin(pi*t)))
                cord('Cheek',line,radius*(weight),mat,head,sides=1)


class Throat:
    """A neck spanning the gap between the jaw and the collar even in the bow."""
    def __init__(self,body,c,take,skin):
        self.take, self.c = take,c
        self.neck = subdiv(grid('Throat',self.points(0),64,skin,body,closed=True),1)

    def points(self,n):
        p = self.take.poses[n]
        a = (np.arange(64)*tau/64.)[None,:]
        t = np.linspace(0.,1.,24)[:,None]
        w = self.c.build
        if self.c.index in (2,9,11,13):
            w *= .92
        elif self.c.index == 7:
            w *= 1.357
        angle = t*np.pi
        slender = self.take.role == 'vision' and self.c.index in (2,9,11,13)
        if slender:
            w *= .925
        width = (.066+.022*(1.-t)**4)*w
        s = np.where(np.sin(a)<0.,1.,0.)
        # Sternocleidomastoid follows from below the ear to the clavicle.
        neck = .0054*np.exp(-((np.abs(np.cos(a))-.36-.527*t)/.15)**2)*s*np.sin(angle)
        x = (width+neck)*np.cos(a)
        y = (.071+.013*(1.-t)**3+neck)*np.sin(a)
        if slender:
            y *= .938
        start = np.array((0.,.011,1.499))
        if self.c.index in STANDING:
            start = np.array((0.,.018,1.445))
            x *= .76+.34*t*(2.-t)
            y *= .7+.38*t*(2.-t)
        top = np.asarray(p.eyes()+p.neck.to_matrix()@Vector((0.,.071,-.067)))
        if self.c.index==9 and self.take.role=='vision':
            # Keep the front of the throat behind the cheek through
            # the three-quarter turn. The collar still fits at the base.
            x *= 1.-.151*t**2
            y *= 1.-.264*t**1.5
            top[1] += .015
        if self.c.index==7:
            top[2]+=.065
        center = start+(top-start)*t[...,None]
        offset = np.stack((x,y,np.zeros_like(x)),axis=2)
        offset += (offset@np.asarray(p.neck.to_matrix()).T-offset)*t[...,None]**2
        return (center+offset).reshape((-1,3))

    def pose(self,n):
        fit(self.neck,self.points(n))


class Lead:
    def __init__(self,body,take,c,library):
        head = self.head = link(c.pattern.name+' gaze',parent=body)
        self.take, self.costume = take,c
        self.closeup = take.role == 'vision'
        self.drape = None
        self.creature = None
        self.hair = None
        if c.index == 7:
            from drake import Crest
            self.creature = Crest(head,c,take,Throat)
            self.throat = self.creature.throat
            return
        if c.index == 6:
            from ossuary import Lich
            self.creature = Lich(head,library,c,self.closeup)
            self.drape = Fall(head,take,c)
            return
        self.elder = c.index in (0,3)
        self.muscles,self.skin,look = sculpt(library,head,self.elder,False,portrait=likeness(c,self.closeup,take.role=='study'))
        if c.index==1:
            from raven import paint_face
            paint_face(next(o for o in head.children if o.data and o.active_material==self.skin),self.skin)
        self.gaze = irises(head,self.elder,self.closeup,False)
        if self.closeup:
            tint_irises(self.gaze,c.index)
            from craft import bsdf
            for eye in self.gaze:
                for child in eye.children:
                    if child.name.startswith('Reflection'):
                        child.scale = (1.15,1.07,1.16)
                        child.location = (-.00137,-.01333,.00102)
                    if child.name.startswith('Sclera'):
                        tint = (.28,.264,.251,1.) if c.index==9 else (.242,.21,.183,1.)
                        bsdf(child.active_material, 'Base Color', tint)
                        bsdf(child.active_material, 'Roughness', .184)
            if c.index in (2,9,11,13):
                # The softer, flatter eye sockets sit behind the plane of
                # the original cornea. Recess it beneath the closed lid.
                for eye in self.gaze:
                    eye.location.y += .00151 if c.index==9 else .00269
                    eye.location.z += .00042
        self.brows,lines = eyebrows(c,head,look,self.closeup)
        self.lids = lash_keys(lines,self.muscles) if self.closeup else []
        if c.index==0 and take.role=='study':
            # The grazing source catches the upper edge of the cheek.
            bronze = surface('Smile',(.139,.048,.027),.74)
            blush = surface('Temple',(.807,.461,.265),.531)
            for s in (-1,1):
                for j in range(2):
                    path=[]
                    for f in np.linspace(0.,1.,25):
                        x=s*(13.+13.*f+j*2.)
                        z=-31.-31.*f+1.7*j
                        path.append((x*.001,(look(x,z)-.42)*.001,z*.001,.055+.82*sin(pi*f)**.632))
                    cord('Smile crease',path,.00082,bronze if j==0 else blush,head,sides=1)
        if self.elder:
            age_lines(head,True,look,self.brows[0])
            if c.index==0 and self.closeup:
                # The cheek creases are in his face mesh in the close-up.
                # Seat the forehead lines just below the skin highlights.
                for mark in head.children:
                    if mark.name.startswith('Forehead'):
                        mark.location.y += .000125
            else:
                grief(head,look,.523 if self.closeup else 1.)
        # Mouth depth is inside the jaw, never pasted on the front lip.
        if self.closeup:
            ellipsoid('Oral cavity',(0,-.003,-.067),(.014,.005,.008),c.dark,head)
            if c.index==9:
                from freya import smile
                smile(head)
        else:
            ellipsoid('Oral cavity',(0,-.01,-.069),(.018,.006,.009),c.dark,head)
        self.throat = None if c.index==12 else Throat(body,c,take,c.skin if c.index in STANDING else self.skin)
        head.scale = ((1.216 if take.ritual else 1.168) if c.index==0 else 1.162 if take.ritual else 1.075,)*3
        if self.closeup and c.index==9:
            head.scale = (1.098,)*3
        self.hair = Tresses(head,take,c,look,self.muscles)
        if c.index!=0:
            self.drape = Regalia(head,take,c,look if self.closeup else None)

    def pose(self,n):
        p = self.take.poses[n]
        self.head.rotation_euler = p.neck
        self.head.location = p.eyes()
        if self.drape:
            self.drape.pose(n)
        if self.creature:
            self.creature.pose(p)
            if self.costume.index==7:
                self.head.location.z += .065
                self.throat.pose(n)
            return
        if self.throat:
            self.throat.pose(n)
        self.muscles['open'].value = p.breath
        self.muscles['seal'].value = max(0.,1.-p.breath*9.)
        self.muscles['anger'].value = p.frown
        self.muscles['blink'].value = min(1.,p.blink+(.043 if self.elder else 0.))
        self.muscles['alarm'].value = min(.88,(.019 if self.elder else .109)+1.14*p.breath)
        self.muscles['raise'].value = .64*p.breath
        if self.costume.index==12:
            self.muscles['alarm'].value += .138*(1.-p.blink)
        if self.costume.index==0 and self.closeup:
            self.muscles['alarm'].value += .091*(1.-p.blink)
        if self.costume.index==1:
            self.muscles['alarm'].value += .12*(1.-p.blink)
            self.muscles['wide'].value = .096
        if self.closeup:
            # The resting upper lid meets the iris at a different height
            # for each gaze. The offsets vanish as the lids meet.
            rest = {1:.056,9:.076,12:.021}.get(self.costume.index,0.)
            self.muscles['blink'].value += rest*(1.-p.blink)
        if self.closeup and self.costume.index==9:
            self.muscles['open'].value += .047
            self.muscles['seal'].value *= .6
            self.muscles['wide'].value = .283
        elif self.closeup and self.costume.index in (2,11,13):
            self.muscles['alarm'].value += .161*(1.-p.blink)
            self.muscles['wide'].value = .123
        if self.costume.index == 0:
            dx = .158 if self.take.role=='study' else .17 if self.take.ritual else .183
        else:
            dx = .109
        if self.closeup:
            # Settle on the lens before the slight turn of the head.
            dx = -.064-.16*(1.-ramp(n,1,17))+.019*sin(n*tau/BREATH)
            if self.costume.index==0:
                dx += .12
            elif self.costume.index in (1,12):
                dx += .059
            elif self.costume.index==9:
                dx += .463
        glint = .016 if self.take.role=='study' and self.costume.index==0 else 0.
        for eye,brow in zip(self.gaze,self.brows):
            eye.rotation_euler.x = p.glance-glint
            eye.rotation_euler.z = dx
            brow.location.z = -.0043*p.frown+.002*p.breath
        for lash, lid in self.lids:
            lash.value = lid.value
        self.hair.pose(n,self.muscles)
