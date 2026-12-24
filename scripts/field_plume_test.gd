extends SceneTree
## Windowed GPU study of a single Ashfall vent. Optional contact sheet in PLUME_OUT.
## godot --path godot --resolution 320x320 --script "$PWD/scripts/field_plume_test.gd"


func _initialize() -> void:
	call_deferred("_study")


func _study() -> void:
	var camera := Camera3D.new()
	camera.environment = Environment.new()
	camera.environment.background_mode = Environment.BG_COLOR
	camera.environment.background_color = Color.BLACK
	camera.fov = 31.
	root.add_child(camera)
	var smoke := MultiMeshInstance3D.new()
	var mm := MultiMesh.new()
	mm.transform_format = MultiMesh.TRANSFORM_3D
	mm.use_custom_data = true
	mm.use_colors = true
	mm.mesh = QuadMesh.new()
	mm.instance_count = 1
	mm.set_instance_transform(0, Transform3D.IDENTITY)
	mm.set_instance_color(0, Color.WHITE)
	# A secondary sulfur plume at maximum eastward lean. Freeze the clock
	# so the same shape is visible on every bearing, including straight down it.
	mm.set_instance_custom_data(0, Color(PI / 48., 0., 0., 1.))
	smoke.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	smoke.multimesh = mm
	smoke.extra_cull_margin = 5.
	var haze := ShaderMaterial.new()
	haze.shader = Shader.new()
	haze.shader.code = preload("res://caldera_smoke.gdshader").code.replace("TIME", "0.0")
	var source := FastNoiseLite.new()
	source.frequency = .024
	source.fractal_octaves = 5
	var grain := NoiseTexture2D.new()
	grain.seamless = true
	grain.noise = source
	await grain.changed
	haze.set_shader_parameter("grain", grain)
	smoke.material_override = haze
	root.add_child(smoke)
	var axis := Vector3(.77, 2.12, .17 * cos(.76 * PI / 2.))
	var focus := axis * .5
	var sun := DirectionalLight3D.new()
	sun.shadow_enabled = true
	sun.directional_shadow_max_distance = 20.
	sun.rotation_degrees.x = -65.
	root.add_child(sun)
	var views := [Vector3.BACK, Vector3.RIGHT, axis.normalized(), Vector3.UP]
	for yaw in range(0, 360, 15):
		views.append(Vector3(cos(1.24), sin(1.24), 0.).rotated(Vector3.UP, deg_to_rad(yaw)))
	# Keep the nearest and most distant samples out of the area ratio.
	var measured := views.size()
	views.append(axis.normalized() * .15)
	views.append(Vector3.BACK * 5.)
	var fade_failed := false
	var low := 1.
	var high := 0.
	var sheet := Image.create_empty(4 * 200, 2 * 200, false, Image.FORMAT_RGB8)
	for index in views.size():
		camera.position = focus + views[index] * 6.5
		camera.look_at(focus, Vector3.LEFT if views[index] == Vector3.UP else Vector3.UP)
		await process_frame
		await RenderingServer.frame_post_draw
		var frame := root.get_texture().get_image()
		var lit := 0
		for y in range(0, frame.get_height(), 2):
			for x in range(0, frame.get_width(), 2):
				if frame.get_pixel(x, y).r > .04:
					lit += 1
		var coverage := 4. * lit / (frame.get_width() * frame.get_height())
		if index < measured:
			low = minf(low, coverage)
			high = maxf(high, coverage)
		elif lit > 0:
			fade_failed = true
		print("View ", index, " coverage ", coverage)
		if index < 4 or (index < measured and (index - 4) % 6 == 0):
			frame.convert(Image.FORMAT_RGB8)
			frame.resize(200, 200)
			var at := Vector2i(index, 0) if index < 4 else Vector2i((index - 4) / 6, 1)
			sheet.blit_rect(frame, Rect2i(0, 0, 200, 200), at * 200)
	camera.position = focus + Vector3.BACK * 6.5
	camera.look_at(focus)
	var wall := MeshInstance3D.new()
	var black := StandardMaterial3D.new()
	black.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	black.albedo_color = Color.BLACK
	wall.material_override = black
	var box := BoxMesh.new()
	box.size = Vector3(6., 6., .02)
	wall.mesh = box
	wall.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	root.add_child(wall)
	var light := PackedFloat32Array()
	var sweep := Image.create_empty(6 * 180, 180, false, Image.FORMAT_RGB8)
	for i in 6:
		wall.position = focus + Vector3.FORWARD * [.65, .25, .12, .01, -.15, .65][i]
		if i == 5:
			wall.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY
			wall.position = focus + Vector3.UP * 2.
			wall.rotation.x = PI / 2.
		for frame in 3:
			await RenderingServer.frame_post_draw
		var image := root.get_texture().get_image()
		image.convert(Image.FORMAT_RGB8)
		image.resize(180, 180)
		sweep.blit_rect(image, Rect2i(0, 0, 180, 180), Vector2i(i * 180, 0))
		var energy := 0.
		for y in 180:
			for x in 180:
				energy += image.get_pixel(x, y).g
		light.append(energy)
	print("Depth and shadow ", light)
	var depth_ok := light[0] > light[1] and light[1] > light[2] and light[2] > light[3] and light[4] < light[0] * .01
	var shadow_ok := light[5] > light[0] * .2 and light[5] < light[0] * .94
	if OS.has_environment("PLUME_OUT"):
		if sweep.save_png(OS.get_environment("PLUME_OUT").get_basename() + "-sweep.png") != OK:
			quit(1)
			return
		if sheet.save_png(OS.get_environment("PLUME_OUT")) != OK:
			quit(1)
			return
	print("Minimum to maximum projected coverage ", low / maxf(high, .00001))
	if not depth_ok or not shadow_ok:
		push_error("Smoke lost depth falloff or shadow response")
		quit(1)
	elif fade_failed:
		push_error("Smoke visible outside the near or far fade")
		quit(1)
	elif high < .01 or low < high * .15:
		push_error("Smoke collapsed or failed to render")
		quit(1)
	else:
		quit(0)
