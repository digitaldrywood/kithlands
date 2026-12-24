extends Node3D
## Cosmetic court animals. Patrol a short verge inside the plaza, stop to
## forage and scatter when the leader gets close. They never block a route.
const Motion := preload("res://field_creature_motion.gd")
const KIT := preload("res://assets/hedgerow.glb")
const SHADOW := preload("res://contact.gdshader")
const CRAB_STRIDE := .22
const FOX_STRIDE := .81
const NEWT_STRIDE := .25
const SIDES := ["L", "R"]
var elevation: Callable
var trails: Array[Dictionary] = []
var _center_height := .0
var _crouch := 0.
var _crab_tips := {}
var _den: Node3D
var _markings := preload("res://field_markings.gd").new("almanac")
var _shadow := ShaderMaterial.new()


func _ready() -> void:
	_shadow.shader = SHADOW
	_den = KIT.instantiate()
	add_child(_den)
	_den.hide()
	for part: MeshInstance3D in _den.find_children("*", "MeshInstance3D", true, false):
		for i in part.mesh.get_surface_count():
			var surface := part.mesh.surface_get_material(i) as StandardMaterial3D
			if surface:
				surface.vertex_color_use_as_albedo = true


func populate(id: String, plaza: Vector2, species := "") -> void:
	if species.is_empty():
		species = "Hare"
		if id in ["fenn", "sol"]:
			species = "Crab"
		elif id in ["rook", "brin", "oren"]:
			species = "Newt"
	var seed := absf(plaza.x * .373 + plaza.y)
	var root := Node3D.new()
	add_child(root)
	var body := _den.get_node(species).duplicate() as MeshInstance3D
	root.add_child(body)
	_markings.attach(body, id, species)
	preload("res://field_hide.gd").apply(
		root, "snowfox" if id == "vara" and species == "Fox" else species.to_lower(), ""
	)
	var shadow := MeshInstance3D.new()
	shadow.mesh = PlaneMesh.new()
	shadow.mesh.size = Vector2(.71, .88)
	shadow.position.y = .017
	shadow.material_override = _shadow
	shadow.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	root.add_child(shadow)
	var home := Vector3(plaza.x, 0., plaza.y + 2.77)
	root.position = home
	root.visible = false
	var radius := 1.21 if species == "Hare" else 1.09
	trails.append(
		{
			"id": id,
			"root": root,
			"species": species,
			"home": home,
			"seed": seed,
			"span": radius,
			"body": body,
			"rest": body.transform,
			"u": 0.,
			"goal": 1.,
			"wait": fmod(seed, 2.),
			"alert": 0.,
			"gait": seed,
			"pace": 0.
		}
	)


func follow(point: Vector3, clock: float, report: Dictionary = {}) -> void:
	_advance(point, clock, report, minf(.09, get_process_delta_time()))


