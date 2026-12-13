extends SceneTree
## Use with an isolated Last Bloom save, before taking the third coal.
var game
var failed := false
var out := OS.get_environment("PROFILE_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _shot(label: String, seconds := 1.5) -> void:
	await create_timer(seconds).timeout
	await RenderingServer.frame_post_draw
	var image := root.get_texture().get_image()
	var code := image.save_png(out + "-" + label + ".png")
	if code != OK:
		failed = true
		push_error("Could not save " + label)
	print("STUDY ", label, " ", game.center, " ", game.camera.position)


func _run() -> void:
	create_timer(85.).timeout.connect(func(): quit(1))
	game = preload("res://expedition.tscn").instantiate()
	root.add_child(game)
	current_scene = game
	while not game.booted or game.state.get("creating", false):
		await process_frame
	if game.state.story.action != "use:origin_rook_2":
		push_error("Expected Rook at the Last Bloom")
		quit(1)
		return
	game.lens = .315
	await _shot("approach", 2.5)
	for i in 8:
		game.orbit = PI * i / 4.
		await _shot("orbit%d" % i, .25)
		var here: Vector3 = game.center
		var bed: Vector3 = game.sites["origin_rook_2"].work_spot
		var screen := root.get_visible_rect().size
		var safe := Rect2(.06, .15, .88, .63)
		for at: Vector3 in [here, here + Vector3.UP * 2.1, bed, bed + Vector3.UP * 1.6]:
			var projected: Vector2 = game.camera.unproject_position(at) / screen
			if not safe.has_point(projected):
				failed = true
				push_error("Orbit %d outside framing bounds %s" % [i, projected])
	game.orbit = 0.
	game.hud.visible = false
	game.sky.visible = false
	await _shot("clean")
	if game.study_pull != 0. or not game.study_bias.is_zero_approx():
		failed = true
		push_error("Hidden HUD retained an automatic focus")
	game.hud.visible = true
	game.sky.visible = true
	var previous: int = game.shelf.settings.values.motion
	game.shelf.settings.values.motion = 1
	await _shot("reduced", .45)
	if game.study_pull != 0. or not game.study_bias.is_zero_approx():
		failed = true
		push_error("Reduced motion retained an automatic focus")
	game.shelf.settings.values.motion = previous
	game.link.navigate(Vector2(-400., 0.))
	await _shot("arrival", 2.7)
	game.hud.interact_first()
	while not game.trial.visible:
		await process_frame
	await _shot("trial", .08)
	for move in 10:
		if not game.trial.visible:
			break
		var serial: String = game.trial.data.serial
		game.trial._choose("guide")
		while game.trial.visible and game.trial.data.serial == serial:
			await process_frame
	await _shot("study", .56)
	await _shot("release", 2.)
	print("STUDY objective ", game.state.story.action)
	if game.study_bias.length() > .02 or game.lens != .315 or game.state.story.action != "use:origin_rook_3":
		failed = true
		push_error("Study did not release the camera or advance the quest")
	quit(int(failed))
