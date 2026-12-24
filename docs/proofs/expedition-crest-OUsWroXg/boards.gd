extends SceneTree

func _initialize() -> void:
	call_deferred("run")

func run() -> void:
	var ground := preload("res://field_footing.gd").new()
	for x in range(-24, 25):
		for z in range(-24, 25):
			ground._land[Vector2i(x, z)] = .104
	for i in range(-10, 11):
		var plank := MeshInstance3D.new()
		var mesh := BoxMesh.new()
		mesh.size = Vector3(6., .104, .295)
		plank.mesh = mesh
		var material := StandardMaterial3D.new()
		material.albedo_color = Color("87603f").lightened(.035 * posmod(i, 3))
		plank.material_override = material
		root.add_child(plank)
		plank.position = Vector3(0., .052, .3 * i)
	var actor := preload("res://field_actor.gd").new()
	actor.ground = ground
	root.add_child(actor)
	actor.spawn({"hero_id": "alden", "id": "test", "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.bones.footing = actor.shoe
	actor.ring.show()
	for tick in 45:
		actor._process(1. / 60.)
	var light := DirectionalLight3D.new()
	root.add_child(light)
	light.rotation_degrees = Vector3(-50., 40., 0.)
	light.shadow_enabled = true
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.position = Vector3(2.7, 2.35, .7)
	camera.look_at(Vector3.UP * .60)
	camera.fov = 36.
	for i in 15:
		await RenderingServer.frame_post_draw
	var out := OS.get_environment("PLANK_OUT")
	var status := root.get_texture().get_image().save_png(out)
	print("Ring ", actor.ring.global_position, " status ", status)
	quit(status)
