extends SceneTree
## Exercise the equipment camera and the real starter-site arm solver.
const Tailor := preload("res://equipment.gd")
const CONTACT := preload("res://work_contact.gd")
var failed := false
var out := OS.get_environment("STUDIO_OUT")


func check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failed = true


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	if out:
		DirAccess.make_dir_recursive_absolute(out)
	var panel := Tailor.new()
	root.add_child(panel)
	_gestures(panel)
	if "--gestures" in OS.get_cmdline_user_args():
		panel.free()
		quit(int(failed))
		return
	panel.set_process(false)
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join("shared")
	var roster: Array = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_roster.json")))
	panel.stylist.catalog({
		"customization": JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_appearance.json"))),
		"headwear": JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_headwear.json")))
	})
	var paths := preload("field_career_data.gd").classes(roster)
	var quivers := "--quiver" in OS.get_cmdline_user_args()
	for row in roster:
		row.hero_id = row.id
		row.starter_armor = row.get("starter_armor", row.armor_type)
		panel.who = row.id
		panel.current = row
		panel._spawn()
		panel.actor.set_process(false)
		panel.actor.attire.refresh([], row.role, row.title, row)
		panel.closeup = true
		if "--gloves" in OS.get_cmdline_user_args():
			for path in row.paths:
				var card: Dictionary = paths[path].duplicate()
				card.hero_id = row.id
				card.starter_armor = card.get("starter_armor", card.armor_type)
				var item := {
					"id": "study_hands", "slot": "hands", "equipped": true,
					"role": card.role, "armor_type": card.armor_type, "level": 1, "rarity": "common",
				}
				panel.actor.attire.refresh([item], card.role, card.title, card)
				await _pose(panel, "hands", "-" + path + "-" + card.armor_type)
			continue
		if "--shoulders" in OS.get_cmdline_user_args():
			panel._point_at("shoulders")
			check(not panel._tracking and not panel.actor.attire.relics.inspect_hands, row.id + " empty shoulder")
			for path in row.paths:
				var card: Dictionary = paths[path].duplicate()
				card.hero_id = row.id
				card.starter_armor = card.get("starter_armor", card.armor_type)
				var item := {
					"id": "study_shoulders", "slot": "shoulders", "equipped": true,
					"role": card.role, "armor_type": card.starter_armor, "level": 9, "rarity": "epic",
				}
				panel.actor.attire.refresh([item], card.role, card.title, card)
				await _pose(panel, "shoulders", "" if row.trait == path else "-" + path)
				panel._zoom()
				check(not panel._tracking and not panel.actor.attire.relics.inspect_hands, row.id + " full view")
				panel._zoom()
				panel.actor.attire.refresh([], card.role, card.title, card)
				panel._point_at("shoulders")
				check(not panel._tracking and not panel.actor.attire.relics.inspect_hands, row.id + " removed shoulder")
			continue
		if quivers:
			for path in row.paths:
				var card: Dictionary = paths[path].duplicate()
				if card.starter_prop != "Longbow":
					continue
				card.hero_id = row.id
				card.starter_armor = card.get("starter_armor", card.armor_type)
				var item := {"slot": "off_hand", "form": "Longbow", "rarity": "rare", "role": card.role, "equipped": true}
				panel.actor.attire.refresh([item], card.role, card.title, card)
				await _pose(panel, "off_hand", "-" + path)
				var pin: MeshInstance3D = panel.actor.attire.relics.harness._left
				check(panel._tracking == pin and pin.is_visible_in_tree(), row.id + " accessory hidden")
				check(cos(panel.actor.rotation.y) < -.5, row.id + " accessory behind wearer")
				panel._point_at("hands")
				panel._process(1.)
				check(cos(panel.actor.rotation.y) > .5, row.id + " failed to turn back")
			continue
		for empty in ["hands", "wrists"]:
			panel._point_at(empty)
			check(panel._tracking.name == &"WristL", row.id + " missing empty " + empty)
		panel._point_at("ring_1")
		check(panel._tracking.name == &"WristL", row.id + " empty ring lost its hand")
		var kit := []
		for slot in ["ring_1", "ring_2", "hands", "wrists", "off_hand"]:
			kit.append({
				"id": "study_" + slot, "equipped": true, "slot": slot,
				"role": row.role, "armor_type": row.starter_armor, "level": 9, "rarity": "epic",
				"upgrade": 3, "gem": "test",
			})
		panel.actor.attire.refresh(kit, row.role, row.title, row)
		_check_bracers(panel.actor.attire, row.id)
		for slot in ["ring_1", "ring_2", "hands", "wrists", "feet", "off_hand", "main_hand", "head"]:
			await _pose(panel, slot)
		panel.actor.bones.study = null
		_survey(panel.actor, row.id)
		_pickup(panel.actor, row.id)
		_mirror(panel, row)
		print("Checked ", row.id, " inspections and object poses")
	panel.free()
	quit(int(failed))


