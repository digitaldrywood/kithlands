extends SceneTree
## GPU regression for underwater scattering. Use a windowed rendering driver.
## Set STUDIO_OUT to a fresh directory to keep the individual views.
## godot --path godot --resolution 320x320 --script "$PWD/scripts/field_beam_test.gd"

var out := OS.get_environment("STUDIO_OUT")
var failed := false


func _initialize() -> void:
	call_deferred("_study")


func _coverage(camera: Camera3D, direction: Vector3, label: String) -> float:
	camera.position = direction * 10.
	camera.look_at(Vector3.ZERO)
	await process_frame
	await RenderingServer.frame_post_draw
	var image := root.get_texture().get_image()
	if out and image.save_png(out.path_join(label + ".png")) != OK:
		push_error("Could not capture " + label)
		failed = true
	var lit := 0
	var samples := 0
	for y in range(0, image.get_height(), 3):
		for x in range(0, image.get_width(), 3):
			samples += 1
			if image.get_pixel(x, y).g > .04:
				lit += 1
	return float(lit) / samples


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
		var direction := Vector3.BACK.rotated(Vector3.UP, deg_to_rad(yaw))
		var coverage := await _coverage(camera, direction, "bearing-%03d" % yaw)
		low = minf(low, coverage)
		high = maxf(high, coverage)
		print("Bearing ", yaw, " coverage ", coverage)
	# Looking down the slope used to erase the beam. Approach the axis
	# from both sides in two perpendicular planes, including its exact pole.
	var slope := Vector3(-.38, 1., -.12).normalized()
	var side := slope.cross(Vector3.UP).normalized()
	var pole := await _coverage(camera, slope, "pole")
	var floor_area := pole
	var peak_area := pole
	print("End on coverage ", pole)
	for plane in 2:
		var axis := side if plane == 0 else side.cross(slope)
		for angle in [-16., -8., -2., 2., 8., 16.]:
			var label := "plane-%d-%+d" % [plane, angle]
			var area := await _coverage(camera, slope.rotated(axis, deg_to_rad(angle)), label)
			floor_area = minf(floor_area, area)
			peak_area = maxf(peak_area, area)
			print("Slope axis ", axis, " offset ", angle, " coverage ", area)
	# Relative area tolerates the two renderers' different brightness curves.
	if high < .01 or low < high * .28:
		push_error("Light bundle collapsed or failed to render")
		failed = true
	if floor_area < high * .07 or peak_area > high * 1.5:
		push_error("Light bundle vanished or flooded the end-on view")
		failed = true
	if high > 0.:
		print("Minimum to maximum projected coverage ", low / high)
		print("End-on fraction of horizontal peak ", floor_area / high, "..", peak_area / high)
	quit(int(failed))
