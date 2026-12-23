extends Node
## FIELD_DEATH=1 scripts/expedition.command mac or web uses an isolated QA stage.
## Uses normal server engagement orders, then pauses on the lethal snapshot
## so both native and browser cameras can sample the same fractions.
var game
var target := ""
var captured := false
var elapsed := 0.
var next_order := 0.
var quarry := OS.get_environment("FIELD_DEATH_TARGET")
var party_study := OS.get_environment("FIELD_DEATH_PARTY") == "1"


func _ready() -> void:
	process_mode = Node.PROCESS_MODE_ALWAYS
	game = get_parent()
	call_deferred("_tour")


func _tour() -> void:
	print("PROFILE revision ", ProjectSettings.get_setting("kithlands/benchmark_revision", "unknown"))
	print("PROFILE renderer ", RenderingServer.get_current_rendering_driver_name(), " ", RenderingServer.get_current_rendering_method())
	if OS.has_feature("web"):
		var query := str(JavaScriptBridge.get_interface("window").location.search)
		quarry = ""
		for flag in query.trim_prefix("?").split("&"):
			if flag.begins_with("death_target="):
				quarry = flag.trim_prefix("death_target=")
		party_study = "death_party=1" in query.trim_prefix("?").split("&")
		if query in ["?flame_fall=1", "?fitted_fall=1"]:
			await _hero_replay(query == "?fitted_fall=1")
			return
	while not game.booted:
		await get_tree().process_frame
	if quarry.is_empty():
		await get_tree().create_timer(1.5).timeout
	else:
		party_study = true
	game.link.snapshot.connect(_observe)
	if party_study:
		if game.state.party.size() != 3 or game.state.level != 6:
			_fail("Expected a fresh level-six TestPartyFixture trio")
			return
		game.order("loot-auto:on")
	var encounters := ["wood_wolf", "archer"] if party_study else ["mill_bat", "reedling"]
	if not quarry.is_empty():
		encounters = [quarry]
	for id in encounters:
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


func _hero_replay(fitted: bool) -> void:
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
	var slope := Vector2(-.16, .19) if fitted else Vector2.ZERO
	var bank := Basis.IDENTITY
	bank.x.y = slope.x
	bank.z.y = slope.y
	floor_mesh.basis = bank
	var takes := [["brin", "flame"], ["rook", "flame"]]
	if fitted:
		takes.append_array([["kest", "chain"], ["brin", "cleave"]])
	for take in takes:
		var id: String = take[0]
		var path: String = take[1]
		var packs = game.landscapes.heroes
		var result := {}
		deadline = Time.get_ticks_msec() + 60000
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
					if option.id == path:
						kit = option.duplicate()
		if kit.is_empty() or kit.starter_armor.is_empty() or kit.starter_prop.is_empty():
			_fail("Missing outfit " + id + "-" + path)
			return
		kit.hero_id = id
		var gear := _fitted_rows(kit) if fitted else []
		if not await _hero_take(stage, camera, kit, gear, slope):
			_fail("Invalid replay " + id + "-" + path)
			return
	print("PROFILE finished")


func _fitted_rows(kit: Dictionary) -> Array:
	var gear := []
	for slot in preload("res://equipment.gd").SLOT_ART:
		if slot in ["ring_1", "ring_2", "charm"]:
			continue
		gear.append({
			"equipped": true, "slot": slot, "role": kit.role, "level": 10, "rarity": "epic",
			"armor_type": kit.starter_armor if slot != "neck" else ""
		})
	return gear


