"""Build Old Mill actors. Run blender -b -t 2 --factory-startup -P art/actors.py."""
from math import sin, cos, tau
from pathlib import Path

import bpy
from mathutils import Vector

ASSETS = Path(__file__).resolve().parents[1] / "godot" / "assets"
bpy.ops.wm.read_factory_settings(use_empty=True)


def pigment(name, hex_color, metal=0, glow=0):
    mat = bpy.data.materials.new(name)
    color = [pow(value / 255, 2.2) for value in bytes.fromhex(hex_color)] + [1]
    mat.diffuse_color = color
    mat.use_nodes = True
    shader = mat.node_tree.nodes["Principled BSDF"].inputs
    shader["Base Color"].default_value = color
    shader["Metallic"].default_value = metal
    shader["Roughness"].default_value = 0.56
    if glow:
        shader["Emission Color"].default_value = color
        shader["Emission Strength"].default_value = glow
    return mat


blue = pigment("Lapis", "235cd7")
sky = pigment("Azure", "429dfa")
ink = pigment("Twilight", "20284c")
navy = pigment("Indigo", "182f82")
dark = pigment("Shadow", "0d122b")
brass = pigment("Antique gold", "cb792b", .25)
gold = pigment("Honey gold", "ffca55", .2)
linen = pigment("Linen", "fff2c8")
hide = pigment("Chestnut", "7d3831")
leather = pigment("Suede", "432636")
steel = pigment("Steel", "546785", .4)
opal = pigment("Opal", "66fffb", glow=1.6)
ember = pigment("Flame", "ff563c", glow=.2)
purple = pigment("Thistle", "513579")
violet = pigment("Lavender", "945292")
web = pigment("Burgundy", "992f60")
rose = pigment("Peony", "e95a6b")
eyes = pigment("Fireflies", "ffd02a", glow=2)


# Draft in Godot axes. Mesh pieces are merged per articulated pivot.
def xyz(p):
    return Vector((p[0], -p[2], p[1]))


class Part:
    def __init__(self, name, pivot, parent=None):
        self.name = name
        self.pivot = xyz(pivot)
        self.parent = parent
        self.verts, self.faces, self.colors = [], [], []
        parts.append(self)

    def face(self, color, *points):
        start = len(self.verts)
        self.verts.extend(xyz(p) - self.pivot for p in points)
        self.faces.append(tuple(range(start, start + len(points))))
        self.colors.append(color)

    def build(self):
        mesh = bpy.data.meshes.new(self.name)
        mesh.from_pydata(self.verts, [], self.faces)
        palette = list(dict.fromkeys(self.colors))
        for mat in palette:
            mesh.materials.append(mat)
        for poly, mat in zip(mesh.polygons, self.colors):
            poly.material_index = palette.index(mat)
        self.obj = bpy.data.objects.new(self.name, mesh)
        bpy.context.collection.objects.link(self.obj)
        self.obj.location = self.pivot
        if self.parent:
            self.obj.parent = self.parent.obj
            self.obj.location -= self.parent.pivot

    def rings(self, mat, *rows, n=10):
        prev = None
        for j, (x, y, z, w, d) in enumerate(rows):
            ring = [(x + w*sin(tau*i/n), y, z + d*cos(tau*i/n)) for i in range(n)]
            col = mat[j-1] if isinstance(mat, list) else mat
            if prev:
                for i in range(n):
                    self.face(col, prev[i-1], prev[i], ring[i], ring[i-1])
            else:
                self.face(mat[0] if isinstance(mat, list) else mat, *reversed(ring))
            prev = ring
        self.face(col, *prev)

    def oval(self, mat, x, y, z, w, h, d, n=10):
        self.rings(mat, *((x, y+h*a, z, w*b, d*b) for a,b in
                          [(-.96,.28),(-.57,.82),(0,1),(.57,.82),(.96,.28)]), n=n)

    def rod(self, mat, a, b, width, tip=None):
        axis = (Vector(b) - Vector(a)).normalized()
        u = axis.orthogonal().normalized()
        v = axis.cross(u)
        offsets = [cos(tau*i/6)*u + sin(tau*i/6)*v for i in range(6)]
        end = tip if tip is not None else width
        p = [Vector(a)+width*o for o in offsets]
        q = [Vector(b)+end*o for o in offsets]
        for i in range(6):
            self.face(mat, p[i-1], p[i], q[i], q[i-1])
        self.face(mat, *reversed(p))
        self.face(mat, *q)


def export(name):
    for part in parts:
        part.build()
    bpy.ops.export_scene.gltf(filepath=str(ASSETS / (name+".glb")), export_format='GLB',
                              export_animations=False, export_yup=True)
    bpy.ops.object.select_all(action='SELECT')
    bpy.ops.object.delete()
    parts.clear()


parts = []
h = Part("Traveler", (0,0,0))
h.rings([gold,navy,blue,blue], (0,.43,0,.265,.18), (0,.46,0,.27,.185),
        (0,.65,0,.19,.135), (0,.91,0,.26,.16), (0,1.05,0,.18,.12))
