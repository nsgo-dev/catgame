"""Run python3 -B tools/onsen.py to export the bathhouse district and tea room."""
from math import sin, cos, pi
import sys
from bake import parts, box, oval, taper, bake, honey, wood, gold, dark, milk, red, teal

roof, plum, glow, pine, coral = "26455d", "812d40", "ffcd76", "316c63", "ed583d"


def export(name, span=0, center=0):
    scene = parts.copy()
    sys.argv.append("models")
    bake(name, 0, 0, 0)
    sys.argv.pop()
    if span:
        parts.extend(scene)
        bake(name, 256, span, center, -.42, 20)


def lantern(x, y, z):
    oval((x,y,z),(.52,.74,.52),coral)
    for h in (-.34,.34):
        taper((x,y+h,z),(.37,.09,.37),dark,.5)
    for h in (-.21,0,.21):
        oval((x,y+h,z),(.54-.39*abs(h),.08,.54-.39*abs(h)),glow)


for level in range(2):
    y, w = level*2.47, 3.48-level*.58
    box((0,y+1.32,0),(w*2,2.62,4.1),wood)
    box((0,y+1.44,2.07),(w*2-.39,1.64,.09),glow)
    for i in range(19):
        x = w*(i/9-1)
        box((x,y+1.42,2.16),(.17 if i%3==0 else .05,2.65,.16),dark)
    for h in (.53,1.51,2.24):
        box((0,y+h,2.17),(w*2,.105,.12),plum)
    for s in (-1,1):
        box((0,y+3.05,s*1.54),(2*w+1.1,.23,3.42),roof,(s*.34,0,0))
        box((0,y+2.49,s*3.09),(2*w+1.17,.17,.17),gold)
        for i in range(15):
            box(((w+.42)*(i/7-1),y+3.18,s*1.55),(.084,.11,3.41),"467584",(s*.34,0,0))
        lantern(s*(w-.28),y+1.94,2.58)
    box((0,y+3.69,0),(w*2+1.64,.22,.36),roof)
box((0,1.21,2.27),(2.19,2.41,.15),dark)
for i in range(5):
    x=(i-2)*.41
    box((x,1.79,2.41),(.39,1.15,.08),teal)
    oval((x,1.62,2.46),(.17,.17,.04),milk)
box((0,.11,2.61),(3.52,.22,1.12),honey)
export("catInn",11,3)

box((0,.08,0),(5,.16,4.6),wood)
for i in range(13):
    box(((i-6)*.37,.155,0),(.35,.06,4.54),honey)
for s in (-1,1):
    for j in range(5):
        box((s*2.28,.65,(j-2)*1.03),(.16,1.31,.17),plum)
        oval((s*2.28,1.34,(j-2)*1.03),(.23,.21,.24),gold)
    box((s*2.28,1.12,0),(.22,.21,4.71),red)
    box((s*2.28,.56,0),(.11,.11,4.56),red)
export("townBridge")
taper((0,.03,0),(6,.14,5.25),"5dc9cc",.5)
for i in range(19):
    t=2*pi*i/19
    oval((3*cos(t),.15,2.6*sin(t)),(1.27,.57+.18*sin(5*t),1.08),["667589","8c9b99","526479"][i%3])
for s in (-1,1):
    box((s*2.31,1.13,-2.21),(.22,2.2,.21),wood)
    lantern(s*2.31,2.29,-2.21)
export("catBath",8.6,1)
for i in range(12):
    x,z = (i%3-1)*.59,(i//3-1.5)*.43
    box((x,0,z),(.58,.065,.42),["aa9a90","b9a99b","a69792","c7b8a6"][i%4])
export("townPavers")
for i in range(6):
    box((0,.79+i*.11,0),(2.4-i*.21,.28,2.39-i*.21),["815335","9e653b"][i%2])
for s in (-1,1):
    box((s*.89,.42,0),(.18,.85,1.96),dark)
export("catTable",3.91,.79)
for s in (-1,1):
    box((s*.88,.54,0),(.24,1.1,.84),wood)
    box((s*.88,1.11,-.31),(.17,1.49,.21),wood)
box((0,1.37,-.36),(2.47,.63,.21),honey)
box((0,.96,0),(2.51,.22,1.17),plum)
oval((0,1.09,0),(2.5,.28,1.06),coral)
export("catBench",3.54,.91)
oval((0,.08,0),(1.71,.16,1.71),milk)
taper((0,.5,0),(.94,.78,.94),teal,.68)
oval((0,.88,0),(1.24,.06,1.24),wood)
for i in range(12):
    a=i*pi/11
    oval((.51+.38*sin(a),.51+.31*cos(a),0),(.14,)*3,gold)
oval((0,.93,0),(.45,.06,.37),milk)
for i in range(4):
    oval(((i-1.5)*.19,.93,-.3+.053*abs(i-1.5)),(.15,.052,.18),milk)
export("catLatte",2.23,.51)
oval((0,.1,0),(1.91,.18,1.91),milk)
for i in range(3):
    oval((0,.27+.16*i,0),(1.47,.29,1.47),honey)
oval((0,.71,0),(1.24,.2,1.24),milk)
for i in range(6):
    oval((.41*sin(i*pi/3),.86,.41*cos(i*pi/3)),(.39,.35,.39),coral)
export("catCake",2.31,.55)
oval((0,.29,0),(1.51,.54,.81),milk)
for s in (-1,1):
    oval((s*.78,.37,0),(.55,.24,.45),coral)
    oval((s*.35,.59,.04),(.41,.18,.31),coral)
    oval((s*.23,.32,.39),(.08,.12,.08),dark)
export("catKoi",2.77,.33)
box((0,1.01,0),(.13,2.02,.13),wood)
box((.32,2.07,0),(.87,.09,.1),wood)
lantern(.57,1.65,0)
export("townLight")
oval((0,.15,0),(1.13,.29,1.2),plum)
oval((0,.47,0),(.79,.76,.79),coral)
for s in (-1,1):
    taper((s*.18,.84,0),(.27,.27,.27),gold)
oval((0,.44,.31),(.45,.49,.21),glow)
export("catCharm",1.66,.47)
oval((0,0,0),(1,.74,1),milk)
export("townSteam")
