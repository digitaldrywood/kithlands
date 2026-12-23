extends "res://wild_carving.gd"


func build(id: String, step: int) -> void:
	var near := Vector3(-.52, 0., 1.74)
	var far := Vector3(1.73, 0., -1.73)
	var spill := Vector3(1.48, 0., 1.67)
	match id:
		"fenn":
			_shell(far, .82 if step == 1 else 1., step == 3)
			match step:
				1:
					_discarded_draught(near)
				3:
					_coral(near)
					_vial(spill, "a470c5")
				7:
					_crate(near)
					_coral(spill)
		"oren":
			_reeds(far)
			match step:
				1:
					_reeds(near, true)
				3:
					_pool(near)
					_reeds(spill, true)
				7:
					_basket(near)
					_pool(spill)
		"sol":
			_lintel(far, step == 1)
			match step:
				1:
					_lintel(near, false)
				3:
					_lamp(near)
					_lamp(spill, .63)
				7:
					_wicks(near)
					_lamp(spill)


func _shell(p: Vector3, scale: float, rose: bool) -> void:
	var pearl := ["ede4bb", "93dcca", "fff3cf", "82bfb8"]
	var lip := "fa9764" if rose else "3bbec6"
	for i in 12:
		var a := -.96 + i * .16
		var b := a + .16
		var tip := p + Vector3(.54 * sin(a), .48 * cos(a), .28) * scale
		var next := p + Vector3(.54 * sin(b), .48 * cos(b), .28) * scale
		var base := p + Vector3(.09 * sin(a), -.02, -.22) * scale
		var edge := p + Vector3(.09 * sin(b), -.02, -.22) * scale
		var u := base.lerp(tip, .78) - Z * .056
		var v := edge.lerp(next, .78) - Z * .056
		if i == 7 or i == 8:
			tip = u.lerp(tip, .16)
			next = v.lerp(next, .16)
		quad(base, edge, v, u, pearl[i % 4])
		quad(u, v, next, tip, lip)
		if i % 2 == 0:
			beam(base, u, .012, "195670", .022, 4)
			beam(u, tip, .022, "f9cc82", .009, 4)
	for i in 3:
		crag(p + Vector3(.3 - .31 * i, -.015, -.22 + .07 * i), Vector3(.18, .1 + .026 * i, .15), ["125666", "308898", lip], 5)


func _discarded_draught(p: Vector3) -> void:
	_draught(p, Y, 1., true)
	var tilt := Vector3(.96, -.16, .23).normalized()
	var heel := p + Vector3(.27, .147, -.104)
	_draught(heel, tilt, .8, false)
	var stain := heel + tilt * .43
	stain.y = .012
	for i in 14:
		var a := X.rotated(Y, TAU * i / 14.)
		var b := X.rotated(Y, TAU * (i + 1) / 14.)
		var u := a * Vector3(.32, 0., .17) * (1. if i % 2 else .76)
		var v := b * Vector3(.32, 0., .17) * (.76 if i % 2 else 1.)
		quad(stain, stain + v * .57, stain + u * .57, stain, "174997")
		quad(stain + u * .57, stain + v * .57, stain + v, stain + u, "237fba")
	for i in 4:
		var drop := stain + Vector3(.14 * i - .125, .002, .212 + .044 * sin(i * 2.))
		beam(drop - Y * .022, drop, .041, "1c559e", .001, 6)
	var cork := stain + Vector3(.174, .033, -.092)
	beam(cork, cork + Z * .097, .044, "a3552a", .05, 8)
	_lid(cork, -Z, .044)
	_lid(cork + Z * .097, Z, .05)
	beam(cork + Z * .052, cork + Z * .077, .05, "46345d", .053, 8)


func _lid(p: Vector3, axis: Vector3, radius: float) -> void:
	var start := axis.cross(X) * radius
	for i in 8:
		var a := start.rotated(axis, TAU * i / 8.)
		var b := start.rotated(axis, TAU * (i + 1) / 8.)
		quad(p, p + b, p + a, p, "cf9054")


