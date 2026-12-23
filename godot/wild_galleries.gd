extends "res://wild_carving.gd"

const ROOTS := ["312f2a", "414135", "525544", "5e6950", "85905b"]
const ASH := ["2a2020", "453033", "603d38", "775147", "9c6b4c"]
const GLACIER := ["213048", "324e6c", "427796", "6796ac", "99c4cb"]
const BRONZE := "b17a39"
const IRON := "3a3435"
const OAK := "71442b"
const BARK := "533427"


func compose(kind: String) -> ArrayMesh:
	var colors := GLACIER if kind == "vault" else ASH if kind == "mine" else ROOTS
	_wall(Vector3(4., 0., 3.), X, Z, 29., colors)
	_wall(Vector3(4., 0., -3.), X, -Z, 12.6, colors)
	_wall(Vector3(17., 0., -3.56), -Z, -X, 17., colors)
	_wall(Vector3(31., 0., 4.8), -Z, X, 25., colors)
	_wall(Vector3(15., 0., -18.), X, -Z, 18., colors)
	for x in [5.4, 9., 12.5, 15.1]:
		_rib(Vector3(x, 0., 0.), Z, 3.58, kind, colors)
	for z in [.95, -5.1, -10.6, -16.8]:
		_rib(Vector3(24., 0., z), X, 7.66, kind, colors)
	match kind:
		"cave":
			_grotto()
		"mine":
			_powder_store()
		"vault":
			_belfry()
	var flame := "8df4ff" if kind == "vault" else "ff953e" if kind == "mine" else "ffdb70"
	_lantern(Vector3(9., 2.1, -3.3), -Z, flame)
	_lantern(Vector3(16.5, 2.1, -5.), -X, flame)
	_lantern(Vector3(24., 2.1, -18.4), -Z, flame)
	return finish()


func ceiling(kind: String) -> ArrayMesh:
	var colors := GLACIER if kind == "vault" else ASH if kind == "mine" else ROOTS
	var bed := {}
	var crest := {}
	var cells := {}
	for z in range(-20, 5):
		for x in range(15 if z < -5 else 4, 33):
			var cell := Vector2i(x, z)
			if _fissure(cell):
				continue
			cells[cell] = true
			for corner in [cell, cell + Vector2i.RIGHT, cell + Vector2i.ONE, cell + Vector2i.DOWN]:
				if bed.has(corner):
					continue
				var foot := _roof_sample(corner)
				bed[corner] = foot
				crest[corner] = foot + Y * rng.randf_range(1.26, 2.39)
	for cell: Vector2i in cells:
		var corners := [cell, cell + Vector2i.RIGHT, cell + Vector2i.ONE, cell + Vector2i.DOWN]
		var tint := rng.randi_range(1, 2)
		for i in [0, 2]:
			var a: Vector2i = corners[i]
			var b: Vector2i = corners[i + 1]
			var c: Vector2i = corners[(i + 2) % 4]
			quad(bed[c], bed[b], bed[a], bed[c], colors[tint])
			quad(crest[a], crest[b], crest[c], crest[a], colors[tint + 2])
		for i in 4:
			var normal: Vector2i = [Vector2i.UP, Vector2i.RIGHT, Vector2i.DOWN, Vector2i.LEFT][i]
			if cells.has(cell + normal):
				continue
			var a: Vector2i = corners[i]
			var b: Vector2i = corners[(i + 1) % 4]
			quad(bed[a], bed[b], crest[b], crest[a], colors[3])
	return finish()


func _fissure(cell: Vector2i) -> bool:
	return (
		(cell.x == 7 and cell.y in [-2, -1, 0])
		or (cell.x == 20 and cell.y in [-9, -8, -7, -6])
		or (cell.x == 27 and cell.y in [-15, -14, -13])
	)


func _roof_sample(corner: Vector2i) -> Vector3:
	var x := corner.x + rng.randf_range(-.18, .18)
	var z := corner.y + rng.randf_range(-.18, .18)
	for side in 2:
		var edge := corner - Vector2i.RIGHT * side
		if _fissure(edge) or _fissure(edge + Vector2i.UP):
			var width := .18 if _fissure(edge) and _fissure(edge + Vector2i.UP) else .045
			x = edge.x + .5 + sin(z * 1.82) * .132 + (2. * side - 1.) * width
	var chamber := sqrt(maxf(0., 1. - pow((x - 24.) / 7.84, 2.)))
	chamber *= 1. - smoothstep(1.18, 3.62, maxf(z, -15.6 - z))
	var tunnel := sqrt(maxf(0., 1. - pow(z / 3.83, 2.)))
	tunnel *= 1. - smoothstep(16., 21., x)
	var vault := maxf(3.54 * chamber, 2.17 * tunnel)
	return Vector3(x, 4.46 + vault + rng.randf_range(-.26, .33), z)