func _advance(point: Vector3, clock: float, report: Dictionary, dt: float) -> void:
	for animal in trails:
		var root: Node3D = animal.root
		var gap := point - root.position
		root.visible = gap.length_squared() < 248.
		if not root.visible:
			continue
		var t: float = clock + animal.seed
		var active: bool = report.get("present", false) or animal.alert > 0.
		var resting: bool = (
			not active
			and (
				report.get("weather") in ["Snow", "Rain"]
				or (report.get("watch", 1) == 3 and animal.species == "Hare")
			)
		)
		animal.wait -= dt * (.27 if resting else 1.)
		animal.alert = maxf(0., animal.alert - dt)
		if gap.length_squared() < 3.6:
			var away := -1. if gap.x > 0. else 1.
			var launching: bool = animal.species == "Hare" and not animal.get("hop") and animal.wait <= 0.
			var blocked := gap.x * float(animal.goal) > (.08 if launching else .26)
			if animal.alert == 0. or blocked or is_equal_approx(animal.u, animal.goal):
				animal.goal = away
				animal.alert = 1.61
				animal.wait = .45 if is_equal_approx(animal.u, away) else 0.
				resting = false
		if animal.wait <= 0. and not animal.get("hop") and is_equal_approx(animal.u, animal.goal):
			animal.goal = -animal.goal
		if animal.species == "Hare":
			_hare_hop(animal, dt, t, resting)
			continue
		var speed := .73
		if animal.alert > 0.:
			speed *= 1.8
		elif resting:
			speed *= .56
		var old: float = animal.u
		# Take short adjustment steps before sprinting back along the verge.
		# Prevent backwards skating while reversing an escape route.
		var yaw := 0.
		if animal.species != "Crab":
			yaw = atan2(animal.span, 1.13 * cos(old * PI)) + (PI if animal.goal < 0. else 0.)
		var facing: float = animal.get("yaw", yaw)
		var turn_rate := 14. if animal.alert > 0. else 8.
		if animal.species == "Fox":
			turn_rate = 4.5 if animal.alert > 0. else 3.4
		if animal.species == "Newt":
			turn_rate = 3.8 if animal.alert > 0. else 2.8
			speed *= .78
		var next := rotate_toward(facing, yaw, dt * turn_rate)
		if animal.species == "Newt" and dt > 0.:
			var target_rate := clampf(angle_difference(facing, yaw) * minf(17., 1. / dt), -turn_rate, turn_rate)
			var rate := move_toward(animal.get("pivot_rate", 0.), target_rate, 64. * dt)
			animal.pivot_rate = rate
			next = facing + rate * dt
		var turn := angle_difference(facing, next)
		var pivot := absf(turn)
		if animal.species == "Fox" or animal.species == "Newt":
			var lag := .12 if animal.species == "Fox" else .085
			animal.tail = Motion.tail_turn(animal.get("tail", Vector2.ZERO), turn, dt, lag)
		if animal.species != "Crab":
			speed *= maxf(0., cos(yaw - next))
		if animal.species == "Newt":
			speed = minf(speed, animal.get("speed", 0.) + 5. * dt)
			animal.speed = speed if animal.wait <= 0. else 0.
		animal.yaw = next
		root.rotation = Vector3(0., next, 0.)
		if animal.wait <= 0.:
			animal.u = move_toward(old, animal.goal, speed * dt / animal.span)
		var u: float = animal.u
		var moving := not is_equal_approx(u, old)
		if moving and is_equal_approx(u, animal.goal):
			animal.wait = (1.48 if active else 2.55) + sin(t)
		root.position = animal.home + Vector3(u * animal.span, 0., .36 * sin(u * PI))
		if elevation.is_valid():
			root.position.y += elevation.call(root.position)
		# A complete step covers a fixed path distance, even at a sprint.
		var stride_length: float = {"Crab": CRAB_STRIDE, "Fox": FOX_STRIDE, "Newt": NEWT_STRIDE}[
			animal.species
		]
		var path := Vector3((u - old) * animal.span, 0., .36 * (sin(u * PI) - sin(old * PI)))
		if moving and elevation.is_valid():
			path.y = root.position.y - animal.home.y - elevation.call(root.position - path)
		var stride := path.x if animal.species == "Crab" else path.length()
		if animal.species == "Fox":
			stride += pivot * .39
			if stride > .0001:
				if animal.pace == 0.:
					animal.gait = TAU * .205
				var blend := 1. if animal.pace == 0. else 1. - exp(-dt * 21.)
				animal.arc = lerpf(animal.get("arc", 0.), turn / stride, blend)
				animal.run = animal.get("run", Vector3.ZERO).lerp(path / stride, blend)
		elif animal.species == "Newt":
			stride += pivot * .29
		animal.gait = fposmod(animal.gait + stride * TAU / stride_length, TAU)
		_pose(animal, t, absf(stride) > .00001, dt)
		if animal.body.has_node("FieldMark"):
			_markings.display(animal, t, report.get("present", false))


func _hare_support(a: Dictionary, u: float, yaw: float) -> Transform3D:
	var p: Vector3 = a.home + Vector3(u * a.span, 0., .36 * sin(u * PI))
	p.y += elevation.call(p)
	return Transform3D(_ground_basis(p, Basis(Vector3.UP, yaw).z, .172), p)


