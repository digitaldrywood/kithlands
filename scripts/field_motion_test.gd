extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_motion_test.gd"
## Visual state regressions, independent of combat rules and player saves.

const HideKit := preload("res://field_hide.gd")
const Actor := preload("res://field_actor.gd")
var failed := false


func check(condition: bool, label: String) -> void:
	if not condition:
		push_error(label)
		failed = true


func _initialize() -> void:
	call_deferred("run")


func advance(actor: Node3D, frames: int) -> void:
	for i in frames:
		actor._process(1. / 60.)


func _carry_turn(card: Dictionary, hz: int) -> void:
	var actor := Actor.new()
	root.add_child(actor)
	actor.set_process(false)
	var sample := {"id": "0", "hero_id": card.id, "x": 0., "z": 0., "hp": 9}
	actor.spawn(sample, false)
	actor.bones._time = 0.
	card.hero_id = card.id
	card.starter_armor = card.get("starter_armor", card.armor_type)
	actor.attire.refresh([], card.role, card.title, card)
	var dt := 1. / hz
	var parcel := "oren" if card.id == "oren" else "alden"
	var height := .29 if parcel == "oren" else .38
	var prior := Vector3.ZERO
	var prior_arm := Quaternion.IDENTITY
	var turn := 0.
	var peak := 0.
	var transition := 0.
	var reversal := 0.
	for frame in hz * 4:
		var second := float(frame) / hz
		var pickup := frame == hz or frame == hz * 2
		var release := frame == hz * 3 / 2 or frame == hz * 3
		if pickup or release:
			actor.carry(parcel if pickup else "", false)
			transition = .2
		if frame % (hz / 10) == 0:
			sample.x += .15 if second < 1.5 else .42 if second < 2. else -.42
			actor.update(sample, true, 0., null, true)
		actor.manual_heading = Vector3.RIGHT
		actor._process(dt)
		if frame == hz * 2:
			reversal = actor.position.x
		var wrist: Transform3D = actor.bones.get_bone_global_pose(actor.bones._ids.WristR)
		var hand: Vector3 = actor.rig.transform * (wrist * actor.attire.relics.hand.position)
		var arm: Quaternion = actor.bones.get_bone_pose_rotation(actor.bones._ids.GloveR)
		if actor.cargo:
			var grip := actor.cargo.transform * (Vector3.UP * height)
			check(actor.cargo.visible and not actor.attire.relics.hand.visible, "carry visibility")
			check(grip.distance_to(wrist * actor.attire.relics.hand.position) < .001, "detached cargo")
		if transition > 0.:
			peak = maxf(peak, hand.distance_to(prior) / dt)
			turn = maxf(turn, arm.angle_to(prior_arm) / dt)
			transition -= dt
		prior = hand
		prior_arm = arm
	var label := "%s %d Hz grip %.3f m/s shoulder %.3f rad/s" % [card.id, hz, peak, turn]
	print(label)
	check(reversal > 3. and actor.position.x < reversal - 7., card.id + " missed running reversal")
	check(peak < 10. and turn < 9., label)
	actor.free()


func _surface_lifetime() -> void:
	var part := MeshInstance3D.new()
	part.name = "Chin"
	var coal := Node3D.new()
	coal.name = "StolenCoal"
	part.add_child(coal)
	var shape := BoxMesh.new()
	part.mesh = shape
	var source := StandardMaterial3D.new()
	source.resource_name = "Storm pelt"
	source.vertex_color_use_as_albedo = true
	shape.material = source
	HideKit._surface(part, "kiln_newt", "", false, false)
	var initial := part.get_surface_override_material(0)
	var original: WeakRef = weakref(source)
	shape.material = source.duplicate()
	source = null
	HideKit._surface(part, "kiln_newt", "", false, false)
	check(original.get_ref() == null, "Discarded surface material still retained")
	check(initial == part.get_surface_override_material(0), "Equivalent newt skin duplicated")
	coal.position.y = .12
	HideKit._surface(part, "kiln_newt", "", false, false)
	var moved := part.get_surface_override_material(0) as ShaderMaterial
	check(moved != initial and moved.get_shader_parameter("coal_center") == coal.position, "Stale coal position")
	shape.material.roughness = .42
	HideKit._surface(part, "kiln_newt", "", false, false)
	check(part.get_surface_override_material(0) != moved, "Reused a different skin finish")
	part.free()


