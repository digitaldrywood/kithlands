extends "res://wild_carving.gd"

const OAK := ["87492d", "a35f36", "b87540"]
const IRON := "414045"
const RIM := "858084"
const BRASS := "daa75c"
const CORD := "c2894a"
const ORE := ["553432", "904a35", "c66736", "e99450"]


func compose() -> ArrayMesh:
	var cart := Vector3(4.07, 0., 4.61)
	for j in 7:
		slab(Vector3(cart.x, .002, 2.35 + j * .475), Vector3(.92, .101, .17), OAK[j % 3])
	for side: float in [-1., 1.]:
		var rail := Vector3(cart.x + side * .31, .081, 3.8)
		slab(rail, Vector3(.072, .066, 3.06), RIM)
		slab(rail + Z * 1.41 + Y * .099, Vector3(.11, .16, .13), IRON)
	_wagon(cart)
	_winch(Vector3(-4.03, 0., 4.63))
	return finish()


func rescue_line() -> ArrayMesh:
	var splice := Vector3(-.779, 1.12, 2.34)
	for turn in 7:
		var top := splice - Y * (.046 * turn)
		beam(top, top - Y * .046, .11, CORD if turn % 2 else BRASS, .11, 12)
	var loop := splice - Y * .315
	beam(loop, Vector3(-.83, .38, -.89), .047, CORD)
	var arm := Vector3(-1.53, 1.78, 2.91)
	slab(arm - Z * .37, Vector3(.152, .14, .89), OAK[1])
	slab(arm + X * .27 - Z * .31, Vector3(.14, .14, .85), OAK[0], -.73)
	beam(arm - Y * .05, arm - Y * .22, .066, IRON)
	beam(arm - Y * .22, arm - Y * .265, .107, BRASS)
	beam(Vector3(-1.24, 1.27, 2.19), arm, .055, IRON)
	return finish()


func foreman_lamp() -> ArrayMesh:
	var base := Vector3(-.779, .25, 2.34)
	for i in 2:
		var p := base + Y * (.42 * i)
		beam(p, p + Y * .069, .194, BRASS, .175, 10)
	beam(base + Y * .49, base + Y * .595, .15, IRON, .05, 10)
	for i in 6:
		var upright := base + X.rotated(Y, TAU * i / 6.) * .149
		beam(upright, upright + Y * .43, .018, IRON, .018, 5)
	_texcoords.resize(_points.size())
	_texcoords.fill(Vector2(2, 0))
	var start := _points.size()
	beam(base + Y * .068, base + Y * .42, .132, "ffd171", .132, 10)
	for i in range(start, _points.size()):
		_texcoords.append(Vector2(6., 1. + _points[i].y - .5))
	return finish()


func siding() -> ArrayMesh:
	slab(Vector3.ZERO, Vector3(5.16, .052, 1.51), "322a2c")
	for end: float in [-1., 1.]:
		for i in 3:
			var tie := X * (end * (1.44 + .48 * i))
			slab(tie + Y * .028, Vector3(.19, .095, 1.36), OAK[i])
			for side: float in [-1., 1.]:
				slab(tie + Z * (side * .586) + Y * .082, Vector3(.072, .03, .072), RIM)
		for side: float in [-1., 1.]:
			var rail := X * (end * 1.815) + Z * (side * .438)
			slab(rail + Y * .103, Vector3(1.37, .09, .095), IRON)
			slab(rail + Y * .156, Vector3(1.37, .032, .126), "8999a1")
			slab(rail + X * (end * .589) + Y * .108, Vector3(.142, .12, .24), BRASS)
		for i in 5:
			var plank := X * ((i - 2) * 1.02) + Z * (end * .91)
			slab(plank, Vector3(1., .092, .3), OAK[(i + 1) % 3])
			for side: float in [-1., 1.]:
				slab(plank + X * (side * .42) + Y * .051, Vector3(.068, .024, .21), IRON)
		slab(Z * (end * 1.078), Vector3(5.16, .118, .046), RIM)
	var anchor := Z * 1.36
	slab(anchor, Vector3(.85, .095, .59), IRON)
	for side: float in [-1., 1.]:
		slab(anchor + X * (side * .348) + Y * .065, Vector3(.068, .054, .45), RIM)
	for i in 16:
		var a := X.rotated(Y, i * TAU / 16.)
		var b := X.rotated(Y, (i + 1) * TAU / 16.)
		beam(anchor + a * .234 + Y * .098, anchor + b * .234 + Y * .098, .044, BRASS)
	slab(Z * 1.112 + Y * .091, Vector3(.134, .156, .149), "8d512e")
	return finish()


