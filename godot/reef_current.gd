extends "res://wild_carving.gd"
## One indexed pennantfish shared by all the schools in Glasshouse.
## The shader swims the entire school without a per-frame CPU update.

class Refuge:
	var material: ShaderMaterial
	var faces: Array[MeshInstance3D] = []
	var centers := PackedVector3Array()
	var subjects := PackedVector4Array()

	func _init(fish: ShaderMaterial, residents: Array, anchor: Vector3) -> void:
		material = fish.duplicate()
		subjects.resize(6)
		for person in residents:
			if person.origin != "fenn" or person.home.distance_squared_to(anchor) > 64.:
				continue
			var face: MeshInstance3D = person.eyes
			faces.append(face)
			centers.append(face.get_aabb().get_center())
			if faces.size() == subjects.size():
				break
		material.set_shader_parameter("resident_count", faces.size())

	func follow() -> void:
		for i in faces.size():
			var face := faces[i]
			if face.is_visible_in_tree():
				var at := face.to_global(centers[i])
				subjects[i] = Vector4(at.x, at.y, at.z, .82)
			else:
				subjects[i] = Vector4.ZERO
		material.set_shader_parameter("residents", subjects)


const SIDES := 12
# Longitudinal position, spine height, half-height and half-breadth.
const BODY := [
	Vector4(-.30, .005, .019, .012), Vector4(-.237, .002, .033, .022),
	Vector4(-.152, .008, .092, .047), Vector4(-.048, .016, .143, .074),
	Vector4(.048, .011, .162, .087), Vector4(.135, .001, .139, .081),
	Vector4(.211, .004, .089, .059), Vector4(.263, .007, .046, .037),
	Vector4(.312, .002, .022, .022), Vector4(.326, .003, .011, .011)
]


func _skin(ring: Vector4, angle: float) -> Vector3:
	var height := cos(angle)
	# Pinch in below the dorsal ridge and keep the belly round.
	var width := ring.w * sin(angle) * (1. - .23 * maxf(height, 0.))
	return Vector3(ring.x, ring.y + ring.z * height, width)


func _body() -> void:
	for i in BODY.size():
		var ring: Vector4 = BODY[i]
		for j in SIDES:
			var a := TAU * j / SIDES
			var along := _skin(BODY[mini(i + 1, BODY.size() - 1)], a)
			along -= _skin(BODY[maxi(i - 1, 0)], a)
			var around := _skin(ring, a + .01) - _skin(ring, a - .01)
			_points.append(_skin(ring, a))
			_normals.append(around.cross(along).normalized())
			_paint.append(Color.WHITE)
			if i:
				var b := i * SIDES + j
				var c := i * SIDES + (j + 1) % SIDES
				_indices.append_array([b - SIDES, b, c, b - SIDES, c, c - SIDES])
	# Close the snout and the tail root.
	var end := (BODY.size() - 1) * SIDES
	for j in range(1, SIDES - 1):
		_indices.append_array([0, j, j + 1, end, end + j + 1, end + j])


func _face(side: float) -> void:
	# Concentric round iris, convex pupil and a small catchlight on the brow.
	var eye := Vector3(.205, .038, .054 * side)
	var forward := Vector3(1., 0., -.39 * side)
	var up := Vector3(0., 1., -.28 * side)
	for j in 12:
		var a := TAU * j / 12.
		var b := TAU * (j + 1) / 12.
		var u := forward * cos(a) + up * sin(a)
		var v := forward * cos(b) + up * sin(b)
		var dome := eye + Z * side * .009
		quad(eye + u * .027, eye + v * .027, dome + v * .016, dome + u * .016,
			"b4752e" if j >= 6 else "ffd26f")
		quad(dome + u * .016, dome + v * .016, dome + Z * side * .005,
			dome + u * .016, "091525")
	var glint := eye + Vector3(.006, .007, .010 * side)
	quad(glint - X * .004, glint + Y * .004, glint + X * .004, glint - Y * .004, "b8dde0")


func _fins(side: float) -> void:
	# A cupped pectoral fan. A shorter base follows the gill plate.
	var root := Vector3(.112, .005, .082 * side)
	var fan_start := _paint.size()
	var edge := Vector3(-.067, -.041, .163 * side)
	for j in range(1, 7):
		var t := j / 6.
		var base := Vector3(.112 - .029 * t, .005 - .049 * t, .082 * side)
		var tip := Vector3(-.067 + .14 * t * t, -.041 - .055 * sin(t * 2.21),
			side * (.163 - .058 * t * t))
		quad(root, edge, tip, base, "aa7240" if j % 2 else "c58c4d")
		root = base
		edge = tip
	for i in range(fan_start, _paint.size()):
		_paint[i].a = 0.
	# Sweep the dorsal streamer back and fork the caudal fin into two lobes.
	var ray := Vector3(-.273, .005, 0.)
	var fork := Vector3(-.386, .005, 0.)
	var keel := Vector3(.109, .113 * side, 0.)
	var crest := keel + Y * .012 * side
	for j in range(1, 11):
		var t := j / 10.
		var lobe := sin(t * 1.51)
		var tip := Vector3(-.386 - .081 * t * t, .005 + side * .141 * lobe, .015 * lobe)
		var base := Vector3(-.273 + .021 * t, .005 + .027 * side * t, 0.)
		quad(ray, fork, tip, base, "b76138" if j % 3 else "cb8855")
		ray = base
		fork = tip
		var sail := .143 if side > 0 else .061
		var rib := .005 if j % 2 else 0.
		var sweep := Vector3(
			.109 - .414 * t + .086 * sin(PI * t),
			side * (.125 + sail * sin(3.04 * t) + rib - .034 * t - .055 * pow(t, 6.)),
			.026 * sin(t * 5.) * t
		)
		var anchor := Vector3(.109 - .34 * t, side * (.113 - .085 * t), 0.)
		quad(keel, crest, sweep, anchor, "437c8b" if j % 2 else "56949a")
		keel = anchor
		crest = sweep
	if side > 0.:
		# Long, flexible leading spine above the shorter dorsal rays.
		var start := Vector3(.081, .124, .003)
		var last := start
		var trailing := start - X * .032
		for j in range(1, 11):
			var t := j / 10.
			var next := start + Vector3(-.544 * t * t, .212 * sin(2.11 * t), .033 * t)
			var inner := next - Vector3(.034, .021, 0.) * (1. - .96 * t)
			quad(last, trailing, inner, next, "c7ae70" if j < 4 else "97c8c1")
			last = next
			trailing = inner


