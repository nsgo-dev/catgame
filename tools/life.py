"""Bake island life props and matching journal illustrations with Kiln."""
import sys
from math import pi, sin, cos
from bake import box, oval, taper, parts, bake, milk, dark, gold, wood, honey, red, teal

pink, rose, mint, navy, leaf = 'ffadc7', 'de385e', '53cdb9', '254675', '7eca4a'


def export(name, span=0, mid=0):
    objects = parts.copy()
    sys.argv.append("models")
    bake(name, 0, 0, 0)
    sys.argv.pop()
    if span:
        parts.extend(objects)
        bake(name, 256, span, mid, -.44, 19)


def eyes(x,y,z):
    for s in (-1, 1):
        oval((s*x,y,z), (.09,.13,.08), dark)
        oval((s*x+.01,y+.03,z+.035), (.034,)*3, milk)


def bloom(x,y,z,r):
    for i in range(5):
        a = i*2*pi/5
        oval((x+r*sin(a),y+r*cos(a),z), (r*1.4,r*2,r*.65),pink,(0,0,-a))
    oval((x,y,z+r*.38),(r,r,r),gold)


skin = "ffce9e"
taper((0,.53,0),(.87,1,.66),teal,.32)
oval((0,.98,0),(.73,.24,.63),milk)
oval((0,1.46,0),(1.19,1.13,1.09),wood)
oval((0,1.42,.19),(1.05,.95,.94),skin)
eyes(.2,1.44,.62)
for s in (-1,1):
    oval((.315*s,1.31,.55),(.15,.07,.07),pink)
    oval((.46*s,1.49,.28),(.22,.72,.39),wood)
    box((.19*s,.62,.29),(.09,.72,.05),honey)
oval((0,1.28,.64),(.11,.055,.043),rose)
oval((0,1.91,0),(1.23,.77,1.13),honey)
oval((0,1.84,0),(1.29,.26,1.19),rose)
oval((0,1.78,0),(1.85,.13,1.68),gold)
bloom(.47,1.95,.44,.117)
export("catKeeper",3,1.13)
oval((0,-.12,.18),(.32,.42,.56),teal,(-.62,0,0))
oval((0,-.24,.46),(.24,.23,.29),skin)
export("lifeHand")
oval((0,.29,0),(.25,.54,.28),navy)
oval((0,.13,.067),(.31,.26,.47),wood)
export("lifeBoot")
taper((0,.8,0),(.056,1.66,.056),wood,.5)
oval((0,1.69,0),(2.63,.39,2.63),rose)
taper((0,1.91,0),(2.61,.48,2.61),red)
oval((0,2.16,0),(.14,.21,.14),gold)
export("lifeUmbrella")
taper((0,.32,0),(.59,.64,.59),milk,.56)
oval((0,.63,0),(.59,.04,.59),wood)
for i in range(13):
    a = i*.35-.52
    oval((.33+.18*sin(a),.34+.18*cos(a),0),(.09,)*3,gold)
bloom(0,.34,.314,.104)
export("catCup",1.31,.35)
taper((0,.36,0),(.73,.7,.73),'df6c45',.65)
taper((0,.68,0),(1,.17,1),honey,.5)
for s in (-1,1):
    oval((s*.25,.99,0),(.39,.66,.4),leaf,(0,0,-s*.62))
bloom(0,1.26,.17,.22)
export("catPot",2.12,.83)
for s in (-1,1):
    box((s*1.07,.56,0),(.07,1.12,2.13),honey)
    box((0,.56,s*1.07),(2.2,1.12,.07),'d48240')
    box((s*1.37,1.22,0),(.65,.056,2.15),honey,(0,0,s*.37))
eyes(.19,.59,1.12)
export("catBox",4.2,.65)
oval((0,.11,0),(1.9,.23,1.28),milk)
oval((.1,.32,0),(1.19,.45,.64),honey)
for i in range(3):
    box((-.2+i*.22,.529,0),(.07,.035,.39),wood,(0,.4,0))
oval((.45,.44,.14),(.096,)*3,dark)
for s in (-1,1):
    oval((-.55,.32,s*.1),(.49,.17,.25),gold,(0,s*.48,0))
