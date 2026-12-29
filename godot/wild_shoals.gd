extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Launch = preload("res://shoal_launch.gd")
const Salt = preload("res://wild_salt.gd")
const OAK := "704330"
const PINE := "bc8752"
const SEA := "357a7a"
const RUST := "a14229"
const METAL := "4a4a55"
const ROPE := "d3af79"
const SAIL := "efdca8"
const BRASS := "dd9946"
const BRINE := "598e9d"


static func _barrel(c, key: String) -> void:
	var broad := key == "well"
	var r := .82 if broad else .55
	for i in 14:
		var a := i * TAU / 14.
		c.slab(Vector3(r * sin(a), .66, r * cos(a)), Vector3(r * .44, 1.36, .108), RUST if key == "pot" else PINE, a)
	for h in [.25, 1.08]:
		c.beam(Vector3.UP * h, Vector3.UP * (h + .105), r + .072, METAL, r + .072, 14)
	c.beam(Vector3.UP, Vector3.UP * 1.234, r, BRINE if broad else OAK, r, 14)
	if broad:
		for side in [-1., 1.]:
			c.beam(Vector3(side, -.2, 0.), Vector3(side, 2.6, 0.), .124, OAK)
		c.beam(Vector3(-1.32, 2.31, 0.), Vector3(1.32, 2.31, 0.), .104, OAK)
		c.beam(Vector3.UP * 1.27, Vector3.UP * 2.31, .033, ROPE)
	elif key == "crank":
		for i in 4:
			var a := i * PI / 4.
			var tip := Vector3(sin(a), 0., cos(a)) * 1.22
			c.beam(Vector3.UP * 1.308 - tip, Vector3.UP * 1.308 + tip, .063, ROPE)
		c.beam(Vector3.UP * 1.31, Vector3.UP * 1.52, .25, BRASS)
	elif key == "pot":
		c.arch(Vector3.UP * 1.29, .38, .059, .063, [ROPE], 9)


static func _capstan_forge(c: Carving) -> void:
	var base := Vector3(1.64, 0., -.53)
	c.beam(base, base + Vector3.UP * .79, .47, OAK, .41, 10)
	for y in [.13, .66]:
		var band: Vector3 = base + Vector3.UP * y
		c.beam(band, band + Vector3.UP * .08, .485 - y * .07, METAL, -1., 10)
	c.slab(base + Vector3.UP * .82, Vector3(.77, .112, .57), METAL)
	c.slab(base + Vector3.UP * .96, Vector3(.36, .26, .32), METAL)
	c.slab(base + Vector3.UP * 1.145, Vector3(.91, .17, .43), METAL)
	c.slab(base + Vector3.UP * 1.24, Vector3(.91, .03, .43), "b2b4b5")
	c.beam(base + Vector3(.45, 1.12, 0.), base + Vector3(.91, 1.22, 0.), .13, "81858c", .019, 9)
	c.beam(base + Vector3(-.35, 1.32, -.03), base + Vector3(.25, 1.29, .33), .048, PINE)
	c.slab(base + Vector3(-.29, 1.365, 0.), Vector3(.19, .205, .38), METAL, -.53)
	var pan := Vector3(1.64, 0., -1.72)
	c.beam(pan, pan + Vector3.UP * .88, .51, "55382e", .45, 10)
	c.beam(pan + Vector3.UP * .8, pan + Vector3.UP * 1.04, .45, METAL, .63, 10)
	c.beam(pan + Vector3.UP * 1.04, pan + Vector3.UP * 1.07, .54, "df4c19", .51, 10)
	for i in 12:
		var coal := pan + Vector3(.38 * cos(i * 2.4), 1.07, .38 * sin(i * 2.4))
		c.slab(coal, Vector3(.19, .105, .155), "f8a033" if i % 4 == 0 else "372625", i * .76, .24)