func _hero_take(stage: SubViewport, camera: Camera3D, kit: Dictionary, gear: Array, slope: Vector2) -> bool:
	var id: String = kit.hero_id
	var sample := {"hero_id": id, "id": "0", "x": 0., "z": 0., "hp": 9}
	var hero := preload("res://field_actor.gd").new()
	stage.add_child(hero)
	hero.spawn(sample, false)
	hero.set_process(false)
	hero.rotation = Vector3.ZERO
	hero.bones._time = 0.
	hero.bones.footing = func(at: Vector3) -> float: return slope.dot(Vector2(at.x, at.z))
	hero.attire.refresh(gear, kit.role, kit.title, kit)
	var bank := Basis.IDENTITY
	bank.x.y = slope.x
	bank.z.y = slope.y
	hero.shadow.basis = bank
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
		if frame not in [29, 37, 40, 46, 51, 56, 60, 65, 84, 99, 106, 117, 120, 124, 138] and not (frame == 66 and not gear.is_empty()):
			continue
		for link in links:
			link.on_skeleton_update()
		hero.bones._apply()
		if not hero.visible or not hero.position.is_zero_approx() or not hero.rig.transform.is_finite():
			return false
		stage.render_target_update_mode = SubViewport.UPDATE_ONCE
		await RenderingServer.frame_post_draw
		await RenderingServer.frame_post_draw
		var label := "%s-%s-%03d" % [id, kit.id, frame]
		var pose := {
			"label": label, "career": hero.bones.career, "fall": hero.bones.fallen,
			"armed": hero.attire.relics.hand.visible, "settled": hero._drape._cape.get_shader_parameter("settled"),
			"armor": hero.attire._armor, "slots": hero.attire._worn.details.size()
		}
		if not gear.is_empty() and frame in [66, 84]:
			if not _contact(hero, slope, pose):
				return false
		browser.fallReplay = JSON.stringify(pose)
		var deadline := Time.get_ticks_msec() + 15000
		while browser.fallCaptured != label:
			if Time.get_ticks_msec() > deadline:
				return false
			await get_tree().process_frame
	hero.free()
	return true


func _contact(hero: Node3D, slope: Vector2, pose: Dictionary) -> bool:
	var normal := Vector3(-slope.x, 1., -slope.y).normalized()
	var plane := Vector4(normal.x, normal.y, normal.z, 0.)
	var cloak := hero.rig.find_child("FittedCloak", true, false) as MeshInstance3D
	if not cloak or not cloak.is_visible_in_tree() or not cloak.mesh or cloak.material_override != hero._drape._cape:
		return false
	var support: Vector4 = cloak.material_override.get_shader_parameter("bank_plane")
	if not support.is_equal_approx(plane):
		return false
	pose.bank = [slope.x, slope.y]
	if pose.armor == "Cloth":
		var apron := hero.attire._body.get_node("FittedLegs") as MeshInstance3D
		if not apron.visible or not apron.mesh or apron.material_override not in hero.attire._hem._surfaces:
			return false
		for surface in hero.attire._hem._surfaces:
			var hem: Vector4 = surface.get_shader_parameter("hem_plane")
			if not hem.is_equal_approx(plane) or surface.get_shader_parameter("hem_settled") != 1.:
				return false
	for side in ["L", "R"]:
		var cuff: MeshInstance3D = hero.attire._anchors[side]
		if not cuff.is_visible_in_tree() or not cuff.mesh:
			return false
		var low := INF
		for i in cuff.mesh.get_surface_count():
			var vertices: PackedVector3Array = cuff.mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX]
			for point in cuff.global_transform * vertices:
				low = minf(low, normal.dot(point))
		pose["cuff" + side] = low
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
	var framing := maxf(1., actor.anchor_height / 1.8) if not quarry.is_empty() else 1.
	var center := actor.position + Vector3.UP * .51 * framing
	game.camera.position = center + Vector3(1.45, 1.81, 3.21) * framing
	game.camera.look_at(center)
	var prior := 0
	for step in [0, 22, 39, 51, 62, 72, 84, 100]:
		if step > 0:
			var span: float = .86 * .01 * (step - prior)
			var ticks := ceili(span * 60.)
			for tick in ticks:
				actor._process(span / ticks)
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
	if party_study and not await _right_click(actor, loot_id):
		_fail("Failed corpse pickup " + id)
		return
	game.camera.transform = view
	game.hud.visible = old_hud
	get_tree().paused = false
	if not loot_id.is_empty():
		await _collect(actor, loot_id)
	captured = true


