extends SceneTree

const ACTOR := preload("res://field_actor.gd")
const JUMP := preload("res://field_jump.gd")
const CAREERS := preload("field_career_data.gd")
var failed := false


class RidingParty:
	extends Node

	var state := {"party": [{"id": "0"}], "leader": 0}
	var actors := {}
	var link := preload("res://field_link.gd").new()
	var stable := preload("res://stable.gd").new()
	var bag := {"visible": false}
	var tactics := {"pending": false}
	var spoils := {"visible": false}
	var hud = self
	var spirits = self
	var incoming_hero := ""
	var message := ""

	func _ready() -> void:
		add_child(link)
		add_child(stable)

	func departed() -> bool:
		return false

	func _field_open() -> bool:
		return true

	func notify(text: String) -> void:
		message = text

	func order(id: String) -> void:
		link.enqueue(id)


func _switch_in_air(story: Dictionary, model: String) -> void:
	var party := RidingParty.new()
	root.add_child(party)
	party.process_mode = Node.PROCESS_MODE_DISABLED
	var actor := ACTOR.new()
	party.add_child(actor)
	party.actors["0"] = actor
	actor.spawn({"id": "0", "hero_id": story.id, "x": 0., "z": 0.}, false)
	for riding in [false, true]:
		actor.set_mount(model if riding else "")
		actor._process(.016)
		for hz in [30, 60, 120]:
			var card := {"hero": story.id, "owned": true, "riding": riding}
			party.state.mount = card
			check(actor.jump(story.jump, false), "Jump refused")
			for frame in int(hz * .25):
				actor._process(1. / hz)
			party.stable.toggle()
			party.stable.toggle()
			check(not party.stable.landing_actor and party.link.orders.is_empty(), "Second toggle failed to cancel")
			party.stable.toggle()
			party.hud.incoming_hero = "other"
			party.stable._check_landing(card)
			party.hud.incoming_hero = ""
			check(not party.stable.landing_actor, "Pending handoff kept switch")
			party.stable.toggle()
			party.state.combat = true
			party.stable._check_landing(card)
			party.state.combat = false
			check(not party.stable.landing_actor, "Combat kept switch")
			party.stable.toggle()
			party.stable._check_landing({"hero": "other"})
			check(not party.stable.landing_actor, "Leader change kept switch")
			party.stable.toggle()
			for frame in 3 * hz:
				if not actor.jumping:
					break
				party.stable._check_landing(card)
				check(party.link.orders.is_empty(), "Midair mount order")
				actor._process(1. / hz)
			party.stable._check_landing(card)
			check(party.link.orders == ["mount:off" if riding else "mount:ride:" + story.id], "Unexpected landing orders")
			check(party.link.changing_mount(), "Queued order missing")
			party.link.orders.clear()
	party.free()


class DockEdge:
	extends "res://field_footing.gd"

	func sample(at: Vector3) -> float:
		return .039 * smoothstep(-.3, .3, at.z)


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, issue: String) -> void:
	if not ok:
		failed = true
		push_error(issue)


func _camera(profile: Dictionary, hz: int, riding: bool) -> void:
	var jump := preload("res://field_jump.gd").new(profile, false)
	if riding:
		jump.saddle()
	else:
		jump.match_stride(0. if profile.style == "fenn" else 1.)
	var previous := Vector2.ZERO
	var speed := Vector2.ZERO
	var peak := Vector2.ZERO
	var acceleration := Vector2.ZERO
	var height := 0.
	for frame in ceili(jump._duration * hz) + 2:
		var active := jump.advance(1. / hz)
		var sample := Vector2(jump.lift, jump.camera_lift()) if active else Vector2.ZERO
		var velocity := (sample - previous) * hz
		peak = peak.max(velocity.abs())
		acceleration = acceleration.max((velocity - speed).abs() * hz)
		previous = sample
		speed = velocity
		height = maxf(height, sample.y)
		check(sample.y >= 0. and sample.y <= jump._height + .0001, "camera outside jump")
		check(absf(sample.x - sample.y) < .21, "jump outside camera framing")
	var label := "%s %d Hz riding=%s speed %.2f to %.2f acceleration %.2f to %.2f" % [profile.style, hz, riding, peak.x, peak.y, acceleration.x, acceleration.y]
	print(label)
	check(peak.y < peak.x and acceleration.y < acceleration.x, label)
	check(height > .98 * jump._height and previous == Vector2.ZERO, label)


func _impulse(actor: ACTOR, profile: Dictionary, reduced: bool) -> void:
	var bones: Skeleton3D = actor.bones
	var hip: Vector3 = Vector3.UP * bones._hip
	var dt: float = profile.duration / 200.
	check(actor.jump(profile, reduced), profile.style + " jump refused")
	var heights := PackedFloat64Array()
	var peak_shadow := 0.
	var material := actor.shadow.material_override as ShaderMaterial
	for index in 201:
		actor._process(dt)
		var body: Transform3D = bones.get_bone_global_pose(bones._ids.Traveler)
		heights.append(bones.to_global(body * hip).y)
		peak_shadow = maxf(peak_shadow, material.get_shader_parameter("lift"))
	check(peak_shadow > .95 * profile.height * (.44 if reduced else 1.), "Missing shadow lift " + profile.style)
	check(material.get_shader_parameter("lift") == 0., "Shadow did not settle " + profile.style)
	var largest := 0.
	for contact in [JUMP.TAKEOFF, JUMP.TOUCHDOWN]:
		var event := roundi(contact * 200.) - 1
		var approach := (heights[event] - heights[event - 1]) / dt
		var leave := (heights[event + 1] - heights[event]) / dt
		largest = maxf(largest, absf(leave - approach))
	var label := "%s reduced=%s contact speed change %.3f m/s" % [profile.style, reduced, largest]
	print(label)
	check(largest < 1.5, label)


func _channel_jump(actor: ACTOR, profile: Dictionary, casting: bool) -> void:
	var label: String = profile.style + (" casting" if casting else " gathering")
	var dt: float = profile.duration / 60.
	var contacts := []
	check(actor.jump(profile, false), label + " jump refused")
	if not actor.jumping:
		return
	actor.bones.leap.contact.connect(func(landed): contacts.append(landed))
	for tick in 30:
		actor._process(dt)
	var height := actor.rig.position.y
	actor.channel("" if casting else "mint", {"id": "mint", "x": .4, "z": 0.}, casting)
	actor._process(dt)
	check(actor.jumping and actor.rig.position.y > height * .9, label + " cut the arc short")
	for tick in 32:
		actor._process(dt)
		if actor.jumping:
			check(actor.bones.job.weight == 0., label + " started work in flight")
	check(contacts == [false, true] and not actor.jumping, label + " lost ground contact")
	check(actor.bones.charge > .5 if casting else actor.bones.job.weight > 0., label + " lost action")
	actor.channel("", {}, false)
	for tick in 60:
		actor._process(dt)


func _release_mounts(stories: Array, offers: Dictionary) -> void:
	var actors := []
	var departures := []
	for story in stories:
		for reduced in [true, false]:
			var actor := ACTOR.new()
			root.add_child(actor)
			actors.append(actor)
			actor.set_process(false)
			actor.spawn({"id": "0", "hero_id": story.id, "x": 0., "z": 0.}, false)
			actor.reduced_windup = reduced
			actor.set_mount(offers[story.id].model)
			actor._process(.016)
			var animal: Node3D = actor.mount
			var pose := animal.global_transform
			actor.set_mount("")
			departures.append(weakref(animal))
			actor.position.x += 2.
			check(animal.visible and animal.global_transform.is_equal_approx(pose), story.id + " departure followed rider")
			check(not animal.hoofbeat.has_connections(), story.id + " hoof sounds still linked")
			for part in animal.find_children("*", "MeshInstance3D", true, false):
				if part.visible:
					check(part.material_override is ShaderMaterial and part.cast_shadow == GeometryInstance3D.SHADOW_CASTING_SETTING_OFF, story.id + " retained opaque mesh")
	await create_timer(.34).timeout
	await process_frame
	for ref in departures:
		check(ref.get_ref() == null, "Departed mount still present")
	for actor in actors:
		actor.free()


func _saddle_jump(story: Dictionary, model: String, hz: int) -> void:
	var party := RidingParty.new()
	root.add_child(party)
	party.process_mode = Node.PROCESS_MODE_DISABLED
	var actor := ACTOR.new()
	party.add_child(actor)
	party.actors["0"] = actor
	actor.spawn({"id": "0", "hero_id": story.id, "x": 0., "z": 0.}, false)
	var dt := 1. / hz
	actor._process(dt)
	const Pending := preload("res://expedition.gd").SaddleJump
	var request := Pending.new()
	actor.set_mount(model, true)
	check(not actor.jump(story.jump, false), model + " jumped during the rise")
	for cancel in ["menu", "handoff", "down", "dismount", "leader"]:
		check(request.buffer(actor), model + " failed to buffer")
		party.hud.incoming_hero = "other" if cancel == "handoff" else ""
		actor.down = cancel == "down"
		if cancel == "dismount":
			party.link.enqueue("mount:off")
		if cancel == "leader":
			party.state.party[0].id = "1"
		check(not request.ready(party, cancel != "menu") and not request.pending, model + " kept jump after " + cancel)
		party.hud.incoming_hero = ""
		actor.down = false
		party.link.orders.clear()
		party.state.party[0].id = "0"
	var launched: Array[bool] = []
	for frame in 2 * hz:
		if frame in [0, roundi(.24 * hz), roundi(.45 * hz)]:
			check(request.buffer(actor), model + " lost space during mounting")
		if request.pending and request.ready(party, true):
			check(frame * dt <= .5 + dt + .0001, model + " delayed buffered jump")
			check(not actor.mounting and actor.mount.presence == 1., model + " launched before seated")
			check(actor.jump(story.jump, false), model + " refused buffered jump")
			actor.bones.leap.contact.connect(func(landing: bool): launched.append(landing))
		if actor.mounting:
			check(request.pending != 0, model + " lost buffered jump before seating")
		actor._process(dt)
	check(launched == [false, true], model + " expected one jump " + str(launched))
	party.free()


func _mount_up(story: Dictionary, model: String, hz: int) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": story.id, "x": 0., "z": 0.}, false)
	var dt := 1. / hz
	for interrupt in [false, true]:
		var label := "%s %d Hz mounting" % [model, hz]
		for i in int(.3 * hz):
			if interrupt:
				actor.goal.z += 3.2 * dt
			actor._process(dt)
		if interrupt:
			check(actor.position.z > .25, label + " did not walk")
		var hand: int = actor.bones._ids.WristR
		var wrist: Vector3 = actor.rig.transform * actor.bones.get_bone_global_pose(hand).origin
		var previous := actor.rig.position
		var peak := 0.
		actor.set_mount(model, true)
		check(not actor.mount.visible, label + " appeared before takeoff")
		var sole := actor.shadow.material_override as ShaderMaterial
		check(actor.shadow.visible and sole.get_shader_parameter(&"presence") == 1., label + " no first contact")
		var last_weight := 0.
		for i in int(hz * (.32 if interrupt else .6)):
			if interrupt:
				actor.goal.z += 6.4 * dt
			actor._process(dt)
			var weight: float = actor.mount._shade.get_shader_parameter(&"presence")
			check(weight >= last_weight and weight - last_weight <= 6.7 * dt, label + " shadow snapped")
			check(is_equal_approx(sole.get_shader_parameter(&"presence") + weight, 1.), label + " missing contact")
			check(actor.shadow.visible == (weight < 1.) and actor.mount.visible == (weight > 0.), label + " visibility")
			if weight < 1.:
				check(is_equal_approx(actor._shadow_lift, maxf(0., actor.rig.position.y)), label + " detached shadow")
			if actor._mount_time >= .18 and actor._mount_time < .22:
				check(weight > .35, label + " no support during lift")
			last_weight = weight
			var point: Vector3 = actor.rig.transform * actor.bones.get_bone_global_pose(hand).origin
			check(point.distance_to(wrist) < 12. * dt, label + " wrist snapped at " + str(i))
			check(actor.rig.position.distance_to(previous) < 8. * dt, label + " pelvis snapped")
			wrist = point
			previous = actor.rig.position
			peak = maxf(peak, previous.y)
		check(actor.mount.visible, label + " missing mount")
		if not interrupt:
			check(peak > previous.y + .06 and actor._takeoff.is_empty(), label + " failed to settle")
			check(actor.mount._finishes.is_empty(), label + " coat not restored")
		actor.set_mount("")
		check(actor._takeoff.is_empty() and actor.rig.position.is_equal_approx(previous), label + " release snapped")
		var returning: float = sole.get_shader_parameter(&"presence")
		check(is_equal_approx(returning + last_weight, 1.), label + " departure dropped contact")
		for i in hz:
			actor._process(dt)
			var current: float = sole.get_shader_parameter(&"presence")
			check(current >= returning and current - returning <= 8.34 * dt, label + " rider shadow snapped")
			returning = current
		check(actor.rig.position.is_zero_approx(), label + " failed to return to ground")
		check(actor.shadow.visible and sole.get_shader_parameter(&"presence") == 1., label + " lost rider shadow")
	actor.free()


func _step_down(story: Dictionary, model: String, hz: int) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": story.id, "x": 0., "z": 0.}, false)
	var dt := 1. / hz
	var rest := actor.rig.transform
	var label := "%s %d Hz step down" % [model, hz]
	var timing := {"": 0., "strike": .3, "cast": .1, "mend": .43, "guard": .7, "down": .3}
	for interrupt in timing:
		actor.set_mount(model)
		for i in 5:
			actor._process(dt)
		var steed = actor.mount
		var seat := actor.rig.transform
		var start := actor.position
		actor.set_mount("", true)
		for i in hz:
			actor._process(dt)
			var t := (i + 1) * dt
			check(actor.position.is_equal_approx(start), label + " moved the actor")
			if absf(t - .2) < .01:
				check(steed.presence == 1. and actor.rig.position.y > seat.origin.y, label + " lost support")
			if t >= .19 and t <= .27 and actor.bones._legs.size() == 2:
				var foot: int = actor.bones._legs[1].foot
				var ankle: Vector3 = actor.rig.transform * actor.bones.get_bone_global_pose(foot).origin
				var clearance: Vector3 = ankle - steed.seat.origin
				check(clearance.z < -.45 and clearance.y > .12, label + " trailing toe " + str(clearance))
				if t >= .265:
					check(clearance.x < 0., label + " did not cross the saddle")
			if interrupt and t >= timing[interrupt]:
				var before := actor.rig.position
				var shadow: float = actor.shadow.material_override.get_shader_parameter(&"presence")
				match interrupt:
					"cast":
						actor.channel("", {}, true)
					"down":
						actor.down = true
					_:
						actor.gesture(interrupt)
				actor._process(dt)
				var shift := actor.rig.position.distance_to(before)
				print("Step,", model, ",", hz, ",", interrupt, ",", shift)
				check(shift < 6. * dt, label + " snapped on " + interrupt)
				var presence: float = actor.shadow.material_override.get_shader_parameter(&"presence")
				check(presence >= shadow and presence - shadow <= 8.34 * dt, label + " shadow on " + interrupt)
				check(not actor._step_mount and not actor._seat_pose.is_empty(), label + " missed transition")
				if interrupt == "strike":
					check(actor.attack > 0., label + " blocked strike")
				if interrupt == "cast":
					actor.channel("", {}, false)
				for frame in hz:
					actor._process(dt)
					check(actor.rig.position.y >= -.001, label + " below ground")
				check(actor._seat_pose.is_empty(), label + " stuck above ground")
				break
			if absf(t - .5) < .01:
				check(actor.rig.position.x < -.4 and steed.presence < .4, label + " failed to clear saddle")
		if interrupt != "down":
			check(actor.rig.transform.is_equal_approx(rest), label + " failed to settle")
		if not interrupt:
			check(steed.is_queued_for_deletion(), label + " did not dismiss mount")
	actor.free()


func _dismount(story: Dictionary, model: String, hz: int) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": story.id, "x": 0., "z": 0.}, false)
	var dt := 1. / hz
	var rest := actor.rig.transform
	for phase in [0., .23, .5, .78]:
		var label := "%s %d Hz departure %.2f" % [model, hz, phase]
		actor.set_mount(model)
		for i in 5:
			actor._process(dt)
		if phase > 0.:
			check(actor.jump(story.jump, false), label + " jump refused")
			for i in hz * 2:
				actor._process(dt)
				if actor.jumping and actor.bones.leap.flight >= phase:
					break
			check(actor.jumping, label + " missed flight")
		var seat := actor.rig.transform
		var hip: int = actor.bones._ids.Traveler
		var pivot: Vector3 = Vector3.UP * actor.bones._hip
		var start: Vector3 = seat * (actor.bones.get_bone_global_pose(hip) * pivot)
		actor.set_mount("")
		check(not actor.mount and not actor.bones.riding and not actor.jumping, label + " still mounted")
		check(actor.rig.transform.is_equal_approx(seat), label + " snapped on release")
		if phase == .5:
			actor.gesture("strike")
			check(actor.attack == 1., label + " attack refused")
		actor._process(dt)
		var next: Vector3 = actor.rig.transform * (actor.bones.get_bone_global_pose(hip) * pivot)
		check(next.distance_to(start) < 7. * dt, label + " snapped on first step")
		if phase == .23:
			check(actor.rig.position.y > seat.origin.y, label + " lost upward momentum")
		for i in hz:
			actor._process(dt)
			check(actor.rig.position.y >= -.001, label + " below floor")
		check(actor.shadow.material_override.get_shader_parameter(&"lift") == 0., label + " shadow stayed airborne")
		check(actor.rig.transform.is_equal_approx(rest) and actor._seat_pose.is_empty(), label + " did not settle")
	actor.free()


func _dismount_gear(card: Dictionary, model: String, hz: int) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
	card.starter_armor = card.get("starter_armor", card.armor_type)
	actor.attire.refresh(CAREERS.fitted(card), card.role, card.title, card)
	var dt := 1. / hz
	var gear = actor.attire.relics
	var offhand: MeshInstance3D = gear.harness._left
	var held: bool = offhand.mesh != null and not gear.harness.back_accessory()
	for action in ["idle", "cargo", "strike", "mend", "guard", "cast"]:
		var label := "%s %d Hz dismount %s" % [model, hz, action]
		if action == "cargo":
			actor.carry("alden", false)
		actor.set_mount(model)
		for i in 5:
			actor._process(dt)
		check(not gear.hand.visible and not (held and offhand.visible), label + " occupied reins")
		actor.set_mount("")
		if action == "cast":
			actor.channel("", {}, true)
		elif action in ["strike", "mend", "guard"]:
			actor.gesture(action)
		var early := false
		for i in hz:
			actor._process(dt)
			if i == 0 and action not in ["idle", "cargo"]:
				check(gear.hand.visible and (not held or offhand.visible), label + " delayed gear")
			if action in ["idle", "cargo"] and not actor._seat_pose.is_empty():
				early = early or gear.hand.visible or (held and offhand.visible) or (actor.cargo and actor.cargo.visible)
		check(not early, label + " drew gear while leaving saddle")
		if action == "cargo":
			check(actor.cargo.visible and not gear.hand.visible, label + " lost parcel")
			actor.carry("", false)
		else:
			check(gear.hand.visible and (not held or offhand.visible), label + " lost gear")
		actor.channel("", {}, false)
	actor.free()


func _airborne_knockdown(story: Dictionary, model: String, hz: int) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": story.id, "x": 0., "z": 0.}, false)
	var dt := 1. / hz
	for riding in [false, true]:
		for phase in [.23, .5, .78]:
			var label := "%s %d Hz mounted=%s fall %.2f" % [story.id, hz, riding, phase]
			actor.set_mount(model if riding else "")
			for tick in 5:
				actor._process(dt)
			check(actor.jump(story.jump, false), label + " jump refused")
			for tick in 2 * hz:
				actor._process(dt)
				if actor.jumping and actor.bones.leap.flight >= phase:
					break
			var start := actor.rig.position.y
			check(start > .2, label + " missed jump")
			actor.down = true
			actor.set_mount("")
			actor._process(dt)
			check(absf(actor.rig.position.y - start) < 7. * dt, label + " snapped to ground")
			if phase == .23:
				check(actor.rig.position.y > start, label + " lost upward momentum")
			check(not actor.jump(story.jump, false), label + " jumped while down")
			for tick in 2 * hz:
				actor._process(dt)
			check(not actor.jumping and actor.bones.fallen == 1., label + " failed to settle")
			actor.down = false
			for tick in hz:
				actor._process(dt)
			check(actor.rig.position.is_zero_approx() and actor.bones.fallen == 0., label + " failed to revive")
	actor.free()