static func _mast(c, key: String) -> void:
	var flag := key in ["ferry", "return", "coast", "flag", "kite", "shale", "cod", "bank"]
	var h := 4.19 if flag else 2.71
	c.beam(Vector3.DOWN * .36, Vector3.UP * h, .171, OAK, .094)
	c.beam(Vector3(-1., h - .37, 0.), Vector3(1., h - .37, 0.), .076, PINE)
	c.beam(Vector3.UP * h, Vector3.UP * (h + .176), .119, BRASS)
	if flag:
		var tint := SEA if key in ["return", "kite", "bank"] else RUST
		for i in 6:
			var z := .118 * sin(.91 * i)
			var y := h - .54 - .243 * i
			c.slab(Vector3(0., y, z + .214), Vector3(1.61, .256, .072), SAIL if i in [1, 4] else tint)
		for side in [-1., 1.]:
			c.beam(Vector3(side * 1.21, -.11, .11), Vector3(side * 1.21, .83, .11), .156, METAL)
			c.rope(Vector3(side * 1.21, .76, .11), Vector3(0., h - .21, .04), .171, .028, ROPE)
	else:
		for side in [-1., 1.]:
			var x: float = side * .697
			c.beam(Vector3(x, h - .37, 0.), Vector3(x, h - .72, 0.), .037, ROPE)
			var bell := key == "reef"
			c.beam(Vector3(x, h - 1.48, 0.), Vector3(x, h - .7, 0.), .431 if bell else .28, BRASS if bell else "ffaf48", .161 if bell else .28)
			c.beam(Vector3(x, h - 1.56, 0.), Vector3(x, h - 1.45, 0.), .437 if bell else .295, METAL)


static func _loft(c, key: String) -> void:
	for side in [-1., 1.]:
		var x: float = 1.31 * side
		c.beam(Vector3(x, -.22, 0.), Vector3(x, 2.56, 0.), .134, OAK)
		c.beam(Vector3(x, 1.69, 0.), Vector3(x * .51, 2.32, 0.), .082, PINE)
	c.beam(Vector3(-1.49, 2.29, 0.), Vector3(1.49, 2.29, 0.), .109, OAK)
	for i in 9:
		var x := (i - 4) * .321
		if key != "air":
			c.slab(Vector3(x, 2.55, 0.), Vector3(.32, .128, 1.944), SEA if i % 2 else SAIL)
		if key == "air":
			c.slab(Vector3(x, 1.9 - .16 * sin(i), .114), Vector3(.278, .76 + .32 * sin(i), .057), SAIL)
		elif key == "ward":
			c.rope(Vector3(x, 2.32, .115), Vector3(-x, .82, .117), .33, .026, ROPE)
		elif key != "rack":
			c.slab(Vector3(x, .481, .06), Vector3(.307, .952, .741), PINE)
		if key == "rack":
			c.slab(Vector3(x, .608, .11), Vector3(.322, .391, 1.2), SAIL if i % 3 else RUST)


static func _timber(c, key: String) -> void:
	for i in 7:
		var x := (i - 3) * .374
		c.slab(Vector3(x, .414, 0.), Vector3(.359, .79, 1.25), OAK if i % 2 else PINE)
	if key in ["scale", "tag"]:
		c.beam(Vector3.UP * .78, Vector3.UP * 2.04, .083, BRASS)
		c.beam(Vector3(-.81, 1.89, 0.), Vector3(.81, 2., 0.), .054, BRASS)
		for side in [-1., 1.]:
			var x: float = side * .733
			for z in [-.303, .303]:
				c.beam(Vector3(x, 1.214, z), Vector3(x, 1.947 + x * .067, 0.), .021, METAL)
			c.beam(Vector3(x, 1.113, 0.), Vector3(x, 1.21, 0.), .174, BRASS, .388)
	elif key in ["keel", "hull"]:
		for i in 5:
			var x := (i - 2) * .507
			for side in [-1., 1.]:
				c.beam(Vector3(x, .83, 0.), Vector3(x, 1.32 + .193 * cos(i), side * .79), .087, OAK)
				c.beam(Vector3(x, 1.32 + .193 * cos(i), side * .79), Vector3(x, 1.72, side * .88), .078, PINE)
	elif key in ["cable", "hook", "rope"]:
		for i in 6:
			c.arch(Vector3(-.9 + i * .36, .86, 0.), .234, .051, .092, [METAL if key == "cable" else ROPE], 10)
		c.beam(Vector3(.12, .825, .13), Vector3(.12, 1.92, .13), .079, METAL)
		c.arch(Vector3(-.19, 1.88, .13), .256, .093, .152, [BRASS], 13)
	else:
		for i in 4:
			c.crag(Vector3(-.766 + i * .485, .796, .018), Vector3(.363, .411 + .17 * sin(i), .38), [RUST, "c05036"] if key == "bag" else [METAL, SEA, "687564"])
		if key == "case":
			c.slab(Vector3.UP * 1.18, Vector3(1.88, .489, 1.), SAIL)
			c.slab(Vector3(0., 1.18, .02), Vector3(.164, .507, 1.054), RUST)


