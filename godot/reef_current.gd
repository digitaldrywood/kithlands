extends "res://wild_carving.gd"
## The reef is submerged. Schools swim in three dimensions above the streets
## and turn together under slanting columns of broken light. Both effects are
## drawn only in Fenn's active landscape, with no per-frame CPU animation.


# Pennantfish. Tapered elliptical sections describe the head, high back,
# silver belly and pinched caudal peduncle. Flexible trailing fin rays
# share the flank's beat but travel farther than the trunk.
func _fish() -> ArrayMesh:
	var rings := [
		Vector3(-.32, .018, .012), Vector3(-.25, .032, .023),
		Vector3(-.16, .103, .048), Vector3(-.044, .165, .078),
		Vector3(.065, .171, .085), Vector3(.144, .143, .078),
		Vector3(.214, .09, .057), Vector3(.27, .044, .038),
		Vector3(.326, .016, .018), Vector3(.336, .001, .001)
	]
	var previous := PackedVector3Array()
	for ring: Vector3 in rings:
		var rim := PackedVector3Array()
		for j in 12:
			var a := TAU * j / 12.
			var y := ring.y * cos(a)
			rim.append(Vector3(ring.x, y + .024 * smoothstep(.16, .31, ring.x), ring.z * sin(a)))
		if previous:
			for j in 12:
				quad(previous[j - 1], previous[j], rim[j], rim[j - 1], "ffffff")
				# Smooth the body around the circumference for pearly reflections.
				for k in range(_points.size() - 4, _points.size()):
					var q := _points[k]
					var slope := smoothstep(.127, .336, q.x) - smoothstep(.13, .29, -q.x)
					_normals[k] = Vector3(slope, q.y * 6., q.z * 21.).normalized()
		previous = rim
	for side: float in [-1., 1.]:
		var eye := Vector3(.207, .037, .054 * side)
		beam(eye, eye + Z * side * .012, .026, "ffc955", .024, 9)
		beam(eye + Z * side * .011, eye + Z * side * .023, .018, "05142b", .001, 9)
		var shoulder := Vector3(.098, -.014, .081 * side)
		quad(shoulder, Vector3(-.083, -.095, side * .174),
			Vector3(-.052, -.039, side * .102), shoulder, "e17b23")
		var rise := side * (.34 if side > 0 else .232)
		var base := Vector3(-.29, 0., 0.)
		var keel := Vector3(.134, .12 * side, 0.)
		var last := Vector3(-.391, 0., 0.)
		var crest := Vector3(.134, .132 * side, 0.)
		for i in range(1, 10):
			var t := i / 9.
			var tip := Vector3(-.391 - .115 * t * t, .17 * side * t, 0.)
			var ray := Vector3(-.29, .023 * side * t, 0.)
			var color := "ffb72b" if i % 3 else "ef7222"
			quad(base, last, tip, ray, color)
			var edge := Vector3(.134 - .48 * t, side * .132 + rise * t * t * .62, 0.)
			var root := Vector3(.134 - .35 * t, side * (.12 - .08 * t), 0.)
			quad(keel, crest, edge, root, "73d3e6" if i % 4 else "195ea9")
			base = ray
			keel = root
			last = tip
			crest = edge
	return finish()


func release(region: Node3D, chapter: Dictionary) -> void:
	preload("res://shoal.gd").new("ribbon_kelp").plant(region, chapter)
	var minnow := _fish()
	var fish := ShaderMaterial.new()
	fish.shader = preload("res://reef_current.gdshader")
	var light := ShaderMaterial.new()
	light.shader = preload("res://reef_light.gdshader")
	var beam_mesh := QuadMesh.new()
	beam_mesh.size = Vector2(5.8, 8.8)
	# The shader rotates the diameter around (-.38, 1, -.12). Include its
	# excursion on every axis, even when the source quad is edge-on.
	var axis := Vector3(-.38, 1., -.12).normalized()
	var extent := Vector3(.38, 1., .12) * beam_mesh.size.y * .5
	for i in 3:
		extent[i] += sqrt(1. - axis[i] * axis[i]) * beam_mesh.size.x * .5
	for room in chapter.rooms:
		if room.key not in ["refuge", "summit"] and not room.key.begins_with("room_"):
			continue
		var p: Vector2 = room.rect.get_center()
		var anchor := Vector3(p.x, 0, p.y)
		anchor.y = region.footing.height(anchor)
		var school := MultiMeshInstance3D.new()
		school.name = "Shoal"
		var mm := MultiMesh.new()
		mm.transform_format = MultiMesh.TRANSFORM_3D
		mm.use_custom_data = true
		mm.use_colors = true
		mm.mesh = minnow
		mm.instance_count = rng.randi_range(7, 11)
		var phase := rng.randf()
		for i in mm.instance_count:
			var size := rng.randf_range(.79, 1.32)
			var rest := Vector3(
				rng.randf_range(-.23, .23),
				(i % 3 - 1) * .47 + rng.randf_range(-.11, .11),
				rng.randf_range(-.44, .44)
			)
			mm.set_instance_transform(
				i, Transform3D(Basis.IDENTITY.scaled(Vector3.ONE * size), rest)
			)
			# WebGL shares the instance color and custom data attribute stream.
			# Supply white explicitly or the vertex pigments can multiply by zero.
			mm.set_instance_color(i, Color.WHITE)
			mm.set_instance_custom_data(
				i, Color(phase, float(i) / mm.instance_count, rng.randf(), rng.randf())
			)
		mm.custom_aabb = AABB(Vector3(-5.6, -1.84, -4.), Vector3(11.2, 5.68, 8.))
		school.multimesh = mm
		school.material_override = fish
		school.position = anchor + Vector3(.28, 2.54, -.93)
		school.visibility_range_end = 29.
		school.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		region._scenery(school)
		for j in 2:
			var shaft := MeshInstance3D.new()
			shaft.mesh = beam_mesh
			shaft.position = anchor + Vector3(-3.6 + j * 6.2, 3.74, rng.randf_range(-4., -.61))
			shaft.material_override = light
			shaft.visibility_range_end = 22.
			shaft.custom_aabb = AABB(-extent, extent * 2.)
			shaft.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			region._scenery(shaft)
