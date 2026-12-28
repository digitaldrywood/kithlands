extends RefCounted

const Carving := preload("res://wild_carving.gd")
const DAWN := "f5ab6d"
const SEA := "448196"
const CLOUD := "e7e4c8"
const SKY := "26435c"
static var parts := {}


static func fit(rig: Node3D) -> void:
	if parts.is_empty():
		var skin := StandardMaterial3D.new()
		skin.vertex_color_use_as_albedo = true
		skin.roughness = .56
		skin.cull_mode = BaseMaterial3D.CULL_DISABLED
		for id in ["Flitter","WingL","WingR","Mandible","PinnaL","PinnaR"]:
			var c := Carving.new(id)
			if id == "Flitter":
				_body(c)
			elif id == "Mandible":
				c.beam(Vector3(-.163,-.075,.236),Vector3(.163,-.075,.236),.041,CLOUD)
			elif id.begins_with("Wing"):
				_fin(c,-1. if id=="WingL" else 1.)
			else:
				var s := -1. if id=="PinnaL" else 1.
				c.beam(Vector3(s*.12,-.1,.128),Vector3(s*.18,-.109,.309),.085,SEA,.041)
				c.beam(Vector3(s*.18,-.109,.309),Vector3(s*.141,-.052,.496),.05,DAWN,.013)
			var mesh := c.finish()
			mesh.surface_set_material(0,skin)
			parts[id] = mesh
	for id in parts:
		var part := rig.find_child(id,true,false) as MeshInstance3D
		if part:
			part.mesh = parts[id]


static func _body(c: Carving) -> void:
	c.beam(Vector3(0,1.053,-.61),Vector3(0,1.135,.227),.103,SKY,.278,12)
	c.beam(Vector3(0,1.135,.227),Vector3(0,1.123,.421),.278,SEA,.154,12)
	for s in [-1.,1.]:
		var eye := Vector3(s*.203,1.269,.288)
		c.beam(eye,eye+Vector3.BACK*.054,.068,DAWN,.05,10)
		c.beam(eye+Vector3.BACK*.054,eye+Vector3.BACK*.064,.031,SKY)
		for i in 6:
			var p := Vector3(s*(.081+i*.009),1.191+.021*i,-.411+.104*i)
			c.beam(p,p+Vector3.UP*.031,.027,CLOUD)
	var tip := Vector3(0,1.052,-.56)
	for i in 11:
		var next := Vector3(.233*sin(i*.29),1.04+.17*sin(i*.426),-.69-.117*i)
		c.beam(tip,next,.071-.005*i,SKY if i%3 else DAWN,.067-.005*i)
		tip = next
	c.beam(tip,tip+Vector3(.08,.094,-.23),.04,DAWN,.001)


static func _edge(s: float,u: float,v: float) -> Vector3:
	var front := .425-.253*u-.386*u*u
	var chord := 1.061*(1.-pow(u,1.68))+.042
	return Vector3(s*(.014+u*1.412),.121*sin(u*TAU*.75)-.189*v*u+.074*sin(v*PI),front-v*chord)


static func _fin(c: Carving,s: float) -> void:
	for i in 14:
		for j in 10:
			var a := float(i)/14.
			var b := float(i+1)/14.
			var v := j*.1
			var tint := SEA
			if j==0 or j==9 or i==13:
				tint = DAWN
			elif j==1 or j==8 or (i+2*j)%8==0:
				tint = SKY
			elif (i+3*j)%9==1:
				tint = CLOUD
			c.quad(_edge(s,a,v),_edge(s,b,v),_edge(s,b,v+.1),_edge(s,a,v+.1),tint)