static func _crane_house(c) -> void:
	for i in range(-7, 8):
		c.slab(Vector3(i * .39, -.07, 0.), Vector3(.38, .22, 3.64), "916044" if i % 2 else "89553c")
	for side in [-1., 1.]:
		var x: float = side * 2.34
		for end in [-1., 1.]:
			var z: float = end * 1.36
			c.slab(Vector3(x, 1.72, z), Vector3(.3, 3.94, .3), OAK)
			c.slab(Vector3(x, .26, z), Vector3(.52, .61, .52), "647172")
			for h in [.63, 3.23]:
				c.slab(Vector3(x, h, z), Vector3(.35, .13, .35), METAL)
			c.beam(Vector3(x, 2.24, z), Vector3(x * .54, 3.52, z), .126, PINE)
			c.beam(Vector3(x, 2.46, z), Vector3(x, 3.45, 0.), .112, PINE)
			c.beam(Vector3(0., 4.89, z), Vector3(x, 3.57, z), .143, OAK)
		c.slab(Vector3(0., 3.56, side * 1.36), Vector3(5.54, .31, .28), OAK)
		c.slab(Vector3(x, 3.54, 0.), Vector3(.27, .31, 3.78), PINE)
		for row in 6:
			var run := .26 + row * .49
			c.slab(Vector3(side * run, 5.02 - run * .55, 0.), Vector3(.62, .14, 3.94), "366c6d" if row % 2 else "326262", 0., -side * .47)
		c.slab(Vector3(1.47 * side, 4.21, 1.99), Vector3(3.46, .18, .15), PINE, 0., -side * .5)
		c.slab(Vector3(2.95 * side, 3.4, 0.), Vector3(.14, .21, 4.16), OAK)
	c.slab(Vector3.UP * 5.09, Vector3(.32, .21, 4.18), BRASS)
	c.slab(Vector3(0., 4.12, 1.58), Vector3(.23, 1.27, .32), OAK)
	c.slab(Vector3(0., 3.76, 1.37), Vector3(.31, .28, 5.87), PINE)
	c.beam(Vector3(0., 4.84, 1.49), Vector3(0., 3.88, 4.06), .057, METAL)
	for side in [-1., 1.]:
		c.beam(Vector3(side * .14, 3.72, 3.96), Vector3(side * .14, 2.67, 3.96), .031, ROPE)
	c.beam(Vector3(0., 2.71, 3.82), Vector3(0., 2.71, 4.1), .21, METAL)
	c.arch(Vector3(0., 2.34, 4.), .18, .065, .12, [BRASS], 12, PI * 1.67)


static func _drydock(c, key: String) -> void:
	match key:
		"yard":
			for x in [-1.41, 1.41]:
				c.beam(Vector3(x, -.14, 0.), Vector3(x, 4.08, 0.), .19, OAK)
				c.beam(Vector3(x, 2.63, 0.), Vector3(x * .3, 3.93, 0.), .127, PINE)
			c.slab(Vector3.UP * 4.02, Vector3(3.44, .34, .41), OAK)
			for x in [-.18, .18]:
				c.beam(Vector3(x, 4., 0.), Vector3(x, 2.84, 0.), .037, ROPE)
			c.beam(Vector3(0., 2.96, -.24), Vector3(0., 2.96, .24), .296, METAL)
			c.arch(Vector3(0., 2.44, 0.), .23, .092, .15, [BRASS], 15, PI * 1.72)
		"wheel", "mirror":
			c.beam(Vector3.DOWN * .22, Vector3.UP * 1.68, .138, OAK)
			var center := Vector3.UP * 1.44 + Vector3.BACK * .21
			if key == "mirror":
				c.beam(center, center + Vector3.BACK * .11, .85, BRASS, .826, 20)
				c.beam(center, center + Vector3.BACK * .19, .764, "97dade", .702, 20)
			else:
				for i in 24:
					var a := TAU * i / 24.
					var b := a + TAU / 24.
					var u := Vector3(cos(a), sin(a), 0.)
					var v := Vector3(cos(b), sin(b), 0.)
					c.beam(center + u * .846, center + v * .846, .092, PINE)
					if i % 3 == 0:
						c.beam(center, center + u * 1.08, .057, OAK)
						c.beam(center + u, center + u * 1.13, .073, BRASS)
				c.beam(center, center + Vector3.BACK * .18, .196, BRASS)
		"steps":
			for i in 5:
				c.slab(Vector3(0., .122 + i * .214, .83 - i * .413), Vector3(2.42, .23, .405), PINE if i % 2 else OAK)
		"mark":
			c.slab(Vector3.UP * 1.375, Vector3(.39, 3.23, .24), OAK)
			for i in 14:
				c.slab(Vector3(0., .23 + .19 * i, .134), Vector3(.32 if i % 3 == 0 else .15, .071, .04), SAIL if i < 8 else RUST)


