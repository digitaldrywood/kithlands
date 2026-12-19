extends SceneTree
## Sample both sides of the wing stroke on the actual rendered mesh data.
const BED := preload("res://caldera_plaza.gd").BLOOM_OFFSET


class MothProbe extends "res://ash_silk.gd":
	var poses := {}

	func _place_part(part: int, index: int, transform: Transform3D) -> void:
		super._place_part(part, index, transform)
		poses[Vector2i(part, index)] = transform

	func placement(part: int, index: int) -> Transform3D:
		if DisplayServer.get_name() == "headless":
			return poses[Vector2i(part, index)]
		return parts[part].get_instance_transform(index)


func _initialize() -> void:
	call_deferred("_study")


func _study() -> void:
	var moths := MothProbe.new()
	root.add_child(moths)
	moths.position = BED
	moths.follow(Vector3(40., 0., 1.), .1)
	assert(not moths.visible)
	for hz in [30, 60, 120]:
		for frame in hz * 2:
			moths.follow(Vector3(0., 0., -6. + minf(6., 6. * frame / hz)), 1. / hz)
			assert(moths.visible)
			if frame >= hz:
				for i in 2:
					assert(moths.placement(0, i).origin.y > 2.7)
		moths.follow(Vector3(0., 0., -6.), .25)
		assert(moths.lift > .8)
		for frame in hz * 2:
			moths.follow(Vector3(0., 0., -6.), 1. / hz)
		assert(moths.lift == 0.)
	for part in moths.parts:
		assert(part.instance_count == 2)
		var arrays := part.mesh.surface_get_arrays(0)
		var v: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
		var n: PackedVector3Array = arrays[Mesh.ARRAY_NORMAL]
		var idx: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
		for i in range(0, idx.size(), 3):
			var k := idx[i]
			var face := (v[idx[i + 2]] - v[k]).cross(v[idx[i + 1]] - v[k])
			assert(face.dot(n[k]) > 0., "Inverted wing face")
	var gap := INF
	var hub := INF
	var alignment := 1.
	var past := [Vector3.ZERO, Vector3.ZERO]
	for frame in 1800:
		moths.pose(frame / 60.)
		for i in 2:
			var body := moths.placement(0, i)
			var p := body.origin
			hub = minf(hub, Vector2(p.x + BED.x, p.z + BED.z).length())
			if frame:
				var nose := body.basis.z
				var motion: Vector3 = p - past[i]
				alignment = minf(alignment, Vector2(nose.x, nose.z).normalized().dot(
					Vector2(motion.x, motion.z).normalized()))
			past[i] = p
			for j in range(1, 5):
				var wing := moths.placement(j, i)
				assert(wing.basis.determinant() > 0.)
				var local := body.affine_inverse() * wing.origin
				assert(absf(absf(local.x) - .012) < .0001)
		gap = minf(gap, past[0].distance_to(past[1]))
	print("Pair separation ", gap, " hub clearance ", hub, " heading cosine ", alignment)
	assert(gap > 1.2 and hub > .38 and alignment > .99)
	quit()
