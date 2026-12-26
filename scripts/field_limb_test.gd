extends SceneTree

const CAREERS := preload("field_career_data.gd")
## Verify the evaluated bones, including the actual ancestry scale. Rendering
## expressions are local. No server, player save or point awards are involved.
const ACTOR := preload("res://field_actor.gd")
var failures := 0
var largest_drift := 0.
var lowest := 1.
var highest := 0.


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, label: String) -> void:
	if not ok:
		push_error(label)
		failures += 1


func _point(actor: Node3D, bone: String, offset := Vector3.ZERO) -> Vector3:
	var bones: Skeleton3D = actor.bones
	var pose := bones.get_bone_global_pose(bones.find_bone(bone))
	return bones.to_global(pose * offset)


func _collect(actor: Node3D, label: String) -> void:
	actor.goal = Vector3.BACK * 1.2
	actor.collect({"kind": "gather", "x": 0., "z": 2.04})
	var job = actor.bones.job
	actor._process(1. / 60.)
	_check(is_zero_approx(job.weight), label + " started harvest before arrival")
	var open := false
	var closed := false
	var point := Vector3.ZERO
	for frame in 89:
		actor._process(1. / 60.)
		if job.pick > .965 and actor.bones._release > .72:
			open = true
			point = _point(actor, "WristL", Vector3(-.024, -.355, .132)) - actor.global_position
		if open and actor.bones._release < .2 and job.weight > .8:
			closed = true
	lowest = minf(lowest, point.y)
	highest = maxf(highest, point.y)
	_check(open and closed, label + " missed open/close gesture")
	_check(
		point.y > .045 and point.y < .26 and point.z > .46 and absf(point.x) < .24,
		label + " ground pickup missed " + str(point)
	)
	_check(job.weight == 0. and actor.attire.relics.hand.visible, label + " failed to restow tool")


func _gather_turn(actor: ACTOR, label: String, hz: int, side: float) -> void:
	var dt := 1. / hz
	var bones: Skeleton3D = actor.bones
	var job = bones.job
	for tick in 12:
		actor._process(dt)
	var direction := actor.basis.z.normalized().rotated(Vector3.UP, side * deg_to_rad(170.))
	var start := actor.position
	var site := {"kind": "gather", "work_spot": start + direction * .84}
	var planted := {}
	for leg in bones._legs:
		planted[leg.foot] = bones.to_global(bones.get_bone_global_pose(leg.foot).origin)
	var supports := 0
	var gap := 0.
	var peak := 0.
	var drift := 0.
	var lift := 0.
	var reached := false
	var closed := false
	actor.collect(site)
	for tick in 2 * hz:
		var yaw := actor.rotation.y
		actor._process(dt)
		var speed := absf(angle_difference(yaw, actor.rotation.y)) / dt
		peak = maxf(peak, speed)
		if bones._legs and (speed > .1 or bones._pivot_step < 1.):
			var support := INF
			for leg in bones._legs:
				var local := bones.get_bone_global_pose(leg.foot).origin
				lift = maxf(lift, local.y)
				support = minf(support, local.y)
				if leg.last_goal.y < .12:
					var ankle := bones.to_global(local)
					if planted.has(leg.foot):
						supports += 1
						drift = maxf(drift, ankle.distance_to(planted[leg.foot]))
					else:
						planted[leg.foot] = ankle
				else:
					planted.erase(leg.foot)
			gap = maxf(gap, support - .114)
		if job.pick > .965 and bones._release > .72:
			var hand := _point(actor, "WristL", Vector3(-.024, -.355, .132)) - actor.global_position
			reached = reached or (
				hand.y > .045 and hand.y < .26
				and hand.dot(direction) > .46 and absf(hand.cross(direction).y) < .24
			)
		if reached and bones._release < .2 and job.weight > .8:
			closed = true
	var case := "%s %d Hz %+.0f°" % [label, hz, side * 170.]
	print(case, " gather turn ", peak, " rad/s, support ", drift, " m, lift ", lift, " gap ", gap)
	_check(peak <= 10.01 and actor.basis.z.dot(direction) > .999, case + " snapped or missed harvest")
	_check(
		not bones._legs or (supports > 0 and gap < .006 and lift > .134 and drift < .006),
		case + " lost support during harvest turn"
	)
	_check(reached and closed, case + " missed harvest reach")
	_check(
		actor.position == start and bones._pivot_step == 1.
		and job.weight == 0. and actor.attire.relics.hand.visible,
		case + " did not settle after harvest"
	)
	for tick in roundi(.5 * hz):
		actor._process(dt)
	var rear := direction.rotated(Vector3.UP, -side * deg_to_rad(170.))
	actor.collect({"kind": "gather", "work_spot": start + rear * .84})
	for tick in roundi(.1 * hz):
		actor._process(dt)
	_check(actor.basis.z.dot(direction) < .98 and actor.basis.z.dot(rear) < .98, case + " missing interruptible turn")
	actor.goal = start + direction
	for tick in hz:
		actor._process(dt)
	_check(job._tail == 0. and job.weight == 0. and job._elapsed == 0., case + " interrupted harvest played")


