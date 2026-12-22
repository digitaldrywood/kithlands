extends Node
## FIELD_DEATH=1 scripts/expedition.command mac or web uses an isolated QA stage.
## Uses normal server engagement orders, then pauses on the lethal snapshot
## so both native and browser cameras can sample the same fractions.
var game
var target := ""
var captured := false
var elapsed := 0.
var next_order := 0.


func _ready() -> void:
	process_mode = Node.PROCESS_MODE_ALWAYS
	game = get_parent()
	call_deferred("_tour")


func _tour() -> void:
	if OS.has_feature("web") and str(JavaScriptBridge.get_interface("window").location.search) == "?flame_fall=1":
		await _flame_replay()
		return
	while not game.booted:
		await get_tree().process_frame
	await get_tree().create_timer(1.5).timeout
	game.link.snapshot.connect(_observe)
	for id in ["mill_bat", "reedling"]:
		target = id
		captured = false
		elapsed = 0.
		next_order = 0.
		while not captured:
			if elapsed > 90.:
				_fail("Encounter failed " + id)
				return
			if not get_tree().paused:
				elapsed += get_process_delta_time()
				if not target.is_empty() and elapsed >= next_order:
					_approach(id)
					next_order = elapsed + 2.
			await get_tree().process_frame
		await get_tree().create_timer(.35).timeout
	print("PROFILE finished")
	if not OS.has_feature("web"):
		await game.shutdown()


func _flame_replay() -> void:
	var deadline := Time.get_ticks_msec() + 90000
	while not game.founding or game.founding.roster.is_empty():
		if Time.get_ticks_msec() > deadline:
			_fail("Missing creator roster")
			return
		await get_tree().process_frame
	var layer := CanvasLayer.new()
	layer.layer = 120
	add_child(layer)
	var stage := SubViewport.new()
	stage.size = Vector2i(992, 800)
	stage.own_world_3d = true
	stage.msaa_3d = Viewport.MSAA_4X
	stage.render_target_update_mode = SubViewport.UPDATE_DISABLED
	layer.add_child(stage)
	var view := TextureRect.new()
	layer.add_child(view)
	view.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	view.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	view.texture = stage.get_texture()
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("273240"))
	var floor_mesh := MeshInstance3D.new()
	var plane := PlaneMesh.new()
	plane.size = Vector2(6., 6.)
	floor_mesh.mesh = plane
	var material := StandardMaterial3D.new()
	material.albedo_color = Color("677062")
	floor_mesh.material_override = material
	stage.add_child(floor_mesh)
	for id in ["brin", "rook"]:
		var packs = game.landscapes.heroes
		var result := {}
		if not packs.ensure(id, func(key, ok): result[key] = ok):
			while not result.has(id) and Time.get_ticks_msec() < deadline:
				await get_tree().process_frame
			if not result.get(id, false):
				_fail("Missing hero pack " + id)
				return
		var kit := {}
		for row in game.founding.roster:
			if row.id == id:
				for option in row.classes:
					if option.id == "flame":
						kit = option.duplicate()
		if kit.is_empty() or kit.starter_armor != "Cloth" or kit.starter_prop.is_empty():
			_fail("Missing flame outfit " + id)
			return
		kit.hero_id = id
		if not await _flame_take(stage, camera, id, kit):
			_fail("Invalid replay " + id)
			return
	print("PROFILE finished")


func _flame_take(stage: SubViewport, camera: Camera3D, id: String, kit: Dictionary) -> bool:
	var sample := {"hero_id": id, "id": "0", "x": 0., "z": 0., "hp": 9}
	var hero := preload("res://field_actor.gd").new()
	stage.add_child(hero)
	hero.spawn(sample, false)
	hero.set_process(false)
	hero.rotation = Vector3.ZERO
	hero.bones._time = 0.
	hero.bones.footing = func(_at: Vector3) -> float: return 0.
	hero.attire.refresh([], kit.role, kit.title, kit)
	camera.size = 2.7 * hero.rig.scale.y
	var center := Vector3(.53, .92, 0.) * hero.rig.scale.y
	camera.position = center + Vector3(1., 1., 5.)
	camera.look_at(center)
	var links: Array = hero.bones.find_children("*", "BoneAttachment3D", true, false)
	var browser = JavaScriptBridge.get_interface("window")
	for frame in 139:
		if frame in [0, 30, 92]:
			sample.hp = 0 if frame == 30 else 9
			hero.update(sample, false, 0., null)
			hero.badge.hide()
		hero._process(1. / 60.)
		if frame not in [29, 37, 40, 46, 51, 56, 60, 65, 84, 99, 106, 117, 120, 124, 138]:
			continue
		for link in links:
			link.on_skeleton_update()
		hero.bones._apply()
		if not hero.visible or not hero.position.is_zero_approx() or not hero.rig.transform.is_finite():
			return false
		stage.render_target_update_mode = SubViewport.UPDATE_ONCE
		await RenderingServer.frame_post_draw
		await RenderingServer.frame_post_draw
		var label := "%s-flame-%03d" % [id, frame]
		browser.fallReplay = JSON.stringify({
			"label": label, "career": hero.bones.career, "fall": hero.bones.fallen,
			"armed": hero.attire.relics.hand.visible, "settled": hero._drape._cape.get_shader_parameter("settled")
		})
		var deadline := Time.get_ticks_msec() + 15000
		while browser.fallCaptured != label:
			if Time.get_ticks_msec() > deadline:
				return false
			await get_tree().process_frame
	hero.free()
	return true


