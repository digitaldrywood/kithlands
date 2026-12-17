extends "res://wild_carving.gd"
## One surface for the streamed relic. The lock faces +Z, as on the valley cache.
const BRASS := "c89442"
const STEEL := "45515c"
const COPPER := "b6793a"
const GILT := "ffc468"
const PEARL := "a8f6ed"
const EMBER := "e98548"
const OPENING := "211922"
const SPRING := Vector3(0., .49, 0.)
const BOARDS := 11
const HINGE := Vector3(0., .49, -.393)
var _planks: Array


# Preserve the Craft shader's exact alloy and glass pigments. Only the timber,
# stone and shell take the random tint applied by the carving tools.
func quad(a: Vector3, b: Vector3, c: Vector3, d: Vector3, color: String) -> void:
	var first := _paint.size()
	super.quad(a, b, c, d, color)
	if color in _planks:
		# Mark wood independently of its stain, including blue-green boards.
		for i in range(first, _paint.size()):
			_paint[i].a = .5
	elif color in [BRASS, STEEL, COPPER, GILT, PEARL, EMBER]:
		var pigment := Color(color)
		var exact := Color(pow(pigment.r, 2.2), pow(pigment.g, 2.2), pow(pigment.b, 2.2))
		for i in range(first, _paint.size()):
			_paint[i] = exact


func _wood(id: String) -> Array:
	if id == "rook":
		return ["542a20", "713921", "643220", "48231b"]
	if id == "fenn":
		return ["3a6265", "305357", "42696a", "355964"]
	if id == "watch":
		return ["6d3823", "915634", "7c422a", "47271c"]
	return ["71432b", "804e32", "663d2a", "78482f"]


func build(id: String) -> ArrayMesh:
	var strap := COPPER if id == "rook" else BRASS
	var wood := _wood(id)
	_planks = wood
	# Recess the carcase so the plank seams are dark from every angle.
	slab(Y * .272, Vector3(1.09, .416, .73), OPENING)
	for i in 3:
		slab(Y * (.152 + .118 * i), Vector3(1.124, .109, .77), wood[i])
	slab(Y * .083, Vector3(1.16, .062, .8), STEEL)
	slab(Y * .115, Vector3(1.15, .012, .795), strap)
	slab(Y * .459, Vector3(1.16, .053, .802), STEEL)
	slab(Y * .493, Vector3(1.17, .019, .806), strap)
	_lid(wood, strap)
	_fittings(strap)
	_hasp(id, strap)
	return finish()


func contents(coins: bool) -> ArrayMesh:
	_planks = []
	slab(Y * .234, Vector3(.956, .174, .601), "512e27")
	slab(Y * .313, Vector3(.935, .038, .59), "843d37")
	for side: float in [-1., 1.]:
		var start := Vector3(-.448, .404, side * .135)
		beam(start, start + X * .404, .081, "cfa97a", .081, 10)
		for offset: float in [.09, .311]:
			var band := start + X * offset
			beam(band, band + X * .031, .086, "60342a", .086, 10)
			slab(band + Vector3(.016, .086, 0.), Vector3(.051, .012, .051), BRASS)
	if coins:
		for i in 6:
			var stack := Vector3(.112 + .217 * (i % 2), .332, (floorf(i * .5) - 1.) * .19)
			for j: int in [3, 5, 2, 4, 3, 1][i]:
				var base := stack + Y * j * .026 + X * sin(i + j) * .009
				beam(base, base + Y * .021, .082, BRASS, .082, 10)
				beam(base + Y * .021, base + Y * .026, .082, GILT, .072, 10)
	else:
		slab(Vector3(.219, .397, 0.), Vector3(.428, .14, .515), "285364")
		for side: float in [-1., 1.]:
			slab(Vector3(.219, .4, .134 * side), Vector3(.437, .148, .043), "9f5e36")
		slab(Vector3(.219, .467, 0.), Vector3(.054, .016, .52), "c28b4c")
	return finish()