func _run() -> void:
	var folder := ProjectSettings.globalize_path(CAREERS.SHARED)
	var data = JSON.parse_string(FileAccess.get_file_as_string(folder.path_join("field_origins.json")))
	if not data is Dictionary or not data.get("stories"):
		push_error("Missing field origins")
		quit(1)
		return
	if OS.get_cmdline_user_args().is_empty() or "--unload-grade" in OS.get_cmdline_user_args():
		for story in data.stories:
			_unload_grade(story.jump)
		if "--unload-grade" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--lynx-tail" in OS.get_cmdline_user_args():
		var vara: Array = data.stories.filter(func(story): return story.id == "vara")
		if vara.size() != 1:
			push_error("Missing Vara jump")
			quit(1)
			return
		for hz in [30, 60, 120]:
			_lynx_tail(vara[0].jump, hz)
			_turn("lynx", hz)
		if "--lynx-tail" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--air-strike" in OS.get_cmdline_user_args():
		for story in data.stories:
			for hz in [30, 60, 120]:
				_air_strike(story, hz)
		if "--air-strike" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--foot-bridge" in OS.get_cmdline_user_args():
		for story in data.stories:
			for hz in [30, 60, 120]:
				_foot_bridge(story.jump, hz)
		if "--foot-bridge" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--jump-turns" in OS.get_cmdline_user_args():
		for story in data.stories:
			if story.id != "fenn":
				for hz in [30, 60, 120]:
					for side in [-1., 1.]:
						_jump_turn(story.jump, hz, side)
		if "--jump-turns" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--running" in OS.get_cmdline_user_args():
		for story in data.stories:
			if story.id != "fenn":
				_running_rates(story.jump)
		quit(int(failed))
		return
	if OS.get_cmdline_user_args().is_empty() or "--camera" in OS.get_cmdline_user_args():
		for story in data.stories:
			for hz in [30, 60, 120]:
				_camera(story.jump, hz, false)
				_camera(story.jump, hz, true)
		if "--camera" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--impulse" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for story in data.stories:
			var hero := ACTOR.new()
			root.add_child(hero)
			hero.set_process(false)
			hero.spawn({"id": "0", "hero_id": story.id, "x": 0., "z": 0.}, false)
			for reduced in [false, true]:
				for tick in 30:
					hero._process(1. / 60.)
				_impulse(hero, story.jump, reduced)
			for casting in [true, false]:
				_channel_jump(hero, story.jump, casting)
			hero.free()
		if "--impulse" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	var economy = JSON.parse_string(FileAccess.get_file_as_string(folder.path_join("field_economy.json")))
	if "--interrupt-step" in OS.get_cmdline_user_args():
		for story in data.stories:
			for hz in [30, 60, 120]:
				_step_down(story, economy.mounts[story.id].model, hz)
		quit(int(failed))
		return
	if "--air-fall" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for story in data.stories:
			for hz in [30, 60, 120]:
				_airborne_knockdown(story, economy.mounts[story.id].model, hz)
		if "--air-fall" in OS.get_cmdline_user_args():
			print("Airborne knockdowns checked for ", data.stories.size(), " origins")
			quit(int(failed))
			return
	if "--saddle-jump" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for story in data.stories:
			for hz: int in [30, 60, 120]:
				_saddle_jump(story, economy.mounts[story.id].model, hz)
		if "--saddle-jump" in OS.get_cmdline_user_args():
			print("Saddle jumps checked for ", data.stories.size(), " origins")
			quit(int(failed))
			return
	if "--dismount" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		await _release_mounts(data.stories, economy.mounts)
		for card in CAREERS.roster():
			for hz in [30, 60, 120]:
				_dismount_gear(card, economy.mounts[card.id].model, hz)
		for story in data.stories:
			for hz in [30, 60, 120]:
				_mount_up(story, economy.mounts[story.id].model, hz)
				_step_down(story, economy.mounts[story.id].model, hz)
				_dismount(story, economy.mounts[story.id].model, hz)
		if "--dismount" in OS.get_cmdline_user_args():
			print("Dismounts checked for ", data.stories.size(), " origins")
			quit(int(failed))
			return
	if "--bank-turn" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for story in data.stories:
			for rate in [30, 60, 120]:
				_bank_turn(story.jump, economy.mounts[story.id].model, rate)
			_bank_turn(story.jump, economy.mounts[story.id].model, 60, true)
		if "--bank-turn" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--bend-jump" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for story in data.stories:
			for rate in [30, 60, 120]:
				for yaw in [-2., 2.]:
					for turn in ["continuous", "midair", "reverse"]:
						_bend_jump(economy.mounts[story.id].model, story.jump, rate, yaw, turn)
		if "--bend-jump" in OS.get_cmdline_user_args():
			print("Turning jumps checked for ", data.stories.size(), " origins")
			quit(int(failed))
			return
	if "--rein-back" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for card in CAREERS.roster():
			for rate in [30, 60, 120]:
				_rein_back(card, economy.mounts[card.id].model, rate)
		if "--rein-back" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--reverse" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for card in CAREERS.roster():
			for rate in [30, 60, 120]:
				_rider_reversal(card, economy.mounts[card.id].model, rate)
		for entry in economy.mounts.values():
			for rate in [30, 60, 120]:
				for speed in [1.4674, 1.7, 6.67]:
					_reverse_stride(entry.model, rate, speed)
		if "--reverse" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--tail-settle" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for entry in economy.mounts.values():
			for rate in [30, 60, 120]:
				_tail_settle(entry.model, rate)
		if "--tail-settle" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--canter-lead" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for entry in economy.mounts.values():
			for rate in [30, 60, 120]:
				_canter_lead(entry.model, rate)
		if "--canter-lead" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--switch-in-air" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for story in data.stories:
			_switch_in_air(story, economy.mounts[story.id].model)
		if "--switch-in-air" in OS.get_cmdline_user_args():
			print("Mount switches checked for ", data.stories.size(), " origins")
			quit(int(failed))
			return
	if "--bracers" in OS.get_cmdline_user_args() or OS.get_cmdline_user_args().is_empty():
		for card in CAREERS.roster():
			card.starter_armor = card.get("starter_armor", card.armor_type)
			var profile: Dictionary = data.stories.filter(func(story): return story.id == card.id)[0].jump
			var materials := [card.starter_armor]
			for piece in economy.equipment:
				if piece.slot == "wrists" and piece.role == card.role and piece.armor_type not in materials:
					materials.append(piece.armor_type)
			for material in materials:
				for appearance in ["000000", "100000", "200000", "300000"]:
					_bracers(card, profile, economy.mounts[card.id].model, appearance, material)
		if "--bracers" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--mounted-classes" in OS.get_cmdline_user_args():
		var founders := CAREERS.roster()
		var careers := CAREERS.classes(founders)
		for founder in founders:
			var profile: Dictionary = data.stories.filter(func(story): return story.id == founder.id)[0].jump
			for path in founder.paths:
				var card: Dictionary = careers[path].duplicate()
				card.starter_armor = card.get("starter_armor", card.armor_type)
				print("Mounted class ", founder.id, " ", path, " ", card.starter_armor)
				_rider_contact(card, profile, economy.mounts[founder.id].model, 60, "000000", [1., 1., 4.], CAREERS.fitted(card))
		if "--mounted-classes" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if "--impact" in OS.get_cmdline_user_args():
		for card in CAREERS.roster():
			card.starter_armor = card.get("starter_armor", card.armor_type)
			var profile: Dictionary = data.stories.filter(func(story): return story.id == card.id)[0].jump
			_rider_contact(card, profile, economy.mounts[card.id].model, 30)
		quit(int(failed))
		return
	if OS.get_cmdline_user_args().is_empty() or "--standing-turns" in OS.get_cmdline_user_args():
		for card in CAREERS.roster():
			card.starter_armor = card.get("starter_armor", card.armor_type)
			var profile: Dictionary = data.stories.filter(func(story): return story.id == card.id)[0].jump
			for rate in [30, 60, 120]:
				for side in [-1., 1.]:
					_standing_turn(card, profile, economy.mounts[card.id].model, rate, side)
		if "--standing-turns" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--yaw-landings" in OS.get_cmdline_user_args():
		for card in CAREERS.roster():
			card.starter_armor = card.get("starter_armor", card.armor_type)
			var model: String = economy.mounts[card.id].model
			var profile: Dictionary = data.stories.filter(func(story): return story.id == card.id)[0].jump
			for rate in [30, 60, 120]:
				for side in [-1., 1.]:
					_yaw_landing(card, profile, model, rate, "orbit", side)
					_yaw_landing(card, profile, model, rate, "reverse", side)
				if rate == 60:
					_yaw_landing(card, profile, model, rate, "W+D", -1.)
					_yaw_landing(card, profile, model, rate, "W+A", 1.)
					_yaw_landing(card, profile, model, rate, "E", 1.)
		if "--yaw-landings" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--first-stance" in OS.get_cmdline_user_args():
		for entry in economy.mounts.values():
			for rate in [30, 60, 120]:
				for speed in [1.47, 2.5, 3.4, 4.2, 6.67]:
					for axis in [Vector3.BACK, Vector3.FORWARD, Vector3.RIGHT, Vector3(1., 0., 1.).normalized(), Vector3(-1., 0., 1.).normalized()]:
						_first_stance(entry.model, rate, speed, axis, false)
					_first_stance(entry.model, rate, speed, Vector3.BACK, true)
				for turn in [-4.5, 4.5]:
					_first_stance(entry.model, rate, 6.67, Vector3.BACK, false, turn)
		if "--first-stance" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	if OS.get_cmdline_user_args().is_empty() or "--walk-only" in OS.get_cmdline_user_args():
		for entry in economy.mounts.values():
			for rate in [30, 60, 120]:
				for speed in [.72, 1.47, 2.5]:
					_mounted_walk(entry.model, rate, speed)
		if "--walk-only" in OS.get_cmdline_user_args():
			quit(int(failed))
			return
	var running_landings := "--run-landings" in OS.get_cmdline_user_args()
	var walking_landings := "--walk-landings" in OS.get_cmdline_user_args()
	var resume_contact := "--resume-contact" in OS.get_cmdline_user_args()
	var interrupted := "--interrupted-turns" in OS.get_cmdline_user_args()
	var uneven_turns := "--uneven-turns" in OS.get_cmdline_user_args()
	var walking_turns := uneven_turns or "--walk-turns" in OS.get_cmdline_user_args()
	var steering := "--steer-landings" in OS.get_cmdline_user_args()
	var stop_on_contact := "--landing-stops" in OS.get_cmdline_user_args()
	var all := OS.get_cmdline_user_args().is_empty()
	if all or "--canter-steering" in OS.get_cmdline_user_args():
		for card in CAREERS.roster():
			for rate in [30, 60, 120]:
				await _canter_steering(card, economy.mounts[card.id].model, rate)
		if not all:
			quit(int(failed))
			return
	if resume_contact or interrupted or running_landings or walking_landings or walking_turns or steering or stop_on_contact or all:
		for card in CAREERS.roster():
			var model: String = economy.mounts[card.id].model
			var rider := ACTOR.new()
			root.add_child(rider)
			rider.set_process(false)
			rider.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
			rider.set_mount(model)
			rider._process(.016)
			var soles := {}
			for leg in rider.mount._legs:
				soles[leg] = leg.contact - leg.rest
			var profile: Dictionary = data.stories.filter(func(story): return story.id == card.id)[0].jump
			for rate in [30, 60, 120]:
				if stop_on_contact or all:
					_contact_stop(rider, profile, model, rate, soles)
				if resume_contact or stop_on_contact or all:
					_landing_stop(rider, profile, model, rate, soles)
				if resume_contact or interrupted or all:
					var pauses := [1, 2, 3, 4, 5] if interrupted or all else [1]
					for pause in pauses:
						_bend_contact(rider, model, rate, soles, 1.4674, true, card.id, pause)
				if walking_turns or all:
					for speed in [.36, .72, 1.4674, 2.5]:
						_bend_contact(rider, model, rate, soles, speed, uneven_turns)
						if uneven_turns or all:
							_bend_contact(rider, model, rate, soles, speed, true, card.id)
				if running_landings or all:
					_moving_landing(rider, profile, model, rate, soles)
					_moving_landing(rider, profile, model, rate, soles, 6.67)
				if walking_landings or all:
					for speed in [.72, 1.4674, 2., 2.25, 2.5, 2.75, 2.9]:
						_moving_landing(rider, profile, model, rate, soles, speed)
			if steering or all:
				for rate in [30, 60, 120]:
					for phase in [.5, .8, .96, .99]:
						_moving_landing(rider, profile, model, rate, soles, 0., phase)
			rider.free()
		if not all:
			quit(int(failed))
			return
	if "--brake-turn" in OS.get_cmdline_user_args():
		for card in CAREERS.roster():
			for rate in [30, 60, 120]:
				_brake_turn(card, economy.mounts[card.id].model, rate)
		quit(int(failed))
		return
	if "--conversation-only" in OS.get_cmdline_user_args():
		for card in CAREERS.roster():
			card.starter_armor = card.get("starter_armor", card.armor_type)
			for rate in [30, 60, 120]:
				await _conversation(card, "", rate, -1.74)
				for bearing in [-1.74, 0.44, 1.74]:
					await _conversation(card, economy.mounts[card.id].model, rate, bearing)
		quit(int(failed))
		return
	if "--ride-only" in OS.get_cmdline_user_args():
		for card in CAREERS.roster():
			card.starter_armor = card.get("starter_armor", card.armor_type)
			var actor := ACTOR.new()
			root.add_child(actor)
			actor.set_process(false)
			actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
			actor.attire.refresh([], card.role, card.title, card)
			var profile: Dictionary = data.stories.filter(func(story): return story.id == card.id)[0].jump
			_ride(actor, profile, economy.mounts[card.id].model)
			actor.free()
		quit(int(failed))
		return
	var standing_only := "--standing-jumps" in OS.get_cmdline_user_args()
	var ride_only := "--ride-bridge" in OS.get_cmdline_user_args()
	var bridge_only := ride_only or "--bridge-only" in OS.get_cmdline_user_args()
	if ride_only or all:
		_saddle_support()
	var stag_only := "--stag-landing" in OS.get_cmdline_user_args()
	var contacts_only := "--contacts-only" in OS.get_cmdline_user_args()
	for entry in economy.mounts.values():
		if contacts_only or bridge_only or standing_only or stag_only:
			break
		for rate in [30, 60, 120]:
			_short_pivot(entry.model, rate)
			for surface in ["flat", "dock", "hill"]:
				_pivot(entry.model, rate, surface, false)
				_pivot(entry.model, rate, surface, true)
	if "--pivot-only" in OS.get_cmdline_user_args():
		for card in CAREERS.roster():
			for rate in [30, 60, 120]:
				_pivot_contact(card, economy.mounts[card.id].model, rate)
		quit(int(failed))
		return
	var profiles := {}
	for story in data.stories:
		profiles[story.id] = story.get("jump", {})
	var roster := CAREERS.roster()
	check(not roster.is_empty() and profiles.size() == roster.size(), "Inconsistent origin roster")
	for card in roster:
		if stag_only and economy.mounts[card.id].model != "stag":
			continue
		var profile: Dictionary = profiles.get(card.id, {})
		if profile.get("style") != card.id or profile.get("height", 0.) <= 0. or profile.get("duration", 0.) <= 0.:
			check(false, card.id + " missing jump profile")
			continue
		card.starter_armor = card.get("starter_armor", card.armor_type)
		if ride_only or all:
			for rate in [30, 60, 120]:
				_bridge_ride(profile, economy.mounts[card.id].model, rate)
		if ride_only:
			continue
		if standing_only or all:
			if not economy.mounts.has(card.id):
				check(false, card.id + " missing standing mount")
				continue
			var model: String = economy.mounts[card.id].model
			for rate in [30, 60, 120]:
				for restrained in [false, true]:
					_standing_jump(model, profile, rate, restrained)
			_standing_jump(model, profile, 60, false, true)
		if standing_only:
			continue
		if not contacts_only and economy.mounts.has(card.id):
			for rate in [30, 60, 120]:
				_bridge_jump(profile, economy.mounts[card.id].model, rate)
			_bridge_jump(profile, economy.mounts[card.id].model, 60, true)
		if bridge_only or stag_only:
			continue
		if economy.mounts.has(card.id):
			var ride: String = economy.mounts[card.id].model
			for rate in [30, 60, 120]:
				_rider_contact(card, profile, ride, rate)
			for timing in [[1., 1., 4.], [1., 1., 6., 1., 1., 2.]]:
				_rider_contact(card, profile, ride, 60, "000000", timing)
			for appearance in ["100000", "200000", "300000"]:
				_rider_contact(card, profile, ride, 60, appearance)
		if contacts_only:
			continue
		var actor := ACTOR.new()
		root.add_child(actor)
		actor.set_process(false)
		actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
		actor.attire.refresh([], card.role, card.title, card)
		for tick in 15:
			actor._process(1. / 60.)
		var normal := _arc(actor, profile, false)
		var reduced := _arc(actor, profile, true)
		check(absf(normal - profile.height) < .002, card.id + " missed configured height")
		check(reduced > 0. and reduced < normal, card.id + " ignored reduced motion")
		if economy.mounts.has(card.id):
			var model: String = economy.mounts[card.id].model
			_ride(actor, profile, model)
		if not actor.bones._swimmer:
			_running_rates(profile)
			for rate in [30, 60, 120]:
				for reverse in [false, true]:
					for late in [false, true]:
						for turn in [-1, 0, 1]:
							_hillside(profile, rate, reverse, turn, late)
							if rate == 60:
								_hillside(profile, rate, reverse, turn, late, .5)
								_hillside(profile, rate, reverse, turn, late, -.5)
		_interruptions(actor, profile)
		actor.free()
		print("%s jump %.3f m, reduced %.3f m" % [card.id, normal, reduced])
	quit(1 if failed else 0)


func _brake_turn(card: Dictionary, model: String, rate: int) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
	actor.set_mount(model)
	var saddle = actor.mount
	var dt := 1. / rate
	actor._process(dt)
	var torso: int = actor.bones.find_bone("Traveler")
	var seated: Quaternion = actor.bones.get_bone_pose_rotation(torso)
	var fit := Vector3.ZERO
	var recovery := 0.
	var peak_pitch := 0.
	var soles := {}
	for leg in saddle._legs:
		soles[leg] = leg.contact - leg.rest
	var slide := 0.
	var pairs := 0
	for direction in [Vector3.RIGHT, Vector3.LEFT]:
		actor.rotation.y = 0.
		var travel := Vector3.BACK * 6.67 * dt
		for frame in roundi(rate * (.55 if direction == Vector3.RIGHT else .73)):
			actor.position += travel
			saddle.advance(dt, travel)
		var running: float = saddle.rider_balance.x + saddle._barrel.rotation.x
		var follow := 0.
		actor.goal = actor.position
		actor.manual_heading = direction
		var last := {}
		for leg in saddle._legs:
			last[leg] = leg.foot.to_global(soles[leg])
		for frame in rate * 2:
			actor._process(dt)
			if frame * 6 < rate:
				follow = maxf(follow, saddle.rider_balance.x + saddle._barrel.rotation.x - running)
			var grip := _rider_grip(actor, model)
			fit = fit.max(Vector3(grip.x, grip.y, _saddle_error(actor, _saddle_offset(actor))))
			if frame == rate / 10:
				check(saddle._glance * direction.x > .04, model + " late turn cue")
			for leg in saddle._legs:
				var foot: Vector3 = leg.foot.to_global(soles[leg])
				var previous: Vector3 = last[leg]
				if frame < rate and absf(foot.y) < .0001 and absf(previous.y) < .0001:
					slide = maxf(slide, foot.distance_to(previous) / dt)
					pairs += 1
				last[leg] = foot
		check(follow > .035 and follow < .19, model + " abrupt stop " + str(follow))
		peak_pitch = maxf(peak_pitch, follow)
		recovery = maxf(recovery, seated.angle_to(actor.bones.get_bone_pose_rotation(torso)))
		check(actor.basis.z.dot(direction) > .999 and saddle._pivot < 0., model + " lost turn after stop")
	var label := "%s %d Hz braking turn %.4f m/s on %d planted pairs" % [model, rate, slide, pairs]
	label += " follow %.4f rad" % peak_pitch
	label += " rein stirrup seat mm %s recovery %.4f rad" % [fit * 1000., recovery]
	print(label)
	check(fit.x < .002 and fit.y < .002 and fit.z < .002, label + " rider contact")
	check(recovery < .012, label + " rider failed to center")
	check(slide < .08 and pairs > rate, label)
	for velocity in [Vector3.BACK * 1.47, Vector3.FORWARD * 4., Vector3.RIGHT * 6.67, Vector3.BACK * 6.67]:
		var peak := 0.
		for tick in rate * 2:
			var travel: Vector3 = velocity * dt if tick < rate or floori(tick * 20. / rate) % 2 == 1 else Vector3.ZERO
			actor.position += actor.basis * travel
			saddle.advance(dt, travel)
			peak = maxf(peak, saddle._stop_pitch)
		check(peak <= (.165 if velocity.z > 6. else .001), label + " repeated stops " + str(peak))
	actor.free()


