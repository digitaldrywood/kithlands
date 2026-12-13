extends SceneTree
## Run a disposable -drill server with the packaged Aftershock fixture.
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _shot(label: String) -> void:
	await RenderingServer.frame_post_draw
	var image := root.get_texture().get_image()
	if image.save_png(out.path_join(label + ".png")) != OK:
		push_error("Capture failed")
		quit(1)


func _run() -> void:
	if not DirAccess.dir_exists_absolute(out) or not OS.get_environment("FIELD_PORT").is_valid_int():
		quit(1)
		return
	create_timer(80.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	for attempt in [1, 2]:
		while not current_scene or not current_scene.booted or not current_scene.shelf.drill:
			await process_frame
		var game = current_scene
		if game.state.get("drill_attempt") != attempt:
			push_error("Use an unopened drill")
			quit(1)
			return
		var party: Array = game.state.party
		for hero in party:
			if hero.hp != hero.max_hp:
				push_error("Missing health on entry")
				quit(1)
				return
		if attempt == 1:
			await create_timer(.28).timeout
			await _shot("primary")
		game.order("guard" if attempt == 1 else "interrupt")
		if attempt == 1:
			while game.state.party[0].hp == party[0].hp:
				await process_frame
			await _shot("shield")
			game.shelf.trigger.pressed.emit()
			await create_timer(.35).timeout
			await _shot("review")
			var key := InputEventKey.new()
			key.pressed = true
			key.keycode = KEY_F9
			game.shelf._input(key)
			await process_frame
			if not game.shelf.settings.is_visible_in_tree() or game.shelf.drill.visible:
				push_error("Settings did not replace the drill")
				quit(1)
				return
			await _shot("settings")
			key.keycode = KEY_ESCAPE
			game.shelf._input(key)
			if not game.shelf.drill.is_visible_in_tree() or not game.link.menu_open:
				push_error("Settings did not return to practice")
				quit(1)
				return
			game.shelf.drill.retry.pressed.emit()
			await scene_changed
		else:
			while not game.state.get("events", []).any(func(hit): return hit.kind == "interrupt"):
				await process_frame
			await create_timer(.24).timeout
			await _shot("interrupt")
			game.shelf.trigger.pressed.emit()
			await create_timer(.35).timeout
			await _shot("second")
			print("DRILL: second attempt, opening cast interrupted")
			quit(0)