func _fish() -> ArrayMesh:
	_body()
	for side: float in [-1., 1.]:
		_face(side)
		_fins(side)
	return finish()


func release(region: Node3D, chapter: Dictionary) -> void:
	preload("res://shoal.gd").new("ribbon_kelp").plant(region, chapter)
	# Give the model its own pigment stream. The original mesh consumed 182
	# tint samples before the first room. Keep existing light and shoal seeds.
	var placement_seed := rng.state
	var minnow := _fish()
	rng.state = placement_seed
	for sample in 182:
		rng.randf_range(.89, 1.04)
	var fish := ShaderMaterial.new()
	fish.shader = preload("res://reef_current.gdshader")
	fish.set_shader_parameter("swell", preload("res://surfaces/swell.png"))
	fish.set_shader_parameter("geology", preload("res://surfaces/geology.png"))
	var light := ShaderMaterial.new()
	light.shader = preload("res://reef_light.gdshader")
	var beam_mesh := QuadMesh.new()
	beam_mesh.size = Vector2(5.8, 8.8)
	# The shader rotates the diameter around (-.38, 1, -.12). Include its
	# excursion on every axis, even when the source quad is edge-on.
	var axis := Vector3(-.38, 1., -.12).normalized()
	var extent := Vector3(.38, 1., .12) * beam_mesh.size.y * .5
	for i in 3:
		extent[i] += sqrt(1. - axis[i] * axis[i]) * beam_mesh.size.x * .5
	# End-on the proxy blends toward a rectangle perpendicular to the eye.
	# Its half diagonal bounds any rotation of that rectangle.
	var cap_radius := Vector2(beam_mesh.size.x, beam_mesh.size.y * .79).length() * .5
	extent = extent.max(Vector3.ONE * cap_radius)
	for room in chapter.rooms:
		if room.key not in ["refuge", "summit"] and not room.key.begins_with("room_"):
			continue
		var p: Vector2 = room.rect.get_center()
		var anchor := Vector3(p.x, 0, p.y)
		anchor.y = region.footing.height(anchor)
		var school := MultiMeshInstance3D.new()
		school.name = "Shoal"
		var mm := MultiMesh.new()
		mm.transform_format = MultiMesh.TRANSFORM_3D
		mm.use_custom_data = true
		mm.use_colors = true
		mm.mesh = minnow
		mm.instance_count = rng.randi_range(7, 11)
		var phase := rng.randf()
		for i in mm.instance_count:
			var size := rng.randf_range(.81, 1.08)
			var rest := Vector3(
				rng.randf_range(-.035, .035),
				(i % 3 - 1) * .43 + rng.randf_range(-.054, .054),
				rng.randf_range(-.035, .035)
			)
			mm.set_instance_transform(
				i, Transform3D(Basis.IDENTITY.scaled(Vector3.ONE * size), rest)
			)
			# WebGL shares the instance color and custom data attribute stream.
			# Supply white explicitly or the vertex pigments can multiply by zero.
			mm.set_instance_color(i, Color.WHITE)
			mm.set_instance_custom_data(
				i, Color(phase, float(i) / mm.instance_count, rng.randf(), rng.randf())
			)
		mm.custom_aabb = AABB(Vector3(-5.6, -1.84, -4.), Vector3(11.2, 6.34, 8.))
		school.multimesh = mm
		if room.key == "refuge":
			region.refuge_school = Refuge.new(fish, region.residents.locals, anchor)
			school.material_override = region.refuge_school.material
		else:
			school.material_override = fish
		school.position = anchor + Vector3(.28, 2.54, -.93)
		school.visibility_range_end = 29.
		region._scenery(school)
		for j in 2:
			var shaft := MeshInstance3D.new()
			shaft.mesh = beam_mesh
			shaft.position = anchor + Vector3(-3.6 + j * 6.2, 3.74, rng.randf_range(-4., -.61))
			shaft.material_override = light
			shaft.visibility_range_end = 22.
			shaft.custom_aabb = AABB(-extent, extent * 2.)
			shaft.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			region._scenery(shaft)
