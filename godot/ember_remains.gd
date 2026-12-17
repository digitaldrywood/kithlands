extends "res://wild_carving.gd"


func build(id: String, step: int) -> void:
	var near := Vector3(-.65, 0., 1.74)
	var far := Vector3(1.55, 0., -1.74)
	var end := Vector3(2., 0., 1.72)
	match id:
		"rook":
			_orchard(near, far, end, step)
		"brin":
			_siding(near, far, end, step)
		"vara":
			_court(near, far, end, step)


func _orchard(p: Vector3, q: Vector3, end: Vector3, step: int) -> void:
	beam(q - X * .71 + Y * .11, q + X * .57 + Y * .14, .14, "392426", .102, 9)
	beam(q + Y * .14, q + Vector3(.29, .39, -.27), .084, "4c2b22", .038)
	beam(q + Y * .157, q + Vector3(-.17, .26, -.36), .05, "361f23", .012)
	for i in 4:
		var root := q + Vector3(-.59 + i * .31, .158, .117)
		beam(root, root + Vector3(.21, .022, -.026), .017, "fc7539", .003, 4)
	for i in 3:
		var fruit := q + Vector3(-.41 + i * .27, .082, .29 + rng.randf_range(-.06, .06))
		beam(fruit - Y * .09, fruit, .053, "9b2523", .108, 7)
		beam(fruit, fruit + Y * .077, .108, "ea5030", .052, 7)
		beam(fruit + Y * .07, fruit + Y * .14 + X * .032, .014, "62341b", .009, 4)
	if step == 1:
		for i in 5:
			var coal := p + Vector3(.27 * cos(i * 2.5), -.014, .19 * sin(i * 2.5))
			crag(coal, Vector3(.155, .14 + .033 * i, .13), ["332630", "ee5920", "44292c"], 6)
		return
	if step == 3:
		beam(p, p + Y * .16, .27, "402e31", .17, 9)
		beam(p + Y * .16, p + Y * .43, .17, "9c5430", .416, 12)
		beam(p + Y * .43, p + Y * .47, .43, "e7aa58", .43, 12)
		beam(p + Y * .47, p + Y * .486, .39, "ed6026", .39, 12)
		for i in range(-3, 4):
			var rim := X * sqrt(.17 - i * i * .01)
			var bar := p + Z * i * .1 + Y * .49
			beam(bar - rim, bar + rim, .029, "34252b", .029, 5)
		return
	for i in 5:
		var level := p + Y * (.044 + i * .059)
		beam(level - Y * .043, level + Y * .032, .31 + i * .04, "ad6230" if i % 2 else "da9046", .33 + i * .04, 12)
	for i in 8:
		var radial := Vector3(cos(i * PI / 4.), 0., sin(i * PI / 4.))
		beam(p + radial * .32, p + radial * .515 + Y * .331, .024, "663924", .02, 5)
	for i in 4:
		var seed := p + Vector3(.203 * cos(i * PI * .5), .31, .2 * sin(i * PI * .5))
		crag(seed, Vector3(.15, .21, .147), ["bc4421", "eb7c2e", "ffc966"], 6, .22)
	for i in 3:
		var gouge := end + Z * (i - 1) * .124
		beam(gouge - X * .32, gouge + X * .31 + Z * .09, .048, "4a2928", .01, 5)


