extends SceneTree

const ACTOR := preload("res://field_actor.gd")
const DATA := preload("field_career_data.gd")
var failed := false
var count := 0
var low := INF


func _initialize() -> void:
	call_deferred("_run")


func check(valid: bool, message: String) -> void:
	if not valid:
		if not failed:
			push_error(message)
		failed = true


func _run() -> void:
	var stories: Array = JSON.parse_string(FileAccess.get_file_as_string(DATA.SHARED + "field_origins.json")).stories
	var mounts: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(DATA.SHARED + "field_economy.json")).mounts
	var heroes := DATA.roster()
	var cards := DATA.classes(heroes)
	if "--deck-turns" in OS.get_cmdline_user_args():
		_deck_turns(heroes, cards)
		print("Deck turns ", count, " minimum clearance ", low)
		quit(int(failed or count != 198))
		return
	if "--edges" in OS.get_cmdline_user_args():
		await _edges(heroes, cards)
		print("Edge checks ", count, " minimum clearance ", low)
		quit(int(failed or count != 72))
		return
	var rising := "--rise" in OS.get_cmdline_user_args()
	if rising or "--palms" in OS.get_cmdline_user_args():
		await _study(heroes, cards, rising)
		quit(int(failed))
		return
	for story in stories:
		var hero: Dictionary = heroes.filter(func(h): return h.id == story.id)[0]
		for grade: Vector2 in [Vector2.ZERO, Vector2(.12, -.16), Vector2(-.12, .16)]:
			_sample(story, mounts[story.id].model, cards[hero.paths[0]], grade)
	print("Emote checks ", count, " minimum clearance ", low)
	quit(int(failed or count != 27))


func _study(heroes: Array, cards: Dictionary, rising: bool) -> void:
	var out := OS.get_environment("STUDIO_OUT")
	if not DirAccess.dir_exists_absolute(out) or DisplayServer.get_name() == "headless":
		check(false, "Use a fresh STUDIO_OUT directory and a rendering driver")
		return
	var stage := SubViewport.new()
	stage.size = Vector2i(520, 520)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	stage.add_child(camera)
	preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("273240"))
	for hero in heroes:
		var a := ACTOR.new()
		stage.add_child(a)
		a.spawn({"id": "hero", "hero_id": hero.id, "x": 0., "z": 0.}, false)
		a.set_process(false)
		a.rotation = Vector3.ZERO
		a.phase = 0.
		var card: Dictionary = cards[hero.paths[0]]
		card.starter_armor = card.get("starter_armor", card.armor_type)
		a.attire.refresh([], card.role, card.title, card)
		if rising:
			await _capture_rise(a, hero.id, camera, stage, out)
			a.free()
			continue
		var hand := a.rig.find_child("WristR", true, false) as MeshInstance3D
		for frame in 100:
			a.bones.speaker = Vector3.BACK * 2. if frame >= 12 and frame < 53 else Vector3.INF
			if frame == 64:
				check(a.emote("wave"), hero.id + " could not wave")
			a._process(1. / 60.)
			if frame in [12, 17, 42, 62, 95]:
				await RenderingServer.frame_post_draw
				var focus := hand.to_global(Vector3(.03, -.335, .136))
				camera.size = .33 * a.rig.scale.y
				camera.position = focus + hand.global_basis.orthonormalized() * Vector3(1., -.42, 1.36)
				camera.look_at(focus, hand.global_basis.y.normalized())
				if frame == 95:
					camera.size = .52 * a.rig.scale.y
					camera.position = focus + Vector3(.35, .15, 2.)
					camera.look_at(focus)
				await RenderingServer.frame_post_draw
				var path := out.path_join("%s-%02d.png" % [hero.id, frame])
				check(stage.get_texture().get_image().save_png(path) == OK, path)
		a.free()
	stage.free()


