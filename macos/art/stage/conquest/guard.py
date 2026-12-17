"""The halberdier at the far right and the close rank of spearmen."""
from math import cos, sin, tau

from craft import (bevel, block, camera, cord, ellipsoid, lamp, lathe, link, mesh,
                   subdiv, surface, thicken)
from edit import ramp


class Harness:
    def __init__(self):
        self.black = surface('Blackened iron', (.022,.027,.049), .31, .86, grain=81, depth=.0009)
        self.steel = surface('Blued steel', (.243,.264,.377), .26, .84, grain=122, depth=.00041)
        self.edge = surface('Polished edge', (.63,.69,.79), .16, .94, grain=282, depth=.00019)
        self.gold = surface('Rivets', (.77,.387,.079), .36, .75, grain=161, depth=.0005)
        self.coat = surface('Wool', (.101,.012,.023), .69, grain=95, depth=.0012)
        self.wood = surface('Haft', (.139,.049,.018), .41, grain=35, depth=.003)
        self.shadow = surface('Gap', (.002,.003,.008))

    def band(self, parent, z, radius, size, studs):
        lathe('Rim',(0,0,z), [(0,radius),(.003,radius+.003),(size,radius+.003),
                              (size+.003,radius)],self.gold,parent,n=80)
        for i in range(studs):
            a = i*tau/studs
            ellipsoid('Rivet', ((radius+.003)*cos(a), (radius+.003)*sin(a),z+size*.5),
                      (.005,)*3,self.edge,parent,12)

    def helmet(self, body, axe):
        helm = link('Head', pos=(0.,0.,1.706),parent=body)
        lathe('Visor',(0,0,0), [(-.167,.089),(-.127,.131),(-.045,.144),
                                (.019,.152),(.031,.154)],self.black,helm,n=82)
        for i in range(34):
            a = i*tau/34
            lathe('Cheek lames', (.137*cos(a),.137*sin(a),0),
                  [(-.137,.007),(-.1,.016),(.011,.016),(.028,.009)],
                  self.steel,helm,n=12).rotation_euler=(.24*sin(a),-.24*cos(a),0)
        lathe('Crown',(0,0,0),[(.02,.152),(.084,.138),(.237,.076),(.296,.047),
                               (.345,.013),(.353,0.)],self.steel,helm,112)
        for i in range(8):
            a = tau*i/8
            cord('Ridge',[(r*cos(a),r*sin(a),z) for z,r in
                          ((.038,.151),(.119,.129),(.248,.077),(.329,.023),(.346,.01))],
                 .0042,self.edge,helm)
        self.band(helm,.019,.154,.018,24)
        self.band(helm,-.114,.139,.013,18)
        lathe('Spike',(0,0,.315),[(0,.038),(.019,.031),(.03,.019),
                                   (.045,.021),(.094,0.)],self.gold,helm,40)
        if axe:
            for i in range(-4,5):
                a = i*.182
                slot = block('Sight',(.144*sin(a),-.144*cos(a),-.012),
                             (.018,.027,.026),self.shadow,helm,.005)
                slot.rotation_euler.z=a
        return helm

    def shoulders(self, body):
        lathe('Gambeson',(0,0,0),[(.32,.337,.269,.059),(.75,.266,.186,.069),
                                  (.95,.208,.175,.071),(1.52,.244,.168,.06),
                                  (1.62,.084,.106)],self.coat,body,108,14,3.)
        cuirass = [(1.,.215,.182),(1.21,.219,.193),(1.386,.289,.217),
                   (1.503,.258,.169),(1.574,.126,.112)]
        subdiv(lathe('Cuirass',(0,0,0),cuirass,self.steel,body),2)
        for s in (-1,1):
            joint = link('Epaulette',pos=(s*.245,0.,1.445),parent=body,rot=(0,-s*.19,0))
            for i in range(3):
                r = .149+.01*i
                lathe('Pauldron',(0,0,-.131+i*.077), [(0,r),(.049,r-.019),
                      (.091,r-.042),(.123,r-.108),(.125,0.)],self.steel,joint,60)
                self.band(joint,-.131+i*.077,r,.009,18)
            block('Harness',(s*.139,.196,1.292),(.067,.021,.515),
                  self.black,body,.009,(0,s*.305,0))
        for i in range(4):
            lathe('Fauld',(0,0,1.003-i*.061),[(0,.27,.219),(.014,.271,.222),
                  (.083,.244,.191)],self.steel,body)
        lathe('Gorget',(0,0,1.478),[(0,.18),(.06,.214),(.099,.142),
                                    (.147,.116)],self.black,body)
        self.band(body,1.526,.215,.013,26)

    def weapon(self, body, axe):
        hand = link('Grip',pos=(.388 if axe else -.358,-.28 if axe else -.037,1.162),parent=body)
        forearm = (.319 if axe else -.333,-.071,1.105)
        ellipsoid('Rerebrace',(forearm[0],-.055,1.221),(.091,.112,.213),self.steel,body)
        cord('Vambrace',[forearm,hand.location[:]],.082,self.black,body)
        ellipsoid('Gauntlet',(0,0,0),(.079,.06,.079),self.steel,hand)
        for i in range(4):
            z = -.034+i*.025
            cord('Finger',[(.041,.016,z),(.048,-.031,z),(.027,-.054,z),(-.019,-.05,z)],
                 .015,self.steel,hand)
        haft = link('Weapon',parent=hand)
        lathe('Shaft',(0,0,0),[(-1.16,.017),(.693,.018)],self.wood,haft,28)
        for z in (.12,.516,.572,.644,.682):
            self.band(haft,z,.021,.026,6)
        if axe:
            lathe('Finial',(0,0,.63),[(0,.035),(.207,.029),(.287,.0)],self.edge,haft)
            outline = [(-.031,.647),(-.102,.659),(-.234,.554),(-.248,.736),
                       (-.224,.852),(-.091,.774),(-.026,.813)]
            blade = mesh('Axe',[(x,0,z) for x,z in outline],[tuple(range(7))],
                         self.steel,haft,False)
            bevel(thicken(blade,.023),.007)
            cord('Honed edge',[(x,-.006,z) for x,z in outline[2:5]],.009,self.edge,haft)
            cord('Hook',[(0,0,.706,1.2),(.091,0,.73,.53),(.14,0,.689,.07)],.037,self.steel,haft)
        else:
            lathe('Socket',(0,0,.646),[(0,.024),(.065,.025),(.075,.016)],self.edge,haft)
            v=[(0,0,.65),(-.069,0,.727),(0,0,.948),(.069,0,.727),
               (0,.032,.74),(0,-.032,.74)]
            f=[(i,(i+1)%4,4) for i in range(4)]+[((i+1)%4,i,5) for i in range(4)]
            bevel(mesh('Blade',v,f,self.edge,haft,False),.0024)
        return haft


