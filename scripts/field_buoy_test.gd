extends SceneTree

const Resonance := preload("res://buoy_signal.gd")
var failed := false


func check(ok: bool, label: String) -> void:
	if not ok:
		failed = true
		push_error(label)


func _initialize() -> void:
	var first := Resonance.new()
	first.build(1)
	var previous := 1.
	for n in range(1, 4):
		var buoy := Resonance.new()
		buoy.build(n)
		check(buoy.pearl.mesh == first.pearl.mesh and buoy.ripple.mesh == first.ripple.mesh, "shared meshes")
		check(buoy.pearl.material_override != first.pearl.material_override, "individual tones")
		check(not buoy.ripple.visible and buoy.pearl.visible, "quiet buoy")
		buoy.pose(1., .6, false)
		var phase: Vector2 = buoy.ripple.material_override.get_shader_parameter("signal_phase")
		check(buoy.ripple.visible and phase.x == 1. and phase.y < previous, "pitch and resonance")
		previous = phase.y
		buoy.strike()
		buoy.pose(1., .6, false)
		check(buoy.pearl.material_override.get_shader_parameter("signal_phase") == Vector2.RIGHT, "repeat note")
		buoy.pose(1., 2.1, true)
		var quiet: Vector2 = buoy.ripple.material_override.get_shader_parameter("signal_phase")
		buoy.pose(1., 4.7, true)
		check(buoy.ripple.material_override.get_shader_parameter("signal_phase") == quiet, "reduced motion")
		buoy.pose(0., 4.8, false)
		check(not buoy.ripple.visible, "reset sequence")
		buoy.free()
	first.free()
	if not failed:
		print("Three reef notes, repeat strike, reduced motion and reset verified")
	quit(1 if failed else 0)
