extends "res://wild_carving.gd"
## Lost-wax bronze frames and inlaid weather vanes. One stationary surface,
## one independently turning vane. Only build them for completed exchanges.
const BRONZE := "92532b"
const EDGE := "e7aa53"
const CREAM := "ffe5b1"
const WOOD := "543129"
const ZERO := Vector3.ZERO


func plinth() -> Mesh:
	beam(-Y * .16, Y * .15, .29, "635955", .24, 8)
	beam(Y * .15, Y * .34, .19, BRONZE, .13, 8)
	beam(Y * .34, Y * 1.87, .09, WOOD, .062, 8)
	for h in [.35, .43, 1.25, 1.39, 1.77]:
		beam(Y * (h - .03), Y * (h + .03), .108, EDGE, .108, 8)
	for side: float in [-1., 1.]:
		var start := Y * 1.04
		var last := start
		for j in 7:
			var u := float(j + 1) / 7.
			var next := start + X * side * (.26 * u + .13 * sin(u * PI)) + Y * u * .49
			beam(last, next, .032, BRONZE, .032, 6)
			last = next
		beam(last, last + Y * .15, .064, EDGE, .004, 6)
	return finish()


func _ring(center: Vector3, radius: float, rim: float, color: String, count := 24):
	for i in count:
		beam(
			center + Y.rotated(Z, i * TAU / count) * radius,
			center + Y.rotated(Z, (i + 1) * TAU / count) * radius,
			rim,
			color,
			rim,
			6
		)


func _blade(base: Vector3, tip: Vector3, width: float, tint: String):
	var arm := base.direction_to(tip).cross(Z) * width
	var a := base.lerp(tip, .52)
	var bead := a + Z * .041
	for side: float in [-1., 1.]:
		var shoulder := a + arm * side
		quad(base, shoulder, tip, bead, tint if side < 0 else CREAM)
		beam(base, shoulder, .014, BRONZE)
		beam(shoulder, tip, .014, EDGE)
	beam(base, bead, .016, EDGE)
	beam(bead, tip, .015, EDGE)


func vane(form: String, tint: String) -> Mesh:
	_ring(Z * -.041, .54, .037, BRONZE)
	_ring(Z * -.036, .515, .019, EDGE)
	for i in 8:
		var dir := X.rotated(Z, i * PI * .25)
		beam(dir * .507, dir * (.67 if i % 2 == 0 else .61), .05, EDGE, .008, 6)
	match form:
		"wheel", "sun", "blossom":
			var count := 10 if form == "sun" else 7 if form == "blossom" else 6
			for i in count:
				var d := Y.rotated(Z, TAU * i / count)
				if form == "wheel":
					beam(d * .06, d * .51, .036, WOOD)
					slab(d * .4, Vector3(.16, .155, .125), tint, 0, TAU * i / count)
				else:
					_blade(d * .07, d * .51, .07 if form == "sun" else .12, tint)
			beam(-Z * .09, Z * .083, .154, BRONZE, .145, 12)
			beam(Z * .082, Z * .13, .123, EDGE, .075, 12)
		"comb":
			for i in 7:
				var p := ZERO if i == 6 else Y.rotated(Z, i * PI / 3. + PI / 6.) * .315
				beam(p - Z * .07, p + Z * .018, .175, EDGE, .17, 6)
				beam(p + Z * .018, p + Z * .074, .138, tint if i % 2 == 0 else BRONZE, .12, 6)
		"letter":
			slab(ZERO, Vector3(.798, .516, .085), CREAM)
			for side: float in [-1., 1.]:
				beam(X * side * .38 + Y * .25 + Z * .044, -Y * .06 + Z * .046, .021, BRONZE)
				beam(X * side * .38 - Y * .25 + Z * .044, -Y * .025 + Z * .045, .013, EDGE)
			beam(-Y * .057 + Z * .05, -Y * .057 + Z * .095, .09, tint, .087, 9)
		"shell", "wing", "leaf":
			if form == "shell":
				for i in range(-3, 4):
					var d := Y.rotated(Z, .29 * i)
					_blade(-Y * .34, d * .47, .079, tint)
			elif form == "wing":
				for side: float in [-1., 1.]:
					for i in 4:
						_blade(
							-Y * (.22 - i * .05),
							X * side * (.31 + .045 * i) + Y * (.289 - .15 * i),
							.058,
							tint
						)
				_blade(-Y * .48, Y * .35, .084, EDGE)
			else:
				for i in 3:
					for side: float in [-1., 1.]:
						_blade(
							Y * (i * .248 - .408),
							X * side * (.37 - .06 * i) + Y * (i * .24 - .107),
							.093,
							tint
						)
				beam(Y * -.51, Y * .51, .023, EDGE)
		"bridge":
			for i in 10:
				var p := -X.rotated(-Z, (i + .5) * PI / 10.) * .375
				slab(
					p - Y * .144,
					Vector3(.157, .105, .18),
					tint if i % 2 == 0 else EDGE,
					0,
					-(i + .5) * PI / 10.
				)
			slab(Y * .246, Vector3(.91, .095, .16), CREAM)
			rope(Vector3(-.35, -.26, 0), Vector3(.35, -.26, 0), .074, .024, tint)
		"chime":
			slab(Y * .255, Vector3(.88, .062, .115), EDGE)
			for i in range(-2, 3):
				var p := X * i * .149
				beam(p + Y * .25, p + Y * .139, .014, BRONZE)
				beam(p + Y * .135, p + Y * (abs(i) * .071 - .376), .055, tint, .061, 7)
				beam(p + Y * (abs(i) * .071 - .372), p + Y * (abs(i) * .071 - .413), .067, EDGE)
		"lantern":
			beam(Y * -.242, Y * .216, .189, tint, .246, 8)
			beam(Y * .216, Y * .37, .314, BRONZE, .082, 8)
			beam(Y * -.216, Y * -.325, .23, EDGE, .12, 8)
			for i in 6:
				var d := X.rotated(Y, i * PI / 3.)
				beam(d * .211 - Y * .221, d * .255 + Y * .25, .017, EDGE)
	return finish()
