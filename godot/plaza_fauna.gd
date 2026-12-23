extends Node3D
## Decorative flocks live over each court. The body's shape stays rigid while
## each wing hinges at the shoulder or the tail oscillates behind the gills.
const SPECIES := preload("res://plaza_species.gd")
const INSECTS := preload("res://court_insects.gd")
var elevation: Callable
var _flocks: Array[Dictionary] = []
var _cache := {}
var _paint := StandardMaterial3D.new()


func _init() -> void:
	_paint.vertex_color_use_as_albedo = true
	_paint.roughness = .83
	_paint.cull_mode = BaseMaterial3D.CULL_DISABLED


func populate(id: String, center: Vector2, tint: Color = Color.WHITE, workshop := false) -> void:
	var local := id in INSECTS.TYPES
	var fish := id == "fenn"
	var swift := id in ["alden", "kest", "sol"]
	var group := Node3D.new()
	group.position = Vector3(center.x - 2.04, 2.84 if swift else 1.49, center.y - 2.7)
	if local:
		# Keep the flight corridor between the traders along the square.
		group.position.x = center.x
	if elevation.is_valid():
		var base: float = elevation.call(group.position)
		if id == "brin":
			for i in 8:
				var angle := TAU * i / 8.
				var edge := group.position + Vector3(1.6 * cos(angle), 0., sin(angle))
				base = maxf(base, elevation.call(edge) - .20)
		group.position.y += base
	add_child(group)
	var wings: Array = []
	var key := id
	if not _cache.has(key):
		_cache[key] = (
			INSECTS.new(key).shapes(id, _paint)
			if local
			else SPECIES.new(key).model(id, _paint, tint)
		)
	for i in 3 if local else 4:
		var body := _instance(group, _cache[key][0])
		var limbs: Array[MeshInstance3D] = []
		var rear: Array[MeshInstance3D] = []
		for side in [0] if fish else [-1, 1]:
			var limb := _instance(body, _cache[key][1], side < 0)
			limb.position = Vector3(side * (.038 if swift else .013), 0, -.137 if fish else .018)
			if local:
				limb.position = INSECTS.JOINT * Vector3(side, 1, 1)
				var hind := _instance(body, _cache[key][2], side < 0)
				hind.position = Vector3(.036 * side, .015, -.021)
				rear.append(hind)
			if swift:
				var tip := _instance(limb, _cache[key][2], side < 0)
				tip.position = SPECIES.ELBOW * Vector3(side, 1, 1)
			limbs.append(limb)
		body.scale = (
			Vector3.ONE * (1.0 - i * .048) * (1.1 if swift or fish else .93 if local else .61)
		)
		wings.append({"body": body, "limbs": limbs, "rear": rear, "roost_turn": 0.})
	_flocks.append(
		{
			"origin": id,
			"local": local,
			"root": group,
			"animals": wings,
			"lift": 0.,
			"rise_speed": 0.,
			"fish": fish,
			"workshop": workshop,
			"bird": swift,
			"moth": SPECIES.MOTHS.has(id),
			"seed": fmod(absf(center.x * .94 + center.y), TAU)
		}
	)


func _instance(parent: Node3D, shape: Mesh, left := false) -> MeshInstance3D:
	var node := MeshInstance3D.new()
	node.mesh = preload("res://field_finish.gd").mirrored(shape) if left else shape
	node.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	parent.add_child(node)
	return node


static func lens_clearance(offset: Vector3) -> float:
	var near := 1. - smoothstep(.55, 2.6, Vector2(offset.x, offset.z).length())
	var rise := maxf(0., 1.05 - offset.y)
	return near * rise * smoothstep(-2.45, -1.15, offset.y)


