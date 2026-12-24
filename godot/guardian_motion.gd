extends RefCounted
## Four low sprawled legs carry Lockjaw. The collector has two alternating
## tripods and handles both claws independently while the lantern sways.
const TailBend = preload("res://home_predator_motion.gd").TailBend
const STANCE := .57
const SETTLE_STEP := .16

var tail: Array[TailBend] = []
var _joints: Dictionary = {}
var _time := 0.
var _speed := 0.
var _lead := 1.
var _pinch_distance := 0.
var _bite_turn := Vector2.ZERO
var _loaded := false
var _sting := 0.
var _lag := 0.
var _offset := Vector3.ZERO
var _heading := Vector3.BACK
var _arc := 0.
var _turn_rate := 0.
var _stopped := 2. * SETTLE_STEP
var _landing := Vector2.ZERO
var _weight := Vector2.ZERO
var _lift := Vector2.ZERO


func bind(body: Node3D) -> void:
	for node in body.find_children("*", "MeshInstance3D", true, false):
		_joints[str(node.name)] = node
	if _joints.has("Scull0"):
		for i in 3:
			tail.append(TailBend.new(_joints["Scull%d" % i]))


func reset() -> void:
	_loaded = false
	_lead = 1.
	_pinch_distance = 0.
	_bite_turn = Vector2.ZERO
	_sting = 0.
	_lag = 0.
	_speed = 0.
	_heading = Vector3.BACK
	_arc = 0.
	_turn_rate = 0.
	_stopped = 2. * SETTLE_STEP
	_landing = Vector2.ZERO
	_weight = Vector2.ZERO
	_lift = Vector2.ZERO
	for bend in tail:
		bend.flex()


func travel(actor, movement: Vector3, turn: float, dt: float) -> void:
	var croc: bool = actor.kind == "lockjaw"
	var length := .588 if croc else .412
	var angle := 1.05 if croc else .78
	var limit: float = dt * actor.LUNGE_TURN_RATE[actor.kind]
	var rotation := clampf(turn, -limit, limit)
	var rate := absf(rotation) / maxf(.0001, dt)
	var easing := rate < 1.2 and rate < .72 * _turn_rate
	_turn_rate = lerpf(_turn_rate, rate, 1. - exp(-dt * 14.))
	var stationary := movement.is_zero_approx()
	var pivoting := stationary and rate >= .01 and not easing
	if pivoting:
		angle *= clampf(rate / 1.05, .14, 1.)
	elif stationary:
		rotation = 0.
	var straight := movement.length() * STANCE / length
	var cycles := Vector2(straight, rotation / angle).length()
	if cycles > .000001:
		var response := 1. - exp(-dt * 24.)
		_heading = _heading.lerp(movement * (STANCE / (cycles * length)), response)
		_arc = lerpf(_arc, rotation / cycles, response)
	_time = fposmod(_time + cycles, 1.)
	var pivot := smoothstep(.1, 1.8, rate)
	_speed = lerpf(_speed, maxf(actor.motion, pivot), 1. - exp(-dt * 13.))
	_settle_feet(dt, cycles > .000001, 1. if pivoting else _speed)


func _settle_feet(dt: float, moving: bool, weight: float) -> void:
	_stopped = 0. if moving else minf(2. * SETTLE_STEP, _stopped + dt)
	for i in 2:
		if moving:
			_weight[i] = move_toward(_weight[i], weight, 9. * dt)
			_lift[i] = move_toward(_lift[i], 0., 1.4 * dt)
			_landing[i] = _weight[i]
		else:
			var t := fposmod(_time + .5 * i, 1.)
			var delay := SETTLE_STEP if t < .5 else 0.
			var progress := clampf((_stopped - delay) / SETTLE_STEP, 0., 1.)
			_weight[i] = _landing[i] * (1. - smoothstep(0., 1., progress))
			_lift[i] = .075 * _landing[i] * sin(PI * progress)


