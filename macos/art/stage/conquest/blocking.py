"""Independent 30 fps performances on one skeleton, distances in metres.

World space here includes the wizard's bow and recoil but excludes the
fixed azimuth of the camera. The camera looks along +Y. The local -Y
axis of the chest points forward and +Z is up, including during a bow.
"""
from dataclasses import dataclass
from math import cos, pi, sin

from mathutils import Euler, Vector
import numpy as np

from drape import unit
from edit import bell, envelope, ramp


FPS = 30
# One exposure per pair of game ticks, starting on the first visible pose.
# Turn at the start, then loop one complete breath. The head's initial
# turn ends fourteen frames before the seam. Use the extra poses for
# settling the different inertial responses of hair, silk and pendants.
SETTLE = 14
LOOK = 42
BREATH = 84
LENGTH = {'study': 206, 'defend': 172, 'cast': 198, 'vision': LOOK+BREATH,
          'vortex': 270, 'summon': 201, 'surrender': 131}
FIRST_TICK = {'study': 14, 'defend': 0, 'cast': 53, 'vision': 0, 'vortex': 0, 'summon': 0, 'surrender': 186}
HIP = Vector((0., .024, 1.055))
# The pivot sits between the ears, behind the eyes.
NECK = Vector((0., -.031, 1.703))
PIVOT = Vector((0., -.079, .008))
# Reach and tempo are related to build but also to the individual poses
# in the painted references. Merlin's turn has a separately fitted arc.
GESTURE = (0.,1.08,.94,.93,1.04,1.19,.859,1.02,1.17,.86,1.,.893,1.,.922)
BUILD = (1., 1.16, .886, .974, 1.02, 1.09, .903, .984, 1.044, .911, 1.027, .885, 1.123, .885)


@dataclass
class Position:
    hip: Vector
    spine: Euler
    neck: Euler
    # Inhalation, forehead tension, squint and focus.
    breath: float
    frown: float
    blink: float
    glance: float
    gust: float
    chin: float = 0.

    def chest(self):
        return self.hip-self.spine.to_matrix()@HIP

    def eyes(self):
        return NECK+self.neck.to_matrix()@PIVOT+Vector((0.,0.,-self.chin))

    def matrices(self):
        return (np.asarray(self.neck.to_matrix()), np.asarray(self.eyes()),
                np.asarray(self.spine.to_matrix()), np.asarray(self.chest()))


def elbow(anchor, hand, pole):
    """Solve the same ulna and humerus lengths across the performances."""
    d = np.linalg.norm(hand-anchor)
    upper, lower = .342, .306
    if not abs(upper-lower) < d < upper+lower:
        raise ValueError(f'Wrist out of reach {hand} from {anchor} ({d})')
    along = (d*d+upper*upper-lower*lower)/(2*d)
    axis = (hand-anchor)/d
    bend = unit(pole-axis*np.dot(pole, axis))
    return anchor+along*axis+np.sqrt(upper**2-along**2)*bend


def revelation(t):
    # The book draws the gaze. The hand and shoulders follow a few beats later.
    # 315 and 399 are the climb and the peak on the uninterrupted score.
    tick = FIRST_TICK['study']+t*60
    read = ramp(tick, 18, 119)
    lift = envelope(tick, (0., 0.), (44., .085), (128., .51), (190., .62),
                    (250., .706), (300., .615), (331., .66), (395., 1.), (432., .95))
    surge = ramp(tick, 311, 398)
    return read, lift, surge


def study(t):
    read, lift, surge = revelation(t)
    lean = .085-.143*lift-.075*surge
    body = Euler((lean, -.026+.017*lift, -.043+.071*lift))
    hip = Vector((.012-.016*lift, .031-.036*lift, 1.029+.03*lift))
    neck = Euler((.258-.335*read-.137*lift-.081*surge,
                  -.042+.057*read-.042*surge, .273+.142*read-.259*lift))
    blink = .92*bell(t, .59, .061)+.73*bell(t, 4.77, .064)
    return Position(hip, body, neck, .013+.031*read+.041*surge,
                    .41-.284*read+.413*surge, blink, .069-.176*ramp(t,.39,1.22),
                    .6+1.41*lift+3.52*surge+.31*sin(5.44*t))


def merlin_study(t):
    """Turn into the light, counterturn with the head and lift the chin."""
    p = study(t)
    p.neck.x += .198*ramp(t,.51,4.62)+.051*ramp(t,5.08,6.34)
    p.neck.z -= .17*ramp(t,.52,3.76)
    p.spine.z += .083*ramp(t,.33,3.52)
    p.hip.x += .026*ramp(t,.45,3.88)
    p.hip.y += .011*ramp(t,.45,3.88)
    p.hip.z += .031*ramp(t,.5,3.6)
    return p


