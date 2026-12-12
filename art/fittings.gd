extends SceneTree
## From the repository root after import:
## STUDIO_OUT="$PWD/client/tmp/$(date +%s)" godot --path godot --script "$PWD/art/fittings.gd"
## These are staged examples of live equipment meshes. No player data is read.
const ACTOR := preload("res://field_actor.gd")
# STUDIO_MATRIX=all tests deliberately cross-fitted anatomy too. The
# default remains only legal race/career paths. Never touch a player save.
# STUDIO_MATRIX=materials captures a starter and a high-tier kit for each ancestry
# under identical light, in close-up.
var misses := 0
var matrix := OS.get_environment("STUDIO_MATRIX")
var out := ""
var stage := SubViewport.new()
var camera := Camera3D.new()


func _initialize() -> void:
	out = OS.get_environment("STUDIO_OUT")
	if not out.is_absolute_path() or DirAccess.make_dir_recursive_absolute(out) != OK:
		push_error("Provide an absolute STUDIO_OUT for the equipment renders.")
		quit(1)
		return
	call_deferred("run")


func run() -> void:
	var shared: String = get_script().resource_path.get_base_dir().get_base_dir().path_join(
		"shared"
	)
	var roster: Array = JSON.parse_string(
		FileAccess.get_file_as_string(shared.path_join("field_roster.json"))
	)
	var economy: Dictionary = JSON.parse_string(
		FileAccess.get_file_as_string(shared.path_join("field_economy.json"))
	)
	_lights()
	var careers := {}
	for template in roster:
		careers[template.trait] = template
	for ancestry in roster:
		if matrix == "lineage":
			for path in ancestry.paths:
				var card: Dictionary = careers[path]
				if ancestry.id == "kest" or card.get("starter_armor", card.armor_type) == "Cloth":
					await _fit(ancestry.id, card, economy)
			continue
		if matrix == "elbow":
			if ancestry.id in ["alden", "fenn"]:
				for path in ancestry.paths:
					await _fit(ancestry.id, careers[path], economy)
			continue
		if matrix == "sample" and ancestry.id not in ["alden", "sol", "mira"]:
			continue
		if matrix in ["materials", "grades", "motion", "action", "release", "armor", "expressions"]:
			await _fit(ancestry.id, ancestry, economy)
			continue
		for path in (
			careers.keys()
			if matrix and matrix not in ["action_all", "wind", "contact", "casts", "armor_all"]
			else ancestry.paths
		):
			await _fit(ancestry.id, careers[path], economy)
	quit(1 if misses else 0)


func _lights() -> void:
	stage.size = Vector2i(500, 500) if matrix and matrix != "materials" else Vector2i(640, 640)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	stage.msaa_3d = Viewport.MSAA_4X
	root.add_child(stage)
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	var env := Environment.new()
	env.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	env.ambient_light_color = Color("c8ddff")
	env.ambient_light_energy = .61
	env.background_mode = Environment.BG_COLOR
	env.background_color = Color("273240")
	camera.environment = env
	for i in 3:
		var lamp := DirectionalLight3D.new()
		stage.add_child(lamp)
		lamp.rotation_degrees = [Vector3(-25, -39, 0), Vector3(-34, 132, 0), Vector3(-6, 56, 0)][i]
		lamp.light_color = [Color("fff2d6"), Color("ffd798"), Color("9acaff")][i]
		lamp.light_energy = [1.54, 2.56, .65][i]
		lamp.shadow_enabled = i == 0
		lamp.directional_shadow_max_distance = 8


func _kit(card: Dictionary, economy: Dictionary) -> Array:
	# Use a real matching template for each slot, preferring the highest legal material.
	var worn := []
	for slot in economy.gear_slots:
		var best: Dictionary = {}
		var best_rank := -2
		for item in economy.equipment:
			if item.slot != slot.id or item.role != card.role:
				continue
			var rank: int = economy.armor_types.find(item.get("armor_type", ""))
			if rank > economy.armor_types.find(card.armor_type) or rank <= best_rank:
				continue
			best = item.duplicate()
			best_rank = rank
		assert(not best.is_empty(), "Missing %s equipment for %s" % [slot.id, card.title])
		best.merge(
			{
				"equipped": true,
				"rarity": economy.rarities[3],
				"level": 8,
				"upgrade": 2,
				"gem": economy.artifice.socket.forge.name,
				"enchant": economy.artifice.enchant.craft.name
			}
		)
		worn.append(best)
	return worn


