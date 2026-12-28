extends Node3D

const Carving := preload("res://wild_carving.gd")
const FIR := "563627"
const BRONZE := "ca8547"
const GOLD := "f3be63"
const AQUA := "2b827b"
const LOADS := {"roost_oats": 1, "roost_wool": 2, "roost_fish": 4}
var bounds := {}
var scales := {}
var lids := {}
var posts := {}
var basket: MeshInstance3D
var marten: MeshInstance3D
var latch: MeshInstance3D
var legs := []


func _part(parent: Node3D, c: Carving, mat: Material) -> MeshInstance3D:
	var mesh := MeshInstance3D.new()
	parent.add_child(mesh)
	mesh.mesh = c.finish()
	mesh.material_override = mat
	mesh.visibility_range_end = 44.
	return mesh


func _frame(c: Carving, h: float) -> void:
	for x in [-.59,.59]:
		c.slab(Vector3(x,h*.5,0), Vector3(.13,h,.19), FIR)
		c.slab(Vector3(x,.12,0), Vector3(.31,.24,.5), "697378")
	c.slab(Vector3.UP*h, Vector3(1.53,.19,.23), BRONZE)


func _creel(c: Carving, base: float) -> void:
	for i in 6:
		c.beam(Vector3.UP*(base+i*.08), Vector3.UP*(base+.076+i*.08), .32+i*.027, GOLD if i%2 else BRONZE, .346+i*.027, 13)


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var c := Carving.new(id)
	var anchor := Node3D.new()
	add_child(anchor)
	anchor.position = Vector3(site.x,0.,site.z)
	if id in LOADS:
		_frame(c,.71)
		c.slab(Vector3.UP*.72,Vector3(1.76,.12,1.08),FIR)
		_creel(c,.8)
		var lid := Carving.new(id)
		lid.beam(Vector3.UP*1.28,Vector3.UP*1.37,.5,BRONZE,.48,13)
		lid.slab(Vector3.UP*1.39,Vector3(.085,.04,.96),"ae4037")
		lids[id] = _part(anchor,lid,mat)
		var beam := Carving.new(id)
		beam.slab(Vector3.ZERO,Vector3(.61,.058,.055),GOLD)
		for x in [-.26,.26]:
			beam.beam(Vector3(x,0,0),Vector3(x,-.18,0),.016,GOLD)
			beam.beam(Vector3(x,-.23,0),Vector3(x,-.18,0),.056,GOLD,.13)
		var stand := Vector3(-.61,1.27,.38)
		c.beam(stand-Vector3.UP*.5,stand,.034,BRONZE)
		scales[id] = _part(anchor,beam,mat)
		scales[id].position = stand
		for x in [-.82,.82]:
			c.beam(Vector3(x,.73,-.39),Vector3(x,2.27,-.39),.057,FIR)
		for i in 7:
			var tint: String = {"roost_fish":AQUA,"roost_oats":"963e31","roost_wool":"685787"}[id]
			c.slab(Vector3(.31*(i-3),2.17,0.),Vector3(.31,.09,1.62),tint if i%2 else "efe0b5",0.,.21)
		if id == "roost_fish":
			var pin := Carving.new(id)
			pin.slab(Vector3(0,1.23,.47),Vector3(.15,.32,.07),GOLD)
			latch = _part(anchor,pin,mat)
	elif id in ["roost_east","roost_west"]:
		posts[id.trim_prefix("roost_")] = anchor
		_frame(c,2.14)
		c.beam(Vector3.UP*1.34,Vector3.UP*2.09,.048,FIR)
		c.beam(Vector3.UP*1.19,Vector3.UP*1.76,.36,BRONZE,.19,14)
		c.beam(Vector3.UP*1.15,Vector3.UP*1.24,.44,GOLD,.39,14)
		c.beam(Vector3.UP*.98,Vector3.UP*1.18,.093,"444556")
		c.slab(Vector3(.58,1.42,.11),Vector3(.24,.82,.038),AQUA if id=="roost_east" else "b14738")
	elif id == "roost_decoy":
		_frame(c,2.38)
		var bait := Carving.new(id)
		_creel(bait,.82)
		for x in [-.36,.36]:
			bait.beam(Vector3(x,1.28,0),Vector3.UP*2.34,.03,GOLD)
		bait.beam(Vector3(-.21,.84,.4),Vector3(.28,.79,.45),.11,"91bfc3",.031)
		basket = _part(anchor,bait,mat)
		_make_marten(mat)
	elif id == "roost_ledger":
		_frame(c,.96)
		c.slab(Vector3.UP*.99,Vector3(1.54,.09,.89),FIR)
		for x in [-.23,.23]:
			c.slab(Vector3(x,1.086,0),Vector3(.44,.12,.67),"e8d5af")
			for i in 6:
				c.slab(Vector3(x,1.15,.07*(i-3)),Vector3(.29,.01,.017),FIR)
	elif id == "roost_glass":
		for n in 3:
			c.beam(Vector3.RIGHT.rotated(Vector3.UP,n*TAU/3.)*.63,Vector3.UP*1.31,.054,FIR)
		var eye := Vector3(0,1.37,-.57)
		var end := Vector3(.14,1.69,.68)
		c.beam(eye,end,.11,BRONZE,.24,14)
		c.beam(end,end+Vector3.BACK*.05,.2,AQUA,.2,14)
	else:
		_frame(c,2.)
		if id == "roost_wheel":
			var hub := Vector3(0,1.16,.21)
			for n in 10:
				var edge := Vector3.UP.rotated(Vector3.BACK,n*TAU/10.)*.59
				c.beam(hub,hub+edge,.039,BRONZE)
				c.beam(hub+edge,hub+edge.rotated(Vector3.BACK,TAU/10.),.083,FIR)
		else:
			c.beam(Vector3.UP*2.,Vector3.UP*1.18,.041,GOLD)
			for i in 7:
				var a := i*PI/7.
				c.beam(Vector3(-.24*cos(a),1.18-.32*sin(a),0),Vector3(-.24*cos(a+PI/7.),1.18-.32*sin(a+PI/7.),0),.071,"79828a")
	var prop := _part(anchor,c,mat)
	bounds[id] = anchor.transform * prop.get_aabb()


