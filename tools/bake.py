"""Run python3 tools/bake.py models for live geometry, or cats village landmarks garden icon for the canvas fallback, with Kiln and ImageMagick on PATH."""
import json
import math
import os
import random
import subprocess
import sys
from math import cos, sin, pi
from pathlib import Path

work = Path(".nsgo/bake")
work.mkdir(parents=True, exist_ok=True)
assets = Path("assets")
art = assets / "art"
art.mkdir(exist_ok=True)
kiln = os.environ.get("KILN", "kiln")
parts = []
materials = set()
milk = "fff6dd"
wood = "96512d"
honey = "dc914f"
dark = "452638"
red = "ed4829"
gold = "ffb61a"
teal = "248d86"


def surface(color):
    file = f"{color}.material.yaml"
    if color not in materials:
        roughness = 0.2 if color in ("271b2b", gold) else 0.69
        material = dict(version=1, type="material", baseColor="#"+color, roughness=roughness)
        if color == gold:
            material.update(metallic=0.32)
        if color == "ffffff":
            material.update(emissive="#ffffff")
        (work/file).write_text(json.dumps(material))
        materials.add(color)
    return file


def shape(kind, pos, size, color, rot=(0, 0, 0)):
    x, y, z = pos
    w, h, d = size
    rx, ry, rz = rot
    part = dict(id=f"part{len(parts)}", x=x, y=y, posZ=z, rotX=rx, rotY=ry, rotZ=rz,
                scaleX=w, scaleY=h, scaleZ=d, material=surface(color))
    if type(kind) is dict:
        part.update(csg=kind)
    else:
        part.update(mesh=kind)
    parts.append(part)


def oval(pos, size, color, rot=(0, 0, 0)):
    shape("sphere", pos, size, color, rot)


def box(pos, size, color, rot=(0, 0, 0)):
    shape("box", pos, size, color, rot)


def taper(pos, size, color, tip=.05, rot=(0, 0, 0)):
    shape(dict(shape="cone", radius=.5, height=1, topRadius=tip, segments=32, shading="smooth"),
          pos, size, color, rot)


def bake(name, size, span, center, angle=0, elevation=24, spp=16):
    if "models" in sys.argv:
        target = assets / "models"
        target.mkdir(exist_ok=True)
        path = work / f"{name}.scene.yaml"
        path.write_text(json.dumps(dict(version=4, name=name, layers=[dict(name="world", objects=parts)])))
        subprocess.run([kiln, "export", "-o", str(target/f"{name}.glb"), str(path)], check=True, timeout=120)
        parts.clear()
        return
    # A fixed orthographic cell keeps paws and contact shadows aligned across poses.
    pitch = math.radians(elevation)
    cam = dict(id="camera", camera=dict(current=True, projection="orthographic",
               orthoHeight=span, far=150), y=center+30*sin(pitch), posZ=30*cos(pitch), rotX=-pitch)
    key = dict(id="sun", x=-6, y=10, posZ=6, rotX=-.8, rotY=-.78, light=dict(kind="area",
               intensity=437, range=80, size=[9,9], color="#fff3d8"))
    rim = dict(id="rim", rotX=-.48, rotY=2.6, light=dict(kind="directional",
               intensity=2.8, color="#fff1c7", shadows=True))
    subject = dict(id="model", rotY=angle, children=parts)
    scene = dict(version=4, name=name, environment=dict(ambientColor="#fffbfe", ambientIntensity=.46,
                 tonemapping="neutral"), layers=[dict(name="world", objects=[cam, key, rim, subject])])
    path = work / f"{name}.scene.yaml"
    path.write_text(json.dumps(scene))
    if name.startswith("cat"):
        # Transparent raster renders preserve thin whiskers when downsampled into the canvas atlas.
        out = art/f"{name}.png"
        subprocess.run([kiln, "render", "-renderer", "raster", "-transparent", "-size", f"{4*size}x{4*size}", "-o", str(out), str(path)], check=True, timeout=120)
        subprocess.run(["magick", str(out), "-resize", f"{size}x{size}", str(out)], check=True, timeout=30)
        parts.clear()
        return
    subprocess.run([kiln, "render", "-renderer", "pathtrace", "-transparent", "-denoise",
                    "-spp", str(spp), "-size", f"{size}x{size}", "-o", str(art/f"{name}.png"),
                    str(path)], check=True, timeout=120)
    parts.clear()