func run() -> void:
	_surface_lifetime()
	var carry_turn := "--carry-turn" in OS.get_cmdline_user_args()
	for card in preload("field_career_data.gd").roster():
		for hz in ([30, 60, 120] if carry_turn else [60]):
			_carry_turn(card, hz)
	if carry_turn:
		quit(int(failed))
		return
	var menu := CanvasLayer.new()
	root.add_child(menu)
	var actor := Actor.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": "alden", "x": 0., "z": 0.}, false)
	actor.attire.refresh(
		[], "Tank", "Mill Warden", {"starter_armor": "Mail", "starter_prop": "Stonecut"}
	)
	for parcel in ["alden", "oren"]:
		actor.carry(parcel, false)
		actor.goal = actor.position + Vector3.FORWARD
		for frame in 34:
			advance(actor, 1)
			var wrist: Transform3D = actor.bones.get_bone_global_pose(actor.bones._ids.WristR)
			var grip: Vector3 = actor.cargo.transform * (Vector3.UP * (.38 if parcel == "alden" else .29))
			check(grip.distance_to(wrist * actor.attire.relics.hand.position) < .001, "cargo left hand")
			check(actor.cargo.basis.y.dot(Vector3.UP) > .99, "cargo tilted")
		check(actor.cargo.visible and not actor.attire.relics.hand.visible, "carry replaces held item")
		actor.carry(parcel, true)
		advance(actor, 1)
		check(actor.cargo.basis.y.is_equal_approx(Vector3.UP), "still cargo")
		actor.carry("", true)
		advance(actor, 1)
		check(not actor.cargo and actor.attire.relics.hand.visible, "delivered")
	actor.position = Vector3.ZERO
	actor.goal = actor.position
	advance(actor, 60)
	for library in ["menagerie", "sovereigns", "sentinels", "river_crowns"]:
		check(not ResourceLoader.has_cached("res://assets/" + library + ".glb"), "eager " + library)
	if "--vault-first" in OS.get_cmdline_user_args():
		_sentinels()
		check(not HideKit.variants.has("boss"), "vault loaded sovereigns")
		check(not HideKit.variants.has("Ed6e7f4"), "vault loaded coats")
	elif "--rescue-first" in OS.get_cmdline_user_args():
		_crownwater()
		check(not HideKit.variants.has("boss"), "rescue loaded sovereigns")
		check(not HideKit.variants.has("Ed6e7f4"), "rescue loaded coats")
	if "--approach" in OS.get_cmdline_user_args():
		await _approach()
	elif "--approach-now" in OS.get_cmdline_user_args():
		HideKit.scout_coats(true)
	_check_coats()
	HideKit.scout_coats(false)
	check(not HideKit._coats_pending, "kept a completed request")
	_check_quarries()
	_check_regalia_clearance()
	_check_guardians()
	var job = actor.bones.job
	var site := {"kind": "gather", "x": 1.8, "z": 0.}
	# The server has stopped at the node while the client is still catching up.
	actor.goal = Vector3.RIGHT
	actor.collect(site)
	advance(actor, 19)
	check(job.weight > .9 and not actor.attire.relics.hand.visible, "arrival skipped picking")
	actor.goal = Vector3.RIGHT * 1.44
	advance(actor, 20)
	check(job.weight == 0. and actor.attire.relics.hand.visible, "departing should interrupt work")
	for kind in ["fish", "mine", "cook", "alchemy", "forge", "craft"]:
		site.kind = kind
		if kind in ["mine", "fish"]:
			actor.channel(kind, site, false)
		else:
			menu.show()
			actor.handcraft(site, menu)
			advance(actor, 30)
			check(job.weight == 0., "craft consumed behind menu")
			menu.hide()
		advance(actor, 22)
		check(job.weight == 1. and job._tool.visible, kind + " missing held prop")
		check(job._stand.visible == (kind != "fish"), kind + " incorrect travel kit")
		var raised: Vector3 = job.lead
		advance(actor, 21)
		check(raised.distance_to(job.lead) > .04, kind + " motion missing")
		actor.channel("", {}, false)
		advance(actor, 84)
		check(
			job.weight == 0. and not job._tool.visible and not job._stand.visible,
			kind + " incomplete release"
		)
	var skeleton: Skeleton3D = actor.bones
	for side in ["L", "R"]:
		var ankle := skeleton.find_bone("Sole" + side)
		var at := skeleton.get_bone_global_pose(ankle).origin
		check(absf(at.y - .114) < .01, "idle foot off the ground")
	# A sloped walkway sits above the flat mechanical ground. Test both
	# support heights and deck clearance when the homeland streams out.
	var floor_map := preload("res://field_footing.gd").new()
	var ramp := PlaneMesh.new()
	ramp.size = Vector2(2., 2.)
	var center := actor.position + Vector3.UP * .07
	floor_map.place(ramp, Transform3D(Basis(Vector3.RIGHT, .05), center), true)
	actor.bones.footing = floor_map.sample
	advance(actor, 10)
	var planted := skeleton.get_bone_global_pose(skeleton.find_bone("SoleL"))
	check(absf(planted.origin.y - .184) < .012, "boot missing raised deck")
	check(absf((actor.bones.global_basis * planted.basis.y).z - .05) < .01, "sole missing slope")
	floor_map.unload()
	advance(actor, 10)
	check(floor_map.sample(center) == 0., "stale ramp after unload")
	actor.down = true
	advance(actor, 55)
	check(actor.bones.fallen > .99 and not actor.attire.relics.hand.visible, "fall incomplete")
	actor.down = false
	advance(actor, 55)
	check(actor.bones.fallen == 0. and actor.attire.relics.hand.visible, "revival incomplete")
	# Exercise the rendered hair and both weights without depending on a clock.
	var cloth = actor._drape
	check(actor.rig.find_child("Wisps", true, false) != null, "missing groom")
	for i in 40:
		actor.rotation.y += .085
		cloth.advance(.016, 1.)
		if i == 5:
			check(cloth._lift.z > cloth._swing.z, "plaits should respond before a heavy cloak")
	check(cloth._swing.x > .5 and cloth._lift.x > .45, "turn lost angular drag")
	cloth.advance(1.2, 0.)
	for i in 80:
		cloth.advance(.017, 0.)
	check(cloth._swing.length() < .01 and cloth._lift.length() < .01, "cloth failed to settle")
	actor.free()
	for shape in ["bat", "archivist", "slime", "boss", "wolf", "goblin", "lockjaw", "tollkeeper"]:
		var foe := Actor.new()
		root.add_child(foe)
		foe.spawn({"id": "1", "kind": shape, "model": shape, "x": 0., "z": 0.}, true)
		var joints := {
			"lockjaw": ["Snout", "Scull2", "Jaw", "CrestR", "ForeL"],
			"tollkeeper": ["ClawL", "Escrow", "PincerR", "Stilt2L"],
			"wolf": ["Jaw", "PinnaL", "PinnaR", "ForeLPad", "HindRPad"],
			"boss": ["WingL", "HindwingL", "WingR", "HindwingR"],
			"bat": ["WingL", "WingR", "PinnaL", "PinnaR"],
			"goblin": ["Cowl", "HandR", "ElbowL", "ElbowR", "Chin"],
			"archivist": ["Arm3", "Orbit"],
			"slime": ["Beast", "PalpL", "PalpR", "Fronds"]
		}
		if shape == "bat":
			for side in ["WingL", "WingR"]:
				var wing: MeshInstance3D = foe.rig.find_child(side, true, false)
				var silk := false
				for index in wing.mesh.get_surface_count():
					var finish := wing.get_surface_override_material(index) as ShaderMaterial
					check(
						finish != null and finish.get_shader_parameter("wing"), "rigid bat membrane"
					)
					if finish and finish.get_shader_parameter("silk"):
						silk = true
				check(silk, "missing bat silk")
		var tracks := {}
		for part in joints[shape]:
			var pivot := foe.rig.find_child(part, true, false) as Node3D
			check(pivot != null, shape + " missing " + part)
			if pivot:
				tracks[pivot] = pivot.transform
		var mass := foe.rig.basis.determinant()
		foe.goal = Vector3.RIGHT
		foe.attack = 1.
		advance(foe, 8)
		check(is_equal_approx(mass, foe.rig.basis.determinant()), shape + " lost elite volume")
		for pivot in tracks:
			check(
				pivot.transform.is_finite() and not pivot.transform.is_equal_approx(tracks[pivot]),
				shape + " rigid " + str(pivot.name)
			)
		foe.recoil = 1.
		advance(foe, 4)
		var collapse: bool = not (shape in ["lockjaw", "tollkeeper"])
		for pivot in tracks:
			tracks[pivot] = pivot.transform
		foe.down = true
		advance(foe, 30)
		var bent := false
		for pivot in tracks:
			check(pivot.transform.is_finite(), shape + " invalid joint in collapse")
			if not pivot.transform.is_equal_approx(tracks[pivot]):
				bent = true
		check(bent or not collapse, shape + " rigid collapse")
		advance(foe, 46)
		check(not foe.visible and foe.rig.transform.is_finite(), shape + " fall incomplete")
		foe._creature.revive(foe.rig, foe._rest_scale)
		check(is_equal_approx(mass, foe.rig.basis.determinant()), shape + " revive changed scale")
		if collapse:
			for pivot in tracks:
				if pivot.name != &"Orbit":
					check(
						pivot.transform.is_equal_approx(tracks[pivot]),
						shape + " retained collapsed " + str(pivot.name)
					)
		foe.free()
	_sentinels()
	_crownwater()
	menu.free()
	if not failed:
		print(
			(
				"Field motion passed — 6 tools, soles, revival, 8 rigs, %d sentinels"
				% HideKit.SENTINELS.size()
			)
		)
	quit(int(failed))


