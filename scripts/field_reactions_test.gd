# Check live mesh contacts through two attacks, a hit and an interrupted recovery.
extends SceneTree

const KIT := preload("res://field_actor.gd")
const STEP := 1. / 60.
var failures := 0


class Saddle:
	var center := Vector2(-200., 0.)

	func parameters() -> Vector4:
		return Vector4(.12, -.09, -.12 * center.x + .09 * center.y, 1.)

	func height(at: Vector2) -> float:
		var p := at - center
		return .12 * p.x - .09 * p.y + .065 * (p.x * p.x - p.y * p.y)


func _initialize() -> void:
	call_deferred("_run")


func _run() -> void:
	for dt in [1. / 30., 1. / 60., .007, 1. / 240.]:
		_lockjaw_turn(dt)
	for hz in [30, 60, 120]:
		for direction in [-1., 0., 1.]:
			_lockjaw_braking(hz, direction)
	if "--braking" in OS.get_cmdline_user_args():
		quit(1 if failures else 0)
		return
	for kind in ["lockjaw", "tollkeeper"]:
		var actor := KIT.new()
		root.add_child(actor)
		actor.spawn({"kind": kind, "id": "study", "x": 0., "z": 0.}, true)
		actor.rotation = Vector3.ZERO
		actor.set_process(false)
		var parts := {}
		var eyes := 0
		var lantern := false
		for part: MeshInstance3D in actor.rig.find_children("*", "MeshInstance3D", true, false):
			if part.is_visible_in_tree() and part.mesh:
				var vertices := PackedVector3Array()
				var face := part.name == &"Snout" if kind == "lockjaw" else part.name in [&"EyeL", &"EyeR"]
				if face:
					eyes += 1
				for surface in part.mesh.get_surface_count():
					var source := part.mesh.surface_get_material(surface) as StandardMaterial3D
					if source and source.resource_name == "Polished horn" and not part.get_active_material(surface) is ShaderMaterial:
						_fail("Unpainted horn or iris on " + kind + " " + part.name)
					if source and source.emission_enabled:
						if face:
							_fail("Iris uses a light source on " + kind)
						if part.name == &"Escrow":
							lantern = true
					vertices.append_array(part.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX])
				parts[part] = vertices
		if eyes != (1 if kind == "lockjaw" else 2) or (kind == "tollkeeper" and not lantern):
			_fail("Missing guardian face or lantern on " + kind)
		for slope in [Vector2.ZERO, Vector2(.17, -.13), Vector2(-.16, .19)]:
			_sequence(actor, parts, slope)
		if kind == "tollkeeper":
			_curved_strike()
			for rate in [12, 30, 60, 120]:
				for sign_x in [-1., 1.]:
					_turning_strike(rate, sign_x)
				for side in [-1., 0., 1.]:
					_pincer_contact(rate, side)
		else:
			for rate in [12, 30, 60, 120]:
				for side in [-1., 0., 1.]:
					_bite(rate, side)
					_bite_aim(rate, side)
		_stride(actor)
		for hz in [30, 60, 120]:
			for direction in [-1., 1.]:
				_pivot(actor, hz, direction)
		_retarget(actor, parts)
		actor.free()
	print("Guardians attacking, recoiling and landing on 3 grades: ", failures, " failures")
	quit(1 if failures else 0)


