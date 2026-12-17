extends "res://wild_carving.gd"


func build(id: String, step: int) -> void:
	var near := Vector3(-.68, 0, 1.74)
	var far := Vector3(1.53, 0, -1.74)
	match id:
		"alden":
			_sluice(near, step)
			_piles(far, step)
		"mira":
			_well(near, step)
			_briar(far, step)
		"kest":
			_thicket(near, step)
			_scout(far, step)


func _piles(p: Vector3, step: int) -> void:
	for i in 2:
		var foot := p + Vector3(i - .54, 0, i * .22 - .11)
		var head := foot + Vector3(.05, .64 - .21 * i, 0.)
		beam(foot - Y * .03, head, .111, "664036", .091)
		beam(head, head + Y * .025, .092, "d9a664")
		for j in 3:
			var knot := head - Y * (.096 + j * .033)
			beam(knot, knot + Y * .034, .115, "d6aa69", .12, 9)
		var a := head - Y * .13
		var b := a + Vector3(.35 - .7 * i, -.15, .08)
		beam(a, b, .038, "c69a54")
		for j in 4:
			var end := b + Vector3(.082 - .164 * i, -.064 + .023 * j, .062 * sin(j * 2.))
			beam(b, end, .015, "fadd96", .006, 4)
	if step != 1:
		slab(p + Y * .126, Vector3(1.47, .16, .12), "74513d", -.22, -.074)
		slab(p + Z * .31 + Y * .048, Vector3(1.37, .093, .155), "aa7343", .17)


func _sluice(p: Vector3, step: int) -> void:
	if step == 7:
		var hub := p + Y * .065
		arch(hub, .48, .1, .18, ["693729", "956442", "c88a52"], 14)
		beam(hub - Z * .27, hub + Z * .27, .125, "48565a", .12, 10)
		beam(hub + Z * .27, hub + Z * .32, .091, "c79347", .086, 8)
		for i in 7:
			var angle := (i + .5) * PI / 7.
			var spoke := X.rotated(Z, angle)
			beam(hub, hub + spoke * .52, .041, "9d6235", .036, 5)
			slab(hub + spoke * .59, Vector3(.12, .058, .57), "b57642", 0., angle)
		return
	var high := .23 if step == 1 else .43
	for s: float in [-1., 1.]:
		var base := p + X * s * .46
		slab(base + Y * high * .5, Vector3(.12, high + .035, .54), "744530")
		for j in 3:
			var u := base + Z * (j * .176 - .176) + Y * high
			var end := u - X * s * (.28 + .066 * j) - Y * (.041 + .058 * j)
			beam(u, end, .042, "648183", .031, 5)
			beam(u + X * s * .075, u, .061, "c28a4d", .054, 6)
	if step == 3:
		for i in 5:
			crag(p + Vector3(i * .205 - .41, -.016, .314), Vector3(.172, .14 + .12 * sin(i), .157), ["34433b", "655943", "889247"], 5)


func _well(p: Vector3, step: int) -> void:
	var stone := ["697c73", "a3a290", "798986"]
	if step == 7:
		arch(p - Y * .025, .55, .153, .3, stone, 13)
		for s: float in [-1., 1.]:
			_flower(p + X * s * .62 + Z * .215, .31, "fff9d8")
	else:
		for row in 2:
			for i in 6 - row:
				if row and i > (2 if step == 1 else 0):
					continue
				var a := (i - 2.5 + row * .5) * .52
				var center := p + Vector3(.595 * sin(a), .075 + .17 * row, .595 * cos(a) - .245)
				slab(center, Vector3(.298, .187, .19), stone[(i + row) % 3], a)
	for i in 6:
		var base := p + Vector3(i * .185 - .48, -.018, -.12)
		var crook := base + Vector3(.12, .29 + .105 * cos(i), .18)
		var tip := base + Vector3(.25, .008, .555)
		beam(base, crook, .063, "65412d", .046, 5)
		beam(crook, tip, .046, "986442", .021, 5)


