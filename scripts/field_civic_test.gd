extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd"
const WARDROBE := preload("res://region_residents.gd")
const POSE := preload("res://pose.gd")
const GRADES := preload("res://homeland_grade.gd")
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
	if id in ["rook", "fenn", "oren"]:
		var code := WARDROBE._portrait(role, absi(("%s:%s:0:0" % [id, role]).hash()))
		var tone: Color = preload("res://lineage_style.gd").SKIN[int(code[2])]
		var targets := ["GloveL/WristL", "GloveR/WristR/Palm"]
		if id == "oren":
			targets.append_array(["ThighL/BootL", "ThighR/BootR"])
		if id == "fenn":
			targets.append("Tail")
		for path in targets:
			var part: MeshInstance3D = body.get_node(path)
			var matched := false
			for i in part.mesh.get_surface_count():
				var mat := part.mesh.surface_get_material(i)
				if mat.resource_name not in ["skin", "Obsidian"] and not (id == "oren" and mat.resource_name == "cloth"):
					continue
				var active := part.get_active_material(i) as StandardMaterial3D
				matched = true
				check(active and active.albedo_color.srgb_to_linear().is_equal_approx(tone), label + " changed " + mat.resource_name + " on " + path)
			check(matched, label + " skin mismatch on " + path)
	var source_hand: ArrayMesh = body.get_node("GloveL/WristL").mesh
	check(hand.mesh == WARDROBE.FINISH.mirrored(source_hand), label + " duplicated grip")
	check(hand.basis.determinant() > 0., label + " reversed hand lighting")
	for surface in source_hand.get_surface_count():
		var keys := source_hand.surface_get_blend_shape_arrays(surface)
		var mirrored := hand.mesh.surface_get_blend_shape_arrays(surface)
		for key in keys.size():
			var error := 0.
			var points: PackedVector3Array = keys[key][Mesh.ARRAY_VERTEX]
			var other: PackedVector3Array = mirrored[key][Mesh.ARRAY_VERTEX]
			for i in points.size():
				error = maxf(error, other[i].distance_to(points[i] * Vector3(-1, 1, 1)))
			check(error < .001, label + " reflected fingers %.5f" % error)
	check(hand.find_blend_shape_by_name("Release") == 0, label + " wrong open-palm shape")
	if id not in ["oren", "kest", "fenn"]:
		for side in ["L", "R"]:
			var boot: MeshInstance3D = body.get_node("Thigh" + side + "/Boot" + side)
			check(not boot.mesh, label + " military boot retained")
			var shoe := boot.get_child(0) as MeshInstance3D
			check(shoe.basis.determinant() > 0., label + " reversed boot lighting")
			var low := shoe.to_global(shoe.mesh.get_aabb().position)
			check(absf(low.y) < .002, label + " floating sole %.4f" % low.y)
	for side in ["L", "R"]:
		var sleeve := body.get_node("Glove" + side + "/Sleeve") as MeshInstance3D
		check(sleeve != null and sleeve.basis.determinant() > 0., label + " reversed sleeve lighting")
	_contacts(person, id, label)
	person.greeted = 1.
	POSE.pose(rig, 2., false, 0., false)
	residents._gesture(person, 2.)
	check(hand.get_blend_shape_value(0) > .91, label + " did not wave")
	var palm := rig.global_basis.inverse() * hand.global_basis
	check(-palm.x.z > .65, label + " edge-on greeting %.3f" % -palm.x.z)
	check((hand.basis * WARDROBE.FOREARM).is_equal_approx(WARDROBE.FOREARM), label + " palm left forearm")
	POSE.pose(rig, 7., false, 0., false)
	residents._gesture(person, 7.)
	check(hand.get_blend_shape_value(0) < .01 and hand.basis.is_equal_approx(Basis.IDENTITY), label + " wave stuck")
	for hz in [30, 60, 120]:
		_conversation(person, label, hz)
		_eye_contact(person, label, hz)
	if role == "Courier":
		var item: MeshInstance3D = person.prop
		var scroll := item.mesh
		var grip := item.position
		residents._shift(person, 8., 2, .74, 1. / 60.)
		check(item.mesh != scroll and item.position == grip, label + " incorrect night grip")
		check(absf(item.mesh.get_aabb().end.y) < .023, label + " detached lantern")
		for tick in 60:
			POSE.traveler_pose(rig, 12. + tick / 60., 0., 0.)
			residents._shift(person, 12. + tick / 60., 0, 0., 1. / 60.)
		check(item.mesh == scroll and item.position == grip, label + " failed morning swap")
		if id in ["alden", "fenn"]:
			for hz in [30, 60, 120]:
				_courier_route(person, id, hz)


func _eye_contact(person: Dictionary, label: String, hz: int) -> void:
	var eyes: MeshInstance3D = person.eyes
	var head: Node3D = eyes.get_parent()
	var dt := 1. / hz
	var camera_center := Vector3(-1., 0., 2.)
	var visitor := Vector3(.8, 0., 2.)
	var peak := 0.
	var error := 0.
	var travel := 0.
	var face_y := eyes.to_global(eyes.get_aabb().get_center()).y
	person.speaking = true
	for i in 3 * hz:
		var t := i * dt
		if i < 2 * hz:
			person.listener = visitor + Vector3.UP * (face_y + (1.25 if i < hz else -.65))
		elif i == 2 * hz:
			person.erase("speaking")
			person.erase("listener")
		var last := head.rotation.x
		residents._glance(person, camera_center, .8, 1. - exp(-5. * dt))
		residents._receive(person, camera_center, t, dt)
		if i < 2 * hz:
			peak = maxf(peak, eyes.get_blend_shape_value(3))
			if i > 0:
				travel = maxf(travel, absf(angle_difference(last, head.rotation.x)) / dt)
		if i == hz - 1 or i == 2 * hz - 1:
			var aim: Vector3 = person.listener - eyes.to_global(eyes.get_aabb().get_center())
			error = maxf(error, head.global_basis.z.angle_to(aim))
			check(eyes.get_blend_shape_value(2) + eyes.get_blend_shape_value(3) < .23, label + " lingering glance")
	var result := "%s %d Hz aim %.4f eye %.4f speed %.4f" % [label, hz, error, peak, travel]
	print(result)
	check(error < .15 and peak > .22 and travel < 7., result)
	check(not person.has("inclination"), label + " retained nod")


func _conversation(person: Dictionary, label: String, hz: int) -> void:
	var rig: Node3D = person.rig
	var body: Node3D = person.body
	var head: Node3D = body.get_node("Cowl")
	var wrist: Node3D = body.get_node("GloveL/WristL")
	var tool: Node3D = person.prop
	var dt := 1. / hz
	var marks := {}
	var pause := 0.
	var spin := 0.
	var drift := 0.
	var error := 0.
	var resumed := 0.
	var speed := 0.
	var rotating: bool = person.role in ["Weaver", "Miner"]
	var peak_turn := 0.
	rig.rotation.y = 0.
	person.pause = 0.
	person.greeted = .5
	if rotating:
		for start in [1.25, 5.75]:
			var rest := 0.
			var motion := 0.
			for frame in hz / 2:
				residents._receive(person, Vector3.BACK * 2., start + frame * dt, dt)
				if not frame:
					rest = tool.rotation.y
				motion = maxf(motion, absf(angle_difference(rest, tool.rotation.y)))
			check(motion < .001, "%s tool turned %.3f at rest %.2f" % [label, motion, start])
	for frame in 4 * hz:
		var t := frame * dt
		var yaw := .48 * sin(t * 2.5) if t >= 1. else 0.
		var visitor := Vector3(sin(yaw), 0., cos(yaw)) * 2.
		person.speaking = t >= .75 and t < 3.
		var before := wrist.rotation.x
		var yaw_before := tool.rotation.y
		residents._receive(person, visitor, t, dt)
		if frame:
			speed = maxf(speed, absf(before - wrist.rotation.x) * hz)
			peak_turn = maxf(peak_turn, absf(angle_difference(yaw_before, tool.rotation.y)) * hz)
		if t >= 1.5 and t < 3.:
			if frame == hz * 3 / 2:
				pause = tool.rotation.y
			spin = maxf(spin, absf(angle_difference(pause, tool.rotation.y)))
			var gaze := rig.rotation.y + body.rotation.y + head.rotation.y
			error = maxf(error, absf(angle_difference(yaw, gaze)))
			for side in ["L", "R"]:
				var boot := body.get_node_or_null("Thigh" + side + "/Boot" + side) as Node3D
				if not boot:
					continue
				var toe := boot.to_global(Vector3(0., -.47, .18))
				if marks.has(side):
					drift = maxf(drift, toe.distance_to(marks[side]))
				marks[side] = toe
		if t > 3.5:
			resumed = maxf(resumed, absf(angle_difference(pause, tool.rotation.y)))
	check(error < .14 and drift < .001 and speed < 8., "%s %d Hz gaze %.3f drift %.4f wrist %.2f" % [label, hz, error, drift, speed])
	if rotating:
		check(peak_turn < 4. and spin < .001 and resumed > (.9 if person.role == "Weaver" else .3), "%s tool peak %.3f paused %.4f resumed %.3f" % [label, peak_turn, spin, resumed])
	person.erase("speaking")


func _mounted_visitor(person: Dictionary, model: String, direction: float, fore: bool) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	mount.position.z = -1. if fore else 1.
	check(mount.setup(model), model + " missing mount")
	var rig: Node3D = person.rig
	person.route = 0. if direction > 0. else 5.5
	rig.position.x = -1.5 * direction
	var closest := INF
	var advance := 0.
	var previous := -1.5
	var dt := 1. / 60.
	for frame in 360:
		var t := frame * dt
		mount.rotation.y = direction * .45 * (1. - smoothstep(0., .6, t))
		mount.position.x = 5. * direction * smoothstep(2., 3., t)
		mount.advance(dt, Vector3.ZERO)
		var visitors: Array[Rect2] = [residents.visitor_bounds(mount.position)]
		mount.append_footprint(visitors)
		residents._courier(person, t, dt, 1, visitors)
		var x := rig.position.x * direction
		advance = maxf(advance, absf(x - previous) / dt)
		previous = x
		if frame == 110:
			for part in mount._barrel.find_children("*", "MeshInstance3D", true, false):
				var transform: Transform3D = part.global_transform
				for surface in part.mesh.get_surface_count():
					for vertex in part.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]:
						var delta: Vector3 = transform * vertex - rig.position
						if delta.y <= 2.:
							closest = minf(closest, Vector2(delta.x, delta.z).length())
			check(x < -.45, model + " walked through mount")
	var label := "%s %s direction %d clearance %.3f speed %.3f" % [model, "head" if fore else "tail", direction, closest, advance]
	print(label)
	check(closest > .30 and previous > 1.49 and advance < 1.12, label)
	mount.free()


func _courier_paths(id: String) -> void:
	residents._person(id, Vector3.ZERO, 2, "Courier")
	var courier: Dictionary = residents.locals.back()
	courier.contact.bind(courier.body)
	for hz in [30, 60, 120]:
		_courier_route(courier, id, hz)
	if id == "alden":
		for model in preload("res://field_mount.gd").GAITS:
			for direction in [-1., 1.]:
				for fore in [true, false]:
					_mounted_visitor(courier, model, direction, fore)
	for hz in [30, 60, 120]:
		for direction in [-1., 1.]:
			_courier_crossing(courier, id, hz, direction)
			_courier_crossing(courier, id, hz, direction, true)
			for offset in [-.42, 0., .63]:
				_courier_yield(courier, id, hz, direction, offset)


func _courier_stage(out: String, eye: Vector3, focus: Vector3) -> void:
	DirAccess.make_dir_recursive_absolute(out)
	var camera := Camera3D.new()
	var stage := SubViewport.new()
	stage.size = Vector2i(672, 480)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	residents.reparent(stage)
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.size = 3.7
	camera.position = eye
	camera.look_at(focus)
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("273240"))


func _courier_passing(id: String, hz: int, direction: float, out: String) -> void:
	residents._paths.assign([Rect2(-4., -2., 8., 4.)])
	residents._blocks.assign([Rect2(-4., -.95 if direction > 0. else .4, 8., .55)])
	residents._person(id, Vector3.ZERO, 2, "Courier")
	var person: Dictionary = residents.locals.back()
	var rig: Node3D = person.rig
	person.contact.bind(person.body)
	person.route = 1.5 if direction > 0. else 7.
	rig.rotation.y = direction * PI * .5
	var dt := 1. / hz
	var closest := INF
	var speed := 0.
	var blocked := 0.
	var contact := 0.
	var footprints := {}
	var slide := 0.
	var actor: Dictionary
	if out and hz == 60 and direction > 0.:
		residents._person("alden", Vector3.ZERO, 0, "Trader")
		actor = residents.locals.back()
		actor.rig.rotation.y = -PI * .5
	for frame in 4 * hz:
		var t := frame * dt
		var visitor := Vector3(direction * (2.5 - 4.6 * t), 0., 0.)
		var previous := rig.position
		residents._courier(person, t, dt, 1, [residents.visitor_bounds(visitor)])
		closest = minf(closest, rig.position.distance_to(visitor))
		blocked = maxf(blocked, -direction * rig.position.z)
		speed = maxf(speed, previous.distance_to(rig.position) / dt)
		if id != "fenn" and absf(rig.position.z) > .01:
			residents._ground(person, rig.position)
			var sole := INF
			var drift := INF
			for part in ["heel_l", "heel_r", "toe_l", "toe_r"]:
				var point: Vector4 = person.contact.ink.get_shader_parameter(part)
				sole = minf(sole, absf(point.z))
				var at: Vector3 = person.contact.to_global(Vector3(point.x, point.z - WARDROBE.Contact.HEIGHT, point.y))
				if footprints.has(part) and absf(point.z) < .012:
					drift = minf(drift, at.distance_to(footprints[part]) * hz)
				footprints[part] = at
			if is_finite(drift):
				slide = maxf(slide, drift)
			contact = maxf(contact, sole)
		if actor and frame in [4, 15, 23, 30, 37, 45, 61, 85, 118, 158]:
			actor.rig.position = visitor
			POSE.pose(actor.rig, t, true, t * 16., false)
			residents._ground(actor, rig.position)
			residents._ground(person, visitor)
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("%s-pass-%03d.png" % [id, frame])
			check(residents.get_viewport().get_texture().get_image().save_png(path) == OK, path)
	if actor:
		residents.locals.pop_back()
		actor.rig.free()
	var label := "%s passing %d Hz direction %.0f gap %.3f speed %.3f contact %.4f slide %.3f" % [id, hz, direction, closest, speed, contact, slide]
	print(label)
	check(closest > .60 and blocked < .001 and speed < 1.90 and contact < .012 and slide < .08, label)
	check(direction * rig.position.x > 1.49 and absf(rig.position.z) < .001, label + " failed to return")
	residents._paths.clear()
	residents._blocks.clear()
	residents.locals.pop_back()
	rig.free()


func _courier_endpoint(id: String, hz: int, side: float, out: String, crowd := false) -> void:
	var endpoint := Vector3(1.5 * side, 0., 0.)
	if side < 0.:
		residents._paths.assign([Rect2(-3., -1., 6., 1.4)])
		residents._blocks.assign([Rect2(-3., -.7, 6., .3)])
	residents._person(id, Vector3.ZERO, 2, "Courier")
	var person: Dictionary = residents.locals.back()
	var rig: Node3D = person.rig
	rig.position = endpoint
	person.route = 3.25 if side > 0. else 8.75
	var dt := 1. / hz
	var clearance := INF
	var speed := 0.
	var acceleration := 0.
	var last_velocity := Vector3.ZERO
	var waiting := Vector3.INF
	var drift := 0.
	var visitor: Dictionary
	var second: Dictionary
	var capture := out != "" and hz == 60 and side > 0.
	if capture:
		residents._person("alden", endpoint, 0, "Trader")
		visitor = residents.locals.back()
		visitor.rig.rotation.y = PI
		if crowd:
			residents._person("rook", endpoint, 0, "Trader")
			second = residents.locals.back()
	for frame in (9 if crowd else 7) * hz:
		var t := frame * dt
		var at := endpoint + Vector3.BACK * 1.75 * (1. - smoothstep(0., 1., t) + smoothstep(3., 4., t))
		var previous := rig.position
		var visitors: Array[Rect2] = [residents.visitor_bounds(at)]
		var late := endpoint + Vector3.FORWARD * (.84 + 2.56 * (1. - smoothstep(1.1, 2.6, t) + smoothstep(4., 5., t)))
		if crowd:
			visitors.append(residents.visitor_bounds(late))
		residents._courier(person, t, dt, 1, visitors)
		residents._ground(person, at)
		var velocity := (rig.position - previous) / dt
		speed = maxf(speed, velocity.length())
		acceleration = maxf(acceleration, velocity.distance_to(last_velocity) / dt)
		last_velocity = velocity
		clearance = minf(clearance, at.distance_to(rig.position))
		if crowd:
			clearance = minf(clearance, late.distance_to(rig.position))
		if t >= (2.65 if crowd else 1.5) and t < 3.:
			if not waiting.is_finite():
				waiting = rig.position
			drift = maxf(drift, waiting.distance_to(rig.position))
		if capture and frame in [0, 30, 54, 90, 126, 174, 222, 261, 330, 402]:
			if crowd:
				second.rig.position = late
				POSE.pose(second.rig, t, false, 0., false)
				residents._ground(second, rig.position)
			visitor.rig.position = at
			POSE.pose(visitor.rig, t, false, 0., false)
			residents._ground(visitor, rig.position)
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("%s-%03d.png" % [id + ("-crowd" if crowd else ""), frame])
			check(residents.get_viewport().get_texture().get_image().save_png(path) == OK, path)
	var label := "%s endpoint %d Hz side %.0f clearance %.3f speed %.3f acceleration %.3f drift %.4f" % [id, hz, side, clearance, speed, acceleration, drift]
	if crowd:
		label += " crowd"
	print(label)
	check(clearance > .66 and speed < 1.25 and acceleration < 10. and drift < .001, label)
	if side < 0.:
		check(absf(waiting.z) < .001 and waiting.x > endpoint.x + .66, label + " stepped outside lane")
		residents._paths.clear()
		residents._blocks.clear()
	check(absf(rig.position.z) < .001 and side * rig.position.x < .4, label + " failed to return")
	if capture:
		if crowd:
			residents.locals.pop_back()
			second.rig.free()
		residents.locals.pop_back()
		visitor.rig.free()
	residents.locals.pop_back()
	rig.free()


