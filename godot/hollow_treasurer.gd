extends RefCounted

const Carving := preload("res://wild_carving.gd")
const GOLD := "eeb24f"
const LEAD := "423c43"
const HONEY := "ab632b"
const GLOW := "fcdf89"
static var parts := {}
var trunk: Node3D
var crown: Node3D
var arms: Array[Node3D] = []
var recount := false
var phase := 0.
var exposed := 0.
var collapse := 0.


static func bell(c: Carving, p: Vector3) -> void:
	c.beam(p+Vector3.DOWN*.078,p+Vector3.UP*.261,.056,LEAD)
	c.beam(p+Vector3.DOWN*.131,p+Vector3.DOWN*.04,.097,HONEY)
	c.beam(p,p+Vector3.UP*.061,.531,GLOW,-1.,16)
	c.beam(p+Vector3.UP*.061,p+Vector3.UP*.174,.498,GOLD,.367,16)
	c.beam(p+Vector3.UP*.168,p+Vector3.UP*.541,.367,GOLD,.286,16)
	c.beam(p+Vector3.UP*.482,p+Vector3.UP*.533,.312,HONEY,-1.,16)
	c.beam(p+Vector3.UP*.537,p+Vector3.UP*.631,.292,GLOW,.126,16)
	c.beam(p+Vector3.UP*.623,p+Vector3.UP*.749,.093,LEAD)
	for i in 8:
		var n := Vector3.BACK.rotated(Vector3.UP,TAU*i/8.)
		c.beam(p+n*.365+Vector3.UP*.187,p+n*.294+Vector3.UP*.463,.027,GLOW)


func fit(rig: Node3D) -> void:
	if parts.is_empty():
		var mat := StandardMaterial3D.new()
		mat.vertex_color_use_as_albedo = true
		mat.metallic = .58
		mat.roughness = .291
		for id in ["Beast","Fronds","PalpL","PalpR"]:
			var c := Carving.new(id)
			match id:
				"Beast":
					c.beam(Vector3.DOWN*.568,Vector3.DOWN*.412,.433,LEAD,.311,12)
					c.beam(Vector3.DOWN*.463,Vector3.UP*.301,.274,HONEY,.227,12)
					for j in 6:
						var n := Vector3.RIGHT.rotated(Vector3.UP,j*TAU/6.)
						c.beam(n*.306+Vector3.DOWN*.345,n*.38+Vector3.UP*.191,.062,GOLD)
					c.beam(Vector3.UP*.279,Vector3.UP*.937,.111,LEAD)
					for j in 6:
						c.beam(Vector3.UP*(.315+j*.073),Vector3.UP*(.358+j*.073),.182,"5fe3ef")
				"Fronds":
					bell(c,Vector3.ZERO)
					c.slab(Vector3(0,.31,.339),Vector3(.371,.093,.094),LEAD)
					for x in [-.097,.097]:
						c.slab(Vector3(x,.311,.399),Vector3(.073,.035,.029),"5fe3ef")
				_:
					var s := -1. if id=="PalpL" else 1.
					c.beam(Vector3.ZERO,Vector3(s*.347,.109,0),.108,GOLD,.144,9)
					c.beam(Vector3(s*.347,.109,0),Vector3(s*.488,-.267,.212),.072,LEAD)
					c.beam(Vector3(s*.488,-.367,.212),Vector3(s*.488,-.201,.212),.171,GLOW,.091,9)
					c.beam(Vector3(s*.488,-.322,.12),Vector3(s*.488,-.322,.487),.108,HONEY)
					c.beam(Vector3(s*.488,-.322,.431),Vector3(s*.488,-.322,.506),.134,GOLD)
			var mesh := c.finish()
			mesh.surface_set_material(0,mat)
			parts[id] = mesh
	trunk = rig.find_child("Beast",true,false)
	crown = rig.find_child("Fronds",true,false)
	for id in parts:
		var node := rig.find_child(id,true,false) as MeshInstance3D
		node.mesh = parts[id]
		if id.begins_with("Palp"):
			node.position = Vector3(-.242 if id=="PalpL" else .242,.072,0)
			arms.append(node)
	_pose(.0,.0,.0)


func advance(_travel: Vector3,dt: float,hit: float,flinch: float) -> void:
	phase+=dt*(6.21 if recount else 2.271)
	collapse = 0.
	exposed = move_toward(exposed,float(recount),dt*3.7)
	_pose(hit,flinch,0.)


func _pose(hit: float,flinch: float,falling: float) -> void:
	trunk.position = Vector3(0,.671+.023*cos(phase)-.236*falling,.168*hit-.062*flinch)
	trunk.rotation = Vector3(.119*hit,.14*sin(phase),falling*1.359)
	crown.position = Vector3.UP*(.226+.598*exposed-.124*falling)
	crown.rotation.y = -.12*sin(phase)+exposed*.593*cos(phase)
	for i in 2:
		var s := -1. if i==0 else 1.
		arms[i].rotation = Vector3(s*.238*cos(phase)-.879*hit,0,s*(.391*exposed-.141+.377*flinch))


func fall(actor: Node3D,dt: float) -> bool:
	collapse = minf(.77 if actor.loot_id!="" else 1.,collapse+dt)
	exposed = move_toward(exposed,0.,dt*4.)
	_pose(0.,0.,smoothstep(.0,.732,collapse))
	actor.loot_lift = .928
	return collapse>=1.
