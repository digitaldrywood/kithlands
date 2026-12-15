extends SceneTree

var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _check(condition: bool, label: String) -> void:
	if not condition:
		failed = true
		push_error(label)


func _run() -> void:
	create_timer(60.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	if game.state.party.size() != 3 or not game.state.mount.owned or game.state.mount.riding:
		push_error("Expected a fresh three-member mount fixture")
		quit(1)
		return
	game.stable.toggle()
	while not game.state.mount.riding:
		await process_frame
	await create_timer(1.).timeout
	var slot := int(game.state.leader)
	var hero = game.actors[game.state.party[slot].id]
	var next := (slot + 1) % 3
	var ally = game.actors[game.state.party[next].id]
	var direction: Vector3 = ally.position - hero.position
	var align := Vector3(-4.4, 0., 11.65).signed_angle_to(direction.slide(Vector3.UP), Vector3.UP)
	game.lens = .315
	game.tilt = -.4
	game.orbit = align
	await create_timer(.45).timeout
	_check(hero.rig.visible and not ally.rig.visible and not ally.shadow.visible, "Blocked rider")
	game.orbit += PI / 2.
	await create_timer(.3).timeout
	_check(ally.rig.visible and ally.shadow.visible, "Missing companion after orbit")
	game.orbit = align
	await create_timer(.3).timeout
	_check(not ally.rig.visible, "Failed to clear the return view")
	game.stable.toggle()
	while game.state.mount.riding:
		await process_frame
	await create_timer(.45).timeout
	_check(hero.rig.visible and hero.shadow.visible and not ally.rig.visible, "Blocked pedestrian")
	game._select_member(next)
	while int(game.state.leader) != next:
		await process_frame
	await create_timer(.3).timeout
	_check(ally.rig.visible and ally.shadow.visible, "New leader remained hidden")
	_check(game.lens == .315 and game.orbit == align, "Changed manual camera controls")
	print("Travel sightline checks complete")
	quit(int(failed))