func _courier_crossing(person: Dictionary, id: String, hz: int, direction: float, changes := false) -> void:
	var rig: Node3D = person.rig
	var dt := 1. / hz
	person.route = 0. if direction > 0. else 5.5
	var previous := -1.5
	var speed := 0.
	var acceleration := 0.
	var gap := INF
	var drift := 0.
	var held := {}
	var sole_error := 0.
	var patch: WARDROBE.Contact = person.contact
	for frame in 6 * hz:
		var t := frame * dt
		var visitor := Vector3(.18 * direction, 0., maxf(0., .8 + (1. - t) * 3.))
		if t >= 3.:
			visitor.z = 1.4
		var farther := Vector3(direction * 1.2, 0., 0. if t < 3. else 1.4)
		var group: Array[Rect2] = []
		for at in [farther, visitor, Vector3(-1.8 * direction, 0., 0.)]:
			group.append(residents.visitor_bounds(at))
		if direction < 0.:
			group.reverse()
		var watch := 1
		if changes:
			watch = 2 if t >= .45 and t < 3.6 else 1
			residents.report = {"weather": "Rain"} if t >= .8 and t < 4.2 else {}
		residents._courier(person, t, dt, watch, group)
		if changes:
			if frame == roundi(.7 * hz):
				check(is_equal_approx(person.cadence, .71), id + " missed evening pace")
			if frame == 4 * hz:
				check(is_equal_approx(person.cadence, 1.18), id + " missed rain pace")
		var x := direction * rig.position.x
		if t < 3.:
			gap = minf(gap, .18 - x)
		if t >= 1.7 and t < 3. and id != "fenn":
			residents._ground(person, rig.position)
			for side in ["L", "R"]:
				for part in ["heel_", "toe_"]:
					var point: Vector4 = patch.ink.get_shader_parameter(part + side.to_lower())
					sole_error = maxf(sole_error, absf(point.z))
				var boot: Node3D = person.body.get_node("Thigh" + side + "/Boot" + side)
				if not held.has(side):
					held[side] = boot.global_position
				drift = maxf(drift, boot.global_position.distance_to(held[side]))
		var velocity := (x - previous) / dt
		acceleration = maxf(acceleration, absf(velocity - speed) / dt)
		previous = x
		speed = velocity
	var label := "%s crossing %d Hz direction %d gap %.3f acceleration %.3f drift %.5f sole %.5f" % [id, hz, direction, gap, acceleration, drift, sole_error]
	if changes:
		label += " changing watch and rain"
	print(label)
	check(gap >= .559 and previous > 1.49 and acceleration < 10. and drift < .001 and sole_error < .006, label)


func _courier_yield(person: Dictionary, id: String, hz: int, direction: float, offset: float) -> void:
	var rig: Node3D = person.rig
	var dt := 1. / hz
	person.route = 0. if direction > 0. else 5.5
	var closest := INF
	var previous := -1.5
	var speed := 0.
	var acceleration := 0.
	var held := []
	for frame in 6 * hz:
		var t := frame * dt
		var visitor := Vector3(direction * offset, 0., 0. if t < 3. else 1.2)
		residents._courier(person, t, dt, 1, [residents.visitor_bounds(visitor)])
		var x := direction * rig.position.x
		if t < 3.:
			closest = minf(closest, offset - x)
		if t >= 2. and t < 3. and id != "fenn":
			for side in ["L", "R"]:
				var boot: Node3D = person.body.get_node("Thigh" + side + "/Boot" + side)
				if held.size() < 2:
					held.append(boot.global_position)
				else:
					check(boot.global_position.distance_to(held[0 if side == "L" else 1]) < .001, "courier slid while waiting")
		var velocity := (x - previous) / dt
		acceleration = maxf(acceleration, absf(velocity - speed) / dt)
		previous = x
		speed = velocity
	var label := "%s yield %d Hz direction %d offset %.2f gap %.3f acceleration %.3f" % [id, hz, direction, offset, closest, acceleration]
	print(label)
	check(closest >= .749 and previous > 1.49 and acceleration < 9., label)


func _courier_route(person: Dictionary, id: String, hz: int) -> void:
	var rig: Node3D = person.rig
	var body: Node3D = person.body
	var joint: Node3D = body if id == "fenn" else body.get_node("ThighL/BootL")
	var dt := 1. / hz
	var label := "%s courier at %d Hz" % [id, hz]
	var peak_turn := 0.
	var peak_speed := 0.
	var crossing := [0., 0.]
	var previous := 0.
	var mark := Vector3.ZERO
	person.route = 10.5 - dt
	for frame in range(11 * hz + 1):
		var t := frame * dt - .5
		residents._courier(person, 23. + t, dt, 1)
		var angle := joint.rotation.x
		var at := rig.to_local(joint.global_position)
		if frame > 0:
			peak_turn = maxf(peak_turn, absf(angle - previous) / dt)
			peak_speed = maxf(peak_speed, mark.distance_to(at) / dt)
		previous = angle
		mark = at
		var side := 0 if t < 5.5 else 1
		var local := t - side * 5.5
		var facing := 1. if side == 0 else -1.
		if id == "fenn" and absf(local - 3.5) < .001:
			var tail: Node3D = body.get_node("Tail")
			var fin: Node3D = tail.get_node("Fluke")
			var sweep := tail.rotation.y - .17 * sin((23. + t) * 5.4)
			var trail := fin.rotation.y - .35 * sin((23. + t) * 5.4 - 1.25)
			check(-sweep * facing > .18 and -trail * facing > .08, label + " missed shop turn")
		var x := facing * rig.position.x
		if local <= 0. or local >= 3.:
			var stop := -1.5 if local <= 0. else 1.5
			check(absf(x - stop) < .001, label + " missed stop")
			if id == "fenn" or (local >= 4. and local <= 4.5) or local == 0. or local == 3.:
				check(absf(angle - (.03 if id == "fenn" else 0.)) < .001, label + " failed to settle")
		else:
			crossing[side] = maxf(crossing[side], angle)
			if absf(local - 1.5) < .001:
				check(absf(x) < .001, label + " changed pace")
	check(peak_turn < (1.3 if id == "fenn" else 4.5), label + " snapped %.2f rad/s" % peak_turn)
	check(peak_speed < 3.4, label + " joint jumped %.2f m/s" % peak_speed)
	check(minf(crossing[0], crossing[1]) > (.23 if id == "fenn" else .7), label + " lost gait")
	print("%s peak %.2f rad/s, %.2f m/s" % [label, peak_turn, peak_speed])


func _swimmer_turn(hz: int, direction: float) -> void:
	residents._person("fenn", Vector3.ZERO, 0, "Trader")
	var person: Dictionary = residents.locals.back()
	var rig: Node3D = person.rig
	var tail: Node3D = person.body.get_node("Tail")
	var fin: Node3D = tail.get_node("Fluke")
	var speed := 0.
	var acceleration := 0.
	var previous := 0.
	var dt := 1. / hz
	var sweep := 0.
	var trail := 0.
	person.speaking = true
	for frame in 5 * hz:
		var t := frame * dt
		var target := direction * (2.95 if t >= 1. and t < 3. else 0.)
		var before := rig.rotation.y
		residents._receive(person, Vector3(sin(target), 0., cos(target)) * 2., t, dt)
		var rate := angle_difference(before, rig.rotation.y) * hz
		speed = maxf(speed, absf(rate))
		acceleration = maxf(acceleration, absf(rate - previous) * hz)
		previous = rate
		var hip := tail.rotation.y - .17 * sin(t * 5.4)
		var tip := fin.rotation.y - .35 * sin(t * 5.4 - 1.25)
		if frame == 3 * hz / 2:
			sweep = -direction * hip
			check(absf(hip) > absf(tip), "fluke led hips")
		if frame == 7 * hz / 2:
			trail = direction * tip
		if frame == 3 * hz - 1 or frame == 5 * hz - 1:
			check(absf(angle_difference(rig.rotation.y, target)) < .04, "swimmer missed visitor")
			check(absf(hip) < .035 and absf(tip) < .035, "swimmer held turn")
	var label := "Fenn %d Hz side %.0f speed %.3f acceleration %.3f tail %.3f fluke %.3f" % [hz, direction, speed, acceleration, sweep, trail]
	print(label)
	check(speed < 3.6 and acceleration < 16. and sweep > .2 and trail > .1, label)


func _behind_guide(id: String, hz: int, resume: bool) -> void:
	residents._person(id, Vector3.ZERO, 0, "Trader")
	var person: Dictionary = residents.locals.back()
	person.contact.bind(person.body)
	person.guide = "visitor"
	var rig: Node3D = person.rig
	rig.rotation.y = 0.
	if resume:
		person.stride = 0.
		person.resting_guide = true
		person.velocity = Vector3.ZERO
	residents.fellow._guide = {"visit": "visitor", "guide": {"x": 0., "z": -.485}}
	var dt := 1. / hz
	var slip := 0.
	for frame in 2 * hz:
		var front := rig.basis.z
		var start := rig.position
		residents._escort(person, Vector3.ZERO, 1. + frame * dt, dt)
		slip = maxf(slip, (start - rig.position).dot(front))
	var label := "%s %d Hz resume %s" % [id, hz, resume]
	check(slip < .001, label + " guide stepped backward %.4f" % slip)
	check(absf(rig.position.z + .485) < .001, label + " guide failed to depart")
	residents.fellow._guide = {}


func _departure(id: String, hz: int, wave: bool) -> void:
	residents._person(id, Vector3.ZERO, 0, "Trader")
	var person: Dictionary = residents.locals.back()
	person.contact.bind(person.body)
	person.greeted = 0. if wave else -6.
	person.pause = 0.
	residents._gesture(person, 1.)
	var arm: Node3D = person.body.get_node("GloveR")
	var wrist: Node3D = arm.get_node("WristR")
	var start := arm.rotation
	check(start.z > .5 if wave else start.y < -.5, id + " missing departure pose")
	person.guide = "visitor"
	residents.fellow._guide = {"visit": "visitor", "guide": {"x": .5, "z": .3}}
	var dt := 1. / hz
	var palm: MeshInstance3D = person.hand
	var eyes: MeshInstance3D = person.eyes
	var peak := 0.
	var detail_peak := 0.
	for frame in int(hz * .5):
		var twist := palm.quaternion
		var fingers := Vector3(palm.get_blend_shape_value(0), palm.get_blend_shape_value(1), eyes.get_blend_shape_value(1))
		var before := arm.quaternion
		var hand := wrist.quaternion
		residents._escort(person, Vector3.ZERO, 1. + frame * dt, dt)
		peak = maxf(peak, maxf(before.angle_to(arm.quaternion), hand.angle_to(wrist.quaternion)) * hz)
		var next := Vector3(palm.get_blend_shape_value(0), palm.get_blend_shape_value(1), eyes.get_blend_shape_value(1))
		detail_peak = maxf(detail_peak, maxf(twist.angle_to(palm.quaternion), fingers.distance_to(next)) * hz)
	check(not person.has("welcome_pending") and person.greeted < 0., id + " kept a greeting on departure")
	var label := "%s %d Hz wave %s peak %.2f" % [id, hz, wave, peak]
	check(peak < 12., label + " abrupt departure")
	check(detail_peak < 9., label + " abrupt palm or gaze %.2f" % detail_peak)
	check(palm.basis.is_equal_approx(Basis.IDENTITY) and palm.get_blend_shape_value(0) + palm.get_blend_shape_value(1) + eyes.get_blend_shape_value(1) < .001, label + " retained palm or gaze")
	check(absf(arm.rotation.z) + absf(arm.rotation.y) + absf(wrist.rotation.z) < .001, label + " retained gesture")
	residents.fellow._guide = {}


func _visitor_seams(id: String, hz: int) -> void:
	for height in [.035, -.035, .045, -.045]:
		_visitor_seam(id, hz, height)
	for side in [-1., 1.]:
		_visitor_seam(id, hz, .045, side)
	for side in [-1., 0., 1.]:
		_visitor_seam(id, hz, .045, side, 1.43)


func _visitor_seam(id: String, hz: int, height: float, side := 0., turn := 2.95) -> void:
	residents._person(id, Vector3.ZERO, 0, "Trader")
	var person: Dictionary = residents.locals.back()
	var rig: Node3D = person.rig
	var center := absf(person.body.get_node("ThighR").position.x) * rig.scale.x * side
	residents.elevation = func(at: Vector3) -> float: return height * (1. - smoothstep(.015, .09, absf(at.x - center)))
	var patch: WARDROBE.Contact = person.contact
	var dt := 1. / hz
	var gap := 0.
	person.speaking = true
	for frame in 5 * hz:
		var yaw := 0. if frame < hz else (turn if frame < 3 * hz else .1)
		residents._receive(person, Vector3(sin(yaw), 0., cos(yaw)) * 2., frame * dt, dt)
		residents._ground(person, rig.position)
		if person.has("pivot"):
			continue
		for suffix in ["l", "r"]:
			var heel: Vector4 = patch.ink.get_shader_parameter("heel_" + suffix)
			var toe: Vector4 = patch.ink.get_shader_parameter("toe_" + suffix)
			var clearance := INF
			for sample in 33:
				var marker := heel.lerp(toe, sample / 32.)
				var at := patch.to_global(Vector3(marker.x, marker.z - WARDROBE.Contact.HEIGHT, marker.y))
				var separation: float = at.y - residents.elevation.call(at)
				clearance = minf(clearance, separation)
				if frame < hz and sample in [0, 32]:
					gap = maxf(gap, absf(separation))
			gap = maxf(gap, absf(clearance))
	residents.elevation = Callable()
	var label := "%s visitor %d Hz seam %.3f at %.3f turn %.2f gap %.4f" % [id, hz, height, center, turn, gap]
	print(label)
	check(gap < .004, label)


func _cross_slope(id: String, role: String, hz: int) -> void:
	var grade := GRADES.new(id, Vector2.ZERO)
	residents.elevation = func(at: Vector3) -> float: return grade.height(Vector2(at.x, at.z))
	var axis := Vector3(grade.gradient.x, 0., grade.gradient.y).normalized()
	var center := axis * ((grade.offset + grade.rise * .5) / grade.gradient.length())
	residents._person(id, center, 0, role)
	var person: Dictionary = residents.locals.back()
	var rig: Node3D = person.rig
	rig.rotation.y = atan2(-axis.z, axis.x)
	person.speaking = true
	var soles := {}
	var depth := 0.
	var support_error := 0.
	var previous := {}
	var drift := 0.
	var dt := 1. / hz
	var fin_points := PackedVector3Array()
	var tail_points := {}
	var fin_bind := Transform3D.IDENTITY
	var tail: MeshInstance3D = person.body.get_node_or_null("Tail")
	var fin: MeshInstance3D = person.body.get_node_or_null("Tail/Fluke")
	if fin:
		var skin := tail.get_node("Swim/ArticulatedTail") as MeshInstance3D
		fin_bind = skin.skin.get_bind_pose(1)
		for surface in skin.mesh.get_surface_count():
			var arrays := skin.mesh.surface_get_arrays(surface)
			var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
			for i in vertices.size():
				var weight: float = arrays[Mesh.ARRAY_WEIGHTS][i * 4 + 1]
				if not tail_points.has(weight):
					tail_points[weight] = PackedVector3Array()
				tail_points[weight].append(vertices[i])
		check(tail_points.size() > 2, id + " rigid tail")
		for surface in fin.mesh.get_surface_count():
			fin_points.append_array(fin.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX])
		check(not fin_points.is_empty() and not tail_points.is_empty(), id + " missing fin vertices")
	var minimum := INF
	var maximum := -INF
	for tick in 2 * hz:
		var visitor := axis.cross(Vector3.UP) if tick < hz / 2 else -axis.cross(Vector3.UP)
		residents._receive(person, center + visitor * 2., tick * dt, dt)
		residents._ground(person, center)
		if fin:
			var gap := INF
			var tip := fin.global_transform * fin_bind
			for weight: float in tail_points:
				for vertex: Vector3 in tail_points[weight]:
					var at := (tail.global_transform * vertex).lerp(tip * vertex, weight)
					gap = minf(gap, at.y - grade.height(Vector2(at.x, at.z)))
			for p in fin.global_transform * fin_points:
				gap = minf(gap, p.y - grade.height(Vector2(p.x, p.z)))
			minimum = minf(minimum, gap)
			maximum = maxf(maximum, gap)
			continue
		var speed := INF
		var support := INF
		for leg: WARDROBE.CourierLeg in person.legs:
			if not soles.has(leg):
				var points := PackedVector3Array()
				for surface in leg.shoe.mesh.get_surface_count():
					var data := leg.shoe.mesh.surface_get_arrays(surface)
					for vertex: Vector3 in data[Mesh.ARRAY_VERTEX]:
						if vertex.y <= leg.shoe.get_aabb().position.y + .001:
							points.append(vertex)
				check(points.size() >= 2, id + " missing sole vertices")
				soles[leg] = points
			var skin := leg.get_bone_global_pose(1) * leg.get_bone_global_rest(1).affine_inverse()
			var error := 0.
			var planted := leg.shoe.global_transform * skin
			var before: Transform3D = previous.get(leg, planted)
			var slide := 0.
			for vertex: Vector3 in soles[leg]:
				var point := planted * vertex
				slide = maxf(slide, point.distance_to(before * vertex) * hz)
				var gap := point.y - float(residents.elevation.call(point))
				depth = maxf(depth, -gap)
				error = maxf(error, absf(gap))
			previous[leg] = planted
			speed = minf(speed, slide)
			support = minf(support, error)
		drift = maxf(drift, speed)
		support_error = maxf(support_error, support)
	var label := "%s %s %d Hz buried %.4f m, support error %.4f m, drift %.3f m/s" % [id, role, hz, depth, support_error, drift]
	if fin:
		label = "%s %s %d Hz tail clearance %.4f..%.4f m" % [id, role, hz, minimum, maximum]
		check(minimum > 0. and maximum < .4, label)
	else:
		check(depth < .003 and support_error < .003 and drift < .13, label)
	print(label)
	residents.unload(id)
	residents.elevation = Callable()


func _ride_past(id: String, hz: int) -> void:
	residents._person(id, Vector3.ZERO, 0, "Trader")
	var host: Dictionary = residents.locals.back()
	var hand: MeshInstance3D = host.hand
	var dt := 1. / hz
	var wave := 0.
	var missed := 0.
	var center := Vector3(.1, 0., 3.)
	for tick in 2 * hz:
		var t := tick * dt
		var visitor := Vector3(.1, 0., maxf(-3., 3. - 6. * maxf(0., t - .6)))
		residents.visitor_face = visitor + Vector3.UP * 2.6
		center = center.lerp(visitor, 1. - exp(-7. * dt))
		residents._greet(host, center, t, dt)
		if t <= 1.:
			wave = maxf(wave, hand.get_blend_shape_value(0))
		if t >= 1.62:
			missed = maxf(missed, hand.get_blend_shape_value(0))
	check(wave > .91 and missed < .01, "%s %d Hz rode past %.3f then %.3f" % [id, hz, wave, missed])
	residents.visitor_face = Vector3.INF
	residents.locals.pop_back()
	host.rig.free()


func _planted_gesture(role: String) -> void:
	var host := residents.resident("alden", Vector3.ZERO, 0, role, true)
	var reference := residents.resident("alden", Vector3.ZERO, 0, role, true)
	for tick in 150:
		var t := tick / 60.
		var point := Vector3(0., 0., 2.) if tick < 75 else Vector3(2., 0., -1.)
		POSE.pose(reference.rig, t, false, 0., false)
		for entry in [host, reference]:
			entry.speaking = tick >= 40 and tick < 60
			residents._greet(entry, point, t, 1. / 60.)
		for path in ["Cowl", "Mantle", "GloveL/WristL", "GloveR/WristR", "ThighL/BootL", "ThighR/BootR"]:
			var actual: Transform3D = host.body.get_node(path).global_transform
			var expected: Transform3D = reference.body.get_node(path).global_transform
			check(actual.is_equal_approx(expected), "%s planted %s diverged at %d" % [role, path, tick])
	host.rig.free()
	reference.rig.free()


