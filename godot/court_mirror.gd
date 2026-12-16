extends Node3D

const FACE := preload("res://court_mirror.gdshader")
const Carving := preload("res://wild_carving.gd")
var glass := ShaderMaterial.new()
var reflected := OmniLight3D.new()
var last := -1.


func build(n: int) -> void:
	var pivot := get_parent() as MeshInstance3D
	var frame := Carving.new("sun dial " + str(n))
	var circles := SurfaceTool.new()
	circles.begin(Mesh.PRIMITIVE_TRIANGLES)
	for i in 48:
		var a := TAU * i / 48.
		var b := TAU * (i + 1) / 48.
		var radial := Vector3(cos(a), sin(a), 0.)
		var other := Vector3(cos(b), sin(b), 0.)
		for side: float in [-1., 1.]:
			var base := Vector3.BACK * (.112 if side > 0. else -.127)
			for v: Vector3 in [Vector3.ZERO, radial, other]:
				circles.set_uv(Vector2(v.x, v.y))
				circles.set_uv2(Vector2(side, 0.))
				var bulge := .076 if side > 0. and v == Vector3.ZERO else 0.
				circles.add_vertex(base + v * .697 + Vector3.BACK * bulge)
			frame.beam(base + radial * .702, base + other * .702, .019, "d2a868", .019, 5)
			if i % 3 == 0:
				frame.beam(base + radial * .71, base + radial * .814, .022, "825238", .008, 5)
		if i % 6 == 0:
			var pin := radial * .756
			frame.beam(pin - Vector3.BACK * .18, pin + Vector3.BACK * .148, .036, "e5bc6c", .032, 7)
	glass.shader = FACE
	glass.set_shader_parameter(&"hour", float(n - 2))
	var pane := circles.commit()
	for part: Mesh in [pane, frame.finish()]:
		var surface := MeshInstance3D.new()
		surface.mesh = part
		surface.material_override = glass if part == pane else pivot.material_override
		surface.visibility_range_end = pivot.visibility_range_end
		surface.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		add_child(surface)
	pivot.get_parent().add_child(reflected)
	reflected.position = Vector3(0., 1.75, .86)
	reflected.light_color = Color(["ffb269", "ffedbe", "ff996f"][n - 1])
	reflected.omni_range = 5.1
	reflected.omni_attenuation = 1.5
	reflected.distance_fade_enabled = true
	reflected.distance_fade_begin = 19.
	reflected.distance_fade_length = 7.
	pose(0.)


func pose(amount: float) -> void:
	if amount == last:
		return
	last = amount
	var direct := smoothstep(.62, 1., amount)
	glass.set_shader_parameter(&"sunlight", direct)
	reflected.visible = direct > 0.
	reflected.light_energy = direct * 3.1
