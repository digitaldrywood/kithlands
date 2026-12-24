extends SceneTree

const ACTOR := preload("res://field_actor.gd")
const WING := preload("res://field_wing.gdshader")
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
			if surface and surface.shader in [HIDE, WING]:
				result.append(surface)
	return result


func _wing_trim() -> void:
	var plumage := {
		"brine_pack1": "428597", "rime_pack0": "7493bd", "tomb": "c291ef", "lock_moth": "aa85e6",
		"rime_boss": "c2dcfe", "vault_dusk": "", "vault_ash": "", "vault_nave": ""
	}
	for id in plumage:
		var actor := ACTOR.new()
		root.add_child(actor)
		var info := {
			"id": id, "kind": "bat", "livery": plumage[id], "x": 0., "z": 0.,
			"hp": 10, "cast": "", "name": id, "level": 1, "max_hp": 10
		}
		if id == "rime_boss":
			info.kind = id
			info.model = "bat"
		actor.spawn(info, true)
		actor.update(info, true, 1., null)
		var tips: Array[Node3D] = []
		for side in ["WingL", "WingR"]:
			var limb := actor.rig.find_child(side, true, false) as MeshInstance3D
			var count := 0
			var attached := true
			for part in limb.get_children():
				if not part.has_meta("regalia"):
					continue
				tips.append(part)
				for index in part.mesh.get_surface_count():
					var source := part.mesh.surface_get_material(index) as StandardMaterial3D
					if source.emission_enabled:
						continue
					count += 1
					var skin := part.get_active_material(index) as ShaderMaterial
					attached = (
						attached and skin != null and skin.shader == WING
						and skin.get_shader_parameter("wing") and skin.get_shader_parameter("focused")
					)
			_check(count > 0 and attached, "%s %s rigid decoration (%d surfaces)" % [id, side, count])
		actor.phase = 0.
		var low := INF
		var high := -INF
		var aligned := true
		var leading := 0.
		var trailing := 0.
		for tick in 60:
			actor._process(1. / 60.)
			for tip in tips:
				var wing := tip.get_parent_node_3d()
				aligned = aligned and tip.global_transform.is_equal_approx(wing.global_transform)
				var lag := float(wing.get_meta(&"wing_lag"))
				aligned = aligned and is_equal_approx(lag, tip.get_meta(&"wing_lag"))
				if wing.name == &"WingR":
					leading = maxf(leading, lag)
					trailing = minf(trailing, lag)
					aligned = aligned and is_equal_approx(-lag, actor.body.get_node("WingL").get_meta(&"wing_lag"))
					var lift := wing.global_basis.x.normalized().y
					low = minf(low, lift)
					high = maxf(high, lift)
		_check(leading > .25 and trailing < -.15, id + " missing wrist follow-through")
		_check(aligned and low < -.4 and high > .4, id + " wing trim failed across the flap")
		actor.loot_id = "test"
		actor._creature.fall(actor, .64)
		for tip in tips:
			_check(is_zero_approx(tip.get_meta(&"wing_lag")), id + " wrist lag persisted after landing")
		actor._creature.revive(actor.rig, actor._rest_scale)
		actor.phase = 0.
		actor._process(1. / 60.)
		_check(absf(tips[0].get_meta(&"wing_lag")) > .1, id + " wing stayed limp on return")
		actor._creature.revive(actor.rig, actor._rest_scale)
		for tip in tips:
			_check(is_zero_approx(tip.get_meta(&"wing_lag")), id + " wrist lag carried through revival")
		actor.free()


func _coats(folder: String) -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(860, 540)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	stage.add_child(camera)
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("283041"))
	for kind in ["wolf", "bat", "boss", "hare", "fox", "snowfox"]:
		var rig: Node3D
		if kind in ["hare", "fox", "snowfox"]:
			var verge := preload("res://hedgerow.gd").new()
			stage.add_child(verge)
			verge.set_process(false)
			var home: String = {"snowfox": "vara", "fox": "vale", "hare": "alden"}[kind]
			verge.populate(home, Vector2.ZERO, "Hare" if kind == "hare" else "Fox")
			rig = verge.trails[0].root
			rig.show()
			rig.transform = Transform3D.IDENTITY
		else:
			var actor := ACTOR.new()
			stage.add_child(actor)
			actor.spawn({"id": "one", "kind": kind, "x": 0., "z": 0.}, true)
			actor.set_process(false)
			actor.ring.hide()
			actor.rotation.y = 0.
			rig = actor.rig
		var bounds := AABB()
		var found := false
		for part: MeshInstance3D in rig.find_children("*", "MeshInstance3D", true, false):
			for i in part.mesh.get_surface_count():
				var skin := part.get_active_material(i) as ShaderMaterial
				var source := part.mesh.surface_get_material(i)
				var fur := source != null and source.resource_name == "Storm pelt"
				var bound := skin != null and skin.shader in [HIDE, WING] and bool(skin.get_shader_parameter("pelt"))
				_check(fur == bound, kind + " mismatched fur on " + str(part.name))
				if bound:
					_check(skin.get_shader_parameter("winter") == (kind == "snowfox"), kind + " winter coloring")
					_check(skin.get_shader_parameter("texture_field") == preload("res://surfaces/pelt.png"), kind + " wrong coat texture")
					var box := part.global_transform * part.get_aabb()
					bounds = bounds.merge(box) if found else box
					found = true
		_check(found, kind + " missing fur")
		if found and not folder.is_empty():
			camera.size = maxf(bounds.size.y, bounds.size.z * .64) * 1.31
			camera.position = bounds.get_center() + (Vector3(.8, .6, 4.) if kind in ["bat", "boss"] else Vector3(4., 1., 2.))
			camera.look_at(bounds.get_center())
			for view in ["body", "detail"]:
				await RenderingServer.frame_post_draw
				var path := folder.path_join(kind + "-" + view + ".png")
				_check(stage.get_texture().get_image().save_png(path) == OK, path)
				camera.size *= .45
		rig.get_parent().free()
	stage.free()


func _run() -> void:
	if "--coats" in OS.get_cmdline_user_args():
		await _coats(OS.get_environment("STUDIO_OUT"))
		quit(int(failed))
		return
	await _coats("")
	_wing_trim()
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
		var fur := false
		var grain := false
		var shell := false
		var heated := false
		var horn := false
		for skin in plain:
			if skin.get_shader_parameter("pelt"):
				fur = true
				_check(skin.get_shader_parameter("texture_field") == preload("res://surfaces/pelt.png"), kind + " missing fur relief")
			heated = heated or skin.get_shader_parameter("kiln_back")
			if skin.get_shader_parameter("shell"):
				_check(skin.get_shader_parameter("swell") == preload("res://surfaces/swell.png"), "missing current")
				_check(skin.get_shader_parameter("geology") == preload("res://surfaces/geology.png"), "missing caustics")
			shell = shell or skin.get_shader_parameter("shell")
			if skin.get_shader_parameter("kiln_horn"):
				horn = true
				_check(not skin.get_shader_parameter("newt"), kind + " scale relief on horn")
				_check(skin.get_shader_parameter("texture_field") == preload("res://surfaces/moraine.png"), kind + " horn grain")
			if skin.get_shader_parameter("newt"):
				grain = true
				_check(
					skin.get_shader_parameter("texture_field") == preload("res://surfaces/hide.png"),
					kind + " skin grain"
				)
		_check(horn == (kind == "kiln_newt"), kind + " polished horn")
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
		_check(fur == (kind in ["wolf", "bat", "boss"]), kind + " wrong pelt")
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
