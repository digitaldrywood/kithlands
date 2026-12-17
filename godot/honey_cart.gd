extends "res://wild_carving.gd"

const TIMBER := "71402a"
const IRON := "39404b"
const COPPER := "cc8041"
const AXLE := Vector3(-.34, .425, 0.)


func build(completed: bool) -> void:
	_bed(completed)
	_skep(Vector3(-.84, .594, 0), 1.0)
	if completed:
		_sunshade()
		_skep(Vector3(-.3, .594, -.04), .93)
		_skep(Vector3(.19, .594, .02), .86)
		for x in [-.58, -.045]:
			rope(Vector3(x, .91, -.376), Vector3(x, .91, .376), .105, .019, "cd9553")
		for s: float in [-1., 1.]:
			beam(Vector3(.39, .55, .25 * s), Vector3(.46, -.02, .25 * s), .044, TIMBER)
	else:
		_skep(Vector3(-.27, .594, -.035), .82)
		_tilt(0, AXLE, Basis(X, .15) * Basis(Z, -.31), Vector3(0, -.07, -.041))
		_spill()
	var hub := AXLE if completed else AXLE - Y * .07 - Z * .041
	var roll := 0. if completed else .15
	var axis := Z.rotated(X, roll)
	beam(hub - axis * .49, hub + axis * .49, .067, TIMBER)
	for s: float in [-1., 1.]:
		var center := hub + axis * (.46 * s)
		var start := _points.size()
		_wheel(center, s, not completed and s > 0.)
		_tilt(start, center, Basis(X, roll), Vector3.ZERO)
	_flowers(Vector3(-1., -.021, .42))
	if completed:
		_flowers(Vector3(.62, -.021, .31))


func _tilt(start: int, pivot: Vector3, rotation: Basis, shift: Vector3) -> void:
	for i in range(start, _points.size()):
		_points[i] = pivot + rotation * (_points[i] - pivot) + shift
		_normals[i] = rotation * _normals[i]


func _bed(completed: bool) -> void:
	for i in 5:
		slab(Vector3(-.34, .55, (i - 2) * .14), Vector3(1.56, .088, .135), TIMBER if i % 2 else "98613b")
	for s: float in [-1., 1.]:
		var side := Vector3(0., 0., .36 * s)
		slab(side + Vector3(-.34, .67, 0), Vector3(1.65, .113, .05), "915633")
		if completed or s < 0:
			slab(side + Vector3(-.34, .845, 0), Vector3(1.66, .116, .054), "375b53")
		else:
			slab(side + Vector3(-.76, .84, 0), Vector3(.83, .108, .054), "375b53", 0, -.09)
			slab(side + Vector3(.295, .811, 0), Vector3(.36, .113, .054), "375b53", 0, .2)
		for x in [-1.068, .39]:
			slab(side + Vector3(x, .733, 0), Vector3(.083, .507, .08), TIMBER)
			slab(side + Vector3(x, .93, 0), Vector3(.096, .059, .087), COPPER)
			for y in [.67, .846]:
				var pin := side + Vector3(x, y, .04 * s)
				beam(pin, pin + Z * .016 * s, .019, IRON, .012, 5)
		var root := Vector3(.26, .498, .254 * s)
		var end := Vector3(1.196, .659, .28 * s) if completed else Vector3(.615, .45, .26 * s)
		beam(root, end, .061, TIMBER, .036)
		beam(end.lerp(root, .18), end, .045, "b57840", .04)
		if completed or s < 0:
			slab(Vector3(-.34 + s * .755, .717, 0), Vector3(.056, .225, .7), "855439")
		slab(Vector3(-.34, .479, s * .255), Vector3(1.52, .093, .076), "482b22")


func _sunshade() -> void:
	for x in [-1.068, .39]:
		for z in [-.36, .36]:
			var pole := Vector3(x, .91, z)
			beam(pole, pole + Y * .66, .027, TIMBER, .022)
			beam(pole + Y * .61, pole + Y * .684, .039, COPPER)
	for i in 9:
		var tone := "fff2bb" if i % 2 else "d27325"
		var left := Vector3(-1.211 + .194 * i, 1.449, -.482)
		var width := X * .194
		for j in 6:
			var t := (j + 1.) / 6.
			var right := left + Vector3(0, 0, .964 / 6.)
			right.y = 1.449 + .257 * sin(PI * t)
			quad(left, left + width, right + width, right, tone)
			left = right
		var low := left + width * .5 - Y * .117
		quad(left, left + width, low + width * .32, low - width * .32, tone)
		quad(left, left + width, left + width + Y * .021, left + Y * .021, "77402e")