func _conversation(card: Dictionary, model: String, rate: int, bearing: float) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
	actor.attire.refresh([], card.role, card.title, card)
	if model:
		actor.set_mount(model)
	var bones = actor.bones
	var dt := 1. / rate
	var error := 0.
	var peak := 0.
	var last := Vector3.ZERO
	var planted := {}
	var peaks := Vector2.ZERO
	var slip := 0.
	var index: int = bones.find_bone("Cowl")
	var target := Vector3(.74, 1.56, 1.58)
	var separation := INF
	var rein_gap := 0.
	var skull: MeshInstance3D = actor.mount._poll if model else null
	var vertices := skull.mesh.get_faces() if skull else PackedVector3Array()
	var eyes: MeshInstance3D = bones._eyes
	var socket := eyes.transform * eyes.get_aabb().get_center()
	actor.rotation.y = bearing
	for i in range(-rate, 4 * rate):
		if i >= 0 and i < 3 * rate:
			bones.speaker = target
		actor._process(dt)
		if model:
			for side in ["L", "R"]:
				var flip := Vector3(-1. if side == "L" else 1., 1., 1.)
				var wrist: Transform3D = bones.get_bone_global_pose(bones.find_bone("Wrist" + side))
				var hand: Vector3 = bones.to_global(wrist * (Vector3(.024, -.323, .132) * flip))
				var grip: Vector3 = actor.mount._bridle.to_global(actor.mount._rein_grip * flip)
				rein_gap = maxf(rein_gap, hand.distance_to(grip))
		if not model and not bones._legs.is_empty():
			var low := INF
			for j in 2:
				var foot: Vector3 = bones.get_bone_global_pose(bones._legs[j].foot).origin
				low = minf(low, foot.y)
				peaks[j] = maxf(peaks[j], foot.y)
				if foot.y <= .12:
					var at: Vector3 = bones.to_global(foot)
					if planted.has(j):
						slip = maxf(slip, at.distance_to(planted[j]))
					planted[j] = at
				else:
					planted.erase(j)
			check(low <= .12, card.id + " unsupported while turning")
		var face: Transform3D = bones.global_transform * bones.get_bone_global_pose(index)
		if i == rate * 2 or i == 3 * rate - 1:
			await process_frame
			await process_frame
			check(bones.face_position().distance_to(face * socket) < .005, card.id + " head attachment")
			check(actor.mount._pivot < 0. if model else bones._pivot_step == 1., card.id + " continued pivot")
		var forward := face.basis.z.normalized()
		if i >= 0:
			peak = maxf(peak, last.angle_to(forward) * rate)
		if i >= rate * 2 and i < rate * 3:
			check(not actor.attire.relics.hand.visible, card.id + " drawn weapon during dialogue")
			error = maxf(error, forward.angle_to(target - face * socket))
			if skull and i % (rate / 5) == 0:
				var pose := skull.global_transform
				for vertex in vertices:
					var delta := pose * vertex - target
					separation = minf(separation, Vector2(delta.x, delta.z).length())
		last = forward
	var label := "%s %s %d Hz error %.4f speed %.4f" % [card.id, model if model else "foot", rate, error, peak]
	print(label, " slip %.5f clearance %.4f bearing %.2f" % [slip, separation, bearing])
	if model:
		check(rein_gap < .002, label + " released reins while speaking")
		check(absf(actor.mount._glance) < .005, label + " retained glance")
		check(separation > .48 and separation < INF, label + " crowded speaker")
	check(error < .12 and peak < 9., label)
	if not model and not bones._legs.is_empty():
		check(minf(peaks.x, peaks.y) > .145 and slip < .006, label + " foot peaks %s slip %.4f" % [peaks, slip])
	if not model and actor.attire.relics.hand.mesh:
		check(actor.attire.relics.hand.visible, label + " weapon stayed hidden")
	check(bones._attention == 0. and not bones.speaker.is_finite(), label + " retained speaker")
	check(actor.position.length() < .001, label + " moved visitor")
	for i in rate / 2:
		bones.speaker = target
		actor._process(dt)
	check(bones._attention > .9, label + " failed to reengage")
	actor.facing_target = true
	actor.aim = Vector3.LEFT * 2.
	actor._process(dt)
	check(bones._attention == 0., label + " combat did not interrupt conversation")
	actor.free()


func _standing_jump(model: String, profile: Dictionary, rate: int, reduced: bool, dock := false) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	if dock:
		mount.ground = DockEdge.new()
		mount.position.y = mount.ground.sample(mount.position)
	if not mount.setup(model):
		check(false, model + " missing standing jump rig")
		mount.free()
		return
	var dt := 1. / rate
	mount.advance(dt, Vector3.ZERO)
	var home := {}
	var chest := Vector2.ZERO
	var impact := Vector2.INF
	var front_time := Vector2.INF
	var hind_time := Vector2.INF
	var tuck := Vector2.ZERO
	var extension := Vector2.ZERO
	var drive := Vector2.ZERO
	var compression := Vector2.ZERO
	var recovery := Vector2.ZERO
	var last := {}
	for leg in mount._legs:
		var sole := leg.foot.to_global(leg.contact - leg.rest)
		if leg.fore:
			chest[0 if leg.leading else 1] = mount._barrel.to_global(leg.socket).y - sole.y
		home[leg] = sole
		last[leg] = sole
	var leap := preload("res://field_jump.gd").new(profile, reduced)
	leap.saddle()
	var drift := 0.
	var slide := 0.
	var planted := {}
	var speed := 0.
	var return_speed := 0.
	var contacts := 0
	var neck := Vector2.ZERO
	var gaze := 0.
	for tick in ceili(leap._duration * rate) + 2:
		if dock:
			dt = [.009, .021, .008, .029][tick % 4]
		var active := leap.advance(dt)
		mount.advance(dt, Vector3.ZERO, leap if active else null)
		if leap.flight > .35 and leap.flight < .6:
			neck.x = maxf(neck.x, mount._crest.rotation.x)
		if leap.flight > .9 and leap.flight < 1.:
			neck.y = minf(neck.y, mount._crest.rotation.x)
		gaze = maxf(gaze, absf(leap.pitch + leap.neck_pitch + leap.head_pitch))
		for leg in mount._legs:
			var sole := leg.foot.to_global(Vector3(0., -leg.rest.y, leg.SOLE_FORWARD))
			var offset: Vector3 = sole - home[leg]
			var velocity := sole.distance_to(last[leg]) / dt
			if leg.fore and leg.leading and leap.flight > .8 and leap.flight < 1.:
				return_speed = maxf(return_speed, velocity)
			speed = maxf(speed, velocity)
			last[leg] = sole
			var grounded: bool = leg.contact.y < .0001
			if grounded and planted.get(leg, false):
				slide = maxf(slide, velocity)
			planted[leg] = grounded
			var side := 0 if leg.leading else 1
			if leg.fore:
				var clearance := mount._barrel.to_global(leg.socket).y - sole.y
				var drop := chest[side] - clearance
				if leap.flight > .22 and leap.flight < .42:
					tuck[side] = maxf(tuck[side], drop)
				if grounded and leap.flight >= .95:
					if is_inf(front_time[side]):
						front_time[side] = leap._elapsed
						impact[side] = drop
					compression[side] = maxf(compression[side], drop)
					recovery[side] = absf(drop)
			elif grounded and leap.flight >= .95:
				hind_time[side] = minf(hind_time[side], leap._elapsed)
			if grounded:
				contacts += 1
				drift = maxf(drift, offset.length())
			elif leg.fore and leap.flight > .7 and leap.flight < .84:
				extension[side] = maxf(extension[side], offset.z / leg.limb_scale)
			elif not leg.fore and leap.flight < .5:
				drive[side] = maxf(drive[side], -offset.z / leg.limb_scale)
	var label := "%s %d Hz reduced %s standing drift %.4f m, peak %.2f m/s, slide %.4f m/s, dock %s" % [model, rate, reduced, drift, speed, slide, dock]
	var yield_after_contact := compression - impact
	var stagger := minf(hind_time.x, hind_time.y) - maxf(front_time.x, front_time.y)
	print(label, ", reach ", extension, ", drive ", drive, ", tuck ", tuck,
		", compression ", compression, ", after contact ", yield_after_contact,
		", recovery ", recovery, ", hind delay ", stagger)
	check(neck.x - neck.y > (.08 if reduced else .22), label + " missing neck extension")
	check(gaze < (.10 if reduced else .22), label + " excessive head pitch")
	check(contacts > rate and drift < .002 and slide < .08 and speed < 8., label)
	check(front_time.is_finite() and hind_time.is_finite() and stagger > 0., label + " landing order")
	var lead := extension[0 if front_time.x <= front_time.y else 1]
	check(lead > .32, label + " missing leading forefoot reach")
	check(return_speed > 0. and return_speed < 5., label + " abrupt forefoot return")
	var rear_gap := hind_time.y - hind_time.x
	check(rear_gap > .02 and rear_gap < .08, label + " rear foot timing")
	for side in 2:
		var limb := label + (" left" if side == 0 else " right")
		check(extension[side] > .5 * lead, limb + " short forefoot reach")
		check(drive[side] > .3, limb + " missing hind drive")
		check(tuck[side] > .24 * leap._amount, limb + " missing foreleg tuck")
		check(compression[side] > .12 * leap._amount and yield_after_contact[side] > .01 * leap._amount, limb + " rigid landing")
		check(recovery[side] < .01, limb + " chest did not recover")
	mount.free()


func _short_pivot(model: String, rate: int) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	if not mount.setup(model):
		check(false, model + " missing short pivot rig")
		mount.free()
		return
	var dt := 1. / rate
	var peaks := []
	for degrees in [2., 8., 45.]:
		var peak := 0.
		for side in [1., -1.]:
			var target: float = mount.rotation.y + side * deg_to_rad(degrees)
			for frame in rate:
				var heading := lerp_angle(mount.rotation.y, target, 1. - exp(-17. * dt))
				mount.rotation.y = rotate_toward(mount.rotation.y, heading, 2.6 * dt)
				mount.advance(dt, Vector3.ZERO)
				var support := 0
				for leg in mount._legs:
					peak = maxf(peak, leg.contact.y / leg.limb_scale)
					if leg.contact.y <= .0001:
						support += 1
				check(support >= 2, model + " short pivot lost support")
			check(mount._pivot < 0., model + " kept stepping after short pivot")
		peaks.append(peak)
	var label := "%s %d Hz pivot lift 2/8/45 degrees %s" % [model, rate, peaks]
	print(label)
	check(peaks[0] > .005 and peaks[0] < .05 and peaks[0] < peaks[1] and peaks[1] < peaks[2] and peaks[2] > .11, label)
	mount.free()


func _pivot_contact(card: Dictionary, model: String, rate: int) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
	actor.set_mount(model)
	var dt := 1. / rate
	var fit := Vector3.ZERO
	var peak := 0.
	for side in [0., 1., -1., 0.]:
		for tick in rate:
			actor.manual_heading = actor.basis.z.rotated(Vector3.UP, side * .6)
			actor._process(dt)
			peak = maxf(peak, absf(actor.mount._crest.rotation.y))
			var grip := _rider_grip(actor, model)
			fit = fit.max(Vector3(grip.x, grip.y, _saddle_error(actor, _saddle_offset(actor))))
	var label := "%s %d Hz pivot neck %.3f rein stirrup seat %s" % [model, rate, peak, fit]
	print(label)
	check(peak > .09 and fit.x < .002 and fit.y < .002 and fit.z < .002, label)
	actor.free()


func _pivot(model: String, rate: int, surface: String, reversal: bool) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	var dt := 1. / rate
	var tilt := Basis.IDENTITY
	if surface == "hill":
		var slope := preload("res://homeland_grade.gd").new("kest", Vector2(-210., 0.))
		mount.ground = preload("res://field_footing.gd").new()
		mount.ground.grades.append(slope)
		mount.position = Vector3(-198., slope.height(Vector2(-198., 0.)), 0.)
		tilt = Basis(Quaternion(Vector3.UP, Vector3(-slope.gradient.x, 1., -slope.gradient.y).normalized()))
		mount.basis = tilt
	elif surface == "dock":
		mount.ground = DockEdge.new()
		mount.position.y = mount.ground.sample(mount.position)
	if not mount.setup(model):
		check(false, model + " missing pivot rig")
		mount.free()
		return
	var soles := {}
	for leg in mount._legs:
		soles[leg] = leg.contact - leg.rest
	var drift := 0.
	var peak := 0.
	var gap := INF
	var lift := {}
	var previous := {}
	var prior := {}
	var support := 4
	var angle := 0.
	for sign_turn in [1., -1.]:
		lift.clear()
		for frame in rate * 3:
			var direction: float = sign_turn
			if reversal:
				dt = (.55 if frame % 2 else 1.45) / rate
				if int(frame / (.37 * rate)) % 2:
					direction *= -1.
			if frame < rate * 2:
				angle += direction * (2.6 if reversal else 2.4) * dt
				mount.basis = tilt * Basis(Vector3.UP, angle)
			mount.advance(dt, Vector3.ZERO)
			if frame == int(rate * .10):
				var head := mount._poll.rotation.y - .061 * sin(mount._time * 1.04)
				var neck := mount._crest.rotation.y
				check(direction * head > .05 and direction * neck > 0., model + " head faced away from pivot")
				check(absf(head) > absf(neck) * .8 and absf(neck) > absf(mount.rider_balance.y) * 2., model + " pivot timing")
			if frame == int(rate * .24) or frame == int(rate * .65):
				check(direction * mount._crest.rotation.y > .075, model + " neck did not follow pivot")
				check(direction * mount.rider_balance.y > .025, model + " rider did not turn with mount")
			var down := 0
			var feet := []
			for leg in mount._legs:
				var sole := leg.foot.to_global(soles[leg])
				for other in feet:
					gap = minf(gap, other.distance_to(sole))
				feet.append(sole)
				if prior.has(leg):
					peak = maxf(peak, sole.distance_to(prior[leg]) / dt)
				prior[leg] = sole
				if leg.contact.y > .0001:
					previous.erase(leg)
					if leg.contact.y > .04:
						lift[leg] = true
					continue
				down += 1
				if previous.has(leg):
					drift = maxf(drift, previous[leg].distance_to(sole) / dt)
				previous[leg] = sole
			support = mini(support, down)
		check(lift.size() == 4, model + " missed pivot steps")
		check(absf(mount._crest.rotation.y) < .002 and absf(mount.rider_balance.y) < .002, model + " pivot did not settle")
		for leg in mount._legs:
			check(leg.contact.distance_to(leg.rest + soles[leg]) < .002, model + " pivot still active")
	var label := "%s %d Hz grade %s pivot drift %.4f m/s, gap %.3f m, peak %.2f m/s, support %d" % [model, rate, surface + ("-reverse" if reversal else ""), drift, gap, peak, support]
	print(label)
	check(drift < .02 and gap > .15 and peak < 10. and support >= 2, label)
	mount.free()


func _surface_error(mesh: Mesh, point: Vector3, upper: bool) -> float:
	var faces := mesh.get_faces()
	var error := INF
	var cm := point * 100.
	for i in range(0, faces.size(), 3):
		var hit = Geometry3D.segment_intersects_triangle(
			cm + Vector3.UP * 3., cm - Vector3.UP * 3.,
			faces[i] * 100., faces[i + 1] * 100., faces[i + 2] * 100.
		)
		if hit != null:
			error = minf(error, (cm.y - hit.y if upper else hit.y - cm.y) * .01)
	return absf(error)


func _saddle_offset(actor: ACTOR) -> Vector3:
	var bones: Skeleton3D = actor.bones
	var legs: Array = actor.bones._legs
	var joint: int = bones.find_bone("Tail") if legs.is_empty() else bones.find_bone("Traveler")
	var pivot: Vector3 = Vector3.ZERO if legs.is_empty() else Vector3.UP * actor.bones._hip
	var seat := Vector3.UP * (.19 if legs.is_empty() else .115)
	var contact := bones.to_global(bones.get_bone_global_pose(joint) * pivot)
	return actor.mount._saddle.to_local(contact) - seat


func _saddle_error(actor: ACTOR, actual: Vector3) -> float:
	var expected := Vector3.ZERO
	if not actor.bones._legs.is_empty():
		var push: float = actor.bones.leap.rider_rise if actor.jumping else 0.
		var weight: float = push + (1. - push) * actor.mount.rider_lift
		expected = actor.bones.stirrup_rise * weight * actor.rig.scale
	return actual.distance_to(expected)


func _rider_grip(actor: ACTOR, model: String) -> Vector2:
	var bones: Skeleton3D = actor.bones
	var bridle: MeshInstance3D = actor.mount._bridle
	var grip: Vector3 = actor.mount._rein_grip
	var tread: Vector3 = actor.mount.TREADS.get(model, Vector3.ZERO)
	var saddle: MeshInstance3D = actor.mount._saddle
	var legs: Array = actor.bones._legs
	var wrists := [bones.find_bone("WristL"), bones.find_bone("WristR")]
	var gap := 0.
	var slip := 0.
	for i in 2:
		var flip := Vector3(-1. if i == 0 else 1., 1., 1.)
		var wrist := bones.get_bone_global_pose(wrists[i])
		var palm := bones.to_global(wrist * (Vector3(.024, -.323, .132) * flip))
		gap = maxf(gap, palm.distance_to(bridle.to_global(grip * flip)))
		if not legs.is_empty():
			var foot := bones.get_bone_global_pose(legs[i].foot)
			var sole := bones.to_global(foot * Vector3(0., -.09 if model == "drake" else -.108, .10 * legs[i].size))
			slip = maxf(slip, sole.distance_to(saddle.to_global(tread * flip)))
	return Vector2(gap, slip)


func _mesh_edges(mesh: Mesh, bounds := AABB()) -> PackedVector3Array:
	var vertices := mesh.get_faces()
	var unique := {}
	for i in vertices.size():
		var a := vertices[i]
		var b := vertices[i - 2 if i % 3 == 2 else i + 1]
		if bounds.has_volume() and not bounds.intersects_segment(a, b):
			continue
		unique[[a, b] if a < b else [b, a]] = true
	var lines := PackedVector3Array()
	for edge in unique:
		lines.append(edge[0])
		lines.append(edge[1])
	return lines


func _pierces(surface: TriangleMesh, lines: PackedVector3Array) -> bool:
	for i in range(0, lines.size(), 2):
		if surface.intersect_segment(lines[i], lines[i + 1]):
			return true
	return false


func _bracers(card: Dictionary, profile: Dictionary, model: String, appearance: String, material: String) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0., "appearance": appearance}, false)
	var item := {"role": card.role, "slot": "wrists", "armor_type": material, "rarity": "rare", "equipped": true}
	actor.attire.refresh([item], card.role, card.title, card)
	actor.set_mount(model)
	var label := "%s %s %s" % [model, appearance, material]
	var bones: Skeleton3D = actor.bones
	var surfaces := {}
	for part in [actor.mount._crest, actor.mount._poll, actor.mount._bridle]:
		if not surfaces.has(part):
			surfaces[part] = part.mesh.generate_triangle_mesh()
	var cuffs := {}
	var bridle: MeshInstance3D = actor.mount._bridle
	for side in ["L", "R"]:
		var cuff: MeshInstance3D = actor.attire._anchors[side]
		var lines := _mesh_edges(cuff.mesh)
		check(cuff.visible and not lines.is_empty(), label + " missing cuff")
		cuffs[bones.find_bone("Wrist" + side)] = {
			"mesh": cuff.mesh, "lines": lines, "poses": [], "bounds": AABB()
		}
	var field := preload("res://field_footing.gd").new()
	field.grades.append(preload("res://homeland_grade.gd").new("kest", Vector2(-210., 0.)))
	actor.ground = field
	actor.mount.ground = field
	actor.position = Vector3(-205., 0., 0.)
	actor.goal = actor.position
	actor._stride.reset(actor.position)
	var contact := Vector3.ZERO
	for tick in 102:
		if tick >= 12 and tick % 3 == 0:
			actor.goal += Vector3.RIGHT * .667
		if tick == 36:
			check(actor.jump(profile, false), label + " missed jump")
		actor._process(1. / 30.)
		var grip := _rider_grip(actor, model)
		contact = contact.max(Vector3(grip.x, grip.y, _saddle_error(actor, _saddle_offset(actor))))
		for wrist in cuffs:
			var cuff: Dictionary = cuffs[wrist]
			var pose := bones.global_transform * bones.get_bone_global_pose(wrist)
			for part in surfaces:
				var relative: Transform3D = part.global_transform.affine_inverse() * pose
				if _pierces(surfaces[part], relative * cuff.lines):
					check(false, "%s %s crossed %s at %d" % [label, bones.get_bone_name(wrist), part.name, tick])
					actor.free()
					return
				if part == bridle:
					var bounds: AABB = relative * cuff.mesh.get_aabb()
					cuff.bounds = bounds if cuff.poses.is_empty() else cuff.bounds.merge(bounds)
					cuff.poses.append(relative.affine_inverse())
	for wrist in cuffs:
		var cuff: Dictionary = cuffs[wrist]
		var surface: TriangleMesh = cuff.mesh.generate_triangle_mesh()
		var lines := _mesh_edges(bridle.mesh, cuff.bounds.grow(.001))
		for tick in cuff.poses.size():
			if _pierces(surface, cuff.poses[tick] * lines):
				check(false, "%s rein pierced %s at %d" % [label, bones.get_bone_name(wrist), tick])
				break
	check(contact[contact.max_axis_index()] < .002, label + " lost riding contact " + str(contact))
	print(label, " bracers clear, hand/foot/seat error ", contact)
	actor.free()


func _crest_points(poll: MeshInstance3D) -> PackedVector3Array:
	var points := PackedVector3Array()
	for surface in poll.mesh.get_surface_count():
		var vertices: PackedVector3Array = poll.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]
		for point in vertices:
			if point.y > .14:
				points.append(point)
	return points


func _crown_clearance(poll: MeshInstance3D, head_pose: Transform3D, bounds: AABB, points: PackedVector3Array) -> float:
	var relative := head_pose.affine_inverse() * poll.global_transform
	var gap := INF
	for point in relative * points:
		gap = minf(gap, point.distance_squared_to(point.clamp(bounds.position, bounds.end)))
	return sqrt(gap)


