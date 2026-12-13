extends SceneTree
## Private TestHybridDrill save. Verify the projected endpoints after a handoff.
var failed := false
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	if out.is_empty():
		quit(1)
		return
	create_timer(40.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	game.hud.use_slot(0)
	var early := OS.get_environment("EARLY_HANDOFF") == "1"
	var healer = game.actors[game.state.party[2].id]
	var threshold := 2.85 if early else 5.
	while healer.position.distance_to(game.actors[game.state.target].position) < threshold:
		await process_frame
	game._select_member(2)
	while int(game.state.leader) != 2:
		await process_frame
	for i in range(4):
		var angle := wrapf(PI * .5 * i, -PI, PI)
		var lens := 1. if i < 2 else .315
		game.orbit = angle
		game.lens = lens
		await create_timer(1.).timeout
		await RenderingServer.frame_post_draw
		var hero = game.actors[game.state.party[2].id]
		var foe = game.actors[game.state.target]
		var distance: float = hero.position.distance_to(foe.position)
		print("Distance ", distance, " lens ", game.lens, " orbit ", game.orbit)
		if distance < threshold or game.lens != lens or game.orbit != angle:
			failed = true
			push_error("Expected a ranged exchange with unchanged camera settings")
		for body in [hero, foe]:
			var point: Vector3 = body.position + Vector3.UP
			var uv: Vector2 = game.camera.unproject_position(point) / root.get_visible_rect().size
			print(i, " ", body.name, " ", uv)
			if game.camera.is_position_behind(point) or not Rect2(.08, .13, .84, .72).has_point(uv):
				push_error("Combatant outside safe frame")
				failed = true
		if root.get_texture().get_image().save_png(out.path_join("angle%d.png" % i)) != OK:
			failed = true
	quit(int(failed))