# The reedling patrol sometimes starts outside the 26 m engagement limit.
func _approach(id: String) -> void:
	var leader: Vector3 = game.point(game.state.party[int(game.state.leader)])
	for enemy in game.state.enemies:
		if enemy.id == id and leader.distance_to(game.point(enemy)) > 23.:
			game.navigate(Vector2(enemy.x, enemy.z))
			return
	game.order("engage:" + id)


func _observe(data: Dictionary) -> void:
	if target.is_empty() or not game.actors.has(target):
		return
	var actor: Node3D = game.actors[target]
	if not actor.down:
		return
	var id := target
	target = ""
	get_tree().paused = true
	if not actor.visible or not actor._falling:
		_fail("Missed fall")
		return
	var view: Transform3D = game.camera.transform
	var old_hud: bool = game.hud.visible
	await _shot(actor.kind + "field", actor)
	game.hud.hide()
	var center := actor.position + Vector3(0., .51, 0.)
	game.camera.position = center + Vector3(1.45, 1.81, 3.21)
	game.camera.look_at(center)
	var prior := 0
	for step in [0, 22, 39, 51, 62, 72, 84, 100]:
		if step > 0:
			actor._process(.86 * .01 * (step - prior))
		game._refresh_loot(data)
		prior = step
		if step < 100 and not actor.visible:
			_fail("Released before 860 ms")
			return
		await _shot(actor.kind + str(step), actor)
	# At the end of the normal animation a linked corpse must still be
	# resting at the settled pose.
	var loot_id := ""
	for enemy in data.enemies:
		if enemy.id == id:
			loot_id = enemy.get("loot_id", "")
			break
	if loot_id.is_empty():
		_fail("Missing drop for pickup: " + id)
		return
	else:
		var marker: MeshInstance3D = game.drops._drops.get(loot_id)
		if actor.loot_id != loot_id or not actor.is_visible_in_tree() or not is_equal_approx(
			actor._creature._fall, .70
		):
			_fail("Missing held loot pose: " + id)
			return
		if not marker or not marker.is_visible_in_tree() or not game.camera.is_position_in_frustum(
			marker.global_position + Vector3.UP * .22
		):
			_fail("Missing visible loot marker: " + id)
			return
		print("PROFILE held ", id, " ", loot_id)
	game.camera.transform = view
	game.hud.visible = old_hud
	get_tree().paused = false
	if not loot_id.is_empty():
		await _collect(actor, loot_id)
	captured = true


func _collect(actor: Node3D, id: String) -> void:
	var next_approach := 0
	var sent := false
	var deadline := Time.get_ticks_msec() + 20000
	while Time.get_ticks_msec() < deadline:
		await get_tree().process_frame
		var remaining := false
		for drop in game.state.get("loot", []):
			if drop.id == id:
				remaining = true
				if drop.near and not sent:
					game.order("loot:" + id + ":all")
					sent = true
				elif not sent and Time.get_ticks_msec() >= next_approach:
					game.order("approach-loot:" + id)
					next_approach = Time.get_ticks_msec() + 2000
				break
		if sent and not remaining and not game.drops._drops.has(id):
			if not actor.visible and actor.loot_id.is_empty():
				print("PROFILE collected ", actor.actor_id, " ", id)
				return
	_fail("Failed to collect and clear " + id)


func _fail(message: String) -> void:
	push_error(message)
	print("PROFILE incomplete")
	get_tree().quit(1)


func _shot(label: String, actor: Node3D) -> void:
	await RenderingServer.frame_post_draw
	print(
		"PROFILE ",
		label,
		" ",
		JSON.stringify({"fall": actor._creature._fall, "visible": actor.visible})
	)
	if OS.has_feature("web"):
		await get_tree().create_timer(.82).timeout
	else:
		var image := get_viewport().get_texture().get_image()
		image.save_png(OS.get_environment("PROFILE_OUT") + "-" + label + ".png")
