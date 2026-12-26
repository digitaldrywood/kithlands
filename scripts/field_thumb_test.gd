extends SceneTree

const HARNESS := preload("res://field_harness.gd")
const RING_SIZE := 8
const THUMB_RINGS := 11
const MOVING_RINGS := 7
const MAX_LENGTH_ERROR := .10


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	var failed := 0
	for id in ["hero", "brin", "fenn", "kest", "mira", "oren", "rook", "sol", "vara"]:
		var model: Node
		if args.is_empty():
			model = load("res://assets/" + id + ".glb").instantiate()
		else:
			var doc := GLTFDocument.new()
			var state := GLTFState.new()
			if doc.append_from_file(args[0].path_join(id + ".glb"), state) != OK:
				quit(1)
				return
			model = doc.generate_scene(state)
		if not model:
			push_error(id + " missing model")
			quit(1)
			return
		for side in ["L", "R"]:
			var wrist := model.find_child("Wrist" + side, true, false) as MeshInstance3D
			if not wrist:
				push_error(id + " missing Wrist" + side)
				failed += 1
			elif not _measure(wrist, id + " " + side):
				failed += 1
			elif side == "R" and not _rigid_trim(wrist.mesh, id):
				failed += 1
			elif not _bracer_lifetime(wrist.mesh, side == "R"):
				push_error(id + " Wrist" + side + " failed bracer mesh reuse or release")
				failed += 1
		model.free()
	quit(int(failed > 0))


func _rigid_trim(source: ArrayMesh, id: String) -> bool:
	var mesh := HARNESS._weighted_grip(source)
	var cuff := 0
	for surface in mesh.get_surface_count():
		if mesh.surface_get_material(surface).resource_name != "steel":
			continue
		var arrays := mesh.surface_get_arrays(surface)
		var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
		var weights: PackedFloat32Array = arrays[Mesh.ARRAY_WEIGHTS]
		var indices: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
		var edges := {}
		var bend := {}
		var seen := {}
		for i in vertices.size():
			edges[vertices[i]] = []
			bend[vertices[i]] = weights[i * 4 + 1]
		for i in range(0, indices.size(), 3):
			for j in 3:
				edges[vertices[indices[i + j]]].append(vertices[indices[i + (j + 1) % 3]])
		for v: Vector3 in edges:
			if seen.has(v):
				continue
			var part := _component(v, edges, seen)
			if part.any(func(p: Vector3): return p.y < -.27) or not part.any(func(p: Vector3): return p.y < -.23):
				continue
			cuff += part.size()
			for point in part:
				if bend[point] > 0.:
					push_error(id + " metal cuff bends with the palm at " + str(point))
					return false
	print(id, " rigid cuff vertices ", cuff)
	return cuff > 0


func _bracer_lifetime(mesh: ArrayMesh, grip: bool) -> bool:
	var source := mesh.duplicate() as ArrayMesh
	if grip:
		source = HARNESS._weighted_grip(source)
	var palm := HARNESS._hand_only(source)
	if palm != HARNESS._hand_only(source) or palm.get_blend_shape_count() != source.get_blend_shape_count():
		return false
	var previous: WeakRef = weakref(source)
	var cropped: WeakRef = weakref(palm)
	palm = null
	source = null
	return previous.get_ref() == null and cropped.get_ref() == null


func _component(seed: Vector3, edges: Dictionary, seen: Dictionary) -> Array[Vector3]:
	var points: Array[Vector3] = [seed]
	seen[seed] = true
	var i := 0
	while i < points.size():
		for other in edges[points[i]]:
			if not seen.has(other):
				seen[other] = true
				points.append(other)
		i += 1
	return points


func _measure(wrist: MeshInstance3D, label: String) -> bool:
	var mesh := wrist.mesh as ArrayMesh
	var edges := {}
	var poses := {}
	var relax := wrist.find_blend_shape_by_name("Relax")
	var release := wrist.find_blend_shape_by_name("Release")
	if relax < 0 or release < 0:
		push_error(label + " missing grip shapes")
		return false
	for surface in mesh.get_surface_count():
		var data := mesh.surface_get_arrays(surface)
		var positions: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
		var indices: PackedInt32Array = data[Mesh.ARRAY_INDEX]
		var shapes := mesh.surface_get_blend_shape_arrays(surface)
		var half: PackedVector3Array = shapes[relax][Mesh.ARRAY_VERTEX]
		var full: PackedVector3Array = shapes[release][Mesh.ARRAY_VERTEX]
		for i in positions.size():
			var point := positions[i]
			if not edges.has(point):
				edges[point] = {}
			var origin := point if mesh.blend_shape_mode == Mesh.BLEND_SHAPE_MODE_RELATIVE else Vector3.ZERO
			poses[point] = [point, origin + half[i], origin + full[i]]
		for i in range(0, indices.size(), 3):
			for j in 3:
				var a := positions[indices[i + j]]
				var b := positions[indices[i + (j + 1) % 3]]
				edges[a][b] = true
				edges[b][a] = true
	var seen := {}
	for seed in edges:
		if seen.has(seed):
			continue
		var points := _component(seed, edges, seen)
		if points.size() == THUMB_RINGS * RING_SIZE:
			return _check_thumb(label, edges, poses, points)
	push_error(label + " missing thumb")
	return false


func _check_thumb(label: String, edges: Dictionary, poses: Dictionary, points: Array[Vector3]) -> bool:
	points.sort_custom(func(a: Vector3, b: Vector3):
		return a.distance_squared_to(poses[a][2]) > b.distance_squared_to(poses[b][2])
	)
	var ring := points.slice(0, RING_SIZE)
	var seen := {}
	var centers := []
	for i in MOVING_RINGS:
		if ring.size() != RING_SIZE:
			push_error("%s thumb ring %d has %d points" % [label, i, ring.size()])
			return false
		var center := [Vector3.ZERO, Vector3.ZERO, Vector3.ZERO]
		for point in ring:
			seen[point] = true
			for pose in 3:
				center[pose] += poses[point][pose] / RING_SIZE
		centers.append(center)
		var next: Array[Vector3] = []
		for point in ring:
			for neighbor in edges[point]:
				if not seen.has(neighbor) and not next.has(neighbor):
					next.append(neighbor)
		ring = next
	var lengths := PackedFloat32Array()
	for phase in [0., .25, .5, .75, 1.]:
		var previous := Vector3.INF
		var length := 0.
		for center in centers:
			var at: Vector3 = center[0].lerp(center[1], 2. * phase) if phase < .5 else center[1].lerp(center[2], 2. * phase - 1.)
			if previous.is_finite():
				length += at.distance_to(previous)
			previous = at
		if not is_finite(length) or length <= 0.:
			push_error(label + " invalid centerline")
			return false
		lengths.append(length * 1000.)
	var error := 0.
	for i in lengths.size():
		var expected := lerpf(lengths[0], lengths[-1], i * .25)
		error = maxf(error, absf(lengths[i] / expected - 1.))
	var samples := PackedStringArray()
	for length in lengths:
		samples.append("%.2f" % length)
	print("%s thumb mm [%s] error %.2f%%" % [label, ", ".join(samples), error * 100.])
	return error <= MAX_LENGTH_ERROR