func _greeting(id: String, hz: int, out: String) -> void:
	residents._person(id, Vector3.ZERO, 0, "Trader")
	var host: Dictionary = residents.locals.back()
	var rig: Node3D = host.rig
	var hand: MeshInstance3D = host.hand
	var dt := 1. / hz
	var behind := 0.
	var raised := 0.
	var abandoned := 0.
	var resumed := 0.
	var returned := 0.
	var peak := 0.
	for tick in 10 * hz:
		var t := tick * dt
		var away := (t >= 2. and t < 3.) or (t >= 5. and t < 5.5) or (t >= 6.5 and t < 6.6)
		var visitor := Vector3(.16, 0., -8. if away else -2.)
		residents.visitor_face = visitor + Vector3.UP * 1.65
		if (t >= 3. and t < 3.6) or (t >= 8. and t < 8.2):
			host.speaking = true
		else:
			host.erase("speaking")
		var before := hand.get_blend_shape_value(0)
		residents._greet(host, visitor, t, dt)
		var open := hand.get_blend_shape_value(0)
		peak = maxf(peak, absf(open - before) * hz)
		if rig.basis.z.dot(visitor) <= 0.:
			behind = maxf(behind, open)
		if t < 2.:
			raised = maxf(raised, open)
		elif t >= 2.55 and t < 3.:
			abandoned = maxf(abandoned, open)
		elif (t >= 3.6 and t < 5.) or t >= 8.5:
			resumed = maxf(resumed, open)
		elif t >= 7.6:
			returned = maxf(returned, open)
		if out and tick in [24, 60, 105, 128, 155, 235]:
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("welcome-%03d.png" % tick)
			check(residents.get_viewport().get_texture().get_image().save_png(path) == OK, path)
	var label := "%s %d Hz behind %.3f raised %.3f departed %.3f after dialogue %.3f returned %.3f peak %.3f" % [id, hz, behind, raised, abandoned, resumed, returned, peak]
	print(label)
	check(behind < .01 and raised > .91 and abandoned < .01 and resumed < .01 and returned > .91 and peak < 4.5, label)
	residents.visitor_face = Vector3.INF
	residents.locals.pop_back()
	rig.free()


func _arrival(id: String, hz: int, speed: float, side: float) -> void:
	residents._person(id, Vector3.ZERO, 1, "Trader")
	var host: Dictionary = residents.locals.back()
	host.talk_site = "detour_" + id + "_0"
	var rig: Node3D = host.rig
	var dt := 1. / hz
	var peak := 0.
	var bearing := 3.1 * side
	var direction := Vector3(sin(bearing), 0., cos(bearing))
	var frames := ceili(12.9 * hz / speed)
	var center := direction * 14.
	for frame in frames + 1:
		var range_m := maxf(1.1, 14. - frame * dt * speed)
		var visitor := direction * range_m
		residents.visitor_face = visitor + Vector3.UP * (2.6 if speed > 5. else 1.7)
		var before := rig.rotation.y
		center = center.lerp(visitor, 1. - exp(-dt * 7.))
		residents._greet(host, center, frame * dt, dt)
		peak = maxf(peak, absf(angle_difference(before, rig.rotation.y)) * hz)
		if range_m > 5.:
			check(not host.has("glance") and not host.close, "Distant visitor triggered close greeting")
	var error := absf(angle_difference(bearing, rig.rotation.y))
	var label := "%s %d Hz %.2f m/s side %.0f error %.3f peak %.3f" % [id, hz, speed, side, error, peak]
	print(label)
	check(host.close and error < .2 and peak < 4., label)
	residents.visitor_face = Vector3.INF
	residents.locals.pop_back()
	rig.free()


func _visitor_turn(id: String, hz: int, grade: Vector2) -> void:
	residents.elevation = func(at: Vector3) -> float: return grade.x * at.x + grade.y * at.z
	var standing := 0.
	residents._person(id, Vector3.ZERO, 0, "Trader")
	var person: Dictionary = residents.locals.back()
	var rig: Node3D = person.rig
	var patch: WARDROBE.Contact = person.contact
	var dt := 1. / hz
	var previous := {}
	var drift := 0.
	var rate := 0.
	var lift := [0., 0.]
	person.speaking = true
	for frame in 5 * hz:
		var yaw := 0. if frame < hz else (2.95 if frame < 3 * hz else .1)
		var before := rig.rotation.y
		residents._receive(person, Vector3(sin(yaw), 0., cos(yaw)) * 2., frame * dt, dt)
		residents._ground(person, rig.position)
		rate = maxf(rate, absf(angle_difference(before, rig.rotation.y)) * hz)
		var support := INF
		for i in 2:
			var side := "l" if i == 0 else "r"
			var speed := 0.
			var gap := 0.
			for key in ["heel_" + side, "toe_" + side]:
				var marker: Vector4 = patch.ink.get_shader_parameter(key)
				var at := patch.to_global(Vector3(marker.x, marker.z - WARDROBE.Contact.HEIGHT, marker.y))
				if frame < hz:
					standing = maxf(standing, absf(at.y - residents.elevation.call(at)))
				if previous.has(key):
					speed = maxf(speed, at.distance_to(previous[key]) * hz)
				previous[key] = at
				gap = maxf(gap, absf(marker.z))
				lift[i] = maxf(lift[i], marker.z)
			if gap < .012:
				support = minf(support, speed)
		drift = maxf(drift, support)
		if frame == 3 * hz - 1 or frame == 5 * hz - 1:
			check(absf(angle_difference(rig.rotation.y, yaw)) < .66, id + " missed visitor")
	residents.elevation = Callable()
	var label := "%s visitor %d Hz on %s rate %.3f drift %.3f lift %.3f standing %.4f" % [id, hz, grade, rate, drift, lift.min(), standing]
	print(label)
	check(rate < 4. and drift < .12 and lift.min() > .02 and standing < .012, label)
	person.greeted = 4.
	residents._gesture(person, 5.)
	person.guide = "visitor"
	residents.fellow._guide = {"visit": "visitor", "guide": {"x": .5, "z": .3}}
	check(residents._escort(person, Vector3.ZERO, 5., dt), id + " guide did not leave")
	check(not person.has("turn_angle"), id + " guide still turning")
	check(person.hand.get_blend_shape_value(0) > .9 and person.hand.get_blend_shape_value(0) < .96, id + " guide did not start relaxing fingers")
	residents.fellow._guide = {}
	check(not residents._escort(person, Vector3.ZERO, 5. + dt, dt), id + " did not resume greeting")
	for leg in person.legs:
		check(leg.shoe.skin.get_bind_count() == 3 and leg.find_bone("Thigh") == 2, id + " missing cuff bind")
		check(leg.get_bone_pose_rotation(2).is_equal_approx(Quaternion.IDENTITY), id + " retained knee bend")
		check(leg.correction == Transform3D.IDENTITY and leg.thigh.rotation.y == 0., id + " retained twist")


func _escort_reversals(id: String, hz: int) -> void:
	for interval in [1, 3, 5, 8, 10]:
		await _escort_reversal(id, hz, interval)
	await _escort_reversal(id, hz, 1, 170.)
	await _escort_reversal(id, hz, 1, -170.)


func _escort_reversal(id: String, hz: int, interval: int, angle := 180., out := "") -> void:
	residents._person(id, Vector3.ZERO, 1, "Trader")
	var person: Dictionary = residents.locals.back()
	person.guide = "route"
	var rig: Node3D = person.rig
	person.contact.bind(person.body)
	var target := {"x": 0., "z": 0.}
	residents.fellow._guide = {"visit": person.guide, "guide": target}
	var reverse := 0.
	var sideways := 0.
	var direction := Vector3.BACK.rotated(Vector3.UP, deg_to_rad(angle))
	var speed := 0.
	var lag := 0.
	var rate := 0.
	var dt := 1. / hz
	var report_frames := int(hz / 10.)
	var first_report := hz + interval * report_frames
	var previous_joints := {}
	var sole_speed := 0.
	var knee_speed := 0.
	var pivot_frame := -1
	var frames := 4 * hz + (hz / 2 if interval > 5 else 0)
	for frame in frames:
		var t := frame * dt
		if frame % report_frames == 0 and (frame <= hz or frame >= first_report):
			var point := (Vector3.BACK * minf(1., t) + direction * clampf(t - 1., 0., 2.)) * 4.85
			target.x = point.x
			target.z = point.z
		var at := Vector3(target.x, 0., target.z)
		var previous := rig.position
		var yaw := rig.rotation.y
		residents._escort(person, at + Vector3.FORWARD, t, dt)
		residents._ground(person, Vector3.ZERO)
		if person.has("reversal"):
			pivot_frame = frame
		if frame >= first_report - 1 and (pivot_frame < 0 or frame <= pivot_frame + .15 * hz):
			for leg: WARDROBE.CourierLeg in person.get("legs", []):
				var sole := leg.shoe.global_transform * leg.correction * (Vector3.UP * leg.shoe.get_aabb().position.y) - rig.global_position
				var knee := leg.shin.global_position - rig.global_position
				if previous_joints.has(leg):
					var prior: Array = previous_joints[leg]
					sole_speed = maxf(sole_speed, sole.distance_to(prior[0]) * hz)
					knee_speed = maxf(knee_speed, knee.distance_to(prior[1]) * hz)
				previous_joints[leg] = [sole, knee]
		if out and frame in [153, 155, 156, 157, 158, 161, 166, 199, 200, 201, 202, 205, 209, 213]:
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("%s-launch-%03d.png" % [id, frame])
			check(residents.get_viewport().get_texture().get_image().save_png(path) == OK, path)
		var step := rig.position - previous
		reverse += maxf(0., -step.dot(rig.basis.z.normalized()))
		sideways += absf(step.dot(rig.basis.x.normalized()))
		speed = maxf(speed, step.length() * hz)
		rate = maxf(rate, absf(angle_difference(yaw, rig.rotation.y)) * hz)
		lag = maxf(lag, at.distance_to(rig.position))
	var final := rig.position.distance_to(Vector3(target.x, 0., target.z))
	var label := "%s reversal %d° %d Hz %d ms backward %.3f m sideways %.3f m speed %.3f lag %.3f yaw %.3f final %.4f" % [id, angle, hz, interval * 100, reverse, sideways, speed, lag, rate, final]
	label += " sole %.3f knee %.3f" % [sole_speed, knee_speed]
	print(label)
	check(reverse < .05 and sideways < .3 and speed < 6.5 and lag < 2.6 + (interval - 1) * .485 and rate < 7. and final < .005, label)
	check(pivot_frame >= first_report, label + " missed pivot")
	if id != "fenn":
		check(previous_joints.size() == 2 and sole_speed < 10. and knee_speed < 8.5, label + " discontinuous stride")
	target.x += 9.
	residents._escort(person, Vector3.ZERO, frames * dt, dt)
	check(absf(rig.position.x - target.x) < .001 and person.velocity == Vector3.ZERO, id + " missed a relocation")
	residents.fellow._guide = {}


func _measure_transfer(person: Dictionary, peaks: Array, label: String) -> void:
	var phase := cos(PI * float(person.stride))
	if absf(phase) < .9:
		return
	var body: Node3D = person.body
	var right: Node3D = body.get_node("ThighR")
	var left: Node3D = body.get_node("ThighL")
	var center := body.transform * ((left.position + right.position) * .5)
	var share := center.x / right.position.x * signf(phase)
	var side := 0 if phase < 0. else 1
	peaks[side] = maxf(peaks[side], share)
	check(share > .05 and share < .46, label + " missed supporting hip " + str(share))
	check(absf(body.rotation.z + body.get_node("Cowl").rotation.z) < .01, label + " tilted head")


func _guide_at_home(id: String, hz: int) -> void:
	residents._person(id, Vector3.ZERO, 1, "Trader")
	var person: Dictionary = residents.locals.back()
	person.guide = "route"
	var rig: Node3D = person.rig
	var dt := 1. / hz
	var crowd: Array[Rect2] = [residents.visitor_bounds(Vector3.ZERO)]
	var peak := 0.
	for frame in 6 * hz:
		if frame == 3 * hz:
			crowd.clear()
		var visitor := Vector3.BACK * 2. if crowd.is_empty() else Vector3.ZERO
		var before := rig.position
		if not residents._escort(person, visitor, frame * dt, dt, crowd):
			person.talk_site = person.guide
			residents._greet(person, visitor, frame * dt, dt, crowd)
		peak = maxf(peak, rig.position.distance_to(before) * hz)
		if frame == 3 * hz - 1:
			check(rig.position.length() > .7 and person.get("talk_site") == person.guide, id + " blocked at post")
	check(peak < 2. and rig.position.is_zero_approx() and not person.has("sidestep"), id + " missed post after greeting")


func _escort_passing(id: String, hz: int, wait: float) -> void:
	residents.elevation = func(at: Vector3) -> float: return .09 * at.x - .06 * at.z
	residents._person(id, Vector3.ZERO, 1, "Trader")
	var person: Dictionary = residents.locals.back()
	person.guide = "route"
	var rig: Node3D = person.rig
	var patch: WARDROBE.Contact = person.contact
	patch.bind(person.body)
	var target := {"x": 0., "z": 0.}
	residents.fellow._guide = {"visit": person.guide, "guide": target}
	var gap := INF
	var speed := 0.
	var settled := 0.
	var support := 0.
	var dt := 1. / hz
	var hero := Vector3.BACK * 1.24
	var open_side := 1. if wait > 0. else -1.
	residents._paths.assign([Rect2(-3., -5., 6., 21.)])
	residents._blocks.assign([Rect2(-3. if open_side > 0. else .2, -5., 2.8, 21.)])
	var blocked := false
	for frame in 8 * hz:
		var t := frame * dt
		hero.z = 1.24 + 4.6 * (minf(2., t) - clampf(t - 2. - wait, 0., 2.))
		hero.y = residents.elevation.call(hero)
		if frame % (hz / 10) == 0:
			var delta: float = hero.z - target.z
			target.z += signf(delta) * clampf(absf(delta) - 1.24, 0., .485)
		var previous := rig.position
		var visitor := residents.visitor_bounds(hero)
		residents._escort(person, hero, t, dt, [visitor])
		residents._ground(person, hero)
		var at := Vector2(rig.position.x, rig.position.z)
		blocked = blocked or residents._blocks[0].has_point(at)
		gap = minf(gap, at.distance_to(at.clamp(visitor.position, visitor.end)))
		speed = maxf(speed, previous.distance_to(rig.position) * hz)
		if id != "fenn":
			var grounded := INF
			for side in ["l", "r"]:
				var heel: Vector4 = patch.ink.get_shader_parameter("heel_" + side)
				var toe: Vector4 = patch.ink.get_shader_parameter("toe_" + side)
				grounded = minf(grounded, maxf(absf(heel.z), absf(toe.z)))
			support = maxf(support, grounded)
		if t >= 6.5:
			settled += previous.distance_to(rig.position)
	var label := "passing %s %d Hz wait %.1f gap %.3f speed %.3f settled %.3f support %.3f" % [id, hz, wait, gap, speed, settled, support]
	print(label)
	check(gap > .3 and speed < 8. and settled < .01 and support < .022 and not blocked, label)
	residents.fellow.refresh({"fellow": {"visit": person.guide, "guide": target, "paused": true, "active": false}}, false)
	for frame in 2 * hz:
		var before := rig.position
		residents._escort(person, hero, 8. + frame * dt, dt, [residents.visitor_bounds(hero)])
		residents._ground(person, hero)
		speed = maxf(speed, before.distance_to(rig.position) * hz)
	check(Vector2(rig.position.x, rig.position.z).distance_to(Vector2(target.x, target.z)) < .005 and person.get("resting_guide", false) and speed < 8., label + " missed the pause")
	var stop := rig.position
	var saved := target.duplicate()
	var crowd: Array[Rect2] = [residents.visitor_bounds(stop)]
	person.speaking = true
	for frame in 3 * hz:
		var before := rig.position
		residents._escort(person, stop, 10. + frame * dt, dt, crowd)
		residents._ground(person, stop)
		speed = maxf(speed, before.distance_to(rig.position) * hz)
		blocked = blocked or residents._blocks[0].has_point(Vector2(rig.position.x, rig.position.z))
	var aside := rig.position
	var clearance := Vector2(aside.x, aside.z).distance_to(crowd[0].get_center())
	check(clearance > .7 and clearance <= 1.11 and not blocked, label + " paused clearance %.4f" % clearance)
	check(person.get("talk_site") == person.guide and target == saved, label + " lost paused interaction")
	for frame in hz:
		residents._escort(person, hero, 13. + frame * dt, dt)
		residents._ground(person, hero)
		check(rig.position.distance_to(aside) < .005, label + " left during dialogue")
	person.erase("speaking")
	if wait > 0.:
		residents.fellow.refresh({"fellow": {"visit": person.guide, "guide": target, "paused": false, "active": true}, "combat": true}, false)
	for frame in 4 * hz:
		var before := rig.position
		residents._escort(person, hero, 14. + frame * dt, dt)
		residents._ground(person, hero)
		speed = maxf(speed, before.distance_to(rig.position) * hz)
	check(rig.position.distance_to(stop) < .005 and not person.has("sidestep") and speed < 8., label + " failed return %.4f peak %.3f" % [rig.position.distance_to(stop), speed])
	check(person.has("talk_site") == (wait == 0.) and target == saved, label + " changed guide state")
	residents._paths.clear()
	residents._blocks.clear()
	residents.fellow._paused = false
	residents.fellow._guide = {}
	residents.elevation = Callable()