def offering(side, t):
    read, lift, surge = revelation(t)
    if side > 0:
        # The fingers uncurl as the palm lifts toward the top of the column.
        hand = (.357+.129*lift, -.409+.132*lift, 1.321+.306*lift+.042*surge)
        turn = (1.733+.433*lift+.147*surge, .395+.184*lift, -2.719+1.054*lift)
        pole = (.22, .36, -.94)
        curl = .803-.331*read-.146*surge
    else:
        spread = ramp(t, .42, 3.32)
        hand = (-.49-.183*spread-.014*surge, -.379+.216*spread,
                1.192+.065*lift+.008*spread)
        turn = (1.55+.212*lift, -.578+.246*spread, 2.12-.69*spread-.094*lift)
        pole = (-.27, .14, -1.)
        curl = .763-.295*spread-.041*surge
    return hand, turn, pole, curl


def response(t):
    tick = t*60
    watch = ramp(tick, 38., 96.)
    impact = ramp(tick, 185., 210.)
    guard = (.53*watch+.47*ramp(tick, 91., 171.))*(1.-impact)
    recoil = impact*(1.-.134*ramp(tick, 212., 265.))
    return watch, guard, recoil


def defend(t):
    watch, guard, recoil = response(t)
    start = bell(t, 3.42, .255)
    shudder = recoil*bell(t, 3.68, .665)*sin(15*t)
    bend = .056+.366*guard-.193*recoil-.056*start
    bow = .034+.145*guard+.114*recoil
    yaw = -.286+.224*watch-.171*guard+.05*recoil
    body = Euler((bend, -.089*guard+.035*recoil+.022*shudder, yaw))
    hip = Vector((-.081*guard, .018+.172*guard+.127*recoil, HIP.z-bow+.06*start))
    head = Euler((.013+.194*guard-.15*recoil+.033*shudder, -.052-.126*guard,
                  .217-.165*guard-.066*recoil+.096*shudder))
    return Position(hip, body, head, .038+.14*watch+.52*recoil+.24*start,
                    .11+.71*guard+.5*recoil, .88*ramp(guard, .59, .88)+.5*start,
                    -.046-.18*guard, .49+guard+.62*recoil+10.5*start+4.7*bell(t, 5.13, .4))


def shield(side, t):
    """Shield the eyes with the near forearm and hold out the far palm."""
    _, guard, recoil = response(t)
    if side > 0:
        wait = (.298, -.309, 1.243)
        block = (.253, -.535, 1.642)
        shocked = (.476, -.458, 1.422)
        turn = (-2.16-1.121*guard-.16*recoil, -.21+.49*guard, -.21+.28*guard)
        pole = (.43, .1, -1.)
    else:
        wait = (-.134, -.299, 1.292)
        block = (-.151, -.341, 1.722)
        shocked = (-.523, -.273, 1.607)
        turn = (-2.05-1.149*guard-.369*recoil, -.39+.87*guard+.91*recoil,
                1.08-1.14*guard-1.08*recoil)
        pole = (-.78, .17, -1.)
    f = guard+recoil
    wrist = np.array(wait)*(1.-f)+np.array(block)*guard+np.array(shocked)*recoil
    wrist[1] -= .078*sin(pi*f)
    wrist[2] += .021*sin(t*4.5)*sin(pi*f)+.026*sin(12*t)*recoil*bell(t,3.74,.6)
    return wrist, turn, pole, .72-.61*guard-.65*recoil


# When the city falls to guards there is no attacker to cast the beam.
# Continue from the actual last shield pose, including the velocity of its
# loose cloth. The head turns towards the spears before the arms give way.
def retreat(t):
    a = t-185./60.
    look = bell(a, .87, .44)*ramp(a, 0., .53)
    fall = ramp(a, .77, 2.94)
    settle = bell(a, 2.89, .28)
    breathe = sin(3.02*a-.35)*ramp(a, 0., .69)
    return a, look, fall, settle, breathe


def surrender(t):
    a, look, fall, settle, breathe = retreat(t)
    p = defend(min(t, 185./60.))
    if a<=0.:
        return p
    p.hip += Vector((-.016*fall, .014*fall, -.049*fall-.012*settle+.006*breathe))
    p.spine.x += -.057*look+.059*fall+.023*settle-.013*breathe
    p.spine.y += .053*fall-.024*look
    p.spine.z += -.075*look-.033*fall
    p.neck.x += -.19*look+.10*fall+.05*settle-.017*breathe
    p.neck.y += -.056*fall
    p.neck.z -= .158*look-.109*fall
    p.frown += .062*look-.39*fall
    p.blink += -.766*look-.18*fall+.23*bell(a,2.56,.14)
    p.breath += .071*look+.047*breathe-.064*fall
    p.glance += .153*look-.047*fall
    p.gust += .27*look-.45*fall+.19*breathe
    return p


