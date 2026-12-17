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
	panel.set_process(false)
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join("shared")
	var roster: Array = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_roster.json")))
	panel.stylist.catalog({
		"customization": JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_appearance.json"))),
		"headwear": JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_headwear.json")))
	})
	for row in roster:
		row.hero_id = row.id
		row.starter_armor = row.get("starter_armor", row.armor_type)
		panel.who = row.id
		panel.current = row
		panel._spawn()
		panel.actor.set_process(false)
		panel.actor.attire.refresh([], row.role, row.title, row)
		panel.closeup = true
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
		for slot in ["ring_1", "ring_2", "hands", "feet", "off_hand", "main_hand", "head"]:
			await _pose(panel, slot)
		panel.actor.bones.study = null
		_survey(panel.actor, row.id)
		_mirror(panel, row)
		print("Checked ", row.id, " inspections and object poses")
	panel.free()
	quit(int(failed))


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


func _pose(panel: Control, slot: String) -> void:
	panel._point_at(slot)
	var wearer: Node3D = panel.actor
	var hide := slot in ["ring_1", "ring_2", "hands"]
	var before := Quaternion.IDENTITY
	var node: String = "WristL" if slot == "ring_1" else "WristR"
	var bones: Skeleton3D = wearer.bones
	var point := bones.find_bone(node)
	for tick in 75:
		wearer._process(1. / 60.)
		for link in wearer.bones._links:
			link.on_skeleton_update()
		wearer.bones._apply()
		panel._process(1. / 60.)
		if tick == 23:
			before = bones.get_bone_pose_rotation(point)
	check(wearer.attire.relics.hand.visible != hide, panel.who + " " + slot + " wrong held item")
	if slot.begins_with("ring"):
		check(panel._tracking.name.begins_with("Fitted"), panel.who + " lost fitted " + slot)
		check(before.angle_to(bones.get_bone_pose_rotation(point)) > .06, panel.who + " stiff wrist")
	if out:
		for i in 3:
			await process_frame
		await RenderingServer.frame_post_draw
		var path := out.path_join(panel.who + "-" + slot + ".png")
		check(panel.figures.get_texture().get_image().save_png(path) == OK, path)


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