func _fit(id: String, card: Dictionary, economy: Dictionary) -> void:
	var model := ACTOR.new()
	stage.add_child(model)
	var info := {"hero_id": id, "id": "actor", "x": 0., "z": 0., "headwear": "dawn"}
	if matrix == "wind":
		info.appearance = "000333" if card.armor_type == "Cloth" else "000335"
	model.spawn(info, false)
	model.badge.hide()
	model.ring.hide()
	model.rotation.y = -.25
	var starter: Dictionary = card.duplicate()
	starter.hero_id = id
	starter.starter_armor = card.get("starter_armor", card.armor_type)
	var items := _kit(card, economy)
	model.attire.refresh(items, card.role, card.title, starter)
	assert(model.attire.relics._prop == card.starter_prop, "Equipped form changed career")
	var height: float = {"sol": 1.39, "brin": .94, "fenn": 1.03, "oren": 1.22}.get(id, 1.07)
	camera.size = height * 2.31
	camera.position = Vector3(0, height + .25, 5)
	camera.look_at(Vector3(0, height, 0))
	var label := id + "-" + str(card.trait)
	if matrix == "elbow":
		model.attire.refresh([], card.role, card.title, starter)
		await _elbow(model, label, starter)
		model.free()
		return
	if matrix == "lineage":
		# Strip the prop cue and render each starter from matched cameras.
		model.attire.refresh([], card.role, card.title, starter)
		model.set_process(false)
		model.attire.relics.hand.visible = false
		for pose in ["front", "rear", "side"]:
			model.rotation.y = {"front": .12, "rear": PI, "side": 1.16}[pose]
			await _capture(label + "-" + pose)
		await _motion(model, label, height, starter, [])
		model.free()
		return
	if matrix in ["armor", "armor_all"]:
		await _armor(model, label, height, starter, items)
		model.free()
		return
	if matrix == "casts":
		if model.attire.relics.caster:
			_casts(model, label, card.role == "Healer")
		model.free()
		return
	if matrix == "release":
		if model.attire.relics.caster:
			await _release(model, label, height, card.role == "Healer")
		model.free()
		return
	if matrix == "contact":
		if not model.attire.relics.caster:
			_contact(model, label)
		model.free()
		return
	if matrix in ["action", "action_all"]:
		await _action(model, label, height)
		model.free()
		return
	if matrix in ["motion", "wind"]:
		await _motion(model, label, height, starter, items)
		model.free()
		return
	if matrix == "grades":
		# Hold career, set and upgrades fixed. Each column changes only the
		# rarity; the next row changes only level.
		model.set_process(false)
		model.rotation.y = -.30
		camera.size = 1.64 * maxf(model.rig.scale.x, model.rig.scale.y)
		var center := Vector3.UP * 1.316 * model.rig.scale.y
		camera.position = center + Vector3(0, .56, 5)
		camera.look_at(center)
		for level in [1, 4, 8]:
			for rarity in economy.rarities.size():
				var gear := items.duplicate(true)
				for item in gear:
					item.merge(
						{
							"level": level,
							"rarity": economy.rarities[rarity],
							"upgrade": 0,
							"gem": "",
							"enchant": ""
						},
						true
					)
				model.attire.refresh(gear, card.role, card.title, starter)
				_check_mounts(model, label, gear)
				await _capture("%s-L%d-R%d" % [label, level, rarity])
		model.free()
		return
	if matrix == "expressions":
		await _expressions(model, label, starter)
		model.free()
		return
	if matrix == "materials":
		model.set_process(false)
		model.rotation.y = -.38
		camera.size = 1.09 * maxf(model.rig.scale.x, model.rig.scale.y)
		var center := Vector3.UP * 1.376 * model.rig.scale.y
		camera.position = center + Vector3(0, .61, 5)
		camera.look_at(center)
		await _capture(label + "-gear")
		model.attire.refresh([], card.role, card.title, starter)
		await _capture(label + "-starter")
		model.free()
		return
	if matrix:
		await _tiers(label, model, items, card, starter, height)
		model.free()
		return
	await _capture(label)
	var active := {}
	for pin in model.attire.relics.harness._anchors:
		if pin.node.is_visible_in_tree() and pin.node.mesh:
			active[pin.slot] = true
	for item in items:
		assert(active.has(item.slot), "%s is missing %s" % [label, item.slot])
	model.rotation.y = PI - .32
	await _capture(label + "-rear")
	model.rotation.y = .41
	model.attack = .8
	await _capture(label + "-cast")
	for item in items:
		item.owner_id = "another-hero"
	model.attire.refresh(items, card.role, card.title, starter)
	await _capture(label + "-plain")
	for pin in model.attire.relics.harness._anchors:
		assert(not pin.node.is_visible_in_tree(), "%s retained %s" % [label, pin.slot])
	model.free()


