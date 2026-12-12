extends RefCounted
## Ground gaits use actual distance in rig space. The upper limb pivots
## remain attached, with the paw rising only during the recovery stroke.
const Pose = preload("res://pose.gd")
var _cycle := 0.
var _running := 0.
var _fall := 0.
var _start := Transform3D.IDENTITY
var _travel := Vector3.BACK
var _parts := {}


func bind(body: Node3D) -> void:
	if body:
		for node in body.get_children():
			if node is Node3D:
				_parts[str(node.name)] = node


func advance(actor: Node3D, displacement: Vector3, dt: float, hit: float, flinch: float) -> void:
	var rig: Node3D = actor.rig
	var body: Node3D = actor.body
	var motion: float = actor.motion
	var phase: float = actor.phase
	var kind: String = actor.kind
	var distance := displacement.length()
	if distance > .0001:
		_travel = _travel.lerp(displacement.normalized(), 1. - exp(-dt * 18.))
	_running = lerpf(_running, smoothstep(1.47, 3.8, distance / maxf(.001, dt)), 1. - exp(-dt * 9.))
	var contact := lerpf(.59, .32, _running)
	var reach := lerpf(.47, .708, _running) if kind == "wolf" else lerpf(.359, .557, _running)
	_cycle = fposmod(_cycle + distance * contact / reach, 1.)
	var angle := _cycle * TAU
	var gait := cos(angle) * motion
	rig.position.z = hit * (.63 if kind == "boss" else .38) - flinch * .27
	rig.rotation = Vector3(-flinch * .22, 0, 0)
	match kind:
		"bat":
			Pose.pose(rig, phase, motion > .17, hit, true)
		"slime":
			var bounce := smoothstep(.08, .91, absf(gait))
			rig.position.y = bounce * .37
			var stretch := 1. + sin(phase * 4.) * .077 + hit * .37 + bounce * .21 - motion * .17
			var width := 1. / sqrt(stretch)
			rig.scale = actor._rest_scale * Vector3(width, stretch, width)
			rig.rotation.x += .085 * gait
		"wolf", "goblin":
			var wolf := kind == "wolf"
			var size: float = actor._rest_scale.y
			var rise := motion * (.008 + .033 * _running) * sin(angle * 2. - .81)
			rig.position.y = rise * size
			body.rotation.y = .048 * gait - .16 * hit
			if wolf:
				var hind := cos(angle - .46) * motion
				body.rotation.x = .043 * motion * sin(angle * 2. + .4) - .106 * hit
				_parts.Brush.rotation.x = .15 * cos(phase * 3.7) + .17 * hind + .18 * hit
				_parts.Brush.rotation.y = .24 * sin(phase * 3.7) - hind * .21
				_parts.Snout.rotation.y = .18 * sin(phase * 1.9) * (1. - motion) - .11 * gait
				_parts.Snout.rotation.x = (
					.059 * sin(phase * 3) + .45 * hit - .044 * gait - .11 * flinch
				)
				_paw(_parts.HindL, .5 - .069, reach, contact, rise, motion, .69)
				_paw(_parts.HindR, -.069, reach, contact, rise, motion, .69)
			else:
				body.rotation.x = .091 * motion + .21 * hit - .13 * flinch
				body.rotation.z = .084 * gait + .042 * sin(phase * 2.3) + .116 * hit
				_parts.HandL.rotation.z = -.17 - .24 * hit
				_parts.HandR.rotation.z = .17 + .32 * hit
				_parts.HandL.rotation.x = .5 * gait - hit
				_parts.HandR.rotation.x = -.5 * gait - hit * 1.5
			var length := .69 if wolf else .44
			_paw(_parts.ForeL, 0., reach, contact, rise, motion, length)
			_paw(_parts.ForeR, .5, reach, contact, rise, motion, length)
		"archivist":
			rig.position.y = .18 + .13 * sin(phase * 2) - hit * .17
			body.rotation.x = .08 * hit + .033 * sin(phase * 1.47)
			body.rotation.z = .045 * cos(phase * 1.47)
			_parts.Orbit.rotation.y = phase * .85 + hit
			for i in 8:
				var a := TAU * (i + .5) / 8
				var lift := (
					.29 * sin(phase * 3. + a * 2.)
					+ .12 * cos(phase * 4. + a)
					+ (.62 + .17 * sin(a)) * hit
				)
				_parts["Arm%d" % i].rotation = Vector3(-sin(a), 0, cos(a)) * lift
		"boss":
			rig.position.y = .19 * sin(phase * 2.8) - .2 * hit
			body.rotation.x = .12 * hit + .028 * sin(phase * 2.8)
			var sweep := sin(phase * 8) * .72 + .15 * sin(phase * 16. + .5) - .25 * hit
			var lift := cos(phase * 8) * .16 + .32 * hit
			_parts.WingL.rotation = Vector3(0, sweep, -lift)
			_parts.WingR.rotation = Vector3(0, -sweep, lift)


func _paw(
	part: Node3D,
	offset: float,
	reach: float,
	contact: float,
	rise: float,
	motion: float,
	height: float
) -> void:
	var t := fposmod(_cycle + offset, 1.)
	var swing := clampf((t - contact) / (1. - contact), 0., 1.)
	var travel := (.5 - minf(t / contact, 1.) + smoothstep(0., 1., swing)) * reach * motion
	var lift := sin(PI * swing) * sin(PI * swing) * motion * (.062 + .066 * _running)
	var goal := Vector3(_travel.x * travel, -height - rise + lift, _travel.z * travel)
	var body := part.get_parent() as Node3D
	var local := body.basis.inverse() * (goal + part.position) - part.position
	part.quaternion = Quaternion(Vector3.DOWN, local.normalized())
	part.scale.y = clampf(local.length() / height, .79, 1.15)


func revive(rig: Node3D, size: Vector3) -> void:
	_fall = 0.
	rig.transform = Transform3D(Basis.from_scale(size), Vector3.ZERO)


func fall(actor: Node3D, dt: float) -> bool:
	var rig: Node3D = actor.rig
	if _fall == 0.:
		_start = rig.transform
	_fall = minf(1., _fall + dt / (1.12 if actor.kind in ["boss", "archivist"] else .86))
	var impact := smoothstep(.06, .57, _fall)
	var settle := smoothstep(.69, 1., _fall)
	var arc := sin(PI * impact)
	var size: Vector3 = actor._rest_scale
	var end := Vector3.ZERO
	var lift := .0
	match actor.kind:
		"wolf":
			end = Vector3(.025, 0, 1.43)
			lift = .26
		"goblin":
			end = Vector3(-1.43, 0, .16)
			lift = .17
		"slime":
			size *= Vector3(1.29, .13, 1.29)
		"bat":
			end = Vector3(.9, .41, 1.03)
			lift = -.47
		"boss":
			end = Vector3(.22, -.32, .61)
			lift = -.51
		"archivist":
			end = Vector3(.04, 1.46, -.11)
			lift = -.65
			_parts.Orbit.rotation.y += dt * 3.1 * (1. - impact)
	var final := Vector3(0, lift * size.y, -.22 * size.z)
	rig.position = _start.origin.lerp(final, impact) + Vector3.UP * (.076 * arc - .32 * settle)
	rig.quaternion = _start.basis.get_rotation_quaternion().slerp(
		Quaternion.from_euler(end), impact
	)
	rig.scale = _start.basis.get_scale().lerp(size, impact) * (1. - .998 * settle)
	return _fall >= 1.
