extends "res://wild_carving.gd"
## The reef is submerged. Schools swim in three dimensions above the streets
## and turn together under slanting columns of broken light. Both effects are
## drawn only in Fenn's active landscape, with no per-frame CPU animation.


func _fin(p: Vector3, a: Vector3, b: Vector3, tint: String) -> void:
	quad(p, a, b, p, tint)


func _fish() -> ArrayMesh:
	# Narrow peduncle, deep flanks, broad forked caudal fin and silver belly.
	var previous := PackedVector3Array()
	for pair: Vector2 in [
		Vector2(-.34, .012),
		Vector2(-.28, .032),
		Vector2(-.14, .09),
		Vector2(.025, .124),
		Vector2(.15, .113),
		Vector2(.19, .098),
		Vector2(.266, .076),
		Vector2(.32, .016)
	]:
		var rim := PackedVector3Array()
		for j in 8:
			var angle := TAU * j / 8.
			rim.append(Vector3(pair.x, cos(angle) * pair.y, sin(angle) * pair.y * .58))
		if previous:
			for j in 8:
				var paint_id: String = [
					"166480", "1b8398", "4fcdb9", "d3f6dc", "eaffed", "d3f6dc", "4fcdb9", "1b8398"
				][j]
				if is_equal_approx(pair.x, .19) and j not in [4, 5]:
					paint_id = "dd9027"
				quad(previous[j - 1], previous[j], rim[j], rim[j - 1], paint_id)
		previous = rim
	for signum in [-1., 1.]:
		var side: float = signum
		var tail := Vector3(-.293, 0., 0)
		_fin(tail, Vector3(-.49, .154 * side, 0), Vector3(-.41, .012 * side, 0), "ffb734")
		_fin(tail, Vector3(-.41, .012 * side, 0), Vector3(-.41, -.012 * side, 0), "e06821")
		_fin(
			Vector3(.102, .009, side * .055),
			Vector3(-.084, -.072, side * .15),
			Vector3(-.01, -.047, side * .058),
			"e6ce66"
		)
		var eye := Vector3(.244, .027, side * .047)
		beam(eye, eye + Z * side * .017, .023, "141937", .017, 6)
		_fin(
			eye + Vector3(-.019, .015, side * .009),
			eye + Vector3(.008, -.015, side * .019),
			eye + Vector3(.016, .008, side * .014),
			"131d25"
		)
	_fin(Vector3(.108, .097, 0), Vector3(-.102, .187, 0), Vector3(-.17, .065, 0), "e48f31")
	return finish()


func release(region: Node3D, chapter: Dictionary) -> void:
	var minnow := _fish()
	var fish := ShaderMaterial.new()
	fish.shader = preload("res://reef_current.gdshader")
	var light := ShaderMaterial.new()
	light.shader = preload("res://reef_light.gdshader")
	var beam_mesh := QuadMesh.new()
	beam_mesh.size = Vector2(5.8, 8.8)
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
		mm.mesh = minnow
		mm.instance_count = rng.randi_range(7, 11)
		var phase := rng.randf()
		for i in mm.instance_count:
			var size := rng.randf_range(.61, 1.18)
			var rest := Vector3(
				rng.randf_range(-.66, .7), rng.randf_range(-.58, .62), rng.randf_range(-.51, .49)
			)
			mm.set_instance_transform(
				i, Transform3D(Basis.IDENTITY.scaled(Vector3.ONE * size), rest)
			)
			mm.set_instance_custom_data(i, Color(phase, rng.randf(), rng.randf(), rng.randf()))
		mm.custom_aabb = AABB(Vector3(-5., -1.35, -4.), Vector3(10., 2.7, 8.))
		school.multimesh = mm
		school.material_override = fish
		school.position = anchor + Vector3(.28, 3.05, -1.32)
		school.visibility_range_end = 29.
		school.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		region._scenery(school)
		for j in 2:
			var shaft := MeshInstance3D.new()
			shaft.mesh = beam_mesh
			shaft.position = anchor + Vector3(-3.6 + j * 6.2, 3.74, rng.randf_range(-4., -.61))
			shaft.material_override = light
			shaft.visibility_range_end = 22.
			shaft.extra_cull_margin = 1.
			shaft.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			region._scenery(shaft)
