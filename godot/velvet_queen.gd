extends RefCounted

const Carving := preload("res://wild_carving.gd")
const GOLD := "edba61"
const NIGHT := "242038"
const PLUM := "5c2248"
const SILK := "ffe5b8"
static var pieces := {}


static func fit(rig: Node3D) -> void:
	if pieces.is_empty():
		var velvet := StandardMaterial3D.new()
		velvet.vertex_color_use_as_albedo = true
		velvet.roughness = .87
		velvet.cull_mode = BaseMaterial3D.CULL_DISABLED
		for key in ["Flitter","WingL","WingR","PinnaL","PinnaR","Mandible"]:
			var c := Carving.new(key)
			match key:
				"Flitter":
					_body(c)
				"WingL","WingR":
					_wing(c,-1. if key=="WingL" else 1.)
				"Mandible":
					for i in 11:
						c.beam(_curl(i),_curl(i+1),.014,GOLD)
				_:
					var tip := Vector3(-.223 if key=="PinnaL" else .223,.24,.123)
					c.beam(Vector3.ZERO,tip,.018,SILK,.01)
					for i in 7:
						var p := tip * (.24 + .109*i)
						c.beam(p,p+Vector3(.018,.088,-.014),.011,GOLD,.002)
			var mesh := c.finish()
			mesh.surface_set_material(0,velvet)
			pieces[key] = mesh
	for key in pieces:
		var part := rig.find_child(key,true,false) as MeshInstance3D
		if part:
			part.mesh = pieces[key]


static func _curl(i: int) -> Vector3:
	var a := -.3 + i*.48
	return Vector3(0,-.107 + cos(a)*(.107-i*.005),.051 + sin(a)*.093)


static func _body(c: Carving) -> void:
	for i in 6:
		var p := Vector3(0,1.08-.018*i,-.064*i)
		c.beam(p,p+Vector3(0,-.022,-.071),.129-.013*i,GOLD if i%2 else PLUM,.131-.016*i,10)
	c.beam(Vector3(0,1.1,-.114),Vector3(0,1.13,.14),.154,"b06e43",.135,12)
	c.beam(Vector3(0,1.13,.095),Vector3(0,1.16,.204),.143,SILK,.103,12)
	for side in [-1.,1.]:
		c.beam(Vector3(.078*side,1.173,.16),Vector3(.112*side,1.178,.219),.06,NIGHT,.048,10)
		c.beam(Vector3(.114*side,1.193,.217),Vector3(.115*side,1.2,.23),.016,SILK)


static func _edge(side: float, i: int, r: float) -> Vector3:
	var a := -.86 + .125*i
	var reach := .78 + .33*cos(a+1.) + .042*cos(5.*a)
	if i >= 11:
		reach = .775 + .079*sin(11.*a) + (.33 if i == 16 else 0.)
	return Vector3(side*r*cos(a)*reach,.084*sin(a*3.)*r,-r*sin(a)*reach)


static func _wing(c: Carving, side: float) -> void:
	for i in 19:
		for ring in 5:
			var u := [.06,.43,.71,.83,.958,1.]
			var color: String = [PLUM,"a84056","ca7755",NIGHT,GOLD][ring]
			c.quad(_edge(side,i,u[ring]),_edge(side,i+1,u[ring]),_edge(side,i+1,u[ring+1]),_edge(side,i,u[ring+1]),color)
		if i%3 == 0:
			c.beam(Vector3.ZERO,_edge(side,i,.961),.012,PLUM,.004,4)
	for idx in [4,13]:
		var center := _edge(side,idx,.57)
		for i in 4:
			var r := [.158,.128,.103,.049]
			var h := .026 + i*.008
			c.beam(center-Vector3.UP*h,center+Vector3.UP*h,r[i],[NIGHT,GOLD,NIGHT,SILK][i],r[i],12)
