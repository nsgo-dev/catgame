"""Bake the festival GLBs and their transparent inventory portraits with python3 tools/festival.py."""
from math import pi, sin, cos
import sys
from bake import oval, box, taper, bake, parts, wood, honey, milk, gold, dark

coral = "ee5044"
aqua = "28bcae"
blue = "328ac3"
leaf = "70b944"
plum = "52406a"


def export(name, size=0, center=0):
    scene = parts.copy()
    for i, obj in enumerate(scene):
        obj["id"] = f"part{i}"
    sys.argv.append("models")
    bake(name, 0, 0, 0)
    sys.argv.pop()
    if size:
        parts.extend(scene)
        bake(name, 256, size, center, -.38, 17)


def disk(y, w, h, color):
    taper((0, y, 0), (w, h, w), color, .5)


def paw(x, y, z, k, color):
    oval((x,y,z), (.6*k,.03,.45*k), color)
    for i in range(4):
        oval((x+(i-1.5)*k*.22,y,z+(.28 if i in (0,3) else .43)*k), (.17*k,.038,.21*k), color)


# Coral king, with stalk eyes, articulated pincers and crown.
for side in (-1, 1):
    for i in range(3):
        z = -.55+i*.52
        oval((side*1.06,.39,z), (1.03,.29,.3), "bc3b43", (0,-.19*side*(i-1),side*.37))
        oval((side*1.52,.26,z), (.25,.69,.24), "ff8741", (0,0,side*.47))
    oval((side*.52,1.23,.49), (.27,.69,.27), coral)
    oval((side*.52,1.48,.54), (.46,.52,.46),milk)
    oval((side*.52,1.48,.7), (.31,.4,.23),dark)
    oval((side*.52-.05,1.57,.804), (.105,.108,.055),"ffffff")
    oval((side*.78,.82,.6), (.32,.13,.24),"ffa56c")
    oval((side*1.17,.77,.52), (1.02,.36,.4), "ff893b",(0,0,side*.36))
oval((0,.73,0),(2.64,1.36,1.87),coral)
oval((0,.58,.35),(2.2,.91,1.29),"ffc16e")
for i in range(9):
    oval(((i-4)*.056,.85+.04*cos(i*pi/4),.951),(.09,.071,.082),dark)
disk(1.41,.73,.17,gold)
for i in range(5):
    a=i*pi*.4
    taper((.29*cos(a),1.6,.29*sin(a)),(.21,.47,.21),gold,.03)
    oval((.29*cos(a),1.85,.29*sin(a)),(.141,.141,.141),milk)
king=parts.copy()
export("king")
for side in (-1,1):
    oval((side*1.71,1,.92),(.93,.87,.89),coral)
    oval((side*1.87,1.34,1.1),(.48,.91,.55),"ff6c38",(0,0,-side*.35))
    oval((side*1.47,1.25,1.12),(.32,.6,.41),coral,(0,0,side*.37))
pincers=parts.copy()
export("claws")
parts.extend(king+pincers)
export("catCrab",5.36,.93)

# A velvety mechanical mouse with a brass winding key.
for side in (-1,1):
    oval((.42*side,.77,.14),(.54,.56,.25),plum)
    oval((.42*side,.78,.21),(.38,.4,.18),"ff9d97")
    oval((.242*side,.48,.59),(.142,.21,.13),dark)
    oval((.242*side-.024,.535,.639),(.054,.065,.05),milk)
    oval((side*.27,.112,.27),(.29,.202,.36),"ed8858")
    oval((side*.159,1.08,-.31),(.35,.36,.086),gold)
    oval((side*.159,1.08,-.264),(.185,.19,.035),plum)
oval((0,.43,-.15),(1.09,.855,1.32),"8a7da3")
oval((0,.365,.44),(.85,.63,.8),"dac9da")
oval((0,.375,.837),(.184,.147,.105),coral)
box((0,.93,-.31),(.102,.46,.09),gold)
for i in range(15):
    oval((.34*sin(i*.29),.22+i*.011,-.74-.047*i),(.091,.091,.13),"e38294")
export("catClockmouse",2.53,.57)

