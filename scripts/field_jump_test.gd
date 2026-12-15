extends SceneTree

const ACTOR := preload("res://field_actor.gd")
const CAREERS := preload("field_career_data.gd")
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, issue: String) -> void:
	if not ok:
		failed = true
		push_error(issue)


func _run() -> void:
	var folder := ProjectSettings.globalize_path(CAREERS.SHARED)
	var data = JSON.parse_string(FileAccess.get_file_as_string(folder.path_join("field_origins.json")))
	if not data is Dictionary or not data.get("stories"):
		push_error("Missing field origins")
		quit(1)
		return
	var economy = JSON.parse_string(FileAccess.get_file_as_string(folder.path_join("field_economy.json")))
	var profiles := {}
	for story in data.stories:
		profiles[story.id] = story.get("jump", {})
	var roster := CAREERS.roster()
	check(not roster.is_empty() and profiles.size() == roster.size(), "Inconsistent origin roster")
	for card in roster:
		var profile: Dictionary = profiles.get(card.id, {})
		if profile.get("style") != card.id or profile.get("height", 0.) <= 0. or profile.get("duration", 0.) <= 0.:
			check(false, card.id + " missing jump profile")
			continue
		var actor := ACTOR.new()
		root.add_child(actor)
		actor.set_process(false)
		actor.spawn({"id": "0", "hero_id": card.id, "x": 0., "z": 0.}, false)
		card.starter_armor = card.get("starter_armor", card.armor_type)
		actor.attire.refresh([], card.role, card.title, card)
		for tick in 15:
			actor._process(1. / 60.)
		var normal := _arc(actor, profile, false)
		var reduced := _arc(actor, profile, true)
		check(absf(normal - profile.height) < .002, card.id + " missed configured height")
		check(reduced > 0. and reduced < normal, card.id + " ignored reduced motion")
		if economy.mounts.has(card.id):
			_ride(actor, profile, economy.mounts[card.id].model)
		_interruptions(actor, profile)
		actor.free()
		print("%s jump %.3f m, reduced %.3f m" % [card.id, normal, reduced])
	quit(1 if failed else 0)


func _ride(actor: ACTOR, profile: Dictionary, model: String) -> void:
	var rest := actor.rig.transform
	actor.set_mount(model)
	if not actor.mount:
		check(false, model + " missing")
		return
	var saddle = actor.mount
	actor.set_mount(model)
	check(actor.mount == saddle and not actor.shadow.visible, model + " unstable mount")
	actor._process(.016)
	var seated: Transform3D = saddle.seat.affine_inverse() * actor.rig.transform
	var seated_height := actor.rig.position.y
	for reduced in [false, true]:
		check(actor.jump(profile, reduced), model + " blocked jump")
		var peak := 0.
		var arc = actor.bones.leap
		var events := []
		arc.contact.connect(func(landed: bool): events.append(landed))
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
			if arc.flight >= .75 and arc.flight <= .82:
				earlier = arc.fore.z > .32 and arc.fore.y < arc.hind.y
			if arc.flight > 1. and arc.flight < 1.10:
				staggered = arc.fore.y < .001 and arc.hind.y > .001
			if arc.flight > 1.:
				lowest = minf(lowest, arc.lift)
			peak = maxf(peak, actor.rig.position.y - seated_height)
			var pose: Transform3D = saddle.seat.affine_inverse() * actor.rig.transform
			check(pose.is_equal_approx(seated), model + " rider left saddle")
		check(earlier and staggered, model + " missed front leg extension or landing order")
		check(events == [false, true] and lowest < -.045, model + " missing impact absorption")
		check(absf(gravity - 9.81 * (.44 if reduced else 1.)) < .01, model + " incorrect acceleration")
		var expected: float = profile.height * (.44 if reduced else 1.)
		check(absf(peak - expected) < .02, model + " wrong clearance")
		check(not actor.jumping and absf(actor.rig.position.y - seated_height) < .02, model + " bad landing")
	for rate in [30, 60, 120]:
		_canter(actor, profile, model, rate)
	actor.set_mount("")
	actor._process(.016)
	check(actor.shadow.visible and not actor.bones.riding, model + " failed dismount")
	check(actor.rig.transform.is_equal_approx(rest), model + " dismount shifted pose")


func _canter(actor: ACTOR, profile: Dictionary, model: String, rate: int) -> void:
	var dt := 1. / rate
	var saddle = actor.mount
	var arc := preload("res://field_jump.gd").new(profile, false)
	arc.saddle()
	var front := 0.
	var rear := 0.
	var speed := 0.
	var last: float = saddle.seat.origin.y
	while arc.advance(dt):
		saddle.advance(dt, Vector3.FORWARD * 6.67 * dt, arc)
		speed = maxf(speed, absf(saddle.seat.origin.y - last) / dt)
		last = saddle.seat.origin.y
		for leg in saddle._legs:
			check(leg.contact.y > -.001, model + " underground hoof")
			if arc.flight > .89 and leg.contact.y < .002:
				if leg.fore and front == 0.:
					front = arc._elapsed
				elif not leg.fore and rear == 0.:
					rear = arc._elapsed
	check(front > 0. and rear - front > .055 and rear - front < .22, model + " landing order")
	check(speed < 4.9, model + " saddle speed spike")
	print("%s %d Hz: %.3f s between contacts, peak seat speed %.2f m/s" % [model, rate, rear - front, speed])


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
	check(not actor.jumping, label + " stayed airborne after falling")
