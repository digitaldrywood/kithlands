extends SceneTree
## Render the actual pennant mesh and lighting response in a stationary tank.
## STUDIO_OUT="$(mktemp -d)" godot --path godot --resolution 640x400 --script "$PWD/art/pennant_studies.gd"


func _initialize() -> void:
	call_deferred("_study")


func _study() -> void:
	var out := OS.get_environment("STUDIO_OUT")
	if not out.is_absolute_path() or DirAccess.make_dir_recursive_absolute(out) != OK:
		push_error("Provide an absolute STUDIO_OUT")
		quit(1)
		return
	var camera := Camera3D.new()
	camera.environment = Environment.new()
	camera.environment.background_mode = Environment.BG_COLOR
	camera.environment.background_color = Color("103146")
	camera.environment.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	camera.environment.ambient_light_color = Color("a9d3e7")
	camera.environment.ambient_light_energy = .59
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.size = .76
	root.add_child(camera)
	var sun := DirectionalLight3D.new()
	sun.rotation_degrees = Vector3(-42, 28, 0)
	sun.light_energy = 1.34
	root.add_child(sun)
	var actor := MultiMeshInstance3D.new()
	var mm := MultiMesh.new()
	mm.mesh = preload("res://reef_current.gd").new("fenn")._fish()
	print("One fish ", mm.mesh.get_faces().size() / 3, " triangles")
	mm.transform_format = MultiMesh.TRANSFORM_3D
	mm.use_custom_data = true
	mm.use_colors = true
	mm.instance_count = 1
	mm.set_instance_transform(0, Transform3D.IDENTITY)
	mm.set_instance_color(0, Color.WHITE)
	actor.multimesh = mm
	# Freeze the school translation and bank. Keep the original swimming
	# deformation, surface lighting and pigments. TIME is advanced by hand.
	var code: String = preload("res://reef_current.gdshader").code
	var a := code.find("float wide =")
	var b := code.find("pigment = COLOR.rgb;")
	if a < 0 or b < a:
		push_error("School motion boundaries changed")
		quit(1)
		return
	var mat := ShaderMaterial.new()
	mat.shader = Shader.new()
	code = (code.left(a) + code.substr(b)).replace("TIME", "clock_sample")
	mat.shader.code = code.replace("void vertex()", "uniform float clock_sample;\nvoid vertex()")
	actor.material_override = mat
	root.add_child(actor)
	var aim := Vector3(-.064, .048, 0)
	for view in ["side", "gold", "turn", "above"]:
		var gold: bool = view == "gold"
		mm.set_instance_custom_data(0, Color(.1, 0, .89 if gold else .2, .56))
		camera.position = aim + Vector3(1.6 if view == "turn" else 0., 2. if view == "above" else 0., 2.)
		camera.look_at(aim)
		for frame in (6 if view == "above" else 1):
			mat.set_shader_parameter("clock_sample", float(frame) * .145)
			await process_frame
			await RenderingServer.frame_post_draw
			var image := root.get_texture().get_image()
			if image.save_png(out.path_join("%s-%d.png" % [view, frame])) != OK:
				quit(1)
				return
	quit(0)
