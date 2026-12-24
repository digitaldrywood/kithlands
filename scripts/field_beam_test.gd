extends SceneTree
## GPU regression for underwater scattering. Use a windowed rendering driver.
## Set STUDIO_OUT to a fresh directory to keep the individual views.
## godot --path godot --resolution 320x320 --script "$PWD/scripts/field_beam_test.gd"

var out := OS.get_environment("STUDIO_OUT")
var failed := false
var image: Image
var stage := SubViewport.new()


func _initialize() -> void:
	call_deferred("_study")


func _coverage(camera: Camera3D, direction: Vector3, label: String) -> float:
	camera.position = direction * 10.
	camera.look_at(Vector3.ZERO)
	await process_frame
	await RenderingServer.frame_post_draw
	image = stage.get_texture().get_image()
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
	stage.size = Vector2i(320, 320)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	camera.environment = Environment.new()
	camera.environment.background_mode = Environment.BG_COLOR
	camera.environment.background_color = Color.BLACK
	stage.add_child(camera)
	var shaft := MeshInstance3D.new()
	var surface := QuadMesh.new()
	surface.size = Vector2(5.8, 8.8)
	shaft.mesh = surface
	var light := ShaderMaterial.new()
	light.shader = preload("res://reef_light.gdshader")
	shaft.material_override = light
	shaft.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	stage.add_child(shaft)
	var sun := DirectionalLight3D.new()
	sun.shadow_enabled = true
	sun.directional_shadow_mode = DirectionalLight3D.SHADOW_ORTHOGONAL
	sun.directional_shadow_max_distance = 20.
	stage.add_child(sun)
	sun.look_at(Vector3(.38, -1., .12))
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
	var still := Shader.new()
	still.code = light.shader.code.replace("TIME", "2.0")
	light.shader = still
	await _crossing(camera, Vector3.BACK, "side", .18)
	await _crossing(camera, slope, "axis", .5)
	await _shadow(camera, shaft, sun)
	quit(int(failed))


func _crossing(camera: Camera3D, view: Vector3, label: String, stride: float) -> void:
	var wall := MeshInstance3D.new()
	var panel := QuadMesh.new()
	panel.size = Vector2.ONE * 40.
	wall.mesh = panel
	var paint := StandardMaterial3D.new()
	paint.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	paint.albedo_color = Color.BLACK
	wall.material_override = paint
	stage.add_child(wall)
	var sums: Array[float] = []
	wall.hide()
	await _coverage(camera, view, label + "-open")
	var reference := _green()
	wall.show()
	for step in range(-12, 13):
		wall.position = -view * step * stride
		wall.look_at(view * 10., Vector3.UP, true)
		await _coverage(camera, view, "%s-crossing-%02d" % [label, step + 12])
		sums.append(_green())
	wall.free()
	var peak: float = sums.back()
	var largest := 0.
	var reversal := 0.
	for i in range(1, sums.size()):
		var change := sums[i] - sums[i - 1]
		largest = maxf(largest, absf(change))
		reversal = maxf(reversal, -change)
	print(label, " crossing ", sums, " largest step ", largest / maxf(peak, .001))
	if (
		reference <= 0. or absf(peak - reference) > reference * .01
		or sums.front() > peak * .01 or largest > peak * .21 or reversal > peak * .01
		or sums[12] < peak * .08 or sums[12] > peak * .95
	):
		push_error(label + " shaft did not fade through the obstruction")
		failed = true


func _green() -> float:
	var green := 0.
	for y in range(0, image.get_height(), 2):
		for x in range(0, image.get_width(), 2):
			green += image.get_pixel(x, y).g
	return green


func _shadow(camera: Camera3D, shaft: MeshInstance3D, sun: DirectionalLight3D) -> void:
	camera.environment.background_color = Color("0a355d")
	shaft.hide()
	await _coverage(camera, Vector3.BACK, "ambient")
	var background := image.get_pixel(160, 160)
	shaft.show()
	await _coverage(camera, Vector3.BACK, "clear")
	var clear := _scatter(background)
	var blocker := MeshInstance3D.new()
	var box := BoxMesh.new()
	box.size = Vector3(7., .2, 5.)
	blocker.mesh = box
	blocker.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_SHADOWS_ONLY
	stage.add_child(blocker)
	blocker.position = Vector3(-1.9, 5., -.6)
	await _coverage(camera, Vector3.BACK, "shade")
	var shadow := _scatter(background)
	sun.shadow_enabled = false
	await _coverage(camera, Vector3.BACK, "disabled")
	var disabled := _scatter(background)
	blocker.position.x += 8.
	await _coverage(camera, Vector3.BACK, "disabled-clear")
	var unshadowed := _scatter(background)
	sun.shadow_enabled = true
	await _coverage(camera, Vector3.BACK, "moved")
	var moved := _scatter(background)
	var previous := moved.y
	var peak_step := 0.
	for i in range(1, 65):
		blocker.position.x = 6.1 - i * .125
		await _coverage(camera, Vector3.BACK, "sweep-%02d" % i)
		var current := _scatter(background).y
		peak_step = maxf(peak_step, absf(previous - current) / clear.y)
		previous = current
	print("Largest shadow step ", peak_step)
	if peak_step > .12 or absf(previous - shadow.y) > clear.y * .02:
		push_error("Reef shadow popped or missed its final position")
		failed = true
	print("Water ", background, " sun ", clear, " shade ", shadow, " disabled ", disabled, " moved ", moved)
	if clear.distance_to(Vector3(11.,9.2,5.6)) > 1.8:
		push_error("Reef light lost contrast over dark water")
		failed = true
	if (
		shadow.y > clear.y * .65 or shadow.y < clear.y * .35
		or moved.distance_to(clear) > .02 * clear.length()
		or disabled.distance_to(clear) > .02 * clear.length()
		or unshadowed.distance_to(disabled) > .02 * clear.length()
	):
		push_error("Sunlight did not follow the moving caster and shadow setting")
		failed = true


func _scatter(background: Color) -> Vector3:
	var energy := Vector3.ZERO
	for y in range(80, 240, 2):
		for x in range(80, 240, 2):
			var delta := image.get_pixel(x, y) - background
			energy += Vector3(delta.r, delta.g, delta.b)
	return energy * (255. / 6400.)
