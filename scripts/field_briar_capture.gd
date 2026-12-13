extends SceneTree
## Use a disposable TestCourtFixture save. Engage once, then let ordinary
## party automation play out the three phases without changing combat state.
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	if not DirAccess.dir_exists_absolute(out) or not OS.get_environment("FIELD_PORT").is_valid_int():
		quit(1)
		return
	create_timer(90.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	await create_timer(.4).timeout
	game.order("engage:vault_hound")
	var seen := {}
	while seen.size() < 3:
		await process_frame
		for effect in game.powers.get_children():
			if effect.get_script() != preload("res://rupture.gd"):
				continue
			var paint: ShaderMaterial = effect.material_override
			if paint.shader != preload("res://briar.gdshader"):
				continue
			var phase: int = paint.get_shader_parameter("season")
			if seen.has(phase) or paint.get_shader_parameter("age") < .34:
				continue
			await RenderingServer.frame_post_draw
			var path := out.path_join("court-%d.png" % phase)
			if root.get_texture().get_image().save_png(path) != OK:
				quit(1)
				return
			print("Captured orchard phase ", phase)
			seen[phase] = true
	quit(0)
