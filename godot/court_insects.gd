extends "res://plaza_species.gd"
## Four independently hinged surfaces, facing +Z. Three meshes shared by a
## flight. In the beetle the front pair are hardened covers over the wings.
const TYPES := ["brin", "oren", "rook"]
const FEET := .089
const JOINT := Vector3(.038, .026, .02)


func shapes(id: String, material: Material) -> Array[Mesh]:
	var result: Array[Mesh] = []
	for i in 3:
		if i == 0:
			_body(id)
		elif id == "brin" and i == 1:
			_shell()
		else:
			_blade(id, i == 1)
		var mesh := finish()
		mesh.surface_set_material(0, material)
		result.append(mesh)
		_points.clear()
		_normals.clear()
		_paint.clear()
		_indices.clear()
	return result


func _body(id: String) -> void:
	var darter := id == "oren"
	var beetle := id == "brin"
	if darter:
		# The abdomen tapers into a dark, ringed rudder. The two large
		# compound eyes meet above the shorter thorax.
		for i in 9:
			var p := Vector3(0, .012 + .022 * sin(.46 * i), -.044 * i)
			beam(
				p,
				Vector3(0, .012 + .022 * sin(.46 * (i + 1)), -.044 * (i + 1)),
				.023 - .0011 * i,
				"127f78" if i % 2 == 0 else "233e51",
				.018 - .001 * i,
				7
			)
			beam(p, p - Z * .009, .024 - .001 * i, "eac165" if i > 6 else "45969c", -1, 7)
		_loft(
			[
				Vector4(-.08, 0, .015, .022),
				Vector4(.024, 0, .057, .054),
				Vector4(.094, .004, .042, .037),
				Vector4(.134, .006, .004, .003)
			],
			["224963", "207a75", "16303b"],
			"e1b05b",
			9
		)
	else:
		var shades := (
			["402b26", "723121", "ce7433", "2a2422", "a64520", "462825", "3a221f"]
			if beetle
			else ["170f17", "cf7530", "2c2128", "f0a630", "281819", "bc5221", "241519"]
		)
		_loft(
			[
				Vector4(-.192, 0, .003, .003),
				Vector4(-.158, .005, .057, .043),
				Vector4(-.112, .008, .078, .058),
				Vector4(-.071, .01, .081, .062),
				Vector4(-.018, .009, .074, .054),
				Vector4(.035, 0, .083, .064),
				Vector4(.09, .008, .061, .047),
				Vector4(.139, 0, .019, .024)
			],
			shades,
			"4c2b22",
			10
		)
	for s in [-1., 1.]:
		var eye := Vector3(s * .036, .021, .096)
		_eye(eye, s, .029 if darter else .018)
		for j in 3:
			var p := Vector3(s * .035, -.019, .059 - .049 * j)
			var knee := p + Vector3(s * .053, .004, .029 - .027 * j)
			var foot := Vector3(.113 * s, -FEET + .004, .129 - .12 * j)
			beam(p, knee, .011, INK, .007, 5)
			beam(knee, foot, .008, "36211f", .004, 5)
			beam(foot, foot + Vector3(s * .021, 0, .013), .004, INK, .002, 4)
			if id == "rook" and j == 2:
				# Ochre pollen baskets just behind the rear knees.
				beam(knee, knee.lerp(foot, .69), .021, "f9a425", .015, 7)
		if beetle:
			var root := Vector3(s * .031, 0, .112)
			var tine := Vector3(s * .084, .049, .212)
			beam(root, tine, .021, "7a3321", .014, 7)
			beam(tine, Vector3(.025 * s, .082, .256), .014, STRAW, .002, 6)
			beam(tine.lerp(root, .37), Vector3(.023 * s, .05, .187), .009, "c18a5f", .001, 5)
		elif not darter:
			var feeler := Vector3(s * .031, .073, .145)
			beam(eye, feeler, .006, INK, .004, 5)
			beam(feeler, feeler + Vector3(s * .045, .012, .024), .005, "b47b40", .003, 4)
			for j in 8:
				var a := j * .59
				var p := Vector3(.06 * s * cos(a), .055 * sin(a), .023)
				beam(
					p, p + Vector3(.021 * s * cos(a), .026 * sin(a), -.023), .018, "e09237", .002, 5
				)


func _shell() -> void:
	# Fold each half over the abdomen. The hinge is inboard of the shell.
	var prev := PackedVector3Array()
	for i in 9:
		var t := i / 8.
		var r := pow(maxf(0., sin(t * PI)), .48)
		var row := PackedVector3Array()
		for j in 7:
			var a := j * PI / 12.
			var x := (.036 + .057 * r) * sin(a)
			var y := .012 + (.011 + .063 * r) * cos(a)
			row.append(Vector3(x, y, .035 - .232 * t) - JOINT)
			if i and j:
				quad(
					prev[j - 1],
					prev[j],
					row[j],
					row[j - 1],
					["603121", "b65c2a", "e09948", "bc6d39", "923e28", "4d322c"][j - 1]
				)
		prev = row


func _blade(id: String, fore: bool) -> void:
	var darter := id == "oren"
	var span := .401 if darter else .294 if id == "brin" else .221
	var sweep := (.135 if fore else -.147) if darter else (.048 if fore else -.133)
	var w := .047 if darter else .071 if id == "brin" else .052
	var edge := "203d46" if darter else "7d4926"
	var membrane := "68a9a7" if darter else "bd8f60" if id == "brin" else "dfbd89"
	var prev := PackedVector3Array()
	for i in 9:
		var t := i / 8.
		var row := PackedVector3Array()
		var p := Vector3(span * t, .025 * sin(t * PI), sweep * t)
		var width := w * pow(maxf(0., sin(t * PI)), .58)
		for j in 3:
			row.append(p + Vector3(0, .009 * width / w if j == 1 else 0, width * (j - 1)))
			if i and j:
				var shade := edge if i == 8 or (darter and i == 7 and j == 2) else membrane
				quad(prev[j - 1], prev[j], row[j], row[j - 1], shade)
		if i:
			beam(prev[2], row[2], .003, edge, .0027, 4)
			if i % 2:
				beam(prev[2], row[0], .0018, edge, .001, 3)
		prev = row


static func fly(animal: Dictionary, id: String, t: float, lift: float, land: float, lateral: float) -> void:
	var body: Node3D = animal.body
	var sweep := sin(t * 1.86)
	var beat := t * (39. if id == "oren" else 49. if id == "rook" else 31.)
	var height := 1. - land
	var wing := .2 + .57 * sin(beat)
	var rear := .15 + .59 * sin(beat - 1.43)
	var fold := 1.21
	match id:
		"brin":
			# A heavy launch, then a straight low pass. Covers open before takeoff.
			fold = 0.
			wing = .54 + .038 * sweep
			rear = .16 + .81 * sin(beat)
			body.rotation.x = height * (-.41 - .13 * sweep)
		"oren":
			body.rotation.x = height * (.048 * sin(5. * t) - .12 * maxf(0., lift))
			fold = .92
		"rook":
			body.rotation.x = height * (.13 + .24 * sweep - .23 * maxf(0., lift))
	body.rotation.z = -height * atan(lateral / 9.81)
	for n in 2:
		var sign_x := 2. * n - 1.
		var front: Node3D = animal.limbs[n]
		var back: Node3D = animal.rear[n]
		front.rotation.z = sign_x * wing * height
		front.rotation.y = sign_x * (fold * land if id != "brin" else -.84 * height)
		back.rotation.z = sign_x * rear * height
		back.rotation.y = sign_x * (1.14 * land if id != "oren" else .43 * land)
