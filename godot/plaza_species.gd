extends "res://wild_carving.gd"
## Body and lift surfaces in metres, facing +Z. Primary feathers pivot beyond
## the carpal joint. All members of a flock share the same two or three meshes.
const INK := "171922"
const IVORY := "ede6ce"
const STRAW := "d99b42"
const RUST := "a1462c"
const ZERO := Vector3.ZERO
const ELBOW := Vector3(.185, .034, .028)
# Crown, mantle, breast, tips, leading coverts.
const BIRDS := {
	"alden": ["18304c", "295783", "c36b38", "203148", "3f7c99"],
	"sol": ["212531", "b4cacf", "fff9e3", "3a4249", "e6e1d8"],
	"kest": ["6e3f2b", "784d3c", "be8851", "312224", "b7743b"]
}
# Inner, middle, marginal spots, eye.
const MOTHS := {
	"mira": ["41305e", "aa4765", "fcaca1", "ffedcc"],
	"vara": ["354266", "688bb5", "b9efff", "fff8fa"]
}


func model(id: String, material: Material, tint: Color) -> Array[Mesh]:
	var bird := BIRDS.has(id)
	var meshes: Array[Mesh] = []
	for part in 3 if bird else 2:
		if bird:
			_bird(id, part, BIRDS[id])
		elif id == "fenn":
			_fish(part)
		elif part == 0:
			_insect(id)
		else:
			_wing(id, MOTHS.get(id, ["432c21", "a35129", tint.to_html(false), "f9e68b"]))
		var mesh := finish()
		mesh.surface_set_material(0, material)
		meshes.append(mesh)
		_points.clear()
		_normals.clear()
		_paint.clear()
		_indices.clear()
	return meshes


# Body sections defined from the tail to the head. Width and depth vary
# independently along the spine. The underside catches a strip of pale down.
func _loft(rows: Array, colors: Array, belly: String, n := 12):
	var last := PackedVector3Array()
	for i in rows.size():
		var r: Vector4 = rows[i]
		var rim := PackedVector3Array()
		for j in n:
			var t := TAU * j / n
			rim.append(Vector3(r.z * sin(t), r.y + r.w * cos(t), r.x))
		if i > 0:
			for j in n:
				var top := cos(TAU * (j - .5) / n)
				var hue: String = belly if top < -.32 else colors[i - 1]
				quad(last[j - 1], rim[j - 1], rim[j], last[j], hue)
		last = rim


func _eye(p: Vector3, sgn: float, r: float):
	var look := Vector3(.88 * sgn, .11, .38)
	beam(p, p + look * r * .65, r * 1.15, STRAW, r, 7)
	beam(p + look * r * .66, p + look * r * 1.17, r, INK, r * .63, 8)
	beam(
		p + look * r * 1.18 + Y * r * .29,
		p + look * r * 1.22 + Y * r * .29,
		r * .23,
		IVORY,
		.0001,
		5
	)


func _feather(a: Vector3, b: Vector3, width: float, color: String, edge: String):
	var span := a.direction_to(b)
	var dir := span.cross(Y) * width
	var mid := a.lerp(b, .52)
	var tip := a.lerp(b, .87)
	var spine := mid + Y * .006
	for side: float in [-1., 1.]:
		var f := mid + dir * side
		var g := tip + dir * side * .59
		quad(a, f, g, spine, color)
		quad(spine, g, b, spine, edge)