func _right_click(actor: Node3D, id: String) -> bool:
	if not game.state.get("auto_loot", false):
		return false
	var wolf: bool = actor.kind == "wolf"
	var marker = game.drops._drops[id]
	var center: Vector3 = marker.center()
	var head: Node3D
	var aim := center
	if quarry.is_empty():
		head = actor._creature._parts["Snout" if wolf else "Cowl"]
		aim = head.to_global(Vector3(0., .03, .60) if wolf else Vector3(0., .24, 0.))
	else:
		var farthest := 0.
		for node in actor.rig.find_children("*", "MeshInstance3D", true, false):
			var mesh := node as MeshInstance3D
			if not mesh.is_visible_in_tree() or not mesh.mesh:
				continue
			var faces := mesh.mesh.get_faces()
			for i in range(0, faces.size(), 3):
				var point := mesh.to_global((faces[i] + faces[i + 1] + faces[i + 2]) / 3.)
				var distance := Vector2(point.x - center.x, point.z - center.z).length()
				if distance > farthest:
					farthest = distance
					head = mesh
					aim = point
		if not head:
			return false
	var part := str(head.name)
	var side := Vector3.UP.cross(aim - center).normalized()
	var camera: Camera3D = game.camera
	camera.global_position = center + (side * 2.2 + Vector3.UP * 3.9) * maxf(1., aim.distance_to(center) / 1.45)
	camera.look_at(center)
	await RenderingServer.frame_post_draw
	var pixel := camera.unproject_position(aim)
	if not quarry.is_empty():
		var extremity := head as MeshInstance3D
		var middle := camera.unproject_position(extremity.to_global(extremity.get_aabb().get_center()))
		var inside := false
		for step in range(2, 33, 2):
			var candidate := pixel.move_toward(middle, step).round()
			inside = true
			for offset in [Vector2.ZERO, Vector2.UP, Vector2.DOWN, Vector2.LEFT, Vector2.RIGHT]:
				var probe: Vector2 = candidate + offset * 2.
				var depth := preload("res://field_pick.gd").mesh_depth(extremity, camera, camera.project_ray_origin(probe), camera.project_ray_normal(probe))
				if not is_finite(depth):
					inside = false
					break
			if inside:
				pixel = candidate
				break
		if not inside:
			push_error("No stable click on " + part)
			return false
	pixel = pixel.round()
	if game._pick_field(pixel, "").get("pile", "") != id:
		push_error("Missed " + part + " on " + actor.kind)
		return false
	if not camera.is_position_in_frustum(aim) or not head.is_visible_in_tree():
		return false
	var low := camera.unproject_position(center - Vector3.UP * marker.lift)
	var high := camera.unproject_position(center + Vector3.UP * .85 * marker.scale.x)
	var edge := camera.unproject_position(center + camera.global_basis.x * .64 * marker.scale.x)
	var gap := pixel.distance_to(Geometry2D.get_closest_point_to_segment(pixel, low, high))
	var margin := gap - maxf(22., edge.distance_to(camera.unproject_position(center)))
	var fraction := pixel / get_viewport().get_visible_rect().size
	game.set_process(false)
	get_tree().paused = false
	print("PROFILE pickup ", JSON.stringify({
		"id": id, "kind": actor.kind, "part": part, "x": fraction.x, "y": fraction.y, "margin": margin
	}))
	if not OS.has_feature("web"):
		var image := get_viewport().get_texture().get_image()
		var saved := image.save_png(OS.get_environment("PROFILE_OUT") + "-" + actor.kind + "pickup.png")
		if saved != OK or (wolf and margin <= 0.):
			game.set_process(true)
			return false
		for pressed in [true, false]:
			var click := InputEventMouseButton.new()
			click.position = pixel
			click.global_position = pixel
			click.button_index = MOUSE_BUTTON_RIGHT
			click.button_mask = MOUSE_BUTTON_MASK_RIGHT if pressed else 0
			click.pressed = pressed
			get_viewport().push_input(click, true)
		await get_tree().process_frame
		game.set_process(true)
		return true
	var browser = JavaScriptBridge.get_interface("window")
	var deadline := Time.get_ticks_msec() + 10000
	while browser.pickupClicked != id and Time.get_ticks_msec() < deadline:
		await get_tree().process_frame
	await get_tree().process_frame
	game.set_process(true)
	return browser.pickupClicked == id


func _collect(actor: Node3D, id: String) -> void:
	var next_approach := 0
	var sent := party_study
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