export("catSnack",2.35,.33)
oval((0,.35,0),(.72,)*3,rose)
for i in range(3):
    oval((0,.35,0),(.75,.75,.051),gold,(i*.7,i*.72,0))
export("catYarn",1,.35)
oval((0,.2,0),(.87,.49,1.03),dark)
for s in (-1,1):
    oval((s*.22,.32,-.08),(.4,.48,.78),red)
    for z in (-.24,.051):
        oval((s*.22,.55,z),(.14,.075,.14),dark)
eyes(.15,.25,.482)
export("catBug",1.54,.32)
oval((0,.23,0),(.53,.44,.83),"9d8797")
for s in (-1,1):
    oval((s*.2,.44,.19),(.21,.21,.112),pink)
eyes(.118,.27,.36)
oval((0,.22,-.55),(.075,.065,.55),pink)
export("catMouse",1.53,.27)
for s in (-1,1):
    for j in (-1,1):
        oval((s*.26,.14,j*.19),(.62,.09,.41),[pink,'67bdfd'][j==1],(0,0,s*.42))
oval((0,.07,0),(.08,.09,.63),dark)
export("catMoth",1.54,.15)
oval((0,.01,0),(.26,.02,.19),"738aa2")
for i in range(3):
    oval(((i-1)*.109,.01,.16),(.086,.023,.1),"738aa2")
export("lifePrint")
oval((0,0,0),(.2,.06,.45),honey,(.56,0,.35))
export("lifeLeaf")
oval((0,0,0),(.31,.09,.42),pink,(.52,0,.4))
export("lifePetal")
oval((0,.018,0),(2,.035,1.47),'78b6ca')
oval((-.37,.035,0),(.24,.028,.9),'aadeef')
export("lifePool")
for i,c in enumerate(('8b74ed','57ceef','86d65a','ffdb62','ff8b67')):
    for j in range(45):
        a = j*pi/44
        r = 7+i*.27
        box((r*cos(a),r*sin(a),0),(.28,.65,.08),c,(0,0,a))
export("lifeRainbow")
for i,c in enumerate((leaf,'bb7bff','5eccff')):
    for s in (-1,0,1):
        h = 1.6-.71*abs(s)
        taper((s*.39,h*.5,0),(.57,h,.57),c,.5,(0,0,-s*.38))
        taper((s*.52,h+.146,0),(.57,.39,.57),milk if s else c,.01,(0,0,-s*.38))
    export("catGem"+str(i),2.68,.93)
for i in range(3):
    oval((0,.41+i*.55,0),(1.06-i*.21,)*3,milk)
eyes(.13,1.56,.3)
oval((0,1.43,.34),(.117,.11,.26),'ef7124')
oval((0,1.24,0),(.81,.18,.81),rose)
taper((0,1.93,0),(.7,.4,.7),navy,.37)
oval((0,2.18,0),(.22,)*3,red)
export("catSnow",2.93,1.1)
taper((0,.37,0),(2.42,.65,3.61),honey,.62)
taper((0,.65,0),(2.99,.13,4.43),red,.5)
oval((0,.71,0),(2.65,.12,4.06),wood)
taper((-.73,1.61,-.47),(.085,2,.085),wood,.5)
box((-.37,2.33,-.47),(.7,.41,.06),gold)
bloom(-.36,2.33,-.43,.085)
export("catSkiff",5.24,1.06)
oval((0,.63,0),(2.2,1.91,3.36),navy)
oval((0,.37,.32),(2.13,1.3,2.88),mint)
eyes(.54,.87,1.45)
for s in (-1,1):
    oval((s*1.1,.43,.27),(1.44,.24,.62),navy,(0,0,-s*.25))
    oval((s*.41,1.09,-1.53),(1.17,.28,.67),mint,(0,0,s*.45))
for i in range(4):
    oval((0,1.57-.06*i,-i*.31),(.17,)*3,gold)
export("catWhale",4.82,.86)
oval((0,.77,0),(1.06,1.37,1.06),red)
for y in (.17,1.36):
    taper((0,y,0),(.73,.19,.73),wood,.5)
for y in (.39,1.12):
    oval((0,y,0),(.99,.12,.99),gold)