func watch_body(id := "watch") -> ArrayMesh:
	_planks = _wood(id)
	var strap := COPPER if id == "rook" else BRASS
	slab(Y * .083, Vector3(1.16, .062, .8), STEEL)
	slab(Y * .115, Vector3(1.15, .012, .795), strap)
	for i in 6:
		slab(Vector3((i - 2.5) * .171, .13, 0.), Vector3(.166, .03, .66), _planks[3])
	for side: float in [-1., 1.]:
		for i in 3:
			var y := .171 + .109 * i
			slab(Vector3(0., y, side * .351), Vector3(1.124, .106, .068), _planks[i])
			slab(Vector3(side * .527, y, 0.), Vector3(.07, .106, .635), _planks[i])
		slab(Vector3(0., .459, side * .36), Vector3(1.16, .053, .082), STEEL)
		slab(Vector3(side * .539, .459, 0.), Vector3(.082, .053, .64), STEEL)
		slab(Vector3(0., .49, side * .362), Vector3(1.17, .015, .082), strap)
		slab(Vector3(side * .544, .49, 0.), Vector3(.082, .015, .642), strap)
		var hinge := HINGE + X * side * .387
		beam(hinge - X * .086, hinge + X * .086, .039, strap, .039, 10)
	_fittings(strap)
	return finish()


func watch_lid(id := "watch") -> ArrayMesh:
	_planks = _wood(id)
	var strap := COPPER if id == "rook" else BRASS
	_lid(_planks, strap)
	_hasp(id, strap)
	for i in 7:
		slab(Vector3(0., .521, (i - 3) * .101), Vector3(1.12, .045, .098), _planks[3])
	for side: float in [-1., 1.]:
		slab(Vector3(.387 * side, .496, 0.), Vector3(.061, .018, .74), STEEL)
		for z: float in [-.29, 0., .29]:
			var p := Vector3(.387 * side, .488, z)
			beam(p, p - Y * .007, .017, GILT, .013, 8)
	beam(SPRING + Y * .012, SPRING - Y * .012, .176, BRASS, .169, 16)
	beam(SPRING - Y * .012, SPRING - Y * .023, .149, "972e23", .143, 16)
	for i in 8:
		var ray := Z.rotated(Y, i * PI * .25)
		var start := SPRING - Y * .025
		beam(start, start + ray * (.134 if i % 2 == 0 else .084), .028, GILT, .003, 4)
	for i in _points.size():
		_points[i] -= HINGE
	return finish()


func _fittings(strap: String) -> void:
	for side: float in [-1., 1.]:
		var x := side * .387
		for face: float in [-1., 1.]:
			slab(Vector3(x, .046, face * .315), Vector3(.162, .092, .153), STEEL)
			slab(Vector3(x, .295, face * .398), Vector3(.092, .435, .036), strap)
			for h: float in [.123, .287, .426]:
				_stud(Vector3(x, h, face * .416), Z * face, .019, GILT)
		_handle(side, strap)
	_lock(strap)


func _hasp(id: String, strap: String) -> void:
	# The hasp wraps over the lip and returns into the third lid plank.
	# Its inclined face backs the regional crest above the lock.
	var heel := Vector3(0., .495, .411)
	var bend := Vector3(0., .668, .339)
	beam(heel, bend, .029, STEEL, .029, 6)
	beam(bend, Vector3(0., .696, .238), .029, STEEL, .029, 6)
	match id:
		"fenn":
			_scallop()
		"rook":
			_kiln()
		_:
			_stud(Vector3(0., .576, .384), Vector3(0., .4, .917).normalized(), .084, strap)


func _arc(a: float, offset: float) -> Vector3:
	return SPRING + Vector3(0., sin(a) * (.296 + offset), cos(a) * (.393 + offset))


func _lid(wood: Array, strap: String) -> void:
	for i in BOARDS:
		var a := PI * i / BOARDS
		var b := PI * (i + 1) / BOARDS
		var u := _arc(a, -.018)
		var v := _arc(b, -.018)
		var edge := X * .565
		quad(u - edge, v - edge, v + edge, u + edge, OPENING)
		# Each plank has a narrow bevel across both long edges.
		var p := _arc(a + .014, 0.)
		var q := _arc(b - .014, 0.)
		quad(u - edge, p - edge, p + edge, u + edge, wood[2])
		quad(p - edge, q - edge, q + edge, p + edge, wood[i % wood.size()])
		quad(q - edge, v - edge, v + edge, q + edge, wood[0])
		for side: float in [-1., 1.]:
			var end := edge * side
			quad(SPRING + end, u + end, v + end, SPRING + end, wood[1])
			quad(u + end, p + end, q + end, v + end, wood[2])
			# Raised bands follow the same ellipse as the stave tops.
			var x := X * side * .387
			var w := X * .046
			var m := _arc(a, .023) + x
			var n := _arc(b, .023) + x
			quad(m - w, n - w, n + w, m + w, strap)
			quad(m - w, u + x - w, v + x - w, n - w, STEEL)
			quad(m + w, n + w, v + x + w, u + x + w, STEEL)
			if i % 3 == 2:
				_stud((m + n) * .5, X.cross(n - m).normalized(), .022, GILT)