func _gather_turns(roster: Array, classes: Dictionary) -> void:
	for hero in roster:
		var card: Dictionary = classes[hero.paths[0]].duplicate()
		card.hero_id = hero.id
		card.starter_armor = card.get("starter_armor", card.armor_type)
		for hz: int in [30, 60, 120]:
			for side in [-1., 1.]:
				var actor := ACTOR.new()
				root.add_child(actor)
				actor.spawn({"hero_id": hero.id, "id": "0", "x": 0., "z": 0.}, false)
				actor.set_process(false)
				actor.rotation.y = 0.
				actor.attire.refresh([], card.role, card.title, card)
				actor.bones._time = 0.
				_gather_turn(actor, hero.id, hz, side)
				actor.free()
	print("%d gathering turns and interruptions, %d failures" % [roster.size() * 6, failures])


func _swing(actor: Node3D, label: String) -> void:
	var bones: Skeleton3D = actor.bones
	var start := actor.global_position
	var hand := _point(actor, "WristR", Vector3(.024, -.323, .132))
	var reach := 0.
	var peak := 0.
	var held := 0
	var support := Vector3.ZERO
	var plant := Vector3.ZERO
	var samples := 0
	var weapon: MeshInstance3D = actor.attire.relics.hand
	var grip := weapon.get_parent().get_node_or_null("Grip") as Skeleton3D
	var deviation := 0.
	var rebound := false
	var windup := false
	actor.attack = 1.
	for frame in 52:
		actor._process(1. / 60.)
		if weapon.visible:
			var palm := grip.get_bone_pose_rotation(1) * Vector3.BACK if grip else Vector3.BACK
			deviation = maxf(deviation, palm.angle_to(weapon.basis.y))
		peak = maxf(peak, bones._plant)
		if bones.effort(actor.attack) > .998:
			held += 1
			_check(bones._plant > .98, label + " lifted front foot at peak")
		windup = windup or bones.flourish < -.35
		rebound = rebound or bones.flourish > .35
		reach = maxf(reach, hand.distance_to(_point(actor, "WristR", Vector3(.024, -.323, .132))))
		if bones._plant > .999 and bones._legs:
			var index := int(bones._step_side > 0.)
			var a := bones.get_bone_global_pose(bones._legs[index].foot).origin
			var b := bones.get_bone_global_pose(bones._legs[1 - index].foot).origin
			if samples:
				largest_drift = maxf(
					largest_drift, maxf(plant.distance_to(a), support.distance_to(b))
				)
			else:
				plant = a
				support = b
			samples += 1
	print(label, " maximum grip angle ", rad_to_deg(deviation))
	_check(deviation < deg_to_rad(12.), label + " weapon slips across the fingers")
	_check(held > 0, label + " missed held pose")
	_check(peak > .99 and windup and rebound, label + " lost follow-through")
	_check(reach > .14 and (not bones._legs or samples >= 5), label + " missing loaded pose")
	_check(actor.global_position == start and bones._plant == 0., label + " changed position")