func _escort_route(id: String, hz: int) -> void:
	residents.elevation = func(at: Vector3) -> float: return .09 * at.x - .06 * at.z
	residents._person(id, Vector3.ZERO, 1, "Trader")
	var person: Dictionary = residents.locals.back()
	person.guide = "route"
	var rig: Node3D = person.rig
	var patch: WARDROBE.Contact = person.contact
	patch.bind(person.body)
	var target := {"x": 0., "z": 0.}
	residents.fellow._guide = {"visit": person.guide, "guide": target}
	var rate := 0.
	var lag := 0.
	var slowest := INF
	var slip := 0.
	var gap := 0.
	var plants := 0
	var corner := 0.
	var braking := 0.
	var peak_gap := 0.
	var counts := [0, 0]
	var transfer := [0., 0.]
	var previous := {}
	var last := {}
	var next := 0.
	var update := 0
	var dt := 1. / hz
	for frame in 6 * hz:
		var t := frame * dt
		if t >= next:
			target.z = minf(t, 2.) * 3.14
			target.x = clampf(t - 2., 0., 1.) * 4.85 + clampf(t - 4., 0., 1.) * 3.14
			next += [.1, .133, .067][update % 3]
			update += 1
		var player := Vector3(target.x + 1., 0., target.z + 1.)
		var before := rig.position
		var yaw := rig.rotation.y
		residents._escort(person, player, t, dt)
		residents._ground(person, player)
		rate = maxf(rate, absf(angle_difference(yaw, rig.rotation.y)) * hz)
		lag = maxf(lag, Vector2(rig.position.x - target.x, rig.position.z - target.z).length())
		var steady := (t > .6 and t < 2.) or (t > 2.65 and t < 3.) or (t > 4.65 and t < 5.)
		if id != "fenn" and t > .6 and t < 2.:
			_measure_transfer(person, transfer, id + " guide")
		if steady:
			slowest = minf(slowest, rig.position.distance_to(before) * hz)
		if id == "fenn":
			continue
		for side in ["l", "r"]:
			var heel: Vector4 = patch.ink.get_shader_parameter("heel_" + side)
			var toe: Vector4 = patch.ink.get_shader_parameter("toe_" + side)
			var at := patch.to_global(Vector3(heel.x, heel.z - patch.HEIGHT, heel.y))
			var phase := fposmod(person.stride + (1. if side == "r" else 0.), 2.)
			var bend := t >= 2. and t <= 2.65
			var slowing := (t >= 3. and t <= 3.55) or (t >= 5. and t <= 5.55)
			var on_ground := maxf(absf(heel.z), absf(toe.z)) < .01
			if (bend and absf(phase - 1.) < .32) or (slowing and on_ground):
				var tip := patch.to_global(Vector3(toe.x, toe.z - patch.HEIGHT, toe.y))
				peak_gap = maxf(peak_gap, maxf(absf(heel.z), absf(toe.z)))
				if previous.has(side):
					var heel_delta: Vector3 = at - previous[side][0]
					var toe_delta: Vector3 = tip - previous[side][1]
					var drift := maxf(Vector2(heel_delta.x, heel_delta.z).length(), Vector2(toe_delta.x, toe_delta.z).length()) * hz
					if bend:
						corner = maxf(corner, drift)
						counts[0] += 1
					else:
						braking = maxf(braking, drift)
						counts[1] += 1
				previous[side] = [at, tip]
			else:
				previous.erase(side)
			if steady and absf(phase - 1.) < .32:
				gap = maxf(gap, maxf(absf(heel.z), absf(toe.z)))
				if last.has(side):
					plants += 1
					slip = maxf(slip, at.distance_to(last[side]) * hz)
				last[side] = at
			else:
				last.erase(side)
	var label := "%s escort %d Hz lag %.3f yaw %.3f slowest %.3f gap %.4f slip %.3f plants %d" % [id, hz, lag, rate, slowest, gap, slip, plants]
	print(label)
	if id != "fenn":
		check(transfer.min() > .08 and absf(person.body.position.x) < .001, label + " transfer " + str(transfer))
		var measure := "%s %d Hz corner %.3f braking %.3f gap %.4f samples %d %d" % [id, hz, corner, braking, peak_gap, counts[0], counts[1]]
		print(measure)
		check(counts.min() > 3 and corner < .24 and braking < .24 and peak_gap < .012, measure)
	check(rate < 4. and lag < 1.2 and slowest > 1. and (id == "fenn" or (plants > 10 and gap < .012 and slip < .16)), label)
	check(absf(rig.position.x - 7.99) < .002 and person.velocity.length() < .005, label + " missed stop")
	var pause := {"visit": person.guide, "guide": target, "paused": true, "active": false}
	residents.fellow.refresh({"fellow": pause}, false)
	var paused_at := rig.position
	for i in hz:
		residents._escort(person, Vector3.ZERO, 5. + i * dt, dt)
		check(rig.position.distance_to(paused_at) < .005, label + " pause shifted guide")
	check(person.get("talk_site") == person.guide, label + " paused guide not selectable")
	check(not residents.fellow._ring.visible and not residents.fellow._label.visible, label + " paused marker")
	var eyes: MeshInstance3D = person.eyes
	var head: Node3D = person.body.get_node("Cowl")
	var visitor_at := paused_at + rig.global_basis.z.normalized() * 2.
	var face_y := eyes.to_global(eyes.get_aabb().get_center()).y
	var feet := {}
	var slide := 0.
	person.speaking = true
	for i in 2 * hz:
		person.listener = Vector3(visitor_at.x, face_y + (1. if i < hz else -.65), visitor_at.z)
		residents._escort(person, visitor_at, 6. + i * dt, dt)
		residents._ground(person, visitor_at)
		if i == hz - 1 or i == 2 * hz - 1:
			var aim: Vector3 = person.listener - eyes.to_global(eyes.get_aabb().get_center())
			check(head.global_basis.z.angle_to(aim) < .13, label + " looked past visitor")
		if id != "fenn" and i >= hz / 2:
			for mark in ["heel_l", "heel_r", "toe_l", "toe_r"]:
				var ink: Vector4 = patch.ink.get_shader_parameter(mark)
				var foot := patch.to_global(Vector3(ink.x, ink.z - patch.HEIGHT, ink.y))
				if not feet.has(mark):
					feet[mark] = foot
				slide = maxf(slide, foot.distance_to(feet[mark]))
	check(person.get("attention", 0.) > .99 and slide < .01, label + " conversation drift %.4f" % slide)
	person.erase("listener")
	person.erase("speaking")
	var pitch := head.rotation.x
	pause.paused = false
	pause.active = true
	residents.fellow.refresh({"fellow": pause, "combat": true}, false)
	residents._escort(person, Vector3.ZERO, 6., dt)
	check(not person.has("talk_site") and rig.position.distance_to(paused_at) < .005, label + " resume")
	check(absf(head.rotation.x - pitch) < .04 and not person.has("inclination"), label + " snapped on resume")
	target.x = -8.
	target.z = 0.
	residents._escort(person, Vector3.ZERO, 6., dt)
	check(rig.position.x == -8. and person.velocity.is_zero_approx(), label + " relocation")
	var report := {"visit": person.guide, "guide": target, "active": false, "result": "Done", "returning": true}
	residents.fellow.refresh({"fellow": report}, false)
	var peak := 0.
	var arrival := -1.
	var visitor := Vector3(1., 0., .2)
	for frame in 3 * hz:
		var elapsed := frame * dt
		if frame % (hz / 10) == 0:
			target.x = minf(0., -8. + 4.85 * elapsed)
			report.returning = target.x < 0.
			residents.fellow.refresh({"fellow": report}, false)
		var before := rig.position
		var escorting := residents._escort(person, visitor, 6. + elapsed, dt)
		peak = maxf(peak, Vector2(rig.position.x - before.x, rig.position.z - before.z).length() * hz)
		if not escorting:
			arrival = elapsed
			break
	print("%s %d Hz home speed %.3f arrived %.3f" % [id, hz, peak, arrival])
	check(peak < 6. and arrival > 1.7 and rig.position == person.home and not person.has("stride"), label + " return home")
	check(not residents.fellow._ring.visible and not residents.fellow._label.visible, label + " stale objective")
	residents.fellow._guide = {}
	residents.fellow._paused = false
	residents.elevation = Callable()


func _turns(id: String, hz: int, grade: Vector2, rain: bool) -> void:
	residents.report = {"weather": "Rain"} if rain else {}
	var pace := 1.28 * 1.18 if rain else 1.
	residents.elevation = func(at: Vector3) -> float: return grade.x * at.x + grade.y * at.z
	residents._person(id, Vector3.ZERO, 2, "Courier")
	var person: Dictionary = residents.locals.back()
	var rig: Node3D = person.rig
	var patch: WARDROBE.Contact = person.contact
	var slip := 0.
	var gap := 0.
	var rise := [0., 0., 0., 0., 0., 0., 0., 0.]
	var rate := 0.
	for end in 2:
		var dt := 1. / hz
		rig.rotation.y = PI * (.5 if end == 0 else -.5)
		person.route = end * 5.5 + 3. - dt * pace
		var previous := {}
		for frame in range(floori(2.5 * hz / pace) + 1):
			var yaw := rig.rotation.y
			residents._courier(person, 21. + frame * dt, dt, 0 if rain else 1)
			var phase := frame * dt * pace
			if phase >= 1. and phase <= 1.5:
				check(absf(angle_difference(rig.rotation.y, PI)) < .001, id + " missed shop")
			residents._ground(person, rig.position)
			rate = maxf(rate, absf(angle_difference(yaw, rig.rotation.y)) * hz)
			var support := INF
			var drift := INF
			for i in 2:
				var side := "l" if i == 0 else "r"
				var speed := 0.
				var height := 0.
				for key in ["heel_" + side, "toe_" + side]:
					var marker: Vector4 = patch.ink.get_shader_parameter(key)
					var at := patch.to_global(Vector3(marker.x, marker.z - WARDROBE.Contact.HEIGHT, marker.y))
					height = maxf(height, absf(marker.z))
					gap = maxf(gap, -marker.z)
					if previous.has(key):
						speed = maxf(speed, at.distance_to(previous[key]) * hz)
					previous[key] = at
				var step := end * 4 + (2 if phase > 1.25 else 0) + i
				rise[step] = maxf(rise[step], height)
				support = minf(support, height)
				if height < .008:
					drift = minf(drift, speed)
			gap = maxf(gap, support)
			slip = maxf(slip, drift)
	residents.elevation = Callable()
	residents.report = {}
	var label := "%s %d Hz on %s turn gap %.4f, drift %.3f m/s, lift %.3f, yaw %.2f rad/s at %.2fx" % [id, hz, grade, gap, slip, rise.min(), rate, pace]
	print(label)
	check(gap < .008 and slip < .09 and rise.min() > .023 and rate < 2.4 * pace, label)


func _instructor_lane() -> void:
	residents._paths.assign([Rect2(-8., -2., 16., 3.5)])
	for start in [-8., -.75]:
		residents._blocks.assign([Rect2(start, -.9, 16., .6)])
		_check_instructor_lane(start)
	residents._blocks.clear()
	residents._paths.clear()
	var visitors: Array[Rect2] = [residents.visitor_bounds(Vector3.ZERO)]
	var entry := {}
	var offset := Vector3.ZERO
	for frame in 300:
		if frame == 180:
			visitors[0] = residents.visitor_bounds(Vector3(5., 0., 0.))
		offset = residents._passing_offset(entry, Vector3(minf(0., -4. + frame / 30.), 0., 0.), visitors, 1. / 60.)
		if frame == 179:
			check(offset.length() > .7, "Instructor stepped through a stationary visitor")
	check(offset.length() < .01, "Instructor stayed displaced after a visitor moved away")


func _check_instructor_lane(start: float) -> void:
	var visitors: Array[Rect2] = [residents.visitor_bounds(Vector3(0., 0., .15))]
	var entry := {}
	var gap := INF
	var outside := false
	for frame in 360:
		var at := Vector3(-6. + frame / 30., 0., 0.)
		at += residents._passing_offset(entry, at, visitors, 1. / 60.)
		outside = outside or (at.x >= start and at.z < -.3) or at.z >= 1.5
		gap = minf(gap, at.distance_to(Vector3(0., 0., .15)))
	check(not outside and gap > .7, "Instructor took the blocked side at %s" % start)


func _instructor_crossing(model: String, hz: int, direction: float) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	check(mount.setup(model), model + " missing mount")
	mount.position.z = .6 * direction
	mount.rotation.y = .4
	residents._instructor("alden", Vector3(-6. * direction, 0., 0.))
	var entry: Dictionary = residents.locals.back()
	var rig: Node3D = entry.rig
	rig.rotation.y = PI * .5 * direction
	var patch: WARDROBE.Contact = entry.contact
	patch.bind(entry.body)
	var guide := {"x": 0., "z": 0., "active": false, "result": 0, "name": "Guide", "can": false}
	residents.report = {"place": "alden", "watch": 2, "instructor": guide}
	var dt := 1. / hz
	var gap := INF
	var speed := 0.
	var deviation := 0.
	var support := 0.
	var last := {}
	var slip := 0.
	for frame in 7 * hz:
		var t := frame * dt
		guide.x = minf(6., floorf(t * 10.) * .225 - 6.) * direction
		var at := Vector3(guide.x, 0., 0.)
		guide.can = at.distance_to(mount.position) <= 3.3
		mount.advance(dt, Vector3.ZERO)
		var visitors: Array[Rect2] = [residents.visitor_bounds(mount.position), residents.visitor_bounds(Vector3(2. * direction, 0., .15 * direction))]
		mount.append_footprint(visitors)
		var before := rig.position
		residents._round(entry, mount.position, t, dt, visitors)
		residents._ground(entry, mount.position)
		residents.captions.clear()
		var pos := Vector2(rig.position.x, rig.position.z)
		for box in visitors:
			gap = minf(gap, pos.distance_to(pos.clamp(box.position, box.end)))
		speed = maxf(speed, before.distance_to(rig.position) * hz)
		deviation = maxf(deviation, at.distance_to(rig.position))
		var height := INF
		var drift := INF
		for side in ["l", "r"]:
			var heel: Vector4 = patch.ink.get_shader_parameter("heel_" + side)
			var toe: Vector4 = patch.ink.get_shader_parameter("toe_" + side)
			height = minf(height, maxf(absf(heel.z), absf(toe.z)))
			var foot := patch.to_global(Vector3(heel.x, heel.z - patch.HEIGHT, heel.y))
			if last.has(side):
				drift = minf(drift, foot.distance_to(last[side]) * hz)
			last[side] = foot
		support = maxf(support, height)
		if t >= .6 and t < 5.3:
			slip = maxf(slip, drift)
	var label := "%s %d Hz dir %d clearance %.3f speed %.3f deviation %.3f gap %.3f slip %.3f" % [model, hz, direction, gap, speed, deviation, support, slip]
	print(label)
	check(gap > .32 and speed < 4.5 and deviation < 2.95 and support < .01 and slip < .2, label)
	var stop := Vector3(6. * direction, 0., 0.)
	check(rig.position.distance_to(stop) < .01, label + " missed stop")
	var learner := stop + Vector3.RIGHT * direction
	var nearby: Array[Rect2] = [residents.visitor_bounds(learner)]
	guide.can = true
	for tick in hz:
		residents._round(entry, learner, 7. + tick * dt, dt, nearby)
		residents.captions.clear()
	check(entry.nameplate.visible and "Train" in entry.nameplate.text and rig.position.distance_to(stop) < .01, label + " moved during training")
	residents.report = {}
	mount.free()


func _instructor_return(id: String, hz: int) -> void:
	residents._instructor(id, Vector3.ZERO)
	var entry: Dictionary = residents.locals.back()
	var rig: Node3D = entry.rig
	rig.rotation.y = PI * .5
	var player := Vector3(2., 0., 0.)
	var guide := {"x": 0., "z": 0., "active": false, "result": 0, "name": "Guide", "can": true}
	residents.report = {"place": id, "watch": 2, "instructor": guide}
	var reverse := 0.
	var lag := 0.
	var peak := 0.
	var at_departure := 0.
	var dt := 1. / hz
	var next := 0
	var update := 0
	for frame in 5 * hz:
		var tick := frame * 30 / hz
		if tick >= next:
			next += [3, 2, 4, 3][update % 4]
			update += 1
			if tick >= 18 and tick < 90:
				guide.heading = {"x": -1., "z": 0.}
			else:
				guide.erase("heading")
			guide.x = -maxf(0., tick / 30. - 3.) * 2.25
		var previous := rig.position
		var yaw := rig.rotation.y
		residents._round(entry, player, frame * dt, dt)
		residents._ground(entry, player)
		residents.captions.clear()
		if frame == 3 * hz:
			at_departure = absf(angle_difference(rig.rotation.y, -PI * .5))
		if frame >= 3 * hz:
			reverse += maxf(0., -(rig.position - previous).dot(rig.basis.z.normalized()))
		peak = maxf(peak, absf(angle_difference(yaw, rig.rotation.y)) * hz)
		lag = maxf(lag, absf(guide.x - rig.position.x))
	var label := "%s return %d Hz backward %.3f m departure %.3f rad lag %.3f m yaw %.2f rad/s" % [id, hz, reverse, at_departure, lag, peak]
	print(label)
	check(reverse < .005 and at_departure < .02 and lag < .5 and peak < 4., label)
	residents.report = {}


func _instructor_route(id: String, hz: int) -> void:
	var grade := Vector2(.1, -.06)
	residents.elevation = func(at: Vector3) -> float: return grade.x * at.x + grade.y * at.z
	residents._instructor(id, Vector3.ZERO)
	var entry: Dictionary = residents.locals.back()
	var rig: Node3D = entry.rig
	var patch: WARDROBE.Contact = entry.contact
	patch.bind(entry.body)
	rig.rotation.y = PI * .5
	var guide := {"x": 0., "z": 0., "active": true, "name": "Guide", "can": false}
	residents.report = {"place": id, "watch": 1, "instructor": guide}
	var last := {}
	var gap := 0.
	var slip := 0.
	var speed := 0.
	var lag := 0.
	var spin := 0.
	var steps := 0.
	var transfer := [0., 0.]
	var dt := 1. / hz
	for frame in 5 * hz:
		var t := frame * dt
		guide.x = minf(2., floorf(t * 10.) * .1) * 2.25
		var before := rig.position
		var yaw := rig.rotation.y
		var previous_stride: float = entry.stride
		var player := Vector3(6., 0., 0.) if t < 2.8 else Vector3(4.5, 0., 2.)
		residents._round(entry, player, t, dt)
		residents._ground(entry, player)
		residents.captions.clear()
		speed = maxf(speed, absf(rig.position.x - before.x) * hz)
		lag = maxf(lag, absf(guide.x - rig.position.x))
		spin = maxf(spin, absf(angle_difference(yaw, rig.rotation.y)) * hz)
		if id == "fenn":
			continue
		steps += fposmod(entry.stride - previous_stride, 2.)
		var support := INF
		var drift := INF
		for side in ["l", "r"]:
			var heel: Vector4 = patch.ink.get_shader_parameter("heel_" + side)
			var toe: Vector4 = patch.ink.get_shader_parameter("toe_" + side)
			var error := maxf(absf(heel.z), absf(toe.z))
			support = minf(support, error)
			var at := patch.to_global(Vector3(heel.x, heel.z - patch.HEIGHT, heel.y))
			if last.has(side):
				drift = minf(drift, at.distance_to(last[side]) * hz)
			last[side] = at
		gap = maxf(gap, support)
		if t >= .6 and t < 2.:
			slip = maxf(slip, drift)
			_measure_transfer(entry, transfer, id + " instructor")
	if id != "fenn":
		check(transfer.min() > .15 and absf(entry.body.position.x) < .001, id + " instructor transfer " + str(transfer))
		var cadence := steps * 30.
		check(cadence >= 155. and cadence <= 180., "%s instructor %.1f steps/min" % [id, cadence])
	var label := "%s instructor %d Hz gap %.4f slip %.3f m/s peak %.2f m/s lag %.3f yaw %.2f rad/s" % [id, hz, gap, slip, speed, lag, spin]
	print(label)
	check(speed < 3. and lag < .5 and spin < 4. and gap < .009 and slip < .14, label)
	check(absf(rig.position.x - 4.5) < .001 and absf(rig.rotation.y) < .02, label + " missed stop")
	var distant := Vector3(60., 0., 0.)
	var nearby := Vector3(8., 0., 2.)
	guide.x = 7.3
	residents._round(entry, distant, 6., dt)
	check(not rig.visible, label + " still visible at distance")
	residents._round(entry, nearby, 7., dt)
	residents._ground(entry, nearby)
	var miss := absf(guide.x - rig.position.x)
	if id != "fenn":
		for side in ["l", "r"]:
			var heel: Vector4 = patch.ink.get_shader_parameter("heel_" + side)
			var toe: Vector4 = patch.ink.get_shader_parameter("toe_" + side)
			check(maxf(absf(heel.z), absf(toe.z)) < .009, label + " floating foot after re-entry " + side)
	var peak := 0.
	for frame in hz:
		var before := rig.position
		guide.x = 7.3 + floorf((frame + 1) * 10. / hz) * .225
		residents._round(entry, nearby, 7. + (frame + 1) * dt, dt)
		residents._ground(entry, nearby)
		residents.captions.clear()
		peak = maxf(peak, absf(rig.position.x - before.x) * hz)
	var resume := "%s re-entry %d Hz miss %.3f m peak %.2f m/s" % [id, hz, miss, peak]
	print(resume)
	check(rig.visible and miss < .001 and peak < 3. and peak > 2., resume)
	residents._round(entry, distant, 9., dt)
	guide.x = 7.3
	guide.travel = {"x": -.25, "z": 0.}
	var behind := Vector3(9., 0., 0.)
	var reverse := 0.
	for frame in hz:
		guide.x = 7.3 - floorf(frame * 10. / hz) * .225
		var previous := rig.position
		residents._round(entry, behind, 10. + frame * dt, dt)
		residents._ground(entry, behind)
		residents.captions.clear()
		if frame > 0:
			reverse += maxf(0., -(rig.position - previous).dot(rig.basis.z.normalized()))
	var reverse_label := "%s re-enter %d Hz backward %.3f m" % [id, hz, reverse]
	print(reverse_label)
	check(reverse < .005 and absf(guide.x - rig.position.x) < .5 and rig.visible, reverse_label)
	residents.elevation = Callable()
	residents.report = {}


