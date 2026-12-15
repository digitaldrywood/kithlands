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
	# Eyes should respond to either side of the visitor and close together.
	var eyes: MeshInstance3D = person.eyes
	for sign_x in [-1., 1.]:
		var index := 2 if sign_x < 0 else 3
		residents._glance(person, Vector3(sign_x, 0, 2), .9, 1.)
		check(eyes.get_blend_shape_value(index) > .4, label + " missed visitor")
		check(eyes.get_blend_shape_value(5 - index) < .01, label + " crossed gaze")
	residents._glance(person, Vector3.RIGHT, .08, 1.)
	check(eyes.get_blend_shape_value(0) > .98, label + " failed blink")
	check(eyes.get_blend_shape_value(3) < .01, label + " gaze through eyelid")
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
	_contacts(person, id, label)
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


func _contacts(person: Dictionary, id: String, label: String) -> void:
	var rig: Node3D = person.rig
	var patch: WARDROBE.Contact = person.contact
	residents._ground(person, Vector3.RIGHT * 15.)
	check(patch.ink == null and patch.mesh == residents._halo, label + " distant detail allocated")
	residents._ground(person, Vector3.ZERO)
	check(patch.mesh == residents._soles and patch.material_override == patch.ink, label + " missing contact")
	var left: Vector4 = patch.ink.get_shader_parameter("heel_l")
	var right: Vector4 = patch.ink.get_shader_parameter("heel_r")
	check(left.x < -.05 and right.x > .05, label + " crossed contacts")
	if id != "fenn":
		check(absf(left.z) < .01 and absf(right.z) < .01, label + " incorrect heel heights")
	var toe: Vector4 = patch.ink.get_shader_parameter("toe_l")
	POSE.pose(rig, .13, true, 0., false)
	residents._ground(person, Vector3.ZERO)
	var moved: Vector4 = patch.ink.get_shader_parameter("toe_l")
	check(toe.distance_to(moved) > .04, label + " frozen foot shadow")
	residents.elevation = func(at: Vector3) -> float: return .08 * at.x - .14 * at.z
	rig.position = Vector3(1., 0., 2.)
	for yaw in [.71, -1.2]:
		rig.rotation.y = yaw
		residents._ground(person, Vector3.ZERO)
		var corner := patch.to_global(Vector3(.42, -patch.HEIGHT, -.36))
		check(absf(corner.y - residents.elevation.call(corner)) < .001, label + " detached on bank")
	residents.elevation = Callable()
	rig.position = Vector3.ZERO
	rig.rotation.y = 0.
	residents._ground(person, Vector3.RIGHT * 15.)
	check(patch.material_override == residents._shadow and patch.basis == Basis.IDENTITY, label + " fallback")
	rig.hide()
	residents._ground(person, Vector3.ZERO)
	check(patch.mesh == residents._halo and not patch.is_visible_in_tree(), label + " hidden projection")
	rig.show()


func _flight(id: String) -> void:
	var wildlife := residents._wildlife
	wildlife.populate(id, Vector2.ZERO)
	var group: Dictionary = wildlife._flocks.back()
	var first: MeshInstance3D = group.animals[0].body
	var sibling: MeshInstance3D = group.animals[1].body
	check(first.mesh == sibling.mesh, id + " duplicated flock geometry")
	var limb: MeshInstance3D = group.animals[0].limbs[0]
	wildlife.follow(Vector3.ZERO, 1.21)
	var raised := limb.basis
	wildlife.follow(Vector3.ZERO, 1.58)
	check(not raised.is_equal_approx(limb.basis), id + " tail or wing stuck")
	if id in ["brin", "oren", "rook"]:
		check(group.animals.size() == 3 and group.animals[0].rear.size() == 2, id + " flight rig")
		var rear: MeshInstance3D = group.animals[0].rear[0]
		check(rear.mesh == group.animals[1].rear[1].mesh, id + " duplicated rear wing")
		check(not rear.basis.is_equal_approx(limb.basis), id + " paired wing phase")
		var least := INF
		for frame in 240:
			wildlife.follow(Vector3(5., 0., 0.), frame / 12.)
			for i in 3:
				var a: Node3D = group.animals[i].body
				var b: Node3D = group.animals[(i + 1) % 3].body
				least = minf(least, a.position.distance_to(b.position))
		check(least > .68, id + " overlapping flight %.2f" % least)
		group.lift = -1.
		wildlife.follow(Vector3(5., 0., 0.), 1., {"weather": "Rain"})
		check(absf(first.global_position.y - .089 * first.scale.y) < .001, id + " rain roost")
		group.lift = 1.
		wildlife.follow(group.root.position, 1., {"weather": "Rain"})
		check(first.global_position.y > 1., id + " did not flee")
		wildlife.follow(Vector3(40., 0., 0.), 1.)
		check(not group.root.visible, id + " distant insects still rendering")
	if not group.fish:
		# Start at rest, off the player's path, under a full night sky.
		group.lift = -1.
		wildlife.follow(Vector3(5, 0, 0), 4., {"watch": 3})
		var low := INF
		var parts := first.find_children("*", "MeshInstance3D", true, false)
		parts.append(first)
		for part: MeshInstance3D in parts:
			var vertices: PackedVector3Array = part.mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]
			for v in vertices:
				low = minf(low, part.to_global(v).y)
		check(absf(low) < .012, id + " incorrect roost height %.4f" % low)
	wildlife.unload(id)
	check(wildlife._flocks.is_empty(), id + " flock persisted after departure")


func _run() -> void:
	for role in WARDROBE.CUTS:
		var identities := {}
		for i in 24:
			var key := "%s:%d" % [role, i]
			var identity := WARDROBE._portrait(role, absi(key.hash()))
			identities[identity] = true
			check(
				identity == WARDROBE._portrait(role, absi(key.hash())), role + " changed on revisit"
			)
		check(identities.size() > 16, role + " repeated portraits")
	root.add_child(residents)
	for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
		_flight(id)
		for role in WARDROBE.CUTS:
			_inspect(id, role)
		residents.unload(id)
		await process_frame
	_flight("delta")
	check(residents.locals.is_empty(), "residents retained after departure")
	if not failed:
		print(
			"54 civic fittings, sole contacts, greetings, nine night shifts and ten flocks verified."
		)
	quit(1 if failed else 0)
