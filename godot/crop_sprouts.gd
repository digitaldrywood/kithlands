extends "res://wild_carving.gd"
## Juvenile silhouettes for the six garden crops. Coordinates are relative
## to the top of the soil. The harvest model supplies flowers and fruit.
const STEM := "618546"
const VEIN := "a6ba68"
const BARK := "795136"


func build(id: String) -> ArrayMesh:
	match id:
		"apple":
			_sapling()
		"pumpkin":
			_vines()
		"sage":
			_sage()
		"blossom":
			_moon()
		"sunroot":
			_fronds()
		_:
			_flax()
	return finish()


# Four folded sections, from petiole through the shoulder to a pointed tip.
# Tilt the edge away from the central rib and twist the two margins unevenly.
func _leaf(
	base: Vector3, direction: Vector3, reach: float, rise: float,
	width: float, bow: float, color: String, vein := "", lobed := false
) -> void:
	var side := direction.cross(Y)
	var bend := rng.randf_range(-.36, .36)
	var axis := direction * reach + Y * rise
	for sign_x: float in [-1., 1.]:
		var prev := base
		var edge := base
		for i in range(1, 5):
			var t := i * .25
			var arc := 4. * t * (1. - t)
			var mid := base + axis * t + Y * (bow * arc) + side * (bend * width * t * t)
			var taper: float = [0., .76, 1., .63, 0.][i]
			if lobed:
				taper = [0., 1., .65, .85, 0.][i]
			var spread := side * sign_x + Y * (bend * sign_x * t - .24)
			var rim := mid + spread * width * taper
			# Reverse one half so the light falls on both faces consistently.
			if i == 1:
				_face(prev, rim, mid, prev, sign_x, color)
			elif i == 4:
				_face(prev, edge, mid, prev, sign_x, color)
			else:
				_face(prev, edge, rim, mid, sign_x, color)
			if sign_x > 0. and vein != "" and i < 4:
				var r := side * width * .041
				var lift := Y * .0016
				quad(prev + r + lift, prev - r + lift, mid - r + lift, mid + r + lift, vein)
			prev = mid
			edge = rim


func _face(a: Vector3, b: Vector3, c: Vector3, d: Vector3, side: float, color: String) -> void:
	if side < 0.:
		quad(a, b, c, d, color)
	elif a == d:
		quad(a, c, b, a, color)
	else:
		quad(a, d, c, b, color)


func _sapling() -> void:
	var stem := Vector3.ZERO
	for i in 7:
		var d := X.rotated(Y, i * 2.4)
		var joint := Vector3(.027 * sin(i * 1.3), .225 + i * .079, .021 * cos(i))
		var r := .026 - .0027 * i
		beam(stem, joint, r, BARK, r - .0027, 6)
		var tip := joint + d * (.284 - .031 * i) + Y * .097
		beam(joint, tip, .013, BARK, .005, 4)
		for k in 4:
			var toward := d.rotated(Y, (1. if k % 2 else -1.) * (1.45 - k * .33))
			_leaf(joint.lerp(tip, .37 + .21 * k), toward, .158, .046, .061, .049,
				"77a648" if i > 4 else "488344", VEIN)
		stem = joint
	_leaf(stem, Z, .069, .121, .036, .024, "b8bc55", VEIN)


func _vines() -> void:
	for i in 4:
		var root := Vector3((i - 1.5) * .385, 0., rng.randf_range(-.06, .06))
		for j in 7:
			var d := X.rotated(Y, i + j * 2.4)
			var height := .105 + j * .033
			var n := root + d * .064 + Y * height
			beam(root, n, .012, STEM, .008, 4)
			_leaf(n, d, .168, .046, .118, .059,
				"92bc52" if j > 4 else "488c45", "bed371", true)


func _sage() -> void:
	for i in 5:
		var root := Vector3((i - 2) * .29, 0., .102 * cos(i * PI))
		var tip := root + Vector3(.034 * sin(i), .35 + .048 * sin(i * 2.), .024)
		beam(root, tip, .013, "638559", .007, 5)
		for j in 5:
			var at := root.lerp(tip, .22 + j * .195)
			var d := X.rotated(Y, i * .74 + j * 1.57)
			for s: float in [-1., 1.]:
				_leaf(at, d * s, .184 - j * .019, .063 + j * .01, .061 - j * .005,
					.039, "709777" if j < 3 else "9abd99", "c2d9a6")