static func _landing(c) -> void:
	var planks := ["6d5745", "86654e", "907964", "766351"]
	for row in 46:
		var start := Vector3(-14.5, .015, row * .5 - 5.5)
		for col in 5:
			var a := start + Vector3.RIGHT * col * 5.8
			var b := a + Vector3.RIGHT * 5.76
			c.quad(a, b, b + Vector3.BACK * .475, a + Vector3.BACK * .475, planks[c.rng.randi_range(0, 3)])
	for s in [-1., 1.]:
		for i in 5:
			var toe := Vector3(s * (2. + i * 3.), 0., -5.35)
			c.beam(toe + Vector3.DOWN, toe + Vector3.UP * 1.29, .214, OAK)
			for h in [.8, 1., 1.24]:
				c.beam(toe + Vector3.UP * h, toe + Vector3.UP * (h + .085), .242, ROPE)
			if i < 4:
				c.rope(toe + Vector3.UP, toe + Vector3.UP + Vector3.RIGHT * 3. * s, .3, .061, ROPE)
		var post := Vector3(s * 13., 0., -2.)
		var hook := post + Vector3(-s * 5., 5., 0.)
		c.beam(post, post + Vector3.UP * 7., .31, OAK, .23)
		c.beam(post + Vector3.UP * 2., hook, .195, PINE)
		c.beam(post + Vector3.UP * 4.6, hook, .144, OAK)
		c.rope(post + Vector3.UP * 7., hook, .14, .052, METAL)
		c.beam(hook, hook + Vector3.DOWN * 2.33, .053, METAL)
		c.arch(hook + Vector3.DOWN * 2.59, .27, .075, .115, [BRASS], 12, PI * 1.7)
		for i in 4:
			var box := post + Vector3(-s * (i % 2) * 1.4, .63, 1.75 + floori(i / 2.) * 1.5)
			c.slab(box, Vector3.ONE * 1.24, PINE)
			for band in [-.47, .47]:
				c.slab(box + Vector3.RIGHT * band, Vector3(.123, 1.28, 1.28), METAL)
			c.slab(box + Vector3.BACK * .643, Vector3(1.5, .143, .07), OAK, 0., .73)


