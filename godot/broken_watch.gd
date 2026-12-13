extends "res://wild_carving.gd"
## The old toll crossing. The buried road and scattered cargo are dressing
## only. Heights on the road stay between the Vale soil and the walking plane.
const STONE := ["625d56", "76695b", "736e64", "766a60", "655f5c", "514f4d", "676258"]
const PLANK := ["704023", "854e2c", "995d34", "ae7340"]


func build(region: Node3D, origin: Vector3, gate: Vector3) -> void:
	_pave()
	_mount(region, origin, "OldEastRoad", region.materials.ExteriorRock)
	_banks(region, origin)
	var grass = get_script().new("Bent fescue")
	grass._fescue(region, origin)
	var wreck = get_script().new("Spilled consignment")
	wreck._spill()
	wreck._mount(region, origin + Vector3(2.2, 0., -3.1), "LostConsignment", region.materials.Craft)
	if gate.is_finite():
		var doors = get_script().new("Toll arch")
		doors._doors()
		doors._mount(region, gate + Z * 1.55, "WatchDoors", region.materials.Craft)
	region.materials.Ground.set_shader_parameter("toll", Vector2(origin.x, origin.z))


func _mount(region: Node3D, origin: Vector3, label: String, surface: Material) -> void:
	var node := MeshInstance3D.new()
	node.name = label
	node.mesh = finish()
	node.material_override = surface
	node.position = origin
	node.visibility_range_end = 38.
	node.visibility_range_end_margin = 4.
	if label == "OldEastRoad":
		node.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	elif label == "LostConsignment":
		preload("res://harvest_contact.gd").attach(node)
	region.add_child(node)


func _pave() -> void:
	# Missing courses along both wheel tracks. Narrower kerbs survive in
	# islands on the verge, then give way to the younger Raven Trail.
	for row in range(-3, 4):
		var x := -16. + rng.randf()
		while x < 8.:
			var length := rng.randf_range(.46, .93)
			var z := row * .42 + .25 * sin(x * .51) + rng.randf_range(-.026, .026)
			var wear := sin(x * 1.74 + row * .5) * .18 + cos(x * .85) * .18
			var loss := .43 if abs(row) == 2 else .15
			if rng.randf() > loss + wear + smoothstep(5., 8., x) + smoothstep(12., 16., -x):
				_flag(x + length * .5, z, length, .4, abs(row) == 3)
			x += length + .023
	# A second, more fragmented run leads up to the arch.
	for row in range(-2, 3):
		for i in range(-8, 13):
			if abs(i) < 3 or rng.randf() < absf(i) * .052:
				continue
			var z := .65 * i + (.15 if row % 2 else 0.)
			_flag(4. + row * .47 + sin(z * .65) * .17, z, .43, .61, abs(row) == 2)


func _flag(x: float, z: float, w: float, d: float, edge: bool) -> void:
	# Clipped corners, a shallow bevel, and darker iron-stained sides.
	var center := Vector3(x, rng.randf_range(-.011, -.003), z)
	var tint: String = STONE[rng.randi() % STONE.size()]
	if edge and rng.randf() < .41:
		tint = "4c4f36"
	var ring := PackedVector3Array()
	for corner in [Vector2(-1, -1), Vector2(1, -1), Vector2(1, 1), Vector2(-1, 1)]:
		var a := Vector3(corner.x * w, 0., corner.y * d) * .5
		var b := Vector3(a.x * rng.randf_range(.45, .87), 0., a.z)
		var c := Vector3(a.x, 0., a.z * rng.randf_range(.39, .84))
		var flip: bool = corner.x == corner.y
		ring.append(c if flip else b)
		ring.append(b if flip else c)
	for i in ring.size():
		var a := center + ring[i - 1]
		var b := center + ring[i]
		var c := center + ring[i] * 1.04 - Y * .021
		var d0 := center + ring[i - 1] * 1.04 - Y * .021
		quad(center, a, b, center, tint)
		quad(a, d0, c, b, "494034" if not edge else "535239")