func _swimming_workers(hz: int) -> void:
	var pair: Array[Dictionary] = []
	for side in [-1., 1.]:
		residents._person("fenn", Vector3.RIGHT * side * .74, 1, "Weaver" if side < 0. else "Miner")
		var worker: Dictionary = residents.locals.back()
		WARDROBE.Circle.join(worker, "fenn", {"hours": [{"act": "pass"}]}, side)
		pair.append(worker)
	var report := {"watch": 0, "place": "fenn"}
	var visitor := Vector3.BACK * 5.
	var separation := 0.
	var peak := 0.
	var previous := [0., 0.]
	var response := 0.
	for i in 6 * hz:
		if i == 3 * hz:
			visitor = Vector3.BACK * 1.2
		var t := float(i) / hz
		for j in 2:
			var entry := pair[j]
			residents._work_shift(entry, visitor, t, 1. / hz, report)
			residents._ground(entry, visitor)
			var tail: MeshInstance3D = entry.body.get_node("Tail")
			var fin: MeshInstance3D = tail.get_node("Fluke")
			var bones := tail.get_node_or_null("Swim") as Skeleton3D
			if not bones:
				check(false, "Missing tail articulation on " + entry.role)
				residents.unload("fenn")
				return
			var skin := bones.get_node("ArticulatedTail") as MeshInstance3D
			check(not tail.layers and skin.layers and skin.mesh == tail.mesh.get_meta(&"_weighted_tail"), "Resident tail doubled or missing")
			check((bones.global_transform * bones.get_bone_global_pose(1)).is_equal_approx(fin.global_transform), "Fluke lost contact with the tail")
			check(skin.get_active_material(0) == tail.get_active_material(0), "Resident lost scale material")
			if i > 0:
				peak = maxf(peak, absf(angle_difference(previous[j], tail.rotation.y)) * hz)
			previous[j] = tail.rotation.y
			if i >= 3 * hz:
				response = maxf(response, absf(entry.get("sweep", 0.)))
		if i < 3 * hz:
			separation += absf(previous[0] - previous[1]) / (3. * hz)
	var label := "Glasshouse workers %d Hz mean separation %.3f rad, peak %.3f rad/s, turn %.3f rad" % [hz, separation, peak, response]
	print(label)
	check(separation > .11 and peak < 5. and response > .12, label)
	residents.unload("fenn")


func _work_clothing(entry: Dictionary, race: String) -> PackedVector3Array:
	var file := "hero" if race == "alden" else race
	var faces := PackedVector3Array()
	var parts := residents._mesh_cache
	var clothes := [parts[entry.role + "Jacket"], parts[file + "Wrap"], parts.TownCoat]
	for child in entry.body.get_children():
		if child is MeshInstance3D and child.visible and child.mesh in clothes:
			faces.append_array(child.transform * child.mesh.get_faces())
	return faces


func _tool_clear(surface: TriangleMesh, faces: PackedVector3Array) -> bool:
	for i in range(0, faces.size(), 3):
		for edge in 3:
			if surface.intersect_segment(faces[i + edge], faces[i + (edge + 1) % 3]):
				return false
	return true


func _tool_obstacles(actor: Dictionary) -> Array:
	var parts := [actor.prop, actor.hand, actor.body.get_node("GloveL/WristL")]
	for child in actor.body.get_children():
		if child is MeshInstance3D and child.visible and child.mesh and child.name != "Cowl":
			parts.append(child)
	for arm in ["GloveL", "GloveR"]:
		parts.append(actor.body.get_node(arm + "/Sleeve"))
	return parts


func _test_tool(prop: MeshInstance3D, obstacles: Array, cache: Dictionary, label: String) -> bool:
	for obstacle: MeshInstance3D in obstacles:
		var local := obstacle.global_transform.affine_inverse() * prop.global_transform
		if not obstacle.get_aabb().intersects(local * prop.get_aabb()):
			continue
		if not cache.has(obstacle.mesh):
			var target := TriangleMesh.new()
			target.create_from_faces(obstacle.mesh.get_faces())
			cache[obstacle.mesh] = target
		if not _tool_clear(cache[obstacle.mesh], local * prop.mesh.get_faces()):
			print(label, " ", prop.name, " hit ", obstacle.get_parent().name, "/", obstacle.name)
			return false
	return true


func _shoal_clearance(watch: int) -> void:
	residents._circle("fenn", Vector2.ZERO)
	var wildlife := residents._wildlife
	wildlife.populate("fenn", Vector2.ZERO, Color.WHITE, true)
	var shoal: Dictionary = wildlife._flocks.back()
	var report := {"watch": watch, "place": "fenn"}
	var visitor := Vector3.BACK * 5.
	var cache := {}
	var obstacles := []
	for worker in residents.locals:
		for mesh in worker.rig.find_children("*", "MeshInstance3D", true, false):
			if mesh.mesh and mesh.visible and mesh != worker.contact:
				obstacles.append(mesh)
	var nearest := INF
	var overhead := INF
	var clear := true
	for tick in 420:
		var t := tick / 30.
		for worker in residents.locals:
			residents._work_shift(worker, visitor, t, 1. / 30., report)
			residents._ground(worker, visitor)
		wildlife.follow(visitor, t, report, 1. / 30.)
		for fish in shoal.animals:
			var body: MeshInstance3D = fish.body
			for worker in residents.locals:
				var gap: Vector3 = body.global_position - worker.rig.global_position
				var distance := Vector2(gap.x, gap.z).length()
				nearest = minf(nearest, distance)
				if distance < .75:
					for part: MeshInstance3D in [body, fish.limbs[0]]:
						var bounds := part.global_transform * part.get_aabb()
						overhead = minf(overhead, bounds.position.y - worker.rig.global_position.y)
			if not clear:
				continue
			for part in [body, fish.limbs[0]]:
				if not _test_tool(part, obstacles, cache, "Fenn watch %d tick %d" % [watch, tick]):
					clear = false
					break
	print("Fenn watch %d nearest %.3f m, lowest passing fin %.3f m" % [watch, nearest, overhead])
	check(overhead > 2. and overhead < INF, "Missing overhead crossing")
	check(clear, "Shoal crosses a worker")
	residents.unload("fenn")


func _pair_clearance(id: String, watch: int, direction: float) -> void:
	var circle: Dictionary = residents.circles[id]
	residents._circle(id, -Vector2(circle.x, circle.z))
	var pair := [residents.locals[-2], residents.locals[-1]]
	var crossing := Vector3(-4.5 * direction, 0., -.55)
	residents._person(circle.race, crossing, 2, "Courier")
	var courier: Dictionary = residents.locals.back()
	courier.origin = id
	courier.stride = 0.
	courier.rig.rotation.y = direction * PI * .5
	var visitors := _tool_obstacles(courier)
	var workers := [_tool_obstacles(pair[0]), _tool_obstacles(pair[1])]
	var cache := {}
	var report := {"place": id, "watch": watch}
	var visitor := Vector3(0., 1., 5.)
	var hits := {}
	for frame in range(-60, 241):
		var t := frame / 60.
		if frame == 64:
			report.watch = (watch + 1) % circle.hours.size()
		if id == "fenn" and frame == 120:
			visitor = Vector3.BACK * 1.2
		var target := crossing + Vector3.RIGHT * direction * (frame + 60) / 30.
		residents._pursue(courier, {}, target, visitor, t, 1. / 60., true)
		var crowd := residents._square_visitors([], visitor)
		check(crowd.size() == 1, id + " missing crossing courier")
		for worker in pair:
			residents._work_shift(worker, visitor, t, 1. / 60., report, crowd)
		for i in 2:
			for obstacles in [visitors, workers[1 - i]]:
				var key := "%s %d %.0f %s vs %s" % [id, watch, direction, pair[i].role, "courier" if obstacles == visitors else "partner"]
				if not hits.has(key) and not _test_tool(pair[i].prop, obstacles, cache, key + " frame %d" % frame):
					hits[key] = true
	check(hits.is_empty(), id + " crossing overlap")
	residents.unload(id)


func _counter_clearance(story: Dictionary, library: Node) -> void:
	var anchor: Dictionary = story.workshop.layout.counter
	var bay := preload("res://interior_activity.gd").stall(residents, anchor)
	var counter: MeshInstance3D = library.find_child(story.id + "Counter", true, false).duplicate()
	bay.add_child(counter)
	counter.transform = Transform3D.IDENTITY
	residents._person(story.id, Vector3(anchor.x, 0., anchor.z), 1, "Trader")
	var vendor: Dictionary = residents.locals.back()
	var cache := {}
	var clear := true
	for frame in 480:
		var t := frame / 60.
		var target: Vector3 = vendor.home + Vector3.BACK.rotated(Vector3.UP, t * PI * .25)
		residents._receive(vendor, target, t, 1. / 60.)
		if not _test_tool(vendor.prop, [counter], cache, "%s counter frame %d" % [story.id, frame]):
			clear = false
			break
	check(clear, story.id + " counter overlap")
	bay.free()
	residents.unload(story.id)


func _work_glance(id: String, circle: Dictionary, hz: int, out: String) -> void:
	residents.circles[id] = circle
	residents._circle(id, -Vector2(circle.x, circle.z))
	var report := {"watch": 1, "place": id}
	var dt := 1. / hz
	var error := 0.
	var pitch_rate := 0.
	var previous := {}
	for tick in range(-hz, hz * 6):
		var elapsed := float(tick) / hz
		var near := (elapsed >= 0. and elapsed < 3.) or (elapsed >= 4. and elapsed < 5.1)
		var visitor := Vector3(.18, 0., 1.22 if near else 5.)
		residents.visitor_face = visitor + Vector3.UP * (2.67 if elapsed < 4. else 1.35)
		for entry in residents.locals:
			residents._resume_head(entry)
			residents._glance(entry, visitor, elapsed + 60., minf(dt * 6., 1.))
			residents._work_shift(entry, visitor, elapsed + 60., dt, report)
			var head: Node3D = entry.body.get_node("Cowl")
			var key: float = entry.side
			if previous.has(key):
				pitch_rate = maxf(pitch_rate, absf(head.rotation.x - previous[key]) / dt)
			previous[key] = head.rotation.x
			residents._ground(entry, visitor)
			if tick in [hz, 5 * hz]:
				check(entry.has("work_glance"), id + " ignored visitor")
				var eyes: MeshInstance3D = entry.eyes
				var sight := residents.visitor_face - eyes.to_global(eyes.get_aabb().get_center())
				error = maxf(error, head.global_basis.z.angle_to(sight))
			if tick in [5 * hz / 2, 4 * hz - 1, 6 * hz - 1]:
				check(near == entry.has("work_seen"), id + " failed to reset attention")
				check(not entry.has("work_glance"), id + " still looking away from work")
		if out and hz == 60 and tick in [-6, 21, 60, 106, 161]:
			await RenderingServer.frame_post_draw
			var path := out.path_join("%s-%03d.png" % [id, tick + 6])
			check(residents.get_viewport().get_texture().get_image().save_png(path) == OK, path)
	print(id, " ", hz, " Hz worker gaze error %.2f degrees, pitch %.2f rad/s" % [rad_to_deg(error), pitch_rate])
	check(error < .18 and pitch_rate < 5., id + " failed to acknowledge visitor")
	residents.visitor_face = Vector3.INF
	residents.unload(id)


func _work_interruption(id: String, circle: Dictionary, slot: int, watch: int, hz: int) -> void:
	residents.elevation = func(at: Vector3) -> float: return .08 * at.x + .07 * sin(2. * at.z)
	residents._person(circle.race, Vector3.ZERO, 1, circle.roles[slot])
	var entry: Dictionary = residents.locals.back()
	entry.origin = id
	WARDROBE.Circle.join(entry, id, circle, -1. if slot == 0 else 1.)
	var job: String = circle.hours[watch].act
	var span: float = {"haul": 1., "pass": .64, "measure": .38, "tell": .65}[job]
	var report := {"watch": watch, "place": id}
	var prop: MeshInstance3D = entry.prop
	var left: Node3D = entry.body.get_node("GloveL")
	var right: Node3D = entry.body.get_node("GloveR")
	var wrist: Node3D = entry.body.get_node("GloveL/WristL")
	var other: Node3D = entry.body.get_node("GloveR/WristR")
	var grip := prop.position
	var label := "%s %s %s %d Hz" % [id, circle.roles[slot], job, hz]
	var torso := _work_clothing(entry, circle.race)
	var surface := TriangleMesh.new()
	if torso.is_empty():
		check(false, label + " missing clothing surface")
		residents.unload(id)
		residents.elevation = Callable()
		return
	surface.create_from_faces(torso)
	var bounds := AABB(torso[0], Vector3.ZERO)
	for point in torso:
		bounds = bounds.expand(point)
	var tool := prop.mesh.get_faces()
	check(not tool.is_empty(), label + " missing tool faces")
	var clear := true
	var clock := 83.
	var before := 0.
	var paused := 0.
	var after := 0.
	var peak := 0.
	var held := true
	var stepped_aside := false
	var last := 0.
	for i in 14 * hz:
		var dt := (.65 if i % 2 else 1.35) / hz
		clock += dt
		report.weather = "Rain" if i >= hz and i < 3 * hz else ""
		var crowd: Array[Rect2] = []
		var visitor := Vector3.BACK * 5.
		if i >= 5 * hz and i < 8 * hz:
			visitor = Vector3(.08 * sin(clock), 0., 0.)
			crowd = [residents.visitor_bounds(visitor), Rect2(-1., -1.8, 2., 1.)]
		var yaw := prop.rotation.y
		var pitch := other.rotation.x
		residents._work_shift(entry, visitor, clock, dt, report, crowd)
		residents._ground(entry, visitor)
		if clear and (i * 10) % hz == 0:
			var local: Transform3D = entry.body.global_transform.affine_inverse() * prop.global_transform
			if bounds.intersects(local * prop.mesh.get_aabb()):
				clear = _tool_clear(surface, local * tool)
				check(clear, label + " tool pierced clothing at %.3f s" % (clock - 83.))
		held = held and prop.get_parent() == wrist and prop.position.is_equal_approx(grip)
		var movement := absf(left.rotation.x + .27)
		if job == "measure":
			movement = absf(prop.rotation.y)
		elif job == "tell":
			movement = absf(right.rotation.z)
		if i > 0:
			peak = maxf(peak, maxf(absf(yaw - prop.rotation.y), absf(pitch - other.rotation.x)) / dt)
			peak = maxf(peak, absf(movement - last) / dt)
		last = movement
		if i < 5 * hz:
			before = maxf(before, movement)
		elif i >= 6 * hz and i < 8 * hz:
			stepped_aside = stepped_aside or (entry.has("aside") and entry.rig.position.length() > .65)
			paused = maxf(paused, maxf(movement, absf(other.rotation.x + .5)))
		elif i >= 10 * hz:
			after = maxf(after, movement)
	check(held, label + " dropped the tool")
	check(stepped_aside and not entry.has("aside") and entry.rig.position.length() < .32, label + " missed return")
	check(absf(before - span) < .01 and absf(after - span) < .01, label + " failed to resume")
	check(paused < .005, label + " continued working away from the stall")
	check(peak < 6., label + " sudden wrist or tool motion %.2f rad/s" % peak)
	print(label, " wrist/tool peak %.2f rad/s, tool %.3f, resting drift %.3f, resumed %.3f" % [peak, before, paused, after])
	residents.unload(id)
	residents.elevation = Callable()


func _crowded_shift(id: String, circle: Dictionary, hz: int) -> void:
	residents._person(circle.race, Vector3.ZERO, 1, circle.roles[1])
	var entry: Dictionary = residents.locals.back()
	entry.origin = id
	WARDROBE.Circle.join(entry, id, circle, 1.)
	var first := 0
	while first < circle.hours.size() and circle.hours[first].act != "measure":
		first += 1
	check(first < circle.hours.size(), id + " missing measuring shift")
	if first == circle.hours.size():
		residents.unload(id)
		return
	var report := {"watch": first, "place": id}
	var arm: Node3D = entry.body.get_node("GloveR")
	var wrist: Node3D = arm.get_node("WristR")
	var tool: Node3D = entry.prop
	var peak := 0.
	var resumed := 0.
	var paused := false
	var clock := 0.
	var changed := false
	for i in 12 * hz:
		var dt := (1.35 if i % 2 else .65) / hz
		clock += dt
		var crowd: Array[Rect2] = []
		if clock >= .9 and clock < 2.:
			crowd.append(residents.visitor_bounds(Vector3.ZERO))
		var shifts := [1., 5., 7., 9.].bsearch(clock, false)
		report.watch = (first + shifts) % circle.hours.size()
		var previous := Vector3(arm.rotation.y, wrist.rotation.x, tool.rotation.y)
		residents._work_shift(entry, Vector3.BACK * 4., clock, dt, report, crowd)
		if i:
			var current := Vector3(arm.rotation.y, wrist.rotation.x, tool.rotation.y)
			var speed := (current - previous).abs() / dt
			peak = maxf(peak, speed[speed.max_axis_index()])
		if clock > 1.6 and clock < 2.:
			paused = paused or (entry.has("aside") and absf(arm.rotation.y) < .001)
		if clock > 3. and clock < 5.:
			changed = changed or (absf(arm.rotation.y) < .001 and absf(wrist.rotation.x + .5) > .01)
		if clock > 10.:
			resumed = maxf(resumed, absf(tool.rotation.y))
	var label := "%s crowded shift at %d Hz" % [id, hz]
	check(changed, label + " missed next job after crowd cleared")
	check(paused and resumed > .35, label + " did not pause and resume measuring")
	check(peak < 6., label + " wrist or tool snapped %.2f rad/s" % peak)
	print(label, " peak %.2f rad/s" % peak)
	residents.unload(id)


