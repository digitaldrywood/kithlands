extends RefCounted
## Four low sprawled legs carry Lockjaw. The collector has two alternating
## tripods and handles both claws independently while the lantern sways.
var _joints: Dictionary = {}
var _time := 0.
var _speed := 0.
var _heading := Vector3.BACK


func bind(body: Node3D) -> void:
	for node in body.find_children("*", "MeshInstance3D", true, false):
		_joints[str(node.name)] = node


func advance(actor, travel: Vector3, dt: float, hit: float, open: float, effort: float) -> void:
	var lunge: bool = actor.kind == "lockjaw"
	var motion: float = actor.motion
	if travel.length_squared() > .000001:
		_heading = _heading.lerp(travel.normalized(), 1. - exp(-dt * 24.))
	var stride := .588 if lunge else .412
	_time = fposmod(_time + travel.length() * .57 / stride, 1.)
	_speed = lerpf(_speed, motion, 1. - exp(-dt * 13.))
	var phase: float = actor.phase
	var gait := sin(_time * TAU) * _speed
	var bob := .021 * sin(_time * TAU * 2.) * _speed
	if lunge:
		bob += .044 * open - .035 * hit
		_croc(actor.body, phase, gait, hit, open, effort)
	else:
		bob += .039 * sin(phase * 2.) + .092 * open - .045 * hit
		_crab(actor.body, phase, gait, hit, open, effort)
	actor.rig.position.y = bob * actor._rest_scale.y
	for s in [-1., 1.]:
		var side := "L" if s < 0. else "R"
		for i in 2 if lunge else 3:
			var offset := .5 if (s < 0.) == (i % 2 == 0) else 0.
			var rest: Vector3
			var stem: String
			if lunge:
				stem = "Fore" if i == 0 else "Hind"
				rest = Vector3(s * .323, -.379, .094 if i == 0 else -.094)
			else:
				stem = "Stilt" + str(i)
				rest = Vector3(s * (.692 - .036 * i), -.518, .391 - .446 * i)
			_plant(_joints[stem + side], rest, offset, bob, stride)


func _plant(part: Node3D, rest: Vector3, offset: float, bob: float, stride: float) -> void:
	var t := fposmod(_time + offset, 1.)
	var swing := clampf((t - .57) / .43, 0., 1.)
	var step := (.5 - minf(t / .57, 1.) + smoothstep(0., 1., swing)) * stride * _speed
	var lift := sin(swing * PI) ** 2 * .125 * _speed
	var target := rest + part.position + _heading * step + Vector3.UP * (lift - bob)
	var reach: Vector3 = part.get_parent_node_3d().basis.inverse() * target - part.position
	part.quaternion = Quaternion(rest.normalized(), reach.normalized())
	part.scale = Vector3.ONE * clampf(reach.length() / rest.length(), .81, 1.23)


func _croc(body: Node3D, t: float, gait: float, hit: float, open: float, effort: float) -> void:
	body.rotation = Vector3(-.071 * open + .047 * hit, .126 * gait - .138 * hit, .072 * gait)
	var breath := sin(t * 2.2)
	var sweep := .123 + .25 * _speed
	for i in 3:
		var tail: Node3D = _joints["Scull" + str(i)]
		tail.rotation.y = sweep * sin(t * 2.72 - .74 * i) - .147 * gait + (.19 + .087 * i) * hit
		tail.rotation.x = .038 * breath + .092 * hit
	_joints.Snout.rotation.x = .052 * breath + .147 * hit - .216 * open
	_joints.Snout.rotation.y = -.226 * gait + .146 * sin(t * 1.48) * (1. - _speed) + .182 * hit
	_joints.Jaw.rotation.x = .084 + .039 * breath + .117 * _speed + (.58 + .18 * effort) * open
	var flare := .093 * sin(t * 2.46) + .391 * effort + .194 * open
	_joints.CrestL.rotation.z = flare
	_joints.CrestR.rotation.z = -flare


func _crab(body: Node3D, t: float, gait: float, hit: float, open: float, effort: float) -> void:
	body.rotation = Vector3(-.11 * open + .128 * hit, .079 * gait + .197 * hit, .076 * gait)
	_joints.Escrow.rotation.z = -.147 * gait + .093 * sin(t * 2.34)
	_joints.Escrow.rotation.y = .238 * sin(t * 1.76) + .225 * hit
	for s in [-1., 1.]:
		var side := "L" if s < 0. else "R"
		var idle := sin(t * 2.62 + s * .97)
		var nibble := .16 * sin(t * 10.1 + s * .25) + .29 * open
		_joints["Mandible" + side].rotation = Vector3(-.26 * hit, .21 * idle, s * (.14 + nibble))
		var lift := .121 * idle + .48 * open + .13 * effort
		_joints["Eye" + side].rotation = Vector3(
			-.12 * idle - .281 * open, .25 * sin(t * 1.9), s * (.112 * idle - .131 * hit)
		)
		_joints["Pincer" + side].rotation = Vector3(
			-lift + .21 * hit, s * (.147 + lift * .35 - .711 * hit), s * (.213 * idle + .29 * open)
		)
		_joints["Claw" + side].rotation.x = -.276 - .117 * idle - open * .613 + .183 * hit


# Knees fold underneath the weight before the head and loose ornaments
# settle. Use the same captured joint poses as other fallen creatures.
func fall(croc: bool, buckle: float, trail: float, slump: Callable) -> void:
	if croc:
		slump.call(_joints.Jaw, Vector3(.073, 0., 0.), trail)
		slump.call(_joints.Snout, Vector3(.062, -.23, 0.), trail)
		for i in 3:
			slump.call(_joints["Scull" + str(i)], Vector3(.035, .14 + .1 * i, 0.), trail)
	else:
		slump.call(_joints.Escrow, Vector3(-.15, .14, .47), trail)
	for s in [-1., 1.]:
		var side := "L" if s < 0. else "R"
		if croc:
			slump.call(_joints["Crest" + side], Vector3(0., .22 * s, .82 * s), trail)
			slump.call(_joints["Fore" + side], Vector3(.27, .56 * s, s * .32), buckle)
			slump.call(_joints["Hind" + side], Vector3(-.19, -.29 * s, s * .39), buckle)
		else:
			slump.call(_joints["Mandible" + side], Vector3(.31, .27 * s, .49 * s), trail)
			slump.call(_joints["Eye" + side], Vector3(.47, .25 * s, .62 * s), buckle)
			slump.call(_joints["Pincer" + side], Vector3(.23, -.15 * s, -.18 * s), trail)
			slump.call(_joints["Claw" + side], Vector3(-.18, 0., 0.), trail)
			for j in 3:
				slump.call(
					_joints["Stilt" + str(j) + side],
					Vector3(.0, (j - 1) * s * .16, s * .27),
					buckle
				)
