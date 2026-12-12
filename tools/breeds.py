"""Build the selectable cast with python3 tools/breeds.py, then run go test -tags catart -count=1 -run '^TestBakeCatArt$' ./internal/island"""
from math import pi, sin, cos
from pathlib import Path
import json
import subprocess

from bake import parts, surface, quadruped, oval, taper, kiln, work, milk, gold, whiskers, eye_lens

# Slugs are save IDs. The five shelves are curated looks, including domestic coat patterns.
# ID, display name, base, markings, iris, pattern, head shape, ears, coat and tail.
looks = """
orange 小橘 ff9125 c64a12 a67338 tabby round plain short
british 英国短毛猫 8291a6 616e81 f4a02b solid round small thick
american 美国短毛猫 c2c6ce 363945 91cb6d tabby round plain short
ragdoll 布偶猫 f6ecde 88655c 48b9ff blaze round plain long
siamese 暹罗猫 efcca3 493336 359fff point slim tall sleek
maine 缅因猫 a27852 3b3027 c6c457 tabby broad tuft mane
persian 波斯猫 fff7ed e4d4c3 73c2ff solid flat small mane
exotic 异国短毛猫 fff4dc e88631 e3a645 blaze flat small thick
fold 苏格兰折耳猫 c3c5c5 70707d d89021 bicolor round fold thick
devon 德文卷毛猫 e0a67a 965536 78ce9e curly slim wide curl
bengal 孟加拉猫 e5a149 482e23 96bb51 rosette slim plain sleek
munchkin 曼基康猫 ffe6c5 c66c32 78bc95 bicolor round plain low

norwegian 挪威森林猫 8d877d 35363a 92bd5e tabby slim tuft mane
siberian 西伯利亚猫 c89462 704032 d5d755 tabby broad plain mane
chinchilla 金吉拉猫 eceae4 a6a4aa 40c5ae tipped flat small long
birman 伯曼猫 f1d5b7 634039 4ca5f5 gloves round plain long
ragamuffin 褴褛猫 f7f1e6 696270 74c5a1 patch broad small mane
somali 索马里猫 c86930 613525 9fd678 ticked slim tall long
angora 土耳其安哥拉猫 fffbf5 e8dbc8 5aaefc odd slim tall long
van 土耳其梵猫 fdf6e7 c96133 f0ae39 van broad plain long
balinese 巴厘猫 f5e6cf 69514a 4eabff point slim tall long
himalayan 喜马拉雅猫 e8d8cd 715861 679ef4 point flat small mane
british-long 英国长毛猫 99a3ae 626379 fbad39 solid round small mane
curl 美国卷耳猫 f9e6c9 bd6935 bfd666 bicolor round curl long

russian 俄罗斯蓝猫 7f94af 40516a 51d899 solid slim tall sleek
abyssinian 阿比西尼亚猫 de8032 693222 add34c ticked slim tall sleek
bombay 孟买猫 25232c 120f1a f5a51e solid round plain sleek
burmese 缅甸猫 805041 3d2629 f1cc3c solid round plain short
tonkinese 东奇尼猫 c0916e 5b3935 42d1c0 point plain plain sleek
korat 呵叻猫 6d788f 485567 73ce5c tipped plain tall short
mau 埃及猫 dcd2bc 494442 b9db67 spotted slim tall sleek
ocicat 奥西猫 c58950 5a3827 e4b343 spotted broad plain short
chartreux 沙特尔猫 627081 454052 ff961c solid broad small thick
singapura 新加坡猫 f2d4aa 976746 95c855 ticked petite wide sleek
burmilla 波米拉猫 f6f3ef 90868d 66c378 tipped round plain short
havana 哈瓦那棕猫 633c36 3e2523 66d992 solid slim tall sleek

sphynx 斯芬克斯猫 efb696 9a6864 88cfbb bare slim wide naked
cornish 柯尼斯卷毛猫 fbf2e4 835445 d6b936 patch slim wide curl
selkirk 塞尔凯克卷毛猫 d0b39d 977463 aec65f curly round small curl
oriental 东方短毛猫 d7c0b4 9d766e 66d697 solid slim wide sleek
japanese 日本短尾猫 fbf4df 343342 edb446 calico plain tall bob
manx 马恩猫 837364 40342e cdeb83 tabby round plain none
american-bob 美国短尾猫 cbb092 695044 c0cd63 tabby broad tuft bob
wirehair 美国硬毛猫 e79e61 864322 d7c83c tabby round plain wire
laperm 拉波姆猫 f7dfc7 d9965a aecc66 curly plain tall curl
lykoi 狼猫 625958 d4cbc2 ffc549 wolf slim tall wire
toyger 玩具虎猫 e99436 432318 e1d23d tiger broad small short
snowshoe 雪鞋猫 eee0cd 503533 5dadeb blaze plain tall short

lihua 狸花猫 936b51 302b27 9eca69 tabby plain plain short
ginger 橘白猫 fff4e4 ff8e25 c9973b bicolor plain plain short
tuxedo 奶牛猫 fff7ec 24242c f5c839 blaze plain plain short
calico 三花猫 fff3e6 34303b 90bf53 calico round plain short
tortie 玳瑁猫 3c3034 eb843b f7ac35 tortie plain plain short
white 临清狮子猫 fffcef e1d9d0 62aaff odd round plain mane
black 玄猫 393642 18151c a4e046 solid slim plain short
golden 英短金渐层 f6ba61 a65828 4cd495 tipped round small thick
silver 英短银渐层 e8e7df 9094a1 43caba tipped round small thick
bluewhite 英短蓝白 fcf6e7 63748c f69728 blaze round small thick
flame 红重点布偶 fff6e9 f39755 4ea7f8 gloves round plain long
dilute 淡三花猫 fcf5e7 88939f a2bd5c calico plain plain short
""".splitlines()