# Turn toward the attacker, settle the weapon and release the guard.
func _guard_turn(actor: Node3D, label: String) -> void:
	actor.facing_target = true
	actor.aim = actor.position + Vector3.RIGHT * 4.
	var hand = actor.attire.relics.hand
	var pivot: Vector3 = hand.position
	var largest := 0.
	var fabric := 0.
	for tick in 93:
		actor._process(1. / 60.)
		var arc: Vector3 = actor.attire.relics._lag
		largest = maxf(largest, arc.length())
		fabric = maxf(fabric, absf(actor._drape._swing.x))
		_check(
			hand.position.is_equal_approx(pivot) and hand.transform.is_finite(),
			label + " lost grip during turn"
		)
	_check(actor.bones._guard > .99, label + " failed to raise guard")
	_check(largest > .037 and largest < .22, label + " unbounded wrist response " + str(largest))
	_check(fabric > .23 and fabric < 1.3, label + " failed to follow turn")
	_check(
		actor.attire.relics._lag.length() < .002 and absf(actor._drape._swing.x) < .002,
		label + " residual turn"
	)
	actor.facing_target = false
	for tick in 86:
		actor._process(1. / 60.)
	_check(actor.bones._guard < .01, label + " held guard after release")


# Stop after eleven different points in a run. Count only horizontal
# displacement while the boot remains within 15 mm of resting height.
func _braking() -> void:
	var worst := 0.
	for stop in range(60, 121, 6):
		var actor := ACTOR.new()
		root.add_child(actor)
		var sample := {"hero_id": "alden", "id": "0", "hp": 12, "status": "", "x": 0., "z": 0.}
		actor.spawn(sample, false)
		actor.set_process(false)
		actor.rotation.y = 0.
		var bones: Skeleton3D = actor.bones
		var points := {}
		var distance := 0.
		for frame in stop + 48:
			if frame % 6 == 0:
				if frame < stop:
					sample.z += .46
				actor.update(sample, true, 0., null)
			actor._process(1. / 60.)
			for leg in bones._legs:
				var p := bones.get_bone_global_pose(leg.foot).origin
				if frame >= stop and p.y < .129 and points[leg.foot].y < .129:
					var last: Vector3 = points[leg.foot]
					distance += Vector2(p.x, p.z).distance_to(Vector2(last.x, last.z))
				points[leg.foot] = p
		worst = maxf(worst, distance)
		actor.free()
	print("Maximum grounded travel on arrival %.3f m" % worst)
	_check(worst < .025, "boots slid to a stop")


func _staff_clearance(actor: Node3D, label: String) -> void:
	var relics = actor.attire.relics
	if relics._prop != "Linden":
		return
	var base: float = relics.hand.mesh.get_aabb().position.y
	var closest := INF
	var crown := INF
	actor.rotation.y = 0.
	for pace in [0., 2., 4.6, -2.]:
		for tick in 108:
			if tick % 6 == 0:
				actor._stride.sample()
				actor.goal.z += pace * .1
			actor._process(1. / 60.)
			var grip: Transform3D = actor.bones.get_bone_global_pose(actor.bones._ids.WristR) * relics.hand.transform
			var coat: Transform3D = actor.bones.get_bone_global_pose(actor.bones._ids.Traveler) * actor.attire._costume.pieces.Coat.transform
			var shaft := coat.affine_inverse() * grip
			for i in 11:
				var end := shaft * (Vector3.UP * base * float(i) / 10.)
				closest = minf(closest, Vector2(end.x, end.z).length())
				var top := shaft * (Vector3.UP * float(i) / 10.)
				if top.y <= 1.89:
					crown = minf(crown, Vector2(top.x, top.z).length())
	print(label, " lower shaft radius ", closest, " upper shaft radius ", crown)
	_check(closest >= .32 and crown >= .24, label + " staff crossed the body")