static func _lightship(c) -> void:
	var boards := ["815841", "966e51", "875e43", "a57c54", "865c47"]
	c.slab(Vector3(0., -.07, 1.), Vector3(50., .15, 39.), "3b2d28")
	for i in 78:
		var z := -18.47 + i * .5
		var x := -25.
		while x < 25.:
			var length: float = minf(25. - x, 2. + (i * 3) % 6 if x == -25. else 8.)
			var a := Vector3(x + .022, .019, z)
			var b := a + Vector3.RIGHT * (length - .044)
			c.quad(a, b, b + Vector3.BACK * .446, a + Vector3.BACK * .446, boards[c.rng.randi_range(0, 4)])
			x += length
	for i in 32:
		var a := i * TAU / 32.
		var out := Vector3(sin(a), 0., cos(a))
		c.slab(out * 4. + Vector3.UP * .027, Vector3(.8, .014, .13), BRASS, a)
		if i % 4 == 0:
			c.slab(out * 3.45 + Vector3.UP * .027, Vector3(.15, .015, .88), SAIL, a)
	for s in [-1., 1.]:
		var x: float = s * 24.6
		for j in 14:
			var foot := Vector3(x, 0., -18.5 + j * 3.)
			c.beam(foot, foot + Vector3.UP * 1.47, .155, OAK)
			if j < 13:
				c.rope(foot + Vector3.UP, foot + Vector3.UP + Vector3.BACK * 3., .24, .055, ROPE)
		var root := Vector3(s * 11., 0., -10.)
		c.beam(root, root + Vector3.UP * 12., .34, OAK, .17, 10)
		for h in [.31, .62, 6.5, 9.3]:
			c.beam(root + Vector3.UP * h, root + Vector3.UP * (h + .14), .38, BRASS)
		for h in [6., 9.]:
			var yard: Vector3 = root + Vector3.UP * h
			c.beam(yard - Vector3.RIGHT * 4.3, yard + Vector3.RIGHT * 4.3, .13, PINE)
			for j in 12:
				var a := yard + Vector3(-3.9 + j * .65, -.1, .17)
				var b := a + Vector3.RIGHT * .65
				var dip := Vector3(0., -1.36 - .45 * sin(j * PI / 11.), .23)
				c.quad(a, b, b + dip, a + dip, SAIL if j in [1, 2, 9, 10] else RUST)
			for side in [-1., 1.]:
				c.rope(yard + Vector3.RIGHT * side * 4.2, root + Vector3.UP * (h + 2.7), .23, .046, ROPE)
		for j in 4:
			c.rope(root + Vector3.UP * 10., Vector3(x, 1., -15.5 + j * 6.), .46, .048, ROPE)


static func _rent(c, key: String) -> void:
	if key == "pail":
		for x in [-.74, .74]:
			c.beam(Vector3(x, 0., 0.), Vector3(x, 2., 0.), .097, OAK)
		c.slab(Vector3.UP * 1.93, Vector3(1.81, .16, .19), PINE)
		c.beam(Vector3.UP * 1.28, Vector3.UP * 1.91, .028, ROPE)
		c.arch(Vector3.UP * .91, .37, .044, .06, [METAL], 12)
		c.beam(Vector3.UP * .36, Vector3.UP * .93, .29, PINE, .37, 12)
		for h in [.45, .84]:
			c.beam(Vector3.UP * h, Vector3.UP * (h + .05), .265 + h * .14, METAL, -1., 12)
		c.beam(Vector3.UP * .93, Vector3.UP * .942, .317, BRINE, -1., 12)
		return
	if key == "brand":
		_barrel(c, "cask")
		c.arch(Vector3(0., .82, .63), .55, .085, .18, [BRASS], 16, TAU)
		c.slab(Vector3(.26, 1.17, .78), Vector3(.32, .38, .075), RUST)
		c.beam(Vector3(.26, 1.14, .8), Vector3(.26, 1.14, .85), .093, BRASS)
		return
	for x in [-.65, .65]:
		for z in [-.39, .39]:
			c.slab(Vector3(x, .45, z), Vector3(.13, .9, .13), OAK)
	for i in 4:
		c.slab(Vector3(0., .92, -.42 + i * .28), Vector3(1.78, .11, .268), PINE)
	match key:
		"tin":
			c.slab(Vector3(-.33, 1.17, 0.), Vector3(.72, .4, .63), SEA)
			c.slab(Vector3(-.33, 1.38, 0.), Vector3(.77, .079, .66), METAL)
			c.arch(Vector3(-.33, 1.4, 0.), .151, .028, .054, [BRASS], 9)
			c.beam(Vector3(.42, .98, 0.), Vector3(.42, 1.09, 0.), .17, SAIL, .29)
			c.beam(Vector3(.42, 1.09, 0.), Vector3(.42, 1.117, 0.), .226, OAK)
		"docket":
			c.slab(Vector3.UP * 1.01, Vector3(1.33, .06, .77), SAIL)
			for x in [-.66, .66]:
				c.beam(Vector3(x, 1.07, -.47), Vector3(x, 1.07, .47), .107, ROPE)
			for i in 6:
				c.slab(Vector3(-.44 + i * .165, 1.05, 0.), Vector3(.031, .012, .55), OAK)
			c.beam(Vector3(.42, 1.045, .22), Vector3(.42, 1.111, .22), .114, RUST)
		"anvil":
			c.slab(Vector3.UP * 1.14, Vector3(.77, .32, .64), METAL)
			c.slab(Vector3.UP * 1.34, Vector3(.96, .11, .73), BRASS)
			c.beam(Vector3.UP * 1.39, Vector3.UP * 1.72, .086, METAL)
			c.beam(Vector3(-.67, 1.04, .51), Vector3(.37, 1.59, .49), .049, OAK)
			c.beam(Vector3(.46, 1.39, .49), Vector3(.26, 1.77, .49), .127, BRASS)
		"punt":
			c.slab(Vector3.UP * 1.29, Vector3(1.31, .64, .87), OAK)
			c.slab(Vector3.UP * 1.63, Vector3(1.37, .13, .92), SEA)
			for x in [-.47, .47]:
				c.slab(Vector3(x, 1.34, 0.), Vector3(.105, .77, .944), METAL)
			c.slab(Vector3(0., 1.46, .49), Vector3(.23, .32, .093), BRASS)