func _crownwater() -> void:
	var base: String = get_script().resource_path.get_base_dir()
	var file := base.path_join("../shared/field_frontier.json").simplify_path()
	var world: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(file))
	for patrol in world.patrols:
		var foe := Actor.new()
		root.add_child(foe)
		foe.spawn(patrol, true)
		var kit := foe.rig.find_children(patrol.id + "__*", "MeshInstance3D", true, false)
		var pieces: Array = HideKit.variants.get(patrol.id, [])
		check(
			kit.size() > 0 and kit.size() == pieces.size(),
			patrol.id + " missing flooded archive pieces"
		)
		var moving := {}
		if patrol.id == "cf_boss":
			var frame: Dictionary = patrol.merged({"hp": 100, "name": "Archivist", "cast": ""})
			for stage in [1, 2, 3, 1]:
				frame.phase = stage
				foe.update(frame, true, 5., Vector3.ZERO)
				var active := []
				for piece in kit:
					if piece.has_meta("stage") and piece.is_visible_in_tree():
						active.append(piece.get_meta("stage"))
				check(active == ([] if stage == 1 else [stage]), "Wrong Archivist phase %d" % stage)
		for key in foe.rig.get_meta("crownwater", {}):
			var joint: Node3D = foe.rig.get_meta("crownwater")[key]
			if not key.begins_with("Phase"):
				moving[joint] = joint.rotation
		if patrol.id in ["cf_left", "cf_right", "cf_pat06", "cf_pat11", "cf_pat14"]:
			check(not moving.is_empty(), patrol.id + " no articulated attachments")
		foe.attack = 1.
		advance(foe, 9)
		for joint in moving:
			check(
				joint.transform.is_finite() and not joint.rotation.is_equal_approx(moving[joint]),
				patrol.id + " frozen joint"
			)
		foe._coat("", patrol.kind)
		advance(foe, 3)
		check(
			(
				foe.rig.find_children(patrol.id + "__*", "MeshInstance3D", true, false).size()
				== pieces.size()
			),
			patrol.id + " duplicate adornment"
		)
		foe.free()
	print("Inspected ", world.patrols.size(), " Crownwater rigs")