func advance(
	actor, dt: float, hit: float, open: float, effort: float, flinch: float
) -> void:
	var lunge: bool = actor.kind == "lockjaw"
	if not actor._river_crown.is_empty():
		var target: float = (actor._battle_stage - 1) * .5
		var spread := 1. - smoothstep(0., .5, absf(target - effort))
		var folded := .08 if actor._battle_stage == 2 else .73
		for piece in actor._river_crown:
			piece.scale = Vector3.ONE * lerpf(folded, 1., spread)
	var stride := .588 if lunge else .412
	var phase: float = actor.phase
	# Choose the striking side while both claws are still at rest. Let the
	# lantern and the linked tail carry on moving after the shell recovers.
	if not _loaded and hit > .02:
		_lead = -_lead
		_loaded = true
	elif hit < .005:
		_loaded = false
	_sting = flinch
	_lag = lerpf(_lag, flinch, 1. - exp(-dt * 14.))
	var gait := sin(_time * TAU) * _speed
	var bob := .021 * sin(_time * TAU * 2.) * _speed
	var bite := 0.
	if lunge:
		bob += .044 * open - .016 * hit - .024 * _sting
		if actor._melee_lunge:
			bite = smoothstep(.24, .54, actor.attack) * (1. - smoothstep(actor.LUNGE_PEAK, .87, actor.attack))
		_croc(actor.body, phase, gait, hit, open, effort, bite)
	else:
		bob += .031 * sin(phase * 2.) + .055 * open - .036 * hit - .123 * _sting
		_crab(actor.body, phase, gait, hit, open, effort)
	# The body lunges over its planted feet, in the plane of the shadow.
	var plane: Basis = actor.shadow.basis
	var normal := Vector3(-plane.x.y, 1., -plane.z.y).normalized()
	var tilt := Quaternion(Vector3.UP, normal)
	var thrust := (.195 if lunge else .118) * hit - .085 * open - .157 * _sting
	if lunge:
		thrust -= .055 * (1. - hit)
	_offset = Vector3(.0, bob, thrust)
	actor.rig.quaternion = tilt
	actor.rig.position = tilt * (_offset * actor._rest_scale)
	if lunge:
		_aim_bite(actor, bite)
	elif actor._melee_lunge and actor.attack > 0.:
		_pinch(actor)
	for s in [-1., 1.]:
		var side := "L" if s < 0. else "R"
		for i in 2 if lunge else 3:
			var offset := .5 if (s < 0.) == (i % 2 == 0) else 0.
			var rest: Vector3
			var stem: String
			if lunge:
				stem = "Fore" if i == 0 else "Hind"
				rest = Vector3(s * .401, -.415, .094 if i == 0 else -.094)
			else:
				stem = "Stilt" + str(i)
				rest = Vector3(s * (.692 - .036 * i), -.518, .391 - .446 * i)
			_plant(actor, _joints[stem + side], rest, offset, stride, lunge)


func _aim_bite(actor, weight: float) -> void:
	if weight <= 0.:
		_bite_turn = Vector2.ZERO
		return
	var body: Node3D = actor.body
	var snout: Node3D = _joints.Snout
	var tracking: bool = actor._strike_aim.is_finite()
	var target := Vector3.ZERO
	if tracking:
		target = actor.basis.inverse() * (actor._strike_aim - actor.position)
		_bite_turn.x = clampf(atan2(target.x, target.z), -.22, .22)
	body.rotation.y = lerpf(body.rotation.y, _bite_turn.x, weight)
	if tracking:
		var frame: Transform3D = actor.rig.transform * body.transform
		var origin := frame * snout.position
		target.y = origin.y
		var aim := frame.basis.inverse() * (target - origin)
		_bite_turn.y = clampf(atan2(aim.x, aim.z), -.88, .88)
	snout.rotation.y = lerpf(snout.rotation.y, _bite_turn.y, weight)


func _pinch(actor) -> void:
	if actor._strike_aim.is_finite():
		var delta: Vector3 = actor._strike_aim - actor.position
		_pinch_distance = Vector2(delta.x, delta.z).length()
	var weight := smoothstep(.23, .54, actor.attack) * (1. - smoothstep(actor.LUNGE_PEAK, .94, actor.attack))
	var side := "L" if _lead < 0. else "R"
	var arm: Node3D = _joints["Pincer" + side]
	var claw: Node3D = _joints["Claw" + side]
	claw.rotation.x = lerpf(claw.rotation.x, -.04, weight)
	var frame: Transform3D = actor.rig.transform * actor.body.transform
	var shoulder := frame * arm.position
	var pad := claw.transform * Vector3(-_lead * .044, .028, .202)
	var reach := frame.basis * arm.basis * pad
	var target := Vector3.BACK * _pinch_distance - shoulder
	var turn := angle_difference(atan2(reach.x, reach.z), atan2(target.x, target.z))
	var up := (frame.basis.inverse() * Vector3.UP).normalized()
	arm.quaternion = Quaternion(up, clampf(turn, -1.08, 1.08) * weight) * arm.quaternion