func _bird(id: String, part: int, p: Array):
	var kite := id == "kest"
	var tern := id == "sol"
	if part == 2:
		# Sickle wings, long pointed primaries or fingered mountain flights.
		var wrist := Vector3(.073, .009, .025)
		for i in 10:
			var u := float(i) / 9.
			var tip := Vector3(
				.204 + .10 * cos(u * PI * .83), -.011 - .05 * u, -.218 + .11 * cos(u * PI * 1.19)
			)
			if kite:
				tip = Vector3(.19 + .079 * cos(u * PI * .94), .038 * sin(u * PI), .024 - .269 * u)
			elif tern:
				tip = Vector3(.348 - .271 * u, -.061 * u, -.11 - .067 * sin(u * PI))
			_feather(
				wrist - Z * u * .093, tip, .034 if kite else .029, p[1] if i > 3 else p[3], p[3]
			)
		for i in 6:
			var u := float(i) / 5.
			_feather(-Z * u * .089, Vector3(.191 - .08 * u, .007, .02 - u * .144), .034, p[4], p[1])
		return
	if part == 1:
		for i in 9:
			var u := i / 8.
			var base := ELBOW * u + Z * .039
			var tip := base - Z * (.162 + .042 * sin(PI * u)) + X * .043
			_feather(base, tip, .027, p[1], p[3])
			_feather(base + Y * .009, base - Z * .109 + X * .084 + Y * .014, .032, p[4], p[1])
		beam(Z * .058, ELBOW + Vector3(.067, .008, .025), .028, p[1], .014)
		return
	_loft(
		[
			Vector4(-.269, .037, .007, .008),
			Vector4(-.147, .019, .043, .041),
			Vector4(-.059, .0, .06, .065),
			Vector4(.058, .0, .071, .079),
			Vector4(.113, .018, .058, .069),
			Vector4(.13, .049, .063, .058),
			Vector4(.17, .06, .061, .052),
			Vector4(.199, .064, .039, .032),
			Vector4(.22, .051, .008, .006)
		],
		[p[1], p[1], p[1], p[1], p[2], p[0], p[0], p[0]],
		IVORY
	)
	var nose := Vector3(0, .035, .258 if kite else .304 if tern else .251)
	beam(Vector3(0, .056, .18), nose, .027, STRAW if kite else RUST if tern else INK, .004, 7)
	if kite:
		beam(nose - Z * .008, nose - Y * .024, .009, INK, .001)
	for s: float in [-1., 1.]:
		_eye(Vector3(.049 * s, .073, .175), s, .012)
		beam(Vector3(s * .055, .086, .173), Vector3(s * .057, .084, .112), .006, p[2], .001)
		# Forked swallow tail, shorter rudder on a soaring kite.
		for j in 5:
			var u := float(j) / 4.
			var tip := Vector3(
				s * (.014 + u * .106), .027 + u * .025, -.287 - u * u * (.016 if kite else .116)
			)
			_feather(Vector3(.018 * s, .02, -.109), tip, .021, p[1], p[3])
		var ankle := Vector3(.026 * s, -.088, -.065)
		beam(Vector3(s * .024, -.05, -.019), ankle, .007, STRAW, .004, 5)
		for toe in [-1., 1.]:
			beam(ankle, ankle + Vector3(.012 * toe, -.004, .033), .004, INK, .001, 4)


func _flank(r: Vector4, angle: float) -> Vector3:
	var height := cos(angle)
	return Vector3(r.z * sin(angle) * (1. - .18 * maxf(0., height)), r.y + r.w * height, r.x)


func _scales(sections: Array) -> void:
	var rows: Array[Vector4] = []
	for i in sections.size() - 1:
		for j in 4:
			rows.append(sections[i].lerp(sections[i + 1], j * .25))
	rows.append(sections.back())
	var sides := 36
	for i in rows.size():
		var row: Vector4 = rows[i]
		for j in sides:
			var a := TAU * j / sides
			var p := _flank(row, a)
			var along := _flank(rows[mini(i + 1, rows.size() - 1)], a) - _flank(rows[maxi(0, i - 1)], a)
			var around := _flank(row, a + .01) - _flank(row, a - .01)
			var h := cos(a)
			var band := p.z + .023 * h + .018 * h * h
			var ink := paint("26949a").lerp(paint("133252"), smoothstep(-.6, .55, h))
			var bars := minf(absf(band + .069), absf(band - .074))
			ink = ink.lerp(paint("10223e"), 1. - smoothstep(.008, .032, bars))
			ink = ink.lerp(paint("db9951"), smoothstep(.095, .154, band))
			ink = ink.lerp(paint("d9ddb6"), 1. - smoothstep(-.86, -.22, h))
			var stripe := absf(h - .16 - .07 * sin(23. * p.z))
			ink = ink.lerp(paint("ecc980"), .89 * (1. - smoothstep(.015, .128, stripe)))
			if absf(h) < .69 and p.z < .096 and i % 3 == (j % 2):
				ink = ink.lerp(paint("97cfd0"), .085)
			_points.append(p)
			_normals.append(along.cross(around).normalized())
			_paint.append(ink)
			if i > 0:
				var b := i * sides + j
				var c := i * sides + (j + 1) % sides
				_indices.append_array([b - sides, c, b, b - sides, c - sides, c])
	var last := (rows.size() - 1) * sides
	for j in range(1, sides - 1):
		_indices.append_array([0, j + 1, j, last, last + j, last + j + 1])