func _landing_roughness(a: Dictionary, u: float) -> float:
	var p: Vector3 = a.home + Vector3(u * a.span, 0., .36 * sin(u * PI))
	var center := float(elevation.call(p))
	var error := 0.
	for axis in [Vector3.RIGHT, Vector3.BACK]:
		var offset: Vector3 = axis * .23
		var midpoint := .5 * (float(elevation.call(p + offset)) + float(elevation.call(p - offset)))
		error = maxf(error, absf(center - midpoint))
	return error


func _hare_hop(a: Dictionary, dt: float, t: float, resting: bool) -> void:
	var root: Node3D = a.root
	if not a.has("yaw"):
		a.yaw = atan2(a.span, 1.13 * cos(a.u * PI)) + (PI if a.goal < 0. else 0.)
	var hop: Dictionary = a.get("hop", {})
	if hop.is_empty() and a.wait <= 0.:
		var urgent: bool = a.alert > 0.
		var stride := .9 if urgent else (.44 if resting else .64)
		var duration := .47 if urgent else (.78 if resting else .62)
		var remaining: float = absf(a.goal - a.u) * a.span
		var count := maxi(1, ceili(remaining / stride) if urgent else roundi(remaining / stride))
		var landing := lerpf(a.u, a.goal, 1. / count)
		if urgent and count > 1 and elevation.is_valid() and remaining / (count - 1) <= 1.25:
			var roughness := _landing_roughness(a, landing)
			if roughness > .007:
				var farther := lerpf(a.u, a.goal, 1. / (count - 1))
				if _landing_roughness(a, farther) < roughness:
					landing = farther
		var yaw := atan2(a.span, 1.13 * cos(a.u * PI)) + (PI if a.goal < 0. else 0.)
		var facing: float = a.yaw
		var turn := absf(angle_difference(facing, yaw)) > 1.7
		if turn:
			landing = a.u
			duration = .35
		var end_yaw := atan2(a.span, 1.13 * cos(landing * PI)) + (PI if a.goal < 0. else 0.)
		var air := .22 if turn else (.36 if urgent else (.29 if resting else .34))
		hop = {"from": a.u, "to": landing, "start": facing, "end": end_yaw,
			"elapsed": 0., "duration": duration, "air": air}
		if elevation.is_valid():
			hop.takeoff = _hare_support(a, a.u, facing)
			hop.landing = _hare_support(a, landing, end_yaw)
		a.hop = hop
		a.extension = minf(1., (air / .34) ** 2)
	if not hop.is_empty():
		hop.elapsed = minf(hop.duration, hop.elapsed + dt)
		var contact: float = (hop.duration - hop.air) * .5
		var phase := clampf((hop.elapsed - contact) / hop.air, 0., 1.)
		var travel := lerpf(phase, smoothstep(0., 1., phase), .08)
		a.u = lerpf(hop.from, hop.to, travel)
		a.yaw = lerp_angle(hop.start, hop.end, smoothstep(0., 1., phase))
		a.gait = TAU * phase
		a.rise = 4.905 * hop.air * hop.air * phase * (1. - phase)
		var plant := minf(hop.elapsed, hop.duration - hop.elapsed) / contact
		a.compress = .032 * sin(PI * minf(1., plant))
		if hop.elapsed >= hop.duration:
			a.hop = {}
			if is_equal_approx(a.u, a.goal):
				a.wait = (1.48 if a.alert > 0. else 2.55) + sin(t)
	root.rotation = Vector3(0., a.yaw, 0.)
	root.position = a.home + Vector3(a.u * a.span, 0., .36 * sin(a.u * PI))
	if elevation.is_valid():
		root.position.y += elevation.call(root.position)
	var body: Node3D = a.body
	body.transform = a.rest
	_pose(a, t, not hop.is_empty(), dt)
	if hop.has("takeoff") and a.rise > 0.:
		var phase: float = a.gait / TAU
		var start: Transform3D = hop.takeoff
		var end: Transform3D = hop.landing
		var up := start.basis.y.slerp(end.basis.y, smoothstep(0., 1., phase))
		var forward := Basis(Vector3.UP, a.yaw).z
		forward.y = -forward.dot(up) / up.y
		forward = forward.normalized()
		var flight := Transform3D(Basis(up.cross(forward), up, forward), root.position)
		flight.origin.y = lerpf(start.origin.y, end.origin.y, phase) + a.rise
		body.position.y -= a.rise
		body.transform = root.transform.affine_inverse() * flight * body.transform


