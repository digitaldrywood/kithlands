extends RefCounted

const Salt = preload("res://wild_salt.gd")
const Carving = preload("res://wild_carving.gd")
const LINEN := "dccca9"
const ROPE := "b58456"
const STEEL := "40515b"


static func place(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var key: String = site.id.trim_prefix("toll_pier_works_")
	if key.begins_with("under_"):
		_pumpworks(land, site, at, key.trim_prefix("under_"))
		return
	var c := Carving.new(site.id)
	for x in [-1., 1.]:
		var high := 2.53 if key in ["hoist", "net", "rack", "shutter"] else 1.02
		c.beam(Vector3(x, -.07, -.68), Vector3(x, high, -.68), .124, Salt.TIMBER)
		c.beam(Vector3(x, high - .22, -.68), Vector3(x, high - .04, -.68), .138, ROPE)
	c.slab(Vector3(0., .8, -.68), Vector3(2.35, .16, .92), "896345")
	match key:
		"hoist", "weir":
			var high := 2.45 if key == "hoist" else 1.95
			c.beam(Vector3(0., .85, -.77), Vector3(0., high, -.77), .085, STEEL)
			c.slab(Vector3(0., high, -.74), Vector3(2.42, .14, .19), Salt.BRASS)
			for x in [-.69, .69]:
				for side in [-.32, .32]:
					c.beam(Vector3(x + side, 1.24, -.56), Vector3(x, high, -.71), .022, ROPE)
				c.beam(Vector3(x, 1.12, -.56), Vector3(x, 1.26, -.56), .18, Salt.PATINA, .41, 12)
		"net", "rack":
			for i in 8:
				var x := -1. + i * .2857
				var top := Vector3(x, 2.27, -.68)
				c.rope(top, Vector3(-x, .91, -.68), .07, .019, LINEN)
				if key == "net":
					c.rope(Vector3(-1., 1. + i * .18, -.69), Vector3(1., 1. + i * .18, -.69), .11, .023, ROPE)
				elif i % 2:
					c.beam(top, top - Vector3.UP * .61, .049, "75918b", .14)
					c.beam(top - Vector3.UP * .61, top - Vector3.UP, .14, "a9beba", .045)
		"mat":
			c.beam(Vector3(0., .05, -.69), Vector3(0., 1.53, -.69), .73, "93765c", .92, 12)
			for y in [.42, 1.34]:
				c.beam(Vector3(0., y, -.69), Vector3(0., y + .106, -.69), .78 + y * .12, STEEL, -1., 12)
			c.beam(Vector3(0., 1.53, -.69), Vector3(0., 1.55, -.69), .83, "458a98", -1., 16)
		"lens":
			for i in 3:
				var a := Vector3(0., 1.67, -.87 + i * .18)
				c.beam(a, a + Vector3.BACK * .19, .78 - .08 * i, [STEEL, Salt.BRASS, "95dadd"][i], -1., 20)
			c.beam(Vector3(-.37, 1.89, -.31), Vector3(-.16, 2.09, -.31), .04, LINEN)
		"shutter":
			for i in 6:
				c.slab(Vector3(0., 1.08 + i * .24, -.71), Vector3(1.88, .18, .15), Salt.PATINA)
			c.slab(Vector3(-.32, 1.62, -.49), Vector3(.14, 1.64, .11), Salt.BRASS)
		"table":
			for i in 4:
				var p := Vector3(-.78 + i * .51, .89, -.63)
				c.slab(p + Vector3.UP * .16, Vector3(.47, .31, .62), LINEN)
				c.slab(p + Vector3.UP * .16, Vector3(.057, .33, .65), "a24a26")
	Salt.add(land, c, at)


static func _spindle(c, at: Vector3, r: float, missing := 0) -> void:
	c.beam(at + Vector3.FORWARD * .38, at + Vector3.BACK * .34, .18 * r, Salt.BRASS, .12 * r, 10)
	for i in range(20 - missing):
		var a := TAU * i / 20.
		var p := at + Vector3(cos(a), sin(a), 0.) * r
		var q := at + Vector3(cos(a + TAU / 20.), sin(a + TAU / 20.), 0.) * r
		c.beam(p, q, .075 * r, Salt.PATINA, .075 * r, 6)
		if i % 2 == 0:
			c.beam(at, p, .066 * r, STEEL, .04 * r)
			c.slab(p, Vector3(.24, .19, .58) * r, Salt.TIMBER, 0., a)


static func _gallery(land, pos: Vector3, wet: bool) -> void:
	var c := Carving.new("discharge" if wet else "intake")
	var pipe := "278c93" if wet else "b96536"
	for i in range(-2, 3):
		var foot: Vector3 = Vector3(4.4 * i, 0., 0.)
		for j in 7:
			c.slab(foot + Vector3.UP * (.35 * j), Vector3(.95, .34, 1.1), Salt.STONE[(i + j + 4) % 4])
		c.slab(foot + Vector3.UP * 2.36, Vector3(1.24, .22, 1.35), STEEL)
		if i < 2:
			c.arch(foot + Vector3(2.2, 1.16, 0.), 1.77, .33, .86, Salt.STONE, 12)
		if i % 2 == 0:
			c.beam(foot + Vector3.UP * 2.5, foot + Vector3.UP * (4.6 if wet else 3.96), .49, pipe, .42, 10)
			c.beam(foot + Vector3.UP * 3.86, foot + Vector3.UP * 4.02, .56, Salt.BRASS, .56, 10)
	for y in [2.8, 3.43]:
		c.beam(Vector3(-9.3, y, 0.), Vector3(9.3, y, 0.), .27, pipe, .27, 10)
		for i in range(-4, 5):
			var end := Vector3(i * 2.2, y, 0.)
			c.beam(end, end + Vector3.RIGHT * .13, .32, Salt.BRASS)
	var at := pos
	at.y = land.footing.height(at)
	Salt.add(land, c, at)


static func _pumpworks(land, site: Dictionary, at: Vector3, key: String) -> void:
	var c := Carving.new(site.id)
	var base := Vector3(0., 0., -1.24)
	match key:
		"board", "ledger":
			var intake := key == "board"
			for side in [-1., 1.]:
				var foot: Vector3 = base + Vector3.RIGHT * .84 * side
				c.beam(foot, foot + Vector3.UP * 2.27, .116, Salt.TIMBER)
				c.beam(foot + Vector3.UP * 2.21, foot + Vector3.UP * 2.41, .142, Salt.BRASS)
			c.slab(base + Vector3.UP * 1.44, Vector3(1.8, 1.28, .16), STEEL)
			if intake:
				for i in 11:
					var a := PI * i / 10.
					var tooth := base + Vector3(.66 * cos(a), 1.24 + .66 * sin(a), .13)
					c.slab(tooth, Vector3(.16, .05, .04), LINEN if i < 8 else "ef6c36", 0., a)
				c.beam(base + Vector3(0., 1.24, .15), base + Vector3(.48, 1.66, .15), .06, "f08a44", .025)
				_gallery(land, at + Vector3(-11., 0., -7.), false)
			else:
				for i in 11:
					var button := base + Vector3((i % 4 - 1.5) * .35, 1.78 - floorf(i / 4.) * .32, .1)
					c.beam(button, button + Vector3.BACK * .08, .112, Salt.BRASS)
				c.slab(base + Vector3(0., .84, .34), Vector3(1.38, .12, .64), Salt.TIMBER)
				c.slab(base + Vector3(0., .93, .34), Vector3(.83, .08, .55), LINEN)
				_gallery(land, at + Vector3(-9., 0., -15.), true)
		"key", "drum":
			var large := key == "drum"
			var radius := 1.85 if large else .84
			for side in [-1., 1.]:
				c.beam(base + Vector3(.8 * radius * side, 0., -.42), base + Vector3(0., radius + .35, -.42), .15, STEEL)
			_spindle(c, base + Vector3.UP * (radius + .35), radius, 5 if large else 0)
			if large:
				for i in 4:
					c.slab(base + Vector3(.62 * i, .09, .32), Vector3(.48, .18, .31), Salt.PATINA, i * .8)
			_gallery(land, at + Vector3(0., 0., -13.), false)
		"rope", "cage":
			for side in [-1., 1.]:
				var foot: Vector3 = base + Vector3.RIGHT * 1.09 * side
				c.beam(foot, foot + Vector3.UP * 3.34, .134, Salt.TIMBER)
				c.rope(foot + Vector3.UP * 3.08, base + Vector3(.68 * side, .81, 0.), .11, .045, ROPE)
			c.slab(base + Vector3.UP * 3.18, Vector3(2.91, .25, .38), STEEL)
			if key == "cage":
				for i in 8:
					c.slab(base + Vector3(.21 * i - .735, .73, 0.), Vector3(.19, .09, .94), Salt.TIMBER)
				for side in [-1., 1.]:
					for x in [-.78, .78]:
						c.slab(base + Vector3(x, 1.12, side * .44), Vector3(.07, .82, .07), Salt.BRASS)
					c.slab(base + Vector3(0., 1.45, side * .44), Vector3(1.67, .09, .08), "ba5028")
			else:
				_spindle(c, base + Vector3.UP * 1.07, .76)
				c.rope(base + Vector3(0., 1.68, 0.), base + Vector3(3.7, .06, -.82), .33, .04, ROPE)
		"ferry", "slip":
			for i in range(-4, 5):
				var rib := base + Vector3(i * .43, .29 + .014 * i * i, 0.)
				var width := .71 - .033 * i * i
				c.slab(rib, Vector3(.44, .17, width * 2.), Salt.TIMBER)
				for side in [-1., 1.]:
					c.beam(rib + Vector3.BACK * side * width, rib + Vector3(0., .48, (width + .14) * side), .23, "9a5934", .22, 5)
				if i % 3 == 0:
					c.slab(rib + Vector3.UP * .49, Vector3(.27, .083, 2. * width + .3), LINEN)
			c.beam(base + Vector3(-1.8, .93, -.6), base + Vector3(1.75, 1.24, .5), .047, ROPE)
			if key == "ferry":
				_gallery(land, at + Vector3(-3., 0., 13.), true)
		"cot":
			for side in [-1., 1.]:
				for z in [-.45, .45]:
					var foot: Vector3 = base + Vector3(side * 1.13, 0., z)
					c.beam(foot, foot + Vector3.UP * 2.31, .064, Salt.TIMBER)
				c.slab(base + Vector3(side * .58, 2.41, 0.), Vector3(1.35, .088, 1.54), "c98342", 0., -.22 * side)
			c.slab(base + Vector3.UP * .62, Vector3(2.36, .16, 1.01), LINEN)
			c.slab(base + Vector3(-.82, .81, 0.), Vector3(.49, .22, .92), "cdba93")
			c.slab(base + Vector3(.42, .75, 0.), Vector3(1.12, .14, 1.06), Salt.PATINA)
		"bell":
			for side in [-1., 1.]:
				var foot: Vector3 = base + Vector3.RIGHT * 1.39 * side
				for i in 8:
					c.slab(foot + Vector3.UP * (.43 * i), Vector3(.56, .42, .66), Salt.STONE[i % 4])
			c.arch(base + Vector3.UP * 3.13, 1.23, .43, .66, Salt.STONE)
			c.beam(base + Vector3.UP * 4.4, base + Vector3.UP * 3.42, .14, STEEL)
			c.beam(base + Vector3.UP * 3.57, base + Vector3.UP * 2.43, .46, Salt.PATINA, .74, 16)
			c.beam(base + Vector3.UP * 2.51, base + Vector3.UP * 2.31, .77, Salt.BRASS, .96, 16)
			c.beam(base + Vector3.UP * 2.4, base + Vector3.UP * .83, .062, ROPE)
			c.beam(base + Vector3.UP * 1.1, base + Vector3.UP * .78, .13, Salt.BRASS)
	land.station_meshes[site.id] = Salt.add(land, c, at)