func _wall(origin: Vector3, along: Vector3, out: Vector3, length: float, colors: Array) -> void:
	var count := ceili(length * .82)
	var previous := PackedVector3Array()
	for i in count + 1:
		var foot := origin + along * (length * i / count)
		var row := PackedVector3Array()
		var depth := rng.randf_range(.76, 1.28)
		var crown := rng.randf_range(5.3, 7.2)
		for j in 7:
			var height: float = [-1.82, .21, 1.89, 3.97, crown, crown + .59, -1.97][j]
			var offset: float = [depth * .67, depth, depth + .24, depth, .2, 1.98, 2.25][j]
			var shear := along * rng.randf_range(-.24, .24) + Y * rng.randf_range(-.24, .24)
			row.append(foot + out * offset + Y * height + shear)
			if i == 0 or j == 0:
				continue
			var tint := rng.randi_range(0, 2) if j < 4 else rng.randi_range(1, 3)
			if j == 5:
				tint = 4
			quad(previous[j - 1], row[j - 1], row[j], previous[j], colors[tint])
		if i == 0 or i == count:
			for j in range(1, 4):
				quad(row[6], row[j - 1], row[j], row[6], colors[2])
			quad(row[6], row[3], row[4], row[5], colors[3])
		previous = row
		if i and i < count:
			var stone := foot + out * .73 - Y * .8
			crag(stone, Vector3(.48, rng.randf_range(1.04, 1.81), .48), colors, 5, .53)


func _rib(base: Vector3, axis: Vector3, span: float, kind: String, colors: Array) -> void:
	var hall := span > 5.
	for side in [-1., 1.]:
		var arm := axis * float(side)
		var sill := base + arm * span
		if hall and side < 0. and base.z > 0.:
			var spring := 5.06 if kind == "mine" else 4.19
			beam(sill + Y * spring, Vector3(16.34, spring, 4.1), .37, colors[2], .51)
			continue
		if kind == "mine":
			slab(sill + Y * 2.12, Vector3(.46, 5.8, .44), OAK)
			beam(sill + Y * 3.93, sill - arm * 1.57 + Y * 5.11, .21, "98633d", .17, 6)
			for y in [.17, 3.26, 4.59]:
				slab(sill + Y * float(y), Vector3(.51, .19, .49), IRON)
		elif kind == "vault":
			for i in 8:
				slab(sill + Y * (i * .66 - .71), Vector3(.84, .65, .91), colors[1 + i % 3])
			slab(sill + Y * 3.97, Vector3(1.31, .23, 1.24), BRONZE)
		else:
			var root := sill + Y * 4.3
			for i in 3:
				var flank := arm.cross(Y) * (.62 * (i - 1))
				var knee := sill + flank + Y * rng.randf_range(1.09, 2.68)
				beam(root, knee, .34, BARK, .26)
				beam(knee, sill + flank * 2. + arm * .28 - Y * .76, .26, OAK, .17)
	if kind == "mine":
		slab(base + Y * 5.06, Vector3(2. * span + .91, .51, .56), OAK, 0. if hall else PI / 2.)
		return
	var rise := 3.18 if hall else 1.94
	var last := base + axis * span + Y * 4.19
	for i in range(1, 15):
		var angle := i * PI / 14.
		var joint := base + axis * span * cos(angle) + Y * (4.19 + rise * sin(angle))
		if kind == "vault":
			beam(last, joint, .58, colors[2 + i % 3], .54, 8)
			var drop := rng.randf_range(.41, minf(2.45, joint.y - 3.63))
			beam(joint, joint - Y * drop, .22, "99e1e4", .01, 5)
		else:
			beam(last, joint, .48, BARK, .43)
			if i % 2:
				var end := joint - Y * rng.randf_range(.35, minf(2.56, joint.y - 3.73))
				beam(joint, end, .086, "687047", .02, 5)
		last = joint


func _lantern(p: Vector3, wall: Vector3, flame: String) -> void:
	beam(p + Y * .53, p + wall * 1.46 + Y * .53, .066, IRON)
	beam(p - Y * .25, p + Y * .25, .162, flame, .151, 8)
	beam(p + Y * .25, p + Y * .53, .212, BRONZE, .043, 8)
	beam(p - Y * .33, p - Y * .24, .118, BRONZE, .204, 8)
	for i in 4:
		var brace := p + X.rotated(Y, i * PI * .5) * .164
		beam(brace - Y * .25, brace + Y * .25, .019, IRON)