func _conversation(a: ACTOR, palm: MeshInstance3D, relax: int, label: String) -> void:
	for i in 12:
		a.bones.speaker = Vector3.BACK * 2.
		a._process(1. / 60.)
		if i == 4:
			var curl := palm.get_blend_shape_value(relax)
			check(curl > .2 and curl < .7, label + " abrupt release")
	check(is_equal_approx(palm.get_blend_shape_value(relax), 1.), label + " clenched while listening")
	a.bones.speaker = Vector3.INF
	a._process(1. / 60.)
	check(is_zero_approx(palm.get_blend_shape_value(relax)), label + " failed to regrip")
	a.facade_stowed = true
	for i in 6:
		a._process(.033)
	check(is_equal_approx(palm.get_blend_shape_value(relax), 1.), label + " clenched near wall")
	a.carry("alden", true)
	a._process(.033)
	check(a.cargo.visible and is_zero_approx(palm.get_blend_shape_value(relax)), label + " loose cargo")
	a.carry("", true)
	a.facade_stowed = false
	a._process(.033)


func _sample(story: Dictionary, model: String, card: Dictionary, grade: Vector2) -> void:
	var a := ACTOR.new()
	root.add_child(a)
	a.spawn({"id": "hero", "hero_id": story.id, "x": 0., "z": 0.}, false)
	card.starter_armor = card.get("starter_armor", card.armor_type)
	a.attire.refresh([], card.role, card.title, card)
	a.set_process(false)
	a.rotation = Vector3.ZERO
	a.reduced_windup = grade.x > 0.
	var b = a.bones
	b.footing = func(p: Vector3) -> float: return grade.dot(Vector2(p.x, p.z))
	for i in 12:
		a._process(.033)
	var contact := _contact_points(a)
	var normal := Vector3(-grade.x, 1., -grade.y)
	var label: String = story.id + str(grade)
	var palm := a.rig.find_child("WristR", true, false) as MeshInstance3D
	var relax := palm.find_blend_shape_by_name("Relax")
	var release := palm.find_blend_shape_by_name("Release")
	check(relax >= 0 and release >= 0, label + " missing palm pose")
	if relax < 0 or release < 0:
		a.free()
		return
	_conversation(a, palm, relax, label)
	a.rotation = Vector3.ZERO
	var plane := Basis.IDENTITY
	plane.x.y = grade.x
	plane.z.y = grade.y
	a.shadow.basis = plane
	check(not a.emote("bad"), label + " unknown")
	for cmd: String in ["sit", "stand", "laugh", "wave", "bow", "cheer", "dance"]:
		check(a.emote(cmd), label + " rejected " + cmd)
		var initial_hip: float = b.get_bone_pose_position(b._ids.Traveler).y
		var initial: Quaternion = b.get_bone_pose_rotation(b._ids.GloveR)
		var turn := 0.
		var smile := 0.
		var mouth := 0.
		var t := 0.
		var n := 0
		while t < 8.:
			var dt := .021 if n % 2 else .046
			a._process(dt)
			t += dt
			n += 1
			turn = maxf(turn, initial.angle_to(b.get_bone_pose_rotation(b._ids.GloveR)))
			if b._swimmer:
				var joint: Transform3D = a.rig.global_transform * b.get_bone_global_pose(b._ids.Tail)
				var gap: float = b._swimmer._clearance(b.footing, joint, b.get_bone_pose_rotation(b._ids.Fluke), 0.)
				low = minf(low, gap)
				check(gap > -.003, label + " tail " + cmd + str(gap))
			for bone in contact:
				var segment: Transform3D = a.rig.global_transform * b.get_bone_global_pose(bone)
				var axis := segment.basis.transposed() * normal
				var gap := INF
				for vertex: Vector3 in contact[bone]:
					gap = minf(gap, axis.dot(vertex))
				gap += normal.dot(segment.origin)
				low = minf(low, gap)
				check(gap > -.003, label + " ground " + cmd + str(gap))
			if cmd == "laugh":
				smile = maxf(smile, b._eyes.get_blend_shape_value(4))
				mouth = maxf(mouth, b._eyes.get_blend_shape_value(5))
			var spread := palm.get_blend_shape_value(release)
			if a.social.action == "":
				check(is_zero_approx(spread), label + " extended fingers after " + cmd)
				check(is_zero_approx(palm.get_blend_shape_value(relax)), label + " lost grip after " + cmd)
				break
			if t < .18 or cmd != "wave":
				check(is_zero_approx(spread), label + " premature spread during " + cmd)
			elif t >= .37:
				check(is_equal_approx(spread, 1.), label + " curled wave")
			if t >= .2:
				check(is_equal_approx(palm.get_blend_shape_value(relax) + spread, float(cmd != "cheer")), label + " grip during " + cmd)
			check(not a.attire.relics.hand.visible or not a.attire.relics.hand.mesh, label + " weapon")
		if cmd == "laugh":
			check(smile > .88 and mouth > .62, label + " no laughing expression")
			check(is_zero_approx(b._eyes.get_blend_shape_value(4)) and is_zero_approx(b._eyes.get_blend_shape_value(5)), label + " laughter stuck")
		if cmd == "sit":
			var up := normal.normalized()
			var bank := Vector4(up.x, up.y, up.z, 0.)
			for surface in a.attire._hem._surfaces:
				check(is_equal_approx(surface.get_shader_parameter("hem_contact"), 1.), label + " missing seated hem contact")
				check(bank.is_equal_approx(surface.get_shader_parameter("hem_plane")), label + " hem on wrong slope")
			if a._drape._cape:
				check(is_equal_approx(a._drape._cape.get_shader_parameter("settled"), 1.), label + " missing seated cape contact")
				check(bank.is_equal_approx(a._drape._cape.get_shader_parameter("bank_plane")), label + " cape on wrong slope")
		if cmd == "sit" and not b._swimmer:
			var drop: float = initial_hip - b.get_bone_pose_position(b._ids.Traveler).y
			check(drop > .3, label + " sitting left the hips standing")
		check(turn > .16, label + " no pose " + cmd)
		check(a.social.action == ("sit" if cmd == "sit" else ""), label + " duration " + cmd)
	for follow in ["wave", ""]:
		check(a.emote("laugh"), label + " laugh interruption")
		for tick in 20:
			a._process(.033)
		if follow:
			check(a.emote(follow), label + " wave after laughing")
		else:
			a.cancel_emote()
		check(is_zero_approx(b._eyes.get_blend_shape_value(4)) and is_zero_approx(b._eyes.get_blend_shape_value(5)), label + " smile after interruption")
		a.cancel_emote()
	check(a.emote("bow"), label + " bow interruption")
	for i in 15:
		a._process(.033)
	check(a.social._settled, label + " stiff bow")
	check(a.emote("wave"), label + " interrupt bow")
	a._process(.033)
	check(not a.social._settled, label + " lingering bow")
	a.cancel_emote()
	check(a.emote("sit") and a.jump(story.jump, false) and a.social.action == "", label + " jump")
	check(not a.emote("wave"), label + " airborne")
	for i in 60:
		a._process(.033)
	for state: String in ["attack", "down", "manual_heading", "gathering"]:
		check(a.emote("wave"), label + " before " + state)
		for i in 8:
			a._process(.033)
		var spread := palm.get_blend_shape_value(release)
		check(spread > .25 and spread < .75 and is_equal_approx(palm.get_blend_shape_value(relax) + spread, 1.), label + " finger transition before " + state)
		var previous = a.get(state)
		match state:
			"attack": a.attack = 1.
			"manual_heading": a.manual_heading = Vector3.RIGHT
			_: a.set(state, true)
		a._process(.033)
		check(a.social.action == "", label + " during " + state)
		check(is_zero_approx(palm.get_blend_shape_value(release)), label + " extended fingers during " + state)
		check(is_zero_approx(palm.get_blend_shape_value(relax)), label + " late regrip during " + state)
		a.set(state, previous)
		for i in 30:
			a._process(.033)
	var weapon := PackedVector3Array()
	var mesh: Mesh = a.attire.relics.hand.mesh
	if mesh:
		for part in mesh.get_surface_count():
			weapon.append_array(mesh.surface_get_arrays(part)[Mesh.ARRAY_VERTEX])
	for hz in [30, 60, 120]:
		_seated_mount(a, model, hz, label)
		_rise(a, hz, label)
		for event in ["switch", "combat", "jump", "down"]:
			a.position = Vector3.ZERO
			a.goal = Vector3.ZERO
			a.rotation = Vector3.ZERO
			a.shadow.basis = plane
			_interrupt(a, hz, event, story.jump, label, normal, contact, weapon)
	for interrupt in ["combat", "jump", "down", "mount"]:
		check(a.emote("sit"), label + " sit before " + interrupt)
		for frame in 30:
			a._process(1. / 30.)
		a.manual_heading = Vector3.RIGHT
		a._process(1. / 30.)
		check(a.social._settled and a.social.action == "", label + " missing rise before " + interrupt)
		match interrupt:
			"combat": a.attack = 1.
			"jump": check(a.jump(story.jump, a.reduced_windup), label + " jump during rise")
			"down": a.down = true
			"mount": a.set_mount(model)
		a._process(1. / 30.)
		check(not a.social.posing() and not a.social._settled, label + " lingering rise during " + interrupt)
		a.down = false
		for frame in 60:
			a._process(1. / 30.)
	check(not a.emote("sit"), label + " mounted")
	for i in 10:
		b.speaker = Vector3.BACK * 2.
		a._process(.033)
	check(is_zero_approx(palm.get_blend_shape_value(relax)), label + " loose reins")
	a.free()
	count += 1