def tlaloc_guard(t, out):
    # Plant the feet and turn the near shoulder under the blow, then bend
    # at the waist as the guards advance.
    p = surrender(t) if out else defend(t)
    _, w, recoil = response(min(t,185./60.) if out else t)
    # Straighten the knees on impact. The long blue plumes otherwise
    # conceal the rebound as the head snaps back.
    p.hip += Vector((.034*w,-.123*w,.069*w+.033*recoil))
    p.spine.x -= .092*w
    p.spine.z += .158*w
    p.neck.x += .111*w
    p.neck.z -= .142*w
    return p


def freya_guard(t, out):
    # Shift the weight to the rear foot, letting the near arm and feathers
    # come across the face. Keep the same shield cue and handover frame.
    p = surrender(t) if out else defend(t)
    guard = response(min(t,185./60.) if out else t)[1]
    p.hip += Vector((.055*guard,-.114*guard,.058*guard))
    p.spine.x -= .061*guard
    p.neck.x += .072*guard
    return p


def lower_guard(side,t):
    wrist, turn, pole, curl = shield(side,min(t,185./60.))
    a, look, fall, settle, breathe = retreat(t)
    if a<=0.:
        return wrist,turn,pole,curl
    # As the elbows fall, release the backward bend of the wrists. Let
    # the fingers point forward and curl down at the end of the bow.
    tilt = np.array(turn)
    if side>0:
        # The forward palm stays open as the other hand falls first.
        s = ramp(a,1.14,3.53)
        wrist += np.array([.09*look+.13*s,-.019*look+.096*s,
                           -.033*look-.389*s-.017*settle+.006*breathe])
        tilt += s*np.array([1.021,-.15,.11])
        curl += .46*s
    else:
        s = ramp(a,.23,2.47)
        wrist += np.array([-.105*s-.035*look,-.091*look-.054*sin(pi*s)-.018*s,
                           -.378*s-.018*settle+.007*breathe])
        tilt += s*np.array([.86,-.156,.015])
        curl += .44*s
    return wrist,tuple(tilt),pole,curl


def release(t):
    # Let the hand drop after the last arc. The palm is registered
    # throughout the discharge from ticks 132 to 297.
    return ramp(t, 4.07, 5.97)


def cast(t):
    step = 1.-ramp(t,.76,1.36)
    turn = ramp(t,.4,1.33)
    free = release(t)
    bob = step*cos(13.*t)
    hip = Vector((0., 0., 1.01+.017*bob))
    body = Euler((.06+.029*step*cos(6.5*t)-.035*free, -.03*step*sin(6.5*t),
                  -.225+.225*turn+.064*step*cos(6.5*t)-.117*free))
    head = Euler((.151-.043*turn+.08*free, .019*sin(3.*t), .42-.341*turn+.093*free))
    return Position(hip+body.to_matrix()@Vector((0., .025, 0.)), body, head,
                    .06+.13*turn, .78, 0., .02,
                    .88+1.92*turn+6.83*bell(t,2.34,.36)-1.51*free)


# The wizard’s right hand reaches screen left. Offsets from the
# common throw are in metres and radians before reflection into that arm.
# Each row gives reach, wrist tilt, finger curl, free arm drop and gaze.
STRIKE = {
    0: ((.307,.19,.082),(-.11,.253,.124),.085,0.,.133),
    1: ((.332,.199,.128),(-.384,.29,.174),-.389,.042,.204),
    2: ((.276,.213,.116),(-.168,.297,.327),-.168,.152,.304),
    3: ((.319,.217,.098),(-.212,.251,.301),-.255,.022,.101),
    4: ((.293,.211,.131),(-.206,.338,.293),-.312,.0,.346),
    5: ((.312,.225,.117),(-.264,.271,.232),-.311,.0,.245),
    6: ((.276,.174,.086),(-.283,.204,.181),-.051,.076,.259),
    7: ((.318,.252,.048),(-.357,.318,.314),.039,.122,.153),
    8: ((.34,.225,.119),(-.217,.256,.262),-.36,.092,.164),
    10: ((.273,.218,.137),(-.187,.372,.293),-.292,.048,.267),
    11: ((.267,.228,.132),(-.299,.234,.319),-.38,.056,.212),
    13: ((.24,.223,.142),(-.219,.261,.361),-.247,.073,.291),
    9: ((.259,.21,.101),(-.078,.317,.369),0.,0.,.088),
    12: ((.353,.221,.127),(-.22,.174,.372),0.,.165,.315),
}


