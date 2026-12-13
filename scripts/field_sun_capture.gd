extends SceneTree
## Use a private TestHybridDrill save with Alden in the healer slot.
var out := OS.get_environment("STUDIO_OUT")
var spells: Array[Vector3] = []
var healed := false


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	if not DirAccess.dir_exists_absolute(out) or not OS.get_environment("FIELD_PORT").is_valid_int():
		quit(1)
		return
	create_timer(50.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	var actor = game.actors[game.state.party[2].id]
	actor.spell_release.connect(func(point: Vector3, hue: Color):
		print("Spell ", point, " ", hue)
		if point.is_finite() and hue == Color("ffda82"):
			spells.append(point)
	)
	actor.mend_release.connect(func(point: Vector3, hue: Color):
		print("Mend ", point, " ", hue)
		healed = point.is_finite() and hue == Color("ffda82")
	)
	game.hud.use_slot(0)
	var seen := {}
	var start := Time.get_ticks_msec()
	while Time.get_ticks_msec() - start < 21000:
		await RenderingServer.frame_post_draw
		var shot := ""
		if healed and not seen.has("mend"):
			shot = "mend"
		elif actor.bones.sun_cast and actor.attack > .65 and actor.attack < .8 and not seen.has("cast"):
			shot = "cast"
		for stream in game.feedback.get_children():
			if not stream.name.begins_with("Shot_sun"):
				continue
			var material: ShaderMaterial = stream.material_override
			var age: float = material.get_shader_parameter("age")
			if age > .36 and age < .6 and not seen.has("flight"):
				if not spells.has(stream.position):
					push_error("Unmatched spell origin")
					quit(1)
					return
				print("Flight ", stream.position, " age ", age)
				shot = "flight"
		if shot:
			if root.get_texture().get_image().save_png(out.path_join(shot + ".png")) != OK:
				quit(1)
				return
			seen[shot] = true
			if seen.size() == 3:
				quit(0)
				return
	push_error("Incomplete capture " + str(seen))
	quit(1)