func _seated_mount(a: ACTOR, model: String, hz: int, label: String) -> void:
	var dt := 1. / hz
	var b = a.bones
	var context := "%s saddle at %d Hz" % [label, hz]
	check(a.emote("sit"), context + " sit")
	for frame in hz:
		a._process(dt)
	var joints := [b._ids.Traveler, b._ids.WristR]
	if b._swimmer:
		joints.append(b._ids.Fluke)
	for leg in b._legs:
		joints.append(leg.foot)
	var previous := PackedVector3Array()
	for joint in joints:
		previous.append(a.rig.global_transform * b.get_bone_global_pose(joint).origin)
	var cloth := 1.
	var presence := 0.
	var last := a.rig.position
	a.set_mount(model, not a.reduced_windup)
	for frame in ceili(.6 * hz):
		a._process(dt)
		check(not a.social.posing() and not a.emote("laugh"), context + " mounted gesture")
		if a.reduced_windup:
			check(not a.mounting, context + " unexpected takeoff")
			continue
		var weight: float = a.mount.presence
		check(weight >= presence and weight - presence <= 6.7 * dt, context + " steed appeared abruptly")
		presence = weight
		check(a.rig.position.distance_to(last) < 8. * dt, context + " rig snap")
		last = a.rig.position
		for i in joints.size():
			var p: Vector3 = a.rig.global_transform * b.get_bone_global_pose(joints[i]).origin
			var speed := previous[i].distance_to(p) / dt
			check(speed < (4. if frame == 0 else 12.), context + " %s speed %.2f" % [b.get_bone_name(joints[i]), speed])
			previous[i] = p
		if a._drape._cape:
			var sag: float = a._drape._cape.get_shader_parameter("settled")
			check(sag <= cloth and cloth - sag <= 4.2 * dt, context + " cape snapped %.3f to %.3f" % [cloth, sag])
			cloth = sag
		for surface in a.attire._hem._surfaces:
			var contact: float = surface.get_shader_parameter("hem_contact")
			if frame == 0:
				check(contact > .95, context + " lost hem contact")
			if frame * dt >= .4:
				check(is_zero_approx(contact), context + " hem still grounded")
	check(not a.mounting and a.mount.visible and not a.social._settled, context + " failed to settle")
	a.set_mount("", not a.reduced_windup)
	check(not a.emote("laugh"), context + " mid-dismount gesture")
	for frame in hz:
		a._process(dt)
	check(a.emote("laugh"), context + " laugh after dismount")
	a.cancel_emote()
	for frame in hz:
		a._process(dt)
	if not a.reduced_windup and hz == 60:
		check(a.emote("sit"), context + " interrupted sit")
		for frame in hz:
			a._process(dt)
		a.set_mount(model, true)
		for frame in 6:
			a._process(dt)
		check(a._launch_cloth > 0. and a.mounting, context + " missing lift")
		a.set_mount("")
		a._process(dt)
		check(is_zero_approx(a._launch_cloth) and not a.mounting, context + " stale lift")
		for surface in a.attire._hem._surfaces:
			check(is_zero_approx(surface.get_shader_parameter("hem_contact")), context + " hem pinned after cancellation")
		if a._drape._cape:
			check(is_zero_approx(a._drape._cape.get_shader_parameter("settled")), context + " cape pinned after cancellation")
		for frame in hz:
			a._process(dt)


