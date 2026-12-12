"""Bake the raised railway, diving equipment and seasonal discoveries with Kiln."""
from math import pi, sin, cos
import sys
from bake import parts, box, oval, taper, bake, honey, wood, gold, dark, milk, red, teal

ink, coral, aqua, blue = "253551", "ee6347", "6ee8cc", "288bcc"


def export(name, span=0, center=0):
    scene = parts.copy()
    sys.argv.append("models")
    bake(name, 0, 0, 0)
    sys.argv.pop()
    if span:
        parts.extend(scene)
        bake(name, 256, span, center, -.42, 19)


def wheel(x,y,z,r,color):
    taper((x,y,z),(2*r,.14,2*r),color,.5,(0,0,pi/2))


box((0,.47,0),(2.62,.54,4.63),ink)
box((0,.76,0),(2.84,.19,4.67),gold)
box((0,1.22,-1.14),(2.58,.84,1.96),teal)
box((0,2.04,-1.14),(2.42,1.13,1.82),aqua)
box((0,2.67,-1.14),(2.98,.29,2.42),red)
oval((0,2.77,-1.14),(2.96,.43,2.41),coral)
for s in (-1,1):
    for z in (-2,-1.19,-.23):
        box((s*1.21,2.05,z),(.14,1.06,.14),milk)
    for z in (-1.54,0,1.54):
        wheel(s*1.03,.45,z,.43,ink)
        wheel(s*1.11,.45,z,.32,coral)
        wheel(s*1.19,.45,z,.13,gold)
    oval((s*.84,1.18,2.13),(.54,.54,.35),gold)
box((0,1.21,.93),(2.19,.93,2.39),teal)
taper((0,1.99,1.34),(.51,.77,.51),ink,.65)
taper((0,2.42,1.34),(.81,.2,.81),gold,.5)
oval((0,1.19,2.17),(.66,.66,.19),milk)
for s in (-1,1):
    taper((s*.91,3.09,-1.16),(.55,.59,.55),gold,.02)
export("catExpress",6.65,1.54)
box((0,.45,0),(2.75,.62,4.52),teal)
box((0,.81,0),(2.82,.13,4.58),honey)
for s in (-1,1):
    for z in (-1.53,1.53):
        wheel(s*1.08,.4,z,.4,ink)
        wheel(s*1.17,.4,z,.29,red)
        wheel(s*1.26,.4,z,.14,gold)
    box((s*1.32,1.03,0),(.16,.42,4.51),red)
    box((0,1.04,s*2.16),(2.64,.4,.14),gold)
export("railCart")
for s in (-1,1):
    box((s*1,-.085,0),(.19,.17,4.12),ink)
for j in range(6):
    box((0,-.22,(j-2.5)*.667),(2.7,.13,.26),wood)
export("railTrack")
box((0,-5,0),(.59,10,.66),wood)
for s in (-1,1):
    box((s*.47,-1.19,0),(.24,2.31,.39),honey,(0,0,-s*.49))
export("railPost")
for s in (-1,1):
    for j in range(4):
        box((s*(.42+.76*j),2.79-j*.125,.09*j),(.81,.14,2.31-.18*j),[coral,milk,teal,gold][j],(0,0,-s*.16))
    box((s*1.48,1.65,0),(.037,3.68,.037),dark,(0,0,-s*.89))
    box((s*.45,.8,0),(.065,1.41,.073),wood,(0,0,-s*.36))
box((0,2.89,0),(.26,.19,2.52),red)
export("catKite",8,1.87)
for j in range(16):
    a = j*pi/8
    box((2.72*sin(a),2.72*cos(a),0),(.15,1.13,.19),[milk,gold][j%2],(0,0,-a-pi/2))
export("windGate")
for s in (-1,1):
    oval((s*.22,.2,0),(.54,.47,.24),gold)
    oval((s*.22,.2,.054),(.44,.38,.21),aqua)
taper((.57,.43,-.23),(.13,.96,.13),blue,.5)
taper((.57,.96,-.23),(.16,.18,.16),coral,.5)
export("catMask",1.89,.4)
for i in range(10):
    a=i*pi/5
    for j in range(4):
        oval((.55*cos(a)+.14*sin(j*1.6),-.24-j*.18,.55*sin(a)),(.1,.28,.1),["b890ff","f8b0e7"][i%2])
oval((0,.05,0),(1.64,1.22,1.62),"d58efb")
oval((0,-.11,0),(1.82,.35,1.79),"ffccf8")
for i in range(7):
    oval((.46*cos(i),.52,.46*sin(i)),(.19,)*3,milk)
export("catJelly",2.44,-.05)
for i in range(5):
    a=i*2*pi/5
    oval((.41*sin(a),.13,.41*cos(a)),(.43,.28,1.04),coral,(0,a,0))
    oval((.48*sin(a),.25,.48*cos(a)),(.13,)*3,milk)
oval((0,.16,0),(.75,.34,.75),red)
export("catStarfish",2.25,.23)
for i in range(3):
    for j in range(4):
        oval(((i-1)*.42+.17*sin(j+i),.39+j*.63,.16*cos(i)),(.29,.91,.17),[teal,"45c39b","349976"][i],(0,0,.14*sin(j+i)))
export("seaWeed")
for j in range(5):
    box((0,.32+j*.34,0),(3.1+j*.42,.32,6.64+j*.24),[wood,honey][j%2])
box((0,1.93,0),(4.82,.24,7.96),ink)
box((0,4.37,.83),(.21,5.1,.21),wood)
box((0,5.83,.83),(5.07,.19,.19),wood)
box((0,5,.83),(4.41,1.51,.1),milk)
for s in (-1,1):
    for j in range(5):
        oval((s*2.34,1.57,j*1.36-2.8),(.31,.45,.45),ink)
export("seaWreck")
oval((0,.22,0),(1.58,.4,1.56),milk)
oval((0,.51,0),(1.24,.49,1.14),honey)
oval((0,.76,.26),(.59,.19,.57),milk)
for s in (-1,1):
    oval((.33*s,.81,-.19),(.25,.19,.26),milk)
oval((0,.86,-.32),(.25,.19,.26),milk)
export("catBowl",2.02,.43)
taper((0,.84,0),(.69,1.55,.69),teal,.46)
taper((0,1.61,0),(.78,.16,.78),gold,.5)
for s in (-1,1):
    oval((.39*s,.93,.17),(.32,.33,.79),coral)
oval((0,.93,.53),(.58,.63,.42),gold)
export("catScroll",2.3,.84)
for j in range(4):
    oval(((j-1.5)*.17, .33+.07*cos(j*2), 0),(.41,.51,.42),["ffc534","ffe780","f48626","ee6032"][j])
oval((0,.65,0),(.29,.33,.24),wood)
export("catPumpkin",1.36,.41)
oval((0,0,0),(.56,.57,.57),aqua)
oval((.06,.121,.19),(.12,.13,.11),milk)
export("seaBubble")