def challenge(index,t):
    p = cast(t)
    turn = ramp(t,.4,1.33)
    p.spine.z = -p.spine.z
    p.neck.z = -.147+(.147-STRIKE[index][-1])*turn+.121*release(t)
    p.neck.x -= .175 if index==1 else .111 if index==9 else .086
    return p


def cast_extension(t):
    return ramp(t,.14,1.14)*(1.-release(t))


def strike(index,side,t):
    wrist,turn,pole,curl = throw(-side,t)
    reach,tilt,close,drop,_ = STRIKE[index]
    q = cast_extension(t)
    if side<0:
        wrist = np.asarray(wrist)+q*np.asarray(reach)
        turn = np.asarray(turn)+q*np.asarray(tilt)
        # Freya and Tlaloc transition to their own hand shapes.
        curl = (1.-q)*curl if index in (3,5,9,12) else curl+close*q
        if index in (1,12):
            pole = (.225,.357,-.841)
    elif index in (1,3):
        # The trailing arm follows the body's weight shift. Leave a
        # little play at the elbow, with the fingers below the wrist.
        sway = sin(5.2*t-.3)*(1.-ramp(t,.7,1.74))
        wrist = (-.275-.017*q if index == 3 else -.297-.021*q,
                 -.076-.026*sway+.02*q, .846+.008*sway-.008*q)
        turn = (-.284-.05*sway, .117, -.784)
        pole = (-.341, .86, -.37)
        curl = .359+.13*q
    elif index in (4,5,13):
        # A raised fist for Jafar, a wide sweep for Oberic, and Kali
        # gathering her cape at the sternum.
        target,twist,bend,hold={
            4: ((-.612,.04,1.557),(-2.728,-.161,.615),(-.27,.08,-1.),.86),
            5: ((-.641,-.134,1.697),(-2.167,-.831,.447),(-.45,.17,-.72),.294),
            13: ((-.135,-.229,1.387),(-2.38,.611,-.93),(-.468,.387,-1.),.57),
        }[index]
        v=ramp(t,.34,1.434)*(1.-ramp(t,4.11,6.28))
        wrist=(1.-v)*np.asarray(wrist)+v*np.array(target)
        turn=(1.-v)*np.asarray(turn)+v*np.array(twist)
        pole=(1.-v)*np.asarray(pole)+v*np.array(bend)
        curl+=v*(hold-curl)
    elif index==9:
        # Freya opens the second wing behind her. Lead with the elbow
        # and let the wrist roll out as the flight feathers spread.
        u = ramp(t,.19,1.45)*(1.-ramp(t,3.93,6.21))
        wrist = (1.-u)*np.asarray(wrist)+u*np.array([-.609,-.103,1.614])
        roll = ramp(u,.41,1.)
        s = np.array([roll,ramp(u,.179,.709),roll])
        turn = (1.-s)*np.asarray(turn)+s*np.array([-.088,2.467,.028])
        pole = (1.-u)*np.asarray(pole)+u*np.array([-.051,-.165,-1.])
        curl -= u*.371
    else:
        wrist = np.asarray(wrist)+q*drop*np.array([-.31,.85,-.57])
    return ((-wrist[0],wrist[1],wrist[2]), (turn[0],-turn[1],-turn[2]),
            (-pole[0],pole[1],pole[2]), curl)


def throw(side, t):
    extend = ramp(t, .26, 1.27)
    aim = ramp(t, .14, 1.14)
    drive = ramp(t, 1.06, 1.31)
    walk = (1.-ramp(t, .68, 1.36))*sin(7.*t-.36)
    free = release(t)
    if side > 0:
        wrist = (.298-.087*extend+.145*free, -.328-.165*extend-.01*drive+.119*free,
                 1.187+.551*aim+.025*drive-.48*free)
        turn = (-1.416-.61*aim+.308*free, -.31+.15*aim, .11-.165*extend)
        pole = (.42, .1, -1.)
        curl = .99-.35*extend-.19*drive+.36*free
    else:
        wrist = (-.316, -.251-.061*walk, 1.027+.027*walk)
        turn = (-.96-.19*walk, .32, -.17)
        pole = (-.89, .55, -.28)
        curl = .92
    return wrist, turn, pole, curl


# A close-up has a short entrance followed by a full breathing cycle.
# Sample the same curve for hair, cloth, feathers and the facial rig.


