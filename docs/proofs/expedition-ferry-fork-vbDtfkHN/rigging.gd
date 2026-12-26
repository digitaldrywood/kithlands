extends SceneTree
var stage := SubViewport.new()
var lens := Camera3D.new()


func _initialize() -> void:
	call_deferred("run")


func run() -> void:
	var out := OS.get_environment("STUDIO_OUT")
	assert(out.is_absolute_path())
	DirAccess.make_dir_recursive_absolute(out)
	stage.size = Vector2i(512, 512)
	stage.own_world_3d = true
	stage.msaa_3d = Viewport.MSAA_4X
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	stage.add_child(lens)
	lens.projection = Camera3D.PROJECTION_ORTHOGONAL
	var env := Environment.new()
	env.background_mode = Environment.BG_COLOR
	env.background_color = Color("343d47")
	env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	env.ambient_light_color = Color("c8ddff")
	env.ambient_light_energy = .59
	lens.environment = env
	for i in 3:
		var lamp := DirectionalLight3D.new()
		stage.add_child(lamp)
		lamp.rotation_degrees = [Vector3(-36, -37, 0), Vector3(-23, 138, 0), Vector3(-6, 56, 0)][i]
		lamp.light_color = [Color("fff2d6"), Color("ffd798"), Color("accfde")][i]
		lamp.light_energy = [1.35, 1.08, .43][i]
		lamp.shadow_enabled = i == 0
	var floor_mesh := MeshInstance3D.new()
	floor_mesh.mesh = PlaneMesh.new()
	floor_mesh.mesh.size = Vector2(20., 20.)
	var stone := StandardMaterial3D.new()
	stone.albedo_color = Color("51585c")
	floor_mesh.material_override = stone
	stage.add_child(floor_mesh)
	var sky := preload("res://atmosphere.gd").new()
	stage.add_child(sky)
	for child in [sky.sun, sky.motes, sky.mist]:
		sky.add_child(child)
		child.hide()
	var materials := {}
	preload("res://region_materials.gd").create(materials, sky)
	var build := preload("res://patrol_cargo.gd").new("ferry_bank")
	var post := build.mount({"id":"ferry_bank","x":-4.,"z":2.5}, materials.Wood)
	stage.add_child(post)
	print("Vertices ", post.mesh.surface_get_array_len(0), " bounds ", post.mesh.get_aabb())
	lens.size = 4.3
	for i in 3:
		lens.position = [Vector3(-5., 4., 6.), Vector3(1., 2., 6.), Vector3(4., 4., -6.)][i]
		lens.look_at(Vector3.UP * 1.52)
		await process_frame
		await RenderingServer.frame_post_draw
		stage.get_texture().get_image().save_png(out + "/%d.png" % i)
	stage.queue_free()
	await process_frame
	await process_frame
	quit()