# Vesper and the Pale Runner share the same base coat. Their equipment must
# stay distinct, including when the party encounters Vesper first.
func _check_quarries() -> void:
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join("shared")
	var kinds := {}
	for source in ["field_world", "field_wilderness"]:
		var world = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join(source + ".json")))
		for patrol in world.patrols:
			kinds[patrol.id] = patrol.kind
	var hunts = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_hunts.json")))
	for target in hunts.targets:
		var foe := Actor.new()
		root.add_child(foe)
		foe.set_process(false)
		var kind: String = kinds[target.id]
		foe.spawn({"id": target.id, "kind": kind, "x": 0., "z": 0.}, true)
		var key: String = "E" + target.livery
		for cycle in 2:
			foe._coat(target.livery, kind)
			var pieces := foe.rig.find_children(key + "_*", "MeshInstance3D", true, false)
			check(not pieces.is_empty() and pieces.size() == HideKit.variants.get(key, []).size(), "missing quarry detail " + key)
			if kind == "slime":
				check(foe.kiln_shell != null and not foe.rig.find_child("Fronds", true, false).visible, "kiln crest")
				if foe.kiln_shell:
					foe.motion = 1.
					for i in 45:
						foe._creature.advance(foe, Vector3(.04, 0, 0), .016, sin(i * PI / 45.), .12)
						check(foe.kiln_shell.global_basis.get_scale().is_equal_approx(Vector3.ONE), "kiln wall flexes")
					foe.loot_id = "test"
					for i in 45:
						foe._creature.fall(foe, .016)
					check(foe.kiln_shell.global_basis.get_scale().is_equal_approx(Vector3.ONE), "collapsed kiln wall flexes")
					foe.loot_id = ""
					foe._creature.revive(foe.rig, foe._rest_scale)
			foe._coat("", kind)
			check(foe.rig.find_children(key + "_*", "MeshInstance3D", true, false).is_empty(), "patrol retained quarry gear")
			if kind == "slime":
				check(foe.kiln_shell == null and foe.rig.find_child("Fronds", true, false).visible, "missing patrol fronds")
		foe.free()


