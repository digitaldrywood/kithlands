extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd"
const WARDROBE := preload("res://region_residents.gd")
const POSE := preload("res://pose.gd")
var residents := WARDROBE.new()
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, issue: String) -> void:
	if not ok:
		push_error(issue)
		failed = true


func _whiskers(node: MeshInstance3D) -> int:
	var mesh := node.mesh
	for i in mesh.get_surface_count():
		if mesh.surface_get_material(i).resource_name.ends_with("locks"):
			var data := mesh.surface_get_arrays(i)
			var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
			var indices: PackedInt32Array = data[Mesh.ARRAY_INDEX]
			var below := 0
			for j in indices:
				if points[j].y < .051 and points[j].z > .058:
					below += 1
			return below
	return -1


func _inspect(id: String, role: String) -> void:
	residents._person(id, Vector3.ZERO, 0, role)
	var person: Dictionary = residents.locals.back()
	var rig: Node3D = person.rig
	var body: Node3D = person.body
	var label := "%s %s" % [id, role]
	if id == "alden":
		var whiskers := _whiskers(body.get_node("Cowl"))
		if role in ["Courier", "Weaver", "Warden"]:
			check(whiskers == 0, label + " facial hair cutting through the jaw")
		else:
			check(whiskers > 0, label + " original beard lost")
	var hand: MeshInstance3D = person.hand
	check(hand.mesh == body.get_node("GloveL/WristL").mesh, label + " duplicated grip")
	check(hand.find_blend_shape_by_name("Release") == 0, label + " wrong open-palm shape")
	if id not in ["oren", "kest", "fenn"]:
		for side in ["L", "R"]:
			var boot: MeshInstance3D = body.get_node("Thigh" + side + "/Boot" + side)
			check(not boot.mesh, label + " military boot retained")
			var shoe := boot.get_child(0) as MeshInstance3D
			var low := shoe.to_global(shoe.mesh.get_aabb().position)
			check(absf(low.y) < .002, label + " floating sole %.4f" % low.y)
	person.greeted = 1.
	POSE.pose(rig, 2., false, 0., false)
	residents._gesture(person, 2.)
	check(hand.get_blend_shape_value(0) > .91, label + " did not wave")
	POSE.pose(rig, 7., false, 0., false)
	residents._gesture(person, 7.)
	check(hand.get_blend_shape_value(0) < .01, label + " wave stuck")
	if role == "Courier":
		var item: MeshInstance3D = person.prop
		var scroll := item.mesh
		var grip := item.position
		residents._shift(person, 8., 2, .74)
		check(item.mesh != scroll and item.position == grip, label + " incorrect night grip")
		check(absf(item.mesh.get_aabb().end.y) < .023, label + " detached lantern")
		residents._shift(person, 12., 0, 0.)
		check(item.mesh == scroll and item.position == grip, label + " failed morning swap")


func _run() -> void:
	root.add_child(residents)
	for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
		for role in WARDROBE.CUTS:
			_inspect(id, role)
		residents.unload(id)
		await process_frame
	check(residents.locals.is_empty(), "residents retained after departure")
	if not failed:
		print(
			"54 civic fittings, sole contacts, greeting poses and all nine night shifts verified."
		)
	quit(1 if failed else 0)