static func _fishing(c, key: String) -> void:
	match key:
		"flow_west", "flow_east":
			var tint := RUST if key == "flow_west" else SEA
			c.beam(Vector3.DOWN * .35, Vector3.UP * 2.4, .075, OAK)
			c.beam(Vector3.UP * .32, Vector3.UP * .79, .42, tint, .28, 12)
			c.beam(Vector3.UP * .79, Vector3.UP * .97, .28, SAIL, .18, 12)
			for i in (1 if key == "flow_west" else 2):
				c.slab(Vector3(.33, 2.17 - .36 * i, 0.), Vector3(.63, .28, .04), tint)
		"flow_line":
			c.beam(Vector3.DOWN * .3, Vector3.UP * 1.12, .16, OAK)
			for i in 6:
				c.beam(Vector3.UP * (.47 + .071 * i), Vector3.UP * (.53 + .071 * i), .26, ROPE, .26, 12)
			c.beam(Vector3(0., .8, 0.), Vector3(.86, 2.4, 0.), .062, PINE, .021)
			c.rope(Vector3(.86, 2.4, 0.), Vector3(.92, .77, .13), .08, .015, SAIL)
			c.beam(Vector3(.92, .78, .13), Vector3(.92, .59, .13), .081, RUST, .021)
		"flow_bench":
			_timber(c, "case")
			for i in 9:
				var p := Vector3(.26 * (i % 3 - 1), .82, .21 * (floori(i / 3.) - 1))
				c.beam(p, p + Vector3.UP * .05, .084, SAIL, .073, 10)
			c.slab(Vector3(.84, .88, 0.), Vector3(.12, .12, .79), METAL, .29)
		"flow_smoker":
			for x in [-.81, .81]:
				c.slab(Vector3(x, .68, 0.), Vector3(.17, 1.96, 1.13), OAK)
			c.slab(Vector3.UP * 1.7, Vector3(1.98, .18, 1.44), RUST)
			c.beam(Vector3(-.81, 1.43, 0.), Vector3(.81, 1.43, 0.), .052, METAL)
			for i in 5:
				var p := Vector3((i - 2) * .28, 1.43, 0.)
				c.beam(p, p + Vector3.DOWN * .56, .031, BRINE, .119)
				c.beam(p + Vector3.DOWN * .56, p + Vector3.DOWN * .78, .119, ROPE, .033)
			c.slab(Vector3.UP * .17, Vector3(1.61, .32, .94), METAL)
			c.slab(Vector3.UP * .35, Vector3(1.33, .06, .76), RUST)