func _spell_turn(actor: ACTOR, label: String) -> void:
	var target := Node3D.new()
	root.add_child(target)
	var releases: Array[Vector3] = []
	var record := func(origin: Vector3, _tone: Color):
		_check(origin.is_finite(), label + " cancelled cast")
		releases.append(actor.global_basis.z.normalized())
	actor.spell_release.connect(record)
	actor.facing_target = true
	var bones: Skeleton3D = actor.bones
	for hz: int in [24, 30, 60, 120]:
		var dt := 1. / hz
		for angle: float in [-3.05, 3.05, 0.]:
			actor.aim = actor.position + actor.basis.z * 5.
			for tick in hz:
				actor._process(dt)
			var forward := actor.basis.z.normalized().rotated(Vector3.UP, angle)
			target.position = actor.position + forward * 5.
			actor.aim = target.position
			var feet: Array[Vector3] = []
			for leg in bones._legs:
				feet.append(bones.to_global(bones.get_bone_global_pose(leg.foot).origin))
			var drift := 0.
			var peak := 0.
			var release := 0.
			releases.clear()
			actor.gesture("attack", "leaf")
			actor.spell_recipient = target
			for tick in hz:
				actor._process(dt)
				if release > 0.:
					continue
				var support := INF
				for i in feet.size():
					var ankle := bones.to_global(bones.get_bone_global_pose(bones._legs[i].foot).origin)
					var travel := feet[i].distance_to(ankle)
					support = minf(support, travel)
					peak = maxf(peak, travel / dt)
					feet[i] = ankle
				drift = maxf(drift, support)
				if releases:
					release = (tick + 1) * dt
			var case := "%s %d Hz %+.2f" % [label, hz, angle]
			print(case, " spell support ", drift, " m, speed ", peak, " m/s, release ", release)
			_check(drift < .026 and peak < 7., case + " lost support during cast")
			_check(releases.size() == 1 and releases[0].dot(forward) > .999, case + " missed spell release")
			if angle == 0.:
				var expected: float = bones.release_phase() / (2.38 * bones.tempo())
				_check(absf(release - expected) <= dt, case + " delayed forward cast")
	releases.clear()
	var start := actor.position
	var run := actor.basis.z.normalized()
	for tick in 60:
		if tick % 6 == 0:
			actor._stride.sample()
			actor.goal += run * .3
		if tick == 24:
			target.position = start - run * 5.
			actor.aim = target.position
			actor.gesture("attack", "leaf")
			actor.spell_recipient = target
		actor._process(1. / 60.)
		_check(bones.strike_turn == 0., label + " planted a stationary turn while running")
	_check(actor.position.distance_to(start) > 2.5, label + " stopped during running cast")
	_check(releases.size() == 1 and releases[0].dot(-run) > .999, label + " missed running cast")
	actor.spell_release.disconnect(record)
	actor.facing_target = false
	target.free()


