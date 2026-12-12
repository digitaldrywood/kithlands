extends Node3D
## Cosmetic court animals. Patrol a short verge inside the plaza, stop to
## forage and scatter when the leader gets close. They never block a route.
const KIT := preload("res://assets/hedgerow.glb")
const SHADOW := preload("res://contact.gdshader")
const FOX_STRIDE := .81
const SIDES := ["L", "R"]
var elevation: Callable
var trails: Array[Dictionary] = []
var _center_height := .0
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
	var home := Vector3(plaza.x, .046, plaza.y + 2.77)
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
			"u": 0.,
			"goal": 1.,
			"wait": fmod(seed, 2.),
			"alert": 0.,
			"gait": seed,
			"pace": 0.
		}
	)


func follow(point: Vector3, clock: float, report: Dictionary = {}) -> void:
	var dt := minf(.09, get_process_delta_time())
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
		if gap.length_squared() < 3.6 and animal.alert == 0.:
			animal.goal = -1. if gap.x > 0 else 1.
			animal.alert = 1.61
			animal.wait = 0.
			resting = false
		if animal.wait <= 0. and is_equal_approx(animal.u, animal.goal):
			animal.goal = -animal.goal
		var speed := 1.03 if animal.species == "Hare" else .73
		if animal.alert > 0.:
			speed *= 1.8
		elif resting:
			speed *= .56
		var old: float = animal.u
		# Take short adjustment steps before sprinting back along the verge.
		# Prevent backwards skating while reversing an escape route.
		var yaw := .42 * sin(t * .47)
		if animal.species != "Crab":
			yaw = atan2(animal.span, 1.13 * cos(old * PI)) + (PI if animal.goal < 0. else 0.)
		var facing: float = animal.get("yaw", yaw)
		var next := rotate_toward(facing, yaw, dt * (14. if animal.alert > 0. else 8.))
		var pivot := absf(angle_difference(facing, next))
		if animal.species != "Crab":
			speed *= maxf(0., cos(yaw - next))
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
		var stride_length: float = {"Hare": .64, "Crab": .41, "Fox": FOX_STRIDE, "Newt": .39}[
			animal.species
		]
		var path := Vector3((u - old) * animal.span, 0., .36 * (sin(u * PI) - sin(old * PI)))
		if moving and elevation.is_valid():
			path.y = root.position.y - animal.home.y - elevation.call(root.position - path)
		var stride := path.length()
		if animal.species == "Fox":
			stride = maxf(stride, pivot * .22)
		animal.gait = fposmod(animal.gait + stride * TAU / stride_length, TAU)
		_pose(animal, t, stride > .00001, dt)
		if animal.body.has_node("FieldMark"):
			_markings.display(animal, t, report.get("present", false))