func _clearance(segment: Transform3D, vertices: PackedVector3Array, normal: Vector3) -> float:
	var axis := segment.basis.transposed() * normal
	var gap := INF
	for vertex in vertices:
		gap = minf(gap, axis.dot(vertex))
	return normal.dot(segment.origin) + gap


func _interrupt(
	a: ACTOR, hz: int, event: String, jump: Dictionary, label: String, normal: Vector3,
	contact: Dictionary, weapon: PackedVector3Array
) -> void:
	var dt := 1. / hz
	var b = a.bones
	var context := "%s %s at %d Hz" % [label, event, hz]
	check(a.emote("sit"), context + " sit")
	for frame in hz:
		a._process(dt)
	var joints := [b._ids.Traveler]
	if b._swimmer:
		joints.append(b._ids.Fluke)
	for leg in b._legs:
		joints.append(leg.foot)
	var before := PackedVector3Array()
	for joint in joints:
		before.append(b.get_bone_global_pose(joint).origin)
	var foe: SparringTarget
	match event:
		"switch": a.cancel_emote()
		"combat":
			foe = SparringTarget.new()
			foe.position = a.position + Vector3.BACK * 1.55
			root.add_child(foe)
			a.gesture("attack")
			if not a.casts("attack", ""):
				a.melee_recipient = foe
		"jump": check(a.jump(jump, a.reduced_windup), context + " jump")
		"down": a.down = true
	a._process(dt)
	check(not a.social.posing(), context + " still posing")
	for i in joints.size():
		var step := before[i].distance_to(b.get_bone_global_pose(joints[i]).origin)
		check(step < 4. * dt, context + " first step %s %f" % [b.get_bone_name(joints[i]), step])
	var cloth := 1.
	var feet := INF
	var prop := INF
	var held: MeshInstance3D = a.attire.relics.hand
	for frame in ceili(.32 * hz):
		for bone in contact:
			var pose: Transform3D = a.rig.global_transform * b.get_bone_global_pose(bone)
			feet = minf(feet, _clearance(pose, contact[bone], normal))
		if held.visible and held.mesh:
			var wrist: Transform3D = a.rig.global_transform * b.get_bone_global_pose(b._ids.WristR)
			prop = minf(prop, _clearance(wrist * held.transform, weapon, normal))
		var next: float = a.social.recovery_cloth
		check(next <= cloth and cloth - next < 8. * dt, context + " cloth snapped")
		if a._drape._cape:
			check(is_equal_approx(a._drape._cape.get_shader_parameter("settled"), next), context + " loose cape")
		for surface in a.attire._hem._surfaces:
			var hem: float = surface.get_shader_parameter("hem_contact")
			check(is_equal_approx(hem, smoothstep(0., .5, next)), context + " loose skirt")
		cloth = next
		a._process(dt)
	low = minf(low, feet)
	check(feet > -.003, context + " foot clearance " + str(feet))
	check(prop > -.003 and (is_finite(prop) or a.down or weapon.is_empty()), context + " weapon clearance " + str(prop))
	check(a.social._departure.is_empty() and is_zero_approx(cloth), context + " lingering recovery")
	if foe:
		foe.free()
	a.down = false
	for frame in hz:
		a._process(dt)


