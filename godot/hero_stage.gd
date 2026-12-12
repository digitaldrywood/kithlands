extends RefCounted
## Matching lit turntables in the armory and founder preview.


static func setup(host: Node, figures: SubViewport, camera: Camera3D) -> void:
	figures.transparent_bg = true
	figures.own_world_3d = true
	figures.size = Vector2i(640, 640)
	figures.msaa_3d = Viewport.MSAA_2X
	figures.render_target_update_mode = SubViewport.UPDATE_DISABLED
	host.add_child(figures)
	figures.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.current = true
	var light_env := Environment.new()
	light_env.background_mode = Environment.BG_COLOR
	light_env.background_color = Color.TRANSPARENT
	light_env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	light_env.ambient_light_color = Color("e1ebff")
	light_env.ambient_light_energy = 0.67
	camera.environment = light_env
	for i in 3:
		var light := DirectionalLight3D.new()
		light.light_color = [Color("ffe6c5"), Color("90dfff"), Color("ffa460")][i]
		light.light_energy = [1.98, 1.53, 0.57][i]
		light.rotation_degrees = [Vector3(-37, -31, 0), Vector3(-22, 142, 0), Vector3(-18, 61, 0)][i]
		figures.add_child(light)
	for i in 4:
		var disk := MeshInstance3D.new()
		var stone := CylinderMesh.new()
		stone.radial_segments = 64
		stone.top_radius = 1.14 - i * 0.042
		stone.bottom_radius = stone.top_radius + 0.015
		stone.height = 0.07 if i % 2 == 1 else 0.02
		var dye := StandardMaterial3D.new()
		dye.albedo_color = Color("243647") if i % 2 == 1 else Color("ae7636")
		dye.metallic = 0.47
		stone.material = dye
		if i == 3:
			var mosaic := ShaderMaterial.new()
			mosaic.shader = preload("res://turntable.gdshader")
			mosaic.set_shader_parameter("stone", preload("res://surfaces/geology.png"))
			stone.material = mosaic
		disk.mesh = stone
		disk.position.y = [-0.173, -0.128, -0.083, -0.038][i]
		figures.add_child(disk)
