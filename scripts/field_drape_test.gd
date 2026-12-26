extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_drape_test.gd"
const ACTOR := preload("res://field_actor.gd")
const DRAPE := preload("res://field_drape.gd")
const CAREERS := preload("field_career_data.gd")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, issue: String) -> void:
	if not ok:
		push_error(issue)
		failed = true


func _exercise(id: String, code: String) -> void:
	var hero := ACTOR.new()
	root.add_child(hero)
	hero.set_process(false)
	hero.spawn({"hero_id": id, "id": "0", "x": 0., "z": 0., "appearance": code}, false)
	hero.rotation.y = 0.
	var cloth: RefCounted = hero._drape
	var mantle: MeshInstance3D = cloth._mantle
	var stock := mantle.mesh
	if id in ["oren","kest","fenn"]:
		check(cloth._coat.is_empty(), id + " treated fan as fabric")
	else:
		check(cloth._coat.size() == stock.get_surface_count(), id + " missing lining")
		var bounds := stock.get_aabb()
		for mat in cloth._coat:
			var drop: Vector2 = mat.get_shader_parameter("drop")
			check(absf((drop.x - bounds.position.y)*drop.y - 1.) < .001, id + " short hem")
			check(absf((drop.x - bounds.end.y)*drop.y) < .001, id + " shifted yoke")
	var cape := mantle.get_node("FittedCloak") as MeshInstance3D
	var item := {"slot":"cloak", "equipped":true, "set_name":"Weirguard", "role":"Tank", "rarity":"rare"}
	hero.attire.refresh([item],"Tank")
	cloth.advance(.03,.8)
	check(mantle.mesh == null and cape.visible and cape.mesh != null, id + " cloak swap")
	check(cloth._cape.get_shader_parameter("draft").z > 0., id + " rigid fitted hem")
	hero.attire.refresh([],"Tank")
	cloth.advance(.03,0.)
	check(mantle.mesh == stock and not cape.visible, id + " lost original")
	for i in cloth._coat.size():
		check(mantle.get_surface_override_material(i) == cloth._coat[i], id + " lost material")
	DRAPE.climate(root, "alden", "Rain", false)
	for i in 90:
		cloth.advance(1. / 60., 0.)
	check(cloth._air.x > .01 and cloth.hem.x > .004, id + " missing wind")
	check(cloth._braid != null, id + " missing tresses")
	var torque: float = cloth._air.x
	hero.rotation.y = PI
	for i in 120:
		cloth.advance(1. / 60., 0.)
	check(cloth._air.x * torque < 0., id + " wind rotated with actor")
	check(cloth._braid.get_shader_parameter("follow").x < 0., id + " no tip motion")
	DRAPE.climate(root, "alden", "Rain", true)
	for i in 120:
		cloth.advance(1. / 60., 0.)
	check(cloth._air.length() < .001 and cloth.hem.length() < .001, id + " wind indoors")
	for i in 9:
		hero.rotation.y += .095
		cloth.advance(1. / 60., 1., 1.)
	check(
		cloth._swing.z > cloth._tail.z and cloth._tips.z > cloth._tail.z,
		id + " no trailing edge delay"
	)
	hero.rotation.y += PI
	cloth.advance(.6, 0., 0.)
	for i in 90:
		cloth.advance(1. / 30., 0., 0.)
	check(cloth._tail.length() < .005 and cloth._tips.length() < .005, id + " did not settle")
	hero.free()


# A whole-cap transform leaves exposed scalp. Compare the actual rendered
# geometry across drafts, including ancestry-specific feathers and antlers.
func _hairline(id: String) -> void:
	var original: Mesh
	for style in [0, 1, 2]:
		var hero := ACTOR.new()
		root.add_child(hero)
		hero.spawn(
			{"hero_id": id, "id": "0", "x": 0., "z": 0., "appearance": "000%d00" % style}, false
		)
		var surface: Mesh = hero.rig.find_child("Cowl", true, false).mesh
		var brow: float = preload("res://headwear.gd").FIT[hero.kind].x
		hero.free()
		if style == 0:
			original = surface
			continue
		var root_drift := 0.
		var crown_travel := 0.
		for i in original.get_surface_count():
			var rest: PackedVector3Array = original.surface_get_arrays(i)[Mesh.ARRAY_VERTEX]
			var shaped: PackedVector3Array = surface.surface_get_arrays(i)[Mesh.ARRAY_VERTEX]
			check(rest.size() == shaped.size(), id + " missing crest vertices")
			for j in mini(rest.size(), shaped.size()):
				var drift := rest[j].distance_to(shaped[j])
				if rest[j].y <= brow + .021:
					root_drift = maxf(root_drift, drift)
				else:
					crown_travel = maxf(crown_travel, drift)
		check(root_drift < .001, "%s style %d moved the hairline by %.4f" % [id, style, root_drift])
		check(crown_travel > .008, "%s style %d unchanged crest" % [id, style])


