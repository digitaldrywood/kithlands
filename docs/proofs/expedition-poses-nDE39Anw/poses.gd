extends SceneTree

const Actor := preload("res://field_actor.gd")

func _initialize():
	call_deferred("_run")

func _run():
	var stage := SubViewport.new()
	stage.size = Vector2i(440, 400)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	stage.add_child(camera)
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("283041"))
	for kind in ["goblin","wolf","kiln_newt","alden","mira","fenn","lockjaw"]:
		var hero: bool = kind in ["alden","mira","fenn"]
		var actor := Actor.new()
		stage.add_child(actor)
		actor.set_process(false)
		actor.spawn({"id":"study","hero_id":kind,"kind":"hero" if kind == "alden" else kind,"variant":"hunter","x":0.,"z":0.}, not hero)
		for tick in 18:
			actor._process(1./60.)
		var center := actor.global_position + Vector3.UP * (.88 if hero else .55)
		camera.position = center + Vector3(1.85,.55,3.)
		camera.look_at(center)
		camera.size = 2.4
		for frame in 6:
			await RenderingServer.frame_post_draw
		var file := OS.get_environment("STUDIO_OUT").path_join(kind + ".png")
		assert(stage.get_texture().get_image().save_png(file) == OK)
		actor.free()
	stage.free()
	quit()
