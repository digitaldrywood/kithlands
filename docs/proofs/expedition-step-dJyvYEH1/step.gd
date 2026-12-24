extends SceneTree

func _initialize() -> void:
	call_deferred("_run")

func _run() -> void:
	var folder := OS.get_environment("STUDIO_OUT")
	var stage := SubViewport.new()
	stage.size = Vector2i(400, 400)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	stage.add_child(camera)
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("283041"))
	camera.position = Vector3(-2., 2.3, 5.)
	camera.look_at(Vector3(0., 1.25, .2))
	camera.size = 3.25
	var economy = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_economy.json"))
	for hero in ["alden", "fenn", "vara"]:
		var actor := preload("res://field_actor.gd").new()
		stage.add_child(actor)
		actor.set_process(false)
		actor.spawn({"id":"0","hero_id":hero,"x":0.,"z":0.}, false)
		actor.set_mount(economy.mounts[hero].model)
		for i in 5:
			actor._process(1./60.)
			await RenderingServer.frame_post_draw
		actor.set_mount("", true)
		for i in range(1, 50):
			if i == 19:
				actor.gesture("strike")
			actor._process(1./60.)
			await RenderingServer.frame_post_draw
			if i in [18,19,23,27,32,39]:
				print(hero, " ", i, " ", actor.rig.position)
				assert(stage.get_texture().get_image().save_png(folder.path_join("%s-%02d.png" % [hero,i])) == OK)
		actor.free()
	stage.free()
	quit()