func _rise(actor, hz: int, label: String) -> void:
	var b = actor.bones
	var dt := 1. / hz
	var start: Vector3 = actor.position
	check(actor.emote("sit"), label + " sit before moving")
	for frame in hz:
		actor._process(dt)
	var hip: Vector3 = b.get_bone_pose_position(b._ids.Traveler)
	var feet := PackedVector3Array()
	for leg in b._legs:
		feet.append(b.get_bone_global_pose(leg.foot).origin)
	actor.goal = start + Vector3.BACK * .18
	if hz != 60:
		actor.manual_heading = Vector3.BACK
	actor._process(dt)
	check(actor.social.action == "" and actor.social.posing(), label + " lost rise")
	check(actor.position != start, label + " delayed travel")
	check(hip.distance_to(b.get_bone_pose_position(b._ids.Traveler)) < 2. * dt, label + " first hip step at %d" % hz)
	for i in feet.size():
		var ankle: Vector3 = b.get_bone_global_pose(b._legs[i].foot).origin
		check(feet[i].distance_to(ankle) < 3. * dt, label + " first ankle step at %d" % hz)
	for frame in floori(.5 * hz):
		actor._process(dt)
	check(not actor.social.posing() and not actor.social._settled, label + " lingering seated pose")
	actor.goal = start
	for frame in hz:
		actor._process(dt)