def quadruped(coat, stripe, scarf):
    # Local +Z points toward the nose. Keep the top of the hindquarters level with the shoulders.
    for i in range(30):
        t = i/29
        radius = .37 + .09*sin(pi*t)
        oval((-1.13*sin(t*2.04), 1.38+1.04*t*t+.12*t, -1.07-.91*sin(t*2.13)),
             (radius, radius+.03, radius), milk if i>=24 else stripe if i//5%2 else coat)
        parts[-1]["id"] = f"tail{i}"
    oval((0,1.31,-.04),(1.27,1.17,2.57),coat)
    oval((0,1.28,-.72),(1.31,1.28,1.32),coat)
    oval((0,1.34,.68),(1.21,1.26,1.32),coat)
    oval((0,1.19,.97),(.94,1.16,.91),milk)
    for side in [-1,1]:
        for z in [-.48,-.1,.28]:
            oval((side*.55,1.5,z),(.137,.48,.13),stripe,(.29,0,-side*.36))
    # Segment centers and paw anchors match the rest pose in gait.go.
    for side in [-1,1]:
        for front in [-1,1]:
            x, z = side*.36, front*.79
            for tag, y, dz, size, color in [
                ("upper",1.015,0,(.49,.94,.53),coat),
                ("lower",.445,0,(.34,.82,.34),coat),
                ("paw",.16,.069,(.426,.32,.532),milk),
            ]:
                oval((x,y,z+dz),size,color)
                parts[-1]["id"] = f"{tag}{len(parts)}"
    oval((0,1.75,.895),(1.39,.39,1.31),scarf,(-.14,0,0))
    oval((0,1.53,1.52),(.28,.28,.28),gold)
    oval((0,1.49,1.651),(.061,.076,.028),wood)
    for side in [-1,1]:
        oval((side*.34,1.94,.37),(.72,.24,.86),scarf,(.14,side*.5,0))
    for i,part in enumerate(parts):
        if part["id"].startswith("part"):
            part["id"] = f"body{i}"


def cat(style, heading, step=0, icon=False):
    coat, stripe, scarf = [
        ("ff9125", "c64a12", "e93229"), ("fff0ce", "b77b50", "1fa7a2"),
        ("b9693f", "633222", "ffe34d"), ("8891ad", "3f435c", "f97a70")][style]
    phase = 2*pi*(step-1)/8
    stride = sin(phase) if step else 0
    bob = .09*abs(stride)
    if "models" in sys.argv:
        quadruped(coat, stripe, scarf)
    else:
        portrait_body(coat, stripe, scarf, step, phase, stride, bob)
    head(style, heading, step, icon, coat, stripe, bob)
    return art/f"cat{style}_{heading}_{step}.png"


def portrait_body(coat, stripe, scarf, step, phase, stride, bob):
    for i in range(26):
        t = i/25
        x = -1.12*sin(t*2.12)
        z = -.45-.6*sin(t*2.1) + .21*t*stride
        y = .62+.99*t*t-.17*sin(t*2*pi)
        radius = .37
        oval((x, y, z), (radius,radius+.02,radius), milk if i>21 else stripe if i//4%2 else coat)
    oval((0,.92+bob,-.17),(1.33,1.53,1.46),coat)
    oval((0,.85+bob,.32),(.93,1.24,.72),milk)
    for side in [-1,1]:
        for front in [-1,1]:
            swing = side*front
            lift = .19 * max(0, swing*cos(phase)) if step else 0
            x = side*.38
            z = front*.45-.06 + swing*stride*.25
            oval((x,.53+lift,z),(.48,.91,.49),coat)
            oval((x,.21+lift,z+.06),(.50,.43,.58),milk)
        oval((side*.55,1.36+bob,.05),(.49,.45,.64),scarf)
    oval((0,1.36+bob,.07),(1.59,.45,1.6),scarf)
    oval((0,1.23+bob,.82),(.33,.34,.33),gold)
    oval((0,1.20+bob,.979),(.065,.095,.026),wood)
    for i in [-1,1]:
        oval((.26*i,1.31+bob,-.82),(.76,.36,.26),scarf,(0,0,.46*i))


def whiskers(pitch, scale, height, depth, width=1, pale=False, flat=False):
    # Sweep small, overlapping frustums from the muzzle. Kiln cones point along local +Y before the X and Z rotations.
    color = "ffefcf" if pale else "684032"
    for side in (-1, 1):
        for row in (-1, 0, 1):
            def point(t):
                x = .262 + (1.24 - .091*abs(row))*t
                y = -.445 + row*(.059 + .154*t) + (.014 if flat else 0)
                y += .055*t - .112*t*t + .053*max(row, 0)*t*t
                z = .856 + .41*t*(1-t) - .104*t*t + .033*row
                return (side*x*width*scale, height+scale*(y*cos(pitch)-z*sin(pitch)), depth+scale*(y*sin(pitch)+z*cos(pitch)))

            for j in range(9):
                a, b = point(j/9), point((j+1)/9)
                delta = tuple(end-start for start, end in zip(a, b))
                dx, dy, dz = delta
                length = math.hypot(*delta)
                center = tuple((start+end)/2 for start, end in zip(a, b))
                diameter = .031 - .019*j/9
                mesh = dict(shape="cone", radius=.5, height=1, topRadius=.5*(1-.019/9/diameter), segments=8, shading="smooth")
                shape(mesh, center, (diameter*scale, length+.004, diameter*scale), color,
                      (math.asin(dz/length), 0, math.atan2(-dx, dy)))
                parts[-1]["id"] = f"headWhisker{side+1}_{row+1}_{j}"


def eye_lens(side, iris=None, pattern="", live=True):
    # Seat the lens along the cheek tangent, accounting for raised coat patches around the eye.
    z, yaw = .764, .356
    if pattern in ("point", "gloves"):
        z, yaw = .849, .303
    elif pattern == "wolf":
        z, yaw = .832, .325
    elif pattern == "tipped":
        z, yaw = .804, .361
    elif pattern in ("calico", "van", "tortie", "patch"):
        z, yaw = (.805, .198) if side < 0 else (.779, .204)
    angle = side*yaw
    x, y = side*.478, -.042

    if live:
        # The live material shades iris, pupil and catchlights on the same shallow lens.
        size = (.40,.431,.118) if iris else (.349,.398,.118)
        oval((x,y,z-.025), size, iris or "271b2b", (0,angle,0))
        parts[-1]["id"] = "eye"
        return

    def lens(dx, dy, depth, size, color):
        oval((x+dx*cos(angle)+depth*sin(angle), y+dy, z+depth*cos(angle)-dx*sin(angle)), size, color, (0,angle,0))

    lens(0, 0, .004, (.332,.383,.125), "271b2b")
    lens(-.038, .083, .057, (.081,.087,.026), "ffffff")
    lens(.047, -.058, .058, (.04,.042,.021), "ffffff")


def head(style, heading, step, icon, coat, stripe, bob):
    start = len(parts)
    oval((0,0,0),(2.21,1.78,1.67),coat)
    oval((0,-.27,.05),(2.25,1.24,1.61),coat)
    oval((0,-.51,.23),(1.79,.74,1.23),milk)
    for side in [-1,1]:
        taper((side*.78,.77,0),(.93,1.05,.65),coat,.05,(0,0,-.38*side))
        oval((side*.96,1.22,0),(.135,.16,.114),coat)
        taper((side*.804,.79,.153),(.55,.72,.40),"ff9780",.035,(.08,0,-.38*side))
        for j in range(2):
            oval((side*.978,-.02-.21*j,.255),(.19,.096,.5),stripe,
                 (side*.21,-side*.57,0))
        eye_lens(side, live="models" in sys.argv)
        oval((side*.723,-.297,.645),(.245,.126,.09),"ff966a",(0,side*.54,0))
        oval((side*.147,-.367,.817),(.41,.30,.21),milk)
        for j in range(10):
            t = j/9
            oval((side*.155*t,-.39-.045*sin(pi*t),.928),(.045,.045,.025),dark)
    for i in [-1,0,1]:
        oval((i*.252,.67,.49),(.112,.162,.64 if not i else .49),stripe,(.76,0,0))
    oval((0,-.31,.931),(.182,.119,.091),"743933")
    live = "models" in sys.argv
    pitch, scale, height, depth = (-.09,.805,2.12,1.25) if live else (-.25,1,2.17+bob,.23)
    for i,part in enumerate(parts[start:]):
        if live:
            part["id"] = f"headEye{i}" if part["id"] == "eye" else f"head{i}"
            for key in ("x", "y", "posZ", "scaleX", "scaleY", "scaleZ"):
                part[key] *= scale
        y,z = part["y"],part["posZ"]
        part.update(y=height+y*cos(pitch)-z*sin(pitch),
                    posZ=depth+y*sin(pitch)+z*cos(pitch), rotX=part["rotX"]+pitch)
    whiskers(pitch, scale, height, depth)
    if icon:
        oval((0,.66,-2.8),(4.6,4.6,.18),"ffca62",(-.36,0,0))
        bake("icon",1024,5.26,1.74,0,21,24)
        (art/"icon.png").replace(assets / "icon.png")
        return
    if live:
        bake(f"kitten{style}", 0, 0, 0)
        return
    name = f"cat{style}_{heading}_{step}"
    bake(name, 224, 4.6, 1.66, heading*pi/4, 21, 16 if step else 28)


def sheet(name, frames, grid):
    columns = int(grid.split("x")[0])
    rows = []
    for start in range(0,len(frames),columns):
        rows.extend(["(",*frames[start:start+columns],"+append",")"])
    # Omit ImageMagick's wall-clock timestamp so a rebuild produces identical PNGs.
    subprocess.run(["magick", *rows, "-append", "-strip", "-define", "png:exclude-chunk=time", f"PNG32:{art}/{name}.png"], check=True, timeout=60)
    for frame in frames:
        frame.unlink()


def cottage():
    box((0,1.25,0),(4.45,2.5,2.7),"ffe5b4")
    box((0,.16,0),(4.65,.32,2.82),wood)
    for side in [-1,1]:
        x = 1.46*side
        for j in [2.16,.76]:
            box((side*j,1.24,1.35),(.15,2.48,.15),wood)
        box((x,1.29,1.39),(1,1.13,.17),wood)
        box((x,1.29,1.49),(.81,.96,.06),"7cb9d0")
        box((x,1.29,1.53),(.075,.96,.05),milk)
        box((x,1.29,1.53),(.81,.07,.05),milk)
        box((x,.64,1.54),(1.16,.23,.43),honey)
        for i in range(7):
            oval((x-.49+i*.16,.85,1.61),(.22,.28,.27),"548831")
            oval((x-.49+i*.16,.94+.06*sin(i*3),1.68),(.16,.17,.16),[red,milk,gold][i%3])
    # Rows of overlapping curved clay tiles with a timber fascia.
    box((0,2.33,0),(4.8,.25,3.36),wood)
    for side in [-1,1]:
        box((0,3.18,.86*side),(5.21,.18,2.48),wood,(side*.78,0,0))
        for i in range(5):
            for j in range(17):
                oval((-2.4+.30*j,2.56+.37*i,side*(1.59-.34*i)),(.41,.24,.84),
                     ["cc3a20","ed5a24","e5471e","fd702e"][(i*49+j*7)%4],(side*.78,0,0))
    box((-1.53,3.98,-.37),(.57,1.23,.53),wood)
    box((-1.53,4.56,-.37),(.71,.2,.69),"f5b37d")
    box((0,4.41,0),(5.2,.19,.32),"ff9038")
    # Arched doorway, bell and circular loft window.
    for z,r,c in [(1.42,.61,wood),(1.5,.5,teal)]:
        oval((0,1.4,z),(2*r,2*r,.26),c)
        box((0,.74,z),(2*r,1.49,.25),c)
    oval((.32,.86,1.68),(.15,.15,.15),gold)
    oval((0,1.51,1.64),(.42,.42,.08),"ffe8a3")
    box((0,.12,1.78),(1.65,.19,.69),"ffbf80")
    box((0,2.67,1.34),(1.28,.9,1.22),milk)
    for i in range(10):
        box((0,3.09+i*.066,1.37),(1.28-.126*i,.08,1.14),milk)
    for i in [-1,1]:
        box((i*.38,3.39,1.36),(1.16,.14,1.51),wood,(0,0,-i*.77))
        box((i*.38,3.50,1.36),(1.18,.14,1.51),"e54925",(0,0,-i*.77))
    for z,r,c in [(1.98,.73,wood),(2.03,.59,"54a1b3")]:
        oval((0,2.89,z),(r,r,.1),c)
    box((0,2.89,2.11),(.06,.58,.06),milk)
    box((0,2.89,2.11),(.58,.06,.06),milk)
    bake("cottage",576,6.9,2.14,-.13,25,24)


greens = ["33884a","57ad49","73bf39","a2d436"]


def tree(style,variant=0):
    rng = random.Random(43+style+variant*11)
    palette = [greens, ["d95579","fa8aa0","ffa7b0","ffc7c1"],
               ["cc431d","ec6b20","ff932c","ffbb30"],
               ["176959","20815a","35a461","50b978"],
               ["24815a","39a551","6db945","a4d548"],
               ["4d8b38","74b634","9fc633","cad835"],
               ["148874","249b64","49ba66","83d85c"]][style]
    taper((0,1.28,0),(.84,2.56,.8),wood,.21)
    for i in range(5):
        t = i*2*pi/5
        oval((cos(t)*.28,.15,sin(t)*.28),(.84,.36,.35),wood,(0,-t,0))
    if variant==1:
        palette=["207461","3a9952","7fc448","b6db56"]
    if style==3 or variant==2:
        for j in range(4):
            r = 3.3-j*.5
            taper((0,2+j*.76,0),(r,2.16,r),palette[j])
    else:
        for i in [-1,1]:
            oval((i*.47,1.86,.04),(.36,1.78,.36),wood,(0,0,-i*.72))
        for level in range(3):
            n = [7,5,2][level] if not variant else [5,4,2][level]
            for j in range(n):
                t = j*2*pi/n + level
                r = [1.06,.83,.39][level]
                x,y,z = cos(t)*r,2.7+.79*level+rng.uniform(-.32,.32),sin(t)*r
                oval((x,y,z),(2.16,1.9,1.97),palette[level])
                for k in range(9):
                    u,v = rng.random()*2*pi,rng.uniform(-.13,1.46)
                    px,py,pz = x+.95*cos(u)*cos(v),y+.86*sin(v),z+.88*sin(u)*cos(v)
                    tone = palette[min(3,level+int(v>.33))]
                    oval((px,py,pz),(.73,.54,.68),tone)
                    if pz>-.4:
                        for m in range(2):
                            oval((px+.21*m,py+.23,pz+.1),(.31,.095,.18),palette[min(3,level+1)],
                                 (0,u,(-1)**m*.52))
                    if k==2 and style in (0,1,2) and not variant:
                        oval((px,py-.24,pz+.27),(.34,.35,.34),milk if style==1 else red)
    bake(f"tree{style+variant*7}",400,6.4,2.65,0,26,14)


def small_props():
    for j in [-1,1]:
        box((0,1.12+j*.4,0),(4,.26,.22),honey)
    for i in [-1,0,1]:
        box((i*1.75,1,.19),(.4,2,.36),"e39e59")
        box((i*1.75,2,.19),(.47,.17,.43),"f9bd7c")
        for j in [-1,1]:
            oval((i*1.75,1.12+j*.4,.37),(.085,.085,.05),wood)
    bake("fence",288,4.2,1,0,26)
    box((0,1.3,0),(.32,2.6,.3),wood)
    box((0,2.03,.12),(2.84,1.19,.25),honey,(0,0,-.09))
    box((0,2.03,.28),(1.56,.18,.06),milk,(0,0,-.09))
    for j in [-1,1]:
        box((.56,1.99+j*.21,.29),(.71,.19,.06),milk,(0,0,-.09-j*.74))
    bake("sign",224,3.54,1.3,-.18,22)
    for x,y,z,r,c in [(-.2,.59,0,1.69,"96a4a5"),(.64,.33,.19,1,"80969a"),(-.65,.26,.54,.78,"c9cfc6")]:
        oval((x,y,z),(r,r*.78,r*.91),c,(.2,.3,-.13))
    bake("stone",160,2.55,.6,0,27)
    for i in range(18):
        box((-2.55+.3*i,.04,.03*sin(i)),(.29,.26,2.78+.06*cos(i)),[honey,"de995c","e9a560"][i%3])
    for side in [-1,1]:
        box((0,.56,side*1.34),(5.46,.125,.13),wood)
        for j in [-2,-1,0,1,2]:
            shape("cylinder",(j*1.26,.36,side*1.34),(.245,1.18,.245),wood)
            shape("cylinder",(j*1.26,.96,side*1.34),(.29,.088,.29),"ffc077")
            shape("cylinder",(j*1.26,.69,side*1.34),(.274,.088,.274),"ffd999")
    bake("bridge",576,5.7,.15,0,34,16)
def landmarks():
    for sign in [-1,1]:
        x = sign*1.42
        taper((x,1.86,0),(.38,3.72,.38),"db351c",.38,(0,0,sign*.048))
        shape("cylinder",(x+sign*.08,.23,0),(.63,.44,.63),"375265")
        shape("cylinder",(x,3.53,0),(.54,.22,.51),gold)
        for j in range(4):
            box((sign*(2+j*.19),3.87+.04*j*j,0),(.41,.28,.84),"293a53",(0,0,sign*.22*j))
        oval((x*.69,2.22,.1),(.49,.71,.49),"ff6d36")
        for j in [-1,1]:
            shape("cylinder",(x*.69,2.22+j*.32,.1),(.26,.126,.26),dark)
    box((0,3.85,0),(4.3,.34,.85),"26314a")
    box((0,3.56,0),(4.86,.23,.41),"e13517")
    box((0,2.8,0),(4.21,.18,.23),"de3419")
    box((0,3.16,.16),(.6,.95,.23),dark)
    oval((0,3.17,.29),(.36,.48,.05),gold)
    bake("gate",512,6.6,2.08)
    for name in ["tower","mill"]:
        for i in range(6):
            r = 2.36-i*.176
            taper((0,.42+i*.83,0),(r,.84,r),red if i%2==0 and name=="tower" else milk,.5-.088/r)
        box((0,.62,1.08),(.74,1.24,.25),wood)
        oval((0,1.19,1.09),(.73,.68,.22),wood)
        oval((.18,.63,1.24),(.113,.11,.12),gold)
        for j in [2.1,3.8]:
            oval((0,j,1.12-j*.092),(.51,.55,.19),dark)
            oval((0,j,1.15-j*.092),(.434,.475,.19),"8fd9ed")
        shape("cylinder",(0,5,0),(2.28,.22,2.28),dark)
        shape("cylinder",(0,5.54,0),(1.53,1.05,1.53),"ffe1a0")
        for i in range(8):
            t = i*pi/4
            box((.81*sin(t),5.57,.81*cos(t)),(.116,1,.116),wood)
        taper((0,6.64,0),(2.31,1.34,2.31),red)
        oval((0,7.32,0),(.29,.32,.29),gold)
        bake(name,528,8.36,3.47,-.08,22)
    for i in range(4):
        t = i*pi/2
        box((sin(t)*1.48,cos(t)*1.48,0),(.132,3,.22),wood,(0,0,-t))
        box((sin(t)*1.85+.31*cos(t),cos(t)*1.85-.31*sin(t),0),(.54,2.11,.088),milk,(0,0,-t))
        for j in [1,2,2.7]:
            box((sin(t)*j+.31*cos(t),cos(t)*j-.31*sin(t),.06),(.62,.075,.055),honey,(0,0,-t))
    oval((0,0,.1),(.67,.67,.46),gold)
    bake("sails",368,6.46,0,0,0)
    for i in [-1,1]:
        box((i*.98,1.41,0),(.14,3.48,3),"fa9241",(0,0,i*.59))
        box((i*.98,1.41,1.5),(.15,4.09,.15),wood,(0,0,i*.59))
    for j in range(18):
        box((0,j*.15,.96),(3.85-j*.212,.18,.2),"803d27")
    box((0,.07,0),(4.24,.2,3.25),honey)
    bake("tent",400,5.3,1.32,-.23)
    box((0,2,0),(.11,4,.11),wood)
    for i in range(21):
        w = .084*(21-i)
        box((w*.5+.12,1+i*.14,0),(w,.15,.1),milk)
        box((-w*.37-.1,1+i*.125,0),(w*.74,.15,.12),"ff6953")
    oval((0,.55,0),(4.6,1.21,2.18),wood)
    oval((0,.83,0),(4.55,.86,2.16),honey)
    for i in [-1,0,1]:
        oval((i*.9,.67,.99),(.24,.24,.15),milk)
    bake("boat",404,5.32,1.8,-.21,21)


def collectibles():
    oval((-.17,0,0),(2.21,1.56,1.12),gold)
    for i in [-1,1]:
        oval((1.02,i*.29,0),(.59,1.15,.46),gold,(0,0,-i*.54))
    oval((-.69,.15,.47),(.24,.27,.13),dark)
    oval((-.21,-.43,.43),(.84,.46,.39),"ff9024",(0,.18,-.35))
    bake("fish",160,3.15,0,0,9,24)
    oval((0,.45,0),(1.55,1.53,1.55),"30c2cc")
    box((0,-.76,0),(.41,1.1,.06),red,(0,0,.19))
    oval((0,1.21,0),(.29,.27,.25),gold)
    bake("bell",192,3.13,0,0,12)
    for j in range(4):
        for k in range(7):
            theta = (k+j*.5)*2*pi/7
            r = .49-.06*abs(j-2)
            oval((r*sin(theta),-.66+.43*j,r*cos(theta)),(.54,.81,.57),[wood,honey][j%2])
    oval((.27,1,.13),(.93,.35,.4),"9fd931",(0,0,.41))
    bake("cone",192,2.82,0)
    for i in range(-4,5):
        oval((i*.21,0,0),(.41,2-.06*abs(i),.44),["ffa892","ffdbc1"][i%2],(0,0,-i*.167))
    oval((0,-.88,0),(1.27,.48,.44),"f58477")
    bake("shell",192,2.94,0,0,14)
    for i in [-1,0,1]:
        taper((i*.56,.28,0),(.83,.97,.93),gold,.03,(0,0,-i*.27))
        oval((i*.69,.76,0),(.24,.25,.24),gold)
    box((0,-.19,0),(1.98,.36,.73),gold)
    oval((0,-.12,.4),(.34,.34,.34),red)
    bake("crown",160,2.58,.22,0,13)


def adventure_models():
    def export(name, head=False):
        if head:
            for i, part in enumerate(parts):
                part["id"] = f"head{i}"
        bake(name, 0, 0, 0)

    for winged in (False, True):
        cloth = "3378db" if winged else red
        oval((0, 1.95, -.42), (1.22, .91, 1.03), cloth)
        oval((0, 2.08, -.58), (1.16, .69, .91), gold)
        oval((0, 2.12, -.57), (1.13, .68, .91), cloth)
        box((0, 1.99, -1.035), (.29, .26, .07), gold)
        box((0, 1.99, -1.08), (.15, .14, .05), wood)
        for side in [-1, 1]:
            oval((side*.55, 1.62, -.32), (.19, .84, .18), wood, (.16, 0, side*.12))
            if winged:
                for j in range(3):
                    oval((side*(.68+.09*j), 1.88+.17*j, -.45), (.72, .20, .24), milk, (0, 0, side*(.19+.21*j)))
            else:
                taper((side*.35, 2.36, -.47), (.38, .39, .32), cloth, .04, (0, 0, -side*.35))
        export("wings" if winged else "pack")

    for jade in (False, True):
        gem = "12cc99" if jade else gold
        oval((0, 1.32, 1.59), (.52, .56, .44), gold)
        oval((0, 1.32, 1.69), (.46, .49, .39), gem)
        oval((0, 1.04, 1.67), (.17, .17, .17), milk if jade else honey)
        for side in [-1, 1]:
            oval((side*.26, 1.55, 1.6), (.47, .25, .2), teal if jade else red, (0, 0, .36*side))
        export("jade" if jade else "chime")

    for i in range(8):
        a = i*pi/4
        taper((.39*sin(a), 3+.05*cos(2*a), 1.25+.38*cos(a)), (.36, .44, .36), gold)
        oval((.39*sin(a), 3.21+.05*cos(2*a), 1.25+.38*cos(a)), (.094, .094, .094), gold)
    taper((0, 2.86, 1.25), (.98, .21, .95), gold, .47)
    oval((0, 2.98, 1.69), (.27, .27, .20), red)
    export("tiara", True)
    oval((.07, 2.84, 1.27), (1.42, .41, 1.18), "77ad38", (0, 0, -.19))
    oval((.04, 3.04, 1.25), (.12, .26, .16), "568f44", (0, 0, -.49))
    for i in range(6):
        a = i*pi/3
        oval((.31+.115*sin(a), 2.87+.115*cos(a), 1.77), (.17, .17, .13), milk)
    oval((.31, 2.87, 1.84), (.16, .16, .10), gold)
    export("beret", True)

    for i in range(8):
        a = i*pi/4
        oval((.44*sin(a), .44, .44*cos(a)), (.92, .98, .88), ["509954", "89c938"][i%2])
        for j in range(2):
            oval((.78*sin(a), .72+.26*j, .78*cos(a)), (.26, .27, .26), "ea3540")
    export("bush")
    for j in range(8):
        box((0, .11, .5*j), (1.66, .19, .47), [honey,wood][j%2])
    for i in [-1, 1]:
        for j in [0, 3.3]:
            taper((i*.86, .08, j), (.22, 1.46, .22), wood, .5)
            oval((i*.86, .78, j), (.28, .12, .28), honey)
    export("pier")
    for j in range(8):
        a = j*pi/4
        oval((.71*sin(a), .18, .71*cos(a)), (.56, .47, .54), "958986")
        taper((.34*sin(a), .36, .34*cos(a)), (.46, .74, .44), gold if j%2 else red)
    for side in [-1,1]:
        taper((side*.86, .75, 0), (.14, 1.65, .14), wood, .42, (0, 0, .15*side))
    box((0, 1.43, 0), (2.06, .12, .12), wood)
    box((0, 1.21, 0), (.05, .39, .05), dark)
    oval((0, .91, 0), (1.08, .61, 1.08), dark)
    taper((0, 1.08, 0), (1.04, .11, 1.04), honey, .5)
    export("stove")
    for y, r, col in [(-.23, 3.8, wood), (-.135, 3.83, gold), (-.065, 3.71, teal), (-.012, 3.49, "e3bf7b")]:
        taper((0, y, 0), (r, .09, r), col, .5)
    export("plinth")


if __name__ == "__main__":
    if "adventure" in sys.argv:
        sys.argv.append("models")
        adventure_models()
        sys.exit(0)
    if "models" in sys.argv:
        cat(0, 0)
        if "kitten" in sys.argv:
            sys.exit(0)
        for i in range(1, 4):
            cat(i, 0)
        cottage()
        small_props()
        landmarks()
        collectibles()
        sys.exit(0)
    if "icon" in sys.argv:
        cat(0,0,icon=True)
    if "village" in sys.argv:
        tree(0,1)
        tree(0,2)
        cottage()
        small_props()
        for style in range(7):
            tree(style)
    if "cats" in sys.argv:
        sheet("walk",[cat(0,h,i) for h in range(8) for i in range(9)],"9x8")
        sheet("friends",[cat(i,0) for i in range(1,4)],"3x1")
    if "landmarks" in sys.argv:
        landmarks()
        collectibles()
    if "garden" in sys.argv:
        for j in range(4):
            rng = random.Random(j)
            for i in range(20):
                t = i*2.41
                x,z = rng.uniform(-1.24,1.24),rng.uniform(-.63,.63)
                oval((x,.37,z),(.39, rng.uniform(.68,1.59), .38),
                     ["478e33","84b92b","609826","9ac93d"][i%4],(cos(t)*.94,0,sin(t)*.92))
            for i in range(6):
                x,y,z = rng.uniform(-1.16,1.16),rng.uniform(.83,1.21),rng.uniform(-.47,.42)
                shape("cylinder",(x,y*.5,z),(.044,y,.044),"4a8f31")
                for k in range(5):
                    t = k*pi*2/5
                    oval((x+.164*sin(t),y+.113*cos(t),z-.132*cos(t)),(.233,.206,.202),
                         [milk,"ff817b","ffd223","b7a0fd"][j])
                oval((x,y+.074,z+.09),(.18,.18,.18),gold)
            bake(f"garden{j}",160,4.3,.57,0,28,12)