func _ground_basis(p: Vector3, z: Vector3, span: float) -> Basis:
	var x := Vector3.UP.cross(z)
	_center_height = elevation.call(p)
	var front: float = elevation.call(p + z * span)
	var rear: float = elevation.call(p - z * span)
	_crouch = clampf(_center_height - (front + rear) * .5, 0., .035)
	z.y = (front - rear) / (2. * span)
	x.y = (elevation.call(p + x * .14) - elevation.call(p - x * .14)) / .28
	var up := z.cross(x).normalized()
	return Basis(up.cross(z).normalized(), up, z.normalized())


func _pose(a: Dictionary, t: float, moving: bool, dt: float) -> void:
	# Small animals follow a local plane spanning both pairs of feet.
	# Keep the heading horizontal in plan view and avoid shearing the limbs.
	var crouch := 0.
	if elevation.is_valid():
		var root: Node3D = a.root
		var z := root.basis.z.slide(Vector3.UP).normalized()
		root.basis = _ground_basis(root.position, z, .286 if a.species == "Fox" else .172)
		crouch = _crouch
	var body: Node3D = a.body
	var pace := move_toward(float(a.pace), 1. if moving else 0., dt * 8.)
	a.pace = pace
	var stride := sin(a.gait) * pace
	var twitch := sin(t * 2.1)
	var trail: Vector2 = a.get("tail", Vector2.ZERO)
	match a.species:
		"Fox":
			var resting: bool = not moving and a.alert <= 0.
			a.forage = move_toward(float(a.get("forage", 0.)), float(resting), dt * (4. if resting else 6.))
			var attention := smoothstep(0., 1., float(a.forage))
			var digging := smoothstep(.14, .71, twitch) * attention
			body.position.y = .396 - .017 * absf(stride) - .036 * digging - crouch
			body.rotation.x = .03 * stride + .22 * digging
			var muzzle: Node3D = body.get_node("FoxHead")
			muzzle.rotation.x = .79 * digging + .07 * sin(t * 12.) - .19 * minf(1., a.alert) * (1. - attention)
			muzzle.rotation.y = .34 * sin(t * 1.6) * attention
			var tail: Node3D = body.get_node("Brush")
			tail.rotation.y = .42 * sin(t * 3.4) + .13 * stride + trail.y
			tail.rotation.x = .18 + .21 * digging + .09 * sin(t * 2.7)
			for side in SIDES:
				var parity := 1. if side == "L" else -1.
				muzzle.get_node("BrushEar" + side).rotation.z = (
					parity * (.06 + .4 * maxf(0., sin(t * 3.1 + parity)) ** 9)
				)
				var phase := fposmod(a.gait / TAU + (.5 if side == "L" else 0.), 1.)
				_pad(a, "Front", side, phase, pace, digging, t, moving)
				_pad(a, "Hind", side, fposmod(phase + .5, 1.), pace, digging, t, moving)
		"Hare":
			var phase: float = a.gait / TAU if moving else 0.
			var extension: float = a.get("extension", 1.)
			var leap := sin(phase * PI) * extension
			var compress: float = a.get("compress", 0.)
			body.position.y = .22 + a.get("rise", 0.) - compress
			body.rotation.x = -.18 * sin(phase * TAU) * extension
			var head: Node3D = body.get_node("HareHead")
			var nibble := .67 * smoothstep(-.32, .66, twitch) + .051 * sin(t * 21.)
			head.rotation.x = lerpf(nibble, .11 - body.rotation.x * .48, pace)
			head.rotation.y = .24 * sin(t * 1.3) * (1. - pace)
			for side in SIDES:
				var front: Node3D = body.get_node("HareFront" + side)
				var back: Node3D = body.get_node("HareBack" + side)
				front.position.y = -.008 + compress
				back.position.y = .028 + compress
				front.rotation.x = leap * (.57 - 1.16 * smoothstep(.24, .76, phase))
				back.rotation.x = leap * (.93 - 1.42 * smoothstep(.34, .82, phase))
				var ear: Node3D = head.get_node("Ear" + side)
				ear.rotation.x = (
					-.75 * leap + .12 * sin(phase * TAU)
					- .23 * maxf(0., sin(t * 6. + (1.3 if side == "L" else 0.))) ** 5
				)
		"Crab":
			body.rotation.y = .051 * stride
			for side in SIDES:
				var sign_x := 1. if side == "L" else -1.
				for i in 4:
					var diagonal: bool = (i % 2 == 0) == (side == "L")
					var phase := fposmod(a.gait / TAU + (.5 if diagonal else 0.), 1.)
					_crab_step(a, body.get_node("Crab" + side + str(i)), phase, pace)
				body.get_node("Pinch" + side).rotation.x = -.33 - .26 * sin(t * 2.4 + sign_x)
		"Newt":
			body.rotation.y = .075 * stride
			body.get_node("NewtHead").rotation.y = -.26 * stride + .16 * twitch
			body.get_node("NewtTail").rotation.y = -.36 * stride + .28 * sin(t * 3.1) + trail.y
			for side in SIDES:
				var phase := fposmod(a.gait / TAU + (.5 if side == "L" else 0.), 1.)
				_newt_step(a, "Fore" + side, phase, moving, dt)
				_newt_step(a, "Rear" + side, fposmod(phase + .5, 1.), moving, dt)