func _square_visitors(id: String, hz: int, side: float) -> void:
	residents.elevation = func(at: Vector3) -> float: return .08 * at.x + .07 * sin(2. * at.z)
	residents._person(id, Vector3.ZERO, 1, "Trader")
	var entry: Dictionary = residents.locals.back()
	WARDROBE.Circle.join(entry, id, {"hours": [{"act": "pass"}]}, side)
	var report := {"watch": 0, "place": id}
	var rig: Node3D = entry.rig
	var crowd: Array[Rect2] = [residents.visitor_bounds(Vector3.ZERO), Rect2(-1., -1.8, 2., 1.)]
	var label := "%s %d Hz side %.0f" % [id, hz, side]
	var previous := Vector2.ZERO
	var peak := 0.
	for i in 5 * hz:
		var dt := (.65 if i % 2 else 1.35) / hz
		if i == 3 * hz:
			crowd.clear()
		residents._work_shift(entry, Vector3.ZERO, float(i) / hz, dt, report, crowd)
		residents._ground(entry, Vector3.ZERO)
		var at := Vector2(rig.position.x, rig.position.z)
		peak = maxf(peak, previous.distance_to(at) / dt)
		previous = at
		if i >= 2 * hz and i < 3 * hz:
			var gap := WARDROBE.Circle._clearance(at, crowd)
			check(at.x * side > .2, label + " crossed the other trader")
			check(gap >= .49 * maxf(1., rig.scale.x), label + " visitor clearance %.3f" % gap)
			check(entry.velocity.length() < .01, label + " did not settle")
	check(peak <= 1.66 and previous.length() < .3 and not entry.has("aside"), label + " did not walk back")
	residents.elevation = Callable()


func _square_steps(id: String, hz: int, festival: bool, uneven := false) -> float:
	if uneven:
		residents.elevation = func(at: Vector3) -> float: return .06 * at.x - .09 * at.z
	residents._person(id, Vector3.ZERO, 1, "Trader")
	var actor: Dictionary = residents.locals.back()
	var patch: WARDROBE.Contact = actor.contact
	WARDROBE.Circle.join(actor, id, {"hours": [{"act": "pass"}]}, 1.)
	actor.custom = {"watch": 0}
	var report := {"watch": 0, "place": id, "openings": [id] if festival else []}
	var clock := -1.
	var point := Vector3.BACK * 5.
	var last := {}
	var peak := 0.
	var lifted := 0.
	var slip := 0.
	var samples := 0
	var average := 0.
	var prior := 0.
	for frame in range(-hz, 8 * hz):
		var dt := (1. if not uneven else (.55 if frame % 2 == 0 else 1.45)) / hz
		clock += dt
		residents._work_shift(actor, point, clock, dt, report)
		residents._ground(actor, point)
		if frame < 0:
			prior = actor.weight
			continue
		average += actor.weight * dt / 8.
		peak = maxf(peak, absf(actor.weight - prior) / dt)
		prior = actor.weight
		if id == "fenn":
			continue
		for i in 2:
			var heel: Vector4 = patch.ink.get_shader_parameter("heel_l" if i == 0 else "heel_r")
			lifted = maxf(lifted, heel.z)
			if actor.get("swing", -1) == i:
				last.erase(i)
				continue
			var foot := patch.to_global(Vector3(heel.x, heel.z - WARDROBE.Contact.HEIGHT, heel.y))
			if last.has(i):
				slip = maxf(slip, foot.distance_to(last[i]))
				samples += 1
			else:
				last[i] = foot
	residents.elevation = Callable()
	var label := "%s %d Hz festival %s uneven %s weight %.3f rate %.3f lift %.3f drift %.4f" % [id, hz, festival, uneven, average, peak, lifted, slip]
	print(label)
	check(average > .03 and peak < 11., label)
	if id != "fenn":
		check(samples > 6 * hz and lifted > .04 and slip < .005, label)
	return average


func _footfalls(id: String, hz: int, grade: Vector2, seam := 0.) -> void:
	residents.elevation = func(at: Vector3) -> float: return grade.x * at.x + grade.y * at.z
	residents._person(id, Vector3.ZERO, 2, "Courier")
	var entry: Dictionary = residents.locals.back()
	var rig: Node3D = entry.rig
	var patch: WARDROBE.Contact = entry.contact
	patch.bind(entry.body)
	rig.rotation.y = PI * .5
	if seam != 0.:
		var lane := absf(entry.body.get_node("ThighR").position.x) * rig.scale.x * seam
		residents.elevation = func(at: Vector3) -> float:
			return .045 * (1. - smoothstep(.015, .09, absf(at.z - lane)))
	entry.route = 0.
	var last := {}
	var peak := 0.
	var slip := 0.
	var count := 0
	var head_sway := 0.
	var transfer := [0., 0.]
	var body: Node3D = entry.body
	var crown: Node3D = body.get_node("Cowl")
	var hip_height: float = body.get_node("ThighR").position.y
	for frame in 3 * hz:
		residents._courier(entry, frame / float(hz), 1. / hz, 1)
		residents._ground(entry, rig.position)
		var step := (rig.position.x + 1.5) * 2.
		var hip := (body.transform * (Vector3.UP * hip_height)).x
		var head := body.transform * crown.position
		head_sway = maxf(head_sway, absf(head.x))
		var stance := cos(PI * step)
		var leg := 0 if stance < 0. else 1
		transfer[leg] = maxf(transfer[leg], hip * signf(stance))
		check(hip * stance >= -.001, id + " shifted onto swinging leg")
		for side in ["l", "r"]:
			var heel: Vector4 = patch.ink.get_shader_parameter("heel_" + side)
			var toe: Vector4 = patch.ink.get_shader_parameter("toe_" + side)
			var planted := stance * (1. if side == "l" else -1.) < -.02
			var foot := patch.to_global(Vector3(heel.x, heel.z - WARDROBE.Contact.HEIGHT, heel.y))
			var tip := patch.to_global(Vector3(toe.x, toe.z - WARDROBE.Contact.HEIGHT, toe.y))
			for point in [foot, tip]:
				var gap: float = point.y - float(residents.elevation.call(point))
				peak = maxf(peak, absf(gap) if planted else -gap)
			if not planted:
				last.erase(side)
				continue
			if last.has(side):
				slip = maxf(slip, Vector2(foot.x - last[side].x, foot.z - last[side].z).length() * hz)
				count += 1
			last[side] = foot
	residents.elevation = Callable()
	var label := "%s %d Hz sole error %.4f m, slide %.3f m/s on %s" % [id, hz, peak, slip, grade]
	if seam != 0.:
		label += " seam %.1f" % seam
	label += " transfer %.4f / %.4f head %.4f" % [transfer[0], transfer[1], head_sway]
	print(label)
	check(transfer.min() > .026 and transfer.max() < .042 and head_sway < .020, label)
	check(count > hz * 2 and peak < .006 and slip < .07, label)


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
		var weight := 0.
		for step in 53:
			var distance := 12.1 - .1 * (26 - absi(26 - step))
			residents._ground(person, rig.position + Vector3.RIGHT * distance)
			var sample := patch.to_global(Vector3(.42, -patch.HEIGHT, -.36))
			check(absf(sample.y - residents.elevation.call(sample)) < .001, label + " lost slope across detail change")
			var visible_weight := 0.
			if patch.mesh == residents._soles:
				visible_weight = patch.ink.get_shader_parameter("standing")
			check(absf(weight - visible_weight) < .061, label + " abrupt contact transition")
			if step == 26:
				check(visible_weight == 1., label + " missing close detail")
			weight = visible_weight
		check(patch.mesh == residents._halo, label + " missing distant halo")
	residents.elevation = Callable()
	rig.position = Vector3.ZERO
	rig.rotation.y = 0.
	residents._ground(person, Vector3.RIGHT * 15.)
	check(patch.material_override == residents._shadow and patch.basis == Basis.IDENTITY, label + " fallback")
	rig.hide()
	residents._ground(person, Vector3.ZERO)
	check(patch.mesh == residents._halo and not patch.is_visible_in_tree(), label + " hidden projection")
	rig.show()


func _paired_wings(id: String, animal: Dictionary) -> void:
	var frame: Transform3D = animal.body.global_transform.affine_inverse()
	var pairs := [animal.limbs]
	if animal.rear:
		pairs.append(animal.rear)
	if animal.limbs[0].get_child_count():
		pairs.append([animal.limbs[0].get_child(0), animal.limbs[1].get_child(0)])
	for pair in pairs:
		var left: Transform3D = frame * pair[0].global_transform
		var right: Transform3D = frame * pair[1].global_transform
		check(left.basis.determinant() > 0. and right.basis.determinant() > 0., id + " inverted wing")
		var a: Array = pair[0].mesh.surface_get_arrays(0)
		var b: Array = pair[1].mesh.surface_get_arrays(0)
		var error := 0.
		for i in a[Mesh.ARRAY_VERTEX].size():
			var p: Vector3 = left * a[Mesh.ARRAY_VERTEX][i]
			var q: Vector3 = right * b[Mesh.ARRAY_VERTEX][i]
			var n: Vector3 = left.basis * a[Mesh.ARRAY_NORMAL][i]
			var m: Vector3 = right.basis * b[Mesh.ARRAY_NORMAL][i]
			error = maxf(error, p.distance_to(q * Vector3(-1, 1, 1)))
			error = maxf(error, n.distance_to(m * Vector3(-1, 1, 1)))
		check(error < .001, id + " asymmetric wing %.5f" % error)


func _flight_bank(stage: SubViewport, grade: Vector2, edge: float, lip: float) -> Camera3D:
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("344659"))
	for side: float in [-1., 1.]:
		var ground := MeshInstance3D.new()
		var box := BoxMesh.new()
		box.size = Vector3(24., .30, 12.)
		ground.mesh = box
		var tint := StandardMaterial3D.new()
		tint.albedo_color = Color("596b4b" if side > 0. else "a89570")
		ground.material_override = tint
		var z := edge + side * 6.
		var height := grade.y * z + (lip if side < 0. else 0.)
		ground.transform = Transform3D(Basis(Vector3(1., grade.x, 0.), Vector3.UP, Vector3(0., grade.y, 1.)), Vector3(0., height - .15, z))
		stage.add_child(ground)
	return camera


func _roost_grade(id: String, grade: Vector2, lip: float, hz: int, out: String, start := 2.4) -> void:
	var wildlife := residents._wildlife
	var edge := -2.94 if id in ["brin", "rook", "oren"] else -1.43
	wildlife.elevation = func(at: Vector3) -> float:
		return at.x * grade.x + at.z * grade.y + (lip if at.z < edge else 0.)
	wildlife.populate(id, Vector2.ZERO)
	var group: Dictionary = wildlife._flocks.back()
	var samples := {}
	var subject: int = 0 if group.moth else group.animals.size() - 1
	var stage: SubViewport
	var camera: Camera3D
	if out:
		DirAccess.make_dir_recursive_absolute(out)
		stage = SubViewport.new()
		stage.size = Vector2i(480, 320)
		stage.own_world_3d = true
		stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
		root.add_child(stage)
		wildlife.reparent(stage)
		camera = _flight_bank(stage, grade, edge, lip)
		camera.size = 1.04 if group.bird else .55 if group.local else .58
		for i in group.animals.size():
			group.animals[i].body.visible = i == subject
	for animal in group.animals:
		var pieces: Array = animal.body.find_children("*", "MeshInstance3D", true, false)
		pieces.append(animal.body)
		var skin := {}
		for part: MeshInstance3D in pieces:
			skin[part] = part.mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]
		samples[animal.body] = skin
	var rain := {"weather": "Rain"}
	var far := Vector3(5., 0., 0.)
	var dt := 1. / hz
	var low := INF
	var rest := 0.
	var speed := 0.
	var acceleration := 0.
	var worst := ""
	var velocities := {}
	var poses := {}
	var turn := 0.
	wildlife.follow(far, start, rain, 0.)
	for frame in 2 * hz:
		var point: Vector3 = far if frame < hz else group.root.position
		wildlife.follow(point, start + (frame + 1) * dt, rain, dt)
		if frame == hz - 1:
			check(group.lift == -1., id + " failed to perch")
		for i in group.animals.size():
			var body: Node3D = group.animals[i].body
			if camera and i == subject and (frame in [35, 40, 55, 67] or (group.bird and frame == 72)):
				var focus := body.global_position
				focus.y = grade.x * focus.x + grade.y * focus.z + camera.size * .29
				camera.global_position = focus + Vector3(-10., 1.6, 4.4)
				camera.look_at(focus)
				await process_frame
				await RenderingServer.frame_post_draw
				var path := out.path_join("%s-%02d.png" % [id, frame])
				check(stage.get_texture().get_image().save_png(path) == OK, path)
			var minimum := INF
			for piece: MeshInstance3D in samples[body]:
				var vertices: PackedVector3Array = piece.global_transform * samples[body][piece]
				for v in vertices:
					minimum = minf(minimum, v.y - v.x * grade.x - v.z * grade.y - (lip if v.z < edge else 0.))
			if minimum < low:
				low = minimum
				worst = "index %d frame %d at %s" % [i, frame, body.global_position]
			if group.lift == -1.:
				rest = maxf(rest, absf(minimum))
			var y := body.global_position.y
			if velocities.has(body):
				var angle: float = body.quaternion.angle_to(poses[body])
				turn = maxf(turn, angle * hz)
				var value: Vector2 = velocities[body]
				var vy := (y - value.x) * hz
				if frame > 1:
					acceleration = maxf(acceleration, absf(vy - value.y) * hz)
				speed = maxf(speed, absf(vy))
				velocities[body] = Vector2(y, vy)
			else:
				velocities[body] = Vector2(y, 0.)
			poses[body] = body.quaternion
	var label := "%s %d Hz step %.2f low %.4f rest %.4f vertical %.3f accel %.3f %s" % [id, hz, lip, low, rest, speed, acceleration, worst]
	label += " turn %.2f start %.1f" % [turn, start]
	print(label)
	check(low >= -.001 and rest < .003, label + " missed terrain")
	check(speed < 14. and acceleration < 155. and turn < 14., label + " snapped during transition")
	check(group.lift > 0., label + " failed to launch")
	if stage:
		wildlife.reparent(residents)
		stage.free()
	wildlife.unload(id)
	wildlife.elevation = Callable()


func _roost_turn(group: Dictionary, hz: int, departing: bool, phase: float) -> Vector3:
	var wildlife := residents._wildlife
	var body_node: Node3D = group.animals[0].body
	var dt := 1. / hz
	var start := 1.16 if departing else .84
	if group.moth:
		start = 5.1 if departing else 4.
	start += phase
	var point := Vector3(5., 0., 0.)
	var rain := {"weather": "Rain"}
	group.lift = -1. if departing else 0.
	wildlife.follow(point, start, rain, 0.)
	if departing:
		point = group.root.position
	var peak := 0.
	var least := INF
	var fastest := 0.
	var reverse := PackedFloat32Array()
	reverse.resize(group.animals.size())
	var out := OS.get_environment("STUDIO_OUT")
	var camera: Camera3D
	if out and hz == 60 and phase == 0.:
		camera = Camera3D.new()
		root.add_child(camera)
		camera.projection = Camera3D.PROJECTION_ORTHOGONAL
		camera.size = 1.18 if group.bird else .52
		camera.make_current()
	var action := "takeoff" if departing else "landing"
	if group.origin != "alden":
		action = group.origin + "-" + action
	for tick in hz:
		var before: Array = group.animals.map(func(a): return a.body.rotation.y)
		var last: Array = group.animals.map(func(a): return a.body.position)
		wildlife.follow(point, start + (tick + 1) * dt, rain, dt)
		for i in group.animals.size():
			var body: Node3D = group.animals[i].body
			peak = maxf(peak, absf(angle_difference(before[i], body.rotation.y)))
			var step: Vector3 = body.position - last[i]
			fastest = maxf(fastest, step.length() / dt)
			var mid := lerp_angle(before[i], body.rotation.y, .5)
			reverse[i] += maxf(0., -step.dot(Vector3(sin(mid), 0., cos(mid))))
			for j in i:
				least = minf(least, body.position.distance_to(group.animals[j].body.position))
		if camera and tick in [5, 12, 18, 25, 32, 38]:
			camera.global_position = body_node.global_position + Vector3(1., 4., 3.)
			camera.look_at(body_node.global_position)
			await RenderingServer.frame_post_draw
			var path := out.path_join("%s-%02d.png" % [action, tick])
			check(root.get_texture().get_image().save_png(path) == OK, path)
	if camera:
		camera.free()
	var worst := 0.
	for travel in reverse:
		worst = maxf(worst, travel)
	var trial := "%s %d Hz start %.2f" % [action, hz, start]
	check(worst < .01, "Flight flew backwards on %s by %.3f m" % [trial, worst])
	check(least > (.2 if group.bird or group.local else .06), "Flight crowded on %s at %.3f m" % [trial, least])
	check(fastest < 14., "Flight jumped on %s at %.2f m/s" % [trial, fastest])
	if departing:
		for tick in hz:
			wildlife.follow(point, start + 1. + (tick + 1) * dt, rain, dt)
		for animal in group.animals:
			check(animal.roost_turn == 0., "Flight never resumed circling")
	check(peak < 10. * dt, "Flight snapped around on " + action)
	check(group.lift > 0. if departing else group.lift == -1., "Incomplete flight " + trial)
	return Vector3(worst, least, fastest)


func _escape_path(group: Dictionary, hz: int) -> void:
	var wildlife := residents._wildlife
	var dt := 1. / hz
	var center: Vector3 = group.root.position
	var far := center + Vector3.RIGHT * 5.
	var bird: Node3D = group.animals[0].body
	group.lift = 0.
	wildlife.follow(far, 0., {}, 0.)
	var before := bird.position
	var error := 0.
	var peak := 0.
	var height := 0.
	for tick in range(1, 3 * hz + 1):
		var facing := bird.basis.z
		var last := bird.position
		var pitch := bird.rotation.x
		var near := tick <= hz or (tick > hz + hz / 4. and tick <= hz * 1.5)
		wildlife.follow(center if near else far, tick * dt, {}, dt)
		height = maxf(height, group.lift)
		if tick > 1:
			error = maxf(error, facing.angle_to(bird.position - before))
		peak = maxf(peak, absf(bird.rotation.x - pitch))
		before = last
	print("%s escape %d Hz heading error %.2f degrees" % [group.origin, hz, rad_to_deg(error)])
	check(height > .95 and group.lift < .005, "Incomplete escape and return")
	check(error < .10 + 5. * dt and peak < 31. * dt, "Body does not follow escape arc")
	if not group.fish:
		for tick in 4 * hz:
			wildlife.follow(center if tick < hz else far, tick * dt, {"weather": "Rain"}, dt)
		check(group.lift == -1., "%s still landing at %d Hz" % [group.origin, hz])