func _tiers(
	label: String, model: Node3D, items: Array, card: Dictionary, starter: Dictionary, height: float
) -> void:
	model.set_process(false)
	model.phase = 1.
	for tier in ["low", "high"]:
		var gear := items.duplicate(true)
		if tier == "low":
			for entry in gear:
				entry.merge(
					{"level": 1, "rarity": "common", "upgrade": 0, "gem": "", "enchant": ""}, true
				)
		for piece in gear:
			model.attire.refresh([piece], card.role, card.title, starter)
			_check_mounts(model, label, [piece])
		model.attire.refresh(gear, card.role, card.title, starter)
		model.set_headwear("dawn")
		_check_mounts(model, label, gear)
		model.rotation.y = -.36
		model.attack = 0.
		for i in 8:
			model._process(.016)
		camera.size = height * 2.53
		camera.position = Vector3(0, height + .35, 5)
		camera.look_at(Vector3(0, height, 0))
		await _capture(label + "-" + tier)
		model.rotation.y = PI - .63
		model.attack = .86
		model._process(.016)
		await _capture(label + "-" + tier + "-rear")
		camera.size = 7.8
		camera.position = Vector3(-4.4, 8.25, 11.65)
		camera.look_at(Vector3.UP * .91)
		model.rotation.y = .31
		model._process(.016)
		await _capture(label + "-" + tier + "-field")
		model.attire.refresh([], card.role, card.title, starter)
		_check_mounts(model, label, [])


func _check_mounts(model: Node3D, label: String, gear: Array) -> void:
	var harness = model.attire.relics.harness
	var active := {}
	var worn := {}
	for item in gear:
		worn[item.slot] = true
	var costume = model.attire._costume
	assert(costume.cut == costume.coverage(worn), label + " starter layer mismatch")
	for pin in harness._anchors:
		if pin.node.is_visible_in_tree() and pin.node.mesh:
			active[pin.slot] = true
			assert(worn.has(pin.slot), label + " retained " + pin.slot)
	for slot in worn:
		assert(active.has(slot), label + " missing " + slot)
	for shoe in harness._boots:
		assert(shoe.visible != worn.has("feet"), label + " stock shoe")
	for wrist in harness._wrists:
		assert((wrist.mesh == harness._wrists[wrist]) != worn.has("wrists"), label + " stock cuff")
		assert(
			wrist.mesh.get_blend_shape_count() == harness._wrists[wrist].get_blend_shape_count(),
			label + " lost grip"
		)
	for sleeve in harness._sleeves:
		assert(sleeve.visible != worn.has("shoulders"), label + " stock sleeve")
	assert(harness._head.get_node("Headwear").visible != worn.has("head"), label + " brow")
	assert((harness._root.get_node("Mantle").mesh == null) == worn.has("cloak"), label + " mantle")


func _capture(label: String) -> void:
	for tick in 2 if matrix else 4:
		await process_frame
	await RenderingServer.frame_post_draw
	var status := stage.get_texture().get_image().save_png(out.path_join(label + ".png"))
	assert(status == OK)
	print(label)