# This single clearing is smaller than two batch cells across. Keep one
# instance group per plant species instead of splitting at four grid lines.
func _cluster(
	region: Node3D, kind: String, x: float, z: float, size: float, yaw: float, h := 0.
) -> void:
	var key := [kind, "watch"]
	if not region.batches.has(key):
		region.batches[key] = []
	var basis := Basis(Y, yaw).scaled(Vector3.ONE * size)
	region.batches[key].append(Transform3D(basis, Vector3(x, h, z)))


func _banks(region: Node3D, origin: Vector3) -> void:
	for bank in [
		Vector2(.7, -3.9),
		Vector2(6.63, -5.8),
		Vector2(-3.7, 4.5),
		Vector2(7.4, 3.9),
		Vector2(-7.4, -2.8)
	]:
		for j in 11:
			var size := rng.randf_range(.08, .4) * (1.45 if j == 0 else 1.)
			var angle := TAU * rng.randf()
			var x: float = origin.x + bank.x + cos(angle) * .14 * j
			var z: float = origin.z + bank.y + sin(angle) * .08 * j
			_cluster(region, "Slate", x, z, size, angle, -.064)
			if (
				j % 3 == 1
				and Vector2(x - origin.x, z - origin.z).distance_to(Vector2(2.2, -3.1)) > 1.55
			):
				_cluster(region, "Fern", x + .19, z + .32, .86, angle)
	for i in 56:
		var s := 1. if i % 2 else -1.
		var x := rng.randf_range(-12., 8.)
		var z := s * rng.randf_range(1.9, 4.9)
		if (
			absf(x - 4.) < 1.6
			or absf(x) < 1.5
			or Vector2(x, z).distance_to(Vector2(2.2, -3.1)) < 1.7
		):
			continue
		for j in 4:
			var kind: String = ["Clover", "Tuft", "Fern", "Pebbles"][j]
			var p := (
				origin + Vector3(x + rng.randf_range(-.58, .58), 0., z + rng.randf_range(-.42, .42))
			)
			_cluster(region, kind, p.x, p.z, rng.randf_range(.48, .96), rng.randf() * TAU)


func _fescue(region: Node3D, origin: Vector3) -> void:
	# A small shared bent clump, multiplied along the worn shoulders.
	for i in 15:
		var axis := X.rotated(Y, i * 2.4)
		var cross := Y.cross(axis) * rng.randf_range(.009, .022)
		var foot := axis * rng.randf_range(.01, .094) - Y * .024
		var h := rng.randf_range(.092, .252)
		var mid := foot + axis * .043 + Y * h * .63
		var tip := mid + axis * .081 + Y * h * .37
		quad(foot - cross, foot + cross, mid + cross * .55, mid - cross * .55, "697034")
		quad(
			mid - cross * .55,
			mid + cross * .55,
			tip,
			mid - cross * .55,
			"b1a34c" if i % 4 == 0 else "7e8636"
		)
	var kind := "WatchFescue"
	for i in _normals.size():
		_normals[i] = (_normals[i] + Y * 1.6).normalized()
	region.library[kind] = finish()
	for i in 160:
		var x := rng.randf_range(-13., 8.)
		var z := rng.randf_range(1.68, 5.85) * (-1. if i % 2 else 1.)
		if absf(x - 4.) < 1.45 or Vector2(x, z).distance_to(Vector2(2.2, -3.1)) < 1.2:
			continue
		for j in 3:
			var q := Vector2(x, z) + Vector2.from_angle(rng.randf() * TAU) * (.21 * j)
			_cluster(
				region,
				kind,
				origin.x + q.x,
				origin.z + q.y,
				rng.randf_range(.39, 1.2),
				rng.randf() * TAU
			)