func _siding(p: Vector3, q: Vector3, end: Vector3, step: int) -> void:
	for i in range(-2, 3):
		var tie := p + X * i * .406
		slab(tie + Y * .042, Vector3(.185, .126, .94), "724a34", rng.randf_range(-.08, .08))
		for side: float in [-1., 1.]:
			beam(tie + Y * .1 + Z * side * .344, tie + Y * .155 + Z * side * .344, .034, "b49c76", .037, 5)
	for side: float in [-1., 1.]:
		var rail := p + Z * side * .25
		slab(rail + Y * .16, Vector3(1.91, .125, .088), "4e4746")
		slab(rail + Y * .23, Vector3(1.91, .035, .113), "a39d90")
	if step == 1:
		slab(q + Y * .115, Vector3(1.4, .23, .205), "754337", -.29)
		beam(q + Z * .313, q + Z * .313 + Y * .22, .209, "96542b", .176, 8)
		beam(q + Z * .313 + Y * .22, q + Z * .313 + Y * .312, .165, "e0ad64", .096, 8)
		beam(q + Z * .313 + Y * .308, q + Z * .313 + Y * .332, .092, "4d2923", .093, 8)
		return
	var axle := q + Vector3(0., .342, 0.)
	for side: float in [-1., 1.]:
		var center := axle + Z * side * .296
		arch(center, .269, .066, .1, ["9f5f38", "784124", "d08a47"], 12, TAU)
		for i in 3:
			var spoke := X.rotated(Z, i * PI / 3.) * .28
			beam(center - spoke, center + spoke, .039, "623a28", .039, 5)
		beam(center - Z * .08, center + Z * .08, .092, "c47e42", .092, 7)
	beam(axle - Z * .393, axle + Z * .393, .051, "4c5158", .051, 8)
	if step == 3:
		for i in range(-3, 4):
			var strand := axle + Z * i * .064
			beam(strand - Z * .033, strand + Z * .033, .213, "c59558", .2, 9)
	else:
		for i in 3:
			crag(end + X * (i - 1) * .275, Vector3(.226, .49 - i * .111, .267), ["594c4b", "875542", "a69683"], 6)
		slab(p + Y * .122, Vector3(.52, .033, .31), "745447")
		for side: float in [-1., 1.]:
			slab(p + Y * .142 + Z * side * .044, Vector3(.18, .013, .036), "eee7c9", side * .612)


func _court(p: Vector3, q: Vector3, end: Vector3, step: int) -> void:
	for i in range(-2, 3):
		var shard := q + Vector3(i * .232, -.023, .19 * sin(i * 1.3))
		var tall := .254 + .084 * (step - 1) - .109 * absf(i)
		crag(shard, Vector3(.151, tall, .134), ["335291", "4594cc", "8fdef3", "dffbfc"], 5, .135)
	if step == 1:
		beam(p, p + Y * .085, .448, "70503c", .448, 12)
		beam(p + Y * .085, p + Y * .109, .405, "273354", .405, 12)
		for i in 10:
			var angle := i * TAU / 12.
			slab(p + Y * .117 + X.rotated(Y, angle) * .335, Vector3(.082, .023, .026), "e4c376", angle)
		for angle in [.81, 2.57]:
			var hub := p + Y * .147
			beam(hub, hub + X.rotated(Y, angle) * .287, .032, "f2d18d", .01, 5)
		return
	for i in 3:
		var leaf := p + Vector3((i - 1) * .406, .017, sin(i * 4.) * .202)
		slab(leaf, Vector3(.378, .045, .504), "eddbb7", .13 * i)
		for j in 4:
			slab(leaf + Y * .025 + Z * (.061 * j - .14), Vector3(.229, .009, .016), "4a3961", .13 * i)
		beam(leaf + X * .06 + Z * .14 + Y * .038, leaf + X * .06 + Z * .14 + Y * .059, .079, "aa263a", .065, 8)
	if step == 7:
		slab(end + Y * .073, Vector3(.849, .154, .524), "3b1f40")
		for side: float in [-1., 1.]:
			var cover := end + X * side * .215
			slab(cover + Y * .197, Vector3(.414, .117, .5), "c9a573", 0., side * .106)
			slab(cover + Y * .26, Vector3(.409, .021, .478), "ffe8be", 0., side * .106)
			for i in 5:
				slab(cover + Y * .275 + Z * (i - 2) * .059, Vector3(.257, .012, .018), "343555", 0., side * .106)