func _capture_rise(actor: ACTOR, id: String, camera: Camera3D, stage: SubViewport, out: String) -> void:
	for frame in 12:
		actor._process(1. / 60.)
	check(actor.emote("sit"), id + " sit")
	for frame in 60:
		actor._process(1. / 60.)
	var args := OS.get_cmdline_user_args()
	var riding := "--saddle" in args
	if riding:
		var mounts: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(DATA.SHARED + "field_economy.json")).mounts
		actor.set_mount(mounts[id].model, true)
	var jumping := "--jump" in args
	if jumping:
		var stories: Array = JSON.parse_string(FileAccess.get_file_as_string(DATA.SHARED + "field_origins.json")).stories
		var story: Dictionary = stories.filter(func(h): return h.id == id)[0]
		check(actor.jump(story.jump, false), id + " seated jump")
	var moments := [0, 1, 6, 11, 16, 22, 31]
	var moving := not jumping and not riding
	var foe: SparringTarget
	if "--combat" in args:
		foe = SparringTarget.new()
		stage.add_child(foe)
		foe.position = actor.position + Vector3.BACK * 1.55
		actor.gesture("attack")
		if not actor.casts("attack", ""):
			actor.melee_recipient = foe
		moving = false
	elif "--switch" in args:
		actor.cancel_emote()
		moving = false
	elif "--down" in args:
		actor.down = true
		moments = [0, 1, 6, 11, 16, 26, 41]
		moving = false
	elif "--laugh" in args:
		check(actor.emote("laugh"), id + " laugh")
		moments = [0, 21, 42, 62, 76, 90, 105]
		moving = false
	for frame in int(moments.back()) + 1:
		if not moving and frame > 0:
			actor._process(1. / 60.)
		elif frame > 0:
			if frame % 6 == 1:
				actor.goal += Vector3.BACK * .24
			actor.manual_heading = Vector3.BACK
			actor._process(1. / 60.)
		if frame in moments:
			var focus := actor.position + Vector3.UP * actor.anchor_height * .53
			camera.size = 4.5 if riding else maxf(2.4, actor.anchor_height * 1.5)
			camera.position = focus + Vector3(2.6, 1., 2.)
			if "--face" in args:
				await RenderingServer.frame_post_draw
				focus = actor.bones.face_position()
				camera.size = .43 * actor.rig.scale.y
				camera.position = focus + Vector3(.34, .32, 2.)
			camera.look_at(focus)
			await RenderingServer.frame_post_draw
			await RenderingServer.frame_post_draw
			var path := out.path_join("%s-%02d.png" % [id, frame])
			check(not FileAccess.file_exists(path) and stage.get_texture().get_image().save_png(path) == OK, path)
	if foe:
		foe.free()