func _wheel(p: Vector3, side: float, broken: bool) -> void:
	var count := 11 if broken else 18
	var span := TAU * count / 18.
	arch(p, .365, .062, .069, ["91512e", "a56836", TIMBER], count, span)
	arch(p, .424, .021, .081, [IRON, "595863"], count, span)
	for i in 9:
		var u := X.rotated(Z, TAU * i / 9.)
		var length: float = .378 if not broken or i <= 5 else [.234, .118, .274][i - 6]
		beam(p + u * .067, p + u * length, .032, "ac7143", .021, 5)
	beam(p - Z * .066, p + Z * .066, .106, "5a3423", .106, 10)
	beam(p + Z * .055 * side, p + Z * .09 * side, .084, IRON, .07, 8)
	beam(p + Z * .083 * side, p + Z * .11 * side, .046, COPPER, .034, 6)


func _skep(p: Vector3, size: float) -> void:
	var radii := PackedFloat32Array([.235, .25, .225, .25, .222, .24, .205, .216, .173, .174, .116, .104, .044, 0.])
	var straw := ["a36a30", "e1aa4d", "925326", "f0c471", "95602d", "e7af58"]
	for i in 10:
		var u := Z.rotated(Y, TAU * i / 10.)
		var v := Z.rotated(Y, TAU * (i + 1) / 10.)
		for j in radii.size() - 1:
			var a := p + Y * (.04 * j * size)
			var b := a + Y * (.04 * size)
			var lower := radii[j] * size
			var upper := radii[j + 1] * size
			var color: String = "563325" if j == 5 else straw[j % straw.size()]
			if upper == 0.:
				quad(a + u * lower, b, a + v * lower, a + u * lower, color)
			else:
				quad(a + u * lower, b + u * upper, b + v * upper, a + v * lower, color)
		quad(p, p + u * .235 * size, p + v * .235 * size, p, "532f1e")
	slab(p + Vector3(0., .093, .238) * size, Vector3(.091, .049, .025) * size, "39241d")
	arch(p + Y * .49 * size, .056 * size, .024 * size, .032, [TIMBER], 6)


func _spill() -> void:
	var start := _points.size()
	var mouth := Vector3(.89, .207, .222)
	_skep(mouth, .91)
	_tilt(start, mouth, Basis(Y, -.06) * Basis(X, -PI * .5), Vector3.ZERO)
	for i in 7:
		var a := TAU * i / 6.
		var p := Vector3(.888, .19, .229)
		if i < 6:
			p += Vector3(cos(a), sin(a), 0.) * .101
		beam(p, p + Z * .037, .063, "ffc85c", .056, 6)
		for j in 6:
			var u := X.rotated(Z, TAU * j / 6.)
			var v := X.rotated(Z, TAU * (j + 1) / 6.)
			var top := p + Z * .037
			quad(top + u * .056, top + u * .044, top + v * .044, top + v * .056, "f8bd56")
			quad(top, top + v * .044, top + u * .044, top, "ca6717")
	for i in 8:
		var p := Vector3(.79, -.019, .391) + X * rng.randf_range(-.21, .19) + Z * rng.randf_range(-.09, .09)
		beam(p, p + Y * rng.randf_range(.025, .06), .082, "d78221", .061, 6)
	slab(Vector3(.108, .029, .393), Vector3(.42, .094, .08), TIMBER, -.35)
	slab(Vector3(.319, .011, .471), Vector3(.31, .057, .087), "ae7446", .6)


func _flowers(p: Vector3) -> void:
	for i in 5:
		var foot := p + X * rng.randf_range(-.11, .11) + Z * rng.randf_range(-.057, .057)
		var tip := foot + Vector3(rng.randf_range(-.068, .068), rng.randf_range(.155, .299), .025)
		beam(foot, tip, .009, "657238", .005, 3)
		for j in 5:
			var a := TAU * j / 5.
			var u := X.rotated(Y, a)
			var v := Z.rotated(Y, a) * .018
			var end := tip + u * .054 + Y * .017
			quad(tip, end - v, end + u * .018, end + v, "f1dfae" if i % 2 else "d0a0cf")
		beam(tip, tip + Y * .017, .021, "efaa30", .014, 5)
