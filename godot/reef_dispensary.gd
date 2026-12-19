extends "res://wild_carving.gd"
## Local addition to fennTrace9. Its uprights are ±.59 m and the lintel
## ends at y=1.673. The walk-up edge is .66 m in front of the shelf.
const GOLD := "c89442"
const BRONZE := "b6793a"
const PEARL := "a8f6ed"
const GREEN := "55c2a2"
const SEA := "218eab"
const VIOLET := "7659a9"
const OAK := "65412d"
const SHELL := 1
const HERB := 2


static func model(stage: int, choice := 0) -> ArrayMesh:
	if stage < 1:
		return ArrayMesh.new()
	var shop := new("fenn-dispensary")
	shop._remedy()
	if stage >= 2:
		shop._seal(choice)
	if stage >= 3:
		shop._shipment(choice)
	return shop.finish()


# The shared Craft shader recognizes fixed linear pigment values for
# glass and metal. Leave the carving's mottling on shells, wood and cork.
func _glaze(first: int, pigment: String) -> void:
	var c := Color(pigment)
	var exact := Color(pow(c.r, 2.2), pow(c.g, 2.2), pow(c.b, 2.2))
	for i in range(first, _paint.size()):
		_paint[i] = exact


func _turned(a: Vector3, b: Vector3, r: float, pigment: String, tip := -1., sides := 8) -> void:
	var first := _paint.size()
	beam(a, b, r, pigment, tip, sides)
	_glaze(first, pigment)


func _remedy() -> void:
	# The apprentice's empty scallop trays become the foundations of the
	# shipping counter. A single violet antidote stands in the west shell.
	for sign_x: float in [-1., 1.]:
		var foot := Vector3(.999 * sign_x, -.054, .008)
		beam(foot, foot + Y * .168, .344, "325568", .305, 10)
		_turned(foot + Y * .143, foot + Y * .192, .324, BRONZE, .342, 10)
		var hinge := foot + Y * .196 - Z * .17
		for i in 14:
			var a := (i - 7) * .197
			var b := (i - 6) * .197
			var left := X * sin(a) * .368 + Z * cos(a) * .59
			var right := X * sin(b) * .368 + Z * cos(b) * .59
			var u := hinge + left + Y * (.144 + .041 * (i % 2))
			var v := hinge + right + Y * (.144 + .041 * ((i + 1) % 2))
			var inner := hinge + left * .63 + Y * .034
			var outer := hinge + right * .63 + Y * .034
			quad(hinge, inner, outer, hinge, "e1b8a0" if i % 2 else "d19486")
			quad(inner, u, v, outer, "c77c77" if i % 2 else "ae646a")
			beam(u, v, .021, "ffe6bd", .024, 5)
			if i % 2 == 0:
				beam(hinge, inner, .011, "efd1a5", .021, 4)
				beam(inner, u, .022, "efd1a5", .013, 4)
		# A splayed fan at the hinge catches light above the tray.
		for i in 10:
			var a := (i - 5) * .267
			var b := (i - 4) * .267
			var edge := hinge + (X * sin(a) + Y * cos(a)) * .39 - Z * .112
			var next := hinge + (X * sin(b) + Y * cos(b)) * .39 - Z * .112
			var rib := (edge + next) * .5 + Y * .026 + Z * .053
			quad(hinge, edge, rib, hinge, "e0a798")
			quad(hinge, rib, next, hinge, "aa6965")
			beam(edge, rib, .014, "fcd6aa", .022, 4)
			beam(rib, next, .022, "fcd6aa", .014, 4)
	_vial(Vector3(-1., .175, .096), VIOLET, 1.11, false)


func _seal(choice: int) -> void:
	# The copper neck of the press rises directly out of the end blocks.
	# Hang a stamped lozenge in its opening, clear of the existing vials.
	var spring := Y * 1.667
	var last := spring + X * .59
	for i in 14:
		var t := (i + 1.) * PI / 14.
		var next := spring + X * (.59 * cos(t)) + Y * (.83 * sin(t))
		_turned(last, next, .054, BRONZE if i % 2 else GOLD, .054, 6)
		last = next
	for side: float in [-1., 1.]:
		var p := spring + X * side * .59
		_turned(p, p + Y * .095, .115, GOLD, .092)
		_turned(p + Y * .09, p + Y * .16, .086, SEA, .062)
	var center := Y * 2.049
	_turned(spring + Y * .84, center + Y * .291, .026, GOLD)
	_turned(spring + Y * .793, spring + Y * .954, .091, PEARL, .043)
	# Thick, faceted green glass, with the same three-pronged mark that
	# appears on the finished shipment. Readable from either bank.
	var first := _paint.size()
	var pigment := VIOLET if choice == HERB else GREEN
	slab(center, Vector3(.418, .418, .097), pigment, 0., PI / 4.)
	_glaze(first, pigment)
	for i in 4:
		var u := X.rotated(Z, PI * .5 * i) * .295
		var v := X.rotated(Z, PI * .5 * (i + 1)) * .295
		_turned(center + u, center + v, .026, GOLD, .026, 5)
	for side: float in [-1., 1.]:
		var panel := center + Z * .056 * side
		if choice == SHELL:
			_shell(panel, .173, side)
		elif choice == HERB:
			_sprig(panel, side)
		else:
			_stamp(panel, .158)
		if choice != 0:
			var edge := spring + Z * side * .102 - Y * .066
			_turned(edge - X * .62, edge + X * .62, .018, BRONZE, .018, 5)
			for i in range(-3, 4):
				var stud := edge + X * .164 * i
				_turned(stud, stud + Z * side * .043, .032, GOLD, .021, 6)
				_turned(stud + Z * side * .042, stud + Z * side * .061, .021, PEARL, .004, 6)