func _pincer_contact(hz: int, side: float) -> void:
	var actor := KIT.new()
	root.add_child(actor)
	actor.spawn({"kind": "relay_keeper", "model": "tollkeeper", "id": "relay_keeper", "x": 0., "z": 0.}, true)
	actor.set_process(false)
	actor.facing_target = true
	actor.phase = .7
	var victim := Node3D.new()
	root.add_child(victim)
	var misses: Array[float] = []
	var hands := []
	actor.melee_contact.connect(func(_edge):
		var driver = actor._creature._guardian
		var hand := "L" if driver._lead < 0. else "R"
		hands.append(hand)
		var gap := INF
		var claw: MeshInstance3D = driver._joints["Claw" + hand]
		for vertex in claw.mesh.get_faces():
			var delta := claw.to_global(vertex) - victim.global_position
			delta.y -= clampf(delta.y, .55, 1.35)
			gap = minf(gap, delta.length())
		misses.append(gap)
	)
	for distance in [1.55, 1.3, 1.3, 1.55, 1.4, 1.4]:
		victim.position = Vector3.BACK.rotated(Vector3.UP, side * 2.8) * distance
		actor._battle_stage = 3 if distance == 1.4 else 1
		actor.rotation = Vector3.ZERO
		actor.aim = victim.position
		actor.gesture("hit")
		actor.strike_at(victim.position, victim)
		for tick in hz:
			if distance == 1.4:
				victim.position = victim.position.rotated(Vector3.UP, .7 / hz)
			actor._process(1. / hz)
	print("Pincer ", hz, " Hz direction ", side, " maximum torso distance ", misses.max())
	if hands != ["L", "R", "L", "R", "L", "R"] or misses.max() > .18:
		_fail("Toll Collector missed the intended target at melee contact")
	victim.free()
	actor.free()


func _bite_gap(jaw: Node3D) -> float:
	var upper := Vector3(.304 - 8. * .0123, .491 - .046 * sin(8. * .38), 1.428)
	var lower := upper + Vector3(-.029, -.104, .033)
	var tip := lower + Vector3.UP * .074 - Vector3(0., .413, .657)
	return upper.y - .515 - .068 - (jaw.transform * tip).y


func _lockjaw_turn(dt: float) -> void:
	var actor := KIT.new()
	root.add_child(actor)
	actor.spawn({"kind": "lockjaw", "id": "visitor", "x": 0., "z": 0.}, true)
	actor.set_process(false)
	actor.rotation.y = -.67
	actor.phase = 0.
	actor._process(STEP)
	actor.facing_target = true
	actor.aim = actor.position + actor.basis * Vector3(2., 0., -.7)
	var gait = actor._creature._guardian
	var recovered := 0.
	var begun := INF
	var residual := 0.
	for tick in ceili(.95 / dt):
		var before := actor.rotation.y
		actor._process(dt)
		if tick * dt > .4 and gait._stopped > 0.:
			begun = minf(begun, tick * dt)
			recovered = maxf(recovered, gait._lift.length())
			residual += absf(angle_difference(before, actor.rotation.y))
	print("Lockjaw soft stop dt ", dt, " began ", begun, " lift ", recovered, " residual yaw ", residual)
	if begun > .53 or recovered < .045 or residual <= 0. or residual > .1 or gait._weight.length() > .001:
		_fail("Lockjaw dragged through the end of the patrol turn")
	for rate in [-.35, .12]:
		var peak := 0.
		for tick in ceili(3. / dt):
			actor.rotate_y(rate * dt)
			actor._creature.advance(actor, Vector3.ZERO, dt, 0., 0., false, rate * dt)
			var leg: Node3D = gait._joints.ForeR
			var toe := leg.to_global(Vector3(.323, -.414, .094))
			peak = maxf(peak, toe.y)
			if tick * dt > .3 and gait._stopped > 0.:
				_fail("Steady slow pivot stopped")
				break
		print("Lockjaw steady pivot ", rate, " peak toe ", peak)
		if peak < .055:
			_fail("Lockjaw turned with a planted foot")
	actor.free()


