extends "res://wild_carving.gd"

const WOOD := "603727"
const PITCH := "38272a"
const IRON := "394055"
const GOLD := "f4be5c"
const BRONZE := "b46c30"
const SNOW := ["84a6c3", "adcbdf", "d2e3ec", "e8f5fd"]
const TURNING := [
	Vector2(.0, .40), Vector2(.65, .36), Vector2(.91, .03), Vector2(.98, .0),
	Vector2(1., .09), Vector2(.99, .14), Vector2(.86, .23), Vector2(.76, .45),
	Vector2(.66, .94), Vector2(.68, .97), Vector2(.68, 1.05), Vector2(.62, 1.08),
	Vector2(.55, 1.24), Vector2(.35, 1.34), Vector2(.0, 1.39)
]
const METAL := [
	"422837", "754237", "cf8642", GOLD, "ffe592", "95502c", BRONZE,
	"d58b41", "713731", GOLD, "fae098", BRONZE, "d49a52", "f6cc79"
]


func build(completed: bool) -> void:
	for side in [-1., 1.]:
		_trestle(float(side))
	slab(Y * 1.86, Vector3(2.38, .19, .21), WOOD)
	slab(Y * 1.78 + Z * .106, Vector3(2.36, .03, .018), "bb7443")
	slab(Y * 1.992, Vector3(1.38, .119, .186), WOOD)
	for i in 7:
		var x := (i - 3) * .338
		var angle := -.13 * signf(x)
		var p := Vector3(x, 2.09 - absf(x) * .13, 0)
		slab(p, Vector3(.347, .108, .68), PITCH, 0., angle)
		slab(p + Y * .09, Vector3(.35, .109, .72), SNOW[i % 2 + 2], 0., angle)
		for j in 2:
			var lip := p + Vector3(.094 * (j * 2 - 1), .072, .35)
			beam(lip, lip - Y * rng.randf_range(.105, .26), .033, "b6dae6", .003, 5)
	for i in 3:
		var anchor := Vector3((i - 1) * .604, 1.77, 0)
		var hang: float = [.44, .34, .18][i]
		for j in 3:
			slab(anchor + Vector3((j - 1) * .035, .089, 0), Vector3(.027, .215, .248), "bc9059")
		if completed:
			var crown := anchor - Y * hang
			beam(anchor, crown, .029, PITCH)
			_bell(crown, .35 if i == 1 else .22, 16 if i == 1 else 12)
		else:
			_empty_loop(anchor, hang * 1.76, .14 * (i - 1))
	if completed:
		rope(Vector3(-1.15, 1.95, .26), Vector3(1.15, 1.95, .26), .20, .012, GOLD)
		for j in 7:
			var x := (j - 3) * .316
			_pennant(Vector3(x, 1.75 + .20 * pow(x / 1.15, 2), .26), j)


func _trestle(side: float) -> void:
	var foot := X * side * .964
	slab(foot + Y * .059, Vector3(.27, .16, 1.14), PITCH)
	slab(foot + Y * 1., Vector3(.182, 1.94, .20), WOOD)
	for end in [-1., 1.]:
		var p := foot + Z * float(end) * .424
		beam(p + Y * .108, foot + Y * .81, .08, "764231", .069, 6)
		crag(p - Y * .019, Vector3(.222, .194, .139), SNOW, 6, .45)
	for h in [.31, .845, 1.61, 1.86]:
		var center := foot + Y * float(h)
		slab(center, Vector3(.212, .083, .245), IRON)
		beam(center + Z * .117, center + Z * .15, .033, GOLD, .018, 6)
	beam(foot + Y * 1.33 - Z * .09, foot - X * side * .34 + Y * 1.81 - Z * .09, .078, PITCH, .072, 5)


func _empty_loop(p: Vector3, length: float, drift: float) -> void:
	var knot := p - Y * length + X * drift
	beam(p, knot, .021, "b99367")
	for side in [-1., 1.]:
		var elbow := knot + Vector3(.064 * float(side), -.103, .01)
		beam(knot, elbow, .016, "92694b")
		beam(elbow, knot - Y * .185, .016, "ad8258")
	for i in 3:
		beam(knot + Y * (.019 * i), knot + Y * (.019 * i + .016), .033, "693a2c")