func _rider_contact(card: Dictionary, profile: Dictionary, model: String, rate: int, appearance := "000000", timing := [], gear := []) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": profile.style, "x": 0., "z": 0., "appearance": appearance}, false)
	actor.attire.refresh(gear, card.role, card.title, card)
	actor.set_mount(model)
	var bones: Skeleton3D = actor.bones
	var bridle: MeshInstance3D = actor.mount._bridle
	var grip: Vector3 = actor.mount._rein_grip
	var tread: Vector3 = actor.mount.TREADS.get(model, Vector3.ZERO)
	var saddle: MeshInstance3D = actor.mount._saddle
	var legs: Array = actor.bones._legs
	check(legs.is_empty() == (tread == Vector3.ZERO), model + " mismatched stirrups")
	for sign_x in [-1., 1.]:
		var point := grip * Vector3(sign_x, 1., 1.)
		var nearest := INF
		for surface in bridle.mesh.get_surface_count():
			for vertex: Vector3 in bridle.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]:
				nearest = minf(nearest, vertex.distance_to(point))
		check(nearest < .019, model + " missing rein at " + str(point))
		if not legs.is_empty() and rate == 60:
			var offset := _surface_error(saddle.mesh, tread * Vector3(sign_x, 1., 1.), true)
			var leg: Dictionary = legs[0 if sign_x < 0. else 1]
			var ball: Vector3 = leg.lower + Vector3(0., -.09 if model == "drake" else -.108, .10 * leg.size)
			var clearance := _surface_error(leg.shoe.mesh, ball, false)
			check(clearance < .003, model + " missing sole surface " + str(clearance))
			check(offset < .002, model + " missing stirrup surface " + str(offset))
	var gap := 0.
	var slip := 0.
	var shift := 0.
	var rise := 0.
	var reduced_rise := 0.
	var touchdown := Vector2(INF, INF)
	var absorption := Vector2(INF, INF)
	var last_offset := Vector3.ZERO
	var rise_speed := 0.
	var fin_lift := 0.
	var fin_swing := Vector2.ZERO
	var field := preload("res://field_footing.gd").new()
	field.grades.append(preload("res://homeland_grade.gd").new("kest", Vector2(-210., 0.)))
	var head := bones.find_bone("Cowl")
	var torso := bones.find_bone("Traveler")
	var reference := Vector3.ZERO
	var upright := Vector3.ZERO
	var tilt := Vector3.ZERO
	var gaze_span := Vector2(INF, -INF)
	var torso_span := Vector2(INF, -INF)
	var supported := Vector2(INF, -INF)
	var rigid := Vector2(INF, -INF)
	var crown: MeshInstance3D = actor.rig.find_child("Cowl", true, false)
	var crest := PackedVector3Array()
	var clearance := INF
	if model in ["stag", "drake", "lynx"]:
		crest = _crest_points(actor.mount._poll)
		check(not crest.is_empty(), model + " missing crest")
	var walk_start := rate * 7
	var start := walk_start + rate * 4
	for tick in start + 4 * rate:
		if tick >= start:
			var frame := (tick - start) % rate
			var heading := (tick - start) / rate
			actor.ground = field
			actor.mount.ground = field
			actor.position = Vector3(-204. + 13. * frame / rate, 0., 0.)
			actor.goal = actor.position
			actor._stride.reset(actor.position)
			actor._pending_heading = Vector3.ZERO
			actor.rotation.y = heading * PI * .5
			if frame == 0:
				for rest in rate:
					actor._process(1. / rate)
					var settling := _saddle_offset(actor)
					rise_speed = maxf(rise_speed, settling.distance_to(last_offset) * rate)
					last_offset = settling
		elif tick >= walk_start:
			var walking_time := float(tick - walk_start) / rate
			var angle := 2.4 * clampf(1. - absf(walking_time - 2.), 0., 1.)
			actor.manual_heading = Vector3.BACK.rotated(Vector3.UP, angle)
			if tick % (rate / 10) == 0:
				actor._stride.sample()
				actor.goal += actor.manual_heading * .14674
		elif tick >= rate * 2 and tick % (rate / 10) == 0:
			var angle := maxf(0., 1. - absf(float(tick) / rate - 6.)) * 2.8
			actor.goal += Vector3.BACK.rotated(Vector3.UP, angle) * .667
		if tick == rate / 5:
			check(actor.jump(profile, true), model + " standing jump blocked")
		if tick == 3 * rate:
			check(actor.jump(profile, false), model + " moving jump blocked")
		var dt := 1. / rate if timing.is_empty() else float(timing[tick % timing.size()]) / 120.
		actor._process(dt)
		if not crest.is_empty():
			var head_pose := bones.global_transform * bones.get_bone_global_pose(head)
			clearance = minf(clearance, _crown_clearance(actor.mount._poll, head_pose, crown.get_aabb(), crest))
		if tick >= start:
			var look := (bones.global_basis * bones.get_bone_global_pose(head).basis).y.normalized()
			var body := (bones.global_basis * bones.get_bone_global_pose(torso).basis).y.normalized()
			if (tick - start) % rate == 0:
				reference = look
				upright = body
			tilt.x = maxf(tilt.x, Vector3.UP.angle_to(saddle.global_basis.y))
			tilt.y = maxf(tilt.y, upright.angle_to(body))
			tilt.z = maxf(tilt.z, reference.angle_to(look))
		if tick * 10 >= rate * 28 and tick * 10 <= rate * 45:
			var head_up := (bones.global_basis * bones.get_bone_global_pose(head).basis).y.normalized()
			var torso_up := (bones.global_basis * bones.get_bone_global_pose(torso).basis).y.normalized()
			gaze_span = _span(gaze_span, rad_to_deg(asin(head_up.z)))
			torso_span = _span(torso_span, rad_to_deg(asin(torso_up.z)))
		var actual := _saddle_offset(actor)
		if tick >= rate * 4.35 and tick < rate * 5.:
			var height := bones.to_global(bones.get_bone_global_pose(head).origin).y
			supported = _span(supported, height)
			rigid = _span(rigid, height - (saddle.global_basis * actual).y)
		if actor.jumping and not legs.is_empty():
			var arc = actor.bones.leap
			var jump_index := 0 if tick < rate * 2 else 1
			if arc.flight >= 1. and is_inf(touchdown[jump_index]):
				touchdown[jump_index] = actual.y
			if (arc.flight - 1.) * arc.airtime >= arc._absorb and is_inf(absorption[jump_index]):
				absorption[jump_index] = actual.y
			if tick < rate * 2:
				reduced_rise = maxf(reduced_rise, actual.y)
			else:
				rise = maxf(rise, actual.y)
		shift = maxf(shift, _saddle_error(actor, actual))
		rise_speed = maxf(rise_speed, actual.distance_to(last_offset) / dt)
		last_offset = actual
		if legs.is_empty():
			var fin := bones.get_bone_pose_rotation(bones.find_bone("Fluke")).get_euler()
			if actor.jumping:
				fin_lift = maxf(fin_lift, fin.x - .12 * sin(actor.bones._swimmer.cycle - .72))
			if tick >= 5 * rate:
				fin_swing.x = minf(fin_swing.x, fin.y + .11)
				fin_swing.y = maxf(fin_swing.y, fin.y + .11)
		var fit := _rider_grip(actor, model)
		gap = maxf(gap, fit.x)
		slip = maxf(slip, fit.y)
	if not crest.is_empty():
		var label := "%s %s %d Hz crest clearance %.4f" % [model, appearance, rate, clearance]
		print(label)
		check(clearance > .04, label)
	print("Jump pitch ", model, " ", appearance, " ", rate, " head ", gaze_span, " torso ", torso_span)
	check(torso_span.y - torso_span.x > 18., model + " missing forward fold")
	check(gaze_span.y - gaze_span.x < 7. and gaze_span.y < 12., model + " lost sight of trail")
	print(model, " ", appearance, " ", rate, " Hz slope seat torso head ", tilt)
	check(tilt.x > .17 and tilt.y < .09 and tilt.z < .06, model + " rider followed grade " + str(tilt))
	print(model, " ", appearance, " ", rate, " Hz maximum rein gap ", gap, " stirrup gap ", slip, " seat gap ", shift, " frame ticks ", timing)
	if legs.is_empty():
		print("Mounted fluke lift ", fin_lift, " corner range ", fin_swing)
		check(fin_lift > .06 and fin_swing.x < -.04 and fin_swing.y > .04, "Fluke missed jump or turn")
	else:
		var excursion := supported.y - supported.x
		var pinned := rigid.y - rigid.x
		print(model, " head travel ", excursion, " pinned ", pinned)
		check(pinned - excursion > .24 * rise, model + " rigid stride")
		check(absf(reduced_rise - rise * .44) < .002, model + " missed reduced rise")
		print(model, " ", appearance, " ", rate, " Hz stirrup rise ", rise, " peak speed ", rise_speed)
		check(rise > .012 and rise < .1 and rise_speed < .8, model + " missed jump rise")
		print(model, " rider support at contact ", touchdown, " compression ", absorption)
		for i in 2:
			var peak := reduced_rise if i == 0 else rise
			check(touchdown[i] > .4 * peak and touchdown[i] < peak, model + " rider sat before forefoot contact")
			check(absorption[i] > .28 * peak and absorption[i] < .65 * peak, model + " lost support at maximum compression")
	check(shift < .002, model + " seat slipped " + appearance)
	check(slip < .002, model + " lost stirrup contact")
	check(gap < .002, model + " lost rein contact")
	actor.free()


func _ride(actor: ACTOR, profile: Dictionary, model: String) -> void:
	var rest := actor.rig.transform
	actor.carry("alden", false)
	actor.set_mount(model)
	if not actor.mount:
		check(false, model + " missing")
		return
	var saddle = actor.mount
	var soles := {}
	for leg in saddle._legs:
		soles[leg] = leg.contact - leg.rest
	actor.set_mount(model)
	check(actor.mount == saddle and not actor.shadow.visible, model + " unstable mount")
	actor._process(.016)
	check(not actor.cargo.visible and not actor.bones.delivering, model + " cargo not stowed")
	var seated: Transform3D = saddle.seat.affine_inverse() * actor.rig.transform
	var seated_height := actor.rig.position.y
	for reduced in [false, true]:
		check(actor.jump(profile, reduced), model + " blocked jump")
		var peak := 0.
		var arc = actor.bones.leap
		var events := []
		arc.contact.connect(func(landed: bool): events.append(landed))
		var wings_open := false
		var earlier := false
		var staggered := false
		var lowest := 0.
		var gravity := 0.
		var last_height := 0.
		var last_velocity := 0.
		var dt: float = arc._duration / 144.
		for tick in 145:
			actor._process(dt)
			var velocity: float = (arc.lift - last_height) / dt
			if arc.flight > .2 and arc.flight < .8:
				gravity = (last_velocity - velocity) / dt
			last_height = arc.lift
			last_velocity = velocity
			if model == "drake" and absf(arc.flight - .5) < .03:
				wings_open = saddle._wings[0].rotation.y > 1. and saddle._wings[1].rotation.y < -1.
			if arc.flight >= .75 and arc.flight <= .82:
				earlier = arc.fore.z > .32 and arc.fore.y < arc.hind.y
			var after_contact: float = (arc.flight - 1.) * arc.airtime
			if after_contact > 0. and after_contact <= .055:
				staggered = true
				check(arc.fore.y < .001 and arc.hind.y > .001, model + " hind feet landed early")
			if arc.flight > 1.:
				lowest = minf(lowest, arc.lift)
			peak = maxf(peak, actor.rig.position.y - seated_height)
			var pose: Transform3D = saddle.seat.affine_inverse() * actor.rig.transform
			check(pose.is_equal_approx(seated), model + " rider left saddle")
		if model == "drake":
			check(wings_open, "Drake did not spread both wings")
			for wing in saddle._wings:
				check(absf(wing.rotation.y) < .001, "Drake wing stayed open after landing")
		check(earlier and staggered, model + " missed front leg extension or landing order")
		var depth := .044 if reduced else .10
		check(events == [false, true], model + " incorrect takeoff or touchdown events")
		check(absf(lowest + depth) < .0005, "%s expected %.3f m compression, measured %.5f" % [model, depth, -lowest])
		check(absf(gravity - 9.81 * (.44 if reduced else 1.)) < .01, model + " incorrect acceleration")
		var expected: float = profile.height * (.44 if reduced else 1.)
		check(absf(peak - expected) < .02, model + " wrong clearance")
		check(not actor.jumping and absf(actor.rig.position.y - seated_height) < .02, model + " bad landing")
	var deck := DockEdge.new()
	saddle.ground = deck
	saddle.position.y = deck.sample(saddle.global_position)
	for angle in [0., PI * .5, PI]:
		saddle.rotation.y = angle
		saddle.advance(.016, Vector3.ZERO)
		check(saddle._redirecting == 0., model + " began a running reversal at rest")
		for leg in saddle._legs:
			var sole: Vector3 = leg.foot.to_global(soles[leg])
			var error := sole.y - deck.sample(sole)
			check(absf(error) < .001, model + " missed the dock by " + str(error))
	saddle.rotation.y = 0.
	saddle.position.y = 0.
	saddle.ground = null
	saddle.advance(.016, Vector3.ZERO)
	for rate in [30, 60, 120]:
		_canter(actor, profile, model, rate, soles)
		_directional(actor, model, rate, soles)
		_bend_contact(actor, model, rate, soles)
		if model in ["moonclaw", "nightfin", "lynx", "groveback", "drake"]:
			_turn(model, rate)
	for rate in [30, 60, 120]:
		_balance(actor, model, rate)
	_mount_grade(actor, model, profile.style, soles)
	for rate in [30, 60, 120]:
		_braking(actor, model, rate, soles)
		_restart(actor, model, rate, soles)
		_moving_landing(actor, profile, model, rate, soles)
		_braking_jump(actor, profile, model, rate, soles)
	actor.set_mount("")
	actor._process(.016)
	check(not actor.cargo.visible, model + " parcel before release")
	check(actor.shadow.visible and not actor.bones.riding and not actor.bones.wide_saddle, model + " failed dismount")
	check(actor.bones.stirrup_ankle == Vector3.ZERO and actor.bones.stirrup_rise == Vector3.ZERO, model + " retained stirrup target")
	for i in 48:
		actor._process(.016)
	check(actor.cargo.visible and actor.bones.delivering, model + " missing cargo after dismount")
	actor.carry("", false)
	check(actor.rig.transform.is_equal_approx(rest), model + " dismount shifted pose")


func _balance(actor: ACTOR, model: String, rate: int) -> void:
	var dt := 1. / rate
	var saddle = actor.mount
	var bones = actor.bones
	var seat_pitch := Vector2(INF, -INF)
	var body_pitch := seat_pitch
	var head_pitch := seat_pitch
	var label := "%s %d Hz" % [model, rate]
	for tick in 2 * rate:
		saddle.advance(dt, Vector3.BACK * 6.67 * dt)
		bones.rider_balance = saddle.rider_balance
		bones.saddle_pitch = saddle.seat.basis.orthonormalized().get_euler().x
		bones.animate(dt, 0., 0., false, false, false)
		if tick < rate:
			continue
		var back: Basis = saddle.seat.basis.orthonormalized()
		var body: Basis = back * Basis(bones.get_bone_pose_rotation(bones._ids.Traveler))
		var head: Basis = body * Basis(bones.get_bone_pose_rotation(bones._ids.Cowl))
		seat_pitch = _span(seat_pitch, back.get_euler().x)
		body_pitch = _span(body_pitch, body.get_euler().x)
		head_pitch = _span(head_pitch, head.get_euler().x)
	var swing := seat_pitch.y - seat_pitch.x
	var torso := body_pitch.y - body_pitch.x
	var gaze := head_pitch.y - head_pitch.x
	check(swing > .1 and torso < swing * .72 and gaze < swing * .82, label + " failed to absorb saddle pitch")
	print("%s pitch span %.4f seat %.4f torso %.4f head" % [label, swing, torso, gaze])
	for direction in [1., -1.]:
		for tick in rate / 2:
			saddle.rotation.y += direction * 2. * dt
			saddle.advance(dt, Vector3.BACK * 6.67 * dt)
		var bank: float = saddle.seat.basis.orthonormalized().get_euler().z
		var lean: float = bank + saddle.rider_balance.z
		check(direction * bank < -.09 and absf(bank) < .14, label + " failed to bank into turn")
		check(direction * lean < -.06 and absf(lean) < absf(bank), label + " rider failed to balance")
		print("%s turn %d seat %.4f rider %.4f" % [label, direction, bank, lean])
	for velocity in [Vector3.BACK * 1.4674, Vector3.FORWARD * 3.4, Vector3.RIGHT * 3., Vector3.ZERO]:
		for tick in rate:
			saddle.rotation.y += 2. * dt
			saddle.advance(dt, velocity * dt)
		var roll: float = saddle.seat.basis.orthonormalized().get_euler().z
		if velocity.z > 0:
			check(roll < -.02 and roll > -.05, label + " exaggerated walk lean")
		elif velocity.z < 0:
			check(roll > .045, label + " reverse lean")
		else:
			check(absf(roll) < .001, label + " banked while pivoting or strafing")
	saddle.rotation.y = 0.
	for tick in rate:
		saddle.advance(dt, Vector3.ZERO)
	check(saddle.rider_balance.length() < .002 and absf(saddle._bank) < .001, label + " did not settle")


func _bend_jump(model: String, profile: Dictionary, rate: int, yaw: float, turn: String) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	check(mount.setup(model), model)
	mount.advance(0., Vector3.ZERO)
	var arc := preload("res://field_jump.gd").new(profile, false)
	arc.saddle()
	var dt := 1. / rate
	var travel := Vector3.BACK * 6.67 * dt
	var strikes := {true: {}, false: {}}
	var soles := {}
	for leg in mount._legs:
		soles[leg] = leg.contact - leg.rest
	for tick in range(-rate, ceili(arc._duration * rate)):
		var jumping := tick >= 0 and arc.advance(dt)
		if turn == "reverse" and jumping and arc.flight >= .5:
			mount.rotation.y -= yaw * dt
		elif turn != "midair" or (jumping and arc.flight >= 0. and arc.flight < .5):
			mount.rotation.y += yaw * dt
		mount.position += mount.basis * travel
		mount.advance(dt, travel, arc if jumping else null)
		if not jumping or arc.flight < .85:
			continue
		for leg in mount._legs:
			var side := signf(leg.rest.x)
			var pair: Dictionary = strikes[leg.fore]
			var sole: Vector3 = leg.foot.to_global(soles[leg])
			if not pair.has(side) and absf(sole.y) < .0001:
				pair[side] = tick
	var inside := signf(yaw)
	for pair in strikes.values():
		check(pair.size() == 2 and pair[-inside] < pair[inside], "%s %d Hz turn %s %s contacts %s" % [model, rate, yaw, turn, pair])
	mount.free()


func _tail_joints(mount: Node3D) -> Array:
	if mount._plumes:
		return mount._plumes
	if mount._tendrils:
		return mount._tendrils
	return [mount._dock, mount._switch]


func _tail_settle(model: String, rate: int) -> void:
	var mount := preload("res://field_mount.gd").new()
	var straight := preload("res://field_mount.gd").new()
	for rig in [mount, straight]:
		root.add_child(rig)
		check(rig.setup(model), model)
	var curved := _tail_joints(mount)
	var neutral := _tail_joints(straight)
	var joints := 3 if mount._plumes or mount._tendrils else 2
	var dt := 1. / rate
	var travel := Vector3.BACK * 6.67 * dt
	var offsets := PackedFloat64Array()
	offsets.resize(curved.size())
	var delays := Vector2(INF, 0.)
	var peak := 0.
	var label := "%s %d Hz" % [model, rate]
	var reversals := 0
	for yaw: float in [2., -2., 2., 0.]:
		var crossing := PackedFloat64Array()
		crossing.resize(curved.size())
		crossing.fill(-1.)
		for tick in 2 * rate:
			mount.rotation.y += yaw * dt
			for rig in [mount, straight]:
				rig.position += rig.basis * travel
				rig.advance(dt, travel)
			for j in curved.size():
				var old := offsets[j]
				offsets[j] = angle_difference(neutral[j].rotation.y, curved[j].rotation.y)
				peak = maxf(peak, absf(offsets[j] - old) * rate)
				if old * yaw > 0. and offsets[j] * yaw <= 0.:
					crossing[j] = (tick + inverse_lerp(old, offsets[j], 0.)) * dt
		for j in curved.size():
			if yaw == 0.:
				check(absf(offsets[j]) < .001, label + " tail held a turn")
			else:
				check(offsets[j] * signf(yaw) < -.03, label + " tail failed to trail")
			if j % joints == 0 or crossing[j - j % joints] < 0.:
				continue
			reversals += 1
			var delay := crossing[j] - crossing[j - j % joints]
			delays.x = minf(delays.x, delay)
			delays.y = maxf(delays.y, delay)
			check(crossing[j] > crossing[j - 1], label + " tail moved out of sequence")
	print(label, " tail lag ", delays, " s, peak ", peak, " rad/s")
	check(reversals * joints == 2 * curved.size() * (joints - 1), label + " missing tail reversals")
	check(delays.x >= .04 and delays.y <= .18 and peak < .75, label + " tail lag or speed")
	mount.free()
	straight.free()


