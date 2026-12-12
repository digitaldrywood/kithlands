extends SceneTree
## Evaluate actual tail and fin vertices, including the whole-rig knockout.
const KIT := preload("res://field_actor.gd")
const STATES := [
	"idle", "cruise", "dash", "bank", "evade", "brake", "swing", "gather", "down", "recover"
]
var failures := 0
var highest := 0.
var lowest := INF
var rest := 0.
var samples := 0


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	for build in ["000000", "100000", "200000", "300000"]:
		for slope in [
			Vector2.ZERO,
			Vector2(0., -.18),
			Vector2(0., .18),
			Vector2(.17, -.13),
			Vector2(-.16, .19)
		]:
			for hz in [30, 60]:
				_route(build, slope, hz)
	if samples != 27000:
		push_error("Incomplete swimmer route")
		failures += 1
	print("Samples ", samples, ", maximum resting gap ", rest)
	print(
		(
			"Fenn in 4 builds on 5 grades at 30 and 60 Hz: %.3f..%.3f m, %d failures"
			% [lowest, highest, failures]
		)
	)
	quit(1 if failures else 0)


func _route(build: String, slope: Vector2, hz: int) -> void:
	var actor := KIT.new()
	root.add_child(actor)
	actor.spawn({"hero_id": "fenn", "id": "0", "appearance": build, "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	actor.bones._time = 0.
	actor.bones.footing = func(at: Vector3) -> float:
		return slope.dot(Vector2(at.x - actor.global_position.x, at.z - actor.global_position.z))
	var parts: Dictionary = {}
	for label in ["Tail", "Fluke"]:
		var node := actor.rig.find_child(label, true, false) as MeshInstance3D
		var pts := PackedVector3Array()
		for i in node.mesh.get_surface_count():
			pts.append_array(node.mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX])
		parts[actor.bones.find_bone(label)] = pts
	var reached := false
	var step := 2 if hz == 30 else 1
	for state in STATES:
		match state:
			"evade":
				actor.bones.evade(actor.basis.x)
			"swing":
				actor.attack = 1.
			"gather":
				actor.collect({"kind": "gather", "x": actor.position.x, "z": actor.position.z})
			"down":
				actor.down = true
			"recover":
				actor.down = false
		for frame in range(0, 90, step):
			if state == "evade":
				actor.position += actor.basis.x * .066 * step
				actor.goal = actor.position
			elif state in ["cruise", "dash", "bank"]:
				if state == "bank":
					actor.rotation.y += .022 * step
				actor.position += actor.basis.z * (.032 if state == "cruise" else .07) * step
				actor.goal = actor.position
			# Use the same slope for the lying pose and the terrain sampler.
			var plane := Basis.IDENTITY
			plane.x.y = slope.dot(Vector2(actor.basis.x.x, actor.basis.x.z))
			plane.z.y = slope.dot(Vector2(actor.basis.z.x, actor.basis.z.z))
			actor.shadow.basis = plane
			actor._process(1. / hz)
			if state == "gather" and actor.bones.job.weight > .99:
				reached = true
			# Test every tick, including the transition into a reach.
			var low := _clearance(actor, parts, slope)
			samples += 1
			highest = maxf(highest, low)
			lowest = minf(lowest, low)
			var landed: bool = state == "down" and frame > 60
			if landed:
				rest = maxf(rest, low)
			if not is_finite(low) or low < 0. or low > (.005 if landed else .26):
				failures += 1
				push_error(
					"%s grade %s %d fps %s frame %d: %.5f m" % [build, slope, hz, state, frame, low]
				)
				break
	if not reached:
		push_error("Missing gather reach for " + build)
		failures += 1
	actor.free()


func _clearance(actor: Node3D, parts: Dictionary, slope: Vector2) -> float:
	var result := INF
	var up := Vector3(-slope.x, 1., -slope.y)
	for bone in parts:
		var pose: Transform3D = actor.rig.global_transform * actor.bones.get_bone_global_pose(bone)
		# Project the plane into bone space once instead of allocating
		# a transformed mesh for each sample.
		var axis := pose.basis.transposed() * up
		var offset := up.dot(pose.origin - actor.global_position)
		for p: Vector3 in parts[bone]:
			result = minf(result, offset + axis.dot(p))
	return result
