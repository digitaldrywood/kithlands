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
	for kind in ["wolf", "bat", "goblin", "slime", "kiln_newt", "reef_mantis", "archivist", "boss"]:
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
		for skin in plain:
			_check(not skin.get_shader_parameter("towering"), kind + " normal sightline")
		if kind in ["archivist", "boss"]:
			var giant := ACTOR.new()
			root.add_child(giant)
			var scaled := info.duplicate()
			scaled.id = "giant"
			scaled.model = kind
			giant.spawn(scaled, true)
			giant.update(scaled, true, 1., null)
			var finishes := _skins(giant)
			_check(not finishes.is_empty(), kind + " large materials")
			for skin in finishes:
				_check(skin.get_shader_parameter("towering"), kind + " large sightline")
			giant.free()
		var grain := false
		var shell := false
		var heated := false
		for skin in plain:
			heated = heated or skin.get_shader_parameter("kiln_back")
			if skin.get_shader_parameter("shell"):
				_check(skin.get_shader_parameter("swell") == preload("res://surfaces/swell.png"), "missing current")
				_check(skin.get_shader_parameter("geology") == preload("res://surfaces/geology.png"), "missing caustics")
			shell = shell or skin.get_shader_parameter("shell")
			if skin.get_shader_parameter("newt"):
				grain = true
				_check(
					skin.get_shader_parameter("texture_field") == preload("res://surfaces/hide.png"),
					kind + " skin grain"
				)
		_check(heated == (kind == "kiln_newt"), kind + " dorsal seams")
		_check(grain == (kind == "kiln_newt"), kind + " newt skin")
		_check(shell == (kind == "reef_mantis"), kind + " shell")
		if shell:
			for side in ["LensL", "LensR"]:
				var lens := first.rig.find_child(side, true, false) as MeshInstance3D
				var checked := 0
				for index in lens.mesh.get_surface_count():
					var eye := lens.get_active_material(index)
					if eye is ShaderMaterial:
						_check(not eye.get_shader_parameter("shell"), side + " shell on eye")
						checked += 1
					else:
						_check(eye.emission_enabled, side + " missing glint")
				_check(checked > 0, side + " missing lens")
		first.update(info, true, 1., null)
		var lit := _skins(first)
		_check(
			first.ring.visible and lit != plain and lit.size() == plain.size(), kind + " selected"
		)
		for skin in lit:
			_check(skin.get_shader_parameter("focused") == true, kind + " focus")
		if kind == "bat":
			var wings := 0
			for side in ["WingL", "WingR"]:
				var limb := first.rig.find_child(side, true, false) as MeshInstance3D
				for index in limb.mesh.get_surface_count():
					var skin := limb.get_active_material(index) as ShaderMaterial
					if skin and skin.get_shader_parameter("silk"):
						_check(skin.get_shader_parameter("wing"), side + " membrane")
						var colors: PackedColorArray = limb.mesh.surface_get_arrays(index)[Mesh.ARRAY_COLOR]
						var minimum := 1.
						var maximum := 0.
						for tint in colors:
							minimum = minf(minimum, tint.r)
							maximum = maxf(maximum, tint.r)
						_check(minimum <= .06 and maximum >= .28, side + " wing contrast")
						wings += 1
			_check(wings == 2, "selected wing membranes")
		_check(_skins(second) == plain, kind + " untouched neighbor")
		first.update(info, false, 1., null)
		_check(not first.ring.visible and _skins(first) == plain, kind + " deselected")
		second.update(other, true, 1., null)
		_check(_skins(second) == lit, kind + " reused materials")
		second.update(other, true, 35., null)
		_check(second.visible and second.ring.visible and _skins(second) == lit, kind + " distant target")
		second.update(other, false, 35., null)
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