func _canter_lead(model: String, rate: int) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	check(mount.setup(model), model)
	mount.advance(0., Vector3.ZERO)
	var soles := {}
	for leg in mount._legs:
		soles[leg] = leg.contact - leg.rest
	var dt := 1. / rate
	var travel := Vector3.BACK * 6.67 * dt
	var previous := {}
	var down := {}
	var peak := 0.
	var clearance := INF
	var drift := 0.
	var inside := 0.
	var turns := PackedInt32Array()
	var beats: Array[Vector3] = []
	mount.hoofbeat.connect(func(_pair: bool): beats.append(mount.hoof_position))
	for yaw in [-2., 0., 2., 0., -2., 2.]:
		if yaw != 0.:
			inside = signf(yaw)
		var last_front := -rate
		var last_side := 0.
		var correct := 0
		var wrong := 0
		var final_beats := 0
		for tick in rate * 3:
			mount.rotation.y += yaw * dt
			mount.position += mount.basis * travel
			beats.clear()
			mount.advance(dt, travel)
			if tick >= rate and not beats.is_empty() and mount._cycle >= mount._strikes[2]:
				var inside_leg = mount._legs[1] if inside < 0. else mount._legs[3]
				check(beats.back() == inside_leg.contact, model + " final beat on outside hoof")
				final_beats += 1
			for leg in mount._legs:
				var foot: Vector3 = leg.foot.to_global(soles[leg])
				var grounded: bool = absf(leg.contact.y) < .00001
				if previous.has(leg):
					var speed := foot.distance_to(previous[leg]) / dt
					peak = maxf(peak, speed)
					if grounded and down[leg]:
						drift = maxf(drift, speed)
					if leg.fore and grounded and not down[leg]:
						var side := signf(leg.rest.x)
						if tick >= rate and (tick - last_front) * dt < .18:
							if side == inside and last_side == -inside and tick > last_front:
								correct += 1
							else:
								wrong += 1
						last_front = tick
						last_side = side
				previous[leg] = foot
				down[leg] = grounded
			for i in 2:
				var left: Vector3 = previous[mount._legs[i]]
				clearance = minf(clearance, left.distance_to(previous[mount._legs[i + 2]]))
		var look := mount._crest.rotation.y + mount._poll.rotation.y
		if yaw == 0.:
			check(absf(look) < .01, model + " looks away on straight")
		else:
			check(look * inside > .09 and absf(look) < .22, model + " head should lead bend")
		if not (mount._wings or mount._plumes or mount._tail):
			var sweep := mount._dock.rotation.y + mount._switch.rotation.y
			check(absf(sweep) < .01 if yaw == 0. else sweep * inside < -.07, model + " tail should trail bend")
		turns.append(correct)
		check(abs(final_beats - correct) <= 1, model + " missing or extra final hoofbeat")
		check(correct >= 3 and wrong == 0, "%s %d Hz yaw %.1f inside %.0f correct %d wrong %d" % [model, rate, yaw, inside, correct, wrong])
	var label := "%s %d Hz canter leads %s peak %.2f m/s clearance %.3f m slide %.4f m/s" % [model, rate, turns, peak, clearance, drift]
	print(label)
	check(peak < 21. and clearance > .14 and drift < .08, label)
	mount.free()


func _rein_back(card: Dictionary, model: String, rate: int) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
	actor.set_mount(model)
	var mount = actor.mount
	var dt := 1. / rate
	var soles := {}
	var beats := [0, 0]
	mount.hoofbeat.connect(func(pair: bool): beats[int(pair)] += 1)
	for leg in mount._legs:
		soles[leg] = leg.contact - leg.rest
	for speed in [1.4674, 3.4, 6.67]:
		var support := 4
		var unpaired := 0
		var impacts := 0
		var drift := 0.
		var height := Vector2(INF, -INF)
		var previous := {}
		var fit := Vector3.ZERO
		var pitch := 0.
		var peak := 0.
		var sounds := []
		for tick in 4 * rate:
			var backing := tick >= rate and tick < 3 * rate
			if tick % (rate / 10) == 0:
				actor._stride.sample()
				actor.goal.z += (-speed if backing else speed) * .1
			actor.manual_heading = Vector3.BACK
			actor._process(dt)
			var lean: float = actor.bones.get_bone_pose_rotation(actor.bones._ids.Traveler).get_euler().x
			if tick > 0:
				peak = maxf(peak, absf(lean - pitch) * rate)
			pitch = lean
			var grip := _rider_grip(actor, model)
			fit = fit.max(Vector3(grip.x, grip.y, _saddle_error(actor, _saddle_offset(actor))))
			if tick < 2 * rate:
				beats.fill(0)
				continue
			if not backing:
				continue
			if tick == 3 * rate - 1:
				sounds = beats.duplicate()
			height = _span(height, mount.seat.origin.y)
			var mask := 0
			for index in 4:
				var leg = mount._legs[index]
				if leg.contact.y > .0001:
					previous.erase(leg)
					continue
				mask |= 1 << index
				var sole: Vector3 = leg.foot.to_global(soles[leg])
				if previous.has(leg):
					drift = maxf(drift, previous[leg].distance_to(sole) * rate)
				elif tick > 2 * rate:
					impacts += 1
				previous[leg] = sole
			support = mini(support, previous.size())
			if mask not in [6, 9, 15]:
				unpaired += 1
		var label := "%s %d Hz %.3f m/s backing support %d unpaired %d drift %.4f rise %.3f impacts %d sound %s pitch %.3f fit %s" % [model, rate, speed, support, unpaired, drift, height.y - height.x, impacts, sounds, peak, fit]
		print(label)
		check(support >= 2 and not unpaired and drift < .08, label + " diagonal support")
		check(height.y - height.x < .065 and peak < 4., label + " saddle")
		check(fit.x < .002 and fit.y < .002 and fit.z < .002, label + " rider contact")
		check(impacts >= 2 and sounds[0] == 0 and absi(2 * sounds[1] - impacts) <= 2, label + " hoofbeats")
	actor.free()


func _canter_steering(card: Dictionary, model: String, rate: int) -> void:
	var actor := ACTOR.new()
	var folder := OS.get_environment("STUDIO_OUT") if rate == 30 else ""
	var stage: SubViewport
	var camera: Camera3D
	if folder:
		stage = SubViewport.new()
		stage.size = Vector2i(720, 576)
		stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
		stage.own_world_3d = true
		root.add_child(stage)
		camera = Camera3D.new()
		stage.add_child(camera)
		camera.projection = Camera3D.PROJECTION_ORTHOGONAL
		camera.size = 4.2
		preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("27313b"))
		var floor_mesh := MeshInstance3D.new()
		var plane := PlaneMesh.new()
		plane.size = Vector2(40., 40.)
		floor_mesh.mesh = plane
		var material := StandardMaterial3D.new()
		material.albedo_color = Color("41464d")
		floor_mesh.material_override = material
		stage.add_child(floor_mesh)
		for light in stage.find_children("*", "DirectionalLight3D", false, false):
			light.shadow_enabled = true
			break
		stage.add_child(actor)
	else:
		root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
	actor.set_mount(model)
	actor._process(.016)
	var saddle = actor.mount
	var dt := 1. / rate
	var missed := 0
	var supports := 0
	var peak := 0.
	var slip := 0.
	var previous := {}
	var soles := {}
	for leg in saddle._legs:
		soles[leg] = leg.contact - leg.rest
	for tick in rate * 3:
		actor.manual_heading = Vector3.RIGHT if tick >= rate and tick < 2 * rate else Vector3.BACK
		if tick % (rate / 10) == 0:
			actor._stride.sample()
			actor.goal += actor.manual_heading * .667
		var prior := actor.rotation.y
		actor._process(dt)
		if folder and tick in [29, 31, 33, 37, 43]:
			var center := actor.global_position + Vector3.UP * 1.25
			camera.position = center + Vector3(4., 1., 3.)
			camera.look_at(center)
			await RenderingServer.frame_post_draw
			var path := folder.path_join("%s-%d.png" % [card.id, tick])
			check(stage.get_texture().get_image().save_png(path) == OK, path)
		if tick < rate / 2:
			continue
		var yaw := absf(angle_difference(prior, actor.rotation.y)) / dt
		peak = maxf(peak, yaw)
		if yaw > 10. and not saddle._grip:
			missed += 1
		for leg in saddle._legs:
			if absf(leg.contact.y) > .00001:
				previous.erase(leg)
				continue
			var sole: Vector3 = leg.foot.to_global(soles[leg])
			if tick >= rate and tick % rate < rate / 4 and leg.planted:
				supports += 1
			if previous.has(leg):
				slip = maxf(slip, sole.distance_to(previous[leg]) / dt)
			previous[leg] = sole
	var note := "%s %d Hz canter steering %.3f rad/s missed %d supports %d slip %.3f m/s" % [model, rate, peak, missed, supports, slip]
	print(note)
	check(peak >= 11.99 and missed == 0 and supports > 0 and slip < .01, note)
	saddle.rotation.y += PI * .5
	saddle.position.z += .1
	saddle.advance(dt, Vector3.BACK * .1)
	check(not saddle._grip, note + " accepted angular warp")
	saddle.position.z += 2.
	saddle.advance(dt, Vector3.BACK * 2.)
	check(not saddle._grip, note + " accepted position warp")
	actor.free()
	if stage:
		stage.free()


func _rider_reversal(card: Dictionary, model: String, rate: int) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
	actor.set_mount(model)
	var fit := Vector3.ZERO
	var torso: int = actor.bones.find_bone("Traveler")
	var previous := 0.
	var peak := 0.
	for speed in [1.4674, 6.67]:
		for side in [-1., 1.]:
			var start := actor.position.x
			var lean := 0.
			var steady := 0.
			for tick in rate:
				if tick % (rate / 10) == 0:
					actor._stride.sample()
					actor.goal.x += side * speed * .1
				actor.manual_heading = Vector3.BACK
				actor._process(1. / rate)
				var roll: float = actor.bones.get_bone_pose_rotation(torso).get_euler().z
				peak = maxf(peak, absf(roll - previous) * rate)
				previous = roll
				if tick < rate * .38:
					lean = maxf(lean, -side * roll)
				if tick > rate * .8:
					steady = maxf(steady, absf(roll))
				var grip := _rider_grip(actor, model)
				fit = fit.max(Vector3(grip.x, grip.y, _saddle_error(actor, _saddle_offset(actor))))
			var shift := "%s %d Hz side %.0f speed %.3f lean %.4f steady %.4f" % [model, rate, side, speed, lean, steady]
			print(shift)
			check(lean > (.012 if speed < 2. else .045) and lean < .14, shift + " missed weight shift")
			check(steady < .012, shift + " failed to center")
			check((actor.position.x - start) * side > .65 * speed, model + " missed reversal")
			check(actor.basis.z.dot(Vector3.BACK) > .99, model + " turned out of strafe")
	var label := "%s %d Hz reversal rein stirrup seat %s" % [model, rate, fit]
	print(label, " roll rate ", peak)
	check(peak < 2.5, label + " rider snapped")
	check(fit.x < .002 and fit.y < .002 and fit.z < .002, label)
	actor.free()


func _reverse_stride(model: String, rate: int, speed: float) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	check(mount.setup(model), model)
	mount.advance(0., Vector3.ZERO)
	var soles := {}
	var planted := {}
	var measured := {}
	for leg in mount._legs:
		soles[leg] = leg.contact - leg.rest
	var dt := 1. / rate
	var drift := 0.
	var peak := 0.
	var previous := {}
	var clearance := INF
	var stretch := Vector2.ZERO
	var drop := Vector2.ZERO
	var support := 4
	var bank := 0.
	for side in 12:
		var direction := Vector3.RIGHT if side % 2 else Vector3.LEFT
		var travel := direction * speed * dt
		for tick in roundi(rate * (.57 + .013 * side)):
			mount.position += travel
			mount.advance(dt, travel)
			bank = maxf(bank, absf(mount.seat.basis.orthonormalized().get_euler().z))
			var down := 0
			var steady := int(tick > rate * .4)
			for leg in mount._legs:
				var foot: Vector3 = leg.foot.to_global(soles[leg])
				if leg.contact.y <= .00001:
					down += 1
				var width := absf(leg.contact.x - leg.rest.x)
				stretch[steady] = maxf(stretch[steady], width)
				drop[steady] = maxf(drop[steady], leg.socket.y - leg.hip.position.y)
				if previous.has(leg):
					peak = maxf(peak, foot.distance_to(previous[leg]) / dt)
				previous[leg] = foot
				if leg.contact.y > .00001:
					planted.erase(leg)
				elif planted.has(leg):
					drift = maxf(drift, foot.distance_to(planted[leg]))
					if side and tick < rate * .25:
						measured[leg] = true
				else:
					planted[leg] = foot
			if steady:
				support = mini(support, down)
			for i in 2:
				var left: Vector3 = previous[mount._legs[i]]
				clearance = minf(clearance, left.distance_to(previous[mount._legs[i + 2]]))
	var label := "%s %d Hz reversal %.2f drift %.5f m peak %.2f m/s clearance %.3f contacts %d" % [model, rate, speed, drift, peak, clearance, measured.size()]
	print(label, " reach ", stretch, " drop ", drop, " support ", support)
	check(bank < .001, label + " saddle rolled during strafe")
	check(speed >= 2. or support >= 2, label + " lost walking support")
	check(stretch.y < .49 and drop.y < .11, label + " overextended during steady strides")
	check(drift < .002 and measured.size() == 4 and peak < 21. and clearance > .14, label)
	mount.free()


func _first_stance(model: String, rate: int, speed: float, axis: Vector3, ramp: bool, turn := 0.) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	check(mount.setup(model), model)
	mount.advance(0., Vector3.ZERO)
	var soles := {}
	var resting := {}
	for leg in mount._legs:
		soles[leg] = leg.contact - leg.rest
		resting[leg] = leg.foot.to_global(soles[leg])
	var dt := 1. / rate
	var drift := 0.
	for tick in rate:
		var travel := axis * speed * dt
		if ramp:
			travel *= smoothstep(0., .16, (tick + 1) * dt)
		if tick == 0:
			mount.rotation.y += turn * dt
		mount.position += mount.basis * travel
		mount.advance(dt, travel)
		for leg in resting.keys():
			var foot: Vector3 = leg.foot.to_global(soles[leg])
			if foot.y > .0001:
				resting.erase(leg)
			else:
				drift = maxf(drift, foot.distance_to(resting[leg]))
		if resting.is_empty():
			break
	var label := "%s %d Hz %.2f m/s %s ramp=%s turn=%.1f first stance %.5f m" % [model, rate, speed, axis, ramp, turn, drift]
	print(label)
	check(drift < .002 and resting.is_empty(), label)
	mount.free()


func _mounted_walk(model: String, rate: int, speed: float) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	check(mount.setup(model), model)
	mount.advance(0., Vector3.ZERO)
	var soles := {}
	var previous := {}
	var feet := {}
	var sounds := [0, 0]
	mount.hoofbeat.connect(func(pair: bool): sounds[int(pair)] += 1)
	for leg in mount._legs:
		soles[leg] = leg.contact - leg.rest
	var resting := {}
	for leg in mount._legs:
		resting[leg] = leg.foot.to_global(soles[leg])
	var startup := 0.
	var support := 4
	var slide := 0.
	var height := Vector2(INF, -INF)
	var strikes := 0
	var dt := 1. / rate
	for tick in rate * 5:
		var travel := Vector3.BACK * speed * dt
		mount.position += travel
		mount.advance(dt, travel)
		if tick < rate:
			for leg in resting.keys():
				var foot: Vector3 = leg.foot.to_global(soles[leg])
				if foot.y > .0001:
					resting.erase(leg)
				else:
					startup = maxf(startup, foot.distance_to(resting[leg]))
			sounds.fill(0)
			continue
		height = _span(height, mount.seat.origin.y)
		var down := 0
		for leg in mount._legs:
			var point: Vector3 = leg.foot.to_global(soles[leg])
			if absf(point.y) < .0001:
				down += 1
				if previous.has(leg):
					slide = maxf(slide, point.distance_to(previous[leg]) / dt)
				elif tick > rate:
					strikes += 1
					feet[leg] = true
				previous[leg] = point
			else:
				previous.erase(leg)
		support = mini(support, down)
	var label := "%s %d Hz %.2f m/s support %d slide %.4f seat %.3f contacts %d sounds %s" % [model, rate, speed, support, slide, height.y - height.x, strikes, sounds]
	print(label)
	if speed < 2.:
		print("First stance drift %.5f m" % startup)
		check(startup < .002 and resting.is_empty(), label + " startup %.5f" % startup)
	check(feet.size() == 4 and slide < .02, label)
	if speed < 2.:
		check(support >= 2 and height.y - height.x < .06, label)
	check(sounds[1] == 0 and absi(sounds[0] - strikes) <= 1, label)
	var peak := 0.
	for leg in mount._legs:
		previous[leg] = leg.foot.to_global(soles[leg])
	for tick in rate * 4:
		var travel := Vector3.BACK * (6.67 if tick % rate < rate / 2 else speed) * dt
		mount.position += travel
		mount.advance(dt, travel)
		for leg in mount._legs:
			var point: Vector3 = leg.foot.to_global(soles[leg])
			peak = maxf(peak, point.distance_to(previous[leg]) / dt)
			previous[leg] = point
	check(peak < 16., label + " gait change peak %.3f m/s" % peak)
	mount.free()


func _span(bounds: Vector2, value: float) -> Vector2:
	return Vector2(minf(bounds.x, value), maxf(bounds.y, value))


func _mount_grade(actor: ACTOR, model: String, origin: String, soles: Dictionary) -> void:
	var field := preload("res://field_footing.gd").new()
	var grade := preload("res://homeland_grade.gd").new(origin, Vector2(-210., 0.))
	field.grades.append(grade)
	var axis := grade.gradient.normalized()
	var saddle = actor.mount
	var start := actor.transform
	var peak := 0.
	var count := 0
	var rim := 0.
	actor.ground = field
	saddle.ground = field
	for angle in [0., PI, PI * .25, PI * .5]:
		actor.rotation.y = atan2(axis.x, axis.y) + angle
		var direction := actor.basis.inverse() * Vector3(axis.x, 0., axis.y)
		for edge in [grade.offset, grade.offset + grade.rise]:
			for frame in range(-45, 46):
				var p: Vector2 = grade.center + axis * (edge / grade.gradient.length() + frame * .05)
				actor.position = Vector3(p.x, grade.height(p), p.y)
				actor._slope()
				var up := actor.shadow.basis.z.cross(actor.shadow.basis.x).normalized()
				saddle.basis = Basis(Quaternion(Vector3.UP, up))
				saddle.advance(1. / 60., direction * .05)
				for leg in saddle._legs:
					if absf(leg.contact.y) > .00001:
						continue
					var sole: Vector3 = leg.foot.to_global(soles[leg])
					peak = maxf(peak, absf(sole.y - field.height(sole)))
					for end in [-.075, .075]:
						var point: Vector3 = sole + leg.foot.global_basis.z * end
						rim = maxf(rim, absf(point.y - field.height(point)))
					count += 1
	var braking_error := 0.
	var braking_slide := 0.
	actor.rotation.y = atan2(-axis.x, -axis.y)
	for edge in [grade.offset, grade.offset + grade.rise]:
		for rate in [30, 60, 120]:
			var dt := 1. / float(rate)
			var previous := {}
			for tick in range(-rate, ceili(.5 * rate)):
				var distance := maxf(0., -tick * dt * 6.67)
				var point: Vector2 = grade.center + axis * (edge / grade.gradient.length() + distance)
				actor.position = Vector3(point.x, grade.height(point), point.y)
				actor._slope()
				var up := actor.shadow.basis.z.cross(actor.shadow.basis.x).normalized()
				saddle.basis = Basis(Quaternion(Vector3.UP, up))
				saddle.advance(dt, Vector3.BACK * 6.67 * dt if tick <= 0 else Vector3.ZERO)
				if tick < 0:
					continue
				for leg in saddle._legs:
					if absf(leg.contact.y) > .00001:
						previous.erase(leg)
						continue
					var sole: Vector3 = leg.foot.to_global(soles[leg])
					braking_error = maxf(braking_error, absf(sole.y - field.height(sole)))
					if previous.has(leg):
						braking_slide = maxf(braking_slide, sole.distance_to(previous[leg]) / dt)
					previous[leg] = sole
			check(previous.size() == 4, model + " feet did not settle downhill")
	var brake_label := "%s downhill error %.3f mm, slide %.4f m/s" % [model, braking_error * 1000., braking_slide]
	print(brake_label)
	check(braking_error < .002 and braking_slide < .08, brake_label)
	var label := "%s grade %d contacts, error %.2f mm, rim %.2f mm" % [model, count, peak * 1000., rim * 1000.]
	print(label)
	check(count > 600 and peak < .002 and rim < .008, label)
	actor.transform = start
	actor.shadow.basis = Basis.IDENTITY
	actor.ring.basis = Basis.IDENTITY
	saddle.basis = Basis.IDENTITY
	actor.ground = null
	saddle.ground = null


func _contact_stop(actor: ACTOR, profile: Dictionary, model: String, rate: int, soles: Dictionary) -> void:
	var start := actor.transform
	var saddle = actor.mount
	var gap := 0.
	var peak := 0.
	var slide := 0.
	var field := preload("res://field_footing.gd").new()
	var grade := preload("res://homeland_grade.gd").new(profile.style, Vector2(-210., 0.))
	field.grades.append(grade)
	var uphill := grade.gradient.normalized()
	for axis in [Vector3.ZERO, Vector3.BACK, Vector3.RIGHT, Vector3.FORWARD]:
		var velocity: Vector3 = axis * (3.4 if axis.z < 0. else 6.67)
		for terrain in ["flat", "irregular", "uphill", "downhill"]:
			var arc := JUMP.new(profile, false)
			arc.saddle()
			var last := {}
			var landed := false
			var uneven: bool = terrain != "flat"
			var incline: bool = terrain in ["uphill", "downhill"]
			actor.transform = start
			saddle.basis = Basis.IDENTITY
			actor.ground = field if incline else null
			saddle.ground = actor.ground
			if incline:
				actor.rotation.y = atan2(uphill.x, uphill.y) + (PI if terrain == "downhill" else 0.)
				var target := grade.center + uphill * ((grade.offset + grade.rise * .5) / grade.gradient.length())
				actor.position = Vector3(target.x, 0., target.y) - actor.basis * velocity * (.5 + arc._launch + arc.airtime)
			for frame in range(-rate / 2, rate * 2):
				var dt: float = ([.7, 1.6, .9, .8][posmod(frame, 4)] if uneven else 1.) / rate
				var jumping := frame >= 0 and arc.advance(dt)
				landed = landed or (jumping and arc.flight >= 1.)
				var move := Vector3.ZERO if landed else velocity * dt
				actor.position += actor.basis * move
				if incline:
					actor.position.y = field.height(actor.position)
					actor._slope()
					var up := actor.shadow.basis.z.cross(actor.shadow.basis.x).normalized()
					saddle.basis = Basis(Quaternion(Vector3.UP, up))
				saddle.advance(dt, move, arc if jumping else null)
				var low := INF
				for leg in saddle._legs:
					var sole: Vector3 = leg.foot.to_global(soles[leg])
					var error := absf(sole.y - (field.height(sole) if incline else 0.))
					if leg.fore:
						low = minf(low, error)
					if landed and last.has(leg):
						var speed := sole.distance_to(last[leg]) / dt
						peak = maxf(peak, speed)
						if error < .0001 and absf(last[leg].y - (field.height(last[leg]) if incline else 0.)) < .0001:
							slide = maxf(slide, speed)
					last[leg] = sole
				if landed:
					gap = maxf(gap, low)
					if arc.flight > 1. + .07 / arc.airtime:
						break
			check(landed, model + " missed landing during stop")
	actor.transform = start
	actor.ground = null
	saddle.ground = null
	actor.shadow.basis = Basis.IDENTITY
	actor.ring.basis = Basis.IDENTITY
	saddle.basis = Basis.IDENTITY
	var label := "%s %d Hz contact stop front gap %.4f m, peak %.2f m/s, slide %.3f m/s" % [model, rate, gap, peak, slide]
	print(label)
	check(gap < .012 and peak < 12. and slide < .08, label)