def vision(t, index=0):
    u = 2.*pi*(t*FPS-LOOK)/BREATH
    engage = ramp(t,.025,(LOOK-SETTLE)/FPS)
    air = .5-.5*cos(u)
    # Look up from below the frame. Eyes anticipate the head. A slight
    # counter-turn of the shoulders keeps the sternum in the same place.
    body = Euler((.009-.011*air+.042*(1.-engage),-.013,.024-.016*air))
    hip = Vector((0.,.024,1.055+.0034*air))
    neck = Euler((.164-.214*engage-.017*air+.012*sin(u),
                  -.034+.018*sin(u-.24),.195-.357*engage+.029*sin(u-.416)))
    blink = .937*bell(t,.327,.059)+.944*bell(t,(LOOK+BREATH*.582)/FPS,.061)
    glance = -.13+.156*ramp(t,.032,.531)-.016*air
    frown = .326-.146*engage+.051*sin(u)
    if index==0:
        neck.x += .092*engage
        neck.y += .032
        glance += .018
        frown += .282
    if index==1:
        neck.x += .101*engage
        neck.y += .022
        frown += .172
    if index==9:
        neck.x -= .033*engage
        neck.y += .075
        frown -= .098
    if index==12:
        neck.x += .103*engage
        neck.y += .028
        frown += .367
    if index in (6,7):
        neck.x += (.046 if index==6 else .153)*engage
        neck.y += .037
    if index not in (0,1,6,7,9,12):
        # The head pose and the painting use the same sign for pitch.
        # Preserve the entrance and let the gaze settle at the far edge.
        from portrait.sittings import FITS
        fit=FITS[index]
        neck.x+=(.054-fit.pitch*np.pi/180.)*engage
        neck.y+={2:.008,3:.037,4:.019,5:.021,8:.039,10:.055,11:.046,13:.046}[index]
        frown+=.26 if index in (3,4,8) else .092 if index in (2,5) else -.08
    return Position(hip,body,neck,.008+.021*air,frown,
                    blink,glance,1.31+.436*sin(u+.842)+.31*sin(2*u-.233),.032 if index==9 else 0.)


def at_rest(side,t):
    lift = .008*cos(2.*pi*(t*FPS-LOOK)/BREATH)
    return ((side*.31,-.264,.963+lift),(-.97,.31*side,.139*side),
            (side*.81,.57,-.39),.64)


def ascent(side, t):
    # Nine seconds per rival. Keep the hips steady against the weight of
    # the sleeves and lead with the near hand as the disc forms.
    t = (t - SETTLE/FPS) % 9.
    arc = 2*pi*t/9
    lead = .074*side
    height = ramp(t, .16+lead, 1.41+lead)*(1.-ramp(t,7.59-lead,8.919-lead))
    pulse = height*(.46-.5*cos(3.*arc)+.04*cos(7.*arc))
    return arc, height, pulse


def vortex(t):
    arc, height, pulse = ascent(0, t)
    hip = Vector((.004-.013*height+.018*pulse, .023-.026*height, 1.034+.022*height+.006*pulse))
    spine = Euler((.023-.099*height-.043*pulse, -.013+.018*pulse,
                   -.032+.132*height+.043*height*sin(arc)))
    neck = Euler((.029-.268*height+.029*pulse, -.051*height+.038*pulse,
                  .386-.19*height+.12*height*sin(arc-.12)))
    when = (t - SETTLE/FPS) % 9.
    blink = .85*bell(when, .656, .065)+.92*bell(when, 4.493, .061)+.81*bell(when, 8.043, .07)
    return Position(hip, spine, neck, .029+.036*height+.013*pulse, .317+.272*height,
                    blink, -.063-.096*height, .8+3.14*height+.82*pulse+.58*sin(7.*arc))


def invoke(side, t):
    arc, height, pulse = ascent(side, t)
    wide = sin(pi*height)
    hand = (side*(.679-.233*height+.024*pulse+.045*wide),
            -.184-.027*height-.049*wide-.019*side*sin(2.*arc),
            1.384+.486*height+.061*side*(1.-height)+.032*pulse)
    turn = (1.679+.763*height+.034*pulse, side*(.429+.192*height), -side*(1.366+.284*height))
    return hand, turn, (side*.38, .46, -.81), .49-.228*height+.062*pulse


