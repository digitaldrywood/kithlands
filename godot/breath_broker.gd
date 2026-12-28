extends RefCounted

const Carving := preload("res://wild_carving.gd")
const INK := "203342"
const SCALE := "397976"
const PEARL := "b4e1cc"
const BRINE := "66ead7"
const FANG := "ffe2ab"
static var parts := {}
var gills := false
var head: Node3D
var collar: Node3D
var fins: Array[Node3D] = []
var spine: Array[Node3D] = []
var phase := 0.
var opening := 0.
var collapse := 0.


func fit(rig: Node3D) -> void:
	if parts.is_empty():
		var mat := StandardMaterial3D.new()
		mat.vertex_color_use_as_albedo = true
		mat.roughness = .29
		for id in ["Beast","Fronds","PalpL","PalpR","Link"]:
			var c := Carving.new(id)
			match id:
				"Beast":
					c.beam(Vector3.BACK*-.32,Vector3.BACK*.116,.256,SCALE,.367,12)
					c.beam(Vector3.BACK*.116,Vector3.BACK*.465,.368,INK,.296,12)
					c.beam(Vector3.BACK*.452,Vector3.BACK*.492,.316,BRINE,.329,14)
					c.beam(Vector3.BACK*.486,Vector3.BACK*.511,.266,INK,.269,14)
					for i in 14:
						var n := Vector3.UP.rotated(Vector3.BACK,i*TAU/14.)
						c.beam(n*.263+Vector3.BACK*.494,n*.131+Vector3.BACK*.551,.033,FANG,.001)
					for s in [-1.,1.]:
						c.beam(Vector3(.219*s,.194,.223),Vector3(.272*s,.256,.286),.093,FANG,.063)
						c.beam(Vector3(.272*s,.256,.286),Vector3(.279*s,.269,.317),.042,INK)
						c.beam(Vector3(.167*s,.223,-.119),Vector3(.359*s,.489,-.511),.082,SCALE,.016)
				"Fronds":
					for j in 3:
						var z := -.266+j*.092
						c.beam(Vector3.BACK*z,Vector3.BACK*(z+.059),.392,"ff9168",.368,12)
				"Link":
					c.beam(Vector3.BACK*-.188,Vector3.BACK*.188,.214,SCALE,.254,10)
					c.beam(Vector3.BACK*-.134,Vector3.BACK*-.094,.231,PEARL,.242,10)
					c.beam(Vector3.UP*.142,Vector3(0,.427,-.191),.085,INK,.011)
				_:
					var x := -1. if id=="PalpL" else 1.
					for i in 5:
						c.beam(Vector3.ZERO,Vector3(x*(.376+i*.061),.173-.072*i,-.293+i*.065),.077,BRINE if i==4 else SCALE,.013)
			var mesh := c.finish()
			mesh.surface_set_material(0,mat)
			parts[id] = mesh
	head = rig.find_child("Beast",true,false)
	for key in ["Beast","Fronds","PalpL","PalpR"]:
		var part := rig.find_child(key,true,false) as MeshInstance3D
		part.mesh = parts[key]
		if key=="Fronds":
			part.position = Vector3.ZERO
			collar = part
		elif key!="Beast":
			part.position = Vector3(-.228 if key=="PalpL" else .228,-.063,-.115)
			fins.append(part)
	for i in 10:
		var link := MeshInstance3D.new()
		link.mesh = parts.Link
		rig.add_child(link)
		spine.append(link)
	advance(Vector3.ZERO,0.,0.,0.)


func advance(_travel: Vector3,dt: float,hit: float,flinch: float) -> void:
	collapse = 0.
	phase += dt*(2.3 if gills else 3.8)
	opening = move_toward(opening,float(gills),dt*3.7)
	_pose(hit,flinch,0.)


func _pose(hit: float,flinch: float,falling: float) -> void:
	var sway := sin(phase)
	var lift := 1.-falling
	head.position = Vector3(.167*sway,.312+(.659+.082*sin(phase*.74)-opening*.217)*lift,.274+hit*.441-flinch*.182)
	head.rotation = Vector3(.163*hit-.083*sway,.217*sway,.161*flinch+falling*1.44)
	collar.scale = Vector3.ONE*(.686+.36*opening)
	for i in 2:
		fins[i].rotation.z = (.231*sway+.346*opening)*(1. if i==0 else -1.)
	var point := head.position-head.basis.z*.246
	for i in spine.size():
		var t := i*.1
		var r := 1.-.746*t*t
		var arc := .67*sin(phase*.72-i*.54)-t*2.26
		var next := point + Vector3(sin(arc),-.44*lift,-cos(arc)).normalized()*.281
		next.y = maxf(next.y,.217*r)
		spine[i].position = (point+next)*.5
		spine[i].quaternion = Quaternion(Vector3.BACK,next.direction_to(point))
		spine[i].scale = Vector3(r,r,1.)
		point = next


func fall(actor: Node3D,dt: float) -> bool:
	collapse = minf(.77 if actor.loot_id!="" else 1.,collapse+dt)
	opening = move_toward(opening,0.,dt*2.4)
	_pose(0.,0.,smoothstep(.018,.682,collapse))
	actor.loot_lift = .694
	return collapse>=1.