func _landing_stop(actor: ACTOR, profile: Dictionary, model: String, rate: int, soles: Dictionary) -> void:
	var start := actor.transform
	var dt := 1. / rate
	var saddle = actor.mount
	var slide := 0.
	var peak := 0.
	var gap := 0.
	for axis in [Vector3.BACK, Vector3.RIGHT, Vector3.FORWARD]:
		for delay in [.03, .06, .09, .12, .18]:
			var arc := JUMP.new(profile, false)
			arc.saddle()
			var last := {}
			var stop: float = arc._launch + arc.airtime + delay
			for frame in range(-rate / 2, ceili((stop + .55) * rate)):
				var jumping := frame >= 0 and arc.advance(dt)
				var move: Vector3 = axis * (3.4 if axis.z < 0. else 6.67) * dt if frame * dt < stop else Vector3.ZERO
				actor.position += actor.basis * move
				saddle.advance(dt, move, arc if jumping else null)
				if frame * dt < stop - dt:
					continue
				var low := INF
				for leg in saddle._legs:
					var sole: Vector3 = leg.foot.to_global(soles[leg])
					low = minf(low, absf(sole.y))
					if last.has(leg):
						var speed := sole.distance_to(last[leg]) / dt
						peak = maxf(peak, speed)
						if absf(sole.y) < .0001 and absf(last[leg].y) < .0001:
							slide = maxf(slide, speed)
					last[leg] = sole
				if frame * dt >= stop + .07:
					gap = maxf(gap, low)
	actor.transform = start
	var label := "%s %d Hz landing stop slide %.3f m/s, peak %.2f m/s, support gap %.4f m" % [model, rate, slide, peak, gap]
	print(label)
	check(slide < .08 and peak < 12. and gap < .012, label)


func _standing_turn(card: Dictionary, profile: Dictionary, model: String, rate: int, side: float) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
	actor.attire.refresh([], card.role, card.title, card)
	actor.rotation.y = PI
	actor.set_mount(model)
	var soles := {}
	var last := {}
	for leg in actor.mount._legs:
		soles[leg] = leg.contact - leg.rest
	var dt := 1. / rate
	for tick in rate:
		actor._process(dt)
	check(actor.jump(profile, false), model + " standing jump refused")
	var leap = actor.bones.leap
	var slide := 0.
	var air_turn := 0.
	var samples := 0
	var target := 0.
	for tick in 3 * rate:
		if actor.jumping:
			target = side * minf(2.9, (tick + 1) * dt * 2.4)
			actor.manual_heading = Vector3.FORWARD.rotated(Vector3.UP, target)
		actor._process(dt)
		if not actor.jumping:
			continue
		if leap.flight > 0. and leap.flight < 1.:
			air_turn = maxf(air_turn, side * angle_difference(PI, actor.rotation.y))
		for leg in actor.mount._legs:
			var at: Vector3 = leg.foot.to_global(soles[leg])
			if absf(at.y - actor.mount.global_position.y) < .0001:
				if last.has(leg):
					samples += 1
					slide = maxf(slide, at.distance_to(last[leg]) / dt)
				last[leg] = at
			else:
				last.erase(leg)
	var error := absf(angle_difference(PI + target, actor.rotation.y))
	var label := "%s %d Hz side %.0f contacts %d slide %.4f m/s airborne %.3f remaining %.4f" % [model, rate, side, samples, slide, air_turn, error]
	print(label)
	check(samples >= rate / 3 and slide < .08 and air_turn > .5 and error < .01, label)
	actor.free()


func _yaw_landing(card: Dictionary, profile: Dictionary, model: String, rate: int, command: String, side: float) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
	actor.attire.refresh([], card.role, card.title, card)
	actor.rotation.y = PI
	actor.set_mount(model)
	var soles := {}
	for leg in actor.mount._legs:
		soles[leg] = leg.contact - leg.rest
	var dt := 1. / rate
	var touch := INF
	var delay := .15 if command == "reverse" else 0.
	var previous := {}
	var planted := {}
	var slide := 0.
	var peak := 0.
	var socket := 0.
	var saddle := 0.
	var flight := 0.
	var gap := 0.
	var gain := 0.
	var error := 0.
	for tick in range(-rate, 3 * rate):
		if tick == 0:
			check(actor.jump(profile, false), model + " failed to jump")
			touch = actor.bones.leap._launch + actor.bones.leap.airtime
		var elapsed := tick * dt - touch
		var steer := elapsed - delay
		var heading := 0.
		if steer >= 0.:
			match command:
				"W+D", "W+A": heading = side * steer * 2.4
				"orbit": heading = side * PI * .5
				"reverse": heading = side * 3.1
		actor.manual_heading = Vector3.FORWARD.rotated(Vector3.UP, heading)
		if tick % (rate / 10) == 0:
			actor._stride.sample()
			var movement := Vector3.RIGHT if command == "E" and steer >= 0. else actor.manual_heading
			actor.goal += movement * .667
		actor._process(dt)
		if elapsed < -.02:
			continue
		var yaw := angle_difference(PI, actor.rotation.y)
		if steer <= .1:
			gain = side * yaw
		error = absf(angle_difference(heading, yaw))
		saddle = maxf(saddle, _saddle_error(actor, _saddle_offset(actor)))
		var grounded := false
		for leg in actor.mount._legs:
			var sole: Vector3 = leg.foot.to_global(soles[leg])
			var toe: Vector3 = sole + leg.foot.global_basis.z * .075
			var down := absf(sole.y - actor.mount.global_position.y) < .0001
			grounded = grounded or down
			socket = maxf(socket, leg.hip.position.distance_to(leg.socket))
			if previous.has(leg):
				var speed := maxf(sole.distance_to(previous[leg].sole), toe.distance_to(previous[leg].toe)) / dt
				peak = maxf(peak, speed)
				if down and previous[leg].down:
					slide = maxf(slide, speed)
					planted[leg] = true
			previous[leg] = {"sole": sole, "toe": toe, "down": down}
		if elapsed >= 0.:
			flight = 0. if grounded else flight + dt
			gap = maxf(gap, flight)
		if elapsed >= .9:
			break
	var label := "%s yaw %d Hz %s %d slide %.3f peak %.3f socket %.3f seat %.4f gap %.3f gain %.3f error %.3f feet %d" % [model, rate, command, side, slide, peak, socket, saddle, gap, gain, error, planted.size()]
	print(label)
	check(slide < .08 and peak < 25. and socket < .37 and saddle < .002 and gap < .225 and planted.size() == 4, label)
	check(error < (.16 if command in ["W+D", "W+A"] else .015) and is_equal_approx(actor.mount.turn_rate(12.), 12.), label)
	if command == "E":
		check(absf(gain) < .01, label)
	elif command in ["W+D", "W+A"]:
		check(gain > .08 and gain < .25, label)
	else:
		check(gain > .35 and gain < .65, label)
	actor.free()


func _moving_landing(actor: ACTOR, profile: Dictionary, model: String, rate: int, soles: Dictionary, pace := 0., steer_at := 0.) -> void:
	var dt := 1. / rate
	var saddle = actor.mount
	var start := actor.transform
	var slide := 0.
	var speed := 0.
	var clearance := INF
	var pitch_rate := Vector2.ZERO
	var socket_shift := 0.
	for i in 8:
		var axis := Vector3.BACK.rotated(Vector3.UP, i * PI / 4.)
		var travel := axis * (pace if pace > 0. else (3.4 if axis.z < -.1 else 6.67)) * dt
		var arc := preload("res://field_jump.gd").new(profile, false)
		arc.saddle()
		var last := {}
		var planted := {}
		var front := INF
		var rear := INF
		var fore_contacts := {}
		var hind_contacts := {}
		var landings := []
		arc.hoof_landed.connect(func(fore: bool, at: Vector3): landings.append([fore, at]))
		var previous := Vector2.ZERO
		for tick in range(-rate, ceili(arc._duration * rate) + (rate if pace > 0. else rate / 3)):
			var jumping := tick >= 0 and tick * dt < arc._duration and arc.advance(dt)
			var step := Vector3.BACK * 6.67 * dt if steer_at > 0. and arc.flight < steer_at else travel
			actor.position += actor.basis * step
			saddle.advance(dt, step, arc if jumping else null)
			if steer_at > 0. and arc.flight >= .32 and arc.flight < 1.:
				var bones = actor.bones
				bones.rider_balance = saddle.rider_balance
				bones.saddle_pitch = saddle.seat.basis.orthonormalized().get_euler().x
				bones.leap = arc
				bones.animate(dt, 1., 0., false, false, false)
				var body: Basis = saddle.seat.basis.orthonormalized() * Basis(bones.get_bone_pose_rotation(bones._ids.Traveler))
				var head: Basis = body * Basis(bones.get_bone_pose_rotation(bones._ids.Cowl))
				var pose := Vector2(body.get_euler().x, head.get_euler().x)
				if previous != Vector2.ZERO:
					pitch_rate = pitch_rate.max((pose - previous).abs() / dt)
				previous = pose
				bones.leap = null
			if arc.flight < .85:
				continue
			var feet := []
			for leg in saddle._legs:
				var sole: Vector3 = leg.foot.to_global(soles[leg])
				var toe: Vector3 = sole + leg.foot.global_basis.z * .075
				feet.append(sole)
				socket_shift = maxf(socket_shift, leg.hip.position.distance_to(leg.socket))
				var down := absf(sole.y - actor.position.y) < .0001
				if down:
					if leg.fore:
						front = minf(front, arc._elapsed)
						if not fore_contacts.has(leg.leading):
							fore_contacts[leg.leading] = [arc._elapsed, actor.to_local(sole).z - leg.rest.z]
					else:
						rear = minf(rear, arc._elapsed)
						if not hind_contacts.has(leg.leading):
							hind_contacts[leg.leading] = arc._elapsed
				if last.has(leg):
					var movement := maxf(sole.distance_to(last[leg].sole), toe.distance_to(last[leg].toe)) / dt
					speed = maxf(speed, movement)
					if down and last[leg].down:
						slide = maxf(slide, movement)
						planted[leg] = true
				last[leg] = {"sole":sole, "toe":toe, "down":down}
			var expected := int(is_finite(front)) + int(is_finite(rear))
			check(landings.size() == expected, model + " landing feedback mistimed or repeated")
			for index in mini(expected, landings.size()):
				var fore := index == 0
				if arc._elapsed != (front if fore else rear):
					continue
				var offset := 1 if fore else 0
				var at: Vector3 = landings[index][1]
				check(landings[index][0] == fore and (at.distance_to(feet[offset]) < .001 or at.distance_to(feet[offset + 2]) < .001), model + " landing away from hoof")
			for pair in 2:
				var separation: float = feet[pair].distance_to(feet[pair + 2])
				clearance = minf(clearance, separation)
		if i == 0 and pace == 0. and steer_at == 0.:
			check(fore_contacts.size() == 2, model + " missed a front foot landing")
			if fore_contacts.size() == 2:
				var lead: Array = fore_contacts[true]
				var follow: Array = fore_contacts[false]
				var contact := "%s %d Hz fore interval %.4f s reach %.3f then %.3f m to rear %.4f s" % [model, rate, follow[0] - lead[0], lead[1], follow[1], rear - follow[0]]
				print(contact)
				check(lead[0] < follow[0] and follow[0] < rear and absf(follow[0] - lead[0] - .046) <= dt, contact)
				check(lead[1] > 0. and follow[1] > 0., contact)
			var gap := float(hind_contacts.get(false, 0.)) - float(hind_contacts.get(true, 0.))
			var timing := "%s %d Hz hind interval %.4f s" % [model, rate, gap]
			print(timing)
			check(hind_contacts.size() == 2 and gap > 0. and absf(gap - .042) <= dt, timing)
		check(planted.size() == 4 and rear - front > .055 and rear - front < .22, "%s %.2f %d Hz landing order %s planted %d gap %.3f" % [model, pace, rate, axis, planted.size(), rear - front])
	actor.transform = start
	var label := "%s %d Hz landing slide %.4f m/s, peak %.2f m/s, spacing %.3f m, pace %.4f" % [model, rate, slide, speed, clearance, pace]
	if steer_at > 0.:
		label += ", steer %.2f, torso %.3f head %.3f rad/s, socket %.3f m" % [steer_at, pitch_rate.x, pitch_rate.y, socket_shift]
		check(pitch_rate.x < 2.6 and pitch_rate.y < 1.4 and socket_shift < .37, label)
	print(label)
	check(slide < .08 and speed < 21. and clearance > .14, label)


func _braking_jump(actor: ACTOR, profile: Dictionary, model: String, rate: int, soles: Dictionary) -> void:
	var dt := 1. / rate
	var saddle = actor.mount
	var start := actor.transform
	var peak := 0.
	var slide := 0.
	var contacts := 0
	for pause in [0., .04, .10, .15, .21, .3]:
		for axis in [Vector3.BACK, Vector3.FORWARD, Vector3.RIGHT]:
			var travel: Vector3 = axis * (3.4 if axis.z < 0. else 6.67) * dt
			for tick in rate / 2:
				actor.position += actor.basis * travel
				saddle.advance(dt, travel)
			for tick in roundi(pause * rate):
				saddle.advance(dt, Vector3.ZERO)
			var last := {}
			for leg in saddle._legs:
				last[leg] = leg.foot.to_global(soles[leg])
			var leap := preload("res://field_jump.gd").new(profile, false)
			leap.saddle()
			while leap.advance(dt):
				saddle.advance(dt, Vector3.ZERO, leap)
				for leg in saddle._legs:
					var sole: Vector3 = leg.foot.to_global(soles[leg])
					var previous: Vector3 = last[leg]
					var speed := sole.distance_to(previous) / dt
					peak = maxf(peak, speed)
					if maxf(previous.y, sole.y) < actor.position.y + .0001:
						contacts += 1
						slide = maxf(slide, speed)
					last[leg] = sole
	actor.transform = start
	var label := "%s %d Hz braking jump peak %.2f m/s, slide %.4f m/s" % [model, rate, peak, slide]
	print(label)
	check(peak < 12. and slide < .08 and contacts > 6 * rate, label)


func _restart(actor: ACTOR, model: String, rate: int, soles: Dictionary) -> void:
	var dt := 1. / rate
	var saddle = actor.mount
	var start := actor.transform
	var peak := 0.
	var angular := 0.
	for pause in [0., .035, .115, .215]:
		for axis in [Vector3.FORWARD, Vector3.RIGHT, Vector3.BACK]:
			for tick in rate / 2:
				var travel := Vector3.BACK * 6.67 * dt
				actor.position += actor.basis * travel
				saddle.advance(dt, travel)
			for tick in roundi(pause * rate):
				saddle.advance(dt, Vector3.ZERO)
			for tick in ceili(.24 * rate):
				var before := []
				for leg in saddle._legs:
					before.append(leg.foot.global_transform)
				var travel: Vector3 = axis * (3.4 if axis.z < 0. else 6.67) * dt
				actor.position += actor.basis * travel
				saddle.advance(dt, travel)
				for i in 4:
					var leg = saddle._legs[i]
					var foot: Transform3D = leg.foot.global_transform
					var last: Transform3D = before[i]
					peak = maxf(peak, (foot * soles[leg]).distance_to(last * soles[leg]) / dt)
					angular = maxf(angular, foot.basis.get_rotation_quaternion().angle_to(last.basis.get_rotation_quaternion()) / dt)
	actor.transform = start
	var label := "%s %d Hz restart peak %.2f m/s, turn %.2f rad/s" % [model, rate, peak, angular]
	print(label)
	check(peak < 21. and angular < 40., label)


func _braking(actor: ACTOR, model: String, rate: int, soles: Dictionary) -> void:
	var dt := 1. / rate
	var saddle = actor.mount
	var start := actor.transform
	var slide := 0.
	var peak := 0.
	var settled := 0.
	var supports := 0
	for axis in [Vector3.BACK, Vector3.FORWARD, Vector3.LEFT, Vector3.RIGHT]:
		var travel: Vector3 = axis * (3.4 if axis.z < 0. else 6.67) * dt
		for phase in [.09, .27, .51, .86]:
			saddle._cycle = phase
			for tick in rate / 2:
				actor.position += actor.basis * travel
				saddle.advance(dt, travel)
			var last := {}
			for leg in saddle._legs:
				last[leg] = leg.foot.to_global(soles[leg])
			for tick in ceili(.55 * rate):
				saddle.advance(dt, Vector3.ZERO)
				var down := 0
				for leg in saddle._legs:
					var foot: Vector3 = leg.foot.to_global(soles[leg])
					var previous: Vector3 = last[leg]
					peak = maxf(peak, foot.distance_to(previous) / dt)
					if absf(foot.y - actor.position.y) < .0001:
						down += 1
						if absf(previous.y - actor.position.y) < .0001:
							slide = maxf(slide, foot.distance_to(previous) / dt)
					last[leg] = foot
				if down >= 2:
					supports += 1
			for leg in saddle._legs:
				settled = maxf(settled, saddle.to_local(last[leg]).distance_to(leg.rest + soles[leg]))
			check(saddle.rider_balance.length() < .01, model + " rider still leaning after halt")
	actor.transform = start
	var label := "%s %d Hz stop slide %.4f m/s, peak %.2f m/s, rest %.4f m" % [model, rate, slide, peak, settled]
	print(label)
	check(slide < .08 and peak < 9. and settled < .002 and supports > 3 * rate, label)


func _bend_contact(actor: ACTOR, model: String, rate: int, soles: Dictionary, speed := 6.67, uneven := false, homeland := "", hold_ticks := 0) -> void:
	var dt := 1. / rate
	var stop := 16 * (rate / 10)
	var resume := stop + hold_ticks * (rate / 10)
	var saddle = actor.mount
	var start := actor.transform
	var peak := 0.
	var span := INF
	var swing := 0.
	var support := 4
	var fit := Vector3.ZERO
	var floor_error := 0.
	var toe_error := 0.
	var field = actor.ground
	var origin := actor.position
	var road := Vector2.ZERO
	var highest_sole := 0.
	if homeland:
		var grade := preload("res://homeland_grade.gd").new(homeland, Vector2(-210., 0.))
		var surface := preload("res://field_footing.gd").new()
		surface.grades.append(grade)
		actor.ground = surface
		saddle.ground = surface
		road = grade.gradient.normalized()
		var approach: Vector2 = grade.center + road * (grade.offset / grade.gradient.length() - speed * 1.05)
		origin = Vector3(approach.x, grade.height(approach), approach.y)
	for sign_turn in [-1., 1.]:
		var last := {}
		var previous := {}
		var measured := {}
		actor.rotation.y = sign_turn * (PI - 1.9)
		if homeland:
			actor.position = origin
			actor.rotation.y = atan2(road.x, road.y)
		var bearing := actor.rotation.y
		if speed < 6.67:
			actor.goal = actor.position
			actor._stride.reset(actor.position)
		for tick in rate * (4 if speed < 6.67 else 2):
			if uneven:
				dt = [.5, 1.75, .75][tick % 3] / rate
			var yaw: float = sign_turn * 2.4 * dt
			if speed < 6.67:
				var paused := tick >= stop and tick < resume
				if tick >= rate and tick < 3 * rate and not paused:
					bearing += -yaw if hold_ticks and tick >= resume else yaw
				if not paused:
					actor.manual_heading = Vector3.BACK.rotated(Vector3.UP, bearing)
				if tick % (rate / 10) == 0:
					actor._stride.sample()
					if not paused:
						actor.goal += actor.manual_heading * speed * .1
				actor._process(dt)
				if hold_ticks and tick == resume - 1:
					var remaining := actor.goal - actor.position
					check(Vector2(remaining.x, remaining.z).length() < .01, model + " did not halt")
				if hold_ticks and tick == rate * 4 - 1:
					check(absf(angle_difference(actor.rotation.y, bearing)) < .01, model + " did not finish turn")
			else:
				var travel := Vector3.BACK * speed * dt
				actor.rotation.y += yaw
				actor.position += actor.basis * travel
				saddle.advance(dt, travel)
			if tick < rate / 2:
				continue
			if uneven:
				var grip := _rider_grip(actor, model)
				fit = fit.max(Vector3(grip.x, grip.y, _saddle_error(actor, _saddle_offset(actor))))
			var feet := []
			var down := 0
			for leg in saddle._legs:
				var sole: Vector3 = leg.foot.to_global(soles[leg])
				feet.append(sole)
				if last.has(leg):
					swing = maxf(swing, sole.distance_to(last[leg]) / dt)
				last[leg] = sole
				if absf(leg.contact.y) > .00001:
					previous.erase(leg)
					continue
				down += 1
				var toe: Vector3 = sole + leg.foot.global_basis.z * .075
				if homeland:
					highest_sole = maxf(highest_sole, sole.y)
					floor_error = maxf(floor_error, absf(sole.y - actor.ground.height(sole)))
					toe_error = maxf(toe_error, absf(toe.y - actor.ground.height(toe)))
				if previous.has(leg):
					peak = maxf(peak, sole.distance_to(previous[leg].center) / dt)
					peak = maxf(peak, toe.distance_to(previous[leg].toe) / dt)
					measured[leg] = true
				previous[leg] = {"center":sole, "toe":toe}
			support = mini(support, down)
			for i in 2:
				span = minf(span, feet[i].distance_to(feet[i + 2]))
		check(measured.size() == 4, model + " missing turn contacts")
	actor.transform = start
	if homeland:
		actor.ground = field
		saddle.ground = field
		actor.shadow.basis = Basis.IDENTITY
		actor.ring.basis = Basis.IDENTITY
		saddle.basis = Basis.IDENTITY
	var label := "%s %d Hz %.2f m/s turn slide %.4f m/s, clearance %.3f m, swing %.3f m/s" % [model, rate, speed, peak, span, swing]
	if hold_ticks:
		label += " pause %d ms" % (100 * hold_ticks)
	if uneven:
		label += " rider contact " + str(fit)
		check(fit[fit.max_axis_index()] < .002, label)
	if homeland:
		label += " %s floor %.5f toe %.5f" % [homeland, floor_error, toe_error]
		check(highest_sole > .04 and floor_error < .002 and toe_error < .008, label)
	print(label)
	check(peak < .08 and span > .14, label)
	if speed < 6.67:
		check(swing < 12., label + " hoof snapped")
	if speed < 2.:
		check(support >= 2, label + " lost walking support")