func _check_river_phases(shared: String) -> void:
	for field in ["sunwash", "crossing"]:
		var file := shared.path_join("field_" + field + ".json")
		var data: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(file))
		var id: String = data.tale.guardian
		var spec: Dictionary = data.foes[id] if data.has("foes") else data.tale.keeper
		var info := {
			"id": id, "kind": id, "model": spec.model, "name": spec.name,
			"x": 0., "z": 0., "hp": spec.hp, "level": 9, "cast": "",
		}
		var foe := Actor.new()
		root.add_child(foe)
		foe.set_process(false)
		foe.spawn(info, true)
		var pieces := foe.rig.find_children("*__Phase*", "MeshInstance3D", true, false)
		var joints := ["CrestL", "CrestR"] if spec.model == "lockjaw" else ["Escrow"]
		check(pieces.size() == joints.size() * (spec.phases.size() - 1), "missing gear " + id)
		for stage in [1, 2, 3, 1, 3, 1]:
			info.phase = stage
			foe.update(info, true, 3., null)
			for frame in 26:
				foe._creature.advance(foe, Vector3.ZERO, 1. / 60., 0., 0.)
				if frame == 4:
					for part in foe._river_crown:
						check(part.scale.x > .08 and part.scale.x < 1., "abrupt phase " + id)
			var active := []
			for piece in pieces:
				if piece.visible:
					check(piece.get_meta("stage") == stage, "stale gear " + id)
					check(piece.scale.is_equal_approx(Vector3.ONE), "folded gear " + id)
					active.append(str(piece.get_parent().name))
			active.sort()
			check(active == ([] if stage == 1 else joints), "wrong phase %s %d" % [id, stage])
			if stage > 1:
				_check_headroom(info.merged({"phases": spec.phases}))
		foe.free()