# STUDIO_MATRIX=wind captures the same poses for every legal pairing with
# plaits, face markings or earrings. Expose the actor to a gust then shelter.
# STUDIO_MATRIX=motion advances the in-game packet interpolator at 60 Hz.
# Nine different body plans, first in starter kit then in fitted equipment.
func _motion(
	model: Node3D, label: String, height: float, starter: Dictionary, items: Array
) -> void:
	model.set_process(false)
	model.rotation.y = 0.
	model.phase = 0.
	model.bones._time = 0.
	model.bones._blink_due = 2.8
	model.attire.refresh([], starter.role, starter.title, starter)
	const VIEWS := {
		32: ["rest", -.42],
		89: ["look", .75],
		128: ["walk", 1.4],
		177: ["run", -1.4],
		188: ["stride", 2.38],
		203: ["turn", 2.8],
		216: ["trail", -2.3],
		240: ["brake", .71],
		283: ["hold", -.56],
		324: ["guard", -.56],
		332: ["cape", 3.]
	}
	for frame in 333:
		if matrix == "wind" and frame in [0, 90, 239]:
			preload("res://field_drape.gd").climate(stage, starter.hero_id, "Rain", frame != 90)
		if frame > 95 and frame <= 216 and frame % 6 == 0:
			model._stride.sample()
			var dir := Vector3.BACK.rotated(Vector3.UP, smoothstep(184., 215., frame) * 1.89)
			model.goal += dir * (.144 if frame < 138 else .405)
		if frame == 138:
			model.attire.refresh(items, starter.role, starter.title, starter)
		if frame == 286:
			model.facing_target = true
			model.aim = model.position + Vector3.BACK * 4.
		model._process(1. / 60.)
		if frame % (16 if matrix == "wind" else 4) == 0:
			await process_frame
		if matrix == "lineage" and frame not in [128, 177, 203, 240]:
			continue
		if matrix == "wind" and frame not in [32, 188, 203, 216, 240, 332]:
			continue
		if not VIEWS.has(frame):
			continue
		var center: Vector3 = model.position + Vector3.UP * height
		var angle: float = VIEWS[frame][1]
		camera.size = height * (3.12 if label.begins_with("brin") else 2.64)
		camera.position = center + Vector3(0, .49, 5).rotated(Vector3.UP, model.rotation.y + angle)
		camera.look_at(center)
		await _capture(label + "-" + VIEWS[frame][0])


# STUDIO_MATRIX=action_all covers every legal pairing using the same
# attack clock, clothing, gesture and inertial wrist response as gameplay.
func _action(model: Node3D, label: String, height: float) -> void:
	model.set_process(false)
	model.rotation.y = 0.
	model.phase = 0.
	model.bones._time = 0.
	model.bones._blink_due = 3.
	model.facing_target = true
	model.aim = Vector3.BACK * 3.
	for frame in 39:
		model._process(1. / 60.)
	model.attack = 1.
	var center := Vector3.UP * height + Vector3.BACK * .29
	camera.size = height * 3.74
	var side := center + Vector3(0, .37, 5).rotated(Vector3.UP, .91)
	var samples := [.87, .69, .49, .25, .0]
	var peak := false
	for frame in 48:
		model._process(1. / 60.)
		if samples and model.attack <= samples.front():
			var value: float = samples.pop_front()
			camera.position = side
			camera.look_at(center)
			await _capture(label + "-" + str(roundi(value * 100.)))
		if not peak and model.bones.effort(model.bones.swing_clock) > .998:
			peak = true
			camera.position = side
			camera.look_at(center)
			await _capture(label + "-contact")
			camera.position = center + Vector3(-2.6, 3.7, 6.9)
			camera.size = height * 5.4
			camera.look_at(center)
			await _capture(label + "-field")
			camera.size = height * 3.74
		if not samples:
			break
	assert(peak, "Missed held pose for " + label)


