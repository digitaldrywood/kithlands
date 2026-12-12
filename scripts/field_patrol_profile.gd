extends SceneTree
## Profile the enemy controllers from a disposable camp party on a live map.
## See docs/proofs/expedition-motion for the save and server setup.


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var output := OS.get_environment("PATROL_OUT")
	if not output or not OS.get_environment("FIELD_PORT"):
		push_error("Set PATROL_OUT and a disposable FIELD_PORT")
		quit(1)
		return
	var game := preload("res://expedition.tscn").instantiate()
	root.add_child(game)
	for i in 500:
		await process_frame
		if game.booted and game.state.get("party"):
			break
	if not game.booted or game.state.party.size() != 3:
		push_error("Start with a TestPartyFixture save")
		quit(1)
		return
	# Hold the camp sample so every camera angle sees the same patrols.
	game.link.set_process(false)
	for i in 24:
		await process_frame
	if game.curtain.visible:
		game.curtain.skip.pressed.emit()
	var yaw: float = game.orbit
	for i in 6:
		game.lens = 1. if i == 0 else .315
		game.orbit = yaw if i == 0 else yaw + (i - 1) * PI * .5
		for frame in 10:
			await process_frame
		_measure(game, i)
		await RenderingServer.frame_post_draw
		var image := root.get_texture().get_image()
		image.save_png(output.path_join("view%d.png" % i))
	game.queue_free()
	for i in 8:
		await process_frame
	quit()


func _measure(game, angle: int) -> void:
	var enemies := []
	var deferred := 0
	var names := PackedStringArray()
	for actor in game.actors.values():
		if actor.hostile and actor.visible:
			enemies.append(actor)
			names.append(actor.kind)
			if actor.get("_deferred_pose"):
				deferred += 1
	var samples := PackedFloat64Array()
	for i in 21:
		var start := Time.get_ticks_usec()
		for frame in 80:
			for actor in enemies:
				actor._process(1. / 60.)
		samples.append((Time.get_ticks_usec() - start) / 80.)
	samples.sort()
	print(
		"Patrol %d deferred %d of %s, median %.2f us, p95 %.2f us"
		% [angle, deferred, names, samples[10], samples[19]]
	)
