extends SceneTree
## Use a private TestHybridDrill save. Only drive regular hotbar inputs.
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	if not DirAccess.dir_exists_absolute(out) or not OS.get_environment("FIELD_PORT").is_valid_int():
		quit(1)
		return
	create_timer(36.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	game.hud.use_slot(0)
	var seen := {}
	var max_count := 0
	var start := Time.get_ticks_msec()
	while Time.get_ticks_msec() - start < 16000:
		await RenderingServer.frame_post_draw
		var count := 0
		var labels := {}
		for entity in game.state.party + game.state.enemies:
			var actor = game.actors.get(entity.id)
			if not actor or not actor.visible or actor.down:
				continue
			var active := false
			for key in ["quickstep", "intercede", "lockdown"]:
				if entity.get(key, 0.) > 0.:
					active = true
					labels[key] = true
					seen[key] = true
			if active != bool(actor.signature and actor.signature.visible):
				push_error("Stale or missing aura on %s" % entity.id)
				quit(1)
				return
			if active:
				count += 1
		if labels.size() > max_count:
			max_count = labels.size()
			print("Visible ", labels.keys(), " across ", count, " actors")
			if root.get_texture().get_image().save_png(out.path_join("cast%d.png" % max_count)) != OK:
				quit(1)
				return
		if seen.size() == 3 and count == 0:
			print("All three effects cleared")
			quit(0)
			return
	push_error("Missing lifecycle " + str(seen))
	quit(1)
