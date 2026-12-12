extends RefCounted
## Matching lit turntables in the armory and founder preview.

static var studio: Sky


# Headgear shares the cowl's local coordinates. Track its actual pivot,
# including swim and idle motion, even when the head slot is empty.
static func inspection_center(part: MeshInstance3D, kind: String) -> Vector3:
	if part.name != &"Cowl":
		return part.to_global(part.mesh.get_aabb().get_center())
	var fit: Vector3 = preload("res://headwear.gd").FIT[kind]
	var offset := .029 if kind == "oren" else -.05
	return part.to_global(Vector3(0., fit.x + offset, fit.z * .32))


static func portrait_span(kind: String) -> float:
	# Include the full branching antlers and keep room to rotate the braids.
	return {"oren": 1.08, "fenn": .82, "mira": .85, "brin": .86, "sol": .87}.get(kind, .79)


static func _reflections() -> Sky:
	if not studio:
		var material := ShaderMaterial.new()
		material.shader = preload("res://portrait_studio.gdshader")
		studio = Sky.new()
		studio.radiance_size = Sky.RADIANCE_SIZE_128
		studio.process_mode = Sky.PROCESS_MODE_QUALITY
		studio.sky_material = material
	return studio


static func setup(host: Node, figures: SubViewport, camera: Camera3D) -> void:
	figures.transparent_bg = true
	figures.own_world_3d = true
	var tablet := OS.has_feature("web") and DisplayServer.is_touchscreen_available()
	figures.size = Vector2i.ONE * (480 if tablet else 640)
	figures.msaa_3d = Viewport.MSAA_DISABLED if tablet else Viewport.MSAA_2X
	figures.render_target_update_mode = SubViewport.UPDATE_DISABLED
	host.add_child(figures)
	figures.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.current = true
	portrait_lights(figures, camera, Color.TRANSPARENT)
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


static func portrait_lights(figures: SubViewport, camera: Camera3D, background: Color) -> void:
	var light_env := Environment.new()
	light_env.background_mode = Environment.BG_COLOR
	light_env.background_color = background
	light_env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	light_env.ambient_light_color = Color("bdcfea")
	light_env.ambient_light_energy = 0.59
	# Compatibility lights in display space, exaggerating warmth on
	# skin and losing dark cloth folds compared to the native linear pass.
	var display_space := RenderingServer.get_current_rendering_method() == "gl_compatibility"
	if display_space:
		light_env.ambient_light_color = Color("bad7ff")
		light_env.ambient_light_energy = 0.69
		light_env.adjustment_enabled = true
		light_env.adjustment_saturation = .68
		light_env.adjustment_contrast = .82
		light_env.adjustment_brightness = 1.075
	light_env.sky = _reflections()
	light_env.reflected_light_source = Environment.REFLECTION_SOURCE_SKY
	camera.environment = light_env
	for i in 3:
		var light := DirectionalLight3D.new()
		light.light_color = [Color("ffedda"), Color("b7dbff"), Color("ffb980")][i]
		light.light_energy = [1.56, 1.19, 0.47][i]
		if display_space and i == 0:
			light.light_color = Color("eef5ff")
			light.light_energy = 1.47
		light.rotation_degrees = [Vector3(-28, -48, 0), Vector3(-22, 142, 0), Vector3(-9, 61, 0)][i]
		# One short shadow frustum for brows, hair and the collar. Splits
		# would waste the map on empty space behind this fixed turntable.
		if i == 0:
			light.shadow_enabled = true
			light.directional_shadow_mode = DirectionalLight3D.SHADOW_ORTHOGONAL
			light.directional_shadow_max_distance = 7.
			light.shadow_normal_bias = 0.5
			light.shadow_bias = 0.04
		figures.add_child(light)
