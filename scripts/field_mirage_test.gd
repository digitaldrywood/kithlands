extends SceneTree

var stage := SubViewport.new()
var output := OS.get_environment("STUDIO_OUT")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _panel(z: float, color: Color) -> MeshInstance3D:
	var node := MeshInstance3D.new()
	var mesh := QuadMesh.new()
	mesh.size = Vector2(.42, 4.)
	node.mesh = mesh
	node.position.z = z
	var paint := StandardMaterial3D.new()
	paint.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	paint.albedo_color = color
	node.material_override = paint
	stage.add_child(node)
	return node


func _frame(label: String) -> Image:
	await process_frame
	await RenderingServer.frame_post_draw
	var image := stage.get_texture().get_image()
	if output and image.save_png(output.path_join(label + ".png")) != OK:
		failed = true
	return image


func _run() -> void:
	stage.size = Vector2i(320, 320)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	camera.environment = Environment.new()
	camera.environment.background_mode = Environment.BG_COLOR
	camera.environment.background_color = Color.BLACK
	camera.position.z = 4.
	stage.add_child(camera)
	var front := _panel(1., Color.RED)
	var back := _panel(-1., Color.BLUE)
	back.position.x = 1.25
	var sheet := _panel(0., Color.WHITE)
	var quad := QuadMesh.new()
	quad.size = Vector2(8., 8.)
	var data := quad.surface_get_arrays(0)
	var uv: PackedVector2Array = data[Mesh.ARRAY_TEX_UV]
	uv.fill(Vector2(0., -1.))
	data[Mesh.ARRAY_TEX_UV] = uv
	var mesh := ArrayMesh.new()
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
	sheet.mesh = mesh
	var paint := ShaderMaterial.new()
	paint.shader = preload("res://caldera_air.gdshader")
	var noise := Image.create(4, 4, false, Image.FORMAT_RGB8)
	sheet.material_override = paint
	for sign_x in [-1., -.58, .58, 1.]:
		noise.fill(Color.WHITE * (.5 + .5 * sign_x))
		paint.set_shader_parameter("grain", ImageTexture.create_from_image(noise))
		for step in 5:
			front.position.x = -.8 + step * .3
			var tag := "%d-%d" % [roundi(100. * sign_x), step]
			sheet.hide()
			var reference := await _frame(tag + "-reference")
			sheet.show()
			var result := await _frame(tag + "-heat")
			var covered := 0
			var bleed := 0
			var bent := 0
			for y in range(80, 240):
				for x in range(10, 310):
					var base := reference.get_pixel(x, y)
					var hot := result.get_pixel(x, y)
					if base.r > .8:
						covered += 1
					if absf(hot.r - base.r) > .12:
						bleed += 1
					if absf(hot.b - base.b) > .12:
						bent += 1
			print(tag, " foreground copies ", bleed, " background shift ", bent)
			if covered < 2400 or bleed > 0 or bent < 320:
				failed = true
	if failed:
		push_error("Heat must bend the background without sampling the foreground")
	quit(int(failed))