def build(cat):
    slug, name, base, mark, eye, pattern, shape, ear, coat = cat
    fluffy = coat in ("mane", "long")
    tabby = pattern in ("tabby", "tiger", "rosette", "spotted")
    point = pattern in ("point", "gloves")
    split = pattern in ("bicolor", "blaze", "calico", "tortie", "patch", "van")
    accent = ("edb27a" if slug == "dilute" else "ed8435") if pattern == "calico" else mark
    chest = milk if tabby or split or fluffy or pattern in ("gloves", "ticked", "tipped") else base
    tail = mark if point or split or pattern=="tipped" else base
    width = {"broad":1.07,"round":1.06,"flat":1.10,"slim":.90,"petite":.91}.get(shape,1)
    scarf = "188a8b" if base[0] in "acdef" else "d84138"
    quadruped(base, mark, scarf)
    for p in parts:
        tag = p["id"]
        color = p["material"].split(".")[0]
        if tag.startswith("tail"):
            n = int(tag[4:])
            if coat=="none" or (coat=="bob" and n>9):
                p["omit"] = True
                continue
            if coat=="bob":
                p["x"] *= .4
                p["y"] += n*.044
            radius = .29 if coat=="naked" else (.42+.31*sin(pi*n/35) if fluffy else .4)
            if coat=="bob":radius=.53
            p.update(scaleX=radius,scaleY=radius+.02,scaleZ=radius)
            color = (mark if (n//4)%2 or n>26 else base) if tabby else tail
        elif tag.startswith(("paw", "lower", "upper")):
            if point and not (pattern=="gloves" and tag.startswith("paw")):
                color = mark if not tag.startswith("upper") else base
            elif tag.startswith("paw"):
                color = chest
        elif color == scarf or color in (gold,"96512d"):
            continue
        elif color==milk:
            color=chest
        elif color==mark and not tabby:
            p["omit"]=True
            continue
        elif color==base:
            p["scaleX"] *= width
        p["material"]=surface(color)
        p["id"]+="fur"
    parts[:]=[p for p in parts if "omit" not in p]

    def fur(pos,size,color,rot=(0,0,0)):
        oval(pos,size,color,rot)
        parts[-1]["id"]="bodyFur"+str(len(parts))

    if tabby or split or pattern in ("wolf","curly","ticked"):
        for j in range(6):
            z=-1.+j*.32
            y=1.31+.56
            if split:
                if pattern=="van" or j%2:continue
                fur((.24*(-1)**j if j==2 else -.15,y-.18,z),(.82,.66,.85),accent if j==2 else mark)
            elif pattern in ("rosette","spotted"):
                for side in [-1,1]:
                    x=side*width*(.43 if j%2 else .27)
                    fur((x,y-(.1 if j%2 else .015),z),(.28,.16,.23),mark)
                    if pattern=="rosette":fur((x,y-(.064 if j%2 else -.024),z),(.14,.14,.118),base)
                    fur((side*.605*width,1.28+(j%2)*.19,z),(.14,.22,.19),mark)
            else:
                fur((0,y-.05,z),(.9 if tabby else .34,.2,.105),mark,(0,.21*(-1)**j,0))
    if fluffy:
        for j in range(11):
            a=j*pi/10
            fur((.57*cos(a),1.35-.24*sin(a),.98+.28*sin(a)),(.4,.68,.42),chest,(0,0,.42*cos(a)))
    start=len(parts)
    face = mark if split and pattern not in ("patch","calico","van","tortie") else base
    # The bridge marking follows the forehead and cheek surfaces without a separate raised patch.
    for pos,size in [((0,0,0),(2.21,1.78,1.67)),((0,-.27,.05),(2.25,1.24,1.61))]:
        fur(pos,size,face)
        if pattern in ("blaze","bicolor"):
            parts[-1]["id"]="blazeFur" if pattern=="blaze" else "bicolorFur"
    chin = chest if not point else mark
    fur((0,-.51,.23),(1.79,.74,1.23),chin)
    if point:
        fur((0,-.13,.37),(1.96,1.39,1.09),mark)
    if pattern in ("calico","van","tortie","patch"):
        fur((-.55,.29,.495),(1.04,1.02,.65),accent,(0,0,.17))
        fur((.66,.16,.45),(.84,1.23,.66),mark,(0,0,.27))
        fur((.78,-.33,.56),(.53,.36,.37),mark)
    if pattern=="tipped":
        fur((0,.45,-.07),(1.99,.94,1.42),mark)
        fur((0,-.22,.29),(1.93,1.22,1.16),milk)
    if pattern=="wolf":
        fur((0,-.1,.44),(1.72,1.18,.91),mark)
    if pattern in ("bare","curly"):
        for j in range(3):
            fur((0,.34+.105*j,.76-.064*j),(.72-.13*j,.04,.08),mark)
    for side in [-1,1]:
        ec = (accent if side<0 else mark) if split or point or pattern=="tipped" else base
        if ear=="fold":
            fur((side*.81,.54,.22),(.84,.46,.71),ec,(.5,0,-side*.42))
            fur((side*.94,.39,.45),(.49,.34,.31),ec)
        elif ear=="curl":
            fur((side*.78,.7,-.04),(.62,.84,.53),ec,(-.12,0,-side*.45))
            fur((side*.9,.93,-.23),(.5,.43,.51),ec)
            oval((side*.78,.75,.14),(.36,.53,.27),"ec968b")
        else:
            h={"wide":1.52,"tall":1.35,"small":.79,"tuft":1.41}.get(ear,1.07)
            w=1.24 if ear=="wide" else .89
            rot=(0,0,-side*(.55 if ear=="wide" else .34))
            taper((side*.77,.28+h*.45,0),(w,h,.68),ec,.048,rot)
            taper((side*.79,.34+h*.42,.16),(w*.62,h*.74,.41),"ed958e",.03,rot)
            if ear=="tuft":
                for k in range(3):
                    taper((side*(.95+.06*k),1.55,-.04),(.125,.57-.095*k,.15),mark,.01,(0,0,-side*.22*k))
        if fluffy or shape=="broad":
            for j in range(3):
                fur((side*(.9-.06*j),-.2-j*.18,.22),(.67,.42,.37),face if j<2 else chin,(0,0,side*(.15-.25*j)))
        if tabby or pattern in ("ticked","tipped","wolf"):
            for j in range(2):
                fur((side*.966,-.02-.19*j,.53),(.31,.085,.14),mark,(side*.21,side*.28,side*.19))
        if pattern in ("rosette","spotted","tortie"):
            for j in range(3):
                fur((side*(.63+j*.12),.31-.065*j,.66-.068*j),(.13,.115,.1),mark)
        iris="fbc238" if pattern=="odd" and side>0 else eye
        eye_lens(side, iris, pattern)
        if not point:oval((side*.765,-.32,.669),(.212,.086,.081),"eb9892")
        muzzle = mark if point and pattern=="point" else chin
        fur((side*.15,-.364,.822),(.44,.295,.25),muzzle)
        for j in range(9):
            t=j/8
            oval((side*.154*t,-.402-.045*sin(pi*t),.956),(.044,.044,.03),"442334")
    if tabby or pattern=="ticked":
        for i in [-1,0,1]:
            fur((i*.232,.63,.51),(.114,.203,.74),mark,(.79,0,-i*.12))
    oval((0,-.32,.967),(.18,.118,.095),"ef9292" if point or slug in ("black","bombay") else "78433e")
    for i,p in enumerate(parts[start:]):
        if p["id"] in ("blazeFur","bicolorFur"):
            tag="Blaze" if p["id"]=="blazeFur" else "Bicolor"
            p["id"]=f"head{tag}{i}fur"
        else:
            p["id"]=f"headEye{i}" if p["id"]=="eye" else f"head{i}"+("fur" if "Fur" in p["id"] else "")
        p["x"]*=width
        p["scaleX"]*=width
        if shape=="flat" and p["posZ"]>.75:
            p["y"]+=.064 if p["y"]<-.28 else -.025
        for key in ("x","y","posZ","scaleX","scaleY","scaleZ"):p[key]*=.805
        y,z=p["y"],p["posZ"]
        p.update(y=2.12+y*cos(-.09)-z*sin(-.09),posZ=1.25+y*sin(-.09)+z*cos(-.09),rotX=p["rotX"]-.09)
    pale = point or slug in ("black","bombay","burmese","havana","lykoi","tortie","tuxedo")
    whiskers(-.09, .805, 2.12, 1.25, width, pale, shape=="flat")

def export():
    target=Path("assets/models/cats")
    target.mkdir(parents=True,exist_ok=True)
    manifest=[]
    for line in looks:
        if not line:continue
        cat=line.split()
        slug, name, *_, coat=cat
        length={"long":1.95,"mane":2.45,"sleek":.55,"naked":0,"wire":1.26,"thick":1.39,"curl":1.77}.get(coat,1)
        manifest.append(dict(id=slug,name=name,fur=length))
        if slug=="orange":continue
        build(cat)
        path=work/f"{slug}.scene.yaml"
        path.write_text(json.dumps(dict(version=4,name=slug,layers=[dict(name="world",objects=parts)])))
        subprocess.run([kiln,"export","-o",str(target/f"{slug}.glb"),str(path)],check=True,timeout=30)
        parts.clear()
    Path("assets/models/cats.json").write_text(json.dumps(manifest,ensure_ascii=False,indent=2)+"\n")

if __name__=="__main__":
    export()
