extends RefCounted
## Four old rootstocks have broken through the courses behind the den.
## The thick wood stays against the blind walls. Only shallow rootlets
## run between the setts. Keep the playable center and exit clear.
const SIDES := 10
const STEPS := 16
const BARK := preload("res://heartwood.gdshader")
var _vertices := 0


func make() -> MeshInstance3D:
	_vertices = 0
	var wood := SurfaceTool.new()
	wood.begin(Mesh.PRIMITIVE_TRIANGLES)
	var rng := RandomNumberGenerator.new()
	rng.seed = 347091
	for face in [0., -PI / 2.]:
		var turn := Basis(Vector3.UP, face)
		for sign_x in [-1., 1.]:
			var x: float = sign_x * rng.randf_range(3.2, 4.7)
			var high := Vector3(x, 4.6, -7.95)
			var elbow := Vector3(x * .66, 2.6, -5.96)
			var heel := Vector3(x, .12, -6.52)
			var fork := Vector3.ZERO
			for j in 3:
				var offset := Vector3(rng.randf_range(-.52, .52), 0., .18 * j)
				var end := heel + offset
				var crown := high + offset * 2.
				var toe := end + Vector3(-sign_x * .35, -.72, .62)
				if j == 0:
					fork = crown.bezier_interpolate(elbow + offset, end, toe, .37)
				_limb(wood, turn, crown, elbow + offset, end, toe, .45 - .115 * j, rng)
			for i in 6:
				var reach := Vector3(rng.randf_range(-2.9, 2.9), 0., rng.randf_range(1.1, 2.8))
				var tip := heel + reach
				tip.x = clampf(tip.x, -6.7, 6.7)
				tip.y = -.12
				_limb(wood, turn, heel + Vector3.UP * .26,
					heel + Vector3(reach.x * .49, -.32, .32),
					tip - Vector3(reach.x * .22, -.19, .64), tip, rng.randf_range(.11, .21), rng)
			# Splayed side growth gripping the crown of the alcove.
			_limb(wood, turn, fork, Vector3(x * .38, 2.94, -6.37),
				Vector3(0., 3.3, -6.52), Vector3(-x * .52, 2.5, -7.28), .22, rng)
	var paint := ShaderMaterial.new()
	paint.shader = BARK
	paint.set_shader_parameter("grain", preload("res://surfaces/oak.png"))
	wood.set_material(paint)
	var node := MeshInstance3D.new()
	node.mesh = wood.commit()
	node.visibility_range_end = 30.
	return node


func _limb(surface: SurfaceTool, turn: Basis, a: Vector3, b: Vector3,
		c: Vector3, d: Vector3, girth: float, rng: RandomNumberGenerator) -> void:
	var phase := rng.randf() * TAU
	var base := _vertices
	_vertices += (STEPS + 1) * (SIDES + 1)
	var across := Vector3.FORWARD
	var previous := a
	var length := 0.
	for j in STEPS + 1:
		var t := float(j) / STEPS
		var center := a.bezier_interpolate(b, c, d, t)
		var tangent := a.bezier_derivative(b, c, d, t).normalized()
		var up := tangent.cross(across).normalized()
		across = up.cross(tangent).normalized()
		var bend := sin(PI * t) * girth
		center += bend * (across * sin(13. * t + phase) + up * .46 * cos(17. * t))
		length += center.distance_to(previous)
		previous = center
		for i in SIDES + 1:
			var u := float(i) / SIDES
			var theta := u * TAU + phase + 1.7 * t
			var normal := across * cos(theta) + up * sin(theta)
			var rib := .88 + .17 * cos(5. * theta - 6. * t) + .095 * cos(3. * theta)
			rib += .09 * sin(24. * t + 3. * theta + phase)
			var radius := girth * (1. - .94 * t * t) * rib
			surface.set_normal(turn * normal)
			surface.set_tangent(Plane(turn * tangent.cross(normal), 1.))
			surface.set_uv(Vector2(u, length * .59 + phase))
			surface.set_uv2(Vector2(girth, rib))
			surface.add_vertex(turn * (center + radius * normal))
			if j and i:
				var n := base + j * (SIDES + 1) + i
				var p := n - SIDES - 1
				for index in [p - 1, n - 1, p, p, n - 1, n]:
					surface.add_index(index)