func _moon() -> void:
	for i in 3:
		var root := Vector3((i - 1) * .484, 0., .094 * sin(i * 4.))
		for j in 14:
			var d := X.rotated(Y, i + j * 2.4)
			var at := root + d * .022
			_leaf(at, d, .248 - j * .014, .134 + j * .026,
				.069 - j * .002, .09, "337772" if j < 8 else "62b9ac", "a6ded6")


func _fronds() -> void:
	for i in 4:
		var root := Vector3((i - 1.5) * .368, 0., .092 * cos(i * PI))
		for j in 3:
			var d := X.rotated(Y, i * .91 + j * TAU / 3.)
			var tip := root + d * .097 + Y * (.3 + .05 * j)
			beam(root, tip, .012, "9e7640", .005, 3)
			for k in 3:
				var at := root.lerp(tip, .39 + k * .196)
				for s: float in [-1., 1.]:
					_leaf(at, d.rotated(Y, 1.12 * s), .125 - .024 * k, .065,
						.038, .036, "7c9d3b" if k < 2 else "aaba50")
			_leaf(tip, d, .071, .099, .034, .038, "b3ba59")


func _flax() -> void:
	for row: float in [-.17, .17]:
		for i in 5:
			var root := Vector3((i - 2) * .302, 0., row + rng.randf_range(-.037, .037))
			var tip := root + Vector3(rng.randf_range(-.043, .043), rng.randf_range(.35, .49), .018)
			beam(root, tip, .009, STEM, .005, 4)
			for j in 8:
				var d := X.rotated(Y, i * .8 + j * 2.4)
				_leaf(root.lerp(tip, .17 + .116 * j), d, .128 - j * .009,
					.076, .019, .031, "52894b" if j < 5 else "8eb855")


# An open crown trained over the long axis of the bed. Alternate the
# scaffold branches to leave space for fruit beneath their outer forks.
func orchard() -> ArrayMesh:
	var leader := PackedVector3Array([
		Vector3.ZERO, Vector3(.018, .121, -.017), Vector3(-.014, .243, -.032),
		Vector3(-.047, .314, -.039), Vector3(-.061, .382, -.02),
		Vector3(-.043, .466, .002), Vector3(.012, .553, .018),
		Vector3(.061, .624, .004), Vector3(.082, .711, -.019),
		Vector3(.052, .81, -.043), Vector3(.006, .885, -.03),
		Vector3(-.018, .965, .008)
	])
	_bough(leader, .058, .009, 8)
	for i in 6:
		var d := X.rotated(Y, i * TAU / 6. + .41)
		beam(Y * .013 + d * rng.randf_range(.106, .16), leader[1], .013, "58402c", .029, 5)
	var tips := PackedVector3Array([
		Vector3(-.529, .421, .087), Vector3(.353, .484, .256),
		Vector3(.417, .579, -.266), Vector3(-.304, .63, -.271),
		Vector3(-.205, .664, .326), Vector3(.552, .738, .019),
		Vector3(.195, .832, .298), Vector3(-.433, .885, .089),
		Vector3(.232, .932, -.197)
	])
	for i in tips.size():
		_spur(leader[i + 2], tips[i], i)
	for i in 6:
		var d := X.rotated(Y, i * 2.4)
		_leaf(leader[-1], d, .146, .052 + i * .016, .038, .032, "82ab44", VEIN)
	return finish()