func _lockjaw_braking(hz: int, direction: float) -> void:
	var actor := KIT.new()
	root.add_child(actor)
	actor.spawn({"kind": "sun_lockjaw", "model": "lockjaw", "id": "sun_lockjaw", "x": 0., "z": 0.}, true)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	var gait = actor._creature._guardian
	var dt := 1. / hz
	var turn := direction * 1.05 * dt
	var travel := Vector3.BACK * (.588 / .57) * dt if direction == 0. else Vector3.ZERO
	var worst := 0.
	var support := 4
	var lowest_peak := INF
	for phase in [.02, .17, .31, .48, .55, .78]:
		gait.reset()
		gait._time = phase
		actor.motion = 1. if direction == 0. else 0.
		for tick in hz:
			actor.phase += dt
			actor.rotate_y(turn)
			actor._creature.advance(actor, travel, dt, 0., 0., false, turn)
		var previous := {}
		var drift := {}
		var peaks := {}
		for tick in range(hz + 1):
			if tick:
				actor.phase += dt
				actor.motion = exp(-11. * dt * tick) if direction == 0. else 0.
				actor._creature.advance(actor, Vector3.ZERO, dt, 0., 0.)
			var grounded := 0
			for key in ["ForeL", "ForeR", "HindL", "HindR"]:
				var leg: Node3D = gait._joints[key]
				var side := -1. if key.ends_with("L") else 1.
				var z := .094 if key.begins_with("Fore") else -.094
				var heel := leg.to_global(Vector3(.323 * side, -.35, z))
				var depth: float = gait._depth(Vector3(.401 * side, -.415, z), leg.global_basis.orthonormalized().inverse() * Vector3.DOWN)
				var gap := leg.global_position.y - leg.global_basis.x.length() * depth
				peaks[key] = maxf(peaks.get(key, 0.), gap)
				if gap <= .009:
					grounded += 1
					var at := Vector2(heel.x, heel.z)
					if previous.has(key):
						drift[key] = drift.get(key, 0.) + at.distance_to(previous[key])
						worst = maxf(worst, drift[key])
					previous[key] = at
				else:
					previous.erase(key)
			support = mini(support, grounded)
		lowest_peak = minf(lowest_peak, peaks.values().min())
	print("Lockjaw braking ", hz, " Hz turn ", direction, " heel drift ", worst, " minimum step ", lowest_peak, " support ", support)
	if worst > .05 or lowest_peak < .04 or support < 2:
		_fail("Lockjaw dragged its heels or lost its support pair")
	actor.free()


func _bite_aim(hz: int, side: float) -> void:
	var actor := KIT.new()
	var hero := KIT.new()
	root.add_child(actor)
	root.add_child(hero)
	actor.spawn({"kind": "sun_lockjaw", "model": "lockjaw", "id": "sun_lockjaw", "x": 0., "z": 0.}, true)
	hero.spawn({"hero_id": "alden", "id": "0", "x": 0., "z": 1.85}, false)
	actor.set_process(false)
	hero.set_process(false)
	var jaw: Node3D = actor._creature._guardian._joints.Jaw
	var misses: Array[float] = []
	var extension := 0.
	var recovery := 0.
	actor.melee_contact.connect(func(_edge):
		var start := jaw.to_global(Vector3(0., .048, .236))
		var end := jaw.to_global(Vector3(0., .048, .804))
		var center := Vector2(hero.global_position.x, hero.global_position.z)
		var contact := Geometry2D.get_closest_point_to_segment(center, Vector2(start.x, start.z), Vector2(end.x, end.z))
		misses.append(center.distance_to(contact))
	)
	for speed in [-4.6, 0., 4.6]:
		for phase in [.0, 1., 3.]:
			actor.phase = phase
			actor.rotation.y = side * 3.1
			hero.position = Vector3.BACK * 1.85
			actor.gesture("hit")
			actor.strike_at(hero.position, hero)
			for tick in hz:
				hero.position = hero.position.rotated(Vector3.UP, speed / (1.85 * hz))
				actor._process(1. / hz)
				var tip := jaw.to_global(Vector3(0., .048, .804)) - actor.global_position
				var reach := Vector2(tip.x, tip.z).length()
				extension = maxf(extension, reach)
				if tick == hz - 1:
					recovery = maxf(recovery, reach)
	print("Lockjaw reach ", hz, " Hz direction ", side, " maximum ", extension, " recovered ", recovery)
	if extension > 2. or recovery > 1.72:
		_fail("Lockjaw pushed through the hero or did not withdraw")
	print("Lockjaw aim ", hz, " Hz direction ", side, " lateral ", misses.max())
	if misses.size() != 9 or misses.max() > .025:
		_fail("Lockjaw teeth missed the hero at contact")
	hero.free()
	actor.free()


