extends SceneTree
## Check actor reuse, disappearing effects and the reduced motion option.
const Aura := preload("res://signature_aura.gd")


class Subject extends Node3D:
	var down := false
	var signature: MeshInstance3D
	var anchor_height := 2.36


func _initialize() -> void:
	var hero := Subject.new()
	Aura.sync(hero, {}, false)
	assert(hero.signature == null)
	Aura.sync(hero, {"quickstep": 2., "intercede": 3.}, false)
	var cue = hero.signature
	assert(cue.visible and cue.is_processing())
	assert(cue.material_override.get_shader_parameter("remaining") == Vector3(3., 2., 0.))
	cue._process(.5)
	assert(cue.material_override.get_shader_parameter("phase") > 0.)
	Aura.sync(hero, {"quickstep": 1.}, true)
	assert(hero.signature == cue and cue.visible and not cue.is_processing())
	assert(cue.material_override.get_shader_parameter("phase") == 0.)
	Aura.sync(hero, {}, false)
	assert(not cue.visible and not cue.is_processing())
	Aura.sync(hero, {"lockdown": 1.}, false)
	assert(hero.signature == cue and cue.visible)
	hero.down = true
	Aura.sync(hero, {"lockdown": 1.}, false)
	assert(not cue.visible and not cue.is_processing())
	hero.free()
	print("Signature lifecycle passed")
	quit()
