extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_reversal_test.gd"
## An exaggerated cross-slope exercises nonuniform rig scales and shoe pitches.
const ACTOR := preload("res://field_actor.gd")
const STEP := 1. / 60.
var drift := 0.
var jump := 0.
var low := INF
var high := -INF
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, reason: String) -> void:
	if not ok:
		failed = true
		push_error(reason)


func _height(p: Vector3) -> float:
	return p.x * .14 + p.z * .24


func _run() -> void:
	var path: String = get_script().resource_path.get_base_dir().get_base_dir()
	var roster: Array = JSON.parse_string(
		FileAccess.get_file_as_string(path.path_join("shared/field_roster.json"))
	)
	var classes := {}
	for row in roster:
		classes[row.trait] = row
	var count := 0
	for hero in roster:
		for trait_id in hero.paths:
			var actor := ACTOR.new()
			root.add_child(actor)
			actor.spawn({"hero_id": hero.id, "id": "0", "x": 0., "z": 0.}, false)
			actor.set_process(false)
			actor.rotation.y = 0.
			var card: Dictionary = classes[trait_id].duplicate()
			card.starter_armor = card.get("starter_armor", card.armor_type)
			var boot := {
				"role": card.role,
				"equipped": true,
				"slot": "feet",
				"rarity": "Rare",
				"armor_type": card.armor_type
			}
			actor.attire.refresh([boot], card.role, card.title, card)
			actor.bones.career = card.title
			actor.bones.robed = actor.attire._armor == "Cloth"
			actor.bones.footing = func(p: Vector3) -> float: return _height(p) - actor.position.y
			_measure(actor, hero.id + " " + card.title)
			actor.free()
			count += 1
	_check(count >= 27, "Incomplete roster")
	print(
		(
			"%d reversals, worst plant %.5f m, swing %.3f m, sole %.4f to %.4f m"
			% [count, drift, jump, low, high]
		)
	)
	quit(int(failed))


func _sole(bones: Skeleton3D, side: String) -> PackedVector3Array:
	var shoe := bones.get_node("DressSole" + side + "/FittedFeet") as MeshInstance3D
	var verts := PackedVector3Array()
	if shoe.visible and shoe.mesh:
		for j in shoe.mesh.get_surface_count():
			for point: Vector3 in shoe.mesh.surface_get_arrays(j)[Mesh.ARRAY_VERTEX]:
				if point.y < -.04:
					verts.append(shoe.transform * point)
	_check(not verts.is_empty(), "Equipped sole missing: " + side)
	return verts


func _measure(actor: Node3D, label: String) -> void:
	var bones = actor.bones
	var soles: Array[PackedVector3Array] = []
	if not bones._swimmer:
		soles = [_sole(bones, "L"), _sole(bones, "R")]
	var fixed := [false, false]
	var prev := [Vector3.ZERO, Vector3.ZERO]
	var samples := 0
	for speed: float in [0., 1.7, 4.1, -1.8, 0.]:
		for k in 70:
			actor.position.z += speed * STEP
			actor.position.y = _height(actor.position)
			bones.animate(STEP, minf(absf(speed), 1.), 0., false, false, true)
			for i in soles.size():
				var leg: Dictionary = bones._legs[i]
				var ankle: Transform3D = (
					bones.global_transform * bones.get_bone_global_pose(leg.foot)
				)
				var contact := INF
				var points: PackedVector3Array = ankle * soles[i]
				for pt in points:
					contact = minf(contact, pt.y - _height(pt))
				low = minf(low, contact)
				var delta: float = prev[i].distance_to(ankle.origin)
				if k > 0:
					jump = maxf(jump, delta)
				if leg.fixed:
					high = maxf(high, contact)
					if fixed[i]:
						drift = maxf(drift, delta)
						samples += 1
				prev[i] = ankle.origin
				fixed[i] = leg.fixed
	if bones._swimmer:
		_check(bones.get_bone_global_pose(bones.find_bone("Fluke")).is_finite(), label + " fluke")
		return
	_check(samples > 48, label + " missing contact")
	_check(low > -.004 and high < .007, label + " sole separated from plane")
	_check(drift < .004, label + " boot slid during support")
	_check(jump < .235, label + " discontinuous reversal")