func follow(
	point: Vector3, clock: float, report: Dictionary = {}, delta := get_process_delta_time()
) -> void:
	var camera := get_viewport().get_camera_3d() if is_inside_tree() else null
	for flock in _flocks:
		var root: Node3D = flock.root
		root.visible = root.position.distance_squared_to(point) < 310
		if not root.visible:
			continue
		var alarm := 2.25 if flock.local else 10.
		var spooked := (
			Vector2(root.position.x - point.x, root.position.z - point.z).length_squared() < alarm
		)
		var roost: bool = (
			not flock.fish
			and (report.get("watch", 1) == 3 or report.get("weather") in ["Rain", "Snow", "Ash"])
		)
		var previous_lift: float = flock.lift
		var lift: float = move_toward(
			flock.lift,
			-1. if roost and not spooked else 1. if spooked else 0.,
			delta * 1.4
		)
		if (flock.bird or flock.fish or flock.moth) and flock.lift >= 0. and (spooked or flock.lift > (.001 if roost else .0001)):
			var target := 1. if spooked else 0.
			var offset: float = flock.lift - target
			var damping := 5. if flock.moth else 6.5
			var slope: float = flock.rise_speed + damping * offset
			var decay := exp(-damping * delta)
			lift = target + (offset + slope * delta) * decay
			flock.rise_speed = (flock.rise_speed - damping * slope * delta) * decay
		else:
			flock.rise_speed = 0.
		flock.lift = lift
		var approach_weight := smoothstep(0., 1., -lift)
		for i: int in flock.animals.size():
			var animal: Dictionary = flock.animals[i]
			var body: Node3D = animal.body
			var t: float = clock + flock.seed - i * .54
			var phase := (
				t * (1.08 if flock.bird else .55 if flock.fish else .41)
				+ .17 * sin(i * 3. + t * .97)
			)
			var rate := .57
			if flock.moth:
				rate = .41 + .17 * .97 * cos(i * 3. + t * .97)
			if flock.bird:
				rate = 1.08 + .17 * .97 * cos(i * 3. + t * .97)
			elif flock.fish:
				var current: float = clock + flock.seed
				var pulse := .97 * current - .32 * i
				phase = .55 * current + .15 * sin(pulse) - .42 * i
				rate = .55 + .15 * .97 * cos(pulse)
			elif flock.local:
				# Darter: bursts separated by near-still hovers. Bees work
				# short loops, beetles make lower, more deliberate passes.
				match flock.origin:
					"oren":
						phase = .66 * t + .34 * sin(1.91 * t)
						rate = .66 + .34 * 1.91 * cos(1.91 * t)
					"rook":
						phase = .59 * t + .21 * sin(2.56 * t)
						rate = .59 + .21 * 2.56 * cos(2.56 * t)
					"brin":
						phase = .57 * t
				phase += i * TAU / 3.
			var rx := 1.59 - i * .08 if flock.local else 3.15 - i * .26
			var rz := .76 + i * .12 if flock.local else 1.62 + i * .26
			var bob := 2.4 * t + .72 * i
			if flock.fish:
				rx = 3.15
				rz = 1.62
				bob = 1.68 * t + .34 * i
			var last: Vector3 = animal.get("course", body.position)
			var prior_pitch := body.rotation.x - float(animal.get("perch_pitch", 0.))
			body.position = Vector3(
				rx * sin(phase), .31 * sin(bob) + .16 * cos(t * 1.5), rz * cos(phase)
			)
			var current_rise := 0.
			if flock.fish:
				body.position.y = .19 * sin(bob) + .13 * cos(t * 1.5)
				if flock.workshop:
					var crossing := clampf(sin(phase - .48) + .5, 0., 1.)
					var clearance := 1.35
					body.position.y += clearance * smoothstep(0., 1., crossing)
					current_rise = clearance * 6. * crossing * (1. - crossing) * cos(phase - .48) * rate
			if flock.local:
				match flock.origin:
					"oren":
						body.position.y = -.39 + .11 * sin(phase * 2.7) + .034 * sin(7. * t)
					"rook":
						body.position.y = -.24 + .33 * cos(1.86 * t) + .057 * sin(7.4 * t)
					"brin":
						body.position.y = -.75 + .24 * sin(phase * 2.) + .058 * sin(3.1 * t)
			body.position.y += maxf(0., lift) * .92
			if lift < 0.:
				var feet := .094 if flock.bird else INSECTS.FEET if flock.local else .050 if flock.moth else .02
				var nest := Vector3(
					(i - 1.) * .82 if flock.local else -.8 + i * .37,
					-root.position.y + feet * body.scale.y,
					.47 + cos(i) * .24 if flock.local else 1.92 + sin(i) * .38
				)
				if elevation.is_valid():
					var perch := root.position + nest
					if not animal.has("normal"):
						var dx := Vector3.RIGHT * .13
						var dz := Vector3.BACK * .13
						animal.normal = Vector3(
							elevation.call(perch - dx) - elevation.call(perch + dx),
							.26,
							elevation.call(perch - dz) - elevation.call(perch + dz)
						).normalized()
					nest.y += elevation.call(perch) + feet * body.scale.y * (1. / animal.normal.y - 1.)
				var berth: float = float(i) / (flock.animals.size() - 1) - .5
				var stagger := -.46 if flock.moth else .39 if flock.bird else .42
				var approach := -lift + berth * stagger * sin(-lift * PI)
				var height := lerpf(body.position.y, nest.y, smoothstep(0., 1., approach))
				body.position = body.position.lerp(nest, approach_weight)
				var arc := .29 + .5 * (.5 - berth) if flock.local else lerpf(.27, .91, approach_weight)
				body.position.y = height + arc * sin(approach_weight * PI)
			var path := body.position - last
			var tangent := Vector2(rx * cos(phase), -rz * sin(phase))
			var heading := atan2(tangent.x, tangent.y)
			var docking: bool = (lift < 0. or previous_lift < 0. or animal.roost_turn != 0.) and delta > 0.
			if docking:
				if lift == -1.:
					heading = .6 * sin(i * 4.) + .11 * sin(t * 1.5)
				elif lift < 0. and path.length_squared() > .00000001:
					heading = atan2(path.x, path.z)
				var previous := body.rotation.y
				body.rotation.y = rotate_toward(previous, heading, 9.6 * delta)
				if lift > -1.:
					var mid := lerp_angle(previous, body.rotation.y, .5)
					var forward := Vector3(sin(mid), 0., cos(mid))
					body.position -= forward * minf(0., path.dot(forward))
					path = body.position - last
				animal.roost_turn = 0. if absf(angle_difference(body.rotation.y, heading)) < .00001 else 1.
			elif lift >= 0.:
				animal.roost_turn = 0.
				body.rotation.y = heading
			else:
				var perch := .6 * sin(i * 4.) + .11 * sin(t * 1.5)
				if lift == -1.:
					animal.roost_turn = 0.
					body.rotation.y = perch
				else:
					var turn: float = animal.roost_turn
					animal.roost_turn = turn + angle_difference(turn, perch - heading)
					body.rotation.y = heading + smoothstep(0., 1., -lift) * animal.roost_turn
			animal.course = body.position
			if camera and lift > -.84:
				var offset := camera.global_basis.transposed() * (body.global_position - camera.global_position)
				var rise := lens_clearance(offset) * smoothstep(-.84, 0., lift)
				if rise > 0.:
					body.global_position += camera.global_basis.y * rise
			body.rotation.x = -.19 * cos(bob)
			var lateral := 0.
			var speed := 0.
			if flock.local or flock.bird or flock.fish or flock.moth:
				var length := tangent.length()
				speed = rate * length
				lateral = rx * rz * rate * rate / length
				if flock.bird or flock.moth:
					var climb := .31 * 2.4 * cos(bob) - .16 * 1.5 * sin(t * 1.5)
					body.rotation.x = -atan2(climb + .92 * flock.rise_speed, speed)
			if docking:
				var slope := atan2(-path.y, Vector2(path.x, path.z).length())
				var pitch := clampf(slope, -.65, .42) * (1. - smoothstep(.55, .98, -lift))
				body.rotation.x = rotate_toward(prior_pitch, pitch, 5. * delta)
				animal.leveling = lift >= 0.
			elif animal.get("leveling", false):
				var cruising := body.rotation.x
				if delta > 0.:
					body.rotation.x = rotate_toward(prior_pitch, cruising, 7. * delta)
				animal.leveling = delta > 0. and ((spooked and lift < .3) or not is_equal_approx(body.rotation.x, cruising))
			if flock.local:
				INSECTS.fly(animal, flock.origin, t, lift, approach_weight, lateral)
			elif flock.fish:
				var climb := current_rise + .19 * 1.68 * cos(bob) - .13 * 1.5 * sin(t * 1.5)
				var beat := t * 9.4 + .84 * sin(.97 * t) + .36 * sin(2. * phase)
				var drive := smoothstep(.65, 2.1, speed)
				body.rotation.x = -atan2(climb + .92 * flock.rise_speed, speed)
				body.rotation.z = -atan(lateral / 6.)
				body.rotation.y += .072 * sin(beat)
				animal.limbs[0].rotation.y = (.42 + .24 * drive) * sin(beat - .92)
			else:
				var bank := -atan(lateral / 9.81) if flock.bird else .32 + .26 * cos(t * 1.36)
				if flock.moth:
					bank = -atan(lateral / 9.81) + .085 * cos(t * 1.36)
				body.rotation.z = bank * (1. + minf(0., lift))
				var glide := smoothstep(-.16, .34, sin(t * 2.81)) if flock.bird else 0.0
				if flock.bird:
					glide *= 1. - smoothstep(0., .22, -lift)
				var rhythm := t * (22. if flock.bird else 38.) + i * 1.27 + .41 * sin(t * 2.13)
				var beat := sin(rhythm)
				var angle := lerpf(.16 + .81 * beat if flock.bird else .63 + .94 * beat, .12, glide)
				var land := smoothstep(.18, 1., -lift)
				angle = lerpf(angle, -.22 if flock.bird else 1.46, land)
				body.rotation.x *= 1. - land
				for n in 2:
					var sign_x := 2. * n - 1.
					var limb: Node3D = animal.limbs[n]
					limb.rotation.z = sign_x * angle
					if flock.bird:
						var tip: Node3D = limb.get_child(0)
						limb.rotation.y = sign_x * .95 * land
						tip.rotation.z = sign_x * lerpf(
							(.43 * sin(rhythm - .74) - .21) * (1. - glide), -.06, land
						)
						tip.rotation.y = sign_x * lerpf(.21 * (1. - beat) * (1. - glide), .82, land)
					else:
						limb.rotation.x = .15 * cos(rhythm + .37) * (1. - land)

			if approach_weight > 0. and animal.has("normal"):
				var normal: Vector3 = animal.normal.rotated(Vector3.UP, -body.rotation.y)
				animal.perch_pitch = atan2(normal.z, normal.y) * approach_weight
				body.rotation.x += animal.perch_pitch
				body.rotation.z -= asin(normal.x) * approach_weight
			else:
				animal.perch_pitch = 0.


func unload(id: String) -> void:
	for i in range(_flocks.size() - 1, -1, -1):
		if _flocks[i].origin == id:
			_flocks[i].root.queue_free()
			_flocks.remove_at(i)
