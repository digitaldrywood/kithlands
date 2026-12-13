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
	# resting at the settled pose. Auto-looted or unlinked kills release.
	var loot_id := ""
	for enemy in data.enemies:
		if enemy.id == id and not data.get("auto_loot", false):
			loot_id = enemy.get("loot_id", "")
			break
	if loot_id.is_empty():
		if not data.get("auto_loot", false):
			_fail("Missing drop for manual loot: " + id)
			return
		if actor.visible:
			_fail("Failed to release at 860 ms")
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