func _rear_strike(actor: ACTOR, label: String, angle: float, sidestep := false) -> void:
	if not actor.bones.has_melee_pose():
		return
	var target := Node3D.new()
	root.add_child(target)
	var contacts: Array[Vector3] = []
	var hand: MeshInstance3D = actor.attire.relics.hand
	var edge: Vector3 = actor.attire.relics.striking_edge()
	var gap := INF
	for vertex in hand.mesh.get_faces():
		gap = minf(gap, edge.distance_to(vertex))
	_check(gap < .001, label + " impact is off the weapon by " + str(gap))
	_check(absf(edge.y - hand.get_aabb().end.y) < .001, label + " impact is below the tip")
	var record := func(point: Vector3):
		contacts.append(actor.global_basis.z)
		var expected := _point(actor, "WristR", hand.transform * edge)
		_check(point.distance_to(expected) < .001, label + " impact missed the moving weapon")
	actor.melee_contact.connect(record)
	var worst := 0.
	var slide := 0.
	var slowest := 0.
	var first_step := 0.
	var support_drift := 0.
	var peak_speed := 0.
	for hz in [24, 30, 60, 120]:
		contacts.clear()
		actor.facing_target = false
		var dt := 1. / float(hz)
		for tick in 12:
			actor._process(dt)
		var forward := actor.global_basis.z.normalized().rotated(Vector3.UP, angle) if angle != PI else -actor.global_basis.z.normalized()
		target.global_position = actor.global_position + forward * 1.6
		actor.facing_target = true
		actor.aim = target.global_position
		actor.gesture("attack")
		actor.melee_recipient = target
		var bones = actor.bones
		var tip := _point(actor, "WristR", hand.transform * edge)
		var initial := forward
		var plant := Vector3.INF
		var previous_feet: Array[Vector3] = []
		for leg in bones._legs:
			previous_feet.append(bones.to_global(bones.get_bone_global_pose(leg.foot).origin))
		for tick in hz:
			if sidestep:
				forward = initial.rotated(Vector3.UP, .32 * smoothstep(.06, .23, tick * dt))
				target.global_position = actor.global_position + forward * 1.6
				actor.aim = target.global_position
			var yaw := actor.rotation.y
			actor._process(dt)
			var turn := absf(angle_difference(yaw, actor.rotation.y))
			worst = maxf(worst, turn / dt)
			if tick == 0:
				first_step = maxf(first_step, tip.distance_to(_point(actor, "WristR", hand.transform * edge)))
			if previous_feet and (contacts.is_empty() or tick * dt <= slowest + dt):
				var support := INF
				for i in previous_feet.size():
					var ankle: Vector3 = bones.to_global(bones.get_bone_global_pose(bones._legs[i].foot).origin)
					var travel := ankle.distance_to(previous_feet[i])
					support = minf(support, travel)
					peak_speed = maxf(peak_speed, travel / dt)
					previous_feet[i] = ankle
				support_drift = maxf(support_drift, support)
			if bones._plant > .999 and bones._legs:
				var leg = bones._legs[int(bones._step_side > 0.)]
				var foot: Vector3 = bones.to_global(bones.get_bone_global_pose(leg.foot).origin)
				if plant.is_finite():
					slide = maxf(slide, foot.distance_to(plant))
				else:
					plant = foot
			if contacts.is_empty():
				slowest = maxf(slowest, (tick + 1) * dt)
		_check(contacts.size() == 1 and contacts[0].normalized().dot(forward) > .999, label + " missed rear contact at %d Hz" % hz)
	print(label, " support ", support_drift, " m, peak ankle speed ", peak_speed)
	_check(support_drift < .026 and peak_speed < 7., label + " lost support during windup")
	print(label, " rear yaw ", worst, " rad/s, tip ", first_step, " m, plant ", slide, " m, windup ", slowest)
	_check(worst <= 12.01 and first_step < .6 and slide < .026 and slowest < .36, label + " abrupt turn, foot slide or stalled contact")
	actor.melee_contact.disconnect(record)
	var impacts: Array[Vector3] = []
	target.global_position = actor.global_position - actor.global_basis.z.normalized() * 1.6
	actor.gesture("attack")
	actor.melee_recipient = target
	actor.melee_contact.connect(func(point: Vector3): impacts.append(point), CONNECT_ONE_SHOT)
	actor.gesture("attack")
	_check(impacts.is_empty() and actor.melee_recipient == target, label + " lost primary of group attack")
	actor._process(1. / 60.)
	actor.gesture("attack")
	_check(impacts == [Vector3.INF], label + " carried an interrupted contact into next swing")
	target.global_position = actor.global_position + actor.global_basis.z.normalized() * 1.6
	actor.aim = target.global_position
	actor.melee_recipient = target
	actor.melee_contact.connect(func(point: Vector3): impacts.append(point), CONNECT_ONE_SHOT)
	var expected: float = actor.bones.release_phase() / (2.38 * actor.bones.tempo())
	for tick in 60:
		actor._process(1. / 60.)
		if impacts.size() == 2:
			_check(absf((tick + 1) / 60. - expected) <= 1. / 60., label + " delayed forward strike")
			break
	_check(impacts.size() == 2 and impacts[1].is_finite(), label + " missed replacement swing")
	actor.facing_target = false
	target.free()


