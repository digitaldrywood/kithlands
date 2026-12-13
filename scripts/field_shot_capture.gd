extends SceneTree
## Use an isolated Pine Hunter vs Copper Thief save, FIELD_PORT and STUDIO_OUT.
## Additional scenarios can specify expected shot names after -- (e.g. ember acid).
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	if not DirAccess.dir_exists_absolute(out) or not OS.get_environment("FIELD_PORT").is_valid_int():
		quit(1)
		return
	create_timer(45.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	var announced := {}
	game.link.snapshot.connect(func(data):
		for event in data.events:
			if event.get("projectile"):
				announced[event.projectile] = event.kind
	)
	var expected := OS.get_cmdline_user_args()
	if expected.is_empty():
		expected = PackedStringArray(["arrow", "stone"])
	var seen := {}
	while seen.size() < expected.size():
		await RenderingServer.frame_post_draw
		for stream in game.feedback.get_children():
			if not stream is MeshInstance3D or not stream.name.begins_with("Shot_"):
				continue
			var key := str(stream.name).trim_prefix("Shot_")
			if key not in expected or seen.has(key):
				continue
			var material: ShaderMaterial = stream.material_override
			var age: float = material.get_shader_parameter("age")
			if age < .30 or age > .66:
				continue
			assert(announced.has(key))
			assert(material.get_shader_parameter("hostile") == (announced[key] == "hit"))
			var travel: Vector3 = material.get_shader_parameter("travel")
			print("Flight ", key, " age ", age, " distance ", travel.length())
			if root.get_texture().get_image().save_png(out.path_join(key + ".png")) != OK:
				quit(1)
				return
			seen[key] = true
	await create_timer(.52).timeout
	print("Captured projectiles ", seen.keys())
	quit()