func _check_regalia_clearance() -> void:
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join("shared")
	_check_river_phases(shared)
	for group in ["combat", "wilderness", "reckoning"]:
		var file := shared.path_join("field_" + group + ".json")
		var foes: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(file)).foes
		for kind in foes:
			var spec: Dictionary = foes[kind]
			for stage in spec.get("phases", []).size():
				_check_headroom(spec.merged({"id": kind, "kind": kind, "phase": stage + 1}, true))
	var stories = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_origins.json")))
	var chronicles = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_chronicles.json")))
	var hunts = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_hunts.json")))
	for story in stories.stories:
		var hunt: Dictionary = hunts.homelands[story.id]
		var rare := {"id": "rare_" + story.id, "kind": hunt.kind, "livery": hunt.livery}
		if story.has("habitat"):
			rare.model = story.habitat.model
			rare.variant = "guardian"
		else:
			for step in story.openers:
				var info := {"id": "origin_%s_%s" % [story.id, step]}
				if int(step) < story.steps.size():
					info.kind = story.steps[int(step)][0]
				else:
					info.kind = chronicles[story.id].foe
					info.livery = chronicles[story.id].livery
				_check_headroom(info)
		_check_headroom(rare)
	var lock = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_ninth_lock.json")))
	for kind in lock.foes:
		if kind != "lock_steward":
			var enemy: Dictionary = lock.foes[kind]
			_check_headroom({"id": kind, "kind": kind, "model": enemy.model, "livery": enemy.livery})


func _check_headroom(info: Dictionary) -> void:
	var foe := Actor.new()
	root.add_child(foe)
	foe.set_process(false)
	foe.spawn(info.merged({"x": 0., "z": 0.}), true)
	var gear := foe.rig.find_children("*", "MeshInstance3D", true, false).filter(func(mesh): return mesh.has_meta("regalia") and mesh.visible)
	check(not gear.is_empty(), "missing gear " + info.id)
	var top := 0.
	var boss := info.has("phases")
	var start := foe.phase
	for i in (240 if boss else 30):
		foe.phase = i / 60. if boss and i < 120 else start + (i % 120 + 1) / 60.
		foe._creature.advance(foe, Vector3.ZERO, 1. / 60., maxf(0., sin(PI * i / 30.)), 0.)
		for piece in gear:
			top = maxf(top, (piece.global_transform * piece.get_aabb()).end.y)
	check(foe.badge.position.y >= top + .15, "label overlaps %s phase %d by %.2f" % [info.id, info.get("phase", 1), top + .15 - foe.badge.position.y])
	foe.free()


func _check_guardians() -> void:
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join("shared")
	var contracts: Array = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_contracts.json")))
	var stories = JSON.parse_string(FileAccess.get_file_as_string(shared.path_join("field_origins.json")))
	var models := {}
	for story in stories.stories:
		if story.has("habitat"):
			models[story.id] = story.habitat.model
	for contract in contracts:
		for stage in contract.stages:
			if not stage.has("elite"):
				continue
			var foe := Actor.new()
			root.add_child(foe)
			foe.set_process(false)
			var info := {"id": "origin_%s_1" % contract.id, "kind": stage.kind, "variant": "guardian", "livery": stage.livery, "x": 0., "z": 0.}
			if models.has(contract.id):
				info.model = models[contract.id]
			foe.spawn(info, true, true)
			check(not foe.rig.find_child("origin-*", true, false), "contract wore starter gear " + stage.elite)
			if not info.has("model"):
				check(foe.rig.find_child("E" + stage.livery + "_*", true, false) != null, "missing elite gear " + stage.elite)
			var size := foe._rest_scale
			check(size.y > 1.2 and foe.anchor_height > Actor.HEIGHTS[foe.kind], "guardian silhouette " + stage.elite)
			var rest := foe.body.position
			foe.motion = 1.
			for i in 45:
				foe._creature.advance(foe, Vector3(.04, 0, 0), .016, sin(i * PI / 45.), .12)
			foe.loot_id = "test"
			for i in 50:
				foe._creature.fall(foe, .016)
			foe._creature.revive(foe.rig, size)
			check(foe.rig.scale.is_equal_approx(size), "guardian size after revive " + stage.elite)
			if foe.kind == "wolf":
				check(rest.z < 0. and is_equal_approx(foe.body.position.z, rest.z), "wolf stance " + stage.elite)
			foe.free()