func _flight(id: String) -> void:
	var wildlife := residents._wildlife
	wildlife.populate(id, Vector2.ZERO, Color.WHITE, true)
	var group: Dictionary = wildlife._flocks.back()
	var first: MeshInstance3D = group.animals[0].body
	var sibling: MeshInstance3D = group.animals[1].body
	check(first.mesh == sibling.mesh, id + " duplicated flock geometry")
	var limb: MeshInstance3D = group.animals[0].limbs[0]
	wildlife.follow(Vector3.ZERO, 1.21)
	var raised := limb.basis
	wildlife.follow(Vector3.ZERO, 1.58)
	check(not raised.is_equal_approx(limb.basis), id + " tail or wing stuck")
	if group.fish:
		var heading_error := 0.
		var least := INF
		var peak_bank := 0.
		var dt := 1. / 30.
		for frame in 900:
			var t := frame * dt
			wildlife.follow(Vector3.ZERO, t - dt)
			var before: Array = group.animals.map(func(a): return a.body.position)
			wildlife.follow(Vector3.ZERO, t + dt)
			var after: Array = group.animals.map(func(a): return a.body.position)
			wildlife.follow(Vector3.ZERO, t)
			for i in group.animals.size():
				var fish: Node3D = group.animals[i].body
				heading_error = maxf(heading_error, fish.basis.z.angle_to(after[i] - before[i]))
				peak_bank = maxf(peak_bank, -fish.rotation.z)
				for j in i:
					least = minf(least, fish.position.distance_to(group.animals[j].body.position))
		print("Shoal heading error %.2f degrees, closest %.3f m, bank %.2f degrees" % [rad_to_deg(heading_error), least, rad_to_deg(peak_bank)])
		check(heading_error < .095, "Fish swimming across their heading")
		check(least > .46, "Fish crossing through one another")
		check(peak_bank > .08 and peak_bank < .45, "Fish need a gentle bank in turns")
	else:
		_paired_wings(id, group.animals[0])
	if group.bird:
		var heading_error := 0.
		var shallow := INF
		var steep := 0.
		var error := 0.
		var dt := 1. / 30.
		for frame in 180:
			var t := frame * dt
			wildlife.follow(Vector3.ZERO, t - dt)
			var before := first.position
			wildlife.follow(Vector3.ZERO, t + dt)
			var after := first.position
			wildlife.follow(Vector3.ZERO, t)
			var acceleration := (before + after - 2. * first.position) / (dt * dt)
			var inward := Vector3.UP.cross(after - before).normalized()
			heading_error = maxf(heading_error, first.basis.z.angle_to(after - before))
			var bank := -first.rotation.z
			error = maxf(error, absf(bank - atan(acceleration.dot(inward) / 9.81)))
			shallow = minf(shallow, bank)
			steep = maxf(steep, bank)
		check(heading_error < .004, id + " swift flight heading %.4f" % heading_error)
		check(shallow > 0. and steep > shallow * 2., id + " swift bank through turns")
		check(error < .005, id + " swift bank differs from lateral acceleration %.4f" % error)
	if id in ["brin", "oren", "rook"]:
		check(group.animals.size() == 3 and group.animals[0].rear.size() == 2, id + " flight rig")
		var rear: MeshInstance3D = group.animals[0].rear[0]
		check(rear.mesh == group.animals[1].rear[0].mesh, id + " duplicated rear wing")
		check(not rear.basis.is_equal_approx(limb.basis), id + " paired wing phase")
		var least := INF
		var shallow := INF
		var steep := 0.
		group.lift = 0.
		for frame in 240:
			wildlife.follow(Vector3(5., 0., 0.), frame / 12.)
			for i in 3:
				var a: Node3D = group.animals[i].body
				var b: Node3D = group.animals[(i + 1) % 3].body
				least = minf(least, a.position.distance_to(b.position))
				shallow = minf(shallow, -a.rotation.z)
				steep = maxf(steep, -a.rotation.z)
		check(shallow >= -.001 and steep > .04, id + " banked out of the turn")
		if id == "rook":
			check(shallow < .01 and steep > .16, "Ashfall bees need a level hover and banked dash")
		check(least > .68, id + " overlapping flight %.2f" % least)
		group.lift = -1.
		wildlife.follow(Vector3(5., 0., 0.), 1., {"weather": "Rain"})
		check(absf(first.global_position.y - .089 * first.scale.y) < .001, id + " rain roost")
		group.lift = 1.
		wildlife.follow(group.root.position, 1., {"weather": "Rain"})
		check(first.global_position.y > 1., id + " did not flee")
		wildlife.follow(Vector3(40., 0., 0.), 1.)
		check(not group.root.visible, id + " distant insects still rendering")
	if group.bird or group.fish or id in ["mira", "vara"]:
		for hz in [30, 60, 120]:
			_escape_path(group, hz)
	group.lift = 1.
	group.rise_speed = 0.
	wildlife.follow(group.root.position, 2., {}, 1. / 60.)
	var natural := first.global_position
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.rotation = Vector3(-.31, .54, 0.)
	camera.make_current()
	for range_m in [.01, .45, 1., 1.5, 2., 3.]:
		camera.global_position = natural + camera.global_basis.z * range_m
		wildlife.follow(group.root.position, 2., {}, 1. / 60.)
		var shift := camera.global_basis.transposed() * (first.global_position - natural)
		check(shift.y >= 0. and absf(shift.x) + absf(shift.z) < .001, id + " changed flight path sideways")
		if range_m < .5:
			check(shift.y >= 1., id + " flew through the lens")
		if range_m > 2.6:
			check(shift.is_zero_approx(), id + " changed distant flight")
	camera.free()
	if not group.fish:
		var worst := 0.
		var closest := INF
		var fastest := 0.
		for hz in [12, 30, 60, 120]:
			for sample in 24:
				for departing in [false, true]:
					var result := await _roost_turn(group, hz, departing, sample * .5)
					worst = maxf(worst, result.x)
					closest = minf(closest, result.y)
					fastest = maxf(fastest, result.z)
		print("Flight %s reversed %.3f m, closest %.3f m, peak %.2f m/s" % [id, worst, closest, fastest])
		# Start at rest, off the player's path, under a full night sky.
		group.lift = -1.
		wildlife.follow(Vector3(5, 0, 0), 4., {"watch": 3})
		_paired_wings(id, group.animals[0])
		if group.bird:
			check(absf(first.rotation.z) < .001, id + " roosting swift still banking")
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
	if not group.fish:
		await _roost_grade(id, Vector2(.11, -.21), .14, 60, "")


func _crossings() -> void:
	const Grade := preload("res://homeland_grade.gd")
	for id in Grade.SHELVES:
		if id == "fenn":
			continue
		var grade := Grade.new(id, Vector2.ZERO)
		residents.elevation = func(at: Vector3) -> float: return grade.height(Vector2(at.x, at.z))
		residents._person(id, Vector3.ZERO, 2, "Courier")
		var person: Dictionary = residents.locals.back()
		var rig: Node3D = person.rig
		var patch: WARDROBE.Contact = person.contact
		var axis := Vector3(grade.gradient.x, 0., grade.gradient.y).normalized()
		var worst := 0.
		var slip := 0.
		var gap := 0.
		for end in [grade.offset, grade.offset + grade.rise]:
			for direction in [-1., 1.]:
				var heading: Vector3 = axis * direction
				rig.rotation.y = atan2(heading.x, heading.z)
				for shift in [0., .125, .25, .375]:
					var previous := {}
					for frame in 241:
						var distance := frame / 80. - 1.5
						rig.position = axis * (end / grade.gradient.length()) + heading * (distance + shift)
						var before := patch.gradient
						residents._place_steps(person, 3. + distance * 2., 1., 0., 0., 0.)
						residents._ground(person, rig.position)
						if frame:
							worst = maxf(worst, patch.gradient.distance_to(before))
						var planted := INF
						for side in ["l", "r"]:
							var speed := 0.
							for key in ["heel_" + side, "toe_" + side]:
								var mark: Vector4 = patch.ink.get_shader_parameter(key)
								var at := patch.to_global(Vector3(mark.x, mark.z - WARDROBE.Contact.HEIGHT, mark.y))
								gap = maxf(gap, residents.elevation.call(at) - at.y)
								if previous.has(key):
									speed = maxf(speed, at.distance_to(previous[key]))
								previous[key] = at
							planted = minf(planted, speed)
						slip = maxf(slip, planted)
		var label := "%s crossing bank delta %.4f slip %.4f depth %.4f" % [id, worst, slip, gap]
		print(label)
		check(worst < .004 and slip < .002 and gap < .010, label)
		residents.unload(id)
	residents.elevation = Callable()


func _handoff(id: String, hz: int, route: float, watch: int) -> void:
	residents._person(id, Vector3.ZERO, 2, "Courier")
	var person: Dictionary = residents.locals.back()
	var item: MeshInstance3D = person.prop
	var lamp: OmniLight3D = item.get_child(0)
	var scroll := item.mesh
	var grip := item.position
	var arm: Node3D = person.body.get_node("GloveL")
	var wrist: Node3D = arm.get_node("WristL")
	var dt := 1. / hz
	person.route = route
	var previous := Vector3.ZERO
	var energy := 0.
	var rate := 0.
	var brightness := 0.
	var swaps := 0
	var lantern := false
	for frame in range(-1, hz + 1):
		var current := (watch + 3) % 4 if frame < 0 else watch
		residents._courier(person, frame * dt, dt, current)
		var pose := Vector3(arm.rotation.x, arm.rotation.z, wrist.rotation.x)
		var light := lamp.light_energy if lamp.visible else 0.
		if frame >= 0:
			rate = maxf(rate, pose.distance_to(previous) * hz)
			brightness = maxf(brightness, absf(light - energy) * hz)
			if lantern != lamp.visible:
				swaps += 1
		previous = pose
		energy = light
		lantern = lamp.visible
		check(item.position == grip and lantern == (item.mesh != scroll), id + " detached prop")
		if frame == -1 or frame == hz:
			check(lantern == (current >= 2) and (energy > 1.) == lantern, id + " incorrect shift")
	var label := "%s handoff %d Hz route %.2f watch %d arm %.3f rad/s light %.3f/s swaps %d" % [id, hz, route, watch, rate, brightness, swaps]
	print(label)
	check(rate < 7. and brightness < 11. and swaps == int(watch % 2 == 0), label)
	residents.locals.pop_back()
	person.rig.free()


func _yield_glance(id: String, hz: int, facing: float) -> void:
	residents._person(id, Vector3.ZERO, 2, "Courier")
	var person: Dictionary = residents.locals.back()
	person.route = 0. if facing > 0. else 5.5
	var head: Node3D = person.body.get_node("Cowl")
	var eyes: MeshInstance3D = person.eyes
	var dt := 1. / hz
	var peak := 0.
	var previous := 0.
	for frame in 3 * hz:
		var t := frame * dt
		var side := 1. if t < 1.5 else -1.
		var group: Array[Rect2] = []
		if t < 2.25:
			group.append(residents.visitor_bounds(Vector3(.8 * facing, 0., -.5 * side)))
			group.append(residents.visitor_bounds(Vector3(0., 0., .55 * side)))
			if frame % 2:
				group.reverse()
		residents._courier(person, t, dt, 1, group)
		residents._glance(person, Vector3(.8 * facing, 0., -.5 * side), t, 1. - exp(-5. * dt))
		var yaw := head.rotation.y
		peak = maxf(peak, absf(yaw - previous) / dt)
		previous = yaw
		if frame == roundi(1.4 * hz) or frame == roundi(2.2 * hz):
			var aim := -side * facing
			var gaze := eyes.get_blend_shape_value(3) - eyes.get_blend_shape_value(2)
			check(aim * yaw > .22 and aim * gaze > .07, id + " missed the closer visitor")
	check(absf(previous) < .02 and peak < 5., id + " snapped or held a glance")
	print("%s yielding at %d Hz facing %d peak %.3f rad/s" % [id, hz, facing, peak])
	residents.unload(id)


func _blinks(id: String) -> void:
	residents._person(id, Vector3.ZERO, 0, "Trader")
	var person: Dictionary = residents.locals.back()
	var eyes: MeshInstance3D = person.eyes
	var portrait := preload("res://speaker_portrait.gd").new()
	root.add_child(portrait)
	portrait.present(person, false)
	var hero := preload("res://field_actor.gd").new()
	root.add_child(hero)
	hero.set_process(false)
	hero.spawn({"hero_id": id, "id": "0", "x": 0., "z": 0.}, false)
	for hz: int in [10, 15, 30, 60]:
		var dt := 1. / hz
		var label := "%s at %d Hz" % [id, hz]
		var peak := Vector3.ZERO
		var lids := Vector3.ZERO
		hero.bones._blink_due = .14
		portrait.elapsed = 3.6 + portrait.phase * .18 - .44 - .14
		portrait.next_frame = 0.
		portrait._pose()
		for frame in ceili(.55 * hz):
			var clock: float = 4. + person.phase * .16 - person.phase - .14 + (frame + 1) * dt
			residents._glance(person, Vector3(1., 0., 2.), clock, 1.)
			hero.bones._express(dt, 0., 0., false, 0.)
			portrait._process(dt)
			var faces := [eyes, hero.bones._eyes, portrait.eyes]
			for index in faces.size():
				var face: MeshInstance3D = faces[index]
				lids[index] = face.get_blend_shape_value(0)
				var gaze := face.get_blend_shape_value(2) + face.get_blend_shape_value(3)
				check(lids[index] + gaze <= 1.001, label + " gaze through a closed lid")
			peak = peak.max(lids)
		check(peak.is_equal_approx(Vector3.ONE), label + " missed blink " + str(peak))
		check(lids.is_zero_approx(), label + " missed reopening")
	var head: Node3D = person.body.get_node("Cowl")
	head.rotation.y = .55
	residents.visitor_face = eyes.to_global(eyes.get_aabb().get_center() + Vector3.BACK * 2.)
	residents._glance(person, Vector3(1., 0., 2.), 1., 1.)
	check(eyes.get_blend_shape_value(2) + eyes.get_blend_shape_value(3) < .01, id + " kept looking past visitor")
	residents.visitor_face = Vector3.INF
	portrait.clear()
	portrait.free()
	hero.free()
	residents.unload(id)


func _training_tools(places: Array, prefix: String) -> void:
	var out := OS.get_environment("STUDIO_OUT")
	var stage := SubViewport.new()
	stage.size = Vector2i(1080, 720)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	residents.reparent(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.size = 2.55
	camera.position = Vector3(0., 1.58, 5.)
	camera.look_at(Vector3(0., .96, 0.))
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("273240"))
	for i in places.size():
		var place: String = places[i]
		var style: String = {"vale": "Pip", "alden": "Pella", "courier": "Courier"}.get(place, place + "Instructor")
		if place == "courier":
			residents._person("alden", Vector3(-279.79, .022, 7.79), 2, "Courier")
		else:
			residents._instructor(place, Vector3(-8., .022, .63) if place == "vale" else Vector3(-325., .022, 0.))
		var entry: Dictionary = residents.locals.back()
		var item: MeshInstance3D = entry.prop
		check(item.mesh == residents._mesh_cache[style + "Work"], style + " tool")
		check(entry.body.get_children().any(func(node): return node is MeshInstance3D and node.mesh == residents._mesh_cache[style + "Jacket"]), style + " jacket")
		entry.rig.position = Vector3((i - 1) * 1.16, 0., 0.)
	for watch in [1, 2, 3, 0]:
		for frame in 66:
			for entry in residents.locals:
				POSE.traveler_pose(entry.rig, frame / 60., .3, 0.)
				residents._shift(entry, frame / 60., watch, .55, 1. / 60.)
		for entry in residents.locals:
			var expected: Mesh = residents._mesh_cache.WardenWork if watch >= 2 else entry.get("day_tool", residents._mesh_cache.CourierWork)
			check(entry.prop.mesh == expected, "lost work tool at shift change")
		if out and watch != 3:
			for view in ["front", "side", "rear"]:
				for entry in residents.locals:
					entry.rig.rotation.y = {"front": -.23, "side": PI * .48, "rear": PI}[view]
				await RenderingServer.frame_post_draw
				var path := out.path_join("%s-%d-%s.png" % [prefix, watch, view])
				check(stage.get_texture().get_image().save_png(path) == OK, "capture " + path)
	for entry in residents.locals:
		entry.rig.free()
	residents.locals.clear()
	residents.reparent(root)
	stage.queue_free()
	print("Checked trainer views and shift tools ", places)


func _river_frames() -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(1200, 600)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.size = 3.85
	camera.position = Vector3(.3, 2.8, 10.)
	camera.look_at(Vector3(0., .76, 2.32))
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("273240"))
	var boats := preload("res://paper_boats.gd").new()
	stage.add_child(boats)
	residents.reparent(stage)
	for frame in range(221):
		boats.drift(5 if frame < 30 else 7, Vector3.ZERO, 1. / 60., frame >= 30)
		residents.river_gathering(boats, true)
		for entry in residents.locals:
			residents._watch_boats(entry, Vector3.ZERO, frame / 60., .08)
		if frame in [29, 65, 97, 127, 165, 220]:
			await RenderingServer.frame_post_draw
			var path := OS.get_environment("STUDIO_OUT").path_join("bridge-%03d.png" % frame)
			check(stage.get_texture().get_image().save_png(path) == OK, path)


func _river_gathering(hz: int) -> void:
	var boats := preload("res://paper_boats.gd").new()
	var guests := WARDROBE.new()
	root.add_child(boats)
	root.add_child(guests)
	boats.drift(5, Vector3.ZERO, .01)
	guests.river_gathering(boats, true)
	check(guests.locals.size() == 4, "Expected both households and miners")
	var feet: Dictionary = {}
	var turns := PackedFloat32Array([0., 0., 0., 0.])
	var peaks := PackedFloat32Array([0., 0., 0., 0.])
	var elapsed := 0.
	for frame in range(hz * 4):
		var dt := (.67 if frame % 2 else 1.33) / hz
		var lit := frame >= hz / 2
		boats.drift(7 if lit else 5, Vector3.ZERO, dt, lit)
		guests.river_gathering(boats, true)
		elapsed += dt
		for guest in guests.locals:
			var slot: int = guest.river
			var body: Node3D = guest.body
			var face: Node3D = body.get_node("Cowl")
			var prior := face.global_basis.z.normalized()
			guests._watch_boats(guest, Vector3.ZERO, elapsed, 1. - exp(-dt * 5.))
			if frame > 0:
				check(prior.angle_to(face.global_basis.z.normalized()) < 2.6 * dt, "Abrupt memorial turn")
			for side in ["L", "R"]:
				var boot: Node3D = body.get_node("Thigh%s/Boot%s" % [side, side])
				if frame == 0:
					feet[boot] = boot.global_transform
				check(boot.global_transform.is_equal_approx(feet[boot]), "Drifting memorial stance")
			if not lit:
				check(is_zero_approx(body.rotation.x), "Bowed before ignition")
			if body.rotation.x > .02 and turns[slot] == 0.:
				turns[slot] = elapsed
			peaks[slot] = maxf(peaks[slot], body.rotation.x)
			if boats.ceremony >= 3.:
				var wick := boats.boats[slot].to_global(Vector3(0., .333, 0.))
				var eyes: MeshInstance3D = guest.eyes
				var target := wick - eyes.to_global(eyes.get_aabb().get_center())
				check(face.global_basis.z.angle_to(target) < .18, "Lost the moving flame")
				check(body.rotation.x < .08 and peaks[slot] > .14, "Memorial bow failed to settle")
	for i in range(1, 4):
		check(turns[i] - turns[i - 1] > .16, "Mourners moved in lockstep")
	guests.river_gathering(boats, false)
	guests.follow(Vector3.ZERO)
	for guest in guests.locals:
		check(not guest.rig.visible, "Guests stayed after turn-in")
	boats.drift(0, Vector3.ZERO, .01)
	for frame in range(2 * hz):
		boats.drift(7, Vector3.ZERO, 1. / hz, true)
		guests.river_gathering(boats, true)
		guests.follow(Vector3.ZERO)
		for guest in guests.locals:
			check(guest.rig.visible and is_equal_approx(guest.body.rotation.x, .064), "Replayed ceremony on reload")
	print("Kingfisher Bridge at %d Hz, bows began at %s" % [hz, turns])
	guests.free()
	boats.free()