# The nearer palm sweeps through the wide arc. The other hand is
# already facing the opening gate when that sweep begins.
INVOCATION = {
    # Relative to the shoulder, left and right on the screen.
    0: (((.504,-.148,.014),(.363,-.124,.364)),
        ((.412,.078,.264),(.232,.061,.373))),
    1: (((.535,-.155,.024),(.367,-.129,.376)),
        ((.396,.067,.285),(.253,.055,.383))),
    2: (((.516,-.142,.013),(.339,-.137,.368)),
        ((.455,.067,.242),(.249,.058,.393))),
    3: (((.508,-.151,.019),(.382,-.141,.338)),
        ((.407,.074,.242),(.256,.081,.372))),
    4: (((.527,-.166,.055),(.376,-.109,.366)),
        ((.397,.041,.241),(.259,.024,.387))),
    5: (((.492,-.142,.003),(.33,-.104,.316)),
        ((.389,.089,.244),(.24,.037,.331))),
    6: (((.528,-.13,.031),(.354,-.144,.364)),
        ((.45,.064,.218),(.27,.053,.386))),
    7: (((.542,-.146,.026),(.398,-.136,.361)),
        ((.392,.067,.213),(.279,.033,.345))),
    8: (((.541,-.153,.073),(.382,-.124,.374)),
        ((.422,.07,.254),(.298,.059,.387))),
    10: (((.503,-.144,.006),(.331,-.145,.382)),
         ((.359,.064,.225),(.238,.059,.353))),
    11: (((.487,-.117,.016),(.338,-.124,.347)),
         ((.351,.081,.219),(.258,.039,.366))),
    13: (((.51,-.138,.011),(.34,-.142,.37)),
         ((.413,.069,.218),(.267,.049,.356))),
    9: (((.481,-.115,-.01),(.351,-.137,.341)),
        ((.364,.092,.216),(.241,.051,.358))),
    12: (((.53,-.151,-.014),(.387,-.138,.33)),
         ((.421,.051,.25),(.257,.065,.359))),
}


def follow_gate(index,t):
    p = vortex(t)
    height = ascent(0,t)[1]
    p.neck.z -= (.20 if index in (0,9) else .118)*(1.-.52*height)
    p.neck.x -= .113-.06*height if index==0 else .051
    if index==1:
        p.neck.x -= .12-.075*height
    if index==9:
        p.neck.z -= .204
    return p


def invoke_arc(index,side,t):
    arc,h,pulse = ascent(side,t)
    a,b = INVOCATION[index][int(side>0)]
    wide = sin(pi*h)
    r,y,z = (1.-h)*np.array(a)+h*np.array(b)
    hand = (side*(.188+r+.055*wide+.022*pulse),
            .025+y-.042*wide-.017*side*sin(2.*arc),
            1.459+z+.025*pulse)
    turn = (2.269+.473*h+.029*pulse,side*(.382+.256*h),-side*(1.383+.276*h))
    pole = (-.5,-.278+.223*h,-.102) if side<0 else (.385,.526,-.137)
    # Lift Raven's far elbow clear of the pelt and let Freya's near
    # wing fan out below the brass band as she opens her hand.
    if side>0 and index==1:
        pole = (.514+.121*h,.362-.258*h,-.111)
    if side<0 and index==9:
        pole = (-.43,-.165+.147*h,-.052)
    return hand,turn,pole,.328-.108*h+.051*pulse


def emergence(t):
    # The guest clears the plane of the circle over ticks 0 through 128.
    # Wind the arm up, draw the guest to eye level and release the spell.
    risen = 1.-(1.-min(1.,max(0.,t*60./128.)))**2
    power = ramp(t,.11,1.96)*(1.-ramp(t,3.79,6.44))
    tail = ramp(t,1.92,3.04)*(1.-ramp(t,5.12,6.46))
    return risen, power, tail


def call(t):
    risen, power, tail = emergence(t)
    dip = bell(t,.332,.272)
    turn = ramp(t,.23,1.63)
    hip = Vector((.004+.021*power,.027-.038*power,1.037+.022*power-.017*dip))
    spine = Euler((.042+.057*dip-.124*power,-.011-.018*power,-.023+.125*power-.049*tail))
    neck = Euler((.314-.337*risen-.116*power+.052*tail+.053*dip,
                  -.023-.067*power+.043*turn,.417+.083*dip-.16*turn+.103*tail))
    blink = bell(t,.177,.067)+.91*bell(t,2.741,.064)+.936*bell(t,5.621,.059)
    breath = .034+.014*sin(3.*t)+.014*power
    return Position(hip,spine,neck,breath,.313+.32*power-.065*tail,
                    blink,.096-.221*risen+.033*tail,
                    .83+2.16*power+.46*risen+.82*tail+.22*sin(5.7*t))


