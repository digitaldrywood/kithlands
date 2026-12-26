extends Node3D

const CARVING := preload("res://wild_carving.gd")
const UPPER := .274
const LOWER := .256
const DARK := "382c2b"
const COAL := "201e22"
const LOCKS := ["e1d1af", "f1e5c9", "d9c69f", "ebdbbd"]
const PHASE := [0., .5, .26, .76]

var _rig := Skeleton3D.new()
var _size := 1.
var _offset := 0.
var _hips: Array[Vector3] = []
var _endpoints: Array[int] = []


func build(material: Material, lamb: bool, variant: int) -> void:
	_size = .62 if lamb else 1.
	_offset = float(variant) * 2.4
	_rig.scale = Vector3.ONE * _size
	add_child(_rig)
	var shape := CARVING.new("pasture-%d" % variant)
	_fleece(shape, lamb)
	_part(shape, "Body")
	shape.beam(Vector3.ZERO, Vector3.BACK * .43, .178, LOCKS[0], .11, 10)
	_orb(shape, Vector3.BACK * .24, Vector3(.151, .159, .188), LOCKS[3], 9, 6)
	if not lamb:
		shape.beam(Vector3.BACK * .30, Vector3.BACK * .34, .147, "863e32", .14, 12)
		shape.beam(Vector3(0, -.139, .32), Vector3(0, -.208, .32), .024, "dba95c", .049, 8)
		_orb(shape, Vector3(0, -.208, .32), Vector3(.049, .013, .049), "83572c")
	_part(shape, "Neck")
	_face(shape, lamb)
	_part(shape, "Face")
	for i in 4:
		var side := -1. if i % 2 == 0 else 1.
		var front := i >= 2
		_hips.append(Vector3(side * .149, .530, .30 if front else -.311))
		shape.beam(Vector3.ZERO, Vector3.DOWN * UPPER, .088, DARK, .04, 8)
		_orb(shape, Vector3.DOWN * .07, Vector3(.103, .152, .109), LOCKS[2], 8, 5)
		_orb(shape, Vector3.DOWN * UPPER, Vector3(.048, .052, .049), DARK)
		_part(shape, "Leg%d" % i)
		shape.beam(Vector3.ZERO, Vector3.DOWN * LOWER, .041, "493733", .027, 7)
		_orb(shape, Vector3.DOWN * .22, Vector3(.034, .05, .035), COAL)
		_part(shape, "Shank%d" % i)
		_orb(shape, Vector3.ZERO, Vector3(.035, .044, .04), DARK)
		for toe: float in [-.019, .019]:
			_orb(shape, Vector3(toe, -.035, .019), Vector3(.021, .032, .057), COAL, 6, 4)
		_part(shape, "Hoof%d" % i)
	_bind(shape, material)
	pose(0., 0., 0., 0.)


func _part(shape: RefCounted, label: String) -> void:
	_rig.add_bone(label)
	_endpoints.append(shape._points.size())


func _bind(shape: RefCounted, material: Material) -> void:
	var data: Array = shape.finish().surface_get_arrays(0)
	var bones := PackedInt32Array()
	var weights := PackedFloat32Array()
	var skin := Skin.new()
	bones.resize(_endpoints.back() * 4)
	weights.resize(bones.size())
	var start := 0
	for i in _endpoints.size():
		skin.add_bind(i, Transform3D.IDENTITY)
		for j in range(start, _endpoints[i]):
			bones[j * 4] = i
			weights[j * 4] = 1.
		start = _endpoints[i]
	data[Mesh.ARRAY_BONES] = bones
	data[Mesh.ARRAY_WEIGHTS] = weights
	var mesh := ArrayMesh.new()
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
	var animal := MeshInstance3D.new()
	animal.mesh = mesh
	animal.material_override = material
	animal.skin = skin
	animal.skeleton = NodePath("..")
	animal.custom_aabb = AABB(Vector3(-.44, -.1, -.8), Vector3(.88, 1.45, 1.95))
	_rig.add_child(animal)
	preload("res://field_finish.gd").bind_pose(animal, _rig)


func _orb(shape: RefCounted, center: Vector3, radii: Vector3, hue: String, n := 7, rows := 4, tilt := 0.) -> void:
	var start: int = shape._points.size()
	var last := PackedVector3Array()
	for i in rows + 1:
		var t := PI * (float(i) / rows - .5)
		var ring := PackedVector3Array()
		for j in n:
			var a := TAU * j / n
			var local := Vector3(sin(a) * cos(t), cos(a) * cos(t), sin(t)) * radii
			ring.append(center + local.rotated(Vector3.RIGHT, tilt))
		if i > 0:
			for j in n:
				if i == rows:
					shape.quad(last[j - 1], last[j], ring[j], last[j - 1], hue)
				elif i == 1:
					shape.quad(last[j - 1], ring[j], ring[j - 1], last[j - 1], hue)
				else:
					shape.quad(last[j - 1], last[j], ring[j], ring[j - 1], hue)
		last = ring
	for i in range(start, shape._points.size()):
		var delta: Vector3 = shape._points[i] - center
		var gradient := delta.rotated(Vector3.RIGHT, -tilt) / (radii * radii)
		shape._normals[i] = gradient.rotated(Vector3.RIGHT, tilt).normalized()