func _watch_gestures(id: String, role: String, out: String) -> void:
	residents._person(id, Vector3.ZERO, 0, role)
	var person: Dictionary = residents.locals.back()
	var wrist: Node3D = person.body.get_node("GloveR/WristR")
	var face: Node3D = person.body.get_node("Cowl")
	for hz: int in [30, 60, 120]:
		var dt := 1. / hz
		var speed := 0.
		var pitch := 0.
		for watch: int in [3, 0]:
			var previous := Vector3.ZERO
			var angle := 0.
			for tick in range(-1, hz + 1):
				var t := 1.35 + tick * dt
				residents.report.watch = (watch + 3) % 4 if tick < 0 else watch
				POSE.pose(person.rig, t, false, 0., false)
				residents._gesture(person, t, 0., dt)
				var hand := wrist.to_global(WARDROBE.FOREARM)
				if tick >= 0:
					speed = maxf(speed, hand.distance_to(previous) * hz)
					pitch = maxf(pitch, absf(face.rotation.x - angle) * hz)
				previous = hand
				angle = face.rotation.x
				if out and hz == 60 and id == "alden" and role == "Courier" and tick in [-1, 0, 12, 24, 36, 60]:
					await process_frame
					await RenderingServer.frame_post_draw
					var path := out.path_join("watch-%d-%02d.png" % [watch, tick + 1])
					check(residents.get_viewport().get_texture().get_image().save_png(path) == OK, path)
			var effort := 1. if watch != 3 or role == "Warden" else .19
			check(is_equal_approx(person.eyes.get_blend_shape_value(1), .56 * effort), role + " wrong watch posture")
		var label := "%s %s %d Hz watch hand %.4f m/s pitch %.4f rad/s" % [id, role, hz, speed, pitch]
		print(label)
		check(speed < 3. and pitch < 2., label)
	residents.report.erase("watch")
	residents.locals.pop_back()
	person.rig.free()


func _speaker_swim(hz: int, direction: float, out: String) -> void:
	residents._person("fenn", Vector3.ZERO, 0, "Trader")
	var host: Dictionary = residents.locals.back()
	residents._person("fenn", Vector3.ZERO, 0, "Trader")
	var reference: Dictionary = residents.locals.back()
	var rig: Node3D = host.rig
	var body: Node3D = host.body
	var tail: Node3D = body.get_node("Tail")
	var fin: Node3D = tail.get_node("Fluke")
	var destination := Vector3.RIGHT * direction * 1.55
	var blocked: Array[Rect2] = [residents.visitor_bounds(Vector3.ZERO), residents.visitor_bounds(destination)]
	var clear: Array[Rect2] = []
	reference.rig.hide()
	var idle_tail: Node3D = reference.body.get_node("Tail")
	var idle_fin: Node3D = idle_tail.get_node("Fluke")
	var pause := hz >> 1
	var dt := 1. / hz
	var parked := Vector3.ZERO
	var peak := 0.
	var previous := 0.
	var heading := 0.
	var returning := 0.
	var trail := 0.
	var follow := 0.
	for tick in range(-hz, hz * 6):
		var t := 1. + tick * dt
		if tick == 0:
			host.speaking = true
			reference.speaking = true
			WARDROBE.separate_speaker(host, Vector3.ZERO, Vector3.RIGHT * direction)
		if tick == hz * 3:
			check(rig.position.is_equal_approx(destination), "Swimmer missed speaker mark")
			host.erase("speaking")
			reference.erase("speaking")
		var waiting := tick >= pause and tick < pause * 3
		if tick == pause:
			parked = rig.position
		residents._greet(host, rig.position + Vector3.BACK * 2., t, dt, blocked if waiting else clear)
		residents._greet(reference, Vector3.BACK * 2., t, dt)
		var bank: float = (reference.body.rotation.z - body.rotation.z) * direction
		var sweep := (tail.rotation.y - idle_tail.rotation.y) * direction
		var drag := (fin.rotation.y - idle_fin.rotation.y) * direction
		if waiting:
			check(rig.position.is_equal_approx(parked), "Blocked swimmer drifted")
		if tick == pause * 3 - 1 or tick == hz * 6 - 1:
			check(absf(bank) + absf(sweep) + absf(drag) < .015, "Swimmer kept leaning after stopping")
		peak = maxf(peak, absf(bank - previous) * hz)
		previous = bank
		if tick < hz * 3:
			heading = maxf(heading, bank)
			trail = maxf(trail, sweep)
			follow = maxf(follow, drag)
		else:
			returning = maxf(returning, -bank)
		if out and hz == 60 and direction > 0. and tick in [0, 22, 80, 145, 205, 310]:
			await process_frame
			await RenderingServer.frame_post_draw
			var path := out.path_join("swim-%03d.png" % tick)
			check(residents.get_viewport().get_texture().get_image().save_png(path) == OK, path)
	var label := "Fenn %d Hz side %d bank %.4f return %.4f speed %.4f tail %.4f fin %.4f" % [hz, direction, heading, returning, peak, trail, follow]
	print(label)
	check(heading > .075 and returning > .075 and peak < 1.6 and trail > .13 and follow > .09, label)
	check(rig.position.is_zero_approx() and not host.has("sidestep"), "Swimmer missed return")
	residents.locals.pop_back()
	reference.rig.free()
	residents.locals.pop_back()
	rig.free()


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
	if "--work-glance" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		var out := OS.get_environment("STUDIO_OUT") if "--work-glance" in OS.get_cmdline_user_args() else ""
		if out:
			_courier_stage(out, Vector3(0., 1.9, 4.8), Vector3(0., 1.23, 0.))
			residents.get_viewport().get_camera_3d().size = 2.92
		var circles: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_circles.json"))
		for id in circles:
			for hz in [30, 60, 120]:
				await _work_glance(id, circles[id], hz, out)
		if "--work-glance" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--escort-clearance" in OS.get_cmdline_user_args():
		for id in ["alden", "fenn"]:
			for hz in [30, 60, 120]:
				_guide_at_home(id, hz)
				for wait in [0., .8]:
					_escort_passing(id, hz, wait)
		quit(int(failed))
		return
	if "--welcome" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for role in WARDROBE.CUTS:
			_planted_gesture(role)
		var out := OS.get_environment("STUDIO_OUT") if "--welcome" in OS.get_cmdline_user_args() else ""
		if out:
			_courier_stage(out, Vector3(2.8, 1.85, -4.), Vector3(0., 1.09, 0.))
			residents.get_viewport().get_camera_3d().size = 2.3
		for hero in preload("field_career_data.gd").roster():
			for hz: int in [30, 60, 120]:
				_ride_past(hero.id, hz)
				await _greeting(hero.id, hz, out if hero.id == "alden" and hz == 60 else "")
		if "--welcome" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--speaker-swim" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		var out := OS.get_environment("STUDIO_OUT") if "--speaker-swim" in OS.get_cmdline_user_args() else ""
		if out:
			_courier_stage(out, Vector3(3.05, 2.4, 4.), Vector3(.78, 1., 0.))
			residents.get_viewport().get_camera_3d().size = 2.55
		for hz: int in [30, 60, 120]:
			for side: float in [-1., 1.]:
				await _speaker_swim(hz, side, out)
		if "--speaker-swim" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--watch-gestures" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		var out := OS.get_environment("STUDIO_OUT") if "--watch-gestures" in OS.get_cmdline_user_args() else ""
		if out:
			_courier_stage(out, Vector3(-2., 1.6, 4.), Vector3(0., 1.27, 0.))
			residents.get_viewport().get_camera_3d().size = 1.53
		for hero in preload("field_career_data.gd").roster():
			for role in WARDROBE.CUTS:
				await _watch_gestures(hero.id, role, out)
		if "--watch-gestures" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--fittings" in OS.get_cmdline_user_args():
		for hero in preload("field_career_data.gd").roster():
			for role in WARDROBE.CUTS:
				_inspect(hero.id, role)
			residents.unload(hero.id)
			await process_frame
		check(residents.locals.is_empty(), "Residents retained after fittings")
		quit(int(failed))
		return
	if "--memorial" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for hz in [24, 60]:
			_river_gathering(hz)
		if OS.get_environment("STUDIO_OUT") and "--memorial" in OS.get_cmdline_user_args():
			await _river_frames()
		if "--memorial" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--training-tools" in OS.get_cmdline_user_args():
		await _training_tools(["vale", "courier", "alden"], "tools")
		await _training_tools(["rook", "brin", "sol"], "forge")
		await _training_tools(["mira", "oren", "fenn"], "garden")
		await _training_tools(["kest", "vara", "courier"], "thread")
		quit(int(failed))
		return
	if "--courier-passing" in OS.get_cmdline_user_args() or "--couriers" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		var out := OS.get_environment("STUDIO_OUT") if "--courier-passing" in OS.get_cmdline_user_args() else ""
		if out:
			_courier_stage(out, Vector3(3.1, 5., 5.), Vector3(.2, .84, .36))
		for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
			for hz in [30, 60, 120]:
				for direction in [-1., 1.]:
					await _courier_passing(id, hz, direction, out)
		if "--courier-passing" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--couriers" in OS.get_cmdline_user_args():
		for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
			_courier_paths(id)
			if id != "fenn":
				for hz in [30, 60, 120]:
					for grade in [Vector2.ZERO, Vector2(.14, -.08), Vector2(-.14, .08)]:
						_turns(id, hz, grade, false)
						_turns(id, hz, grade, true)
			if id in ["alden", "fenn"]:
				_inspect(id, "Courier")
			residents.unload(id)
			await process_frame
		quit(int(failed))
		return
	if "--courier-endpoints" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		var out := OS.get_environment("STUDIO_OUT") if "--courier-endpoints" in OS.get_cmdline_user_args() else ""
		if out:
			_courier_stage(out, Vector3(6., 4.7, 2.), Vector3(1.5, .86, .22))
		for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
			for hz in [30, 60, 120]:
				for side in [-1., 1.]:
					await _courier_endpoint(id, hz, side, out)
				await _courier_endpoint(id, hz, 1., out, true)
			await process_frame
		if "--courier-endpoints" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--blinks" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
			_blinks(id)
		if "--blinks" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--arrivals" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
			for hz in [24, 60, 120]:
				for speed in [4.6, 6.67]:
					for side in [-1., 1.]:
						_arrival(id, hz, speed, side)
		if "--arrivals" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--shoal-clearance" in OS.get_cmdline_user_args():
		residents.circles = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_circles.json"))
		for watch in residents.circles.fenn.hours.size():
			_shoal_clearance(watch)
			await process_frame
		quit(int(failed))
		return
	if "--tool-clearance" in OS.get_cmdline_user_args():
		residents.circles = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_circles.json"))
		for id in residents.circles:
			for watch in residents.circles[id].hours.size():
				for direction in [1., -1.]:
					_pair_clearance(id, watch, direction)
			await process_frame
		var origins: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_origins.json"))
		var library: Node = load("res://assets/region_origins.glb").instantiate()
		for story in origins.stories:
			_counter_clearance(story, library)
		library.free()
		print("Verified 15 worker pairs across four shifts in both directions and nine workshop counters")
		quit(int(failed))
		return
	if OS.get_cmdline_user_args().is_empty() or "--crowded-shift" in OS.get_cmdline_user_args():
		var circles: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_circles.json"))
		for id in circles:
			for hz in [30, 120]:
				_crowded_shift(id, circles[id], hz)
			await process_frame
		if "--crowded-shift" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--work-interruption" in OS.get_cmdline_user_args():
		var circles: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_circles.json"))
		for id in circles:
			for slot in circles[id].roles.size():
				for watch in circles[id].hours.size():
					for hz in [30, 60, 120]:
						_work_interruption(id, circles[id], slot, watch, hz)
			await process_frame
		if "--work-interruption" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--cross-slope" in OS.get_cmdline_user_args():
		for id in GRADES.SHELVES:
			for role in ["Trader", "Warden", "Courier"]:
				for hz in [24, 60]:
					_cross_slope(id, role, hz)
			await process_frame
		if "--cross-slope" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--square" in OS.get_cmdline_user_args() or "--swimming-workers" in OS.get_cmdline_user_args():
		for hz in [30, 60, 120]:
			_swimming_workers(hz)
			await process_frame
		if "--swimming-workers" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--escort-pivot" in OS.get_cmdline_user_args():
		var out := OS.get_environment("STUDIO_OUT")
		if out:
			_courier_stage(out, Vector3(4., 1.4, 6.8), Vector3(0., .50, 4.60))
			residents.get_viewport().get_camera_3d().size = 1.28
		await _escort_reversal("alden", 120, 3, 180., out)
		quit(int(failed))
		return
	if "--escort" in OS.get_cmdline_user_args():
		for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
			for hz in [30, 60, 120]:
				_guide_at_home(id, hz)
				await _escort_reversals(id, hz)
				_escort_route(id, hz)
				for wait in [0., .8]:
					_escort_passing(id, hz, wait)
		quit(int(failed))
		return
	if "--instructor-crossing" in OS.get_cmdline_user_args():
		_instructor_lane()
		for model in preload("res://field_mount.gd").GAITS:
			for hz in [30, 60, 120]:
				for direction in [-1., 1.]:
					_instructor_crossing(model, hz, direction)
		quit(int(failed))
		return
	if "--instructors" in OS.get_cmdline_user_args():
		for id in ["fenn", "rook", "oren", "brin", "alden", "mira", "vara", "kest", "sol"]:
			for hz in [30, 60, 120]:
				_instructor_route(id, hz)
				_instructor_return(id, hz)
		quit(1 if failed else 0)
		return
	if "--roost-grade" in OS.get_cmdline_user_args():
		for id in ["alden", "sol", "kest", "brin", "rook", "oren", "mira", "vara", "delta"]:
			var out := OS.get_environment("STUDIO_OUT")
			if "--sweep" in OS.get_cmdline_user_args():
				for i in 24:
					await _roost_grade(id, Vector2(.11, -.21), .14, 30, "", i * .5)
				continue
			await _roost_grade(id, Vector2(.11, -.21), .14, 60, out)
			if not out:
				await _roost_grade(id, Vector2(-.1, .19), -.12, 30, "", 5.4)
				await _roost_grade(id, Vector2(.11, -.21), .14, 120, "", 4.9)
				await _roost_grade(id, Vector2(.11, -.21), .14, 30, "", .4)
		quit(int(failed))
		return
	if "--flight" in OS.get_cmdline_user_args():
		if OS.get_environment("STUDIO_OUT"):
			var light := DirectionalLight3D.new()
			root.add_child(light)
			light.rotation.x = -1.
		for id in ["fenn", "rook", "oren", "brin", "alden", "mira", "vara", "kest", "sol", "delta"]:
			await _flight(id)
		await process_frame
		quit(1 if failed else 0)
		return
	if "--departure" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
			for hz in [10, 30, 60]:
				for resume in [false, true]:
					_behind_guide(id, hz, resume)
			for hz in [30, 60, 120]:
				for wave in [false, true]:
					_departure(id, hz, wave)
			residents.unload(id)
			await process_frame
		if "--departure" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--seams" in OS.get_cmdline_user_args():
		for id in ["alden", "brin", "mira", "kest", "oren", "rook", "vara", "sol"]:
			for hz in [30, 60, 120]:
				_visitor_seams(id, hz)
			residents.unload(id)
			await process_frame
		quit(int(failed))
		return
	if "--footfalls" in OS.get_cmdline_user_args():
		for id in ["alden", "brin", "mira", "kest", "oren", "rook", "vara", "sol"]:
			for hz in [30, 60, 120]:
				for grade in [Vector2.ZERO, Vector2(.14, -.08), Vector2(-.14, .08)]:
					_footfalls(id, hz, grade)
				for side in [-1., 1.]:
					_footfalls(id, hz, Vector2.ZERO, side)
			residents.unload(id)
			await process_frame
		quit(int(failed))
		return
	if "--glance" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
			for hz in [30, 60, 120]:
				for facing in [-1., 1.]:
					_yield_glance(id, hz, facing)
				await process_frame
		if "--glance" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--crossings" not in OS.get_cmdline_user_args():
		for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
			for hz in [30, 60, 120]:
				for route in [.5, 4.05]:
					for watch in 4:
						_handoff(id, hz, route, watch)
	if "--handoff" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	_crossings()
	if "--crossings" in OS.get_cmdline_user_args():
		quit(1 if failed else 0)
		return
	for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
		for hz in [30, 60, 120]:
			for side in [-1., 1.]:
				_square_visitors(id, hz, side)
		for festival in [false, true]:
			var baseline := _square_steps(id, 30, festival)
			check(absf(_square_steps(id, 60, festival, true) - baseline) < .01, id + " uneven square steps")
			for hz in [60, 120]:
				check(absf(_square_steps(id, hz, festival) - baseline) < .01, id + " rate-dependent square steps")
		residents.unload(id)
		await process_frame
	if "--square" in OS.get_cmdline_user_args():
		quit(1 if failed else 0)
		return
	for id in ["alden", "brin", "mira", "kest", "oren", "rook", "fenn", "vara", "sol"]:
		for hz in [30, 60, 120]:
			_guide_at_home(id, hz)
			await _escort_reversals(id, hz)
			_escort_route(id, hz)
			for wait in [0., .8]:
				_escort_passing(id, hz, wait)
			_instructor_route(id, hz)
			_instructor_return(id, hz)
		_courier_paths(id)
		await _flight(id)
		if id == "fenn":
			for hz in [30, 60, 120]:
				for direction in [-1., 1.]:
					_swimmer_turn(hz, direction)
		else:
			for hz in [30, 60, 120]:
				_visitor_seams(id, hz)
				for side in [-1., 1.]:
					_footfalls(id, hz, Vector2.ZERO, side)
				for grade in [Vector2.ZERO, Vector2(.14, -.08), Vector2(-.14, .08)]:
					_visitor_turn(id, hz, grade)
					_footfalls(id, hz, grade)
					_turns(id, hz, grade, false)
					_turns(id, hz, grade, true)
		for role in WARDROBE.CUTS:
			_inspect(id, role)
		residents.unload(id)
		await process_frame
	await _flight("delta")
	check(residents.locals.is_empty(), "residents retained after departure")
	if not failed:
		print(
			"54 civic fittings, 162 conversations, sole contacts, greetings, nine night shifts and ten flocks verified."
		)
	quit(1 if failed else 0)
