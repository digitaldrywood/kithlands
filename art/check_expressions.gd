extends SceneTree
## After importing, run godot --headless --path godot --script "$PWD/art/check_expressions.gd".
## Exercise customization after rig binding, as the expedition does.
const ACTOR := preload("res://field_actor.gd")


func _initialize() -> void:
	call_deferred("run")


func run() -> void:
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join(
		"shared"
	)
	var roster: Array = JSON.parse_string(
		FileAccess.get_file_as_string(shared.path_join("field_roster.json"))
	)
	var count := 0
	for ancestry in roster:
		for code in ["000000", "010323", "021011", "032000"]:
			if not _test_rig(ancestry.id, code):
				push_error("Failed facial or hand pose for %s %s" % [ancestry.id, code])
				quit(1)
				return
			count += 1
	for hero in ["alden", "rook", "brin", "mira", "sol", "fenn", "vara"]:
		if not _test_lids(hero):
			push_error("Lid motion or complexion failed for " + hero)
			quit(1)
			return
	print("Verified lid travel and selective skin tint on seven humanoid founders")
	for hero in ["alden", "brin", "sol"]:
		if not _test_beard(hero):
			quit(1)
			return
	print("Verified beard dye and metal trim on Alden, Brin and Sol")
	print("Verified blinks, gaze, brows, relief, resting hands, gestures and grips on %d heads." % count)
	quit()


func _test_rig(id: String, code: String) -> bool:
	var model := ACTOR.new()
	root.add_child(model)
	model.spawn({"hero_id": id, "id": "test", "x": 0., "z": 0., "appearance": code}, false)
	var eyes := model.rig.find_child("Expression", true, false) as MeshInstance3D
	var hand := model.rig.find_child("WristL", true, false) as MeshInstance3D
	if not eyes or not hand:
		model.free()
		return false
	var valid := (
		eyes.find_blend_shape_by_name("Blink") == 0
		and eyes.find_blend_shape_by_name("Focus") == 1
		and eyes.find_blend_shape_by_name("GlanceLeft") == 2
		and eyes.find_blend_shape_by_name("GlanceRight") == 3
		and eyes.find_blend_shape_by_name("Relief") == 4
		and eyes.find_blend_shape_by_name("Speak") == 5
		and _test_speech(eyes.mesh, id)
		and _test_relief(eyes.mesh, id)
		and hand.find_blend_shape_by_name("Release") == 0
		and hand.find_blend_shape_by_name("Relax") == 1
	)
	# Check the active material after customization. The importer can
	# retain vertex data yet drop the albedo flag when separating brows.
	var head := model.rig.find_child("Cowl", true, false) as MeshInstance3D
	for i in head.mesh.get_surface_count():
		if head.mesh.surface_get_material(i).resource_name in ["skin", "Obsidian"]:
			var mat := head.get_active_material(i) as StandardMaterial3D
			valid = valid and mat != null and mat.vertex_color_use_as_albedo
	# Drive the same target as an idle fixation. Watch both the lead
	# and the release rather than relying on a particular clock phase.
	var bones = model.bones
	bones._blink_due = 3.
	bones._look_due = 2.
	bones._look = -1.
	bones._look_delay = .096
	for frame in 5:
		bones.animate(.015, 0., 0., false, false, true)
	valid = valid and eyes.get_blend_shape_value(2) > .72 and is_zero_approx(bones._scan)
	for frame in 20:
		bones.animate(.015, 0., 0., false, false, true)
	valid = valid and bones._scan < -.8 and hand.get_blend_shape_value(1) > .81
	valid = valid and eyes.get_blend_shape_value(2) > .5 and eyes.get_blend_shape_value(2) < .62
	bones._look_due = 0.
	for frame in 5:
		bones.animate(.015, 0., 0., false, false, true)
	valid = valid and bones._scan < -.8 and eyes.get_blend_shape_value(2) < .05
	bones.portrait_weight = 1.
	bones.portrait_yaw = 1.
	for frame in 24:
		bones.animate(.015, 0., 0., false, false, true)
	valid = valid and eyes.get_blend_shape_value(3) > .53 and eyes.get_blend_shape_value(2) < .01
	model.bones._blink_due = .01
	for frame in 6:
		model.bones.animate(.015, 0., 0., false, false, true)
	valid = valid and eyes.get_blend_shape_value(0) > .91 and eyes.get_blend_shape_value(3) < .07
	bones.portrait_weight = 0.
	bones._look = 1.
	bones.charge = 1.
	for frame in 22:
		bones.animate(.015, 0., 0., false, false, true)
	valid = valid and absf(bones._gaze) < .01
	bones.charge = 0.
	for frame in 32:
		model.bones.animate(.015, 0., 1., false, true, true)
	valid = valid and eyes.get_blend_shape_value(1) > .91 and hand.get_blend_shape_value(0) > .92
	model.bones._blink_due = .01
	for frame in 6:
		model.bones.animate(.015, 0., 1., false, true, true)
	valid = valid and eyes.get_blend_shape_value(0) > .91 and eyes.get_blend_shape_value(1) > .91
	var offhand := hand.get_node("FittedOffHand") as MeshInstance3D
	offhand.show()
	for frame in 25:
		model.bones.animate(.015, 0., 1., false, true, true)
	valid = valid and hand.get_blend_shape_value(0) < .01 and hand.get_blend_shape_value(1) < .01
	if id not in ["kest", "oren"]:
		valid = _test_mouth(eyes.mesh, id, code) and valid
	if code == "000000":
		var shape: Vector3 = model.rig.scale * bones.get_bone_pose_scale(bones._ids.Cowl)
		valid = valid and absf(shape.x / shape.y - 1.) < .1
		for rate in [15, 20, 30, 60, 120]:
			var dt := 1. / float(rate)
			for start in 16:
				bones._blink_due = dt * start / 16.
				var peak := 0.
				for frame in ceili(.21 / dt) + 1:
					bones._express(dt, 0., 0., false, 0.)
					peak = maxf(peak, eyes.get_blend_shape_value(0))
				valid = valid and peak > .999
	model.free()
	return valid