func _crab_step(a: Dictionary, leg: Node3D, phase: float, pace: float) -> void:
	var swing := clampf(phase * 2. - 1., 0., 1.)
	var reach := CRAB_STRIDE * pace * (.25 - phase + smoothstep(0., 1., swing))
	var at: float = a.u + reach / a.span
	var shin := leg.get_child(0) as MeshInstance3D
	if not _crab_tips.has(shin.mesh):
		var lowest := Vector3.UP
		for point in shin.mesh.get_faces():
			if point.y < lowest.y:
				lowest = point
		_crab_tips[shin.mesh] = lowest
	var toe: Vector3 = _crab_tips[shin.mesh]
	var rest: Vector3 = a.body.position + leg.position + shin.position + toe
	rest.y = 0.
	var base: Transform3D = a.root.transform
	var contact := base * rest + Vector3(reach, 0., .36 * (sin(at * PI) - sin(a.u * PI)))
	if elevation.is_valid():
		contact.y = a.home.y + elevation.call(contact)
	contact.y += .002 + .047 * sin(PI * swing) ** 2 * pace
	var offset: Vector3 = a.body.transform.affine_inverse() * (base.affine_inverse() * contact) - leg.position
	_fold_leg(leg, shin, toe, offset)


func _newt_step(a: Dictionary, joint: String, phase: float, moving: bool, dt: float) -> void:
	var upper: Node3D = a.body.get_node("Newt" + joint)
	var shin: Node3D = upper.get_node("NewtShin" + joint)
	var pad: Node3D = shin.get_node("NewtPad" + joint)
	var base: Transform3D = a.root.transform
	var rest := upper.position + shin.position + pad.position
	rest.y = .024
	rest.z -= .022
	rest.x *= .95
	var center := base * rest
	var state: Dictionary = a.get(joint, {})
	if state.is_empty():
		state = {"anchor": center, "last": center, "beat": a.gait, "lift": 0., "sole": base.basis}
		a[joint] = state
	var advance := fposmod(a.gait - float(state.beat), TAU) * NEWT_STRIDE / TAU
	var delta: Vector3 = center - state.last
	state.last = center
	state.beat = a.gait
	var target: Vector3 = state.anchor
	var sole: Basis = state.sole
	if phase > .5 and moving:
		var swing := 2. * phase - 1.
		var ahead := delta.limit_length(advance) * ((1.25 - phase) * NEWT_STRIDE / maxf(.0001, advance))
		target = target.lerp(center + ahead, smoothstep(0., 1., swing))
		state.lift = .044 * sin(PI * swing) ** 2
		sole = sole.slerp(base.basis, smoothstep(0., 1., swing))
		state.landing = target
		state.heading = sole
	elif state.has("landing"):
		state.anchor = state.landing
		state.sole = state.heading
		sole = state.sole
		state.erase("landing")
		target = state.anchor
	if not moving:
		state.lift = move_toward(state.lift, 0., dt * .48)
	elif phase <= .5:
		state.lift = 0.
	if elevation.is_valid():
		var sole_point := sole * Vector3(.034 * signf(rest.x), -.024, .067)
		target.y = a.home.y + elevation.call(target + sole_point) - sole_point.y
	target.y += state.lift
	var offset: Vector3 = a.body.transform.affine_inverse() * (base.affine_inverse() * target) - upper.position
	_fold_leg(upper, shin, pad.position, offset)
	pad.basis = (base.basis * a.body.basis * upper.basis * shin.basis).inverse() * sole