func _recover_turn(actor: ACTOR, label: String) -> void:
	var target := Node3D.new()
	root.add_child(target)
	var peak := 0.
	var slide := 0.
	var impacts: Array[Vector3] = []
	var record := func(_tip: Vector3): impacts.append(actor.basis.z)
	actor.melee_contact.connect(record)
	actor.facing_target = true
	for hz: int in [30, 60, 120]:
		var dt := 1. / hz
		for after_contact in [false, true]:
			var front := actor.basis.z.normalized()
			var rear := front.rotated(Vector3.UP, 3.05 if after_contact else -3.05)
			target.position = actor.position + front * 1.6
			actor.aim = target.position
			for tick in hz:
				actor._process(dt)
			impacts.clear()
			actor.gesture("attack")
			actor.melee_recipient = target
			var planted := Vector3.INF
			var changed := false
			for tick in hz:
				if not changed and (not impacts.is_empty() if after_contact else tick == 1):
					actor.aim = actor.position + rear * 1.6
					changed = true
				var yaw := actor.rotation.y
				actor._process(dt)
				peak = maxf(peak, absf(angle_difference(yaw, actor.rotation.y)) / dt)
				if actor.bones._plant > .999 and actor.bones._legs:
					var leg = actor.bones._legs[int(actor.bones._step_side > 0.)]
					var ankle: Vector3 = actor.bones.to_global(actor.bones.get_bone_global_pose(leg.foot).origin)
					if planted.is_finite():
						slide = maxf(slide, ankle.distance_to(planted))
					else:
						planted = ankle
			var case := "%s %d Hz after contact %s" % [label, hz, after_contact]
			_check(impacts.size() == 1 and impacts[0].dot(front) > .999, case + " redirected strike")
			_check(actor.basis.z.dot(rear) > .999, case + " lost next target")
	print(label, " recovery yaw ", peak, " rad/s, plant ", slide, " m")
	_check(peak <= ACTOR.STRIKE_TURN_RATE + .01 and slide < .026, label + " snapped during recovery")
	actor.melee_contact.disconnect(record)
	actor.facing_target = false
	target.free()


class StrikeTarget extends Node3D:
	var anchor_height := 0.


func _crossing_strike(actor: ACTOR, label: String) -> void:
	var target := StrikeTarget.new()
	root.add_child(target)
	target.anchor_height = 1.8
	actor.facing_target = true
	var hand: MeshInstance3D = actor.attire.relics.hand
	var vertices := hand.mesh.get_faces()
	var worst := 0.
	var flash := 0.
	for hz in [24, 60, 120]:
		for side in [-1., 1.]:
			var dt := 1. / float(hz)
			var forward := actor.basis.z.normalized()
			var across: Vector3 = actor.basis.x.normalized() * side
			target.position = actor.position + forward * 1.6
			actor.aim = target.position
			for tick in int(hz * .5):
				actor._process(dt)
			actor.gesture("attack")
			actor.melee_recipient = target
			var contacts: Array[Vector3] = []
			actor.melee_contact.connect(func(p: Vector3): contacts.append(p), CONNECT_ONE_SHOT)
			var measured := false
			for tick in hz:
				target.position += across * dt * 3.
				actor.aim = target.position
				actor._process(dt)
				if contacts.size() != 1 or measured:
					continue
				measured = true
				var center := target.position + Vector3.UP * target.anchor_height * .57
				var model: Transform3D = actor.bones.global_transform * actor.bones.get_bone_global_pose(actor.bones._ids.WristR) * hand.transform
				var gap := INF
				var surface := INF
				var point: Vector3 = actor.attire.relics.contact_point(model, center)
				var geometry: PackedVector3Array = model * vertices
				for i in geometry.size():
					var a := geometry[i]
					var b := geometry[i - 2 if i % 3 == 2 else i + 1]
					gap = minf(gap, center.distance_to(Geometry3D.get_closest_point_to_segment(center, a, b)))
					surface = minf(surface, point.distance_to(Geometry3D.get_closest_point_to_segment(point, a, b)))
				_check(surface < .001, label + " impact detached from weapon")
				worst = maxf(worst, gap)
				flash = maxf(flash, center.distance_to(point))
				_check(point.distance_to(center) <= contacts[0].distance_to(center) + .001, label + " distant impact")
			_check(measured, label + " missed moving contact")
	_check(flash < .2, label + " impact outside contact range")
	print("Crossing ", label, " mesh ", worst, " flash ", flash)
	actor.facing_target = false
	target.free()