# A silver dye must reach the chin and preserve the original metal fittings.
func _test_beard(id: String) -> bool:
	var model := ACTOR.new()
	root.add_child(model)
	model.spawn({"hero_id": id, "id": "test", "x": 0., "z": 0., "appearance": "000040"}, false)
	var head := model.rig.find_child("Cowl", true, false) as MeshInstance3D
	var dyed := 0
	var jaw := {}
	var metal := 0
	var valid := true
	for i in head.mesh.get_surface_count():
		var mat := head.mesh.surface_get_material(i)
		var surface := head.mesh.surface_get_arrays(i)
		var positions: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		var colors: PackedColorArray = surface[Mesh.ARRAY_COLOR]
		for j in positions.size():
			var pos := positions[j]
			var tint := colors[j]
			if mat.resource_name.ends_with("steel"):
				if tint.r > tint.b:
					metal += 1
			elif pos.y < .066 and pos.z > .07 and mat.resource_name.ends_with("locks"):
				valid = valid and tint.b > tint.r
				dyed += 1
				if id == "sol" and pos.y < .05:
					jaw[floori(pos.x * 100.)] = true
	model.free()
	if id == "sol":
		for band in range(-8, 8):
			if not jaw.has(band):
				push_error("Sol has a gap in the beard at %d cm" % band)
				return false
	if not valid or dyed <= 1000 or metal <= 40:
		push_error("Beard dye or metal trim changed incorrectly for " + id)
		return false
	return true


func _test_speech(mesh: Mesh, id: String) -> bool:
	var opening := Vector2.ZERO
	var lowest_lid := INF
	var highest_lip := -INF
	var throat_bands := {}
	for i in mesh.get_surface_count():
		var rest: PackedVector3Array = mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX]
		var poses := mesh.surface_get_blend_shape_arrays(i)
		var speech: PackedVector3Array = poses[5][Mesh.ARRAY_VERTEX]
		var blink: PackedVector3Array = poses[0][Mesh.ARRAY_VERTEX]
		for j in rest.size():
			if rest[j].distance_to(blink[j]) > .0001:
				lowest_lid = minf(lowest_lid, rest[j].y)
			if id == "kest" and rest[j].y < .005 and rest[j].z > .095 and rest[j].y - speech[j].y > .001:
				throat_bands[roundi(rest[j].x * 100.)] = true
			var shift := rest[j].distance_to(speech[j])
			if shift < .00005:
				continue
			highest_lip = maxf(highest_lip, rest[j].y)
			var side := int(rest[j].x > 0.)
			opening[side] = maxf(opening[side], rest[j].y - speech[j].y)
	if id == "kest":
		for band in range(-3, 4):
			if not throat_bands.has(band):
				push_error("Kest missing moving throat feathers at %d cm" % band)
				return false
	var minimum := .012 if id == "kest" else .002
	return lowest_lid > highest_lip and minf(opening.x, opening.y) > minimum and maxf(opening.x, opening.y) < .04


