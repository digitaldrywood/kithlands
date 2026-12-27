extends RefCounted

const DURATION := {"laugh": 2.15, "wave": 1.88, "bow": 1.92, "cheer": 2.25, "dance": 5.25}
const TEMPO := {"alden": 1., "mira": 1.08, "brin": .91, "rook": .96, "kest": 1.14, "fenn": .94, "vara": 1.04, "oren": .81, "sol": .85}
var action := ""
var _time := 0.
var _seat := 0.
var _settled := false
var cloth_weight := 0.
var _departure: Array[Transform3D] = []
var _elapsed := 0.
var _seated_feet: Array[Transform3D] = []
var recovery_cloth := 0.
var _start_cloth := 0.
var _laugh_face: MeshInstance3D


func start(command: String) -> bool:
	if command != "sit" and command != "stand" and not DURATION.has(command):
		return false
	if command == "stand" and action == "":
		return true
	_relax_face()
	action = command
	_time = 0.
	return true


func posing() -> bool:
	return action != "" or _seat > 0.


func leave_seat(actor) -> void:
	if _seat > 0.:
		action = ""
	else:
		clear(actor)


func interrupt(actor) -> void:
	if _seat > 0. and actor.visible and not actor.mount:
		_departure.clear()
		_elapsed = 0.
		_start_cloth = cloth_weight
		recovery_cloth = _start_cloth
		_seated_feet.clear()
		for leg in actor.bones._legs:
			_seated_feet.append(actor.bones.get_bone_global_pose(leg.foot))
		for i in actor.bones.get_bone_count():
			_departure.append(actor.bones.get_bone_pose(i))
	clear(actor)


func recover(actor, dt: float) -> void:
	if _departure.is_empty():
		return
	_elapsed += dt
	var duration := .19 if actor.jumping else .26
	if actor.mount or not actor.visible or _elapsed >= duration or posing():
		_departure.clear()
		_seated_feet.clear()
		recovery_cloth = 0.
		if not _settled:
			drape(actor, 0.)
		return
	var weight := smoothstep(0., duration, _elapsed)
	var b = actor.bones
	var feet: Array[Transform3D] = []
	for i in _seated_feet.size():
		var leg: Dictionary = b._legs[i]
		feet.append(_seated_feet[i].interpolate_with(b.get_bone_global_pose(leg.foot), weight))
	for i in _departure.size():
		var target: Transform3D = b.get_bone_pose(i)
		b.set_bone_pose(i, _departure[i].interpolate_with(target, weight))
	for i in feet.size():
		var leg: Dictionary = b._legs[i]
		var foot := feet[i]
		if b.footing.is_valid() and actor._loss < .08:
			var lift := 0.
			var world: Transform3D = actor.rig.global_transform * foot
			for point: Vector3 in world * leg.tread:
				var ground: float = actor.position.y + b.footing.call(point)
				lift = maxf(lift, ground - point.y + .002)
			foot.origin.y += lift / actor.rig.scale.y
		b._anchor(leg, foot.origin, b.get_bone_pose(b._ids.Traveler), i, 0.)
		var shin: Basis = b.get_bone_global_pose(leg.shin).basis
		b.set_bone_pose_rotation(leg.foot, (shin.inverse() * foot.basis).orthonormalized().get_rotation_quaternion())
	recovery_cloth = _start_cloth * (1. - weight)
	drape(actor, recovery_cloth)


func _relax_face() -> void:
	if is_instance_valid(_laugh_face):
		_laugh_face.set_blend_shape_value(4, 0.)
		_laugh_face.set_blend_shape_value(5, 0.)
	_laugh_face = null


func clear(actor) -> void:
	_relax_face()
	if _settled:
		if recovery_cloth > 0.:
			_settled = false
			cloth_weight = 0.
		else:
			_cloth(actor, 0.)
	_seat = 0.
	action = ""


func advance(actor, dt: float) -> void:
	var tempo: float = TEMPO.get(actor.kind, 1.)
	if _seat > 0. or action == "sit":
		var transition := .34 if action == "" else .68
		_seat = move_toward(_seat, float(action == "sit"), dt * tempo / transition)
		var sit := smoothstep(0., 1., _seat)
		_cloth(actor, sit)
		if sit > 0.:
			_pose(actor, "sit", sit)
			return
	if action == "stand" or action == "":
		clear(actor)
		return
	_time += dt * tempo
	var duration: float = DURATION[action]
	if _time >= duration:
		clear(actor)
		return
	var weight := smoothstep(0., .36, _time) * smoothstep(0., .44, duration - _time)
	if action == "bow" or _settled:
		_cloth(actor, weight if action == "bow" else 0.)
	_pose(actor, action, weight)


func _cloth(actor, weight: float) -> void:
	_settled = weight > 0.
	cloth_weight = weight
	drape(actor, weight)


func drape(actor, weight: float) -> void:
	var slope: Basis = actor.shadow.basis
	var up: Vector3 = actor.global_basis * Vector3(-slope.x.y, 1., -slope.z.y).normalized()
	var deck: float = actor.ground.sample(actor.position) if actor.ground else 0.
	var plane := Vector4(up.x, up.y, up.z, -up.dot(actor.global_position + Vector3.UP * deck))
	actor._drape.settle(plane, weight, actor._footprint_grade, deck)
	actor.attire._hem.settle(plane, weight, actor._footprint_grade, deck)


