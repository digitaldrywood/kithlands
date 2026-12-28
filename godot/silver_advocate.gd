extends RefCounted

const Carving := preload("res://wild_carving.gd")
const SILVER := "dceaff"
const BLUE := "7088a4"
const INK := "1b1f36"
const GOLD := "efba59"


static func mask(c: Carving, at: Vector3) -> void:
	c.beam(at+Vector3.DOWN*.124,at+Vector3.UP*.227,.146,BLUE,.239,10)
	c.beam(at+Vector3.UP*.218,at+Vector3.UP*.333,.247,INK,.292,10)
	c.beam(at+Vector3.UP*.328,at+Vector3.UP*.391,.291,SILVER,.201,10)
	c.beam(at+Vector3.UP*.389,at+Vector3.UP*.402,.201,GOLD,.201,10)
	for s in [-1.,1.]:
		c.beam(at+Vector3(.154*s,.222,.149),at+Vector3(.126*s,-.127,.072),.081,SILVER,.045)
		c.slab(at+Vector3(.087*s,.111,.207),Vector3(.118,.046,.027),INK)
		c.beam(at+Vector3(.018*s,.138,.227),at+Vector3(.146*s,.197,.192),.029,GOLD,.013)
	c.beam(at+Vector3(0,.167,.194),at+Vector3(0,-.012,.251),.045,SILVER,.012)


static func fit(rig: Node3D) -> void:
	var mat := StandardMaterial3D.new()
	mat.vertex_color_use_as_albedo = true
	mat.metallic = .37
	mat.roughness = .28
	for part in ["Cowl","ThrowStone"]:
		var node := rig.find_child(part,true,false) as MeshInstance3D
		if not node:
			continue
		var c := Carving.new(part)
		if part=="Cowl":
			mask(c,Vector3.ZERO)
		else:
			c.beam(Vector3.DOWN*.161,Vector3.UP*.494,.035,INK)
			for s in [-1.,1.]:
				c.beam(Vector3.UP*.493,Vector3(0,.493,.157*s),.105,BLUE,.111,9)
				c.beam(Vector3(0,.493,.136*s),Vector3(0,.493,.175*s),.129,GOLD)
		node.mesh = c.finish()
		node.material_override = mat
	var chin := rig.find_child("Chin",true,false) as Node3D
	if chin:
		chin.visible = false
