extends Node3D

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
var front := MeshInstance3D.new()
var back := MeshInstance3D.new()
var lantern := MeshInstance3D.new()
var sparks := MeshInstance3D.new()
var guides: Array[MeshInstance3D] = []
var clock := 0.


func build(land) -> void:
	for post in [front, back]:
		var c := Carving.new("range pile")
		var height := 1.43 if post == front else 2.3
		c.beam(Vector3.DOWN, Vector3.UP * height, .17, Salt.TIMBER, .127, 10)
		for i in 4:
			var end := Vector3.UP * (height - .2 * i)
			c.beam(end - Vector3.UP * .2, end, .153, "eee0ba" if i % 2 else "a73c27", .15, 12)
		c.slab(Vector3.UP * height, Vector3(1.11, .16, .27), "38484c")
		post.mesh = c.finish()
		post.material_override = land.materials.Craft
		add_child(post)
		var guide := MeshInstance3D.new()
		var flag := BoxMesh.new()
		flag.size = Vector3(.155, .55, .13)
		guide.mesh = flag
		guide.position.y = height + .24
		var paint := StandardMaterial3D.new()
		paint.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
		guide.material_override = paint
		post.add_child(guide)
		guides.append(guide)
	for beacon in [lantern, sparks]:
		var c := Carving.new("pilot light")
		if beacon == lantern:
			var lens := SphereMesh.new()
			lens.radius = .44
			lens.height = .88
			lens.radial_segments = 20
			lens.rings = 10
			beacon.mesh = lens
		else:
			for x in [-.38, .38]:
				var at: Vector3 = Vector3.RIGHT * x
				c.beam(at - Vector3.UP * .48, at, .003, "fff6b7", .215, 6)
				c.beam(at, at + Vector3.UP * .48, .215, "fff6b7", .003, 6)
			beacon.mesh = c.finish()
		var glow := StandardMaterial3D.new()
		glow.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
		glow.albedo_color = Color(1.7, 1.22, .38)
		beacon.material_override = glow
		beacon.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		add_child(beacon)


func follow(state: Dictionary, delta: float) -> void:
	visible = not state.is_empty()
	if not visible:
		return
	clock += delta
	front.position = Vector3(state.near.x, 0., state.near.z)
	back.position = Vector3(state.far.x, 0., state.far.z)
	for guide in guides:
		guide.material_override.albedo_color = Color("79ffc6") if state.aligned else Color("ffd56c")
	lantern.position = Vector3(state.round.x, 3.38, state.round.z)
	sparks.position = Vector3(state.twin.x, 3.38 + .13 * sin(clock * 3.), state.twin.z)
	sparks.scale = Vector3.ONE * (.89 + .11 * sin(clock * 5.))