# Join successive rings rather than capping separate branch segments.
func _bough(path: PackedVector3Array, base: float, tip: float, sides: int) -> void:
	var prev := PackedVector3Array()
	var u := Z
	var bark := ["71482e", "64412a", "795136", "845332", "583b2d"]
	for i in path.size():
		var axis := path[maxi(0, i - 1)].direction_to(path[mini(i + 1, path.size() - 1)])
		u = u.slide(axis).normalized()
		var v := axis.cross(u)
		var t := float(i) / (path.size() - 1)
		var r := lerpf(base, tip, t) + base * .26 * pow(1. - t, 10.)
		var ring := PackedVector3Array()
		for k in sides:
			var angle := TAU * k / sides
			var p := path[i] + (u * cos(angle) + v * sin(angle)) * r
			if i == 0 and path[i] == Vector3.ZERO:
				p.y = 0.
			ring.append(p)
		if i:
			for k in sides:
				quad(prev[k - 1], ring[k - 1], ring[k], prev[k], bark[k % bark.size()])
		prev = ring


func _spur(start: Vector3, end: Vector3, index: int) -> void:
	var d := (end - start).slide(Y).normalized()
	var side := d.cross(Y)
	var path := PackedVector3Array()
	for i in 6:
		var t := i / 5.
		var bend := (Y * .056 + side * sin(index * 2.4) * .048) * sin(PI * t)
		path.append(start.lerp(end, t) + bend)
	_bough(path, .025, .006, 5)
	var fork := path[3] + side * (.122 if index % 2 else -.122) + Y * .067
	beam(path[3], fork, .008, BARK, .004, 4)
	var greens := ["43733d", "548238", "679443", "82a744"]
	for i in 10:
		var at := path[2 + i / 2] if i < 8 else fork
		var angle := (1. if i % 2 else -1.) * (1.69 - .135 * i)
		var toward := d.rotated(Y, angle + rng.randf_range(-.24, .24))
		var color: String = greens[rng.randi_range(0, 2) + (1 if index > 5 else 0)]
		_leaf(at, toward, rng.randf_range(.105, .164), rng.randf_range(.012, .082),
			rng.randf_range(.038, .060), .036, color, "a2b75d")
	var r := rng.randf_range(.078, .093)
	var stem := end + d * .014 - Y * .054
	beam(end, stem, .006, "624028", .004, 5)
	_pome(stem - Y * (.64 * r), r, index)


# The skin rolls back into a hollow at both ends. Use shared normals
# across the rings so the blush wraps around the shoulders uninterrupted.
func _pome(center: Vector3, r: float, index: int) -> void:
	const SIDES := 14
	var profile := PackedVector2Array([
		Vector2(0., -.76), Vector2(.32, -.886), Vector2(.63, -.771),
		Vector2(.908, -.385), Vector2(1., .112), Vector2(.916, .537),
		Vector2(.661, .828), Vector2(.324, .879), Vector2(0., .653)
	])
	var first := _points.size()
	var phase := index * 1.76
	for i in profile.size():
		var band := profile[i]
		var tangent := profile[mini(profile.size() - 1, i + 1)] - profile[maxi(0, i - 1)]
		for k in SIDES:
			var a := TAU * k / SIDES
			var radial := X * cos(a) + Z * sin(a)
			var lobe := .045 * sin(5. * a + phase) * band.x
			var height := band.y * (1. + lobe)
			_points.append(center + r * (radial * band.x * (1. + lobe) + Y * height))
			var n := (radial * tangent.y - Y * tangent.x).normalized()
			_normals.append(Y * signf(height) if band.x == 0. else n)
			var blush := .5 + .36 * cos(a + phase) + .12 * sin(a * 7. + phase)
			var skin := paint("b72b2c").lerp(paint("ef7239"), blush * maxf(.0, height + .47))
			_paint.append(skin.lerp(paint("79202a"), .44 * maxf(0., -height)))
			if i > 0:
				var b := first + i * SIDES + k
				var c := first + i * SIDES + (k + 1) % SIDES
				if i > 1:
					_indices.append_array(PackedInt32Array([b - SIDES, c - SIDES, b]))
				if i < profile.size() - 1:
					_indices.append_array(PackedInt32Array([b, c - SIDES, c]))
	var eye := center - Y * (.78 * r)
	for k in 5:
		var d := X.rotated(Y, phase + k * TAU / 5.)
		var lip := d.cross(Y) * r * .084
		quad(eye - lip, eye + lip, eye + (d * .28 - Y * .164) * r, eye - lip, "532b1d")