func _travel(id: String, fitted: bool) -> void:
	var hero := ACTOR.new()
	root.add_child(hero)
	hero.set_process(false)
	var info := {"hero_id": id, "id": "0", "x": 0., "z": 0., "hp": 100, "status": ""}
	hero.spawn(info, false)
	hero.rotation.y = .93
	if fitted:
		hero.attire.refresh([{"slot":"cloak", "equipped":true, "set_name":"Weirguard", "role":"Tank", "rarity":"rare"}], "Tank")
	var cloth: RefCounted = hero._drape
	var cape: ShaderMaterial = cloth._cape if fitted else cloth._coat[0]
	var locks := PackedVector3Array()
	var pulls := PackedVector3Array()
	var angles := PackedFloat32Array()
	var facing := hero.basis.z
	for axis in [Vector3.RIGHT, Vector3.LEFT, Vector3.BACK, Vector3.FORWARD, Vector3.ZERO]:
		var step: Vector3 = hero.basis * axis * .25
		var pitch := 0.
		for tick in 72:
			if tick % 4 == 0:
				info.x += step.x
				info.z += step.z
				hero.update(info, false, 0., hero.position + facing * 8.)
			hero._process(1. / 60.)
			if tick >= 48:
				var pose: Transform3D = hero.bones.get_bone_global_pose(hero.bones._ids.Mantle)
				var down: Vector3 = -(hero.bones.global_basis * pose.basis.y).normalized()
				pitch += atan2(-down.dot(facing), -down.y) / 24.
		angles.append(pitch)
		var pull: Vector3 = cape.get_shader_parameter("trailing")
		pulls.append(pull)
		locks.append(cloth._hair.get_shader_parameter("ends"))
		check(hero.basis.z.dot(facing) > .99, id + " turned during strafe")
		check(cloth.hem.distance_to(pull) < .12, id + " skirt and cloak pulled apart")
	print(id, " mantle pitch ", angles, " cloak drafts ", pulls)
	check(locks[0].x < -.24 and locks[1].x > .24, id + " hair ignored opposite strafes")
	check(locks[2].z > .55 and locks[3].z < .3, id + " hair streamed backward while reversing")
	check(locks[4].length() < .04, id + " hair stayed loaded after stopping")
	check(angles[3] < angles[2] - .04, id + " reversing raised the mantle")
	check(pulls[0].x < -.25 and pulls[1].x > .25, id + " cloak ignored opposite strafes")
	check(pulls[2].z > .65 and pulls[3].z < .25, id + " cloak streamed backward while reversing")
	check(pulls[4].length() < .03, id + " cloak stayed loaded after stopping")
	hero.free()


func _robe(hero: Node3D, label: String) -> Vector2:
	hero.attire._process(0.)
	var hem = hero.attire._hem
	var lining: ShaderMaterial = hem._coat.get_active_material(0)
	var lift: Vector2 = lining.get_shader_parameter("robe_lift")
	for mat in hem._surfaces:
		check(lift.is_equal_approx(mat.get_shader_parameter("robe_lift")), label + " separated apron from lining")
	return lift