func _plant(actor, part: Node3D, rest: Vector3, offset: float, stride: float, croc: bool) -> void:
	var t := fposmod(_time + offset, 1.)
	var swing := clampf((t - STANCE) / (1. - STANCE), 0., 1.)
	var group := 0 if offset == 0. else 1
	var weight := _weight[group]
	var settle_lift := _lift[group] * (1. - sin(PI * swing))
	var step := (.5 + (smoothstep(0., 1., swing) - t) / STANCE) * stride * weight
	var lift := sin(swing * PI) ** 2 * .125 * weight + settle_lift
	var turning := smoothstep(.02, .82, absf(_arc)) * weight if croc else 0.
	if turning > 0.:
		rest = rest.lerp(Vector3(.323 * signf(rest.x), -.414, rest.z), turning)
	var contact := rest + part.position
	var target := contact.rotated(Vector3.UP, _arc * STANCE * step / stride) + _heading * step - _offset
	if croc:
		# A splayed foot rolls over its outer toe during the lunge.
		target.y += maxf(0., _offset.z) * (.277 if rest.z > 0. else .232)
	target.y -= .006 if croc else .024
	if not croc and actor.ground:
		var toe: Vector3 = actor.rig.transform * (actor.body.position + target)
		var clearance: float = actor.shoe(actor.transform * toe) - toe.y
		target += actor.rig.basis.inverse() * Vector3.UP * clearance
	target.y += lift
	var reach: Vector3 = part.get_parent_node_3d().basis.inverse() * target - part.position
	part.quaternion = Quaternion(rest.normalized(), reach.normalized())
	var length := clampf(reach.length() / rest.length(), .81, 1.23)
	if croc:
		# The leading claw can be well below the heel on the trailing
		# stride. Solve for the first point of contact in the tilted rig.
		var body := part.get_parent_node_3d()
		var base := _offset.y + body.position.y + (body.basis * part.position).y
		var up := body.basis.transposed() * Vector3.UP
		var axis := reach.cross(up).normalized()
		for attempt in 3:
			var down := part.quaternion.inverse() * -up
			length = (base - lift) / maxf(.1, _depth(rest, down))
			if attempt == 2:
				break
			if turning > 0. and length >= .8:
				var error := reach.length() / rest.length() - length
				reach += up * (turning * error * rest.length_squared() / maxf(.2, base))
				part.quaternion = Quaternion(rest.normalized(), reach.normalized())
				continue
			if length >= .8:
				break
			# On a tight turn open the hip instead of compressing the
			# entire trailing leg into the flank.
			part.quaternion = Quaternion(axis, .8 - length) * part.quaternion
	part.scale = Vector3.ONE * clampf(length, .7, 1.27)


# Heel pad, three toe pads and their hooked tips in art/river_guardians.py.
func _depth(rest: Vector3, down: Vector3) -> float:
	var heel := Vector3(.323 * signf(rest.x), -.35, rest.z)
	var depth := down.dot(heel) + .064
	for i in [-1., 0., 1.]:
		var toe := heel + Vector3(.106 * i, -.022, .182 - .026 * absf(i))
		depth = maxf(depth, down.dot(toe) + .027)
		depth = maxf(depth, down.dot(toe + Vector3(0., -.024, .053)) + .002)
		depth = maxf(depth, down.dot(heel + Vector3(.074 * i, -.022, .036)) + .044)
	return depth


func _croc(
	body: Node3D, t: float, gait: float, hit: float, open: float, effort: float, bite: float
) -> void:
	body.rotation = Vector3(
		-.048 * open + .024 * hit,
		.126 * gait - .072 * hit + .089 * _sting,
		.072 * gait - .064 * _sting
	)
	var breath := sin(t * 2.2)
	var sweep := .123 + .25 * _speed
	for i in tail.size():
		var bend := tail[i]
		bend.segment.rotation.y = (
			sweep * sin(t * 2.72 - .74 * i)
			- .147 * gait
			+ (.19 + .087 * i) * hit
			- .51 * _lag
			+ .23 * _sting
		)
		bend.segment.rotation.x = .013 * breath + .043 * hit + .061 * _lag + .068 * _speed
		bend.flex()
	_joints.Snout.rotation.x = (
		.048 * breath + .099 * hit - .334 * open - .41 * _sting - .077 * _speed
	)
	_joints.Snout.rotation.y = (
		-.226 * gait + .146 * sin(t * 1.48) * (1. - _speed) + .182 * hit - .52 * _sting
	)
	var gape := (
		.084 + .039 * breath + .117 * _speed + (.56 + .18 * effort) * open + .26 * _lag
	)
	_joints.Jaw.rotation.x = lerpf(gape, .05, bite)
	var flare := .093 * sin(t * 2.46) + .391 * effort + .194 * open + .72 * _sting - .29 * _lag
	_joints.CrestL.rotation.z = flare
	_joints.CrestR.rotation.z = -flare