func _bite(hz: int, side: float) -> void:
	var actor := KIT.new()
	root.add_child(actor)
	actor.spawn({"kind": "sun_lockjaw", "model": "lockjaw", "id": "sun_lockjaw", "x": 0., "z": 0.}, true)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	actor.phase = 0.
	actor.facing_target = true
	actor.aim = Vector3(side * 2., 0., -.7)
	var jaw: Node3D = actor._creature._guardian._joints.Jaw
	var gaps: Array[float] = []
	actor.melee_contact.connect(func(_edge): gaps.append(_bite_gap(jaw)))
	actor.gesture("hit")
	actor.strike_at(Vector3(side * .6, 0., -1.85 if side != 0. else 1.85))
	var widest := 0.
	for tick in hz:
		actor._process(1. / hz)
		if gaps.is_empty():
			widest = maxf(widest, _bite_gap(jaw))
	print("Lockjaw bite ", hz, " Hz direction ", side, " windup ", widest, " contact ", gaps)
	if gaps.size() != 1 or absf(gaps[0]) > .015 or widest < .12:
		_fail("Lockjaw did not close its jaws at melee contact")
	if _bite_gap(jaw) < .02:
		_fail("Lockjaw did not release the bite")
	gaps.clear()
	actor.gesture("hit")
	actor.strike_at(actor.basis.z * 2., null, true)
	for tick in hz:
		actor._process(1. / hz)
	if gaps.size() != 1 or gaps[0] < .05:
		_fail("Lockjaw bit down during the ground cast")
	actor.free()


func _curved_strike() -> void:
	var actor := KIT.new()
	root.add_child(actor)
	var bank := Saddle.new()
	actor.ground = preload("res://field_footing.gd").new()
	actor.ground.grades.append(bank)
	actor.spawn({"kind": "wolf", "model": "tollkeeper", "id": "study", "x": bank.center.x, "z": 0.}, true)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	actor.facing_target = true
	actor.aim = actor.position + Vector3(2., 0., -.7)
	actor.gesture("hit")
	actor.strike_at(actor.position + Vector3(.6, 0., -1.85))
	var worst := 0.
	var lowest := 0.
	for tick in 120:
		actor._process(STEP)
		var gaps: Array[float] = []
		for s in [-1., 1.]:
			for i in 3:
				var name := "Stilt" + str(i) + ("L" if s < 0. else "R")
				var leg: Node3D = actor._creature._guardian._joints[name]
				var toe := leg.to_global(Vector3((.692 - .036 * i) * s, -.518, .391 - .446 * i))
				gaps.append(toe.y - bank.height(Vector2(toe.x, toe.z)))
		gaps.sort()
		lowest = minf(lowest, gaps[0])
		worst = maxf(worst, gaps[2] if tick < 100 else gaps[5])
	print("Curved ground stilt clearance ", lowest, " through ", worst)
	if lowest < -.005 or worst > .005:
		_fail("Toll Collector lost ground contact on curved terrain")
	actor.free()