func _directional(actor: ACTOR, model: String, rate: int, soles: Dictionary) -> void:
	var saddle = actor.mount
	var dt := 1. / rate
	var peak := 0.
	var clearance := INF
	for axis in [Vector3.FORWARD, Vector3.LEFT, Vector3.RIGHT, Vector3(1, 0, 1), Vector3(-1, 0, -1)]:
		var travel: Vector3 = axis.normalized() * (3.4 if axis.z < 0 else 6.67) * dt
		var previous := {}
		var measured := {}
		for tick in rate * 3:
			if tick >= rate * 2 and measured.size() == 4:
				break
			saddle.advance(dt, travel)
			if tick < rate:
				continue
			var feet := []
			for leg in saddle._legs:
				var sole: Vector3 = saddle.to_local(leg.foot.to_global(soles[leg]))
				feet.append(sole)
				if absf(leg.contact.y) > .00001:
					previous.erase(leg)
					continue
				if previous.has(leg):
					peak = maxf(peak, (sole + travel).distance_to(previous[leg]) / dt)
					measured[leg] = true
				previous[leg] = sole
			for i in 2:
				clearance = minf(clearance, feet[i].distance_to(feet[i + 2]))
		check(measured.size() == 4, model + " missing stance samples " + str(axis))
	var label := "%s %d Hz directional slide %.4f m/s, clearance %.3f m" % [model, rate, peak, clearance]
	print(label)
	check(peak < .08 and clearance > .14, label)


func _canter(actor: ACTOR, profile: Dictionary, model: String, rate: int, soles: Dictionary) -> void:
	var dt := 1. / rate
	var saddle = actor.mount
	var arc := preload("res://field_jump.gd").new(profile, false)
	arc.saddle()
	var front := 0.
	var rear := 0.
	var speed := 0.
	var travel := Vector3.BACK * 6.67 * dt
	var previous := {}
	var planted := {}
	var stance := {}
	var landed := {}
	var max_error := 0.
	var max_slide := 0.
	var max_speed := 0.
	var max_turn := 0.
	var lowest := 0.
	var label := "%s %d Hz" % [model, rate]
	for tick in range(-rate, ceili(arc._duration * rate) + rate / 2):
		var jumping := tick >= 0 and tick * dt < arc._duration and arc.advance(dt)
		var last: float = saddle.seat.origin.y
		saddle.advance(dt, travel, arc if jumping else null)
		speed = maxf(speed, absf(saddle.seat.origin.y - last) / dt)
		for leg in saddle._legs:
			var foot: Transform3D = saddle.global_transform.affine_inverse() * leg.foot.global_transform
			var sole: Vector3 = foot * soles[leg]
			var down: bool = absf(leg.contact.y) < .00001
			lowest = minf(lowest, sole.y)
			if down:
				max_error = maxf(max_error, sole.distance_to(leg.contact))
				if tick < 0:
					stance[leg] = true
			if jumping and arc.flight > .89 and sole.y < .002:
				landed[leg] = true
				if leg.fore and front == 0.:
					front = arc._elapsed
				elif not leg.fore and rear == 0.:
					rear = arc._elapsed
			if previous.has(leg):
				var before: Transform3D = previous[leg]
				max_speed = maxf(max_speed, foot.origin.distance_to(before.origin) / dt)
				max_turn = maxf(max_turn, foot.basis.get_rotation_quaternion().angle_to(before.basis.get_rotation_quaternion()) / dt)
				if tick < 0 and tick > -rate / 2 and down and planted[leg]:
					max_slide = maxf(max_slide, (sole + travel).distance_to(before * soles[leg]) / dt)
			previous[leg] = foot
			planted[leg] = down
	check(stance.size() == 4 and landed.size() == 4, label + " missing foot contacts")
	check(front > 0. and rear - front > .055 and rear - front < .22, label + " landing order")
	check(speed < 4.9, label + " saddle speed spike")
	check(max_error < .005 and lowest > -.005, label + " sole missed the ground")
	check(max_slide < .08, label + " sliding through stance")
	check(max_speed < 16. and max_turn < 40. and max_turn * dt < 1., label + " hoof snapped")
	print("%s: %.3f s between contacts, peak seat speed %.2f m/s, planted error %.2f mm, slide %.3f m/s" % [label, rear - front, speed, max_error * 1000., max_slide])


func _lynx_tail(profile: Dictionary, rate: int) -> void:
	var mount := preload("res://field_mount.gd").new()
	root.add_child(mount)
	if not mount.setup("lynx"):
		check(false, "Missing lynx rig")
		mount.free()
		return
	var veil := mount._plumes[2] as MeshInstance3D
	var tip := Vector3.ZERO
	for v in veil.mesh.get_faces():
		if v.z < tip.z:
			tip = v
	check(tip.z < -.35, "Missing center tail tip")
	var dt := 1. / rate
	var highest := -INF
	var lowest := INF
	var fastest := 0.
	for start in [0., .77, 1.54, 2.31]:
		var arc := JUMP.new(profile, false)
		arc.saddle()
		mount._time = start
		var last := Vector3.ZERO
		for tick in range(-rate, ceili(arc._duration * rate) + rate / 2):
			var jumping := tick >= 0 and tick * dt < arc._duration and arc.advance(dt)
			mount.advance(dt, Vector3.BACK * 6.67 * dt, arc if jumping else null)
			var point := veil.to_global(tip)
			var relative := point - mount._dock.global_position
			if tick > -rate:
				fastest = maxf(fastest, last.distance_to(relative) / dt)
			last = relative
			lowest = minf(lowest, point.y)
			if jumping and arc.flight >= .75 and arc.flight <= 1.18:
				highest = maxf(highest, relative.y)
	print("Lynx %d Hz landing tail rise %.3f m, clearance %.3f m, peak %.3f m/s" % [rate, highest, lowest, fastest])
	check(is_finite(highest) and highest < .32, "Center plume obscures Vara on landing")
	check(lowest > .35 and fastest < 6., "Lynx tail snapped or dragged")
	mount.free()


func _turn(model: String, rate: int) -> void:
	var dt := 1. / rate
	var label := "%s %d Hz" % [model, rate]
	var tips := ["Dock/Switch/Arch/Sickle"]
	if model == "lynx":
		tips = ["Dock/Switch/Veil", "DockL/SwitchL/VeilL", "DockR/SwitchR/VeilR"]
	elif model == "drake":
		tips = ["WingL", "WingR", "Dock/Switch"]
	elif model == "groveback":
		tips = ["Frond0", "Frond1", "Frond2", "Frond3", "Frond4", "Frond5"]
	elif model == "nightfin":
		tips.clear()
		for i in 6:
			tips.append("Tendril%d/Wave%d/Tip%d" % [i, i, i])
	var traces := []
	for direction in [-1., 1.]:
		var mount := preload("res://field_mount.gd").new()
		root.add_child(mount)
		mount.rotation.y = PI - .1
		if not mount.setup(model):
			check(false, label + " missing turn rig")
			mount.free()
			return
		var nodes: Array[Node3D] = []
		for path in tips:
			var tip := mount._barrel.get_node_or_null(path) as Node3D
			if not tip:
				check(false, label + " missing " + path)
				mount.free()
				return
			nodes.append(tip)
		var trace := []
		for tick in 2 * rate:
			if tick < rate:
				mount.rotate_y(direction * 2. * dt)
			mount.advance(dt, Vector3.BACK * 6.67 * dt)
			var sample := []
			for tip in nodes:
				var local := mount._barrel.global_basis.inverse() * tip.global_basis
				sample.append(local.get_rotation_quaternion())
			trace.append(sample)
		traces.append(trace)
		mount.free()
	for i in tips.size():
		var left: Quaternion = traces[0][rate - 1][i]
		var right: Quaternion = traces[1][rate - 1][i]
		var bend := left.angle_to(right)
		var residual: float = traces[0][-1][i].angle_to(traces[1][-1][i])
		check(bend > .04 and residual < .01, label + " turn response " + tips[i])
		for trace in traces:
			var peak := 0.
			for tick in range(1, trace.size()):
				peak = maxf(peak, trace[tick][i].angle_to(trace[tick - 1][i]) / dt)
			check(peak < 8., label + " snapped " + tips[i])


func _arc(actor: ACTOR, profile: Dictionary, reduced: bool) -> float:
	var label: String = profile.style + (" reduced" if reduced else " full")
	var start := actor.position
	var shadow := actor.shadow.transform
	var peak := 0.
	check(actor.jump(profile, reduced), label + " did not start")
	check(not actor.jump(profile, reduced), label + " restarted in flight")
	var contacts := []
	actor.bones.leap.contact.connect(func(landed: bool): contacts.append(landed))
	for tick in 101:
		actor._process(profile.duration / 100.)
		peak = maxf(peak, actor.rig.position.y)
		check(actor.position == start and actor.goal == start, label + " displaced actor")
		check(actor.shadow.transform == shadow, label + " displaced shadow")
		if tick < 99:
			check(actor.jumping, label + " ended early")
		if tick == 49:
			check(actor.rig.position.y > 0., label + " grounded at midpoint")
			check(not actor.jump(profile, reduced), label + " double jumped")
	check(not actor.jumping and actor.rig.position.y == 0., label + " failed to land")
	check(contacts == [false, true], label + " missing or duplicate jump sound")
	return peak


func _soles(runner: ACTOR) -> Dictionary:
	var soles := {}
	for leg in runner.bones._legs:
		var points := PackedVector3Array()
		for i in leg.full_boot.get_surface_count():
			for vertex in leg.full_boot.surface_get_arrays(i)[Mesh.ARRAY_VERTEX]:
				var local: Vector3 = vertex - leg.lower
				if local.y <= -.075 and not points.has(local):
					points.append(local)
		soles[leg.foot] = points
	return soles


func _raised_bridge(segmented: bool) -> RefCounted:
	var field := preload("res://field_footing.gd").new()
	field.grades.append(preload("res://homeland_grade.gd").new("kest", Vector2(-210., 0.)))
	if segmented:
		for i in 9:
			var left := -202. + i + (.02 if i > 0 else 0.)
			var right := -201. + i - (.02 if i < 8 else 0.)
			var plank := BoxMesh.new()
			plank.size = Vector3(right - left, .12, 3.)
			field.place(plank, Transform3D(Basis.IDENTITY, Vector3((left + right) * .5, .06, 0.)), true)
	else:
		var deck := BoxMesh.new()
		deck.size = Vector3(9., .12, 3.)
		field.place(deck, Transform3D(Basis.IDENTITY, Vector3(-197.5, .06, 0.)), true)
	return field


func _foot_bridge(profile: Dictionary, rate: int) -> void:
	var field := _raised_bridge(rate == 60)
	var dt := 1. / rate
	var worst := Vector2.ZERO
	var tilt := 0.
	for edge in [-202., -193.]:
		for direction in [-1., 1.]:
			for stop in [false, true]:
				var baseline := PackedVector3Array()
				var soles := PackedVector3Array()
				var flat := _crossing(profile, rate, edge, direction, stop, preload("res://field_footing.gd").new(), baseline)
				var path := _crossing(profile, rate, edge, direction, stop, field, soles)
				if profile.style != "fenn":
					check(soles.size() == 2 * path.size(), "Missing airborne boots")
				check(soles.size() == baseline.size(), "Mismatched boot samples")
				for i in soles.size():
					tilt = maxf(tilt, rad_to_deg(soles[i].angle_to(baseline[i])))
				check(path.size() == flat.size(), "Mismatched samples")
				for i in path.size():
					path[i] -= flat[i]
					if i >= 2:
						var change := path[i] - 2. * path[i - 1] + path[i - 2]
						worst[int(stop)] = maxf(worst[int(stop)], absf(change) / (dt * dt))
	if rate == 60 and profile.style != "fenn":
		var level := PackedVector3Array()
		var angled := PackedVector3Array()
		_crossing(profile, rate, -202., 1., false, preload("res://field_footing.gd").new(), level, .77)
		_crossing(profile, rate, -202., 1., false, field, angled, .77)
		check(angled.size() == level.size() and not angled.is_empty(), "Missing diagonal samples")
		for i in angled.size():
			tilt = maxf(tilt, rad_to_deg(angled[i].angle_to(level[i])))
	var label := "%s %d Hz bridge excess acceleration %s" % [profile.style, rate, worst]
	check(worst.x < .1 and worst.y < 12., label)
	label += " airborne sole error %.5f degrees" % tilt
	check(tilt < .01, label)
	print(label)


func _crossing(profile: Dictionary, rate: int, edge: float, direction: float, stop: bool, field: RefCounted, soles: PackedVector3Array, angle := 0.) -> Array[float]:
	var dt := 1. / rate
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.ground = field
	actor.spawn({"hero_id": profile.style, "id": "0", "x": edge - direction * (1. + .48 * profile.duration) * 4.6, "z": 0.}, false)
	actor.rotation.y = direction * PI * .5
	actor.bones.footing = actor.shoe
	var samples: Array[float] = []
	var fins := {}
	if profile.style == "fenn":
		for part in ["Tail", "Fluke"]:
			var node := actor.rig.find_child(part, true, false) as MeshInstance3D
			var points := PackedVector3Array()
			for i in node.mesh.get_surface_count():
				points.append_array(node.mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX])
			fins[actor.bones.find_bone(part)] = points
	var lowest := INF
	var crossed := false
	for tick in range(-rate, rate):
		if tick % (rate / 10) == 0:
			actor._stride.sample()
			if not stop or tick < rate * .4 * profile.duration:
				actor.goal.x += direction * .46
		if tick == 0:
			check(actor.jump(profile, false), "Jump refused at bridge")
		if angle != 0.:
			actor.manual_heading = Vector3.RIGHT.rotated(Vector3.UP, angle)
		actor._process(dt)
		var arc = actor.bones.leap
		if tick >= 0:
			for bone in fins:
				var part_pose: Transform3D = actor.bones.global_transform * actor.bones.get_bone_global_pose(bone)
				for vertex in part_pose * fins[bone]:
					if vertex.y <= actor.position.y + .32:
						lowest = minf(lowest, vertex.y - field.height(vertex) - field.sample(vertex))
		if not arc or arc.flight < .21 or arc.flight > .79:
			continue
		crossed = crossed or (actor.position.x - edge) * direction > 0.
		var pose: Transform3D = actor.bones.get_bone_global_pose(actor.bones._ids.Traveler)
		var hip: Vector3 = actor.bones.to_global(pose * (Vector3.UP * actor.bones._hip))
		samples.append(hip.y - arc.lift)
		for leg in actor.bones._legs:
			soles.append(actor.bones.get_bone_global_pose(leg.foot).basis.y)
	if fins:
		check(is_finite(lowest) and lowest >= -.001, "Fenn bridge clearance %.4f at %d Hz" % [lowest, rate])
	check(samples.size() >= 4 and (crossed or stop), "Incomplete bridge crossing " + profile.style)
	actor.free()
	return samples


func _bank_turn(profile: Dictionary, model: String, rate: int, variable := false) -> void:
	var dt := 1. / rate
	var fit := Vector3.ZERO
	var peak := Vector2.ZERO
	var footing := Vector2.ZERO
	for sign_x in [-1., 1.]:
		for brake in [false, true]:
			var actor := ACTOR.new()
			root.add_child(actor)
			actor.set_process(false)
			actor.ground = _raised_bridge(variable)
			var edge := -202. if sign_x > 0. else -193.
			actor.spawn({"hero_id": profile.style, "id": "0", "x": edge - sign_x * (12.35 if variable and not brake else 10.67), "z": 0.}, false)
			actor.rotation.y = sign_x * PI * .5
			actor.set_mount(model)
			var prior := Vector3.ZERO
			var flying := false
			var planted := {}
			var touched := {}
			var launch := Vector3.ZERO
			var landed := false
			var seconds := -1.
			for tick in range(-rate, 2 * rate):
				if variable:
					dt = (.6 if tick % 2 == 0 else 1.4) / rate
				if tick % (rate / 10) == 0:
					seconds = float(tick) / rate
				var heading := Vector3.BACK.rotated(Vector3.UP, sign_x * (PI * .5 - clampf(seconds - .35, 0., .85) * 1.7))
				actor.manual_heading = heading
				if tick % (rate / 10) == 0:
					actor._stride.sample()
					if not brake or seconds < .6:
						actor.goal += heading * .667
				if tick == 0:
					launch = actor.basis.z
					check(actor.jump(profile, false), model + " refused bank jump")
				actor._process(dt)
				seconds += dt
				if tick < 0:
					continue
				var grip := _rider_grip(actor, model)
				fit = fit.max(Vector3(grip.x, grip.y, _saddle_error(actor, _saddle_offset(actor))))
				var up: Vector3 = actor.mount.global_basis.y
				if prior != Vector3.ZERO:
					var speed := prior.angle_to(up) / dt
					var airborne: bool = actor.jumping and actor.bones.leap.flight > 0. and actor.bones.leap.flight < 1.
					flying = flying or airborne
					if flying and not airborne:
						if not landed:
							landed = true
							check(launch.angle_to(actor.basis.z) > .6, model + " missing turn in flight")
							check(absf(up.x) > .05, model + " missed the slope")
							check((actor.position.z < .5) == brake, model + " missed brake timing")
						for leg in actor.mount._legs:
							if leg.contact.y > .00001:
								planted.erase(leg)
								continue
							var sole: Vector3 = leg.foot.to_global(Vector3(0., -leg.rest.y, leg.SOLE_FORWARD))
							var error: float = absf(sole.y - actor.ground.resident_height(sole))
							footing.x = maxf(footing.x, error)
							if planted.has(leg):
								touched[leg] = true
								footing.y = maxf(footing.y, sole.distance_to(planted[leg]) / dt)
							planted[leg] = sole
					var index := int(not airborne)
					peak[index] = maxf(peak[index], speed)
				prior = up
			check(landed and not actor.jumping and touched.size() == 4, model + " incomplete bank jump")
			check(launch.angle_to(actor.basis.z) > 1., model + " incomplete turn")
			actor.free()
	var label := "%s %d Hz bank air/ground rad/s %s grip/boot/seat mm %s" % [model, rate, peak, fit * 1000.]
	label += " gap m/slide m/s %s" % footing
	print(label, " variable ", variable)
	check(peak.x < .5 and peak.y < (.35 if variable else .1) and footing.x < .001 and footing.y < .08, label)
	check(fit.x < .002 and fit.y < .002 and fit.z < .002, label)


func _saddle_support() -> void:
	var field := preload("res://field_footing.gd").new()
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.ground = field
	actor.spawn({"hero_id": "alden", "id": "0", "x": 0., "z": 0.}, false)
	check(actor.shoe(Vector3.ZERO) == 0., "Unexpected support under resting boots")
	var board := MeshInstance3D.new()
	var mesh := BoxMesh.new()
	mesh.size = Vector3(4., .12, 4.)
	board.mesh = mesh
	board.position.y = .06
	check(field.saddle_deck(Vector3.ZERO) == 0., "Unexpected support on empty ground")
	check(field.resident_height(Vector3.ZERO) == 0., "Unexpected support under resident")
	field.repair([board], true)
	check(is_equal_approx(field.saddle_deck(Vector3.ZERO), .12), "Missed restored planks")
	check(is_equal_approx(field.resident_height(Vector3.UP), .12), "Resident missed restored boards")
	check(is_equal_approx(actor.shoe(Vector3.ZERO), .12), "Resting boots missed the repair")
	actor.position.y = .04
	check(is_equal_approx(actor.shoe(Vector3.ZERO), .08), "Support retained the previous actor height")
	field.repair([board], false)
	check(field.saddle_deck(Vector3.ZERO) == 0., "Kept missing planks")
	check(field.resident_height(Vector3.ZERO) == 0., "Resident stood on missing boards")
	check(is_equal_approx(actor.shoe(Vector3.ZERO), -.04), "Resting boots stood on missing boards")
	field.place(mesh, board.transform, true)
	check(is_equal_approx(field.saddle_deck(Vector3.ZERO), .12), "Missed new deck")
	check(is_equal_approx(field.resident_height(Vector3.ZERO), .12), "Resident missed new deck")
	for i in field.MAX_RESIDENT_SAMPLES + 1:
		var at := Vector3(1.95 + .0001 * i, 0., 0.)
		check(field.resident_height(at) == field.height(at) + field.sample(at), "Resident rounded the board edge")
	check(field._resident_heights.size() <= field.MAX_RESIDENT_SAMPLES, "Resident heights grew without bound")
	check(is_equal_approx(field.resident_height(Vector3.ZERO), .12), "Resident lost the deck after walking")
	field.unload()
	check(field.resident_height(Vector3.UP) == 0., "Resident kept unloaded deck")
	check(is_equal_approx(actor.shoe(Vector3.ZERO), -.04), "Resting boots kept unloaded deck")
	actor.free()
	check(field.saddle_deck(Vector3.ZERO) == 0., "Kept unloaded deck")
	board.free()


