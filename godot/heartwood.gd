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
	return _finish(wood)


static func trunk(tree: String, side: float) -> PackedVector3Array:
	var foot := Vector3(side * .78, -.12, -.88)
	var start := Vector3(side * .85, 1.42, -.96)
	var bend := Vector3(side * .34, 2.05, -1.32)
	var top := Vector3(side * 1.94, 2.95, -.9)
	match tree:
		"ash_key":
			start.x = side * .67
			bend.x = side * 1.45
			top = Vector3(side * .56, 3.84 if side > 0. else 3.26, -1.25)
		"yew_key":
			start.x = side * 1.62
			bend.x = side * 1.16
			top = Vector3(-side * .27, 3.09, -.92)
	return PackedVector3Array([foot, start, bend, top])


func shrine(tree: String) -> MeshInstance3D:
	_vertices = 0
	var wood := SurfaceTool.new()
	wood.begin(Mesh.PRIMITIVE_TRIANGLES)
	var rng := RandomNumberGenerator.new()
	rng.seed = hash(tree)
	var sprays: Array[Vector3] = []
	var band := PackedVector3Array()
	for side: float in [-1., 1.]:
		var curve := trunk(tree, side)
		var foot := curve[0]
		var knee := foot + Vector3(side * .11, .46, 0.)
		for i in 5:
			var angle := .58 * i - 1.1
			var reach := Vector3(side * cos(angle), 0., sin(angle)) * rng.randf_range(.62, 1.38)
			_limb(wood, Basis.IDENTITY, knee, foot + reach * .25, foot + reach * .67 + Vector3.UP * .34,
				foot + reach, .14 - i * .012, rng)
		var start := curve[1]
		var bend := curve[2]
		var top := curve[3]
		if tree == "elm_key" and side < 0.:
			_limb(wood, Basis.IDENTITY, foot, start, bend, top, .29, rng, band)
		else:
			_limb(wood, Basis.IDENTITY, foot, start, bend, top, .29, rng)
		for i in 7:
			var t := .36 + i * .085
			var joint := foot.bezier_interpolate(start, bend, top, t)
			var out := Vector3(side, 0., rng.randf_range(-.7, .72))
			var elbow := joint + out * .56
			var end := elbow + out * rng.randf_range(.25, .83)
			match tree:
				"elm_key":
					elbow.y += .71
					end.y = 2.42 + .47 * sin(i * 2.3)
					end.x += side * .32
				"ash_key":
					elbow.y += .24
					end.x -= side * .48
					end.y += rng.randf_range(.77, 1.32)
				"yew_key":
					elbow.y += .34
					end.y -= .42
					end.x = side * (2.32 - i * .28)
			var fork := elbow.lerp(end, .4) + Vector3.UP * .24
			_limb(wood, Basis.IDENTITY, joint, elbow, fork, end, .115 - i * .009, rng)
			var twig := joint.bezier_interpolate(elbow, fork, end, .53)
			var tip := twig + Vector3(side * .32, .49 if tree != "yew_key" else -.37, .38)
			_limb(wood, Basis.IDENTITY, twig, twig + out * .24, tip - out * .14, tip, .046, rng)
			sprays.append(tip)
			sprays.append(end)
	var node := _finish(wood)
	if tree != "ash_key":
		_crown(node.mesh, sprays, tree == "yew_key", rng, band)
	var paint := node.mesh.surface_get_material(0) as ShaderMaterial
	paint.set_shader_parameter("tint", {
		"elm_key": Vector3(1.15, 1.02, .81),
		"ash_key": Vector3(.31, .29, .32),
		"yew_key": Vector3(.47, .83, .91)
	}[tree])
	return node