static func _glass(c: Carving, land, at: Vector3, key: String) -> void:
	var west := key.begins_with("west")
	var outer := key.ends_with("outer")
	var hub := Vector3.UP * 1.38
	for i in 3:
		var a := TAU * i / 3.
		var foot := Vector3(cos(a), 0., sin(a)) * .58
		c.beam(foot, hub, .054, OAK, .09)
		c.beam(foot, foot.lerp(hub, .13), .067, BRASS)
	c.beam(hub - Vector3.UP * .12, hub + Vector3.UP * .21, .15, METAL)
	var axis := Vector3(1. if west else -1., .18, .62).normalized()
	var pivot := hub + Vector3.UP * .27
	c.beam(pivot - axis * .77, pivot + axis * .72, .105, SEA if outer else RUST, .184, 12)
	for t in [-.74, -.38, .28, .62]:
		c.beam(pivot + axis * t, pivot + axis * (t + .12), .15 + .067 * t, BRASS, -1., 12)
	c.beam(pivot + axis * .74, pivot + axis * .76, .165, "8acadd", -1., 12)
	var flag := Carving.new(key)
	flag.beam(Vector3(.01, .55, 0.), Vector3(.01, 2.54, 0.), .025, PINE)
	flag.slab(Vector3(.26, 2.32, 0.), Vector3(.5, .31, .035), SAIL)
	flag.slab(Vector3(.26, 2.32, .02), Vector3(.1, .31, .035), SEA)
	var marker := Salt.add(land, flag, at + Vector3(0., 0., -.51))
	marker.hide()
	land.sight_flags[key] = marker


static func _belay(c: Carving, land, at: Vector3, key: String) -> void:
	var west := key.begins_with("port")
	var phase := ["head", "turn", "foot"].find(key.substr(4))
	var height := [1.62, 1.03, .68][phase] as float
	c.slab(Vector3.ZERO, Vector3(1.14, .13, .8), OAK)
	c.beam(Vector3.ZERO, Vector3.UP * height, .145, PINE)
	var top := Vector3.UP * height
	c.beam(top - Vector3.RIGHT * .48, top + Vector3.RIGHT * .48, .094, METAL)
	for j in 3:
		var start := top - Vector3.UP * (.13 + j * .068)
		c.beam(start, start + Vector3.UP * .064, .184, ROPE, -1., 10)
	if phase == 0:
		var end := top + Vector3.RIGHT * .38
		c.beam(end, end + Vector3.DOWN * .61, .036, ROPE)
		c.rope(end + Vector3.DOWN * .61, end + Vector3(.22, -.48, 0.), .17, .047, BRASS)
	elif phase == 1:
		c.beam(top - Vector3.UP * .26, top + Vector3(-.62, .31, 0.), .057, METAL)
		c.beam(top + Vector3(-.62, .31, 0.), top + Vector3(-.78, .48, 0.), .071, RUST)
	var cargo := Carving.new("cargo_" + key)
	if west:
		cargo.beam(Vector3.ZERO, Vector3.UP * .69, .323, "292629", -1., 12)
		for i in 5:
			var y := .14 + i * .106
			cargo.beam(Vector3.UP * y, Vector3.UP * (y + .035), .334, "b16a3b", -1., 12)
		for y in [.04, .68]:
			cargo.beam(Vector3.UP * y, Vector3.UP * (y + .068), .395, OAK, -1., 12)
	else:
		for x in [-.17, .17]:
			cargo.slab(Vector3(x, .28, 0.), Vector3(.29, .53, .66), PINE)
			cargo.slab(Vector3(x, .49, 0.), Vector3(.31, .14, .69), "9f5737")
		cargo.slab(Vector3(0., .27, 0.), Vector3(.73, .12, .7), ROPE)
	var bundle := Salt.add(land, cargo, at + Vector3(-.69 if west else .69, .03, 0.))
	bundle.hide()
	land.belay_loads[Vector2i(1 if west else 2, phase)] = bundle


static func _litter(land, id: String, at: Vector3) -> void:
	var sling := Carving.new(id + "_canvas")
	for edge in [-1., 1.]:
		var x: float = edge * .86
		sling.rope(Vector3(x, 2.3, .07), Vector3(x, 1.54, .99), .09, .027, ROPE)
		sling.beam(Vector3(-1.39, 1.53, 1.32 + edge * .34), Vector3(1.39, 1.53, 1.32 + edge * .34), .053, OAK)
		sling.beam(Vector3(x, 1.53, .98), Vector3(x, 1.53, 1.66), .036, ROPE)
	for i in 7:
		var z := float(i - 3) / 3.
		sling.slab(Vector3(0., 1.42 + .1 * z * z, 1.32 + z * .3), Vector3(2.1, .064, .12), SAIL if i != 3 else RUST)
	sling.beam(Vector3(.6, 1.47, 1.33), Vector3(.6, 1.74, 1.33), .13, "a3354b", .106)
	sling.beam(Vector3(.6, 1.74, 1.33), Vector3(.6, 1.84, 1.33), .062, BRASS)
	var mesh := Salt.add(land, sling, at)
	mesh.rotation.y = PI
	mesh.visible = false
	land.canvas_litters[id] = mesh


