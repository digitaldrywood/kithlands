extends SceneTree
## Render the real swimming equations as position strips, one per fish.
## godot --path godot --resolution 512x144 --script "$PWD/scripts/field_school_test.gd"
const COUNT := 11
const STEPS := 120
const SOURCE := preload("res://reef_current.gdshader")
var material := ShaderMaterial.new()


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	var camera := Camera3D.new()
	camera.position = Vector3(0, 0, 10)
	camera.environment = Environment.new()
	camera.environment.background_mode = Environment.BG_COLOR
	camera.environment.background_color = Color.BLACK
	root.add_child(camera)
	var school := MultiMeshInstance3D.new()
	var mm := MultiMesh.new()
	mm.mesh = QuadMesh.new()
	mm.transform_format = MultiMesh.TRANSFORM_3D
	mm.use_custom_data = true
	mm.use_colors = true
	mm.instance_count = COUNT
	for i in COUNT:
		mm.set_instance_transform(i, Transform3D.IDENTITY)
		mm.set_instance_color(i, Color.WHITE)
		mm.set_instance_custom_data(i, Color(.3, float(i) / COUNT, .5, float(i % 2)))
	school.multimesh = mm
	var code: String = SOURCE.code
	var end := code.find("float lift =")
	if end < 0:
		push_error("Cannot locate school movement")
		quit(1)
		return
	code = code.left(end).replace("TIME", "clock_sample").replace(
		"void vertex()", "uniform float clock_sample; uniform vec2 axis; void vertex()"
	)
	# Read world X and Z independently in two passes. Green intensity only
	# marks a hit so the result is independent of tone mapping and gamma.
	code += """
		POSITION = vec4(dot(center.xz, axis) * .19 + (UV.x - .5) * .025,
			(float(INSTANCE_ID) - 5.) * .16 + (UV.y - .5) * .10, .5, 1.);
	}
	void fragment() { ALBEDO = vec3(0.); EMISSION = vec3(1.); }
	"""
	material.shader = Shader.new()
	material.shader.code = code
	school.material_override = material
	root.add_child(school)
	var smallest := INF
	var along := INF
	var min_lag := INF
	var max_lag := -INF
	for tick in STEPS:
		material.set_shader_parameter("clock_sample", TAU * tick / (.39 * STEPS))
		var x := await _read(Vector2.RIGHT)
		var z := await _read(Vector2.DOWN)
		if x.size() != COUNT or z.size() != COUNT:
			push_error("One or more swimming instances did not render")
			quit(1)
			return
		var inner := atan2(z[0] / 1.38, x[0] / 2.71)
		var middle := atan2(z[1] / 2.12, x[1] / 3.45)
		var lag := angle_difference(inner, middle)
		min_lag = minf(min_lag, lag)
		max_lag = maxf(max_lag, lag)
		for i in COUNT:
			for j in i:
				var gap := Vector2(x[i] - x[j], z[i] - z[j]).length()
				smallest = minf(smallest, gap)
				if (i - j) % 3 == 0:
					along = minf(along, gap)
	print("Minimum horizontal centre separation ", smallest, " m, same lane ", along, " m")
	# Allow for raster quantization. Rest offsets consume at most .10 m.
	print("Change in angular spacing ", max_lag - min_lag, " radians")
	if max_lag - min_lag < .25:
		push_error("The school kept rigid ranks throughout the turn")
		quit(1)
	elif smallest < .65 or along < 1.07:
		push_error("School squeezed together during a turn")
		quit(1)
	else:
		quit(0)


func _read(axis: Vector2) -> PackedFloat32Array:
	material.set_shader_parameter("axis", axis)
	await process_frame
	await RenderingServer.frame_post_draw
	var image := root.get_texture().get_image()
	var result := PackedFloat32Array()
	for i in COUNT:
		var y := int(image.get_height() * (.1 + .08 * i))
		var hits := 0
		var total := 0.
		for x in image.get_width():
			if image.get_pixel(x, y).g > .5:
				hits += 1
				total += x + .5
		if hits == 0:
			return result
		result.append((2. * total / hits / image.get_width() - 1.) / .19)
	return result
