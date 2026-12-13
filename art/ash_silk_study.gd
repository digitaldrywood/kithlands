extends SceneTree


func _initialize() -> void:
	call_deferred("study")


func study() -> void:
	var swarm := preload("res://ash_silk.gd").new()
	root.add_child(swarm)
	var camera := Camera3D.new()
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.size = 1.12
	root.add_child(camera)
	var sun := DirectionalLight3D.new()
	root.add_child(sun)
	sun.rotation.x = -1.3
	sun.light_energy = 1.45
	for i in 4:
		swarm.pose(.098 * i)
		var body := swarm.parts[0].get_instance_transform(0)
		camera.position = body * Vector3(.35, 2., .5)
		camera.look_at(body.origin, -body.basis.z.normalized())
		await process_frame
		await RenderingServer.frame_post_draw
		var path := OS.get_environment("STUDIO_OUT").path_join("moth%d.png" % i)
		var result := root.get_texture().get_image().save_png(path)
		assert(result == OK)
	quit()