func _test_relief(mesh: Mesh, id: String) -> bool:
	var rise := Vector2.ZERO
	for i in mesh.get_surface_count():
		var rest: PackedVector3Array = mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX]
		var poses := mesh.surface_get_blend_shape_arrays(i)
		var relief: PackedVector3Array = poses[4][Mesh.ARRAY_VERTEX]
		var blink: PackedVector3Array = poses[0][Mesh.ARRAY_VERTEX]
		for j in rest.size():
			var delta := relief[j] - rest[j]
			if rest[j].distance_to(blink[j]) > .0001 and delta.length() > .00005:
				return false
			var side := int(rest[j].x > 0.)
			rise[side] = maxf(rise[side], delta.y)
	var arch := .011 if id == "kest" else .0085 if id == "oren" else .006
	return minf(rise.x, rise.y) > arch * .66 and maxf(rise.x, rise.y) < arch * 1.15


func _test_mouth(mesh: Mesh, hero: String, code: String) -> bool:
	var cutoff := mesh.get_aabb().position.y + .027
	var rest_depth := -INF
	var pressed_depth := -INF
	var lift := Vector2.ZERO
	var drop := 0.
	var positions := {}
	var speech_motion := {}
	var motion := {}
	var edges := {}
	for i in mesh.get_surface_count():
		var surface := mesh.surface_get_arrays(i)
		var vertices: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		var indices: PackedInt32Array = surface[Mesh.ARRAY_INDEX]
		var poses := mesh.surface_get_blend_shape_arrays(i)
		var focus: PackedVector3Array = poses[1][Mesh.ARRAY_VERTEX]
		var relief: PackedVector3Array = poses[4][Mesh.ARRAY_VERTEX]
		for j in range(0, indices.size(), 3):
			if vertices[indices[j]].y > cutoff:
				continue
			var corners := PackedInt32Array()
			for k in 3:
				var index := indices[j + k]
				var p := vertices[index]
				rest_depth = maxf(rest_depth, p.z)
				pressed_depth = maxf(pressed_depth, focus[index].z)
				var key: int = positions.get_or_add(p, positions.size())
				var side := int(p.x > 0.)
				lift[side] = maxf(lift[side], relief[index].y - p.y)
				drop = maxf(drop, p.y - relief[index].y)
				var shift := maxf(p.distance_to(focus[index]), p.distance_to(relief[index]))
				motion[key] = maxf(motion.get(key, 0.), shift)
				speech_motion[key] = maxf(speech_motion.get(key, 0.), p.distance_to(poses[5][Mesh.ARRAY_VERTEX][index]))
				corners.append(key)
			for k in 3:
				var a := corners[k]
				var b := corners[k - 1]
				var edge := Vector2i(mini(a, b), maxi(a, b))
				edges[edge] = edges.get(edge, 0) + 1
	var rim := 0
	var slip := 0.
	for edge in edges:
		if edges[edge] == 1:
			rim += 1
			slip = maxf(slip, maxf(motion[edge.x], motion[edge.y]))
			slip = maxf(slip, maxf(speech_motion[edge.x], speech_motion[edge.y]))
	var travel := 0. if motion.is_empty() else float(motion.values().max())
	var compression := rest_depth - pressed_depth
	print("%s %s mouth edges %d drift %.3f mm travel %.3f mm compression %.3f mm lift %.3f/%.3f mm" % [
		hero, code, rim, slip * 1000., travel * 1000., compression * 1000., lift.x * 1000., lift.y * 1000.
	])
	return (
		rim == 44 and slip < .00005 and travel > .001 and travel < .003
		and compression > .0002 and compression < .002
		and minf(lift.x, lift.y) > .0008 and drop > .001
	)


func _test_lids(hero: String) -> bool:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.spawn({"hero_id": hero, "id": "test", "x": 0., "z": 0.}, false)
	var eyes := actor.rig.find_child("Expression", true, false) as MeshInstance3D
	var original := eyes.mesh
	preload("res://lineage_style.gd").new().sculpt(actor.rig, actor.kind, "013000")
	var upper := 0
	var lower := 0
	var valid := true
	for i in eyes.mesh.get_surface_count():
		var before := original.surface_get_arrays(i)
		var after := eyes.mesh.surface_get_arrays(i)
		var closed: PackedVector3Array = eyes.mesh.surface_get_blend_shape_arrays(i)[0][Mesh.ARRAY_VERTEX]
		for j in closed.size():
			var color: Color = before[Mesh.ARRAY_COLOR][j]
			var tinted: Color = after[Mesh.ARRAY_COLOR][j]
			if before[Mesh.ARRAY_TEX_UV][j].x < 3.:
				valid = valid and tinted.is_equal_approx(color)
				continue
			valid = valid and tinted.r < color.r
			var travel: float = closed[j].y - after[Mesh.ARRAY_VERTEX][j].y
			if travel < -.006:
				upper += 1
			if travel > .002:
				lower += 1
	actor.free()
	return valid and upper >= 4 and lower >= 4