func _check_bracers(attire: Node3D, hero: String) -> void:
	for side in ["L", "R"]:
		var cuff: MeshInstance3D = attire._anchors[side]
		var wrist := cuff.get_parent() as MeshInstance3D
		var trim := wrist.get_node("FittedWrists") as MeshInstance3D
		var sign_x := -1. if side == "L" else 1.
		var axis := Vector3(.068 * sign_x, -.932, .36).normalized()
		var size: float = attire.relics.harness.HAND_SIZE.get(hero, 1.)
		var label: String = hero + " " + side
		var arrays := cuff.mesh.surface_get_arrays(0)
		var vertices: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
		var normals: PackedVector3Array = arrays[Mesh.ARRAY_NORMAL]
		var indices: PackedInt32Array = arrays[Mesh.ARRAY_INDEX]
		check(indices.size() > vertices.size(), label + " lacks shared cuff vertices")
		var smooth := 0
		for i in vertices.size():
			var radial := vertices[i].slide(axis).normalized()
			if radial.dot(normals[i].slide(axis).normalized()) > .9999:
				smooth += 1
		check(smooth >= 48, label + " faceted wrist shading")
		var radius := 0.
		for vertex in cuff.mesh.get_faces():
			var point: Vector3 = cuff.transform * vertex
			if axis.dot(point) > .26:
				radius = maxf(radius, point.slide(axis).length())
		check(radius > .076 * size and radius < .096 * size, label + " wrist radius %f" % radius)
		var nearest := INF
		var peak := 0.
		for vertex in trim.mesh.get_faces():
			var placed: Vector3 = trim.transform * vertex
			var height := placed.slide(axis).length() / size
			nearest = minf(nearest, height)
			peak = maxf(peak, height)
			if absf(placed.dot(axis) + vertex.y) > .0001:
				check(false, label + " skewed ornament")
				break
		check(nearest < .096 and peak > .114 and peak < .128, label + " unseated setting %f to %f" % [nearest, peak])


func _gestures(panel: Tailor) -> void:
	panel._frame()
	var original := panel.turn
	var full := panel.camera.size
	var mouse := InputEventMouseButton.new()
	mouse.button_index = MOUSE_BUTTON_LEFT
	mouse.pressed = true
	mouse.device = InputEvent.DEVICE_ID_EMULATION
	var motion := InputEventMouseMotion.new()
	motion.relative.x = 20.
	motion.device = mouse.device
	panel.view.gui_input.emit(mouse)
	panel.view.gui_input.emit(motion)
	check(not panel.dragging and panel.turn == original, "Emulated mouse rotated the equipment preview")
	var touch := InputEventScreenTouch.new()
	touch.pressed = true
	touch.position = Vector2(50, 100)
	panel.view.gui_input.emit(touch)
	var drag := InputEventScreenDrag.new()
	drag.position = Vector2(70, 100)
	drag.relative.x = 20.
	panel.view.gui_input.emit(drag)
	panel.view.gui_input.emit(motion)
	var angle := panel.turn
	check(is_equal_approx(angle, original + .26), "Finger drag must turn the preview exactly once")
	touch.index = 3
	touch.position.x = 170.
	panel.view.gui_input.emit(touch)
	drag.index = 3
	drag.position.x = 175.
	panel.view.gui_input.emit(drag)
	check(not panel.closeup, "Small finger jitter changed the equipment zoom")
	drag.position.x = 240.
	panel.view.gui_input.emit(drag)
	check(panel.closeup and panel.camera.size < full, "Spreading fingers did not inspect equipment")
	var magnify := InputEventMagnifyGesture.new()
	magnify.factor = .8
	panel.view.gui_input.emit(magnify)
	check(panel.closeup, "Trackpad gesture interrupted an active pinch")
	drag.position.x = 150.
	panel.view.gui_input.emit(drag)
	check(not panel.closeup and panel.camera.size == full, "Pinching did not return to the full outfit")
	touch.pressed = false
	panel._input(touch)
	drag.index = 0
	panel.view.gui_input.emit(drag)
	check(panel.turn == angle, "Pinch or trailing finger rotated the equipment preview")
	touch.index = 0
	panel._input(touch)
	magnify.factor = 1.2
	panel.view.gui_input.emit(magnify)
	check(panel.closeup, "Trackpad magnification did not zoom in")
	magnify.factor = .8
	panel.view.gui_input.emit(magnify)
	check(not panel.closeup, "Trackpad magnification did not zoom out")
	touch.pressed = true
	panel.view.gui_input.emit(touch)
	panel.view.gui_input.emit(drag)
	check(is_equal_approx(panel.turn, angle + .26), "New touch did not rotate after a pinch")
	panel.hide()
	panel.show()
	check(panel.preview_touches.is_empty(), "Equipment retained touch input after hiding")
	mouse.device = 0
	motion.device = 0
	panel.view.gui_input.emit(mouse)
	panel.view.gui_input.emit(motion)
	check(is_equal_approx(panel.turn, angle + .52), "Mouse drag did not turn the equipment preview")
	panel._notification(Node.NOTIFICATION_APPLICATION_FOCUS_OUT)
	check(not panel.dragging, "Equipment retained mouse drag on focus loss")
	panel.view.gui_input.emit(touch)
	panel._notification(Node.NOTIFICATION_APPLICATION_FOCUS_OUT)
	check(panel.preview_touches.is_empty(), "Equipment retained touch input on focus loss")
	panel.turn = original