def beckon(side, t):
    risen, power, tail = emergence(t)
    arc = bell(t,.91,.48)
    if side > 0:
        # Palm over a low ember. Turn the wrist over to lift the guest.
        hand = (.386+.176*power+.021*tail,-.447+.137*power+.074*tail-.038*arc,
                1.161+.207*risen+.268*power-.041*tail)
        turn = (1.57+.71*power-.073*tail,.315+.134*power,-2.48+.95*power-.19*tail)
        return hand,turn,(.164,.423,-.881),.712-.427*power-.087*tail
    reach = ramp(t,.16,1.71)*(1.-ramp(t,4.03,6.49))
    hand = (-.487-.212*reach,-.346+.186*reach-.031*tail,
            1.164+.207*reach-.026*tail)
    turn = (1.386+.341*reach,-.417+.053*reach,2.03-.583*reach)
    return hand,turn,(-.36,.179,-.981),.806-.501*reach+.047*tail


def reveal(index,role,t):
    """Look up from the book or circle into the light of the spell."""
    if role=='summon':
        p = call(t)
    else:
        p = merlin_study(t) if index==0 else study(t)
    if index in (2,3,4,5,6,7,8,10,11,13):
        aim,tilt={2:(-.24,-.088),3:(-.116,-.051),4:(-.193,-.073),5:(-.17,-.031),
                  6:(-.369,.039),7:(-.213,.0),8:(-.151,-.042),10:(-.232,-.049),11:(-.241,-.074),13:(-.184,-.08)}[index]
        p.neck.z+=aim
        p.neck.x+=tilt
    if index==9:
        p.neck.z -= .262 if role=='summon' else .126
    p.neck.x -= .064 if index==0 else .041
    return p