func vault_frame(tint: String) -> ArrayMesh:
	for side in [-1., 1.]:
		var foot := X * float(side) * .87
		slab(foot + Y * 1.14, Vector3(.19, 2.28, .22), WOOD)
		beam(foot, foot + Y * .32, .29, IRON, .21, 8)
		for h in [.36, 1.64, 2.14]:
			var band := foot + Y * float(h)
			slab(band, Vector3(.23, .105, .27), BRONZE)
			beam(band - Z * .16, band + Z * .16, .045, GOLD, .045, 8)
		beam(foot + Y * 1.62, foot * .46 + Y * 2.17, .076, PITCH)
	slab(Y * 2.23, Vector3(2.16, .21, .28), PITCH)
	slab(Y * 2.34, Vector3(2.21, .04, .31), BRONZE)
	beam(-X * .89 + Y * 1.98, X * .89 + Y * 1.98, .072, IRON, .072, 12)
	for i in 5:
		var knot := X * ((i - 2) * .062) + Y * 2.15
		slab(knot, Vector3(.048, .46, .32), tint if i == 2 else GOLD)
	return finish()


func vault_shell(radius: float, tint: String) -> ArrayMesh:
	_bell(-Y * .13, radius, 32, tint, false)
	beam(Vector3.ZERO, -Y * .16, .098, BRONZE, .072, 12)
	return finish()


func vault_clapper(radius: float) -> ArrayMesh:
	_clapper(-Y * .39 * radius, radius)
	return finish()


func _bell(crown: Vector3, r: float, facets: int, tint := "29545d", fixed := true) -> void:
	var base := crown - Y * (1.39 * r)
	for i in facets:
		var a := Z.rotated(Y, TAU * i / facets)
		var b := Z.rotated(Y, TAU * (i + 1) / facets)
		var last_a := base + Y * .40 * r
		var last_b := last_a
		for j in range(1, TURNING.size()):
			var shape: Vector2 = TURNING[j]
			var next_a := base + (a * shape.x + Y * shape.y) * r
			var next_b := base + (b * shape.x + Y * shape.y) * r
			if j == TURNING.size() - 1:
				quad(last_a, next_a, last_b, last_a, METAL[j - 1])
			else:
				quad(last_a, next_a, next_b, last_b, METAL[j - 1])
			last_a = next_a
			last_b = next_b
		if i % 2 == 0:
			var mid := base + (a * .725 + Y * .704) * r
			var edge := a.cross(Y) * .106 * r + Y * .02 * r
			var peak := (Y - a * .207) * .189 * r
			quad(mid - peak, mid + edge, mid + peak, mid - edge, tint)
	beam(crown - Y * .036, crown + Y * .074, .053, IRON, .037, 8)
	if fixed:
		_clapper(base, r)


func _clapper(base: Vector3, r: float) -> void:
	beam(base + Y * .39 * r, base - Y * .17 * r, .027, PITCH)
	var pendulum := base - Y * .14 * r
	beam(pendulum + Y * r * .16, pendulum, .05, BRONZE, r * .23, 8)
	beam(pendulum, pendulum - Y * r * .17, r * .23, GOLD, .016, 8)


func _pennant(at: Vector3, index: int) -> void:
	var slope := X * .11 + Y * (.033 * at.x)
	var left := at - slope
	var right := at + slope
	var fold := at + Vector3(.01, -.176, .042)
	var tip := at + Vector3(.086, -.334, -.026)
	var tint := "be3136" if index % 2 else "16647b"
	quad(left, right, fold, left, tint)
	quad(left, fold, tip, left, tint)
	quad(right, tip, fold, right, tint)
	quad(right, left, tip, right, tint)
	beam(left, tip, .009, GOLD, .008, 4)
	beam(right, tip, .009, GOLD, .008, 4)