# STUDIO_MATRIX=contact exercises legal melee poses without rendering. Read
# the current skeleton directly, since bone attachments update at end of frame.
func _contact(model: Node3D, label: String) -> void:
	model.set_process(false)
	model.rotation.y = 0.
	model.facing_target = true
	model.aim = Vector3.BACK * 3.
	var hand: MeshInstance3D = model.attire.relics.hand
	var wrist: int = model.bones.find_bone("WristR")
	var edge := Vector3.UP * hand.get_aabb().end.y
	model.phase = 0.
	model.bones._time = 0.
	var signals: Array[Vector3] = []
	model.melee_contact.connect(func(edge: Vector3): signals.append(edge))
	for hz in [8, 20, 30, 60, 120]:
		signals.clear()
		var dt := 1. / float(hz)
		for i in hz:
			model._process(dt)
		model.attack = 1.
		var tip := Vector3.ZERO
		var best := -1.
		var passes := 0
		var inside := false
		for i in hz:
			model._process(dt)
			var grip: Transform3D = model.bones.get_bone_global_pose(wrist) * hand.transform
			var point := grip * edge
			var effort: float = model.bones.effort(model.bones.swing_clock)
			if effort > best:
				best = effort
				tip = point
			# A chest-sized window in the unscaled rig, centered on local +Z.
			# Count entries so a return arc cannot mimic a second impact.
			var close := absf(point.x) < .3 and absf(point.y - 1.13) < .33 and point.z > 1.65
			if close and not inside:
				passes += 1
			inside = close
			if not model.attack:
				break
		print(label, " ", hz, " Hz ", tip.snapped(Vector3.ONE * .01), " passes ", passes)
		if (
			signals.size() != 1
			or passes != 1
			or absf(tip.x) > .3
			or absf(tip.y - 1.13) > .33
			or tip.z < 1.65
			or model.bones.to_local(signals[0]).distance_to(tip) > .03
		):
			misses += 1
			push_error("Check contact on %s at %d Hz" % [label, hz])


func _release(model: Node3D, label: String, height: float, healer: bool) -> void:
	model.set_process(false)
	model.rotation.y = 0.
	model.phase = 0.
	model.bones._time = 0.
	model.bones._blink_due = 3.
	model.facing_target = true
	model.aim = Vector3.BACK * 8.
	for frame in 45:
		model._process(1. / 60.)
	var center := Vector3.UP * height * 1.24 + Vector3.BACK * .24
	camera.size = height * 2.57
	camera.position = center + Vector3(4.5, .68, 3.7)
	camera.look_at(center)
	model.gesture("mend" if healer else "attack")
	var samples := [.24, .40, .51, .63, .78, .95]
	for f in 65:
		model._process(1. / 60.)
		var time: float = model.bones.support._time if healer else 1. - model.attack
		if time >= samples.front():
			var mark: float = samples.pop_front()
			await _capture(label + "-" + str(roundi(mark * 100.)))
			if not samples:
				break


# STUDIO_MATRIX=casts checks all legal combinations headlessly. A slow
# frame may cross the entire release window, but must never lose the cue.
func _casts(model: Node3D, label: String, healer: bool) -> void:
	model.set_process(false)
	model.facing_target = true
	model.aim = Vector3.BACK * 8.
	var shots: Array[Vector3] = []
	var heals: Array[Vector3] = []
	model.spell_release.connect(func(p: Vector3, _color: Color): shots.append(p))
	model.mend_release.connect(func(p: Vector3, _color: Color): heals.append(p))
	for hz in [8, 20, 30, 60, 120]:
		var dt := 1. / float(hz)
		for action in (["attack", "mend"] if healer else ["attack"]):
			for i in hz:
				model._process(dt)
			shots.clear()
			heals.clear()
			model.gesture(action)
			var calls := heals if action == "mend" else shots
			var delay := 0.
			var expected: float = (
				model.bones.support.RELEASE * model.bones.support.MEND_SECONDS
				if action == "mend"
				else model.bones.release_phase() / (2.38 * model.bones.tempo())
			)
			var visible := false
			for frame in hz:
				model._process(dt)
				if calls and delay == 0.:
					delay = (frame + 1) * dt
					var cue: MeshInstance3D = model.weave._visual
					visible = cue.visible and cue.global_position.distance_to(calls[0]) < .001
			if (
				shots.size() + heals.size() != 1
				or calls.size() != 1
				or not visible
				or delay < expected - .001
				or delay > expected + dt + .001
				or model.weave._visual.visible
				or model.bones.support.weight > 0.
			):
				misses += 1
				push_error("Check %s %s at %d Hz" % [label, action, hz])
			print(label, " ", action, " ", hz, " Hz release ", snappedf(delay, .001))