func _strike_height(actor: ACTOR, label: String) -> void:
	if not actor.bones.has_melee_pose():
		return
	var target := StrikeTarget.new()
	root.add_child(target)
	target.global_position = actor.global_position + actor.global_basis.z.normalized() * 1.6
	actor.facing_target = true
	actor.aim = target.global_position
	var worst := 0.
	for hz in [24, 60, 120]:
		var dt := 1. / float(hz)
		for enemy in ["slime", "archivist"]:
			target.anchor_height = ACTOR.HEIGHTS[enemy]
			for tick in hz:
				actor._process(dt)
			actor.gesture("attack")
			actor.melee_recipient = target
			var contacts: Array[Vector3] = []
			actor.melee_contact.connect(func(point: Vector3): contacts.append(point), CONNECT_ONE_SHOT)
			for tick in hz:
				actor._process(dt)
			var expected := target.global_position.y + .57 * target.anchor_height
			var error := absf(contacts[0].y - expected) if contacts.size() == 1 else INF
			worst = maxf(worst, error)
			_check(error < .2, label + " missed %s by %.3f m vertically at %d Hz" % [enemy, error, hz])
	print(label, " maximum vertical strike error ", worst)
	actor.facing_target = false
	target.free()


func _grip_views(roster: Array, classes: Dictionary, out: String) -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(480, 360)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.size = .34
	if out:
		DirAccess.make_dir_recursive_absolute(out)
		preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("283647"))
	for hero in roster:
		for path in hero.paths:
			var card: Dictionary = classes[path].duplicate()
			card.starter_armor = card.get("starter_armor", card.armor_type)
			var actor := ACTOR.new()
			stage.add_child(actor)
			actor.spawn({"hero_id": hero.id, "id": "0", "x": 0., "z": 0.}, false)
			actor.set_process(false)
			var weapon: MeshInstance3D = actor.attire.relics.hand
			var wrist := weapon.get_parent() as MeshInstance3D
			var grip := wrist.get_node("Grip") as Skeleton3D
			var label: String = "%s-%s" % [hero.id, path]
			var sample := label in [
				"alden-chain", "mira-spring", "fenn-barrier", "rook-flame", "oren-bloom", "brin-song",
				"alden-cleave", "brin-ward", "fenn-frost", "kest-frost", "vara-frost",
			]
			for kit: Array in [[], CAREERS.fitted(card)]:
				actor.attire.refresh(kit, card.role, card.title, card)
				var outfit := "starter" if kit.is_empty() else "equipped"
				for hz: int in [60, 30, 120]:
					var worst := 0.
					var rate := 0.
					var previous := Quaternion.IDENTITY
					var pivot := weapon.position
					for frame in 2 * hz:
						if frame == roundi(hz * 16. / 60.):
							actor.attack = 1.
						if frame >= 1.3 * hz and frame % roundi(hz * .1) == 0:
							actor._stride.sample()
							actor.goal.z += .46
						actor._process(1. / hz)
						var hand := grip.get_bone_pose_rotation(1)
						worst = maxf(worst, rad_to_deg((hand * Vector3.BACK).angle_to(weapon.basis.y)))
						if frame > 0:
							rate = maxf(rate, previous.angle_to(hand) * hz)
						previous = hand
						if out and sample and kit.is_empty() and hz == 60 and frame in [14, 21, 28, 34, 41, 48]:
							await process_frame
							var at := weapon.global_position
							camera.global_position = at + wrist.global_basis * Vector3(.8, -1., .52)
							camera.look_at(at, wrist.global_basis.z)
							await process_frame
							await RenderingServer.frame_post_draw
							var file := out.path_join("%s-%02d.png" % [label, frame])
							_check(stage.get_texture().get_image().save_png(file) == OK, file)
					var result := "%s %s %d Hz slip %.2f° rate %.2f rad/s" % [label, outfit, hz, worst, rate]
					print(result)
					_check(weapon.visible and weapon.position.is_equal_approx(pivot), result + " lost grip")
					_check(worst < .1 and rate < 38., result + " slipped or snapped")
			actor.free()
	stage.free()