func _draught(foot: Vector3, axis: Vector3, size: float, sealed: bool) -> void:
	var outline: Array[Vector2] = [
		Vector2(.091, 0.), Vector2(.125, .034), Vector2(.164, .141),
		Vector2(.151, .226), Vector2(.123, .286), Vector2(.067, .335),
		Vector2(.05, .371), Vector2(.05, .433), Vector2(.073, .441),
		Vector2(.073, .474), Vector2(.041, .474), Vector2(.041, .42)
	]
	var colors := [
		"875237", "16346a", "1e5894", "2885bd", "59bbd5", "147294",
		"3999a4", "986027", "db9f50", "f8ce82", "103445"
	]
	var front := axis.cross(X if sealed else Z).normalized()
	for i in 10:
		var a := front.rotated(axis, TAU * i / 10.)
		var b := front.rotated(axis, TAU * (i + 1) / 10.)
		var u := foot + a * outline[0].x * size
		var v := foot + b * outline[0].x * size
		quad(foot, u, v, foot, "102d45")
		for j in colors.size():
			var profile: Vector2 = outline[j + 1] * size
			var center := foot + axis * profile.y
			var next_u := center + a * profile.x
			var next_v := center + b * profile.x
			var hue: String = colors[j]
			if j in [2, 3, 4] and i in [1, 6]:
				hue = "95e8ea" if j == 4 else "4ba6c8"
			quad(u, next_u, next_v, v, hue)
			u = next_u
			v = next_v
		quad(foot + axis * .42 * size, v, u, foot + axis * .42 * size, "102138")
	if sealed:
		beam(foot + Y * .473, foot + Y * .54, .042, "ad6033", .052, 8)
		_lid(foot + Y * .54, Y, .052)
		slab(foot + Y * .54, Vector3(.067, .006, .018), "623427")
		for i in 4:
			var facing := Z.rotated(Y, i * PI * .5)
			var seal := foot + facing * .155 + Y * .174
			slab(seal, Vector3(.092, .092, .021), "edbd60", i * PI * .5, PI * .25)
			slab(seal + facing * .014, Vector3(.053, .053, .014), "943d2f", i * PI * .5, PI * .25)


func _vial(p: Vector3, hue: String, scale := 1.) -> void:
	beam(p - Y * .016, p + Y * .24 * scale, .125 * scale, hue, .108 * scale, 8)
	beam(p + Y * .24 * scale, p + Y * .3 * scale, .108 * scale, "afe6cc", .054 * scale, 8)
	beam(p + Y * .3 * scale, p + Y * .38 * scale, .061 * scale, hue)
	beam(p + Y * .355 * scale, p + Y * .398 * scale, .08, "f6c16c")
	beam(p + Y * .398 * scale, p + Y * .436 * scale, .076, "986342", .066, 6)
	beam(p + Y * .105 * scale, p + Y * .16 * scale, .126 * scale, "efe0b3", .12 * scale, 8)


func _crate(p: Vector3) -> void:
	for i in 4:
		slab(p + X * (.22 * i - .33) + Y * .018, Vector3(.206, .07, .63), "895237")
	for side: float in [-1., 1.]:
		slab(p + X * .415 * side + Y * .16, Vector3(.07, .32, .65), "a06b46")
		slab(p + Z * .284 * side + Y * .098, Vector3(.8, .142, .055), "cd9056")
		slab(p + Z * .284 * side + Y * .235 + X * .22 * side, Vector3(.35, .099, .055), "875137", 0., side * .14)
	for i in 3:
		_vial(p + X * (.25 * i - .25) + Y * .066, "2bd99e", 1. if i == 0 else .83)


func _coral(p: Vector3) -> void:
	for i in 5:
		var a := TAU * i / 5
		var axis := X * cos(a) + Z * sin(a)
		var fork := p + axis * .17 + Y * rng.randf_range(.16, .34)
		beam(p - Y * .02, fork, .066, "9b3b57", .046)
		for signum: float in [-1., 1.]:
			var end := fork + axis * .14 * signum + Y * rng.randf_range(.14, .29)
			beam(fork, end, .047, "ed795c", .031)
			beam(end, end + Y * .052, .034, "ffe0ae", .018, 5)


func _tub(p: Vector3, radius: float, fill: String) -> void:
	var surface := p + Y * .13
	for i in 12:
		var a := X.rotated(Y, TAU * i / 12.)
		var b := X.rotated(Y, TAU * (i + 1) / 12.)
		var u := p + a * radius
		var v := p + b * radius
		quad(u - Y * .02, u + Y * .17, v + Y * .17, v - Y * .02, "855032" if i % 2 else "a56d46")
		quad(u + Y * .17, u + Y * .17 - a * .039, v + Y * .17 - b * .039, v + Y * .17, "d6a05f")
		quad(u + Y * .17 - a * .039, u + Y * .13 - a * .039, v + Y * .13 - b * .039, v + Y * .17 - b * .039, "66392a")
		quad(surface, surface + b * (radius - .039), surface + a * (radius - .039), surface, fill)


func _reeds(p: Vector3, bent := false) -> void:
	_tub(p, .265, "382725")
	for i in 7:
		var axis := X.rotated(Y, i * 2.4)
		var root := p + axis * .135 + Y * .11
		var knee := root + Y * rng.randf_range(.12, .24)
		var top := knee + axis * (.24 if bent else .104) + Y * (.065 if bent else rng.randf_range(.16, .27))
		beam(root, knee, .023, "47623c", .02, 5)
		beam(knee, top, .02, "b7b863", .016, 5)
		var mid := knee + axis * .09
		var wide := axis.cross(Y) * .052
		quad(root, mid - wide, knee + axis * .28 + Y * .108, mid + wide, "76aa58")
		if i % 2 == 0:
			var up := knee.direction_to(top)
			beam(top, top + up * .134, .044, "c78440", .035)
			beam(top + up * .134, top + up * .165, .023, "f9d390", .006)


