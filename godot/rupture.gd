extends MeshInstance3D

const SURFACE := preload("res://rupture.gdshader")
static var sheet: PlaneMesh


func release(hit: Dictionary, ground, reduced: bool) -> void:
	position = Vector3(hit.x, 0, hit.z)
	scale = Vector3(hit.radius, 1, hit.radius)
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	extra_cull_margin = 3.
	if not sheet:
		sheet = PlaneMesh.new()
		sheet.subdivide_width = 159
		# Four rows for the ground wave, ten for the breaking crest.
		sheet.subdivide_depth = 13
	mesh = sheet
	var paint := ShaderMaterial.new()
	paint.shader = SURFACE
	paint.set_shader_parameter("sea", hit.label == "surge")
	paint.set_shader_parameter("reduced", reduced)
	var bank: RefCounted = ground.grade(position)
	if bank:
		paint.set_shader_parameter("shelf", bank.parameters())
	material_override = paint
	var fade := create_tween()
	fade.tween_method(func(t: float): paint.set_shader_parameter("age", t), 0., 1., .62)
	fade.tween_callback(queue_free)