func _shell(p: Vector3, r: float, side := 1.) -> void:
	var hinge := p - Y * r * .74
	for i in 6:
		var a := (i - 3.) * .253
		var b := a + .253
		var u := hinge + (X * sin(a) + Y * cos(a)) * r * 1.39
		var v := hinge + (X * sin(b) + Y * cos(b)) * r * 1.39
		var crest := (u + v) * .5 + Y * .16 * r + Z * side * .19 * r
		var first := _paint.size()
		quad(hinge, u, crest, hinge, PEARL)
		_glaze(first, PEARL)
		quad(hinge, crest, v, hinge, "e2b29c")
	_turned(hinge - Y * .09 * r, hinge + Y * .15 * r, .28 * r, GOLD, .23 * r, 6)


func _sprig(p: Vector3, side: float) -> void:
	var tip := p + Y * .162
	var base := p - Y * .162
	_turned(base, tip, .015, BRONZE, .011, 5)
	for i in 4:
		var stem := base + Y * (.035 + .055 * i)
		var end := stem + X * (-1. if i % 2 else 1.) * (.127 - i * .014) + Y * .106
		var rib := stem.lerp(end, .48) + Z * side * .027
		var width := (end - stem).cross(Z).normalized() * .044
		var first := _paint.size()
		quad(stem, rib + width, end, rib, GREEN)
		_glaze(first, GREEN)
		first = _paint.size()
		quad(stem, rib, end, rib - width, PEARL)
		_glaze(first, PEARL)


func _stamp(p: Vector3, r: float) -> void:
	for i in [-1., 0., 1.]:
		var end: Vector3 = p + X * r * .69 * i + Y * r * (1. - .76 * absf(i))
		_turned(p - Y * r * .84, end, r * .126, PEARL, r * .16, 5)


func _vial(foot: Vector3, glass: String, scale: float, marked: bool, choice := 0) -> void:
	var rise := Y * scale
	_turned(foot, foot + rise * .28, .103 * scale, glass, .124 * scale)
	_turned(foot + rise * .28, foot + rise * .38, .124 * scale, glass, .048 * scale)
	_turned(foot + rise * .38, foot + rise * .47, .048 * scale, glass)
	_turned(foot + rise * .43, foot + rise * .47, .064 * scale, GOLD)
	beam(foot + rise * .466, foot + rise * .525, .044 * scale, "ab7443", .049 * scale)
	if choice != 0:
		_turned(foot, foot + rise * .046, .109 * scale, BRONZE, .111 * scale)
		_turned(foot + rise * .274, foot + rise * .299, .126 * scale, GOLD, .113 * scale)
		_turned(foot + rise * .377, foot + rise * .414, .055 * scale, glass, .056 * scale)
	if choice == SHELL:
		for height: float in [.05, .086]:
			var ridge := foot + rise * height
			_turned(ridge, ridge + rise * .019, .119 * scale, PEARL, .119 * scale)
		_shell(foot + rise * .188 + Z * .117 * scale, .09 * scale)
	elif marked and choice == 0:
		_stamp(foot + rise * .18 + Z * .124 * scale, .071 * scale)


func _shipment(choice: int) -> void:
	# Folding trays open out to either side, above the original frame's
	# diagonal braces. The two sides carry different doses of sealed stock.
	for side: float in [-1., 1.]:
		var heel := Vector3(side * .657, .69, -.01)
		var top := Vector3(side * 1.073, 1.019, -.01)
		slab(top, Vector3(.884, .096, .416), OAK)
		for dz: float in [-.154, .154]:
			var brace := heel + Z * dz
			beam(brace, top + Z * dz + X * side * .224, .054, OAK, .066, 5)
		_turned(heel - Z * .19, heel + Z * .19, .072, BRONZE)
		var rail := top + Z * .215
		_turned(rail - X * .44, rail + X * .44, .033, GOLD, .033, 5)
		for i in 3:
			var foot := top + Y * .048 + X * side * (i - 1) * .264
			var color := SEA if i == 2 else GREEN
			if choice == HERB:
				color = VIOLET
			_vial(foot, color, [1.03, .91, .76][i], true, choice)
