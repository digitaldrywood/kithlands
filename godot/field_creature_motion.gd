extends RefCounted
## Ground gaits use actual distance in rig space. The upper limb pivots
## remain attached, with the paw rising only during the recovery stroke.
var _guardian: RefCounted
var _cycle := 0.
var _running := 0.
var _fall := 0.
var _start := Transform3D.IDENTITY
var _travel := Vector3.BACK
var _parts := {}
var _opening := 0.
var _last_hit := 0.


func bind(body: Node3D) -> void:
	if body:
		for node in body.get_children():
			if node is Node3D:
				_parts[str(node.name)] = node
		if _parts.has("Escrow") or _parts.has("Scull0"):
			_guardian = preload("res://guardian_motion.gd").new()
			_guardian.bind(body)
			return
		if _parts.has("Cowl"):
			for pivot in ["Cowl", "HandL", "HandR"]:
				for part in _parts[pivot].get_children():
					if part.name in [&"Chin", &"ElbowL", &"ElbowR"]:
						_parts[str(part.name)] = part
		if _parts.has("Snout"):
			for part in _parts.Snout.get_children():
				if part.name in [&"Jaw", &"PinnaL", &"PinnaR"]:
					_parts[str(part.name)] = part


func advance(actor: Node3D, displacement: Vector3, dt: float, hit: float, flinch: float) -> void:
	var rig: Node3D = actor.rig
	var body: Node3D = actor.body
	var motion: float = actor.motion
	var phase: float = actor.phase
	var kind: String = actor.kind
	var distance := displacement.length()
	var elite: bool = not actor._livery.is_empty()
	var effort: float = clampf((actor._battle_stage - 1) * .5, 0., 1.)
	# Opening motion precedes full extension and relaxes on recovery.
	_opening = lerpf(
		_opening, 4. * hit * (1. - hit) if hit > _last_hit else 0., 1. - exp(-dt * 25.)
	)
	_last_hit = hit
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
	if _guardian:
		_guardian.advance(actor, displacement, dt, hit, _opening, effort)
		return
	match kind:
		"bat":
			# The ears turn before a dive. Carry the weight forward on the
			# downstroke and sweep the outer span aft on recovery.
			var pulse := phase * (13.8 if elite else 16.)
			if actor.actor_id == "vault_dusk":
				pulse = phase * 10. + .84 * sin(phase * 4.)
			elif actor.actor_id == "vault_ash":
				pulse = phase * 19. + .41 * sin(phase * 5.)
			var wing := sin(pulse) * .69 + .135 * sin(pulse * 2. + .4)
			body.position.y = (
				sin(pulse * .5) * .053
				- cos(pulse - .4) * .047
				- hit * (.37 if elite else .28)
				+ _opening * .124
			)
			var listen := .17 * sin(phase * 2.3) + .21 * _opening
			var flatten := .39 * hit + .17 * motion
			_parts.PinnaL.rotation = Vector3(
				-flatten, listen, .18 * sin(phase * 3.) - .16 * _opening
			)
			_parts.PinnaR.rotation = Vector3(
				-flatten, listen, -.17 * sin(phase * 3.7) + .16 * _opening
			)
			body.rotation.x = hit * .32 - _opening * .16
			body.rotation.z = sin(phase * 3.) * .081 - _travel.x * motion * .34
			var tuck := -.23 * hit - .13 * _opening - .12 * motion - .17 * maxf(0., cos(pulse))
			_parts.WingL.rotation = Vector3(.14 * cos(pulse), tuck, -wing)
			_parts.WingR.rotation = Vector3(.14 * cos(pulse), -tuck, wing)
		"slime":
			# One compress-launch-land cycle per push. The fronds lag the
			# body and both mouthparts spread before the forward snap.
			var bounce := maxf(0., sin(angle)) * motion
			var landing := pow(maxf(0., -sin(angle + .64)), 4.) * motion
			rig.position.y = bounce * (.19 if elite else .29)
			var stretch := (
				1.
				+ sin(phase * 4.) * .062
				+ hit * .23
				+ bounce * .17
				- landing * .23
				- _opening * .14
			)
			var width := 1. / sqrt(stretch)
			rig.scale = actor._rest_scale * Vector3(width, stretch, width)
			rig.rotation.x += .067 * gait
			_parts.Fronds.rotation = Vector3(
				.13 * sin(phase * 4.2) - .25 * gait + .37 * hit - .19 * _opening,
				.08 * sin(phase * 2),
				.13 * sin(phase * 3.14)
			)
			var gape := .11 * sin(phase * 3.4) + .42 * _opening - .19 * hit
			_parts.PalpL.rotation = Vector3(-.12 * hit + .12 * bounce, -gape, -.14 * _opening)
			_parts.PalpR.rotation = Vector3(-.12 * hit + .12 * bounce, gape, .14 * _opening)
			body.rotation.y = .087 * sin(phase * 3.1) + hit * .16
			body.rotation.z = .043 * sin(phase * 3.6) - .08 * flinch
		"wolf", "goblin":
			var wolf := kind == "wolf"
			var size: float = actor._rest_scale.y
			var rise := motion * (.008 + .033 * _running) * sin(angle * 2. - .81)
			rig.position.y = rise * size
			body.rotation.y = .048 * gait - .16 * hit
			if wolf:
				var hind := cos(angle - .46) * motion
				if actor.actor_id == "vault_yew":
					_parts.Snout.rotation.z = .066 * gait + .093 * hit
				if actor.actor_id == "vault_dawn":
					body.rotation.z = .083 * gait
				var coil := _opening * (1. - hit)
				body.rotation.x = .043 * motion * sin(angle * 2. + .4) - .106 * hit + .087 * coil
				rig.position.z -= .144 * coil
				rig.position.y -= .052 * coil * size
				rise -= .052 * coil
				_parts.Brush.rotation.x = .15 * cos(phase * 3.7) + .17 * hind + .18 * hit
				_parts.Brush.rotation.y = .24 * sin(phase * 3.7) - hind * .21
				_parts.Snout.rotation.y = .18 * sin(phase * 1.9) * (1. - motion) - .11 * gait
				_parts.Snout.rotation.x = (
					.059 * sin(phase * 3) + .45 * hit - .044 * gait - .11 * flinch
				)
				if actor.actor_id == "vault_yew":
					_parts.Snout.rotation.x += .231 + .195 * _opening
				if actor.actor_id == "vault_dawn":
					_parts.Snout.rotation.x -= .124 + .113 * _opening
				# Hunting ears track independently, flatten against the skull
				# in a rush, and relax while the jaw closes around a bite.
				var prick := pow(maxf(0., sin(phase * 2.7)), 16.)
				var pin := .26 * motion + .31 * hit + .08 * float(elite)
				_parts.PinnaL.rotation = Vector3(-pin, .14 * prick, .25 * prick + .19 * hit)
				_parts.PinnaR.rotation = Vector3(
					-pin, -.14 * prick, -.18 * hit + .095 * sin(phase * 3.3)
				)
				_parts.Jaw.rotation.x = (
					.068
					+ .055 * sin(phase * 4.7)
					+ motion * .12
					+ _opening * (.44 + .12 * effort)
					- .09 * hit
				)
				_paw(_parts.HindL, .5 - .069, reach, contact, rise, motion, .69)
				_paw(_parts.HindR, -.069, reach, contact, rise, motion, .69)
			else:
				var glance := sin(phase * 1.97) * .22 + .07 * sin(phase * 4.)
				var brace := .07 if elite else 0.
				if actor.actor_id == "vault_elm":
					brace = .123 + .074 * sin(phase * 2.)
				body.rotation.x = .091 * motion + .21 * hit - .13 * flinch - .12 * _opening + brace
				body.rotation.y += .24 * _opening - .11 * hit
				_parts.Cowl.rotation = Vector3(
					.035 * sin(phase * 3.) - .14 * hit + .17 * flinch - brace,
					glance * (1. - motion) + .2 * hit - .07 * gait,
					-.065 * gait
				)
				_parts.HandR.rotation.y = .49 * _opening - .26 * hit
				_parts.HandL.rotation.y = -.26 * _opening + .12 * hit
				body.rotation.z = .084 * gait + .042 * sin(phase * 2.3) + .116 * hit
				_parts.HandL.rotation.z = -.17 - .24 * hit
				_parts.HandR.rotation.z = .17 + .32 * hit
				_parts.HandL.rotation.x = .5 * gait - hit
				# The fist winds back toward the shoulder, then straightens
				# through contact while the free arm counterbalances.
				var pump := sin(angle - .33) * motion
				_parts.HandR.rotation.x = -.48 * gait - hit * 1.29 + .34 * _opening
				_parts.ElbowR.rotation.x = -.23 + .18 * pump - .68 * _opening + .38 * hit
				_parts.ElbowL.rotation.x = -.18 - .19 * pump - .37 * _opening + .24 * hit
				_parts.Chin.rotation.x = (
					.062 + .045 * sin(phase * 3.4) + .34 * _opening + .12 * flinch
				)
			var length := .69 if wolf else .44
			_paw(_parts.ForeL, 0., reach, contact, rise, motion, length)
			_paw(_parts.ForeR, .5, reach, contact, rise, motion, length)
		"archivist":
			rig.position.y = .18 + .13 * sin(phase * 2) - hit * .17
			body.rotation.x = .08 * hit + .033 * sin(phase * 1.47)
			body.rotation.z = .045 * cos(phase * 1.47)
			_parts.Orbit.rotation.y = phase * .85 + hit + effort * .38 * sin(phase * 4.)
			body.rotation.y = .21 * hit - .17 * _opening
			for i in 8:
				var a := TAU * (i + .5) / 8
				var lift := (
					.29 * sin(phase * 3. + a * 2.)
					+ .12 * cos(phase * 4. + a)
					+ (.62 + .17 * sin(a)) * hit
					- _opening * (.18 + effort * .15)
				)
				# Keep the forward pair below the open codex. The arm beside
				# the book uncoils to the side instead of through its pages.
				var spread := .066 * sin(phase * 2. + a)
				if i in [1, 2]:
					spread += (.34 if i == 1 else -.19) * (1. + .28 * hit)
					lift = clampf(lift * .47, -.23, .29)
				elif i == 0:
					lift = minf(lift, .55)
					spread += .18 * hit
				var pivot: Node3D = _parts["Arm%d" % i]
				pivot.basis = Basis(Vector3.UP, spread) * Basis(Vector3(-sin(a), 0, cos(a)), lift)
		"boss":
			# Hold a low hover, banking into a thrust after drawing back.
			rig.position.y = .153 * sin(phase * 2.8) - .2 * hit + .049 * cos(phase * 8.)
			rig.position.z -= .23 * _opening
			body.rotation.z = .069 * sin(phase * 2.8) - .126 * _travel.x * motion
			body.rotation.y = .087 * cos(phase * 2.3) * (1. - motion) - .12 * _opening
			body.rotation.x = .12 * hit + .028 * sin(phase * 2.8)
			var sweep := sin(phase * 8) * .72 + .15 * sin(phase * 16. + .5) - .25 * hit
			var lift := cos(phase * 8) * .16 + .32 * hit
			_parts.WingL.rotation = Vector3(0, sweep, -lift)
			_parts.WingR.rotation = Vector3(0, -sweep, lift)
			# Lower fans trail each stroke with more flex while enraged.
			var drag := .22 * cos(phase * 8.) + _opening * .31
			var curl := .16 * sin(phase * 8. - .45) - .27 * hit + effort * .09
			_parts.HindwingL.rotation = Vector3(curl, sweep - drag, -lift - curl)
			_parts.HindwingR.rotation = Vector3(curl, -sweep + drag, lift + curl)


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
		"lockjaw", "tollkeeper":
			var croc: bool = actor.kind == "lockjaw"
			end = Vector3(.12, 0, 1.59) if croc else Vector3(.06, .12, 2.91)
			lift = .44 if croc else 1.43
			_guardian.fall(croc, impact)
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