func _grotto() -> void:
	for i in 7:
		var stem := Vector3(18.2 + i * 1.93, 0., -18.93)
		var fork := stem + Y * rng.randf_range(2., 3.45)
		beam(stem - Y, fork, .71, BARK, .45, 8)
		for side in [-1., 1.]:
			var branch := fork + Vector3(side * 1.62, 1.62, .21)
			beam(fork, branch, .42, OAK, .21)
			beam(branch, branch + Vector3(side, 2., -.46), .22, BARK, .115)
		for j in 4:
			var cap := fork + Vector3(rng.randf_range(-.32, .32), -.41 * j, .48)
			beam(cap, cap + Y * .13, .25, "c87839", .084, 8)
	for i in 7:
		var pile := Vector3(31.69, .48, -3.4 - i * 1.42)
		_crate(pile)
		if i in [1, 2, 4]:
			_crate(pile + Y * .98)
	for i in 4:
		var start := Vector3(16.54, 4.34, -6. - 2.6 * i)
		rope(start, start + X * 15., .46, .044, "947652")
		for j in 5:
			var p := start + X * (j * 2.82 + 1.8)
			var d := p.x - start.x
			p.y -= 1.84 * d / 15. * (1. - d / 15.)
			quad(p - X * .31, p + X * .31, p - Y * .29, p - X * .31, "bc8244" if j % 2 else "5a8361")


func _crate(p: Vector3) -> void:
	slab(p, Vector3(.94, .94, 1.06), "764427")
	for y in [-.39, .39]:
		slab(p + Y * float(y), Vector3(1.04, .13, 1.12), "bd8555")
	slab(p - X * .48, Vector3(1.15, .134, .076), "bc8d58", PI / 2., .61)


func _powder_store() -> void:
	for row in 2:
		var start := Vector3(18.6 + row * 7.1, .05, -18.8)
		for i in 6:
			var p := start + X * (i * 1.07)
			for level in 2:
				_keg(p + Y * (level * 1.22))
		for i in 3:
			slab(start + X * 2.68 + Y * (i * 1.22 - .08), Vector3(6.71, .146, 1.16), "99623d")
		for side in [-.56, 5.91]:
			slab(start + X * float(side) + Y * 1.46, Vector3(.16, 3.52, 1.17), OAK)
	for i in 4:
		var p := Vector3(31.72, .47, -4.44 - i * 1.16)
		_crate(p)
		_crate(p + Y * 1.01)
	for i in 9:
		slab(Vector3(4.54 + i * 1.62, 5.42, 0.), Vector3(1.29, .24, 7.72), "54382e")
	for z in [-16.8, -10.6, -5.1]:
		var p := Vector3(24., 4.79, z)
		rope(p - X * 7.43, p + X * 7.43, .79, .061, IRON)
		for x in [-5., 5.]:
			beam(p + X * float(x) - Y * .46, p + X * float(x) + Z * 6.14 + Y * .22, .056, "b68b5c")


func _keg(p: Vector3) -> void:
	beam(p, p + Y * .57, .39, "9a3628", .472, 9)
	beam(p + Y * .57, p + Y * 1.06, .472, "b3462b", .39, 9)
	for h in [.12, .85]:
		var ring := p + Y * float(h)
		beam(ring, ring + Y * .084, .437, IRON, .437, 9)
	beam(p + Y * .47, p + Y * .64, .478, "d8ab66", .478, 9)


func _belfry() -> void:
	for i in 5:
		var frame := Vector3(18.75 + i * 2.63, 4.3, -18.93)
		beam(frame + Y * .35, frame + Y * .35 - Z * 1.25, .094, BRONZE)
		_bell(frame, 1.17 if i == 2 else .79)
	for side in [-1., 1.]:
		for i in 6:
			var seat := Vector3(24. + side * 7.81, .17, -6.57 - i * 1.72)
			slab(seat + Y * .76, Vector3(1.14, 2.74, 1.3), GLACIER[2])
			slab(seat + Y * 2.21, Vector3(1.26, .28, 1.48), GLACIER[4])
			beam(seat + Y * 4.44, seat + Y * 4.44 + X * float(side) * 1.31, .09, BRONZE)
			_bell(seat + Y * 4.11, .72)
	for z in [-5.1, -10.6, -16.8]:
		var p := Vector3(24., 7.46, z)
		_bell(p, 1.36)


func _bell(hook: Vector3, scale: float) -> void:
	var crown := hook - Y * .43
	beam(hook + Y * .41, crown, .072, IRON)
	var ring := crown
	for course: Vector3 in [Vector3(.22, .28, .29), Vector3(.59, .29, .42), Vector3(.25, .42, .63)]:
		var lip := ring - Y * course.x * scale
		beam(ring, lip, course.y * scale, BRONZE, course.z * scale, 10)
		ring = lip
	beam(ring + Y * .12, ring - Y * .05, .559 * scale, "e4ba64", .66 * scale, 10)
	beam(ring - Y * .04, ring - Y * (.21 * scale), .11 * scale, "6b4524")