func _mirror(panel: Control, row: Dictionary) -> void:
	panel.current = row.duplicate()
	panel.current.merge({"class_name": row.title, "level": 1, "armor": 0, "power": 0})
	panel.closeup = false
	panel._point_at("cloak")
	panel.turn += .23
	var original: float = panel.turn
	panel.stylist.open()
	check(panel.stylist.visible and absf(panel.turn) < .3, row.id + " mirror facing away")
	panel.stylist._step(0, 1)
	check(not panel.closeup, row.id + " cropped build")
	panel.turn = .46
	panel.stylist._step(6, 1)
	check(panel._tracking == panel.actor.rig.find_child("Cowl", true, false), row.id + " lost head")
	check(panel.closeup and is_equal_approx(panel.turn, .46), row.id + " lost rotation")
	panel.stylist.cancel()
	check(not panel.closeup and is_equal_approx(panel.turn, original), row.id + " lost cloak view")
	check(panel._tracking == null, row.id + " retained portrait")


func _advance(panel: Control) -> void:
	var wearer: Node3D = panel.actor
	wearer._process(1. / 60.)
	for link in wearer.bones._links:
		link.on_skeleton_update()
	wearer.bones._apply()
	panel._process(1. / 60.)


func _check_rotation(panel: Control, target: MeshInstance3D, viewport: Rect2) -> void:
	var initial: float = panel.turn
	var vertices := target.mesh.get_faces()
	var samples := 24 if "--turns" in OS.get_cmdline_user_args() else 1
	for angle in samples:
		if angle > 0:
			panel.turn = initial + TAU * angle / samples
			for tick in 12:
				_advance(panel)
		for vertex in vertices:
			if not viewport.has_point(panel.camera.unproject_position(target.to_global(vertex))):
				check(false, "%s clipped %s at step %d" % [panel.who, panel.slot, angle])
				break
	panel.turn = initial


func _pose(panel: Control, slot: String, suffix := "") -> void:
	panel._point_at(slot)
	var wearer: Node3D = panel.actor
	var hide := slot in ["ring_1", "ring_2", "hands", "wrists", "shoulders"]
	var before := Quaternion.IDENTITY
	var node: String = "WristL" if slot == "ring_1" else "WristR"
	var bones: Skeleton3D = wearer.bones
	var point := bones.find_bone(node)
	for tick in 75:
		_advance(panel)
		if tick == 23:
			before = bones.get_bone_pose_rotation(point)
	check(wearer.attire.relics.hand.visible != hide, panel.who + " " + slot + " wrong held item")
	var palm := wearer.rig.find_child("WristR", true, false) as MeshInstance3D
	var relax := palm.find_blend_shape_by_name("Relax")
	var release := palm.find_blend_shape_by_name("Release")
	check(relax >= 0 and release >= 0, panel.who + " missing stowed grip")
	if relax >= 0 and release >= 0:
		var spread := palm.get_blend_shape_value(release)
		check((spread > .5 and spread < .9) if hide else is_zero_approx(spread), panel.who + " " + slot + " wrong finger extension")
		check(is_equal_approx(palm.get_blend_shape_value(relax) + spread, float(hide)), panel.who + " " + slot + " wrong grip")
	if slot in ["hands", "wrists", "shoulders"]:
		var target: MeshInstance3D = panel._tracking
		check(target and target.name.begins_with("Fitted") and target.is_visible_in_tree(), panel.who + " missing " + slot)
		if target:
			var viewport := Rect2(Vector2.ZERO, Vector2(panel.figures.size))
			var center: Vector2 = panel.camera.unproject_position(panel._study_center())
			check(center.distance_to(viewport.get_center()) < viewport.size.y * .08, panel.who + " off-center " + slot)
			var limit := 1.28 if slot == "shoulders" else .55
			check(panel.camera.size <= limit * wearer.rig.scale.y, panel.who + " distant " + slot)
			_check_rotation(panel, target, viewport)
	if slot.begins_with("ring"):
		check(panel._tracking.name.begins_with("Fitted"), panel.who + " lost fitted " + slot)
		check(before.angle_to(bones.get_bone_pose_rotation(point)) > .06, panel.who + " stiff wrist")
	if out:
		for i in 3:
			await process_frame
		await RenderingServer.frame_post_draw
		var path := out.path_join(panel.who + "-" + slot + suffix + ".png")
		check(panel.figures.get_texture().get_image().save_png(path) == OK, path)