func _turning_strike(hz: int, side: float) -> void:
	var actor := KIT.new()
	root.add_child(actor)
	actor.spawn({"kind": "tollkeeper", "id": "study", "x": 0., "z": 0.}, true)
	actor.rotation = Vector3.ZERO
	actor.set_process(false)
	actor.phase = 0.
	actor.facing_target = true
	actor.aim = Vector3(side * 2., 0., -.7)
	actor.gesture("hit")
	actor.strike_at(Vector3(side * .6, 0., -1.85))
	var drift := 0.
	var last := {}
	var samples := 0
	var restart_speed := 0.
	var recent := {}
	var was_stopped := false
	for tick in hz * 2:
		var before := actor.rotation.y
		actor._process(1. / hz)
		var stopped := absf(angle_difference(before, actor.rotation.y)) < .00001
		var support := 0
		for s in [-1., 1.]:
			for i in 3:
				var name := "Stilt" + str(i) + ("L" if s < 0. else "R")
				var leg: Node3D = actor._creature._guardian._joints[name]
				var toe := leg.to_global(Vector3((.692 - .036 * i) * s, -.518, .391 - .446 * i))
				if was_stopped and not stopped:
					restart_speed = maxf(restart_speed, toe.distance_to(recent[name]) * hz)
				recent[name] = toe
				if toe.y > .0015:
					last.erase(name)
					continue
				support += 1
				if stopped and last.has(name):
					drift = maxf(drift, toe.distance_to(last[name]))
					samples += 1
				last[name] = toe
		if support < 3:
			_fail("Toll Collector lost its supporting tripod")
		was_stopped = stopped
		if tick == hz * 2 - 1 and support != 6:
			_fail("Toll Collector never finished stepping")
	print("Stilt strike ", hz, " Hz direction ", side, " planted drift ", drift, " restart speed ", restart_speed)
	if restart_speed <= 0. or restart_speed > 9.:
		_fail("Toll Collector snapped back into a pivot")
	if drift > .006 or samples < hz:
		_fail("Toll Collector dragged a planted leg after turning")
	actor.free()


func _retarget(actor: Node3D, parts: Dictionary) -> void:
	actor.rotation = Vector3.ZERO
	actor._creature._guardian.reset()
	actor.facing_target = true
	actor.aim = Vector3(2., 0., -.7)
	var root_position := actor.position
	var peak := 0.
	for frame in 108:
		if frame == 22:
			actor.aim = Vector3.LEFT * 2.
		var prior: float = actor.rotation.y
		actor._process(STEP)
		peak = maxf(peak, absf(angle_difference(prior, actor.rotation.y)) / STEP)
		if frame % 3 == 0:
			_contact(actor, parts, Vector2.ZERO, frame)
	if peak > KIT.PATROL_TURN_RATE[actor.kind] + .01 or absf(angle_difference(actor.rotation.y, -PI / 2.)) > .01:
		_fail("Lost turn target on " + actor.kind)
	if actor.position.distance_to(root_position) > .001 or actor._creature._guardian._speed > .01:
		_fail("Did not settle on " + actor.kind)


func _pivot(actor: Node3D, hz: int, direction: float) -> void:
	var croc: bool = actor.kind == "lockjaw"
	var turn := direction * 3. / hz
	actor.motion = 0.
	actor.rotation = Vector3.ZERO
	actor.shadow.basis = Basis.IDENTITY
	actor._creature._guardian.reset()
	var feet := []
	for side in [-1., 1.]:
		for i in range(2 if croc else 3):
			var key := ("Fore" if i == 0 else "Hind") if croc else "Stilt" + str(i)
			var part: Node3D = actor.body.find_child(key + ("L" if side < 0. else "R"), true, false)
			var toe := Vector3((.692 - .036 * i) * side, -.518, .391 - .446 * i)
			if croc:
				toe = Vector3(.323 * side, -.414, .094 if i == 0 else -.094)
			var offset := .5 if (side < 0.) == (i % 2 == 0) else 0.
			feet.append({"part":part, "toe":toe, "offset":offset, "last":Vector3.ZERO, "plant":false, "lift":0., "slip":0., "arc":0.})
	for frame in hz * 2:
		actor.rotate_y(turn)
		actor.phase += 1. / hz
		actor._creature.advance(actor, Vector3.ZERO, 1. / hz, 0., 0., false, turn)
		for foot in feet:
			var point: Vector3 = foot.part.to_global(foot.toe)
			var phase := fposmod(actor._creature._guardian._time + foot.offset, 1.)
			var plant := phase <= .57
			if frame >= hz / 2:
				foot.lift = maxf(foot.lift, point.y)
				if plant and foot.plant:
					foot.slip += Vector2(point.x - foot.last.x, point.z - foot.last.z).length()
					foot.arc += absf(turn) * Vector2(point.x, point.z).length()
			foot.last = point
			foot.plant = plant
	var worst := 0.
	var lift := INF
	for foot in feet:
		worst = maxf(worst, foot.slip / maxf(.001, foot.arc))
		lift = minf(lift, foot.lift)
		if foot.arc < .3:
			_fail("No alternating stance on " + foot.part.name)
	print(actor.kind, " pivot ", direction, " at ", hz, " Hz, slide ratio ", worst, " lift ", lift)
	if worst > (.12 if croc else .01) or lift < .09:
		_fail("Sliding turn on " + actor.kind)