func _robe_route(card: Dictionary, profile: Dictionary, model: String, fitted: bool, hz: int) -> void:
	var hero := ACTOR.new()
	root.add_child(hero)
	hero.set_process(false)
	var state := {"hero_id": card.id, "id": "0", "x": 0., "z": 0., "hp": 100}
	hero.spawn(state, false)
	card = card.duplicate()
	card.hero_id = card.id
	card.starter_armor = card.get("starter_armor", card.armor_type)
	hero.attire.refresh(CAREERS.fitted(card) if fitted else [], card.role, card.title, card)
	var label := "%s %d Hz fitted=%s" % [card.id, hz, fitted]
	if fitted:
		var apron: MeshInstance3D = hero.attire._body.get_node("FittedLegs")
		check(apron.is_visible_in_tree() and apron.material_override in hero.attire._hem._surfaces, label + " missing apron")
	var last := Vector2.ZERO
	var peak := 0.
	var dt := 1. / hz
	for mode in ["standing", "running", "reduced", "mount", "mounted jump", "mounted reduced", "dismount"]:
		var highest := Vector2.ZERO
		for tick in range(-int(.5 * hz), 2 * hz):
			if tick == 0:
				if mode in ["mount", "dismount"]:
					hero.set_mount(model if mode == "mount" else "", true)
				else:
					check(hero.jump(profile, mode.ends_with("reduced")), label + " refused " + mode)
			if mode == "running" and tick % int(hz * .1) == 0:
				state.z += .42
				hero.update(state, false, 0., null)
			hero._process(dt)
			var lift := _robe(hero, label)
			var delta := (lift - last).abs()
			peak = maxf(peak, maxf(delta.x, delta.y) * hz)
			last = lift
			highest = highest.max(lift)
			if mode.begins_with("mounted"):
				check(lift.x > .22 and lift.x == lift.y, label + " lost stirrup clearance")
		if mode in ["standing", "running", "reduced"]:
			var lead := highest.x if card.id == "mira" else highest.y
			var trail := highest.y if card.id == "mira" else highest.x
			check(lead > trail + .03, label + " lost leading knee in " + mode)
			var correct := (lead > .07 and lead < .11) if mode == "reduced" else lead > .18
			check(correct, label + " incorrect " + mode + " lift")
		if mode.begins_with("mounted"):
			var amount := .44 if mode == "mounted reduced" else 1.
			check(absf(highest.x - (.245 + .068 * amount)) < .003, label + " missing descent lift")
			check(is_equal_approx(last.x, .245), label + " retained mounted lift")
		elif mode != "mount":
			check(last.is_zero_approx(), label + " retained lift after " + mode)
	check(peak < 2.2, label + " robe snapped at %.3f m/s" % peak)
	print(label, " robe lift peak %.3f m/s" % peak)
	hero.free()


func _saddle_study(card: Dictionary, profile: Dictionary, model: String) -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(460, 440)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.size = 1.75
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("283647"))
	var hero := ACTOR.new()
	stage.add_child(hero)
	hero.set_process(false)
	hero.spawn({"hero_id": card.id, "id": "0", "x": 0., "z": 0., "hp": 100}, false)
	hero.rotation.y = 0.
	card = card.duplicate()
	card.hero_id = card.id
	card.starter_armor = card.get("starter_armor", card.armor_type)
	hero.attire.refresh(CAREERS.fitted(card) if card.id == "mira" else [], card.role, card.title, card)
	hero.set_mount(model)
	var shots := [-.02, .47, .95, 1.12]
	for tick in range(-60, 120):
		if tick == 0:
			check(hero.jump(profile, false), card.id + " refused saddle study")
		hero._process(1. / 60.)
		if tick < 0 or not hero.jumping or hero.bones.leap.flight < shots.front():
			continue
		var lift := _robe(hero, card.id)
		var focus: Vector3 = hero.mount._saddle.global_position + Vector3.UP * .18
		camera.position = focus + Vector3(3., .6, 2.)
		camera.look_at(focus)
		await RenderingServer.frame_post_draw
		var path := OS.get_environment("STUDIO_OUT").path_join("%s-%d.png" % [card.id, 4 - shots.size()])
		check(stage.get_texture().get_image().save_png(path) == OK, path)
		print(card.id, " flight ", shots.pop_front(), " lift ", lift)
		if shots.is_empty():
			break
	check(shots.is_empty(), card.id + " missing saddle frames")
	stage.free()