func _contact_points(a: ACTOR) -> Dictionary:
	var b = a.bones
	var contact := {}
	if b._swimmer:
		var fin: MeshInstance3D = a.rig.find_child("Fluke", true, false)
		var points := PackedVector3Array()
		for i in fin.mesh.get_surface_count():
			points.append_array(fin.mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX])
		contact[b._ids.Fluke] = points
	else:
		for leg in b._legs:
			var points := PackedVector3Array()
			for i in leg.full_boot.get_surface_count():
				for vertex in leg.full_boot.surface_get_arrays(i)[Mesh.ARRAY_VERTEX]:
					var local: Vector3 = vertex - leg.lower
					if local.y <= -.075 and not points.has(local):
						points.append(local)
			contact[leg.foot] = points
	return contact


class SparringTarget extends Node3D:
	var anchor_height := 1.7


func _deck_turns(heroes: Array, cards: Dictionary) -> void:
	var field := preload("res://field_footing.gd").new()
	for x in 14:
		for z in range(-14, 15):
			field._land[Vector2i(x, z)] = .104
	var target := SparringTarget.new()
	root.add_child(target)
	for hero in heroes:
		for path in hero.paths:
			var card: Dictionary = cards[path].duplicate()
			card.hero_id = hero.id
			card.starter_armor = card.get("starter_armor", card.armor_type)
			for offset in [-.32, -.20, -.1, .0, .10, .22]:
				var actor := ACTOR.new()
				root.add_child(actor)
				actor.ground = field
				actor.spawn({"hero_id": hero.id, "id": "0", "x": offset, "z": 0.}, false)
				actor.set_process(false)
				if actor.bones._swimmer:
					actor.free()
					break
				actor.bones.footing = actor.shoe
				actor.rotation.y = PI * .5
				actor.phase = 0.
				actor.attire.refresh([], card.role, card.title, card)
				var clearance := _turn_clearance(actor, target)
				check(is_finite(clearance) and clearance >= -.003, "%s %s at %.2f m sank %.4f m" % [hero.id, path, offset, -clearance])
				low = minf(low, clearance)
				count += 1
				actor.free()
	target.free()


func _turn_clearance(actor: ACTOR, target: Node3D) -> float:
	var contacts := _contact_points(actor)
	actor.facing_target = true
	actor.aim = actor.position + Vector3.RIGHT * 5.
	for tick in 24:
		actor._process(1. / 24.)
	target.position = actor.position + Vector3(-5., 0., .15)
	actor.aim = target.position
	actor.gesture("attack", "leaf")
	if actor.casts("attack", "leaf"):
		actor.spell_recipient = target
	var clearance := INF
	for tick in 22:
		actor._process(1. / 24.)
		for bone in contacts:
			var pose: Transform3D = actor.bones.global_transform * actor.bones.get_bone_global_pose(bone)
			for vertex: Vector3 in contacts[bone]:
				var point := pose * vertex
				clearance = minf(clearance, point.y - actor.ground.sample(point))
	check(actor.basis.z.x < -.95, "Strike failed to turn")
	return clearance