func _crab(body: Node3D, t: float, gait: float, hit: float, open: float, effort: float) -> void:
	body.rotation = Vector3(
		-.092 * open + .07 * hit - .085 * _sting,
		.079 * gait - .134 * _lead * hit + .123 * _sting,
		.076 * gait + .098 * _sting
	)
	_joints.Escrow.rotation.z = (
		-.147 * gait + .093 * sin(t * 2.34) + .31 * _lead * hit + .83 * _sting - 1.19 * _lag
	)
	_joints.Escrow.rotation.y = .238 * sin(t * 1.76) + .225 * hit
	for s in [-1., 1.]:
		var side := "L" if s < 0. else "R"
		var idle := sin(t * 2.62 + s * .97)
		var strike := hit * (1. if s == _lead else .31)
		var nibble := .16 * sin(t * 10.1 + s * .25) + .29 * open
		_joints["Mandible" + side].rotation = Vector3(
			-.26 * hit + .66 * _sting, .21 * idle, s * (.14 + nibble)
		)
		var lift := .101 * idle + .58 * open + .13 * effort + .64 * _sting
		_joints["Eye" + side].rotation = Vector3(
			-.12 * idle - .281 * open - .61 * _sting,
			.25 * sin(t * 1.9),
			s * (.112 * idle - .131 * hit + .61 * _sting)
		)
		_joints["Pincer" + side].rotation = Vector3(
			-lift + .11 * strike,
			s * (.11 + lift * .31 - .52 * strike - .67 * _sting),
			s * (.16 * idle + .29 * open - .48 * _sting)
		)
		_joints["Claw" + side].rotation.x = (
			-.276 - .117 * idle - open * .613 + .229 * strike + .25 * _sting
		)


# Knees fold underneath the weight before the head and loose ornaments
# settle. Use the same captured joint poses as other fallen creatures.
func fall(croc: bool, buckle: float, trail: float, slump: Callable) -> void:
	if croc:
		slump.call(_joints.Jaw, Vector3(.073, 0., 0.), trail)
		slump.call(_joints.Snout, Vector3(.17, -.65, -.42), trail)
		for i in tail.size():
			var wave := smoothstep(.12 * i, 1., trail)
			slump.call(
				tail[i].segment,
				Vector3(.043, .14 + .1 * i + .25 * sin(PI * wave), 0.),
				wave
			)
			tail[i].flex()
	else:
		slump.call(_joints.Escrow, Vector3(-.15, .14, .47 + .38 * sin(PI * trail)), trail)
	for s in [-1., 1.]:
		var side := "L" if s < 0. else "R"
		if croc:
			slump.call(_joints["Crest" + side], Vector3(0., .22 * s, .82 * s), trail)
			slump.call(_joints["Fore" + side], Vector3(.21, .64 * s, s * .43), buckle)
			slump.call(
				_joints["Hind" + side], Vector3(-.19, -.29 * s, s * .28), smoothstep(.23, 1., buckle)
			)
		else:
			slump.call(_joints["Mandible" + side], Vector3(.31, .27 * s, .49 * s), trail)
			slump.call(_joints["Eye" + side], Vector3(.47, .25 * s, .62 * s), buckle)
			var drop := smoothstep(.21 if s == _lead else .0, 1., trail)
			slump.call(_joints["Pincer" + side], Vector3(.308, -.39 * s, -.04 * s), drop)
			slump.call(_joints["Claw" + side], Vector3(.49 - .65 * sin(PI * drop), 0., 0.), drop)
			for j in 3:
				slump.call(
					_joints["Stilt" + str(j) + side],
					Vector3(.0, (j - 1) * s * .16, s * .31),
					smoothstep(.14 * j + (.12 if s == _lead else 0.), 1., buckle)
				)