func _spill() -> void:
	for i in 5:
		slab(
			Vector3(.03 * i, .055 + .012 * i, .17 * i - .32),
			Vector3(1.42, .092, .156),
			PLANK[i % 4],
			-.31 + .03 * i,
			.09
		)
	for i in [-1., 1.]:
		slab(Vector3(i * .53, .14, .04), Vector3(.1, .12, .93), "4b3324", -.21)
	# Wheel canted against the axle. One rim segment is missing.
	var hub := Vector3(-.48, .55, .51)
	var axis := Vector3(.94, 0, -.342)
	var up := Vector3(-.093, .962, -.257)
	var axle := axis.cross(up).normalized()
	beam(hub - axle * .35, hub + axle * .21, .1, "483329", .098, 9)
	_pigment(hub + axle * .12, hub + axle * .18, .15, "c89442", .15, 10)
	for i in 20:
		var a := TAU * i / 20.
		var b := TAU * (i + 1) / 20.
		var u := axis * cos(a) + up * sin(a)
		var v := axis * cos(b) + up * sin(b)
		if i < 2:
			continue
		beam(hub + u * .49, hub + v * .49, .052, "aa6939", .052, 5)
		_pigment(hub + u * .54, hub + v * .54, .023, "45515c", .023, 4)
		if i % 2 == 0:
			beam(hub, hub + u * .49, .033, "925831", .025, 5)
	# Spools and a trailing arc of copper.
	for i in 3:
		var p := Vector3(.33, .19 + i * .045, .016)
		for j in 14:
			_pigment(
				p + X.rotated(Y, TAU * j / 14.) * .23,
				p + X.rotated(Y, TAU * (j + 1) / 14.) * .23,
				.031,
				"b6793a",
				.03,
				5
			)
	rope(Vector3(.48, .28, .18), Vector3(.83, .003, .37), .041, .016, "d98847")
	for i in 3:
		var p := Vector3(.14 + .36 * i, .038, .75 + .1 * sin(i * 4.))
		var a := X.rotated(Y, [1.1, 3.7, 2.25][i])
		beam(p, p + a * .15, .055, "235887", .047, 8)
		_pigment(p, p + a * .017, .055, "218eab", .055, 8)
		_pigment(p + a * .15, p + a * .18, .047, "588ed2", .021, 8)
		_pigment(p + a * .18, p + a * .225, .021, "588ed2", .022, 8)
		beam(p + a * .225, p + a * .24, .017, "bd8744", .017, 6)


# Region craft materials recognise exact linear vertex pigments. Keep the
# random face variation for stone and timber only.
func _pigment(a: Vector3, b: Vector3, r: float, pigment: String, tip: float, n: int) -> void:
	var start := _paint.size()
	beam(a, b, r, pigment, tip, n)
	var rgb := Color(pigment)
	var exact := Color(pow(rgb.r, 2.2), pow(rgb.g, 2.2), pow(rgb.b, 2.2))
	for i in range(start, _paint.size()):
		_paint[i] = exact


func _doors() -> void:
	# Recessed into the existing blocked arch. The braces rise from the
	# outside hinges. Each of the two leaves has a bronze ring pull.
	for side in [-1., 1.]:
		for i in 6:
			var x: float = side * (.103 + i * .182)
			var h := 3.08 + sqrt(1.26 * 1.26 - x * x)
			slab(Vector3(x, h * .5, 0), Vector3(.173, h, .094), PLANK[i % 3])
		for y in [.42, 1.55, 2.78]:
			slab(Vector3(side * .57, y, .087), Vector3(1.1, .131, .104), "493025")
			for i in 4:
				var p := Vector3(side * (.15 + .27 * i), y, .14)
				_pigment(p, p + Z * .047, .033, "b6793a", .019, 6)
		slab(Vector3(side * .55, 2.15, .08), Vector3(1.32, .103, .088), "5b3927", 0., -side * .86)
		slab(Vector3(side * .06, 1.57, .086), Vector3(.087, 3.1, .09), "422e22")
		var center := Vector3(side * .21, 1.23, .19)
		_pigment(center - Z * .15, center, .076, "c89442", .058, 8)
		for i in 10:
			var a := TAU * i / 10.
			var b := TAU * (i + 1) / 10.
			_pigment(
				center + Vector3(sin(a), cos(a) - 1., 0) * .116,
				center + Vector3(sin(b), cos(b) - 1., 0) * .116,
				.022,
				"b6793a",
				.022,
				6
			)