func _crown(mesh: ArrayMesh, sprays: Array[Vector3], yew: bool, rng: RandomNumberGenerator, band: PackedVector3Array) -> void:
	var leaves := SurfaceTool.new()
	leaves.begin(Mesh.PRIMITIVE_TRIANGLES)
	var pigment := StandardMaterial3D.new()
	pigment.cull_mode = BaseMaterial3D.CULL_DISABLED
	pigment.vertex_color_use_as_albedo = true
	pigment.roughness = .71
	leaves.set_material(pigment)
	var dark := Color("094a43") if yew else Color("a8330b")
	var pale := Color("48bd92") if yew else Color("ffc744")
	for bud in sprays:
		var phase := rng.randf() * TAU
		for i in (24 if yew else 14):
			var angle := phase + 2.4 * i
			var axis := Vector3(cos(angle), rng.randf_range(-1.3, .5), sin(angle))
			var side := axis.cross(Vector3.UP).normalized()
			var start := bud - Vector3.UP * .006 * i
			var tip := start + axis * rng.randf_range(.18, .4)
			var vein := start.lerp(tip, .52) + Vector3.UP * .07
			var width := side * rng.randf_range(.62, 1.) * (.036 if yew else .119)
			var color := dark.lerp(pale, rng.randf())
			for edge: float in [-1., 1.]:
				var point := vein + width * edge - Vector3.UP * .045
				var normal := (point - start).cross(tip - start).normalized() * edge
				leaves.set_normal(normal)
				var face := [start, vein, point, point, vein, tip]
				if edge < 0.:
					face.reverse()
				for vertex: Vector3 in face:
					leaves.set_color(color.darkened(.35) if vertex == start else color)
					leaves.add_vertex(vertex)
	if not band.is_empty():
		_ribbon(leaves, band)
	leaves.commit(mesh)


func _pleat(cloth: SurfaceTool, a: Vector3, b: Vector3, c: Vector3, d: Vector3) -> void:
	var seams := [0., .09, .5, .91, 1.]
	for i in 4:
		var left: float = seams[i]
		var right: float = seams[i + 1]
		var p := a.lerp(b, left)
		var q := a.lerp(b, right)
		var r := c.lerp(d, left)
		var s := c.lerp(d, right)
		cloth.set_color(Color("f2d188") if i in [0, 3] else Color("046193" if i == 1 else "088ca9"))
		for face in [[p, q, r], [q, s, r]]:
			var edge: Vector3 = face[1] - face[0]
			cloth.set_normal(edge.cross(face[2] - face[0]).normalized())
			for vertex: Vector3 in face:
				cloth.add_vertex(vertex)


func _ribbon(cloth: SurfaceTool, band: PackedVector3Array) -> void:
	var knot := Vector3(0., 0., -INF)
	for i in SIDES:
		var j := i + SIDES + 1
		_pleat(cloth, band[i], band[j], band[i + 1], band[j + 1])
		var point := band[i].lerp(band[j], .5)
		if point.z > knot.z:
			knot = point
	for side: float in [-1., 1.]:
		var a := knot + Vector3(-.055, .072, 0.)
		var b := knot + Vector3(.055, .072, 0.)
		for i in range(1, 17):
			var t := i / 16.
			var fall := .78 if side < 0. else .56
			var center := knot + Vector3(side * (.26 * t + .07 * sin(PI * t)), -fall * t, .28 * sin(t * 2.) + .039 * sin(12. * t))
			var half_width := Vector3(.077, .018 * side, .047 * sin(8. * t)) * (.64 + .36 * t)
			_pleat(cloth, a, b, center - half_width, center + half_width)
			a = center - half_width
			b = center + half_width


func _finish(wood: SurfaceTool) -> MeshInstance3D:
	var paint := ShaderMaterial.new()
	paint.shader = BARK
	paint.set_shader_parameter("grain", load("res://surfaces/oak.png"))
	wood.set_material(paint)
	var node := MeshInstance3D.new()
	node.mesh = wood.commit()
	node.visibility_range_end = 30.
	return node


func _limb(surface: SurfaceTool, turn: Basis, a: Vector3, b: Vector3,
		c: Vector3, d: Vector3, girth: float, rng: RandomNumberGenerator, band: Variant = null) -> void:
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
			if band != null and (j == 4 or j == 5):
				band.append(center + (radius + .029) * normal)
			surface.add_vertex(turn * (center + radius * normal))
			if j and i:
				var n := base + j * (SIDES + 1) + i
				var p := n - SIDES - 1
				for index in [p - 1, n - 1, p, p, n - 1, n]:
					surface.add_index(index)