def guard(scene, axe):
    # A different station for the axe guard, who is behind the victor.
    w,h = ((112,134) if axe else (96,92))
    scene.render.resolution_x, scene.render.resolution_y = w*7,h*7
    center = 1.392 if axe else 1.682
    cam = camera((0,-6.,center+.789),(0,0,center),62.)
    cam.data.type = 'ORTHO'
    cam.data.ortho_scale = max(w,h)/(82 if axe else 91)
    cam.data.sensor_fit = 'VERTICAL' if axe else 'HORIZONTAL'
    kit = Harness()
    body = link('Halberdier' if axe else 'Spearman')
    kit.shoulders(body)
    helm = kit.helmet(body,axe)
    grip = kit.weapon(body,axe)
    lamp('Skylight',(-1.04,1.3,3.1),(.136,.223,1.), 82 if axe else 25, .76,(0,0,1.5))
    lamp('Fire',(.74,.49,1.88),(1.,.48,.17),18 if axe else 5, .37,(0,0,1.47))
    lamp('Bounce',(-1.,-1.22,1.94),(.27,.34,.62),14 if axe else 2.,.82,(0,0,1.4))
    rim = lamp('Discharge',(-1.,.842,1.76),(.07,.29,1.),.0,1.1,(0,0,1.5))
    glint = lamp('Edge',(.893,.89,1.29),(.29,.43,1.),.0,.69,(0,0,1.5))

    def pose(n):
        t = min(n,14)/14
        step = 1.-ramp(t,.54,1.)
        body.location.z = .019*step*sin(t*14.)
        body.rotation_euler = (.038*step*cos(t*7.),.033*step*sin(t*7.),
                               (-1.54 if axe else -3.)+.113*step*cos(t*7.))
        helm.rotation_euler = (.07, .01, (.19 if axe else .26)*ramp(t,.3,.96))
        grip.rotation_euler = (0., (-.099 if axe else .127)+.031*step*sin(8*t),
                               1.3 if axe else -.385)
        rim.data.energy = (366. if axe else 143.) if n==15 else .0
        glint.data.energy = (89. if axe else 61.) if n==15 else .0
    return pose
