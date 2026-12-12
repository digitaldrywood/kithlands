extends SceneTree
## Orthographic colors for the river's three local reflection planes.
## Render offline on Metal, from the mill already used by the game.

var stage := SubViewport.new()
var lens := Camera3D.new()
var mill: Node3D


func _initialize() -> void:
	call_deferred("_bake")


func _bake() -> void:
	stage.own_world_3d = true
	stage.transparent_bg = true
	stage.msaa_3d = Viewport.MSAA_4X
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	stage.add_child(lens)
	lens.projection = Camera3D.PROJECTION_ORTHOGONAL
	lens.near = .01
	lens.environment = Environment.new()
	mill = load("res://assets/mill.glb").instantiate()
	stage.add_child(mill)
	var timber := StandardMaterial3D.new()
	timber.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	timber.vertex_color_use_as_albedo = true
	timber.albedo_color = Color(1.32, 1.32, 1.32)
	for part in mill.find_children("*", "MeshInstance3D", true, false):
		part.visible = false
		part.material_override = timber
	var sheet := Image.create_empty(512, 256, false, Image.FORMAT_RGBA8)
	var wheel := mill.find_child("MillWheel", true, false) as MeshInstance3D
	var works := mill.find_child("MillWorks", true, false) as MeshInstance3D
	wheel.show()
	await _panel(sheet, Rect2i(0, 0, 256, 256), wheel.global_position, Vector3.LEFT, 3.2, 1.1)
	wheel.hide()
	works.show()
	# Clip the bridge and opposite bank when looking towards the mill.
	await _panel(sheet, Rect2i(256, 0, 256, 192), Vector3(1.75, 2.5, -4), Vector3.LEFT, 8., .18)
	# From downstream, take just the bridge fascia and its rail.
	await _panel(sheet, Rect2i(256, 192, 256, 64), Vector3(0, .35, 1.12), Vector3.BACK, 6., .45)
	sheet.fix_alpha_edges()
	var out := OS.get_environment("STUDIO_OUT")
	if out.is_empty():
		out = "res://surfaces"
	quit(sheet.save_png(out.path_join("millrace.png")))


func _panel(
	sheet: Image, rect: Rect2i, focus: Vector3, side: Vector3, width: float, offset: float
) -> void:
	stage.size = rect.size * 2
	lens.keep_aspect = Camera3D.KEEP_WIDTH
	lens.size = width
	lens.far = offset + (.9 if side == Vector3.BACK else width)
	lens.position = focus + side * offset
	lens.look_at(focus)
	for frame in 4:
		await RenderingServer.frame_post_draw
	var image := stage.get_texture().get_image()
	image.convert(Image.FORMAT_RGBA8)
	image.resize(rect.size.x, rect.size.y, Image.INTERPOLATE_LANCZOS)
	sheet.blit_rect(image, Rect2i(Vector2i.ZERO, rect.size), rect.position)