func _fold_leg(upper: Node3D, shin: Node3D, tip: Vector3, offset: Vector3, pole := Vector3.ZERO) -> void:
	var first := shin.position.length()
	var second := tip.length()
	var reach := clampf(offset.length(), absf(first - second) + .0001, first + second - .0001)
	var along := (first * first - second * second + reach * reach) / (2. * reach)
	var axis := offset.normalized()
	var bend := (shin.position if pole == Vector3.ZERO else pole).slide(axis).normalized()
	var elbow := axis * along + bend * sqrt(maxf(0., first * first - along * along))
	upper.basis = Basis(Quaternion(shin.position.normalized(), elbow.normalized()))
	var lower := upper.basis.inverse() * (axis * reach - elbow)
	shin.basis = Basis(Quaternion(tip.normalized(), lower.normalized()))


# The opposite fore and hind paw support the body together. Stance travel
# cancels translation along the trail. A folded shin carries the toes back
# to the front, independent of the shoulder dip or the angle of the spine.
func _pad(
	a: Dictionary, end: String, side: String, phase: float, pace: float, digging: float, t: float, moving: bool
) -> void:
	var body: Node3D = a.body
	var upper := body.get_node("Fox" + end + side) as Node3D
	var shin := upper.get_node(end + "Shin" + side) as Node3D
	var paw := shin.get_node(end + "Paw" + side) as Node3D
	var swing := clampf((phase - .41) / .59, 0., 1.)
	var reach := FOX_STRIDE * pace * (.205 - phase + (1. if swing > 0. else 0.))
	var lift := sin(PI * swing) * .085 * pace
	var base: Transform3D = a.root.transform
	var rest := Vector3(upper.position.x, 0., upper.position.z)
	var turn: float = a.get("arc", 0.) * reach
	var step: Vector3 = a.get("run", base.basis.z) * reach
	var center := base.origin + (base.basis * rest).rotated(Vector3.UP, turn) + step
	var key := end + side
	var heading := base.basis.rotated(Vector3.UP, turn)
	if not a.has(key):
		a[key] = {}
	var state: Dictionary = a[key]
	var raised := swing > 0. and pace > 0.
	if state.is_empty() or (state.air and not raised):
		state.anchor = center
		state.heading = heading
	state.air = raised
	var weight := smoothstep(0., 1., swing)
	var target: Vector3 = state.anchor.lerp(center, weight)
	var sole: Basis = state.heading.slerp(heading, weight)
	if not moving and swing > 0.:
		target = (base * rest).lerp(target, pace)
		sole = base.basis.slerp(sole, pace)
	if end == "Front":
		var scratch := t * 9. + (.0 if side == "L" else PI)
		target += base.basis.z * digging * (.052 + .061 * cos(scratch))
		lift += digging * .054 * maxf(0., sin(scratch))
	if elevation.is_valid():
		target.y = elevation.call(target)
	target += sole.y * .058 + Vector3.UP * lift
	var offset: Vector3 = body.transform.affine_inverse() * (base.affine_inverse() * target) - upper.position
	_fold_leg(upper, shin, paw.position, offset, Vector3.FORWARD if end == "Front" else Vector3.BACK)
	paw.basis = (base.basis * body.basis * upper.basis * shin.basis).inverse() * sole * Basis(Vector3.RIGHT, .32 * sin(TAU * swing) * pace)


func unload(id: String) -> void:
	for i in range(trails.size() - 1, -1, -1):
		if trails[i].id == id:
			trails[i].root.queue_free()
			trails.remove_at(i)