bloom(0,.76,.53,.173)
export("catLamp",1.97,.78)
for s in (-1,1):
    box((s*1.22,1,0),(.14,2.4,.14),wood)
box((0,.47,0),(2.79,.94,1.26),honey)
box((0,.96,0),(3,.14,1.51),wood)
for i in range(9):
    box(((i-4)*.36,2.31,0),(.36,.21,2),[rose,milk][i%2],(.24,0,0))
    oval(((i-4)*.36,1.98,.97),(.36,.36,.14),[rose,milk][i%2])
export("catStall",4.74,1.2)
box((0,.48,0),(2.96,.96,1.4),wood)
box((0,.96,0),(3.11,.13,1.59),honey)
export("lifeWall")
box((0,.35,0),(2.8,.7,1.7),wood)
box((0,.71,0),(2.69,.1,1.6),dark)
export("lifeBed")
for s in (-1,1):
    oval((s*.185,.38,0),(.23,.86,.34),leaf,(0,0,-s*.61))
    oval((0,.71,s*.12),(.22,.62,.33),mint,(s*.44,0,0))
export("lifeHerb")
for i in range(17):
    box((i-.0-8,-.14,0),(.986,.25,16),[honey,'edb178'][i%2])
box((0,1.88,-8),(17,3.98,.18),'95cfbb')
for x in (-8,8):
    box((x,1.61,0),(.18,3.37,16),'a4d9c7')
for x in (-4,4):
    box((x,2.17,-7.83),(3.5,2.33,.08),milk)
    for s in (-1,1):
        box((x+s*.8,2.17,-7.77),(1.44,2.05,.08),'89ceee')
oval((0,.014,0),(12,.065,9),rose)
oval((0,.037,0),(11.42,.058,8.42),'ffd9b2')
export("lifeRoom")

oval((0, 0, 0), (2, 2, 2), "eef9ff")
export("lifeSnow")
oval((0,.15,0),(1.51,.24,1.33),milk)
for i in range(8):
    a = i*pi/4
    oval((.39*sin(a),.34,.39*cos(a)),(.39,.45,.39),[rose,red][i%2])
oval((0,.51,0),(.48,.55,.48),rose)
for s in (-1,1):
    oval((s*.18,.8,0),(.46,.16,.29),leaf,(0,0,s*.56))
export("catBerries",1.93,.42)
for i in range(5):
    a = 2*pi*i/5
    oval((.34*sin(a),0,.34*cos(a)),(.53,.19,.81),pink,(0,a,0))
oval((0,.12,0),(.36,.24,.36),gold)
export("catCherry",1.95,.11)
for s in (-1,1):
    box((s*.92,.53,0),(.15,1.08,.08),wood)
for i in range(5):
    x = (i-2)*.41
    y = .89+.12*abs(i-2)
    box((x,y,0),(.52,.04,.05),wood,(0,0,.17*(i-2)))
    oval((x,y-.18,0),(.26,.32,.26),[gold,rose,milk][i%3])
export("lifeLights")
for s in (-1,1):
    box((s*1.37,1.23,0),(.38,2.7,.54),wood)
    box((s*1.37,2.05,0),(.44,.28,.62),navy)
box((0,2.73,0),(3.73,.43,.68),honey)
box((0,2.2,0),(.76,.8,.14),wood)
oval((0,2.21,.15),(.34,.38,.23),gold)
export("lifeTimber")
for i in range(6):
    a=i*pi/3
    taper((.24*sin(a),.57,.24*cos(a)),(.19,1.22,.19),[rose,pink][i%2],.08,(.45*cos(a),0,-.45*sin(a)))
    oval((.5*sin(a),1.1,.5*cos(a)),(.2,.27,.2),pink)
export("lifeCoral")
for s in (-1,1):
    taper((s*.62,2,0),(.52,4,.52),wood,.32,(0,0,-s*.14))
    box((s*.79,1.27,0),(.22,2.27,.22),honey,(0,0,-s*.53))
export("lifeStilt")
taper((0,.22,0),(2,.46,2),'603640',.48)
oval((0,.51,0),(1.91,.26,1.91),mint)
export("lifeTub")