# Floating boardwalk, rope trim and a glowing finish arch.
for tone, name in ((aqua,"catFloat"),(coral,"catSunset")):
    disk(-.43,3.44,.43,wood)
    disk(-.24,3.54,.31,tone)
    disk(-.095,3.62,.114,milk)
    disk(-.046,3.49,.092,honey)
    disk(-.023,3.14,.055,"ffc371")
    for i in range(12):
        a=i*pi/6
        oval((1.67*sin(a),-.057,1.67*cos(a)),(.118,.108,.118),milk)
    paw(0,.013,-.12,1.29,milk)
    export(name,4.76,-.18)
for side in (-1,1):
    box((side*1.32,1.53,0),(.139,3.12,.14),honey)
    oval((side*1.32,3.12,0),(.24,.24,.24),gold)
    for j in range(5):
        oval((side*1.32,.3+j*.5,0),(.22,.184,.22),coral if j%2 else milk)
for i in range(9):
    taper(((i-4)*.29,2.85+.075*abs(i-4),0),(.31,.4,.11),[coral,gold,aqua][i%3],.03,(0,0,pi))
export("catFinish",5.5,1.48)

# A sand arena with an inset ring of seashells.
disk(-.88,20.6,1.27,"c28f65")
disk(-.47,20.2,.66,"ffbd69")
disk(-.188,19.85,.37,"ffe2a4")
disk(-.09,17.85,.19,"f5c682")
disk(-.046,17.52,.105,"ffe6aa")
for i in range(54):
    a=i*pi/27
    oval((9.32*cos(a),.02,9.32*sin(a)),(.52,.16,.32),[milk,"ef8a64","eda86a"][i%3],(0,-a,0))
export("sandbar")

# Lifebuoy and garden furnishings.
for i in range(26):
    a=i*pi/13
    oval((.87*cos(a),.21,.87*sin(a)),(.58,.438,.58),coral if (i*8//26)%2 else milk)
disk(.146,1.36,.16,aqua)
export("catBuoy",3.14,.24)
for tone,name in ((aqua,"catCushion"),("dc7991","catRose")):
    oval((0,.26,0),(2.35,.52,1.76),tone)
    oval((0,.16,0),(2.39,.234,1.8),milk)
    paw(0,.515,-.12,.87,milk)
    for side in (-1,1):
        taper((side*.76,.48,-.52),(.59,.55,.44),tone,.025,(0,0,-side*.28))
    export(name,3.05,.4)
disk(.18,1.56,.36,"bc6c4f")
disk(.52,1.83,.46,"e18453")
disk(.77,1.91,.17,milk)
for j in range(6):
    a=j*pi/3
    x,z=.57*cos(a),.57*sin(a)
    oval((x,.97,z),(.91,.61,.77),leaf)
    for k in range(5):
        b=k*pi*.4
        oval((x+.194*cos(b),1.268,z+.194*sin(b)),(.31,.22,.31),["ff8593",milk,"ffb12c"][j%3])
    oval((x,1.36,z),(.264,.174,.264),gold)
export("catDaisies",2.8,.75)
disk(.21,2.24,.42,"5495b2")
disk(.43,2.4,.23,milk)
disk(.555,2.17,.081,"53ded9")
for i in range(6):
    oval((.32*cos(i),.61,.32*sin(i)),(.48,.253,.45),aqua)
oval((0,.78,0),(.39,.75,.39),"82e0fe")
oval((0,1.34,0),(.251,.38,.251),"8cecff")
export("catSpring",3,.8)
disk(.076,1.61,.152,honey)
for i in range(14):
    disk(.19+.138*i,.477,.157,milk if i%2 else "dba062")
disk(2.13,1.85,.27,aqua)
oval((0,2.27,0),(1.75,.25,1.75),milk)
box((.69,1.78,0),(.03,.6,.03),wood)
oval((.69,1.39,0),(.38,.38,.38),coral)
export("catPerch",3.37,1.2)
disk(.139,1.02,.28,wood)
disk(1.13,.19,2.14,honey)
disk(1.91,.81,.17,wood)
oval((0,2.31,0),(1.04,1.02,1.04),"ffe385")
taper((0,2.93,0),(1.39,.48,1.39),coral,.065)
oval((0,3.21,0),(.214,.214,.214),gold)
export("catLantern",4.04,1.65)
disk(-.55,20,1.02,"bc7b45")
disk(-.23,19.84,.41,"80b444")
disk(-.095,19.35,.189,"a9d970")
for i in range(17):
    box((0,-.04,(i-8)*.72),(12.4,.1,.705),"f4c58a" if i%2 else "ecb77b")
export("gardenDeck")