# STUDIO_MATRIX=armor uses the same pose and lenses for all three outfits.
func _armor(
	model: Node3D, label: String, height: float, starter: Dictionary, items: Array
) -> void:
	model.set_process(false)
	model.phase = 0.
	model.bones._time = 0.
	model.bones._blink_due = 3.
	model.set_headwear("")
	model.rotation.y = -.36
	for i in 15:
		model._process(1. / 60.)
	for tier in ["starter", "low", "high"]:
		var gear: Array = [] if tier == "starter" else items.duplicate(true)
		if tier == "low":
			for item in gear:
				item.merge(
					{"level": 1, "rarity": "common", "upgrade": 0, "gem": "", "enchant": ""}, true
				)
		model.attire.refresh(gear, starter.role, starter.title, starter)
		var center := Vector3.UP * height
		camera.size = height * 2.56
		camera.position = center + Vector3(0, .31, 5)
		camera.look_at(center)
		await _capture(label + "-" + tier)
		if tier != "starter":
			var count := 0
			for pin in model.attire.relics.harness._anchors:
				if pin.node.visible and pin.node.mesh:
					count += pin.node.mesh.surface_get_array_len(0)
			print("FITTED ", label, " ", tier, " ", count)
			for part in ["Cowl", "WristL", "WristR"]:
				var node: Node3D = model.rig.find_child(part, true, false)
				var head: bool = part == "Cowl"
				var offset := Vector3.UP * .156 if head else Vector3(.0, -.313, .137)
				center = node.to_global(offset)
				camera.size = height * (.775 if head else .44)
				var side := -1. if part == "WristL" else 1.
				camera.position = center + Vector3(.4 if head else side * 4.4, 1.1, 3.25)
				camera.look_at(center)
				await _capture(label + "-" + tier + "-" + part)
				if head and tier == "high":
					camera.position = center + Vector3(3.5, .44, -4.12)
					camera.look_at(center)
					await _capture(label + "-nape")


func _elbow(model: Node3D, label: String, starter: Dictionary) -> void:
	model.set_process(false)
	model.rotation.y = .0
	model.phase = .0
	model.bones._time = .0
	var wrist: MeshInstance3D = model.rig.find_child("WristR", true, false)
	# Peak right-hand reach sampled at 60 Hz from shoulder to work_contact.RIGHT.
	const PEAK := {"cleave": 46, "chain": 58, "spring": 57, "barrier": 49, "frost": 42}
	var reach: int = PEAK.get(starter.trait, 46)
	for f in 100:
		if f == 38:
			model.gesture("mend" if starter.role == "Healer" else "attack")
		model._process(1. / 60.)
		if f not in [36, 46, 54, reach, 68, 99]:
			continue
		for k in 2:
			await process_frame
		var center: Vector3 = wrist.global_position
		camera.size = .85 * model.rig.scale.y
		camera.position = center + Vector3(4.6, .4, -.9)
		camera.look_at(center)
		await _capture("%s-%02d" % [label, f])


# STUDIO_MATRIX=expressions compares one representative of each ancestry
# at fixed morph weights. check_expressions.gd tests the animated controller.
func _expressions(model: Node3D, label: String, starter: Dictionary) -> void:
	model.set_process(false)
	model.rotation.y = -.38
	camera.size = .59 * model.rig.scale.y
	var center: Vector3 = Vector3.UP * 1.70 * model.rig.scale.y
	camera.position = center + Vector3(0, .61, 5)
	camera.look_at(center)
	await _capture(label + "-gear")
	model.attire.refresh([], starter.role, starter.title, starter)
	var eyes := model.rig.find_child("Expression", true, false) as MeshInstance3D
	for sample in [
		["starter", 0., 0., 0.],
		["half", .5, 0., 0.],
		["blink", 1., 0., 0.],
		["focus", 0., 1., 1.],
		["squint", 1., 1., 0.],
	]:
		eyes.set("blend_shapes/Blink", sample[1])
		eyes.set("blend_shapes/Focus", sample[2])
		eyes.set("blend_shapes/GlanceRight", sample[3])
		await _capture(label + "-" + sample[0])
