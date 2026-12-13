extends SceneTree
## Drive a fresh party fixture, then hold one pour across headings.
var game
var out := OS.get_environment("PROFILE_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _shot(label: String) -> void:
	await RenderingServer.frame_post_draw
	var result := root.get_texture().get_image().save_png(out + "-" + label + ".png")
	if result != OK:
		push_error("Could not write " + label)
		quit(1)


func _run() -> void:
	create_timer(95.).timeout.connect(func(): quit(1))
	game = preload("res://expedition.tscn").instantiate()
	root.add_child(game)
	current_scene = game
	while not game.booted or game.state.is_empty():
		await process_frame
	game.lens = .315
	await create_timer(1.5).timeout
	if game.state.plot != "plot" or game.state.party.size() != 3:
		push_error("Expected the camp party fixture")
		quit(1)
		return
	var actor = game.actors[game.state.party[0].id]
	var job = actor.bones.job
	await _shot("idle")
	game.order("seed:apple")
	while job._mode != "plant" or job._elapsed < .52:
		await process_frame
	await _shot("seeds")
	while job.weight > 0.:
		await process_frame
	game.order("use:plot")
	while job._mode != "water" or job._elapsed < .55:
		await process_frame
	actor.set_process(false)
	print("GARDEN elapsed ", job._elapsed, " focus ", job.focus, " actor ", actor.position)
	print("DROPS ", job._pour.multimesh.visible_instance_count, " tip ", job._tool.to_global(job.WATER.MOUTH))
	var failed: bool = not job._pour.visible or game.work_angle < .7
	await _shot("stroke")
	for i in 8:
		game.orbit = TAU * i / 8.
		await create_timer(.75).timeout
		await _shot("view%d" % i)
		if not root.get_visible_rect().has_point(game.camera.unproject_position(job.focus)):
			failed = true
			push_error("Bed off screen")
		print("GARDEN ", i, " camera ", game.camera.position, " crop ", game.camera.unproject_position(job.focus))
	game.orbit = 0.
	game.hud.visible = false
	await create_timer(.35).timeout
	if game.work_angle != 0.:
		failed = true
		push_error("Hidden HUD retained garden angle")
	game.hud.visible = true
	var motion: int = game.shelf.settings.values.motion
	game.shelf.settings.values.motion = 1
	await create_timer(.35).timeout
	if game.work_angle != 0.:
		failed = true
		push_error("Reduced motion retained garden angle")
	game.shelf.settings.values.motion = motion
	actor.set_process(true)
	await create_timer(2.2).timeout
	await _shot("rest")
	print("GARDEN finished ", game.state.crops[0].id)
	if game.lens != .315 or game.tilt != 0. or game.work_angle > .02 or job._pour.visible:
		failed = true
		push_error("Garden did not release camera or stream")
	quit(int(failed or game.state.crops[0].id != "apple"))