func _rotate(bones: Skeleton3D, id: int, pose: Vector3, weight: float) -> void:
	var rest := bones.get_bone_pose_rotation(id)
	bones.set_bone_pose_rotation(id, rest.slerp(Quaternion.from_euler(pose), weight))


func _pose(actor, command: String, weight: float) -> void:
	var b = actor.bones
	var ids: Dictionary = b._ids
	var ease := .28 if actor.reduced_windup else 1.
	var beat := sin(_time * TAU * 1.1)
	var pulse := pow(.5 + .5 * sin(_time * 16.), 2.)
	var breadth: float = .15 + .10 * b._heft
	var torso := Vector3.ZERO
	var head := Vector3.ZERO
	var shift := Vector3.ZERO
	var upper := Vector3(-.09, -.32, breadth)
	var left := upper
	var right := upper
	var swivel := 0.
	match command:
		"sit":
			torso.x = .13 + sin(actor.phase * 1.67) * .018 * ease
			head.x = -.08
			right = Vector3(-.75, -.54, breadth)
			left = Vector3(-.57, -.74, breadth)
		"laugh":
			var chuckle := (pulse - .5) * ease
			torso = Vector3(.09 + .26 * chuckle, .08 * beat * ease, -.064)
			head.x = -.16 + .23 * chuckle
			right = Vector3(-.56, -1.23 - .3 * chuckle, .10)
			left = Vector3(-.28, -.62, breadth + .17 * pulse * ease)
			swivel = -.83
			if b._eyes and b._eyes.get_blend_shape_count() > 5:
				_laugh_face = b._eyes
				var squint := weight * (.38 + .40 * pulse * ease)
				_laugh_face.set_blend_shape_value(0, maxf(_laugh_face.get_blend_shape_value(0), squint))
				_laugh_face.set_blend_shape_value(4, weight * (.78 + .17 * pulse))
				_laugh_face.set_blend_shape_value(5, weight * (.18 + .80 * pulse) * (.65 + .35 * ease))
		"wave":
			torso.y = -.18
			head = Vector3(.05, .19, .13)
			right = Vector3(-1.49, -.99, .68 + .38 * sin(_time * 12.) * ease)
		"bow":
			torso.x = .32 + .29 * ease
			head.x = .35
			right = Vector3(-.32, -1.38, .05)
			left = Vector3(.47, -.27, breadth)
			swivel = -.91
			shift.z = -.11
		"cheer":
			torso.x = -.10
			head.x = -.20
			var lift := .26 * beat * ease
			right = Vector3(-2.56 - lift, -.29, .51)
			left = Vector3(-2.44 - lift, -.36, .62)
			shift.y = -.062 * (1. - beat) * ease
		"dance":
			var sway := beat * ease
			torso = Vector3(.06, .32 * sway, -.19 * sway)
			head = Vector3(.14 * cos(_time * 13.8) * ease, -.23 * sway, .12 * sway)
			right = Vector3(-1.24 - sway, -.7, .65 + .37 * sway)
			left = Vector3(-1.24 + sway, -.7, .65 - .37 * sway)
			shift = Vector3(.113 * sway, -.036 - .067 * absf(sway), 0.)
	_rotate(b, ids.Cowl, head, weight)
	_rotate(b, ids.GloveR, Vector3(right.x, swivel, right.z), weight)
	_rotate(b, ids.GloveL, Vector3(left.x, 0., -left.z), weight)
	_rotate(b, ids.WristR, Vector3(right.y, 0., 0.), weight)
	_rotate(b, ids.WristL, Vector3(left.y, 0., 0.), weight)
	var base: Transform3D = b.get_bone_pose(ids.Traveler)
	var pivot: Vector3 = b._swimmer._tail if b._swimmer else Vector3.UP * b._hip
	var hip := base * pivot
	var turn := base.basis.slerp(Basis.from_euler(torso), weight)
	if b._swimmer:
		var tail: Basis = base.basis * b.get_bone_pose(ids.Tail).basis
		var curl := .81 if command == "sit" else .08 * beat * ease
		var trail := Basis.from_euler(Vector3(curl, -.59, 0.))
		tail = tail.orthonormalized().slerp(trail, weight if command == "sit" else weight * .35)
		b.set_bone_pose_rotation(ids.Tail, (turn.inverse() * tail).get_rotation_quaternion())
		var tip: Quaternion = b.get_bone_pose_rotation(ids.Fluke)
		var joint: Transform3D = actor.rig.global_transform * Transform3D(tail, hip)
		var gap: float = b._swimmer._clearance(b.footing, joint, tip, 0.)
		shift.y = (.056 - gap) / actor.rig.scale.y
	elif command == "sit":
		shift.z = -.27
		shift.y = .213 + _floor(actor, hip + shift) - hip.y
	var pose := Transform3D(turn, hip + shift * weight - turn * pivot)
	for i in b._legs.size():
		var leg: Dictionary = b._legs[i]
		var ankle: Vector3 = b.get_bone_global_pose(leg.foot).origin
		if command == "sit":
			ankle.z += (.39 if i == 0 else .28) * weight
			ankle.x += (-.09 if i == 0 else .09) * weight
			if b.footing.is_valid():
				ankle.y += b._surface(leg, actor.rig.to_global(ankle), i) - leg.floor
		b._anchor(leg, ankle, pose, i, 0.)
	b.set_bone_pose(ids.Traveler, pose)


func _floor(actor, at: Vector3) -> float:
	if not actor.bones.footing.is_valid():
		return 0.
	return actor.bones.footing.call(actor.rig.to_global(at)) / actor.rig.scale.y
