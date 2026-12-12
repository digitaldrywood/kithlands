extends RefCounted
## Local gait cycles are distance-based. The server supplies attack, knockback
## and phase timing. Both animals stand on the plane sampled for their shadow.
var joint := {}
var mantis := false
var step := 0.


func bind(body: Node3D) -> void:
	for node in body.find_children("*", "MeshInstance3D", true, false):
		joint[str(node.name)] = node
	mantis = joint.has("Fan")


func advance(
	actor: Node3D, distance: float, hit: float, opening: float, flinch: float, effort: float
) -> void:
	var body: Node3D = actor.body
	var rig: Node3D = actor.rig
	var motion: float = actor.motion
	var phase: float = actor.phase
	var size: float = actor._rest_scale.y
	step = fposmod(step + TAU * distance / ((.80 if mantis else .94) * size), TAU)
	var stride := motion * sin(step)
	var breath := sin(phase * (3.2 + effort))
	var pulse := .012 * breath + .016 * absf(stride)
	var base: Basis = actor.shadow.basis
	var normal := Vector3(-base.x.y, 1., -base.z.y).normalized()
	var grade := Quaternion(Vector3.UP, normal)
	rig.quaternion = grade
	rig.position = grade * Vector3(0., pulse, size * (.33 * hit - .15 * flinch - .1 * opening))
	body.rotation = Vector3(.045 * hit - .08 * flinch, -.084 * stride, .025 * stride)
	joint.Mask.rotation = Vector3(
		(.27 if mantis else .12) * hit - .11 * opening - .18 * flinch + breath * .018,
		.05 * sin(phase * 1.84) + stride * .08,
		-.055 * stride
	)
	joint.Crown.rotation.x = -.13 * opening + .19 * flinch + .05 * breath
	if mantis:
		joint.Fan.rotation = Vector3(.13 * breath + .35 * hit, .2 * stride, .07 * breath)
	else:
		joint.Chin.rotation.x = .055 + .027 * breath + .46 * opening - .025 * hit
		for j in 4:
			joint["Wake%d" % j].rotation.y = (
				.09 * sin(phase * 2.7 - j * .72) + .22 * motion * sin(step - .7 * j) + .08 * hit
			)
	for side in ["L", "R"]:
		var s := -1. if side == "L" else 1.
		# The three opposite leg pairs of the mantis alternate support
		# tripods. The newt advances diagonal feet together.
		for i in (3 if mantis else 2):
			var sign_leg := s if i % 2 else -s
			var sweep := sign_leg * cos(step) * motion
			var lift := maxf(0., stride * sign_leg)
			var suffix: String = side + str(i)
			var limb: Node3D = joint["Leg" + suffix]
			limb.rotation.y = s * sweep * (.51 if mantis else .64)
			limb.rotation.z = s * (lift * .24 - pulse * 2.)
			if not mantis:
				var ankle: Node3D = joint["Ankle" + suffix]
				ankle.rotation.x = (.18 if i == 0 else -.18) * lift
		if mantis:
			joint["Lens" + side].rotation.y = .26 * sin(phase * 2.7 + s) + .13 * s * flinch
			joint["Strike" + side].rotation = Vector3(
				-.19 * opening + .125 * hit,
				s * (.23 * opening - .46 * hit),
				s * (.11 * breath + .27 * opening)
			)
			joint["Hammer" + side].rotation.x = (
				-.51 * opening + .78 * hit + .13 * stride * s + .08 * sin(phase * 3.4 + s)
			)
		else:
			joint["Gill" + side].rotation.y = s * (
				.086 * sin(phase * 4.1) + .53 * opening + .18 * effort - .26 * flinch
			)


func fall(buckle: float, trail: float, slump: Callable) -> void:
	slump.call(joint.Mask, Vector3(.23 if mantis else .13, -.22, 0.), trail)
	for side in ["L", "R"]:
		var s := -1. if side == "L" else 1.
		for i in (3 if mantis else 2):
			slump.call(joint["Leg" + side + str(i)], Vector3(0., .21 * s, .57 * s), buckle)
		if mantis:
			slump.call(joint["Strike" + side], Vector3(.24, -.14 * s, .15 * s), buckle)
			slump.call(joint["Hammer" + side], Vector3(.86, 0., 0.), trail)
		else:
			slump.call(joint["Gill" + side], Vector3(0., -.49 * s, 0.), trail)
	if mantis:
		slump.call(joint.Fan, Vector3(.39, -.18, 0.), trail)
	else:
		slump.call(joint.Chin, Vector3.ZERO, buckle)
		for i in 4:
			slump.call(joint["Wake%d" % i], Vector3(.075, .24, 0.), trail)
