extends SceneTree
## Use the packaged Black Flood drill and a fresh STUDIO_OUT directory.
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _shot(label: String) -> void:
	await RenderingServer.frame_post_draw
	if root.get_texture().get_image().save_png(out.path_join(label + ".png")) != OK:
		push_error("Could not write " + label)
		quit(1)


func _run() -> void:
	if not DirAccess.dir_exists_absolute(out) or not OS.get_environment("FIELD_PORT").is_valid_int():
		quit(1)
		return
	create_timer(60.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted or not current_scene.shelf.drill:
		await process_frame
	var game = current_scene
	var target: String = game.state.target
	var tank: Vector3 = game.actors[game.state.party[0].id].position
	var behind: Vector3 = tank - game.actors[target].position
	behind.y = 0.
	if behind.dot(game.camera.position - tank) <= 0.:
		push_error("Camera opens behind the Pilot")
		quit(1)
		return
	var start: float = game.orbit
	while not game.state.skills[4].get("counter", false) or game.state.skills[2].remaining > 0.:
		await process_frame
	game.order("spark")
	while not game.state.get("caster", "") == game.state.party[1].hero_id:
		await process_frame
	await _shot("wildfire")
	var left: float = game.hud.foe.remaining - game.hud.age
	var expected := preload("res://field_action_bar.gd").countdown(left)
	game.order("interrupt")
	var timing = game.shelf.drill.timing
	if left <= 0. or not timing.text.contains(expected + " s left") or not timing.text.contains(game.hud.skills[4].name):
		push_error("Missing counter input timing")
		quit(1)
		return
	assert(timing.text.contains("Pending"))
	while not game.state.get("events", []).any(func(e): return e.kind == "interrupt" and e.target == target):
		await process_frame
	if game.state.get("caster", "") != game.state.party[1].hero_id or game.state.remaining <= 0.:
		push_error("Counter broke the channel")
		quit(1)
		return
	await _shot("daze")
	while not game.state.get("events", []).any(func(e): return e.kind == "spark" and e.target == target):
		await process_frame
	await create_timer(.19).timeout
	await _shot("release")
	if not is_equal_approx(start, game.orbit):
		quit(1)
		return
	game._turn_view(-game.orbit, -game.tilt)
	await create_timer(.32).timeout
	if not is_zero_approx(game.orbit) or not is_zero_approx(game.tilt):
		quit(1)
		return
	await _shot("reset")
	game.shelf._open()
	await create_timer(.35).timeout
	if not timing.text.contains("Hit confirmed") or not timing.text.contains(expected + " s left") or not timing.is_visible_in_tree():
		quit(1)
		return
	await _shot("timing")
	var exposure: int = game.shelf.drill._last_ms
	if DisplayServer.get_name() != "headless":
		assert(exposure > 0)
	var prior: String = game.shelf.drill.last_input
	game.shelf.drill.retry.pressed.emit()
	await scene_changed
	while not current_scene or not current_scene.booted or not current_scene.shelf.drill:
		await process_frame
	game = current_scene
	var drill = game.shelf.drill
	if game.state.drill_attempt != 2 or drill.last_input or not drill.previous.text.ends_with(prior):
		push_error("Retry did not separate the two attempts")
		quit(1)
		return
	while not game.state.skills[4].get("counter", false):
		await process_frame
	if DisplayServer.get_name() != "headless":
		await RenderingServer.frame_post_draw
		await create_timer(.28).timeout
	game.order("interrupt")
	while not game.state.get("events", []).any(func(e): return e.kind == "interrupt" and e.target == target):
		await process_frame
	game.shelf._open()
	await create_timer(.35).timeout
	if not drill.last_input.contains("Hit confirmed") or not drill.previous.text.ends_with(prior):
		push_error("Second counter overwrote the previous attempt")
		quit(1)
		return
	if DisplayServer.get_name() != "headless":
		assert(drill._prior_ms == exposure and drill._last_ms > 0)
		assert(drill.exposure.text.contains("Previous"))
	await _shot("comparison")
	await process_frame
	unload_current_scene()
	await create_timer(.35).timeout
	print("Black Flood passed, opening angle ", rad_to_deg(start), " degrees")
	quit()
