extends Node3D
## Decorative flocks live over each court. The body's shape stays rigid while
## each wing hinges at the shoulder or the tail oscillates behind the gills.
const SPECIES := preload("res://plaza_species.gd")
var elevation: Callable
var _flocks: Array[Dictionary] = []
var _cache := {}
var _paint := StandardMaterial3D.new()


func _init() -> void:
	_paint.vertex_color_use_as_albedo = true
	_paint.roughness = .83
	_paint.cull_mode = BaseMaterial3D.CULL_DISABLED


func populate(id: String, center: Vector2, tint: Color = Color.WHITE) -> void:
	var fish := id == "fenn"
	var swift := id in ["alden", "kest", "sol"]
	var group := Node3D.new()
	group.position = Vector3(center.x - 2.04, 2.84 if swift else 1.49, center.y - 2.7)
	if elevation.is_valid():
		group.position.y += elevation.call(group.position)
	add_child(group)
	var wings: Array = []
	var key := id
	if not _cache.has(key):
		_cache[key] = SPECIES.new(key).model(id, _paint, tint)
	for i in 4:
		var body := _instance(group, _cache[key][0])
		var limbs: Array[MeshInstance3D] = []
		for side in [0] if fish else [-1, 1]:
			var limb := _instance(body, _cache[key][1])
			limb.position = Vector3(side * (.038 if swift else .013), 0, -.137 if fish else .018)
			if swift:
				var tip := _instance(limb, _cache[key][2])
				tip.position = SPECIES.ELBOW
			if side < 0:
				limb.scale.x = -1
			limbs.append(limb)
		body.scale = Vector3.ONE * (1.0 - i * .048) * (1.1 if swift or fish else .61)
		wings.append({"body": body, "limbs": limbs})
	_flocks.append(
		{
			"origin": id,
			"root": group,
			"animals": wings,
			"lift": 0.,
			"fish": fish,
			"bird": swift,
			"seed": fmod(absf(center.x * .94 + center.y), TAU)
		}
	)


func _instance(parent: Node3D, shape: Mesh) -> MeshInstance3D:
	var node := MeshInstance3D.new()
	node.mesh = shape
	node.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	parent.add_child(node)
	return node


func follow(point: Vector3, clock: float, report: Dictionary = {}) -> void:
	for flock in _flocks:
		var root: Node3D = flock.root
		root.visible = root.position.distance_squared_to(point) < 310
		if not root.visible:
			continue
		var spooked := (
			Vector2(root.position.x - point.x, root.position.z - point.z).length_squared() < 10.
		)
		var roost: bool = (
			not flock.fish
			and (report.get("watch", 1) == 3 or report.get("weather") in ["Rain", "Snow", "Ash"])
		)
		var lift: float = move_toward(
			flock.lift,
			-1. if roost and not spooked else 1. if spooked else 0.,
			get_process_delta_time() * 1.4
		)
		flock.lift = lift
		for i: int in flock.animals.size():
			var animal: Dictionary = flock.animals[i]
			var body: Node3D = animal.body
			var t: float = clock + flock.seed - i * .54
			var phase := (
				t * (1.08 if flock.bird else .55 if flock.fish else .41)
				+ .17 * sin(i * 3. + t * .97)
			)
			var rx := 3.15 - i * .26
			var rz := 1.62 + i * .26
			var bob := 2.4 * t + .72 * i
			body.position = Vector3(
				rx * sin(phase), .31 * sin(bob) + .16 * cos(t * 1.5), rz * cos(phase)
			)
			body.position.y += maxf(0., lift) * .92
			if lift < 0.:
				var nest := Vector3(
					-.8 + i * .37,
					-root.position.y + (.098 if flock.bird else .02) * body.scale.y,
					1.92 + sin(i) * .38
				)
				if elevation.is_valid():
					nest.y += elevation.call(root.position + nest)
				body.position = body.position.lerp(nest, smoothstep(0., 1., -lift))
			body.rotation.y = atan2(rx * cos(phase), -rz * sin(phase))
			if lift < 0.:
				body.rotation.y = lerp_angle(
					body.rotation.y,
					.6 * sin(i * 4.) + .11 * sin(t * 1.5),
					smoothstep(.44, 1., -lift)
				)
			body.rotation.x = -.19 * cos(bob)
			if flock.fish:
				animal.limbs[0].rotation.y = .63 * sin(t * 9.4)
				body.rotation.y += .1 * sin(t * 9.4 - .6)
			else:
				body.rotation.z = (.32 + .26 * cos(t * 1.36)) * (1. + minf(0., lift))
				var glide := smoothstep(-.16, .34, sin(t * 2.81)) if flock.bird else 0.0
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
						tip.rotation.z = lerpf(
							(.43 * sin(rhythm - .74) - .21) * (1. - glide), -.06, land
						)
						tip.rotation.y = lerpf(.21 * (1. - beat) * (1. - glide), .82, land)
					else:
						limb.rotation.x = .15 * cos(rhythm + .37) * (1. - land)


func unload(id: String) -> void:
	for i in range(_flocks.size() - 1, -1, -1):
		if _flocks[i].origin == id:
			_flocks[i].root.queue_free()
			_flocks.remove_at(i)
