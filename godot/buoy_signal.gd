extends Node3D

const Finish := preload("res://buoy_signal.gdshader")
const HUES := [Color("78ffed"), Color("92d5ff"), Color("d6adff")]
static var _shell: ArrayMesh
static var _wave: PlaneMesh
var pearl := MeshInstance3D.new()
var ripple := MeshInstance3D.new()
var _pitch := 0.
var _clock := 0.
var _onset := 0.


func build(n: int) -> void:
	if not _shell:
		var globe := SphereMesh.new()
		globe.radius = .500
		globe.height = 1.446
		globe.radial_segments = 32
		globe.rings = 18
		var band := CylinderMesh.new()
		band.top_radius = .596
		band.bottom_radius = .596
		band.height = .156
		band.radial_segments = 42
		band.cap_top = false
		band.cap_bottom = false
		var surface := SurfaceTool.new()
		surface.begin(Mesh.PRIMITIVE_TRIANGLES)
		surface.append_from(globe, 0, Transform3D.IDENTITY)
		surface.append_from(band, 0, Transform3D.IDENTITY)
		_shell = surface.commit()
		_wave = PlaneMesh.new()
		_wave.size = Vector2.ONE * 2.88
	pearl.mesh = _shell
	ripple.mesh = _wave
	_pitch = 1.23 - n * .16
	for part in [pearl, ripple]:
		var finish := ShaderMaterial.new()
		finish.shader = Finish
		finish.set_shader_parameter("hue", HUES[n - 1])
		finish.set_shader_parameter("wave", part == ripple)
		part.material_override = finish
		part.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		part.visibility_range_end = 32.
		add_child(part)
	pose(0., 0., true)


func strike() -> void:
	_onset = _clock


func pose(t: float, clock: float, still: bool) -> void:
	_clock = clock
	var phase := .35 if still else fposmod((clock - _onset) * _pitch, 1.)
	ripple.visible = t > .001
	for part in [pearl, ripple]:
		if part.visible:
			part.material_override.set_shader_parameter("signal_phase", Vector2(t, phase))