func _wagon(p: Vector3) -> void:
	for end: float in [-1., 1.]:
		var axle := p + Z * (end * .35) + Y * .294
		beam(axle - X * .42, axle + X * .42, .044, IRON)
		for side: float in [-1., 1.]:
			var wheel := axle + X * (side * .31)
			beam(wheel - X * .046, wheel + X * .046, .18, IRON, .18, 12)
			beam(wheel + X * (side * .046), wheel + X * (side * .063), .133, RIM, .133, 10)
			beam(wheel + X * (side * .063), wheel + X * (side * .11), .082, BRASS, .082, 6)
	slab(p + Y * .408, Vector3(.51, .182, 1.28), IRON)
	for j in 4:
		var center := p + Y * (.56 + j * .153)
		for side: float in [-1., 1.]:
			slab(center + X * (side * .353), Vector3(.083, .146, 1.21), OAK[j % 3])
			slab(center + Z * (side * .566), Vector3(.64, .146, .08), OAK[(j + 1) % 3])
	for side: float in [-1., 1.]:
		var brace := p + X * (side * .257)
		for end: float in [-1., 1.]:
			var strap := brace + Z * (end * .618)
			slab(strap + Y * .78, Vector3(.081, .61, .038), IRON)
			for h: float in [.57, .99]:
				slab(strap + Y * h + Z * (end * .024), Vector3(.041, .041, .031), BRASS)
	for h: float in [.493, 1.087]:
		slab(p + Y * h, Vector3(.849, .071, 1.3), IRON)
	for j in 5:
		for side: float in [-1., 1.]:
			var center := p + X * (side * .154) + Z * ((j - 2) * .196) + Y * 1.103
			crag(center, Vector3(.172, rng.randf_range(.104, .239), .14), ORE, 5, .43)
	for j in 3:
		crag(p + Z * ((j - 1) * .26) + Y * 1.17, Vector3(.165, .26, .172), ORE, 5, .32)


func _winch(p: Vector3) -> void:
	for side: float in [-1., 1.]:
		var post := p + X * (side * .291)
		slab(post + Y * .481, Vector3(.126, 1.29, .153), OAK[0])
		slab(post, Vector3(.175, .19, .97), OAK[2])
		for end: float in [-1., 1.]:
			beam(post + Z * (end * .41), post + Y * .73, .061, OAK[1])
		beam(post + Y * .93 - X * .09, post + Y * .93 + X * .09, .108, IRON)
	var axle := p + Y * .93
	for j in 11:
		var turn := axle + X * ((j - 5) * .035)
		beam(turn - X * .017, turn + X * .017, .186, CORD, .186, 10)
	for side: float in [-1., 1.]:
		var hub := axle + X * (side * .21)
		beam(hub - X * .018, hub + X * .018, .233, IRON, .233, 12)
	var crank := axle + X * .39
	beam(crank, crank + Y * .267, .036, BRASS)
	beam(crank + Y * .267, crank + Y * .267 - X * .215, .042, OAK[2])
	var pulley := Vector3(-3.27, 3.82, 2.05)
	beam(pulley, pulley + Y * .52 - Z * .23, .053, IRON)
	beam(pulley - Z * .081, pulley + Z * .081, .201, IRON, .201, 12)
	beam(pulley + Z * .081, pulley + Z * .1, .101, BRASS, .101, 8)
	rope(axle + Z * .16, pulley - X * .189, .072, .024, CORD)
	beam(pulley + X * .189, pulley + X * .189 - Y * .624, .024, CORD)
	beam(pulley + X * .189 - Y * .624, pulley + X * .189 - Y * .806, .081, BRASS)
