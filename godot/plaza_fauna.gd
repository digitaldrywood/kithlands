extends Node3D
## Decorative flocks live over each court. The body's shape stays rigid while
## each wing hinges at the shoulder or the tail oscillates behind the gills.
var elevation: Callable
var _flocks: Array[Dictionary] = []
var _cache := {}
var _art: SurfaceTool
var _paint := StandardMaterial3D.new()


func _init() -> void:
	_paint.vertex_color_use_as_albedo = true
	_paint.roughness = .83
	_paint.cull_mode = BaseMaterial3D.CULL_DISABLED


func populate(id: String, center: Vector2, tint: Color) -> void:
	var fish := id == "fenn"
	var swift := id in ["alden", "kest", "sol"]
	var group := Node3D.new()
	group.position = Vector3(center.x - 2.04, 2.84 if swift else 1.49, center.y - 2.7)
	if elevation.is_valid():
		group.position.y += elevation.call(group.position)
	add_child(group)
	var wings: Array = []
	var key := "reef" if fish else "swift" if swift else id
	if not _cache.has(key):
		_cache[key] = [_body(fish, swift, tint), _wing(fish, swift, tint)]
	for i in 4:
		var body := _instance(group, _cache[key][0])
		var limbs: Array[MeshInstance3D] = []
		for side in [0] if fish else [-1, 1]:
			var limb := _instance(body, _cache[key][1])
			limb.position = Vector3(side * .038, 0, -.128 if fish else .018)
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
			var phase := t * (1.08 if flock.bird else .55 if flock.fish else .41)
			var rx := 3.15 - i * .26
			var rz := 1.62 + i * .26
			var bob := 2.4 * t + .72 * i
			body.position = Vector3(
				rx * sin(phase), .31 * sin(bob) + .16 * cos(t * 1.5), rz * cos(phase)
			)
			body.position.y += maxf(0., lift) * .92
			if lift < 0.:
				var nest := Vector3(-.8 + i * .37, -root.position.y + .14, 1.92 + sin(i) * .38)
				if elevation.is_valid():
					nest.y += elevation.call(root.position + nest)
				body.position = body.position.lerp(nest, smoothstep(0., 1., -lift))
			body.rotation.y = atan2(rx * cos(phase), -rz * sin(phase))
			body.rotation.x = -.19 * cos(bob)
			if flock.fish:
				animal.limbs[0].rotation.y = .63 * sin(t * 9.4)
				body.rotation.y += .1 * sin(t * 9.4 - .6)
			else:
				body.rotation.z = .32 + .26 * cos(t * 1.36)
				var glide := smoothstep(-.16, .34, sin(t * 2.81)) if flock.bird else 0.0
				var beat := sin(t * (22.0 if flock.bird else 38.0))
				var angle := lerpf(.16 + .81 * beat if flock.bird else .63 + .94 * beat, .12, glide)
				angle = lerpf(angle, -.64, smoothstep(.7, 1., -lift))
				animal.limbs[0].rotation.z = -angle
				animal.limbs[1].rotation.z = angle


func _start() -> void:
	_art = SurfaceTool.new()
	_art.begin(Mesh.PRIMITIVE_TRIANGLES)
	_art.set_material(_paint)


func _finish() -> ArrayMesh:
	_art.generate_normals()
	_art.index()
	return _art.commit()


func _triangle(c: Color, a: Vector3, b: Vector3, d: Vector3) -> void:
	_art.set_color(c.srgb_to_linear())
	_art.add_vertex(a)
	_art.add_vertex(b)
	_art.add_vertex(d)


func _oval(c: Color, p: Vector3, r: Vector3) -> void:
	var prev: PackedVector3Array = []
	for j in 6:
		var lat: float = PI * (j * .2 - .5)
		var ring: PackedVector3Array = []
		for i in 10:
			var a := TAU * i / 10.0
			ring.append(p + r * Vector3(sin(a) * cos(lat), sin(lat), cos(a) * cos(lat)))
		if j > 0:
			for i in 10:
				if j > 1:
					_triangle(c, prev[i - 1], prev[i], ring[i])
				if j < 5:
					_triangle(c, prev[i - 1], ring[i], ring[i - 1])
		prev = ring


func _body(fish: bool, swift: bool, tint: Color) -> ArrayMesh:
	_start()
	var ink := Color("192639")
	var ivory := Color("ffeac1")
	if fish:
		_oval(Color("ff843e"), Vector3.ZERO, Vector3(.069, .118, .195))
		_oval(ivory, Vector3(0, 0, .029), Vector3(.071, .121, .036))
		_oval(ink, Vector3(0, 0, -.097), Vector3(.062, .108, .026))
		_triangle(tint, Vector3(0, .08, .11), Vector3(0, .19, -.1), Vector3(0, .05, -.12))
	elif swift:
		_oval(ink, Vector3.ZERO, Vector3(.069, .072, .198))
		_oval(ivory, Vector3(0, -.033, .02), Vector3(.06, .052, .146))
		_oval(Color("286589"), Vector3(0, .035, .15), Vector3(.062, .063, .076))
		_oval(Color("edb454"), Vector3(0, .02, .228), Vector3(.019, .014, .063))
		for s in [-1, 1]:
			_triangle(
				ink, Vector3(0, 0, -.046), Vector3(.146 * s, .008, -.332), Vector3(0, 0, -.214)
			)
	else:
		_oval(ink, Vector3.ZERO, Vector3(.032, .032, .123))
	for s in [-1, 1]:
		if fish or swift:
			_oval(
				Color("111015"), Vector3(s * .049, .047, .119 if fish else .183), Vector3.ONE * .014
			)
		else:
			_triangle(
				ink,
				Vector3(0, 0, .066),
				Vector3(.068 * s, .09, .213),
				Vector3(.016 * s, .007, .077)
			)
	return _finish()


func _wing(fish: bool, swift: bool, tint: Color) -> ArrayMesh:
	_start()
	var ink := Color("192639")
	if fish:
		for s in [-1, 1]:
			_triangle(
				Color("ff702a"), Vector3.ZERO, Vector3(0, s * .147, -.192), Vector3(0, 0, -.127)
			)
	elif swift:
		var joint := Vector3(.19, .053, .037)
		_triangle(Color("266185"), Vector3(0, 0, .122), joint, Vector3(0, 0, -.122))
		for i in 7:
			var tip := Vector3(.415 - i * .03, .02, -.115 - .022 * i)
			_triangle(
				Color("315479") if i % 2 == 0 else ink,
				joint,
				tip,
				Vector3(.007, .001, -.129 + .019 * i)
			)
	else:
		for i in 2:
			var p := Vector3(.17 - i * .046, .016, .068 - .174 * i)
			_oval(ink, p, Vector3(.173 - .038 * i, .016, .096))
			_oval(tint, p, Vector3(.14 - .038 * i, .023, .081))
			_oval(Color("fffdee"), p + Vector3(.065, .012, .024), Vector3(.031, .017, .02))
	return _finish()


func unload(id: String) -> void:
	for i in range(_flocks.size() - 1, -1, -1):
		if _flocks[i].origin == id:
			_flocks[i].root.queue_free()
			_flocks.remove_at(i)