func _bridge_ride(profile: Dictionary, model: String, rate: int) -> void:
	var field := _raised_bridge(rate == 60)
	var dt := 1. / rate
	var velocity := 0.
	var acceleration := 0.
	var gap := 0.
	var fit := Vector3.ZERO
	var contacts := {}
	for direction in [-1., 1.]:
		var actor := ACTOR.new()
		root.add_child(actor)
		actor.set_process(false)
		actor.ground = field
		actor.spawn({"hero_id": profile.style, "id": "0", "x": -197.5 - direction * 10., "z": 0.}, false)
		actor.rotation.y = direction * PI * .5
		actor.set_mount(model)
		var last := 0.
		var prior := 0.
		var highest := 0.
		for tick in range(rate * 3):
			if tick % (rate / 10) == 0:
				actor._stride.sample()
				actor.goal.x += direction * .667
			actor._process(dt)
			var ride = actor.mount
			var y: float = ride.global_position.y - field.height(actor.position)
			highest = maxf(highest, y)
			var speed := (y - last) / dt
			velocity = maxf(velocity, absf(speed))
			acceleration = maxf(acceleration, absf(speed - prior) / dt)
			last = y
			prior = speed
			if tick < rate / 3:
				continue
			var grip := _rider_grip(actor, model)
			fit = fit.max(Vector3(grip.x, grip.y, _saddle_error(actor, _saddle_offset(actor))))
			for leg in ride._legs:
				if leg.contact.y > .00001:
					continue
				var sole: Vector3 = leg.foot.to_global(Vector3(0., -leg.rest.y, leg.SOLE_FORWARD))
				gap = maxf(gap, absf(sole.y - field.height(sole) - field.sample(sole)))
				if sole.x > -202. and sole.x < -193.:
					contacts[leg] = true
		check(highest > .119 and last < .001, model + " missed deck crossing")
		actor.free()
	var label := "%s %d Hz deck %.3f m/s %.2f m/s² gap %.3f mm rider %s mm" % [model, rate, velocity, acceleration, gap * 1000., fit * 1000.]
	print(label)
	check(contacts.size() == 8 and gap < .002 and fit.length() < .004, label)
	check(velocity < 1.25 and acceleration < 24., label)


func _bridge_jump(profile: Dictionary, model: String, rate: int, variable := false) -> void:
	var field := _raised_bridge(variable)
	var loaded_knee := Vector2(180., 180.)
	var hock_angle := Vector2.ZERO
	var hock_speed := Vector2.ZERO
	var socket_shift := 0.
	check(field.sample(Vector3(-200., 0., 0.)) > .11, "Missing raised bridge deck")
	var dt := 1. / rate
	var worst := 0.
	var braking := 0.
	var bank_rate := Vector2.ZERO
	var saddle_rate := Vector2.ZERO
	var fit := Vector3.ZERO
	var slide := 0.
	var gap := 0.
	for edge in [-202., -193.]:
		for direction in [-1., 1.]:
			for stop in [false, true]:
				var actor := ACTOR.new()
				root.add_child(actor)
				actor.set_process(false)
				actor.ground = field
				actor.spawn({"hero_id": profile.style, "id": "0", "x": edge - direction * 10.67, "z": 0.}, false)
				actor.rotation.y = direction * PI * .5
				actor.set_mount(model)
				var heights: Array[float] = []
				var prior_up := Vector3.ZERO
				var prior_seat := Vector3.ZERO
				var planted := {}
				var touched := {}
				var crossed := false
				var prev_hock := {}
				for tick in range(-rate, 2 * rate):
					if variable:
						dt = (.64 if tick % 2 == 0 else 1.36) / rate
					if tick % (rate / 10) == 0:
						actor._stride.sample()
						if not stop or tick < rate * .6:
							actor.goal.x += direction * .667
					if tick == 0:
						check(actor.jump(profile, false), model + " refused bridge jump")
					actor._process(dt)
					var arc = actor.bones.leap
					if tick >= 0:
						var grip := _rider_grip(actor, model)
						fit = fit.max(Vector3(grip.x, grip.y, _saddle_error(actor, _saddle_offset(actor))))
					if model == "stag" and arc and not stop and (direction > 0.) == (edge == -202.):
						var seconds: float = (arc.flight - 1.) * arc.airtime
						if seconds >= -.12:
							for leg in actor.mount._legs:
								if leg.fore:
									continue
								var joint: Vector3 = leg.shin.global_position
								var upper: Vector3 = leg.thigh.global_position - joint
								var lower: Vector3 = leg.foot.global_position - joint
								var angle := rad_to_deg(upper.angle_to(lower))
								var heading := int(direction < 0.)
								if seconds >= -.04 and seconds <= .15:
									hock_angle[heading] = maxf(hock_angle[heading], angle)
								socket_shift = maxf(socket_shift, leg.hip.position.distance_to(leg.socket))
								hock_speed[heading] = maxf(hock_speed[heading], absf(angle - prev_hock.get(leg, angle)) / dt)
								prev_hock[leg] = angle
					if tick > 0 and (not arc or arc.flight >= 1.):
						for leg in actor.mount._legs:
							if leg.contact.y > .00001:
								planted.erase(leg)
								continue
							var sole: Vector3 = leg.foot.to_global(Vector3(0., -leg.rest.y, leg.SOLE_FORWARD))
							var inside := sole.x > -201.85 and sole.x < -193.15 and absf(sole.z) < 1.35
							if leg.fore and arc and (arc.flight - 1.) * arc.airtime <= .15:
								var joint: Vector3 = leg.shin.global_position
								var upper: Vector3 = leg.hip.global_position - joint
								var lower: Vector3 = leg.foot.global_position - joint
								var heading := int(direction < 0.)
								var angle := rad_to_deg(upper.angle_to(lower))
								loaded_knee[heading] = minf(loaded_knee[heading], angle)
							var deck_height: float = .12 if inside else field.sample(sole)
							gap = maxf(gap, absf(sole.y - field.height(sole) - deck_height))
							if planted.has(leg):
								slide = maxf(slide, sole.distance_to(planted[leg]) / dt)
								touched[leg] = true
							planted[leg] = sole
					if not arc or arc.flight <= 0. or arc.flight > 1.:
						continue
					var up: Vector3 = actor.mount.global_basis.y
					var seat: Vector3 = actor.mount._saddle.global_basis.y.normalized()
					if prior_up != Vector3.ZERO:
						var state := int(stop)
						bank_rate[state] = maxf(bank_rate[state], prior_up.angle_to(up) / dt)
						saddle_rate[state] = maxf(saddle_rate[state], prior_seat.angle_to(seat) / dt)
					prior_up = up
					prior_seat = seat
					if arc.flight < .18 or arc.flight > .82:
						continue
					heights.append(actor.mount._barrel.global_position.y)
					crossed = crossed or absf(actor.position.x - edge) < .25
					if heights.size() >= 3:
						var prior_dt := 2. / rate - dt
						var velocity := (heights[-1] - heights[-2]) / dt
						var last := (heights[-2] - heights[-3]) / prior_dt
						var error := absf((velocity - last) * rate + 9.81)
						if stop:
							braking = maxf(braking, error)
						else:
							worst = maxf(worst, error)
				check(touched.size() == 4 and heights.size() >= 10 and (stop or crossed) and not actor.jumping, model + " incomplete bridge flight")
				actor.free()
	var label := "%s %d Hz bridge acceleration error moving %.3f braking %.3f" % [model, rate, worst, braking]
	label += " loaded knee +X %.2f -X %.2f degrees" % [loaded_knee.x, loaded_knee.y]
	label += " bank %.3f %.3f saddle %.3f %.3f rad/s" % [bank_rate.x, bank_rate.y, saddle_rate.x, saddle_rate.y]
	label += " slide %.4f m/s gap %.2f mm variable=%s" % [slide, gap * 1000., variable]
	label += " reins %.2f stirrup %.2f seat %.2f mm" % [fit.x * 1000., fit.y * 1000., fit.z * 1000.]
	print(label)
	if model == "stag":
		print("Stag hock angle ", hock_angle, " peak degrees/s ", hock_speed, " socket ", socket_shift)
		for heading in 2:
			check(hock_angle[heading] > 100. and hock_angle[heading] < 145., label + " locked hock")
			check(hock_speed[heading] < 1750., label + " hock snapped on recovery")
		check(socket_shift < .08, label + " hind leg separated from haunch")
	var minimum := Vector2(100., 110.) if model == "bay" else Vector2(73., 79.)
	for heading in 2:
		check(loaded_knee[heading] > minimum[heading] and loaded_knee[heading] < 180., label)
	check(fit.x < .002 and fit.y < .002 and fit.z < .002, label)
	check(worst < 1. and braking < 12., label)
	check(maxf(bank_rate.x, bank_rate.y) < .5 and maxf(saddle_rate.x, saddle_rate.y) < 1.55, label)
	check(slide < .08 and gap < .001, label)


func _hillside(profile: Dictionary, rate: int, reverse: bool, turn: int, late: bool, jitter := 0.) -> void:
	var stop := turn == 0
	var field := preload("res://field_footing.gd").new()
	var grade := preload("res://homeland_grade.gd").new(profile.style, Vector2(-210., 0.))
	field.grades.append(grade)
	var direction := grade.gradient.normalized()
	var start: Vector2 = grade.center + direction * (grade.offset / grade.gradient.length() - 2.)
	if reverse:
		start += direction * (grade.rise / grade.gradient.length() + 4.)
		direction = -direction
	var runner := ACTOR.new()
	root.add_child(runner)
	runner.set_process(false)
	runner.ground = field
	runner.spawn({"hero_id": profile.style, "id": "0", "x": start.x, "z": start.y}, false)
	runner.rotation.y = atan2(direction.x, direction.y)
	runner.bones.footing = runner.shoe
	var soles := _soles(runner)
	var events := []
	var label := "%s %d Hz downhill=%s turn=%d late=%s" % [profile.style, rate, reverse, turn, late]
	if jitter != 0.:
		label += " jitter=" + str(jitter)
	var change := floori(profile.duration * runner.bones.JUMP.TOUCHDOWN * 10.) if late else 3
	var landed := false
	var touch_tick := -1
	var since_contact := 0.
	var recovery := 0.
	var prior := {}
	var peak_speed := 0.
	var peak_tick := 0
	var low := 0.
	var drift := 0.
	var anchors := {}
	var gap_at_landing := INF
	var gap_at_launch := INF
	var last := INF
	for tick in 2 * rate:
		if tick % (rate / 10) == 0:
			runner._stride.sample()
			var moved := direction
			if tick >= rate + change * (rate / 10):
				moved = Vector2.ZERO if stop else direction.rotated(PI * .45 * turn)
			runner.goal += Vector3(moved.x, 0., moved.y) * .46
		if tick == rate:
			check(runner.jump(profile, false), label + " jump refused")
			runner.bones.leap.contact.connect(func(landing: bool): events.append(landing))
		var frame := (1. + (jitter if tick % 2 == 0 else -jitter)) / rate
		runner._process(frame)
		if landed:
			since_contact += frame
		if tick < rate:
			continue
		var gap := INF
		for leg in runner.bones._legs:
			var boot: Transform3D = runner.bones.global_transform * runner.bones.get_bone_global_pose(leg.foot)
			if prior.has(leg.foot) and tick >= rate + change * (rate / 10) and (not landed or since_contact <= .100001):
				var speed := boot.origin.distance_to(prior[leg.foot]) / frame
				if speed > peak_speed:
					peak_speed = speed
					peak_tick = tick
			prior[leg.foot] = boot.origin
			for sole in boot * soles[leg.foot]:
				gap = minf(gap, sole.y - field.height(sole))
			if not landed or not leg.fixed or absf(leg.roll) > .01:
				anchors.erase(leg.foot)
			elif anchors.has(leg.foot):
				drift = maxf(drift, boot.origin.distance_to(anchors[leg.foot]))
			else:
				anchors[leg.foot] = boot.origin
		low = minf(low, gap)
		if not events.is_empty():
			if events.pop_back():
				landed = true
				touch_tick = tick
				gap_at_landing = gap
				check(runner.position.y > 0. and runner.position.y < grade.rise, label + " missed slope")
			else:
				gap_at_launch = last
		if landed and since_contact <= .050001:
			recovery = maxf(recovery, absf(gap))
		last = gap
	print("%s speed %.3f tick %d touchdown %d" % [label, peak_speed, peak_tick, touch_tick])
	check(peak_speed < 16., label + " ankle snapped " + str(peak_speed))
	check(recovery < .01, label + " lost contact after landing " + str(recovery))
	if stop:
		check(runner.motion < .05, label + " still moving")
	else:
		check(-turn * angle_difference(atan2(direction.x, direction.y), runner.rotation.y) > 1.2, label + " missed turn")
	print("%s launch %.5f land %.5f low %.5f slip %.5f" % [label, gap_at_launch, gap_at_landing, low, drift])
	check(absf(gap_at_launch) < .01 and absf(gap_at_landing) < .01 and low > -.002 and drift < .003, label + " bad support")
	runner.free()


func _jump_turn(profile: Dictionary, rate: int, side: float) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": profile.style, "x": 0., "z": 0.}, false)
	var dt := 1. / rate
	for tick in rate:
		actor._process(dt)
	var start := actor.rotation.y
	check(actor.jump(profile, false), profile.style + " standing jump refused")
	var arc = actor.bones.leap
	var soles := _soles(actor)
	var landing_gap := INF
	var airborne_steps := 0
	var planted_turn := 0.
	var turn := 0.
	for tick in rate * 2:
		var before := actor.rotation.y
		var goal := start + side * minf(2.45, (tick + 1) * dt * 3.5)
		actor.manual_heading = Vector3.BACK.rotated(Vector3.UP, goal)
		actor._process(dt)
		if actor.jumping:
			if arc.flight > 0. and arc.flight < 1.:
				if actor.bones._pivot_step < 1.:
					airborne_steps += 1
				turn += side * angle_difference(before, actor.rotation.y)
			else:
				planted_turn += absf(angle_difference(before, actor.rotation.y))
				if arc.flight >= 1. and is_inf(landing_gap):
					for leg in actor.bones._legs:
						var boot: Transform3D = actor.bones.global_transform * actor.bones.get_bone_global_pose(leg.foot)
						for sole in boot * soles[leg.foot]:
							landing_gap = minf(landing_gap, sole.y)
	var label := "%s %d Hz side %d air steps %d planted %.3f flight %.3f" % [profile.style, rate, side, airborne_steps, planted_turn, turn]
	print(label)
	check(absf(landing_gap) < .009, label + " landing gap " + str(landing_gap))
	check(airborne_steps == 0 and planted_turn < .001 and turn > 1., label)
	check(absf(angle_difference(actor.rotation.y, start + side * 2.45)) < .005, label + " missed heading")
	actor.free()


func _running_rates(profile: Dictionary) -> void:
	for rate in [30, 60, 120]:
		_running(profile, rate)
	_running(profile, 60, true)


func _running(profile: Dictionary, rate: int, variable := false) -> void:
	var runner := ACTOR.new()
	root.add_child(runner)
	runner.set_process(false)
	runner.spawn({"id": "0", "hero_id": profile.style, "x": 0., "z": 0.}, false)
	var dt := 1. / rate
	var packet := rate / 10
	var interval := ceili(rate * (profile.duration + .137))
	var contacts := 0
	var pushes := 0
	var last_gap := INF
	var launch_gap := 0.
	var worst := 0.
	var label := "%s %d Hz" % [profile.style, rate] + (" variable" if variable else "")
	var soles := _soles(runner)
	var events := []
	var next := rate
	var jump_count := 0
	for tick in rate * 2 + 12 * interval:
		if tick % packet == 0:
			runner._stride.sample()
			runner.goal.x += .46
		if tick == next and jump_count < 12:
			next += interval + roundi(rate * maxi(0, jump_count - 6) * .047)
			jump_count += 1
			check(runner.jump(profile, jump_count % 2 == 0), label + " running jump refused")
			runner.bones.leap.contact.connect(func(landing: bool): events.append(landing))
		var frame := dt
		if variable:
			frame *= .5 if tick % 2 == 0 else 1.5
		runner._process(frame)
		if not runner.jumping and events.is_empty():
			continue
		var gap := INF
		for leg in runner.bones._legs:
			var boot: Transform3D = runner.bones.global_transform * runner.bones.get_bone_global_pose(leg.foot)
			for sole in boot * soles[leg.foot]:
				gap = minf(gap, sole.y)
		if not events.is_empty():
			if events.pop_back():
				contacts += 1
				worst = maxf(worst, absf(gap))
			else:
				pushes += 1
				launch_gap = maxf(launch_gap, absf(last_gap))
		last_gap = gap
	check(pushes == 12 and launch_gap < .009, label + " launch gap " + str(launch_gap))
	print("%s push gap %.5f" % [label, launch_gap])
	check(contacts == 12 and worst < .009, label + " running landing gap " + str(worst))
	print("%s running gap %.5f" % [label, worst])
	runner.free()


func _air_strike(story: Dictionary, hz: int) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.spawn({"id": "0", "hero_id": story.id, "x": 0., "z": 0.}, false)
	var dt := 1. / hz
	var label := "%s at %d Hz" % [story.id, hz]
	for tick in ceili(.25 * hz):
		actor._process(dt)
	check(actor.jump(story.jump, false), label + " failed to jump")
	for tick in roundi(story.jump.duration * (JUMP.TAKEOFF + JUMP.TOUCHDOWN) * .5 * hz):
		actor._process(dt)
	var poses := {}
	for joint in ["Traveler", "GloveR", "GloveL"]:
		var index: int = actor.bones.find_bone(joint)
		check(index >= 0, label + " missing " + joint)
		poses[joint] = actor.bones.get_bone_pose_rotation(index)
	actor.gesture("attack")
	actor._process(dt)
	check(actor.jumping and actor.attack > 0., label + " interrupted the jump or strike")
	for joint in poses:
		var current: Quaternion = actor.bones.get_bone_pose_rotation(actor.bones.find_bone(joint))
		var speed := rad_to_deg(current.angle_to(poses[joint])) * hz
		check(speed < (460. if joint == "Traveler" else 900.), "%s snapped %s at %.1f degrees/s" % [label, joint, speed])
	for tick in hz:
		actor._process(dt)
	check(not actor.jumping and actor.attack == 0., label + " failed to recover")
	actor.free()


func _unload_grade(profile: Dictionary) -> void:
	var field := preload("res://field_footing.gd").new()
	var grade := preload("res://homeland_grade.gd").new(profile.style, Vector2(-210., 0.))
	field.grades.append(grade)
	var start := grade.center + grade.gradient.normalized() * ((grade.offset + grade.rise * .5) / grade.gradient.length())
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.set_process(false)
	actor.ground = field
	actor.spawn({"id": "0", "hero_id": profile.style, "x": start.x, "z": start.y}, false)
	actor.bones.footing = actor.shoe
	actor._process(1. / 60.)
	check(actor._footprint_grade.w > 0. and actor.shadow.basis != Basis.IDENTITY, profile.style + " missing slope")
	actor.ground = null
	actor._process(1. / 60.)
	check(actor._footprint_grade == Vector4.ZERO, profile.style + " retained old grade")
	for patch in [actor.shadow, actor.ring]:
		check(patch.basis == Basis.IDENTITY and patch.material_override.get_shader_parameter("footprint_grade") == Vector4.ZERO, profile.style + " retained sloped patch")
	_interruptions(actor, profile)
	actor.free()


func _interruptions(actor: ACTOR, profile: Dictionary) -> void:
	var label: String = profile.style
	actor.down = true
	check(not actor.jump(profile, false), label + " jumped while down")
	actor.down = false
	actor.gathering = true
	check(not actor.jump(profile, false), label + " interrupted gathering")
	actor.gathering = false
	actor.gesture("attack")
	check(actor.jump(profile, false), label + " blocked jump during attack")
	actor._process(.1)
	check(actor.attack > 0. and actor.jumping, label + " interrupted attack")
	var start := actor.position.x
	actor.goal.x += 1.2
	actor._process(profile.duration * .25)
	check(actor.rig.position.y > 0. and actor.position.x > start, label + " blocked movement")
	actor.hide()
	actor._process(1. / 60.)
	check(not actor.jumping and actor.rig.position.y == 0., label + " hidden in flight")
	actor.show()
	check(actor.jump(profile, false), label + " could not jump after return")
	actor._process(profile.duration * .4)
	actor.down = true
	actor._process(1. / 60.)
	check(actor.rig.position.y > 0., label + " snapped down in flight")
	for frame in 90:
		actor._process(1. / 60.)
	check(not actor.jumping and actor.bones.fallen == 1., label + " stayed airborne after falling")
