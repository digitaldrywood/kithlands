extends "res://wild_carving.gd"

const BOAT := Vector3(-3.64, .24, -1.57)
const OAK := "74422d"
const IRON := "393c46"
const BRASS := "dfa456"
const HEMP := "dbb579"


func build(band: int) -> ArrayMesh:
	for side: float in [-1., 1.]:
		var runner := BOAT + X * side * .47
		slab(runner - Y * .2, Vector3(.18, .18, 3.68), "563627")
		for end: float in [-1., 1.]:
			var point := runner + end * Z * 1.65
			slab(point - Y * .195, Vector3(.19, .19, .13), IRON)
			slab(point - Y * .092, Vector3(.09, .025, .065), BRASS)
		var bed := BOAT + Z * side * .86
		slab(bed - Y * .06, Vector3(1.78, .12, .19), "a16a40")
		for end: float in [-1., 1.]:
			var chock := bed + X * end * .67
			slab(chock + Y * .05, Vector3(.37, .14, .17), OAK, 0., end * .62)
		var cleat := Vector3(-2.49, .51, -1.57 + side * 1.28)
		_post(cleat)
		var rail := BOAT + X * .4 + Y * .37 + Z * side * 1.03
		rope(cleat, rail, .125, .026, HEMP)
		rope(cleat - Y * .065, rail - Z * side * .1, .17, .021, "ae7b42")
	var end_post := Vector3(-.94, .51, -.29)
	_post(end_post)
	rope(end_post, Vector3(-2.49, .51, -.29), .21, .036, HEMP)
	_cargo(Vector3(-1.59, .042, -2.12), band)
	return finish()


func _post(p: Vector3) -> void:
	beam(p - Y * .71, p + Y * .21, .136, OAK, .118, 9)
	for h: float in [-.39, .12]:
		beam(p + Y * h, p + Y * (h + .071), .143, IRON, .14, 9)
	beam(p + Y * .2, p + Y * .225, .12, BRASS, .102, 9)
	for h: float in [-.069, -.02, .029]:
		beam(p + Y * h, p + Y * (h + .044), .148, HEMP, .145, 9)


func _cargo(p: Vector3, band: int) -> void:
	slab(p + Y * .048, Vector3(1., .092, .73), OAK)
	for side: float in [-1., 1.]:
		for h: float in [.15, .29]:
			slab(p + Y * h + Z * side * .33, Vector3(1., .124, .06), "b47641")
			slab(p + Y * h + X * side * .46, Vector3(.07, .124, .6), "885433")
		for end: float in [-1., 1.]:
			slab(p + X * side * .41 + Z * end * .36 + Y * .2, Vector3(.064, .39, .032), IRON)
	for i in 3:
		var at := p + X * (i - 1.) * .26
		match band:
			0:
				beam(at + Y * .1, at + Y * .44, .102, "36666d", .115, 9)
				beam(at + Y * .44, at + Y * .54, .113, "76adb0", .042, 9)
				beam(at + Y * .53, at + Y * .615, .053, HEMP)
			1:
				for j in 6:
					var radius := .132 - .003 * j * j
					beam(at + Y * (.1 + j * .065), at + Y * (.157 + j * .065), radius, "e9ac47", radius - .008, 10)
			2:
				for j in 4 - i % 2:
					slab(at + Y * (.147 + j * .098), Vector3(.219, .09, .51), "9b5440" if j % 2 else "535465", .034 * j)
			3:
				crag(at + Y * .09, Vector3(.196, rng.randf_range(.49, .84), .27), ["7da6b7", "c7e9f5", "5593bc"], 6, .19)