func _run() -> void:
	var roster := CAREERS.roster()
	var classes := CAREERS.classes(roster)
	if "--grips" in OS.get_cmdline_user_args():
		await _grip_views(roster, classes, OS.get_environment("STUDIO_OUT"))
		quit(int(failures > 0))
		return
	var spells_only := "--spell-turn" in OS.get_cmdline_user_args()
	var spells := 0
	var crossing := "--crossing" in OS.get_cmdline_user_args()
	var recovery_only := crossing or "--recover-turn" in OS.get_cmdline_user_args()
	if not recovery_only and not spells_only:
		_gather_turns(roster, classes)
		if "--gather-turn" in OS.get_cmdline_user_args():
			quit(int(failures > 0))
			return
		_braking()
	var count := 0
	var recovered := 0
	for hero in roster:
		for path in hero.paths:
			var actor := ACTOR.new()
			root.add_child(actor)
			actor.spawn({"hero_id": hero.id, "id": "0", "x": 0., "z": 0.}, false)
			actor.set_process(false)
			actor.rotation.y = 0.
			var card: Dictionary = classes[path].duplicate()
			card.hero_id = hero.id
			card.starter_armor = card.get("starter_armor", card.armor_type)
			actor.attire.refresh([], card.role, card.title, card)
			var label: String = hero.id + " " + card.title
			actor._process(1. / 60.)
			var caster: bool = actor.bones._legs.size() > 0 and actor.casts("attack", "leaf") and not actor.bones.volley.active
			if spells_only:
				if caster:
					_spell_turn(actor, label)
					spells += 1
				actor.free()
				continue
			if actor.bones.has_melee_pose():
				if crossing or not recovery_only:
					_crossing_strike(actor, label)
				if not crossing:
					_recover_turn(actor, label)
				recovered += 1
			if recovery_only:
				actor.free()
				continue
			_collect(actor, label)
			_swing(actor, label)
			_guard_turn(actor, label)
			_staff_clearance(actor, label)
			_strike_height(actor, label)
			for angle in [PI, -2.82, 2.82]:
				_rear_strike(actor, label + " " + str(angle), angle)
			_rear_strike(actor, label + " sidestep", -3.12, true)
			if caster:
				_spell_turn(actor, label)
				spells += 1
			actor.free()
			count += 1
	if not recovery_only:
		_check(spells > 0, "missing spell turns")
	if spells_only:
		print("%d caster builds, %d failures" % [spells, failures])
		quit(int(failures > 0))
		return
	_check(recovered > 0, "missing melee recovery cases")
	if recovery_only:
		print("%d melee cases, %d failures" % [recovered * 6, failures])
		quit(int(failures > 0))
		return
	_check(largest_drift < .006, "swing drift exceeds 6 mm")
	print(
		(
			"%d classes, hand %.3f–%.3f m above soil, attack drift %.5f m, %d failures"
			% [count, lowest, highest, largest_drift, failures]
		)
	)
	quit(1 if failures else 0)
