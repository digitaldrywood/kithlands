extends SceneTree
## Run after importing the rigs. The encounter kind selects physical anatomy.
## Exercise server-driven phase progression, retreat and same-model repaint.
const ACTOR := preload("res://field_actor.gd")


func _initialize() -> void:
	call_deferred("run")


func run() -> void:
	var data_root: String = get_script().resource_path.get_base_dir().get_base_dir().path_join(
		"shared"
	)
	var count := 0
	for group in ["combat", "wilderness", "reckoning"]:
		var file := data_root.path_join("field_" + group + ".json")
		var foes: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(file)).foes
		for id in foes:
			var spec: Dictionary = foes[id]
			if not spec.has("phases") and not spec.has("livery"):
				continue
			var actor := ACTOR.new()
			root.add_child(actor)
			var frame := {
				"kind": id,
				"id": "specimen",
				"x": 0.,
				"z": 0.,
				"hp": 1,
				"name": spec.name,
				"level": 1,
				"cast": "",
				"phase": 1
			}
			for field in ["livery", "model"]:
				if spec.has(field):
					frame[field] = spec[field]
			actor.spawn(frame, true)
			var valid := _verify(actor, frame, spec.get("phases", []).size())
			actor.free()
			if not valid:
				push_error("Missing or stale boss geometry for " + id)
				quit(1)
				return
			count += 1
	print("Checked %d encounter rigs through all phases and reset." % count)
	quit()


func _verify(actor: Node3D, frame: Dictionary, phases: int) -> bool:
	var parts := actor.rig.find_children(frame.kind + "__*", "MeshInstance3D", true, false) as Array
	if parts.is_empty():
		return false
	var sequence := range(1, phases + 1)
	sequence.append(1)
	for stage in sequence:
		frame.phase = stage
		actor.update(frame, true, 1., null)
		actor.attack = .8
		actor._process(.05)
		var active := 0
		for piece: MeshInstance3D in parts:
			if not piece.get_meta("regalia", false) or not piece.global_transform.is_finite():
				return false
			if piece.has_meta("stage") and piece.visible:
				if piece.get_meta("stage") != stage:
					return false
				active += 1
		if (stage > 1) != (active > 0):
			return false
	if frame.kind == "warden_hound":
		# The Pale Runner uses the same livery on the same rig.
		frame.kind = "wolf"
		actor.update(frame, true, 1., null)
		return (
			actor.rig.find_child("warden_hound__*", true, false) == null
			and actor.rig.find_child("E" + frame.livery + "_*", true, false) != null
		)
	return true