func _pose(a: Dictionary, t: float, moving: bool, dt: float) -> void:
	# Small animals follow a local plane spanning both pairs of feet.
	# Keep the heading horizontal in plan view and avoid shearing the limbs.
	if elevation.is_valid():
		var root: Node3D = a.root
		var z := root.basis.z.slide(Vector3.UP).normalized()
		var x := Vector3.UP.cross(z)
		var p := root.position
		_center_height = elevation.call(p)
		var span := .286 if a.species == "Fox" else .172
		z.y = (elevation.call(p + z * span) - elevation.call(p - z * span)) / (2. * span)
		x.y = (elevation.call(p + x * .14) - elevation.call(p - x * .14)) / .28
		var up := z.cross(x).normalized()
		root.basis = Basis(up.cross(z).normalized(), up, z.normalized())
	var body: Node3D = a.body
	var pace := move_toward(float(a.pace), 1. if moving else 0., dt * 8.)
	a.pace = pace
	var stride := sin(a.gait) * pace
	var recovery := cos(a.gait) * pace
	var twitch := sin(t * 2.1)
	match a.species:
		"Fox":
			var digging := smoothstep(.14, .71, twitch) if not moving and a.alert <= 0. else 0.
			body.position.y = .396 - .017 * absf(stride) - .036 * digging
			body.rotation.x = .03 * stride + .22 * digging
			var muzzle: Node3D = body.get_node("FoxHead")
			muzzle.rotation.x = .79 * digging + .07 * sin(t * 12.) - .19 * minf(1., a.alert)
			muzzle.rotation.y = .34 * sin(t * 1.6) if not moving else 0.
			var tail: Node3D = body.get_node("Brush")
			tail.rotation.y = .42 * sin(t * 3.4) + .13 * stride
			tail.rotation.x = .18 + .21 * digging + .09 * sin(t * 2.7)
			for side in SIDES:
				var parity := 1. if side == "L" else -1.
				muzzle.get_node("BrushEar" + side).rotation.z = (
					parity * (.06 + .4 * maxf(0., sin(t * 3.1 + parity)) ** 9)
				)
				var phase := fposmod(a.gait / TAU + (.5 if side == "L" else 0.), 1.)
				_pad(body, "Front", side, phase, pace, digging, t)
				_pad(body, "Hind", side, fposmod(phase + .5, 1.), pace, digging, t)
		"Hare":
			# Hind feet push first and fold underneath before the forefeet catch.
			var leap := maxf(0., stride)
			var gather := maxf(0., -stride)
			body.position.y = .22 + leap * .217 - gather * .024
			body.rotation.x = -.43 * recovery * leap + .06 * gather
			var head: Node3D = body.get_node("HareHead")
			head.rotation.x = (
				.11 if moving else .67 * smoothstep(-.32, .66, twitch) + .051 * sin(t * 21.)
			)
			head.rotation.y = .24 * sin(t * 1.3) if not moving else 0.
			for side in SIDES:
				body.get_node("HareFront" + side).rotation.x = (
					leap * (recovery - .14) + .14 * gather
				)
				body.get_node("HareBack" + side).rotation.x = leap * (recovery + .35) - .27 * gather
				var ear: Node3D = head.get_node("Ear" + side)
				ear.rotation.x = (
					-.81 * leap
					- .18 * recovery
					- .23 * maxf(0., sin(t * 6. + (1.3 if side == "L" else 0.))) ** 5
				)
		"Crab":
			body.rotation.y = .051 * stride
			for side in SIDES:
				var sign_x := 1. if side == "L" else -1.
				for i in 2:
					var lift := maxf(0., sign_x * stride * (1. if i else -1.))
					var leg: Node3D = body.get_node("Crab" + side + str(i))
					leg.rotation.z = -sign_x * lift * .27
					leg.rotation.y = .24 * recovery * (1. if i else -1.)
				body.get_node("Pinch" + side).rotation.x = -.33 - .26 * sin(t * 2.4 + sign_x)
		"Newt":
			body.rotation.y = .14 * stride
			body.get_node("NewtHead").rotation.y = -.26 * stride + .16 * twitch
			body.get_node("NewtTail").rotation.y = -.36 * stride + .28 * sin(t * 3.1)
			for side in SIDES:
				var turn := stride * .47
				var parity := -1. if side == "L" else 1.
				body.get_node("NewtFore" + side).rotation.z = (
					parity * .24 * maxf(0., parity * recovery)
				)
				body.get_node("NewtRear" + side).rotation.z = (
					parity * .24 * maxf(0., -parity * recovery)
				)
				body.get_node("NewtFore" + side).rotation.y = turn
				body.get_node("NewtRear" + side).rotation.y = -turn


# The opposite fore and hind paw support the body together. Stance travel
# cancels translation along the trail. A folded shin carries the toes back
# to the front, independent of the shoulder dip or the angle of the spine.
func _pad(
	body: Node3D, end: String, side: String, phase: float, pace: float, digging: float, t: float
) -> void:
	var upper := body.get_node("Fox" + end + side) as Node3D
	var shin := upper.get_node(end + "Shin" + side) as Node3D
	var paw := shin.get_node(end + "Paw" + side) as Node3D
	var swing := clampf((phase - .41) / .59, 0., 1.)
	var reach := FOX_STRIDE * pace * (.205 - phase + smoothstep(0., 1., swing))
	var lift := sin(PI * swing) * .096 * pace
	if end == "Front":
		var scratch := t * 9. + (.0 if side == "L" else PI)
		reach += digging * (.052 + .061 * cos(scratch))
		lift += digging * .054 * maxf(0., sin(scratch))
	var target := Vector3(upper.position.x, .058, upper.position.z + reach)
	# At the edge of a deck a front paw may already be climbing while
	# its diagonal partner is still planted on the level approach.
	if elevation.is_valid():
		var base := body.get_parent() as Node3D
		var pad := base.transform * Vector3(target.x, 0., target.z)
		var ground: float = elevation.call(pad)
		target.y += ground - _center_height - (pad.y - base.position.y)
	var offset := body.transform.affine_inverse() * target - upper.position
	offset.y += lift
	var a := shin.position.length()
	var b := paw.position.length()
	var length := clampf(offset.length(), absf(a - b) + .001, a + b - .0001)
	var axis := atan2(-offset.z, -offset.y)
	var dir := 1. if end == "Front" else -1.
	var near_angle := acos(clampf((a * a + length * length - b * b) / (2. * a * length), -1., 1.))
	var far_angle := acos(clampf((b * b + length * length - a * a) / (2. * b * length), -1., 1.))
	upper.rotation.x = axis + dir * near_angle - atan2(-shin.position.z, -shin.position.y)
	shin.rotation.x = (
		axis - dir * far_angle - atan2(-paw.position.z, -paw.position.y) - upper.rotation.x
	)
	paw.rotation.x = (
		-body.rotation.x - upper.rotation.x - shin.rotation.x + .32 * sin(TAU * swing) * pace
	)


func unload(id: String) -> void:
	for i in range(trails.size() - 1, -1, -1):
		if trails[i].id == id:
			trails[i].root.queue_free()
			trails.remove_at(i)
