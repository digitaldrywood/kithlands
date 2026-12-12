extends SceneTree

const ACTOR := preload("res://field_actor.gd")
const HIDE := preload("res://field_hide.gdshader")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, reason: String) -> void:
	if not ok:
		push_error(reason)
		failed = true


func _skins(actor: ACTOR) -> Array:
	var result := []
	for part: MeshInstance3D in actor.rig.find_children("*", "MeshInstance3D", true, false):
		for i in part.get_surface_override_material_count():
			var surface := part.get_surface_override_material(i) as ShaderMaterial
			if surface and surface.shader == HIDE:
				result.append(surface)
	return result


func _run() -> void:
	for kind in ["wolf", "bat", "kiln_newt"]:
		var info := {
			"id": "one",
			"name": "Trial",
			"kind": kind,
			"x": 0.,
			"z": 0.,
			"hp": 10,
			"max_hp": 10,
			"level": 1,
			"cast": ""
		}
		var other := info.duplicate()
		other.id = "two"
		var first := ACTOR.new()
		var second := ACTOR.new()
		root.add_child(first)
		root.add_child(second)
		first.spawn(info, true)
		second.spawn(other, true)
		var plain := _skins(first)
		_check(not plain.is_empty() and plain == _skins(second), kind + " shared base")
		first.update(info, true, 1., null)
		var lit := _skins(first)
		_check(
			first.ring.visible and lit != plain and lit.size() == plain.size(), kind + " selected"
		)
		for skin in lit:
			_check(skin.get_shader_parameter("focused") == true, kind + " focus")
		_check(_skins(second) == plain, kind + " untouched neighbor")
		first.update(info, false, 1., null)
		_check(not first.ring.visible and _skins(first) == plain, kind + " deselected")
		second.update(other, true, 1., null)
		_check(_skins(second) == lit, kind + " reused materials")
		second.update(other, true, 35., null)
		_check(not second.visible and _skins(second) == plain, kind + " culled")
		second.update(other, true, 1., null)
		other.hp = 0
		second.update(other, true, 1., null)
		_check(not second.ring.visible and _skins(second) == plain, kind + " defeated")
		first.free()
		second.free()
	if not failed:
		print("Selection isolation, sharing and removal passed")
	quit(int(failed))