static func position_for(site: Dictionary) -> Vector3:
	var key: String = site.id.trim_prefix("toll_pier_shoal_")
	var anchor := Vector3(site.x, 0., site.z)
	if Launch.handles(site.id):
		return anchor
	match key:
		"porthead", "portturn", "portfoot", "starhead", "starturn", "starfoot":
			return anchor + Vector3.BACK * 1.05
		"westglass", "eastglass", "westouter", "eastouter":
			return anchor + Vector3.FORWARD * 1.17
		"crank":
			return anchor + Vector3(-.85, 0., -1.35)
		"blocks", "keel", "stave":
			return anchor + Vector3.BACK * 1.76
		"punt":
			return anchor + Vector3.LEFT * 1.68
		"ward":
			return anchor + Vector3.RIGHT * 1.88
		"bed":
			return anchor + Vector3(.6, 0., -1.78)
		"yard":
			return anchor
		"steps", "wheel", "bank", "coast", "return", "cod", "kite", "shale", "raft":
			return anchor + Vector3.RIGHT * 1.85
		"flow_west", "flow_east", "flow_line", "flow_bench", "flow_smoker", "tin", "pail", "brand", "docket", "anvil", "booth":
			return anchor + Vector3.FORWARD * 1.35
	return anchor + Vector3.FORWARD * 1.68


static func place(land, site: Dictionary) -> void:
	var key: String = site.id.trim_prefix("toll_pier_shoal_")
	var at := position_for(site)
	at.y = land.footing.height(at)
	var c := Carving.new(site.id)
	if key in ["well", "ward"]:
		_litter(land, site.id, at)
	if key in ["wheel", "raft"]:
		var deck := Vector3(site.x, 0., site.z)
		deck.y = land.footing.height(deck)
		if key == "wheel":
			_lightship(c)
		else:
			_landing(c)
		Salt.add(land, c, deck)
		c = Carving.new(site.id + "_control")
	match key:
		"porthead", "portturn", "portfoot", "starhead", "starturn", "starfoot":
			_belay(c, land, at, key)
		"westglass", "eastglass", "westouter", "eastouter":
			_glass(c, land, at, key)
		"flow_west", "flow_east", "flow_line", "flow_bench", "flow_smoker":
			_fishing(c, key)
		"tin", "pail", "brand", "docket", "anvil", "punt":
			_rent(c, key)
		"yard", "mirror", "wheel", "steps", "mark":
			_drydock(c, key)
		"book", "cash":
			_timber(c, "case")
		"leaf":
			_barrel(c, "well")
		"stove":
			_mast(c, "beacon")
			land.lamp(at.x, at.z, Color("ffb959"), 2.5, 1.51)
		"shed":
			_loft(c, "air")
		"rub":
			_timber(c, "scale")
		"meal":
			_barrel(c, "cask")
		"stave":
			_timber(c, "hull")
		"pilotboat", "raft":
			_mast(c, "coast")
		"nets":
			_crane_house(c)
			_timber(c, "rope")
		"blocks", "wick":
			_timber(c, "rope")
		"rudder":
			_timber(c, "keel")
		"gear":
			_barrel(c, "crank")
		"bed":
			_loft(c, "rack")
		"sack", "latch":
			_timber(c, "case")
		"beams":
			_mast(c, "beacon")
			land.lamp(at.x, at.z, Color("ffb959"), 2.5, 1.57)
		"ferry", "return", "coast", "flag", "kite", "shale", "cod", "bank", "beacon", "reef":
			_mast(c, key)
			if key == "beacon":
				land.lamp(at.x, at.z, Color("ffb959"), 2.5, 1.57)
		"pot", "well", "crank", "cask":
			_barrel(c, key)
			if key == "crank":
				_capstan_forge(c)
		"ward", "air", "booth", "rack":
			_loft(c, key)
		_:
			_timber(c, key)
	Salt.add(land, c, at)