func _edges(heroes: Array, cards: Dictionary) -> void:
	var out := OS.get_environment("STUDIO_OUT")
	var grade := preload("res://homeland_grade.gd").new("kest", Vector2(-210., 0.))
	var field := preload("res://field_footing.gd").new()
	field.grades.append(grade)
	var stage := SubViewport.new()
	stage.size = Vector2i(640, 420)
	stage.own_world_3d = true
	root.add_child(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	if not out.is_empty():
		if not DirAccess.dir_exists_absolute(out) or DisplayServer.get_name() == "headless":
			check(false, "Use a fresh STUDIO_OUT directory and a rendering driver")
			stage.free()
			return
		stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
		camera.projection = Camera3D.PROJECTION_ORTHOGONAL
		camera.size = 1.85
		preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("273240"))
		for panel in [Vector2(4., 8.), Vector2(8., 17.), Vector2(17., 21.)]:
			var floor_mesh := MeshInstance3D.new()
			var surface := PlaneMesh.new()
			var from := Vector3(grade.center.x + panel.x, 0., 0.)
			var to := Vector3(grade.center.x + panel.y, 0., 0.)
			from.y = field.height(from)
			to.y = field.height(to)
			surface.size = Vector2(from.distance_to(to), 6.)
			floor_mesh.mesh = surface
			floor_mesh.position = (from + to) * .5
			floor_mesh.rotation.z = (to - from).signed_angle_to(Vector3.RIGHT, Vector3.FORWARD)
			stage.add_child(floor_mesh)
	for hero in heroes:
		var card: Dictionary = cards[hero.paths[0]]
		card.starter_armor = card.get("starter_armor", card.armor_type)
		for edge in [8, 17]:
			for side in [-1, 1]:
				for offset in [.26, .44]:
					var actor := ACTOR.new()
					stage.add_child(actor)
					actor.ground = field
					actor.spawn({"hero_id": hero.id, "id": "0", "x": grade.center.x + edge - offset * side, "z": 0.}, false)
					actor.set_process(false)
					actor.bones.footing = actor.shoe
					actor.rotation.y = side * PI * .5
					actor.phase = 0.
					actor.attire.refresh([], card.role, card.title, card)
					var label := "%s-%d-%s-%02d" % [hero.id, edge, "up" if side > 0 else "down", roundi(offset * 100.)]
					var capture := out if offset == .44 and side == 1 else ""
					await _edge_motion(actor, label, stage, camera, capture)
					actor.free()
					count += 1
	stage.free()


func _edge_motion(actor: ACTOR, label: String, stage: SubViewport, camera: Camera3D, out: String) -> void:
	var contacts := _contact_points(actor)
	var forward := actor.basis.z
	for frame in 12:
		actor._process(1. / 30.)
	for action in ["sit", "stand", "sit", "step"]:
		if action != "step":
			check(actor.emote(action), label + " rejected " + action)
		var clearance := INF
		var worst := 0
		for frame in 30:
			if action == "step" and frame % 3 == 0:
				actor.goal += forward * .24
				actor.manual_heading = forward
			actor._process(1. / 30.)
			for bone in contacts:
				var segment: Transform3D = actor.rig.global_transform * actor.bones.get_bone_global_pose(bone)
				for vertex: Vector3 in contacts[bone]:
					var point := segment * vertex
					var gap := point.y - float(actor.ground.height(point))
					if gap < clearance:
						clearance = gap
						worst = frame
			if not out.is_empty() and ((action == "stand" and frame == 0) or (action == "step" and frame in [2, 6])):
				var focus := actor.position + Vector3.UP * .31 + forward * .22
				camera.position = focus + Vector3(.58, .53, -3.)
				camera.look_at(focus)
				await RenderingServer.frame_post_draw
				await RenderingServer.frame_post_draw
				var path := out.path_join("%s-%s-%02d.png" % [label, action, frame])
				check(not FileAccess.file_exists(path) and stage.get_texture().get_image().save_png(path) == OK, path)
		print("Edge %s %s frame %d %.3f mm" % [label, action, worst, clearance * 1000.])
		low = minf(low, clearance)
		check(is_finite(clearance) and clearance > -.003, label + " ground " + action + str(clearance))