func _briar(p: Vector3, step: int) -> void:
	for i in 4:
		var foot := p + Vector3(i * .35 - .525, 0., .15 * cos(i * PI))
		var bend := foot + Vector3(.12, .34 + .09 * sin(i * 2.), .07)
		beam(foot, bend, .063, "50384d", .041)
		beam(bend, bend + Vector3(-.16, .124, -.067), .041, "966044", .006)
		for s: float in [-1., 1.]:
			var thorn := foot.lerp(bend, .5 + .21 * s)
			beam(thorn, thorn + X * .135 * s + Y * .069, .039, "d18a72", .004, 4)
		if step != 1:
			_flower(foot - Z * .18, .44 + .13 * cos(i), "bd5a91" if step == 3 else "fef9da")


func _flower(p: Vector3, height: float, color: String) -> void:
	var crown := p + Y * height
	beam(p, crown, .022, "5c8853")
	for i in 7:
		var u := X.rotated(Y, i * TAU / 7.)
		var v := u.cross(Y)
		var mid := crown + u * .105 + Y * .04
		quad(crown, mid + v * .064, crown + u * .174 + Y * .112, mid - v * .064, color)
	beam(crown, crown + Y * .068, .08, "edb64d", .037, 8)


func _thicket(p: Vector3, step: int) -> void:
	for i in 3:
		var root := p + Vector3(i * .43 - .41, 0., .125 * cos(i * PI))
		var u := Vector3(.18 * (i - 1), .45, -.28)
		if step == 7:
			u = Vector3(.51, .14, -.27)
		beam(root, root + u, .023, "ae893e", .012, 4)
		for j in 6:
			var node := root + u * (.14 * j + .1)
			for s: float in [-1., 1.]:
				var tip := node + u * .18 + X * (.21 - j * .022) * s
				quad(node, tip - u * .09, tip + Y * .047, node + u * .09, "d27a2e" if step == 7 else "85a542")
	for j in 3:
		var root := p + Vector3(j * .45 - .67, .017, .37)
		var axis := Vector3(.48, .038, .14 * cos(j * PI))
		beam(root, root + axis, .014, "edd78a", .005, 4)
		for s: float in [-1., 1.]:
			var side := Z * s * .084
			quad(root + axis * .21, root + axis * .34 + side, root + axis * .78 + side, root + axis, "f9eacc" if s > 0 else "6898aa")


func _scout(p: Vector3, step: int) -> void:
	if step == 1:
		for i in 3:
			var a := p + Vector3(i * .23 - .6, .074, i * .17 - .31)
			beam(a, a + Vector3(.78, .058 * i, .22), .091, "694a36", .07)
		return
	if step == 3:
		for i in 7:
			var a := p + X * (i * .17 - .51)
			arch(a, .308, .031, .038, ["c88c4a", "956737"], 8)
			if i > 0:
				for s: float in [-1., 1.]:
					slab(a + Z * .307 * s - X * .085 + Y * .041, Vector3(.18, .115, .056), "784731")
		return
	slab(p + Y * .151, Vector3(.88, .311, .605), "84432c")
	slab(p + Y * .331 - Z * .058, Vector3(.906, .091, .55), "c08043")
	for s: float in [-1., 1.]:
		var a := p + X * s * .264
		slab(a + Y * .391, Vector3(.091, .041, .58), "522f2d")
		slab(a + Y * .208 + Z * .294, Vector3(.091, .357, .053), "522f2d")
		slab(a + Y * .21 + Z * .33, Vector3(.133, .118, .031), "d8aa57")
	for i in 6:
		var a := p + Vector3(.3 + i * .12, .407 - .074 * i, -.177)
		var b := a + Vector3(.12, -.074, .04)
		quad(a, a + Z * .24, b + Z * .24, b, "ca4c36")