func _stride(actor: Node3D) -> void:
	var croc: bool = actor.kind == "lockjaw"
	for side in [-1., 1.]:
		for leg in range(2 if croc else 3):
			var key := ("Fore" if leg == 0 else "Hind") if croc else "Stilt" + str(leg)
			key += "R" if side > 0. else "L"
			var toe := Vector3((.692 - .036 * leg) * side, -.518, .391 - .446 * leg)
			if croc:
				toe = Vector3(.401 * side, -.415, .094 if leg == 0 else -.094)
			var offset := .5 if (side < 0.) == (leg % 2 == 0) else 0.
			_step(actor, key, toe, offset, .588 if croc else .412)


func _step(actor: Node3D, key: String, toe: Vector3, offset: float, stride: float) -> void:
	var travel := stride / (.57 * 200.)
	var part := actor.body.find_child(key, true, false) as Node3D
	actor.shadow.basis = Basis.IDENTITY
	actor.motion = 1.
	actor._creature._guardian._time = offset
	actor.phase = 0.
	var previous := 0.
	var speed := 0.
	var jump := 0.
	var swing := 0.
	for tick in range(-600, 202):
		actor.phase += .0025
		actor._creature.advance(actor, Vector3.BACK * travel, .0025, 0., 0.)
		var point := part.to_global(toe)
		var forward := point.z + tick * travel
		var current := (forward - previous) / travel
		if tick in [114, 200]:
			jump = maxf(jump, absf(current - speed))
		if tick >= 114 and tick < 200:
			swing = maxf(swing, point.y)
		previous = forward
		speed = current
	print(actor.kind, " ", key, " contact speed change ", jump, " relative to body, peak toe height ", swing)
	if jump > .28 or swing < .07:
		_fail("Abrupt or low step for " + actor.kind + " " + key)


func _sequence(actor: Node3D, parts: Dictionary, slope: Vector2) -> void:
	var plane := Basis.IDENTITY
	plane.x.y = slope.x
	plane.z.y = slope.y
	actor.shadow.basis = plane
	actor.phase = 1.2
	var left := actor.rig.find_child("PincerL", true, false) as Node3D
	var lead := 0.
	for i in 54:
		var attack := maxf(0., 1. - (i % 24 if i < 48 else 24) * STEP * 2.7)
		var hit := smoothstep(0., .69, attack) * (1. - smoothstep(.69, 1., attack))
		var recoil := clampf(1. - (i - 48) * STEP * 3.9, 0., 1.)
		actor.phase += STEP
		actor._creature.advance(actor, Vector3.ZERO, STEP, hit, sin(PI * recoil) * recoil)
		if i in [4, 8, 18, 28, 32, 53]:
			_contact(actor, parts, slope, i)
		if left and i == 8:
			lead = left.rotation.y
		if left and i == 32 and lead - left.rotation.y < .23:
			_fail("The second strike must switch pincers")
	for i in 13:
		actor._creature.fall(actor, .043)
		if i in [0, 12]:
			_contact(actor, parts, slope, 54 + i)
	actor._creature.revive(actor.rig, actor._rest_scale)


func _contact(actor: Node3D, parts: Dictionary, slope: Vector2, frame: int) -> void:
	var low := INF
	var normal := Vector3(-slope.x, 1., -slope.y).normalized()
	for part in parts:
		var vertices: PackedVector3Array = part.global_transform * parts[part]
		for vertex in vertices:
			low = minf(low, normal.dot(vertex))
	if not is_finite(low) or absf(low) > .035:
		_fail("%s frame %d clearance %.4f on %s" % [actor.kind, frame, low, slope])


func _fail(message: String) -> void:
	push_error(message)
	failures += 1