func _stud(at: Vector3, normal: Vector3, radius: float, color: String) -> void:
	var axis := normal.cross(Y).normalized() * radius
	var tip := at + normal * radius * .58
	var last := at + axis
	for i in 8:
		var next := at + axis.rotated(normal, TAU * (i + 1) / 8.)
		quad(tip, next, last, tip, color)
		last = next


func _handle(side: float, strap: String) -> void:
	# A suspended bail with a clear opening under the hinge.
	var center := Vector3(.579 * side, .346, 0.)
	for face: float in [-1., 1.]:
		var pin := center + Z * .122 * face
		slab(pin, Vector3(.042, .098, .07), strap)
		_stud(pin + X * .021 * side, X * side, .023, GILT)
		beam(pin, pin - Y * .093, .017, STEEL, .017, 5)
	var last := center - Y * .093 + Z * .122
	for i in 6:
		var t := PI * (i + 1) / 6.
		var next := center - Y * (.093 + .055 * sin(t)) + Z * .122 * cos(t)
		beam(last, next, .019, strap, .019, 5)
		last = next


func _lock(strap: String) -> void:
	var plate := Vector3(0., .401, .431)
	slab(plate - Z * .034, Vector3(.214, .224, .062), STEEL)
	# Follow the ward around the full brass plate. The dark back is below
	# the lip and the side walls of the keyway are visible at grazing angles.
	var cut := [
		Vector2(-.016, -.006), Vector2(-.033, .015), Vector2(-.023, .043),
		Vector2(0., .053), Vector2(.023, .043), Vector2(.033, .015),
		Vector2(.016, -.006), Vector2(.028, -.061), Vector2(-.028, -.061)
	]
	var rim := [
		Vector2(-.097, -.047), Vector2(-.097, .052), Vector2(-.065, .094),
		Vector2(0., .103), Vector2(.065, .094), Vector2(.097, .052),
		Vector2(.097, -.047), Vector2(.05, -.106), Vector2(-.05, -.106)
	]
	for i in cut.size():
		var a := plate + Vector3(cut[i - 1].x, cut[i - 1].y, .021)
		var b := plate + Vector3(cut[i].x, cut[i].y, .021)
		var c := plate + Vector3(rim[i].x, rim[i].y, 0.)
		var d := plate + Vector3(rim[i - 1].x, rim[i - 1].y, 0.)
		quad(a, d, c, b, strap)
		quad(a, b, b - Z * .022, a - Z * .022, OPENING)
	slab(plate - Z * .003, Vector3(.083, .136, .004), OPENING)
	for side: float in [-1., 1.]:
		_stud(plate + X * .065 * side + Z * .014, Z, .014, GILT)


func _scallop() -> void:
	# Alternating shell facets form a scalloped fan around a nacre boss.
	var hinge := Vector3(0., .506, .431)
	for i in 9:
		var a := (i - 4.5) * .265
		var b := a + .265
		var u := hinge + Vector3(.215 * sin(a), .19 * cos(a), -.072 * cos(a))
		var v := hinge + Vector3(.215 * sin(b), .19 * cos(b), -.072 * cos(b))
		var fold := (u + v) * .5 + Vector3(0., .015, .024)
		quad(hinge, u, fold, hinge, "e1b795")
		quad(hinge, fold, v, hinge, "a26862")
	var pearl := hinge + Y * .058 + Z * .013
	_stud(pearl, Z, .068, BRASS)
	_stud(pearl + Z * .023, Z, .054, PEARL)


func _kiln() -> void:
	# Charred spires around a cut ember, with copper visible in the seams.
	var base := Vector3(0., .505, .424)
	for i in range(-2, 3):
		var h := .224 - absf(i) * .052
		var root := base + X * i * .039
		var tip := root + Vector3(.039 * i, h, -.37 * h)
		var ridge := root.lerp(tip, .65) + Z * .042
		quad(root - X * .022, tip, ridge, root - X * .022, "504553")
		quad(root + X * .022, ridge, tip, root + X * .022, "322d39")
		beam(root, tip, .009, COPPER, .004, 4)
	_stud(base + Y * .073 + Z * .026, Z, .076, GILT)
	_stud(base + Y * .073 + Z * .055, Z, .052, EMBER)