h.rings(leather, (0,.615,0,.221,.16), (0,.71,0,.224,.162))
h.oval(gold,0,.66,.163,.084,.066,.025,6)
h.oval(brass,0,.66,.18,.053,.04,.02,6)
h.oval(hide,-.194,.62,.126,.086,.09,.052,8)
h.oval(gold,-.194,.62,.178,.02,.02,.012,6)
for s in (-1,1):
    h.rod(gold,(s*.06,.713,.16),(s*.17,.949,.138),.017)
    leg = Part("BootL" if s<0 else "BootR", (s*.117,.52,0),h)
    x = s*.122
    leg.rod(ink,(x,.21,0),(x,.54,0),.098)
    leg.rings([dark,leather,hide,brass,leather], (x,0,.04,.109,.156),
              (x,.049,.04,.112,.162), (x,.128,.04,.104,.155),
              (x,.195,0,.083,.092), (x,.222,0,.102,.105), (x,.29,0,.114,.112), n=8)
    leg.oval(steel,x,.288,.087,.078,.091,.035,6)
    arm = Part("GloveL" if s<0 else "GloveR", (s*.275,.949,0),h)
    arm.rod(navy,(s*.258,.94,0),(s*.354,.684,.03),.097,.083)
    arm.rings([brass,gold,steel,ink],(s*.305,.85,0,.14,.15),
              (s*.305,.876,0,.163,.171),(s*.305,.917,0,.16,.177),
              (s*.292,1.023,0,.126,.14),(s*.28,1.056,0,.066,.085),n=8)
    arm.rod(hide,(s*.343,.748,.02),(s*.364,.618,.117),.095,.082)
    arm.rod(gold,(s*.359,.67,.078),(s*.369,.634,.11),.096)
    arm.oval(leather,s*.371,.602,.14,.092,.105,.096,8)
    arm.oval(brass,s*.32,.631,.182,.043,.05,.043,6)

cape = Part("Mantle", (0,1,-.12),h)
cape.rings([gold,navy,blue], (0,.268,-.397,.399,.07),
           (0,.31,-.39,.413,.077), (0,.38,-.365,.394,.078), (0,1.035,-.13,.23,.068))
for s in (-1,1):
    cape.rod(sky,(s*.177,.99,-.178),(s*.31,.378,-.413),.02)
    cape.rod(gold,(0,.53,-.445),(s*.11,.665,-.376),.018)
    cape.rod(gold,(0,.808,-.309),(s*.11,.665,-.376),.018)
cape.oval(opal,0,.665,-.384,.041,.064,.021,6)
h.oval(ember,0,1.013,.025,.298,.11,.238)
h.oval(gold,0,.964,.237,.088,.095,.036,6)
h.oval(opal,0,.969,.265,.054,.061,.029,6)
head = Part("Cowl",(0,1.08,0),h)
head.rings([navy,blue,blue,sky,blue], (0,1.046,0,.254,.202),
           (0,1.146,0,.341,.29), (0,1.368,-.005,.344,.298),
           (0,1.512,-.06,.276,.246), (0,1.609,-.122,.156,.157),
           (0,1.638,-.233,.045,.047),n=12)
head.oval(gold,0,1.283,.184,.301,.253,.154,12)
head.oval(dark,0,1.266,.206,.275,.221,.153,12)
for s in (-1,1):
    head.oval(opal,s*.102,1.277,.347,.033,.063,.02,8)
    head.rod(brass,(0,1.425,.34),(s*.215,1.462,.267),.032,.012)
head.oval(gold,0,1.463,.314,.072,.096,.042,6)
head.oval(opal,0,1.462,.345,.041,.056,.02,6)
head.rod(brass,(-.259,1.334,.15),(-.398,1.634,-.175),.025,.006)
head.rod(ember,(-.297,1.424,.062),(-.365,1.568,-.119),.033,.077)
head.rod(gold,(-.365,1.568,-.119),(-.411,1.667,-.277),.077,.004)
export("hero")

bat = Part("Flitter",(0,0,0))
bat.oval(ink,0,1.022,0,.228,.31,.219)
bat.oval(violet,0,1.028,.088,.191,.258,.188)
bat.oval(purple,0,1.216,.061,.33,.26,.271,12)
bat.oval(dark,0,1.194,.203,.277,.158,.144,12)
bat.oval(rose,0,1.168,.36,.067,.043,.042,6)
for s in (-1,1):
    bat.oval(eyes,s*.122,1.233,.332,.054,.057,.024,8)
    bat.rod(purple,(s*.214,1.336,.016),(s*.408,1.714,-.059),.158,.004)
    bat.rod(rose,(s*.227,1.39,.093),(s*.383,1.662,.004),.08,.004)
    bat.rod(linen,(s*.081,1.122,.311),(s*.073,1.032,.324),.032,.003)
    bat.rod(ink,(s*.128,.884,0),(s*.132,.74,.078),.049,.017)
    wing = Part("WingL" if s<0 else "WingR", (s*.174,1.087,0),bat)
    wrist = (s*.665,1.483,.083)
    edge = [(s*x,y,z) for x,y,z in [(.15,1.107,0),(.185,.89,0),(.325,1.03,-.07),
            (.458,1.024,-.169),(.602,.878,-.261),(.692,1.099,-.22),
            (.857,1.17,-.199),(1.018,1.128,-.218),(1.046,1.315,-.096),(1.235,1.478,-.105)]]
    for i in range(1,len(edge)):
        wing.face(web if i%2 else violet, wrist, edge[i-1], edge[i])
    for i in (0,4,7,9):
        wing.rod(purple,wrist,edge[i],.062 if i==0 else .046,.024 if i==0 else .006)
    wing.rod(linen,wrist,(s*.688,1.618,.06),.044,.005)
export("bat")