func _pickup(hero: Node3D, id: String) -> void:
	var wrist: Node3D = hero.rig.find_child("WristR", true, false)
	var job = hero.bones.job
	for hz: int in [30, 60, 120]:
		var target: Vector3 = hero.goal + Vector3(.42, 0., .55)
		hero.pick_up(target)
		check(job.focus == target, id + " lost pickup point")
		var low := INF
		var raised := -INF
		for tick in range(hz * 12 / 10):
			hero._process(1. / hz)
			for link in hero.bones._links:
				link.on_skeleton_update()
			hero.bones._apply()
			if job._elapsed >= .37 and job._elapsed <= .54:
				check(job._pouch.visible, id + " missing pouch")
				var tie: Vector3 = job._pouch.to_global(Vector3.UP * .34)
				check(tie.distance_to(wrist.to_global(CONTACT.RIGHT)) < .012, id + " pouch lost grip")
			var height: float = hero.rig.to_local(wrist.to_global(CONTACT.RIGHT)).y
			var t := float(tick) / hz
			if t > .28 and t < .43:
				low = minf(low, height)
			elif t > .57 and t < .7:
				raised = maxf(raised, height)
		check(low < .53 and raised - low > .24, "%s %d Hz reach %.2f lift %.2f" % [id, hz, low, raised])
		check(job.weight == 0. and not job._pouch.visible, id + " pickup did not release")
	hero.pick_up(hero.goal + Vector3.FORWARD)
	hero._process(.1)
	var origin: Vector3 = hero.goal
	hero.goal += Vector3.RIGHT
	for i in 16:
		hero._process(1. / 60.)
	check(job.weight == 0., id + " movement failed to cancel pickup")
	hero.goal = origin
	hero.position = origin
	hero.pick_up(origin + Vector3.BACK)
	hero._process(.16)
	check(hero.jump({"style": id, "height": .7, "duration": .76}, false), id + " pickup blocked a jump")
	for i in 64:
		hero._process(1. / 60.)
	check(job.weight == 0. and job._tail == 0., id + " pickup resumed after jumping")


func _survey(hero: Node3D, id: String) -> void:
	hero.rotation = Vector3.ZERO
	var bed := Vector3(1.16, 0., -.48)
	hero.study_object({"x": 0., "z": 0., "prop": "flower", "work_spot": bed})
	check(hero.bones.job.focus.is_equal_approx(bed), id + " applied the planting offset twice")
	var right: Node3D = hero.rig.find_child("WristR", true, false)
	var left: Node3D = hero.rig.find_child("WristL", true, false)
	for prop in ["ore", "altar", "npc", "flower", "treasure"]:
		hero.bones.job.preserve_framing = true
		hero.study_object({"x": 0., "z": 1.6, "prop": prop})
		check(not hero.bones.job.preserve_framing, id + " retained previous inspection framing")
		var z := 1.6 if prop == "npc" else .94
		check(is_equal_approx(hero.bones.job.focus.z, z), id + " study position " + prop)
		var low := INF
		var high := -INF
		for tick in 108:
			hero._process(1. / 60.)
			for link in hero.bones._links:
				link.on_skeleton_update()
			hero.bones._apply()
			if tick >= 27 and tick < 68:
				var a: Vector3 = hero.rig.to_local(right.to_global(CONTACT.RIGHT))
				var b: Vector3 = hero.rig.to_local(left.to_global(CONTACT.LEFT))
				var value := a.y
				if prop == "flower":
					value = b.x
				elif prop == "ore":
					value = a.z
				low = minf(low, value)
				high = maxf(high, value)
		check(high - low > .045, id + " static " + prop + " " + str(high - low))
		check(hero.bones.job.weight == 0., id + " did not finish " + prop)