class Take:
    def __init__(self, role, index):
        self.role = role
        self.index = index
        self.build = BUILD[index]
        self.ritual = role in ('study', 'vortex', 'summon')
        self.start = SETTLE if role=='vortex' else FIRST_TICK[role]//2 if role=='surrender' else 0
        self.count = self.start+LENGTH[role]
        self.place, self.reach = {'study': (study, offering), 'cast': (cast, throw),
                                  'defend': (defend, shield), 'vision': (lambda t: vision(t,index), at_rest),
                                  'vortex': (vortex, invoke), 'summon': (call, beckon),
                                  'surrender': (surrender, lower_guard)}[role]
        self.cast_side = -1 if role=='cast' and index in STRIKE else 1
        if self.cast_side<0:
            self.place = lambda t: challenge(index,t)
            self.reach = lambda side,t: strike(index,side,t)
        if role=='vortex' and index in INVOCATION:
            self.place = lambda t: follow_gate(index,t)
            self.reach = lambda side,t: invoke_arc(index,side,t)
        if role in ('study','summon') and index in INVOCATION:
            self.place = lambda t: reveal(index,role,t)
        if index==9 and role in ('defend','surrender'):
            self.place = lambda t: freya_guard(t,role=='surrender')
        if index==12 and role in ('defend','surrender'):
            self.place = lambda t: tlaloc_guard(t,role=='surrender')
        # Each shoulder line sits at a different distance below the
        # mandible. Carry the eye pivot and the guide solver together.
        drop = {1:.04,2:.039,3:.046,4:.049,5:.043,6:.024,7:.053,8:.054,10:.052,11:.05,12:.032,13:.053}.get(index)
        if role == 'vision' and index == 7:
            drop += .015
        if drop:
            place=self.place
            def position(t):
                pose=place(t)
                pose.chin+=drop
                return pose
            self.place=position
        self.poses = [self.place(i/FPS) for i in range(self.count)]

    def settle(self, motion):
        """Join the simulated free ends in 3D before skinning or shading.

        Driven joints are already periodic here. Ease only the residual
        movement of the secondary guides across the end of the exhale.
        """
        if self.role in ('vision', 'vortex'):
            seam = LOOK if self.role=='vision' else self.start
            for i in range(SETTLE):
                w = ramp(i,0,SETTLE-1)
                j = i-SETTLE
                motion[j] = (1.-w)*motion[j]+w*motion[seam+j]
        return motion

    def wrist(self, side, turn):
        # Roll about the forearm for an offering palm or an outward push.
        e = Euler(turn)
        if self.ritual:
            e.rotate_axis('Z', .462 if side<0 else -.032)
            if self.index==12 and side<0:
                # Roll the grip as the forearm rises, keeping the point out
                # from the arm bands and clear of the long feathers.
                roll = .168+.857*ramp(turn[0],2.27,2.74) if self.role=='vortex' else .779
                e.rotate_axis('Z',roll)
            if self.index==0:
                if self.role=='study':
                    e.rotate_axis('Z', -.029 if side<0 else -.124)
                else:
                    e.rotate_axis('Z', .285 if side<0 else -.086)
        if self.role=='cast' and side==self.cast_side:
            e.rotate_axis('Z', -.956*side)
            if self.index==12:
                e.rotate_axis('Z',-.03+.123*ramp(-turn[0],1.46,2.13))
        return e

    def arm(self, side, t):
        shoulder = np.array([side*.188*self.build, .025, 1.459])
        hand, turn, pole, curl = self.reach(side, max(0., t))
        wrist = np.asarray(hand, dtype=float)
        if self.role=='study' and self.index!=0:
            # Keep a relaxed crook at the elbow and let each hand open
            # from the last two knuckles, leading with the index finger.
            profile = GESTURE[self.index]
            reach = ramp(t, .51+(profile-1.)*.81,3.53-.53*(profile-1.))
            if side>0:
                wrist += reach*np.array([.064*profile,-.026,.018+.261*(1.-profile)])
                curl += .09*reach
                turn = (turn[0]-.094*reach,turn[1]+.073*reach,turn[2]-.116*reach)
            else:
                wrist += reach*np.array([-.062*profile,.018,.059+.316*(1.-profile)])
                curl += .068*reach
                turn = (turn[0]-.094*reach,turn[1]-.227*reach,turn[2]+.131*profile*reach)
        elif self.role=='study':
            # Turn up the near palm, reaching into the column with
            # the far hand. Both poses open from the same book cue.
            reach = ramp(t,.51,3.84)
            if side>0:
                wrist += reach*np.array([.092,-.016,.015])
                curl += .072*reach
                turn = (turn[0]-.19*reach,turn[1]+.073*reach,turn[2]-.06*reach)
            else:
                wrist += reach*np.array([-.084,.103,.235])
                curl += .051*reach
                turn = (turn[0]-.058*reach,turn[1]-.133*reach,turn[2]+.108*reach)
        if self.index==0 and self.role=='summon' and side<0:
            reach = ramp(t,.16,1.71)*(1.-ramp(t,4.03,6.49))
            wrist += reach*np.array([-.072,.132,.203])
        if self.index==1 and self.role in ('study','summon'):
            # Raven reaches out across the mesa, lifting the nearer elbow
            # level with the shoulder. Keep the book and visitor cues.
            spread = ramp(t,.53,3.62) if self.role=='study' else emergence(t)[0]
            wrist += spread*np.array([side*.013,.062,.143 if side<0 else .043])
        if self.index==9 and self.role in ('study','summon'):
            # Lift the near flight feathers first, elbow outside the rib cage.
            rise = ramp(t,.49,3.74) if self.role=='study' else emergence(t)[1]
            wrist += rise*np.array([side*.036,.065,.112 if side<0 else .028])
            pole = np.asarray(pole)+rise*np.array([side*.41,.33,.18])
        if self.index==12 and self.role in ('study','summon'):
            # A squared shoulder and a long, level reach underneath the arc.
            charge = ramp(t,.52,3.79) if self.role=='study' else emergence(t)[1]
            wrist += charge*np.array([side*.033,.048,.124 if side<0 else .051])
            pole = np.asarray(pole)+charge*np.array([side*.44,.281,.315])
            if side<0:
                # Start the knife arm out to the side. Preserve the lift
                # at the book or circle, leaving room to see the elbow
                # and forearm in the three-quarter camera.
                study = self.role == 'study'
                lift = charge if study else ramp(t,.16,1.71)*(1.-ramp(t,4.03,6.49))
                wrist += [.0, .104-.062*lift if study else .126-.064*lift,
                          .032-.027*lift]
                reach = .581+.041*lift
                offset = wrist[1:]-shoulder[1:]
                wrist[0] = -.188-np.sqrt(reach**2-offset@offset)
                pole = (.018,-.414,-.926)
        if self.index in (2,3,4,5,6,7,8,10,11,13) and self.role in ('study','summon'):
            pose=ramp(t,.489,3.68) if self.role=='study' else emergence(t)[1]
            # Clear the near shoulder and open the two palms at different
            # heights. Both movements end on the existing reveal cue.
            s,y,near,far={
                2:(.026,.064,.136,.048),3:(.043,.059,.113,.079),
                4:(.043,.073,.121,.068),5:(.02,.053,.094,.042),
                6:(.031,.067,.167,.053),7:(.036,.058,.153,.059),
                8:(.032,.065,.162,.054),10:(.037,.051,.147,.064),
                11:(.02,.073,.13,.067),13:(.044,.062,.141,.056),
            }[self.index]
            wrist+=pose*np.array([side*s,y,near if side<0 else far])
            pole=np.asarray(pole)+pose*np.array([side*.41,.271,.18])
        if self.role != 'cast':
            wrist[0] += shoulder[0]-side*.188
        return shoulder, elbow(shoulder, wrist, pole), wrist, turn, curl
