extends SceneTree
## Run with a private Aftershock drill server on FIELD_PORT and a fresh STUDIO_OUT.
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _capture(label: String) -> void:
	if DisplayServer.get_name() == "headless":
		return
	await RenderingServer.frame_post_draw
	var path := out.path_join(label + ".png")
	assert(root.get_texture().get_image().save_png(path) == OK)


func _run() -> void:
	if (
		not DirAccess.dir_exists_absolute(out)
		or not OS.get_environment("FIELD_PORT").is_valid_int()
	):
		quit(1)
		return
	create_timer(40.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	var link = game.link
	var hud = game.hud
	assert(game.state.drill_attempt == 1 and game.state.step_limit == 0.)
	assert(hud.BAR.countdown(.04) == "0.1")
	assert(hud.age == 0.)
	await link.snapshot
	# Defer the next poll. A new server snapshot must bound the local clock.
	link.delay = 10.
	var limit: float = game.state.step_limit
	var warning: float = hud.foe.remaining
	assert(limit > 0. and warning > limit)
	await create_timer(1.2).timeout
	assert(is_equal_approx(hud.age, limit))
	await _capture("stall")
	game.shelf._open()
	await create_timer(warning + .5).timeout
	assert(link.menu_open and hud.age == 0. and hud.foe.remaining == warning)
	await _capture("paused")
	game.shelf._close()
	await create_timer(.65).timeout
	assert(link.intent.has("resume_drill") and hud.age == 0.)
	await _capture("resume")
	link.delay = 0.
	await link.snapshot
	assert(is_equal_approx(hud.foe.remaining, warning))
	for hero in game.state.party:
		assert(not hero.get("impact_guarded", false))
	if "overlap" in OS.get_cmdline_user_args():
		for hero in game.state.party:
			assert(hero.status == "Guarded")
		assert(hud.skills.any(func(s): return s.id == "guard" and s.get("counter", false)))
	var cast: String = hud.foe.cast
	var elapsed := snappedf(float(hud.foe.duration) - warning, .1)
	game.order("guard")
	var reading: String = game.shelf.drill.last_input
	assert(reading.begins_with(cast + "\n"))
	assert(reading.contains("%.1f s in" % elapsed))
	assert(reading.ends_with(hud.BAR.countdown(warning - hud.age) + " s left"))
	await link.snapshot
	for hero in game.state.party:
		assert(hero.get("impact_guarded", false))
	assert(hud.foe.remaining < warning)
	print("PASS: limit ", limit, ", frozen ", warning, ", next ", hud.foe.remaining)
	await _capture("covered")
	await process_frame
	unload_current_scene()
	await create_timer(.35).timeout
	quit()