func _pool(p: Vector3) -> void:
	_tub(p, .474, "24676a")
	p += Y * .112
	for i in 4:
		var center := p + X.rotated(Y, i * PI * .5) * .22 + Y * (.029 + i * .005)
		var radius := .192 - i * .017
		for j in 9:
			var a := X.rotated(Y, (j + i) * TAU / 10.)
			var b := X.rotated(Y, (j + i + 1) * TAU / 10.)
			quad(center, center + b * radius, center + a * radius, center, "7da74d" if j % 2 else "91b462")
		if i == 0:
			for j in 8:
				var dir := X.rotated(Y, j * TAU / 8.)
				var mid := center + dir * .074 + Y * .071
				var wing := dir.cross(Y) * .048
				quad(center, mid + wing, center + dir * .14 + Y * .196, mid - wing, "f5d7ea" if j % 2 else "b9a3eb")
			beam(center, center + Y * .09, .077, "f6b535", .05)


func _basket(p: Vector3) -> void:
	beam(p - Y * .014, p + Y * .04, .208, "98593b", .21, 8)
	for i in 8:
		var axis := X.rotated(Y, i * PI * .25)
		beam(p + axis * .204 - Y * .014, p + axis * .348 + Y * .32, .023, "815135", .018, 4)
	for j in 5:
		var r := .21 + j * .032
		var center := p + Y * (.024 + .067 * j)
		for i in 8:
			var a := X.rotated(Y, i * TAU / 8.)
			var b := X.rotated(Y, (i + 1) * TAU / 8.)
			beam(center + r * a, center + r * b, .03, "deb66e" if (i + j) % 2 else "bc8249", .031, 4)
	arch(p + Y * .297, .31, .045, .047, ["996033", "c58d46"], 10)


func landing() -> ArrayMesh:
	for end: float in [-1., 1.]:
		var corner := Vector3(2.75, .017, 3.08) * end
		var bollard := corner - Z * (end * .86)
		for foot: Vector3 in [corner, bollard]:
			var high := .73 if foot == corner else .43
			var cap := foot + Y * high
			beam(foot - Y * .24, cap, .128, "67432e", .104, 9)
			beam(cap, cap + Y * .023, .102, "c49862", .108, 9)
			beam(cap - Y * .16, cap - Y * .07, .122, "36595a", .122, 9)
			for wrap in 3:
				var knot := foot + Y * (.122 + .042 * wrap)
				beam(knot, knot + Y * .039, .145, "d8ae6e" if wrap == 1 else "b37c44", .143, 9)
		rope(corner + Y * .47, bollard + Y * .23, .152, .028, "d7a864")
		var tray := corner - X * (end * .62) - Z * (end * .21)
		if end < 0.:
			_basket(tray)
		else:
			_reeds(tray)
	return finish()


func _lintel(p: Vector3, tall: bool) -> void:
	slab(p + Y * .048, Vector3(.79, .13, .61), "495363", .14)
	slab(p + Y * .142, Vector3(.69, .087, .54), "b2a491", .14)
	if tall:
		beam(p + Y * .186, p + Y * .57, .224, "756772", .215, 8)
		beam(p + Y * .48, p + Y * .528, .233, "dfaa5a", .233, 8)
		crag(p + Y * .55, Vector3(.217, .136, .21), ["635864", "938691", "b8afa7"], 8)
	else:
		slab(p + Y * .262, Vector3(.543, .164, .413), "806e76", -.18)
		for i in 3:
			slab(p + Y * .351 + Vector3(.14, 0., .026) * (i - 1), Vector3(.081, .024, .081), "ecc272", .61)
	crag(p + Vector3(.5, -.018, .19), Vector3(.156, .17, .17), ["453d52", "988786", "b8afa7"], 5)


func _lamp(p: Vector3, scale := 1.) -> void:
	var base := p + Y * .105 * scale
	beam(p - Y * .016, base, .202 * scale, "623535", .146 * scale, 10)
	beam(base, p + Y * .214 * scale, .164 * scale, "b26232", .335 * scale, 12)
	beam(p + Y * .214 * scale, p + Y * .253 * scale, .346 * scale, "f0b256", .346 * scale, 12)
	beam(p + Y * .252 * scale, p + Y * .259 * scale, .302 * scale, "432831", .299 * scale, 12)
	arch(p + Vector3(-.32, .231, 0.) * scale, .117 * scale, .034 * scale, .046 * scale, ["cf874a"], 8)
	beam(p + Vector3(-.449, .235, 0.) * scale, base - X * .113 * scale, .026, "b26232")


func _wicks(p: Vector3) -> void:
	for side: float in [-1., 1.]:
		var post := p + X * .59 * side
		beam(post - Y * .021, post + Y * .682, .059, "64372c", .049)
		beam(post + Y * .58, post + Y * .665, .063, "d8a352")
	rope(p - X * .59 + Y * .624, p + X * .59 + Y * .624, .128, .023, "c59757")
	for i in 6:
		var t := (i + 2.) / 9.
		var hook := p + X * (t - .5) * 1.18 + Y * (.624 - .512 * t * (1. - t))
		var end := hook + X * .059 - Y * rng.randf_range(.23, .399)
		beam(hook, end, .033, "fff1bf", .026)
		beam(end, end - Y * .044, .029, "563333", .015)