func _fleece(shape: RefCounted, lamb: bool) -> void:
	var body := Vector3(.249, .254, .486 if lamb else .529)
	_orb(shape, Vector3.ZERO, body, "c5b28f", 14, 10)
	for i in 9:
		var lat := (i - 4.) * .314
		var count := roundi(14. * cos(lat))
		for j in count:
			var a := TAU * (j + .5 * (i % 2)) / count
			var radial := Vector3(sin(a) * cos(lat), cos(a) * cos(lat), sin(lat))
			var p := radial * body * .84
			var hue := "c5af8b" if radial.y < -.46 else str(LOCKS[shape.rng.randi() % 4])
			var size: float = shape.rng.randf_range(.91, 1.08)
			_orb(shape, p, Vector3(.082, .083, .115) * size, hue, 6, 4)
	_orb(shape, Vector3(0., -.03, -body.z), Vector3(.075, .065, .145), LOCKS[1], 7, 5, -1.24)


func _face(shape: RefCounted, lamb: bool) -> void:
	var brow := 1.14 if lamb else 1.
	_orb(shape, Vector3.ZERO, Vector3(.132, .132, .155) * brow, DARK, 11, 7)
	_orb(shape, Vector3(0., -.034, .116), Vector3(.091, .099, .168), "493832", 10, 7, .34)
	_orb(shape, Vector3(0., -.082, .244), Vector3(.071, .058, .047), COAL)
	_orb(shape, Vector3(0., -.127, .216), Vector3(.058, .024, .053), "564039")
	_orb(shape, Vector3(0., .108, -.026), Vector3(.147, .064, .132), LOCKS[1], 9, 5)
	for side: float in [-1., 1.]:
		var tip := Vector3(.272 * side, .046, -.055)
		shape.beam(Vector3(side * .086, .065, 0.), tip, .056, DARK, .013, 7)
		shape.beam(Vector3(side * .143, .064, .027), tip + Vector3.BACK * .015, .027, "ad7562", .004)
		var eye := Vector3(.104 * side * brow, .021, .086)
		_orb(shape, eye, Vector3(.023, .018, .029), "b78445")
		_orb(shape, eye + Vector3(.015 * side, 0., .009), Vector3(.011, .011, .022), "16171b")
		_orb(shape, eye + Vector3(.022 * side, .006, .017), Vector3.ONE * .005, "fff3cb", 5, 3)
		_orb(shape, Vector3(.036 * side, -.072, .282), Vector3(.012, .008, .006), "100f13", 5, 3)


func _joint(i: int, at: Vector3, pitch: float, yaw := 0.) -> void:
	_rig.set_bone_pose_position(i, at)
	_rig.set_bone_pose_rotation(i, Quaternion.from_euler(Vector3(pitch, yaw, 0.)))


func pose(time: float, distance: float, speed: float, drinking: float) -> void:
	var clock := time + _offset
	var walk := smoothstep(.015, .37, speed / _size)
	var sip := clampf(drinking, 0., 1.) * (1. - walk)
	var cycle := distance / (_size * .80) + _offset
	var bounce := .016 * walk * sin(2. * TAU * cycle)
	var breath := .006 * sin(clock * 2.49)
	var level := .612 + bounce + breath - .026 * sip
	_joint(0, Vector3.UP * level, .063 * sip + .021 * walk * sin(TAU * cycle))
	var neck := Vector3(0., level + .043 - .024 * sip, .324)
	var pitch := lerpf(-.79 + .047 * sin(clock * 1.49), .878 + .018 * sin(clock * 4.), sip)
	var yaw := (.126 * sin(clock * .85) + .075 * sin(clock * 1.51)) * (1. - walk * .83)
	_joint(1, neck, pitch, yaw)
	var skull := neck + Vector3.BACK.rotated(Vector3.RIGHT, pitch).rotated(Vector3.UP, yaw) * .43
	_joint(2, skull, lerpf(.12 + .055 * sin(clock), .84, sip), yaw * 1.51)
	for i in 4:
		var t := fposmod(cycle + PHASE[i], 1.)
		var swing := clampf((t - .61) / .39, 0., 1.)
		var stride := (.305 - t + smoothstep(0., 1., swing)) * .80 * walk
		var lift := sin(PI * swing) * walk
		var hip := _hips[i] + Vector3.UP * (bounce - (.046 if i >= 2 else .012) * sip)
		var hoof := Vector3(hip.x, .067 + .104 * lift, hip.z + stride + (.066 if i == 2 else -.038) * sip)
		var span := UPPER + LOWER - .002
		var run := hoof.z - hip.z
		hip.y = minf(hip.y, hoof.y + sqrt(span * span - run * run))
		var delta := hoof - hip
		var reach := delta.length()
		var bend := acos(clampf((UPPER * UPPER + reach * reach - LOWER * LOWER) / (2. * UPPER * reach), -1., 1.))
		var thigh := atan2(-delta.z, -delta.y) + (bend if i < 2 else -bend)
		var knee := hip + Vector3.DOWN.rotated(Vector3.RIGHT, thigh) * UPPER
		_joint(3 + i * 3, hip, thigh)
		_joint(4 + i * 3, knee, atan2(knee.z - hoof.z, knee.y - hoof.y))
		_joint(5 + i * 3, hoof, lift * .34)
