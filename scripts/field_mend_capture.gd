extends SceneTree
## Use the hybrid drill or another disposable trio with a healer in slot 3.
var out := OS.get_environment("STUDIO_OUT")
var releases: Array[Vector3] = []


func _initialize() -> void:
	_run.call_deferred()


func _run() -> void:
	if not DirAccess.dir_exists_absolute(out) or not OS.get_environment("FIELD_PORT").is_valid_int():
		quit(1)
		return
	create_timer(40.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	var quiet := OS.get_environment("FIELD_STILL") == "1"
	game.shelf.settings.values.motion = int(quiet)
	var healer = game.actors[game.state.party[2].id]
	healer.mend_release.connect(func(point: Vector3, _hue: Color): releases.append(point))
	while true:
		await RenderingServer.frame_post_draw
		for stream in game.feedback.get_children():
			if not stream is MeshInstance3D or stream.position not in releases:
				continue
			var paint: ShaderMaterial = stream.material_override
			if paint.shader != game.feedback._trail_program:
				continue
			var age: float = paint.get_shader_parameter("age")
			var distance: Vector3 = paint.get_shader_parameter("travel")
			if age < .40 or age > .68 or distance.length() < 1.:
				continue
			var lift: float = paint.get_shader_parameter("lift")
			print("Mend flight ", distance.length(), " m, age ", age, " lift ", lift, " still ", quiet)
			if paint.get_shader_parameter("quiet") != quiet or not is_equal_approx(lift, .08 if quiet else .82):
				quit(1)
				return
			var err := root.get_texture().get_image().save_png(out.path_join("mend.png"))
			quit(int(err != OK))
			return
