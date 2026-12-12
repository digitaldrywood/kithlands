extends SceneTree
## Evaluate actual tail and fin vertices, including the whole-rig knockout.
const KIT := preload("res://field_actor.gd")
const STATES := ["idle", "cruise", "dash", "bank", "evade", "brake", "swing", "gather", "down", "recover"]
var failures := 0
var highest := 0.
var lowest := INF


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	for build in ["000000", "100000", "200000", "300000"]:
		for grade in [0., -.18, .18]:
			_route(build, grade)
	print("Fenn in 4 builds on 3 grades: %.3f..%.3f m, %d failures" % [lowest, highest, failures])
	quit(1 if failures else 0)


func _route(build: String, grade: float) -> void:
	var actor := KIT.new()
	root.add_child(actor)
	actor.spawn({"hero_id": "fenn", "id": "0", "appearance": build, "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	actor.bones._time = 0.
	actor.bones.footing = func(at: Vector3) -> float:
		return grade * (at.z - actor.global_position.z)
	var parts: Dictionary = {}
	for label in ["Tail", "Fluke"]:
		var node := actor.rig.find_child(label, true, false) as MeshInstance3D
		var pts := PackedVector3Array()
		for i in node.mesh.get_surface_count():
			pts.append_array(node.mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX])
		parts[actor.bones.find_bone(label)] = pts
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
		for frame in 90:
			if state == "evade":
				actor.position += actor.basis.x * .066
				actor.goal = actor.position
			elif state in ["cruise", "dash", "bank"]:
				if state == "bank":
					actor.rotation.y += .022
				actor.position += actor.basis.z * (.032 if state == "cruise" else .07)
				actor.goal = actor.position
			actor._process(1. / 60.)
			if frame % 6 == 0:
				var low := _clearance(actor, parts, grade)
				highest = maxf(highest, low)
				lowest = minf(lowest, low)
				var landed: bool = state == "down" and frame > 60
				if not is_finite(low) or low < -.035 or low > (.035 if landed else .26):
					failures += 1
					push_error(
						"%s grade %.2f %s frame %d: %.3f m" % [build, grade, state, frame, low]
					)
					break
	actor.free()


func _clearance(actor: Node3D, parts: Dictionary, grade: float) -> float:
	var result := INF
	for bone in parts:
		var pose: Transform3D = actor.rig.global_transform * actor.bones.get_bone_global_pose(bone)
		var vertices: PackedVector3Array = pose * parts[bone]
		for p in vertices:
			result = minf(result, p.y - grade * (p.z - actor.global_position.z))
	return result
