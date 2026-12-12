extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_bank_test.gd"
## Exercise low flights and a crawling gait through simultaneous hits and turns.
const ACTOR := preload("res://field_actor.gd")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	for family in ["boss", "archivist", "bat", "lockjaw"]:
		var a := ACTOR.new()
		root.add_child(a)
		a.spawn({"id": "study", "kind": family, "x": 0., "z": 0.}, true)
		a.rotation = Vector3.ZERO
		a.set_process(false)
		var parts := {}
		for node in a.rig.find_children("*", "MeshInstance3D", true, false):
			if node.mesh and node.is_visible_in_tree():
				var vertices := PackedVector3Array()
				for j in node.mesh.get_surface_count():
					vertices.append_array(node.mesh.surface_get_arrays(j)[Mesh.ARRAY_VERTEX])
				parts[node] = vertices
		for slope in [Vector2.ZERO, Vector2(.17, -.13), Vector2(-.16, .19)]:
			_sequence(a, parts, slope)
		a.free()
	quit(1 if failed else 0)


func _sequence(a: Node3D, parts: Dictionary, slope: Vector2) -> void:
	var plane := Basis.IDENTITY
	plane.x.y = slope.x
	plane.z.y = slope.y
	a.shadow.basis = plane
	var normal := Vector3(-slope.x, 1., -slope.y).normalized()
	var low := INF
	var high := -INF
	a.phase = 1.2
	for i in 145:
		a.phase += .079
		a.motion = smoothstep(12., 26., i)
		var path := Vector3(sin(a.phase), 0., cos(a.phase))
		var clock := maxf(0., 1. - (i % 13) * .081) if i >= 50 else 0.
		var hit := smoothstep(0., .69, clock) * (1. - smoothstep(.69, 1., clock))
		var recoil := maxf(0., 1. - (i % 9) * .117) if i >= 90 else 0.
		a._creature.advance(a, path * .09 * a.motion, .03, hit, sin(PI * recoil) * recoil)
		var floor_y := _height(parts, normal)
		low = minf(low, floor_y)
		high = maxf(high, floor_y)
	var flying: bool = a.kind != "lockjaw"
	var label := "%s, %s: %.4f to %.4f m" % [a.kind, slope, low, high]
	print(label)
	if (
		not is_finite(low)
		or not is_finite(high)
		or (low < .04 if flying else maxf(absf(low), absf(high)) > .036)
	):
		push_error("Lost ground clearance: " + label)
		failed = true
	# A fall that interrupts a bank must start at the last rendered pose.
	var before: Transform3D = a.rig.transform
	a._creature.fall(a, 0.)
	if not a.rig.transform.is_equal_approx(before):
		push_error("Snapped at defeat: " + label)
		failed = true
	a._creature.revive(a.rig, a._rest_scale)


func _height(parts: Dictionary, normal: Vector3) -> float:
	var low := INF
	for node in parts:
		var pose: Transform3D = node.global_transform
		var n := pose.basis.transposed() * normal
		var depth := INF
		for p: Vector3 in parts[node]:
			depth = minf(depth, n.dot(p))
		low = minf(low, depth + pose.origin.dot(normal))
	return low