func _make_marten(mat: Material) -> void:
	var c := Carving.new("pine_marten")
	c.beam(Vector3(-.37,.34,0),Vector3(.31,.41,0),.2,"603423",.17,10)
	c.beam(Vector3(.22,.38,0),Vector3(.42,.56,0),.154,"efa848",.135)
	c.beam(Vector3(.27,.59,0),Vector3(.63,.54,0),.18,"80472f",.069)
	for z in [-.11,.11]:
		c.beam(Vector3(.36,.65,z),Vector3(.34,.81,z),.079,FIR,.023)
		c.beam(Vector3(.5,.61,z),Vector3(.52,.63,z),.027,"121310")
	c.beam(Vector3(-.3,.39,0),Vector3(-.69,.54,0),.08,FIR,.134)
	c.beam(Vector3(-.69,.54,0),Vector3(-1.04,.42,0),.134,FIR,.042)
	marten = _part(self,c,mat)
	marten.hide()
	for x in [-.26,.24]:
		for z in [-.11,.11]:
			var leg := Carving.new("paw")
			leg.beam(Vector3.ZERO,Vector3.DOWN*.29,.083,FIR,.047)
			leg.slab(Vector3(.043,-.28,0),Vector3(.15,.075,.09),"351e19")
			var limb := _part(marten,leg,mat)
			limb.position = Vector3(x,.32,z)
			legs.append(limb)


func refresh(v: Dictionary, still: bool) -> void:
	if not marten:
		return
	for id in scales:
		scales[id].rotation.z = .0 if int(v.get("weighed",0)) & LOADS[id] else .35
		lids[id].visible = v.get("opened","") != id or v.get("latched",false)
	latch.visible = v.get("latched",false)
	basket.visible = v.get("hung",false)
	var side: String = v.get("side","")
	marten.visible = side in posts
	if marten.visible:
		var start: Vector3 = posts[side].position + Vector3.FORWARD*1.45
		var progress := 1. - float(v.seconds)/maxf(v.window,1.)
		var target := basket.get_parent_node_3d().position
		marten.position = start.lerp(target,progress*.89)
		marten.rotation.y = -atan2(target.z-start.z,target.x-start.x)
		var gait := 0. if still else sin(v.seconds*6.)
		for i in legs.size():
			legs[i].rotation.z = gait * (.38 if i in [0,3] else -.38)