func _armor_study(card: Dictionary, profile: Dictionary, capture: bool, hz: int) -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(460, 440)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.size = 1.26
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("283647"))
	var hero := ACTOR.new()
	stage.add_child(hero)
	hero.set_process(false)
	hero.spawn({"hero_id": card.id, "id": "0", "x": 0., "z": 0., "hp": 100}, false)
	hero.rotation.y = 0.
	card = card.duplicate()
	card.hero_id = card.id
	card.starter_armor = card.armor_type
	hero.attire.refresh([], card.role, card.title, card)
	var hem = hero.attire._hem
	check(hem.articulated and not hem._surfaces.is_empty(), card.id + " expected articulated armor")
	var faces: PackedVector3Array = hem._coat.mesh.get_faces()
	var closed := 0
	for i in range(0, faces.size(), 3):
		if absf(faces[i].y - .626) < .001 and absf(faces[i+1].y - .626) < .001 and absf(faces[i+2].y - .626) < .001:
			closed += 1
	check(card.armor_type != "Mail" or closed == 0, card.id + " solid mail base")
	var peak := 0.
	var raised := 0.
	for tick in range(-hz, hz):
		if tick % roundi(hz * .1) == 0:
			hero._stride.sample()
			hero.goal.z += .46
		if tick == 0:
			check(hero.jump(profile, false), card.id + " refused jump")
		hero._process(1. / hz)
		hero.attire._process(1. / hz)
		if tick < 0:
			continue
		var fold: Vector2 = hem._surfaces[0].get_shader_parameter("armor_fold")
		for material in hem._surfaces:
			check(fold.is_equal_approx(material.get_shader_parameter("armor_fold")), card.id + " detached trim")
		var inv: Transform3D = (hero.bones.get_bone_global_pose(hem._trunk) * hem._coat.transform).affine_inverse()
		for bone in [hem._left, hem._right]:
			var joint: Vector3 = inv * hero.bones.get_bone_global_pose(bone).origin
			peak = maxf(peak, joint.y)
		raised = maxf(raised, maxf(fold.x, fold.y))
		if not capture or tick not in [0, 9, 14, 18, 23, 27, 32, 36, 43, 45, 51, 54]:
			continue
		var focus: Vector3 = hem._coat.to_global(Vector3(0., .71, .04))
		for side in [-1, 1, 0]:
			camera.position = focus + Vector3(3. * side, .45, 1. if side else 3.)
			camera.look_at(focus)
			await RenderingServer.frame_post_draw
			var label: String = card.id if "--mail-study" in OS.get_cmdline_user_args() else card.id + "-" + card.armor_type
			var path := OS.get_environment("STUDIO_OUT").path_join("%s-%d-%d.png" % [label, tick, side])
			check(stage.get_texture().get_image().save_png(path) == OK, path)
	var result := "%s %s %d Hz knee %.4f m fold %.2f degrees" % [card.id, card.armor_type, hz, peak, rad_to_deg(raised)]
	print(result)
	check(peak < .979 and raised > 1.1, result)
	stage.free()


func _run() -> void:
	var folder := ProjectSettings.globalize_path(CAREERS.SHARED)
	var origins: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(folder.path_join("field_origins.json")))
	var economy: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(folder.path_join("field_economy.json")))
	var profiles := {}
	for story in origins.stories:
		profiles[story.id] = story.jump
	if "--mail-study" in OS.get_cmdline_user_args():
		for card in CAREERS.roster():
			if card.id in ["alden", "kest"]:
				await _armor_study(card, profiles[card.id], true, 60)
		quit(int(failed))
		return
	var capture := "--armor-study" in OS.get_cmdline_user_args()
	if capture or OS.get_cmdline_user_args().is_empty():
		var heroes := CAREERS.roster()
		var classes := CAREERS.classes(heroes)
		for hero in heroes:
			if hero.id == "fenn":
				continue
			var cuts := {}
			for path in hero.paths:
				var card: Dictionary = classes[path].duplicate()
				card.id = hero.id
				for armor in [card.get("starter_armor", card.armor_type), card.armor_type]:
					if armor == "Cloth" or cuts.has(armor):
						continue
					cuts[armor] = true
					var outfit := card.duplicate()
					outfit.armor_type = armor
					for hz in ([60] if capture else [30, 60, 120]):
						await _armor_study(outfit, profiles[hero.id], capture, hz)
		if capture:
			quit(int(failed))
			return
	if "--robe-study" in OS.get_cmdline_user_args():
		for card in CAREERS.roster():
			if card.id in ["rook", "mira"]:
				await _saddle_study(card, profiles[card.id], economy.mounts[card.id].model)
		quit(int(failed))
		return
	for card in CAREERS.roster():
		if card.id in ["rook", "mira"]:
			for hz in [30, 120]:
				for fitted in [false, true]:
					_robe_route(card, profiles[card.id], economy.mounts[card.id].model, fitted, hz)
	if "--robe" in OS.get_cmdline_user_args():
		quit(int(failed))
		return
	var portrait := SubViewport.new()
	root.add_child(portrait)
	DRAPE.climate(root, "alden", "Rain", false)
	check(not portrait.has_meta(DRAPE.WIND), "weather leaked into preview")
	portrait.free()
	DRAPE.climate(root, "alden", "Rain", true)
	_travel("alden", false)
	_travel("fenn", true)
	for id in ["alden", "mira", "kest", "brin", "rook", "oren", "sol", "vara", "fenn"]:
		_hairline(id)
		for style in ["000333", "000335"]:
			_exercise(id, style)
	if not failed:
		print(
			"Drape passed: 9 ancestries, marked and jeweled plaits, gusts, turns, shelter and recovery"
		)
	quit(int(failed))