func _fish(part: int):
	if part == 1:
		for s: float in [-1., 1.]:
			var root := Vector3(0, 0, .004)
			var tip := Vector3(0, 0, -.096)
			for i in 10:
				var t := float(i + 1) / 10.
				var base := Vector3(0, s * .011 * t, .004)
				var edge := Vector3(0, s * .136 * t, -.096 - .086 * t * t)
				quad(root, tip, edge, base, "67372b" if i == 9 else "f3ad32" if i % 3 else "ce6525")
				root = base
				tip = edge
		return
	_scales(
		[
			Vector4(-.148, 0, .009, .014),
			Vector4(-.115, 0, .03, .05),
			Vector4(-.083, .001, .043, .083),
			Vector4(-.059, .004, .053, .101),
			Vector4(-.029, .007, .061, .116),
			Vector4(.014, .013, .069, .125),
			Vector4(.047, .015, .069, .122),
			Vector4(.078, .014, .066, .114),
			Vector4(.118, .006, .058, .085),
			Vector4(.141, .004, .047, .071),
			Vector4(.164, .002, .034, .056),
			Vector4(.199, -.013, .005, .008)
		]
	)
	for side: float in [-1., 1.]:
		var base := Vector3(0, side * .092, .084)
		var edge := Vector3(0, side * .111, .084)
		for i in 16:
			var t := float(i + 1) / 16.
			var spine := Vector3(0, side * (.092 - .08 * t * t), .084 - .218 * t)
			var ray := Vector3(0, side * (.107 + .058 * sin(PI * pow(t, .72)) - .043 * t * t), .084 - .24 * t)
			var rim := edge.lerp(base, .12)
			var next := ray.lerp(spine, .12)
			quad(base, rim, next, spine, "1b6a7a" if i % 3 else "37959c")
			quad(rim, edge, ray, next, "e9be6c")
			base = spine
			edge = ray
	for side: float in [-1., 1.]:
		_eye(Vector3(.039 * side, .027, .137), side, .018)
		quad(
			Vector3(.067 * side, .034, .053),
			Vector3(.13 * side, -.034, -.032),
			Vector3(.099 * side, -.052, -.04),
			Vector3(.061 * side, -.011, .039),
			"e18520"
		)


func _insect(id := ""):
	_loft(
		[
			Vector4(-.122, 0, .003, .004),
			Vector4(-.04, 0, .018, .015),
			Vector4(.006, 0, .023, .021),
			Vector4(.043, .003, .018, .02),
			Vector4(.067, .005, .016, .018),
			Vector4(.083, .003, .005, .007)
		],
		["3a2f26", "544439", INK, "473428", INK],
		"ad7e48",
		7
	)
	for s: float in [-1., 1.]:
		if MOTHS.has(id):
			var hue: String = MOTHS[id][0]
			for i in 3:
				var hip := Vector3(.011 * s, -.011, .031 - .023 * i)
				var knee := hip + Vector3(.018 * s, -.009, .018 - .016 * i)
				var toe := knee + Vector3(.01 * s, -.029, .011 - .017 * i)
				beam(hip, knee, .0036, hue, .0026, 4)
				beam(knee, toe, .0026, INK, .0017, 4)
		var a := Vector3(.01 * s, .009, .062)
		var b := Vector3(.032 * s, .047, .112)
		var tip := Vector3(.074 * s, .057, .157)
		beam(a, b, .0028, INK, .002, 4)
		beam(b, tip, .002, INK, .002, 4)
		beam(tip, tip + Z * .014, .0045, INK, .001, 5)
		_eye(Vector3(s * .011, .012, .06), s, .006)


func _wing(id: String, p: Array):
	# Broad forewing and lobed hindwing. The bands share every boundary
	# vertex, so even an edge-on view cannot separate an eyespot from its wing.
	for front in [false, true]:
		var base := Vector3(-.018, .0, .03 if front else -.018)
		var border := PackedVector3Array()
		for i in 15:
			var t := float(i) / 14.
			var a := lerpf(-.33, 1.21, t) if front else lerpf(-1.48, -.22, t)
			var span := .217 + .117 * sin(PI * t) if front else .126 + .116 * sin(PI * t)
			if id == "mira" and not front:
				span += .103 * exp(-pow((t - .285) * 16., 2.))
			if id == "vara" and front:
				span += .092 * pow(t, 2)
			if i % 2 == 0:
				span -= .016
			var rim := (
				base
				+ Vector3(
					cos(a) * span,
					.037 * sin(PI * t) + (.018 if front else -.018),
					sin(a) * span * .79
				)
			)
			border.append(rim)
		for i in 14:
			var a := border[i]
			var b := border[i + 1]
			var inner: Vector3 = base.lerp(a, .36)
			var peer: Vector3 = base.lerp(b, .36)
			quad(base, inner, peer, base, p[0])
			var tip := base.lerp(a, .77)
			var next := base.lerp(b, .77)
			quad(inner, tip, next, peer, p[1])
			quad(tip, a, b, next, INK)
			beam(base, a, .0022, p[0], .001, 4)
			if i % 2:
				_spot(base.lerp(a, .891), a - base, .009, p[2])
			if i == 9 or (not front and i == 5):
				_spot(base.lerp(a, .66), a - base, .027, INK)
				_spot(base.lerp(a, .66) + Y * .001, a - base, .016, p[3])


func _spot(p: Vector3, d: Vector3, r: float, color: String):
	var u := d.normalized() * r
	var v := d.normalized().cross(Y) * r * .8
	for i in 8:
		var a := TAU * i / 8.
		var b := TAU * (i + 1) / 8.
		quad(
			p + Y * .001,
			p + u * cos(a) + v * sin(a),
			p + u * cos(b) + v * sin(b),
			p + Y * .001,
			color
		)
