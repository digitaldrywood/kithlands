extends SceneTree
## Check the imported expression mesh rather than just the animation weights.
## Send a ray forward from every moving eye vertex, counting those that reach
## the camera without crossing a stationary lid, lash or the white of the eye.
## This measures occlusion of mesh samples, not projected area or pixel colour.
const ACTOR := preload("res://field_actor.gd")
const PORTRAITS := ["alden", "brin", "fenn", "kest", "mira", "oren", "rook", "sol", "vara"]


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var failures := 0
	for id in PORTRAITS:
		for code in ["000000", "010323", "021011", "032000"]:
			var actor := ACTOR.new()
			root.add_child(actor)
			actor.spawn({"hero_id": id, "id": "test", "x": 0., "z": 0., "appearance": code}, false)
			var eyes := actor.rig.find_child("Expression", true, false) as MeshInstance3D
			for pose in ["GlanceLeft", "GlanceRight"]:
				var key := eyes.find_blend_shape_by_name(pose)
				var ratio := _visible(eyes.mesh, key)
				# Allow the upper lid to shade the iris, but catch either eye
				# dipping into its socket or losing most of its exposed rim.
				var failed := minf(ratio.x, ratio.y) < .75 or absf(ratio.x - ratio.y) > .10
				if failed:
					failures += 1
				print("%s %s %s %.3f %.3f %s" % [id, code, pose, ratio.x, ratio.y, "FAIL" if failed else "OK"])
			actor.free()
	print("Gaze failures: ", failures)
	quit(int(failures > 0))


func _visible(mesh: Mesh, key: int) -> Vector2:
	if key < 0 or mesh.blend_shape_mode != Mesh.BLEND_SHAPE_MODE_NORMALIZED:
		return Vector2.ZERO
	var count := Vector2i.ZERO
	var visible := Vector2i.ZERO
	var obstacles := PackedVector3Array()
	var samples := PackedVector3Array()
	# Use millimetres. At metre scale the determinant test in the ray
	# intersection helper can discard small triangles around the pupil.
	for i in mesh.get_surface_count():
		var arrays := mesh.surface_get_arrays(i)
		var rest: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
		var pose: PackedVector3Array = mesh.surface_get_blend_shape_arrays(i)[key][Mesh.ARRAY_VERTEX]
		var index: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
		for j in rest.size():
			if absf(rest[j].x - pose[j].x) > .001:
				samples.append(pose[j] * 1000.)
		for j in range(0, index.size(), 3):
			var k := index[j]
			if absf(rest[k].x - pose[k].x) < .001:
				for corner in 3:
					obstacles.append(rest[index[j + corner]] * 1000.)
	for pt in samples:
		var side := int(pt.x > 0.)
		count[side] += 1
		var clear := true
		for j in range(0, obstacles.size(), 3):
			if Geometry3D.ray_intersects_triangle(
				pt, Vector3.BACK, obstacles[j], obstacles[j + 1], obstacles[j + 2]
			) != null:
				clear = false
				break
		if clear:
			visible[side] += 1
	return Vector2(visible) / Vector2(maxi(count.x, 1), maxi(count.y, 1))
