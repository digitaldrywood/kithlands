extends SceneTree

const Expedition := preload("res://expedition.gd")
const Focus := preload("res://battle_focus.gd")


class WaveHud:
	const BAR := preload("res://field_action_bar.gd")
	const GOLD := Color.GOLD
	const BRASS := Color.BROWN
	var target := Button.new()
	var foe := {}
	var info := {"step_limit": .25, "reinforcements": {"cast": "Wave 2 of 3", "duration": 2.5, "remaining": 2.5}}
	var age := 0.
	var label := ""
	var fraction := 0.

	func _box(_area, _edge) -> void:
		pass

	func _text(_area, text, _size, _tint) -> void:
		label = text

	func _bar(_area, left, duration, _tint) -> void:
		fraction = left / duration


func _initialize() -> void:
	var hud := WaveHud.new()
	var link := Expedition.Link.new()
	link.initialized = true
	link.set_process(true)
	var markers: Array[MeshInstance3D] = []
	for i in 3:
		var marker := MeshInstance3D.new()
		var paint := ShaderMaterial.new()
		paint.shader = preload("res://danger.gdshader")
		paint.set_shader_parameter("charge", .15)
		marker.material_override = paint
		marker.visible = i < 2
		markers.append(marker)
	var wave: Dictionary = hud.info.reinforcements
	_check(hud, markers, " in 2.5 s", 0.)
	hud.age = link.frame_age(hud.info, hud.age, .12)
	_check(hud, markers, " in 2.4 s", .048)
	hud.age = link.frame_age(hud.info, hud.age, 4.)
	_check(hud, markers, " in 2.3 s", .1)
	link.menu_open = true
	hud.age = link.frame_age(hud.info, hud.age, 1.)
	_check(hud, markers, " in 2.5 s", 0.)
	link.menu_open = false
	link.intent.resume_menu = true
	hud.age = link.frame_age(hud.info, hud.age, 1.)
	_check(hud, markers, " in 2.5 s", 0.)
	link.intent.clear()
	wave.remaining = .2
	hud.age = link.frame_age(hud.info, hud.age, .16)
	_check(hud, markers, " in 0.1 s", .984)
	Expedition._charge_wave(markers, wave, hud.age, true)
	assert(is_equal_approx(markers[0].material_override.get_shader_parameter("charge"), .5))
	hud.age = link.frame_age(hud.info, hud.age, 1.)
	_check(hud, markers, "", 1.)
	assert(wave.remaining == .2)
	for marker in markers:
		marker.free()
	link.free()
	hud.target.free()
	print("Reinforcement countdown and entry markers passed")
	quit()


func _check(hud: WaveHud, markers: Array[MeshInstance3D], suffix: String, charge: float) -> void:
	Focus._draw_target(hud, Rect2(), Rect2())
	assert(hud.label == "Wave 2 of 3   ·   Incoming" + suffix)
	assert(is_equal_approx(hud.fraction, 1. - charge))
	Expedition._charge_wave(markers, hud.info.reinforcements, hud.age, false)
	for marker in markers:
		var shown: float = marker.material_override.get_shader_parameter("charge")
		assert(is_equal_approx(shown, charge if marker.visible else .15))
