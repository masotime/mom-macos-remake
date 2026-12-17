"""Sculpt and folded wing rig for the dragon casting from the foreground."""
from math import cos, pi, sin, tau

from craft import (cord, ellipsoid, grid, link, subdiv, surface, thicken)


def headpiece(h, c):
    bone = surface('Ivory', (.48, .212, .028), .48, grain=40, depth=.002)
    eye = surface('Ember', (.72,.224,.007), .2, glow=2.1)
    ellipsoid('Crest', (0,.022,.019), (.102,.165,.134), c.skin, h)
    # A flattened snout continues forward from the orbital ridges.
    muzzle = [(-.025, .102, .0, .12),(-.091,.084,.018,.081),
              (-.134,.071,-.006,.069),(-.175,.052,-.025,.042),
              (-.222,.054,-.013,.038),(-.26,.007,-.018,.028)]
    vs = [(w*cos(a), y, z+r*sin(a)) for y,w,z,r in muzzle
          for a in (tau*i/36 for i in range(36))]
    subdiv(grid('Muzzle',vs,36,c.skin,h,closed=True),2)
    ellipsoid('Lower jaw',(0,-.14,-.094),(.058,.112,.021),c.skin,h)
    for s in (-1,1):
        ellipsoid('Nostril',(s*.038,-.221,.008),(.012,.016,.006),c.dark,h,12)
        ellipsoid('Eye',(s*.084,-.095,.049),(.017,.022,.012),eye,h,24)
        for i in range(6):
            cord('Tooth',[(s*.042,-.154-i*.013,-.049,1),
                          (s*.037,-.157-i*.013,-.081,.04)],.006,bone,h)
        for i in range(4):
            strand = [(s*.068,-.115,.066-.03*i,1.25),(s*.12,.0,.083-.058*i,1.),
                      (s*.158,.156,.168-.081*i,.55),(s*.147,.3,.197-.089*i,.04)]
            cord('Temple spine',strand,.014-i*.0017,bone,h)
        for row in range(9):
            for i in range(12):
                y = -.072+i*.02
                z = -.072+row*.017
                x = .106*max(.02, 1.-((y-.023)/.17)**2-((z-.02)/.157)**2)**.5
                ellipsoid('Scale',(s*x,y,z),(.005,.02,.011),c.skin,h,8,(.25,0,0))
    for i in range(8):
        y = -.07+.036*i
        cord('Dorsal spines',[(0,y,.093,1.),(0,y+.06,.186-i*.005,.67),
                              (0,y+.101,.239-i*.012,.03)],.019,c.metal,h)


def wings(body, c):
    rig = []
    membrane = surface('Wing membrane', (.041,.022,.085),.48,
                       grain=15,depth=.0023,sheen=.16)
    for side in (-1,1):
        root = link('Wing socket',pos=(side*.116,.187,1.4),parent=body)
        rig.append(root)
        # Digits radiate from the carpal joint above the scapula.
        apex = (side*.113, .136, .78-.106*side)
        span = .598 if side==1 else .303
        def sail(t,u):
            # Spokes fan out from the same wrist. Veins remain in the
            # skin and the trailing edge scallops between the knuckles.
            x1 = side*(.014+.108*t)
            y1 = .013+span*t
            z1 = -.713+.39*t*t+.107*sin(5*pi*t)**2
            bow = sin(pi*u)
            return ((1.-u)*apex[0]+u*x1+side*bow*(.071-.020*sin(5*pi*t)**2),
                    (1.-u)*apex[1]+u*y1+.03*bow*t,
                    (1.-u)*apex[2]+u*z1+.144*bow*t)
        path = [(0,0,0,1.6),(side*.103,.029,.31,1),(*apex,.69),
                (side*.116,.114,apex[2]+.051,.02)]
        cord('Radial bone',path,.036,c.coats[0],root)
        ellipsoid('Wrist',apex,(.035,.027,.041),c.skin,root)
        vs = [sail(i/65,j/24) for j in range(25) for i in range(66)]
        thicken(subdiv(grid('Patagium',vs,66,membrane,root),1),.003)
        for i in range(6):
            arc = [(*sail(i/5,j/24),1.-.033*j) for j in range(25)]
            cord('Phalanx',arc,.014,c.skin,root)
            cord('Lit edge',[(x+side*.009,y,z,r) for x,y,z,r in arc],.007,c.metal,root)
    return rig