func _approach() -> void:
	var wolf := {"id": "wolf", "kind": "wolf", "livery": "d6e7f4"}
	check(HideKit.needs_coats(wolf), "missed painted wolf")
	check(not HideKit.needs_coats({"id": "bat", "kind": "bat"}), "unpainted bat")
	check(not HideKit.needs_coats({"id": "vault_choir", "kind": "bat", "livery": "d6e7f4"}), "vault uses its own kit")
	check(not HideKit.needs_coats({"id": "origin_1", "kind": "reef_mantis"}), "native fauna")
	HideKit.scout_coats(true)
	HideKit.scout_coats(true)
	check(HideKit._coats_pending, "approach did not start")
	for i in 240:
		HideKit.scout_coats(false)
		if not HideKit._coats_pending:
			break
		await process_frame
	check(not HideKit._coats_pending and not HideKit._coats_loaded, "retained abandoned approach")
	check(not ResourceLoader.has_cached(HideKit.COATS), "kept abandoned library")
	HideKit.scout_coats(true)
	for i in 240:
		if ResourceLoader.load_threaded_get_status(HideKit.COATS) == ResourceLoader.THREAD_LOAD_LOADED:
			break
		await process_frame
	check(ResourceLoader.has_cached(HideKit.COATS) and not HideKit._coats_loaded, "library not ready on approach")


func _check_coats() -> void:
	var order := ["wolf", "warden_hound"]
	if "--boss-first" in OS.get_cmdline_user_args():
		order.reverse()
	var loaded_vault := HideKit.variants.has("vault_dawn")
	var counts := {}
	for identity in order + order:
		var foe := Actor.new()
		root.add_child(foe)
		foe.spawn({"id": "1", "kind": identity, "model": "wolf", "livery": "d6e7f4", "x": 0., "z": 0.}, true)
		var key := "Ed6e7f4" if identity == "wolf" else "warden_hound"
		var kit := foe.rig.find_children(key + "_*", "MeshInstance3D", true, false)
		check(not kit.is_empty(), "missing " + key)
		check(kit.size() == counts.get(key, kit.size()), "duplicate " + key)
		if counts.is_empty():
			var other := "warden_hound" if identity == "wolf" else "Ed6e7f4"
			check(not HideKit.variants.has(other), "unneeded equipment " + other)
		counts[key] = kit.size()
		check(HideKit.variants.has("vault_dawn") == loaded_vault, "premature vault load")
		foe.free()


func _sentinels() -> void:
	for id in HideKit.SENTINELS:
		var shape := "goblin"
		if id in ["vault_dawn", "vault_yew", "vault_choir"]:
			shape = "wolf"
		elif id in ["vault_dusk", "vault_ash", "vault_nave"]:
			shape = "bat"
		var foe := Actor.new()
		root.add_child(foe)
		foe.spawn({"id": id, "kind": shape, "x": 0., "z": 0.}, true)
		var kit := foe.rig.find_children(id + "__*", "MeshInstance3D", true, false)
		var pieces: Array = HideKit.variants.get(id, [])
		if shape == "bat":
			# A vane without its parent-relative transform hangs below
			# the bat even though both attachment nodes are present.
			var vanes := 0
			var torso := foe.body as MeshInstance3D
			for piece in kit:
				if "__Vane" not in str(piece.name):
					continue
				vanes += 1
				var gap := INF
				for surface in torso.mesh.get_surface_count():
					var points = torso.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]
					for point in points:
						gap = minf(gap, piece.position.distance_to(point))
				check(piece.get_parent() == torso and gap < .055, "%s vane gap %.3f" % [id, gap])
			check(vanes == 2, id + " missing tail")
		if id == "lock_captain":
			foe._show_phase(2)
			for piece in kit:
				if piece.has_meta("stage"):
					check(piece.visible == (piece.get_meta("stage") == 2), "steward signal")
		check(kit.size() > 0 and kit.size() == pieces.size(), id + " missing joint attachments")
		foe.free()
