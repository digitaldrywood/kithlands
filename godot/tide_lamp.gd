extends Node3D

const Carving := preload("res://wild_carving.gd")
var glass := ShaderMaterial.new()
var spill := OmniLight3D.new()
var halo := MeshInstance3D.new()
var pool := MeshInstance3D.new()
var projection := ShaderMaterial.new()


func build(n: int, bank: RefCounted) -> void:
	var lamp := get_parent() as MeshInstance3D
	var form := Carving.new("Tide lamp " + str(n))
	for height: float in [-.28, .23]:
		var radius := .33 if height < 0 else .25
		for i in 20:
			var a := Vector3.BACK.rotated(Vector3.UP, TAU * i / 20.)
			var b := Vector3.BACK.rotated(Vector3.UP, TAU * (i + 1) / 20.)
			var h := Vector3.UP * height
			form.beam(a * radius + h, b * radius + h, .021, "d09147", .021, 5)
			if i % 4 == 0:
				form.beam(a * radius + h, a * (radius + .034) + h, .038, "f4bc6f", .027, 6)
	for i in n:
		var x := .12 * (i - (n - 1) * .5)
		var y := -.79 - .08 * sin(PI * (i + 1.) / (n + 1.))
		form.beam(Vector3(x, -.41, 0), Vector3(x, y, 0), .012, "b1804a", .012, 5)
		form.beam(Vector3(x, y, 0), Vector3(x, y - .11, 0), .019, "479881", .05, 6)
		form.beam(Vector3(x, y - .11, 0), Vector3(x, y - .18, 0), .05, "e0a357", .008, 6)
	var metal := MeshInstance3D.new()
	metal.mesh = form.finish()
	metal.material_override = lamp.material_override
	metal.visibility_range_end = lamp.visibility_range_end
	add_child(metal)
	glass.shader = preload("res://tide_lamp.gdshader")
	lamp.material_override = glass
	spill.position.z = .46
	spill.light_color = Color("ffae51")
	spill.omni_range = 4.9
	spill.omni_attenuation = 1.18
	spill.distance_fade_enabled = true
	spill.distance_fade_begin = 22.
	spill.distance_fade_length = 6.
	add_child(spill)
	var glow := GradientTexture2D.new()
	glow.gradient = Gradient.new()
	glow.gradient.offsets = PackedFloat32Array([0., .24, .55, 1.])
	glow.gradient.colors = PackedColorArray([Color("fff6b6"), Color("ffb33d70"), Color("ff712321"), Color("fc511000")])
	glow.fill = GradientTexture2D.FILL_RADIAL
	glow.fill_from = Vector2(.5, .5)
	glow.fill_to = Vector2(1., .5)
	var haze := StandardMaterial3D.new()
	haze.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	haze.billboard_mode = BaseMaterial3D.BILLBOARD_ENABLED
	haze.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	haze.blend_mode = BaseMaterial3D.BLEND_MODE_ADD
	haze.albedo_texture = glow
	var plane := QuadMesh.new()
	plane.size = Vector2(2.52, 2.52)
	plane.center_offset.z = .33
	halo.mesh = plane
	halo.material_override = haze
	halo.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	halo.visibility_range_end = lamp.visibility_range_end
	add_child(halo)
	var stone := PlaneMesh.new()
	stone.size = Vector2.ONE * 6.6
	stone.subdivide_width = 9
	stone.subdivide_depth = 9
	projection.shader = preload("res://tide_pool.gdshader")
	projection.set_shader_parameter(&"shelf", bank.parameters() if bank else Vector4.ZERO)
	pool.mesh = stone
	pool.material_override = projection
	pool.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	pool.visibility_range_end = lamp.visibility_range_end
	pool.extra_cull_margin = .36
	lamp.get_parent().add_child(pool)


func pose(t: float, phase: float, still: bool) -> void:
	var energy := t if still else t * (.95 + .04 * sin(phase * 6.7) + .047 * sin(phase * 11.))
	glass.set_shader_parameter(&"flame", energy)
	spill.visible = t > .01
	spill.light_energy = 4.6 * energy
	halo.visible = spill.visible
	pool.visible = spill.visible
	if halo.visible:
		projection.set_shader_parameter(&"brightness", energy)
		(halo.material_override as StandardMaterial3D).albedo_color.a = minf(1., energy)
