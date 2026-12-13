extends SceneTree
## GPU regression for underwater scattering. Use a windowed rendering driver.
## godot --path godot --resolution 320x320 --script "$PWD/scripts/field_beam_test.gd"


func _initialize() -> void:
	call_deferred("_study")


func _study() -> void:
	var camera := Camera3D.new()
	camera.environment = Environment.new()
	camera.environment.background_mode = Environment.BG_COLOR
	camera.environment.background_color = Color.BLACK
	root.add_child(camera)
	var shaft := MeshInstance3D.new()
	var surface := QuadMesh.new()
	surface.size = Vector2(5.8, 8.8)
	shaft.mesh = surface
	var light := ShaderMaterial.new()
	light.shader = preload("res://reef_light.gdshader")
	shaft.material_override = light
	root.add_child(shaft)
	var low := 1.
	var high := 0.
	# Both horizontal side views exactly intersect the old card plane.
	for yaw in range(0, 360, 15):
		camera.position = (Vector3.BACK * 10.).rotated(Vector3.UP, deg_to_rad(yaw))
		camera.look_at(Vector3.ZERO)
		await process_frame
		await RenderingServer.frame_post_draw
		var image := root.get_texture().get_image()
		var lit := 0
		var samples := 0
		for y in range(0, image.get_height(), 3):
			for x in range(0, image.get_width(), 3):
				samples += 1
				if image.get_pixel(x, y).g > .04:
					lit += 1
		var coverage := float(lit) / samples
		low = minf(low, coverage)
		high = maxf(high, coverage)
		print("Bearing ", yaw, " coverage ", coverage)
	# Relative area tolerates the two renderers' different brightness curves.
	if high < .01 or low < high * .28:
		push_error("Light bundle collapsed or failed to render")
		quit(1)
	else:
		print("Minimum to maximum projected coverage ", low / high)
		quit(0)
