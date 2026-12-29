extends RefCounted

const Salt = preload("res://wild_salt.gd")
const Carving = preload("res://wild_carving.gd")
const IRON := "36434a"
const PARCHMENT := "e8daa8"


static func place(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	if site.id in ["toll_pier_dive_larder", "toll_pier_dive_clapper", "toll_pier_dive_bench"]:
		at.z -= 1.23
	at.y = land.footing.height(at)
	var key: String = site.id.trim_prefix("toll_pier_dive_")
	var c := Carving.new(site.id)
	for i in 6:
		c.slab(Vector3(-.88 + .35 * i, .09, -.65), Vector3(.33, .15, 1.55), "7a553b" if i % 2 else "684429")
	match key:
		"clapper":
			for x in [-.63, .63]:
				c.beam(Vector3(x, 0, 0), Vector3(x, 2.42, 0), .094, Salt.TIMBER)
				c.beam(Vector3(x, .1, .45), Vector3(x, .8, 0), .07, "be8753")
			c.slab(Vector3.UP * 2.38, Vector3(1.68, .17, .19), "be8753")
			c.beam(Vector3.UP * 1.33, Vector3.UP * 2.36, .056, IRON)
			c.beam(Vector3.UP * 1.51, Vector3.UP * 2.19, .38, "bf8135", .19, 14)
			c.beam(Vector3.UP * 1.44, Vector3.UP * 1.6, .49, "ffd075", .34, 14)
			c.beam(Vector3.UP * .47, Vector3.UP * 1.38, .035, "d1ac77")
			c.beam(Vector3.UP * 1.29, Vector3.UP * 1.44, .095, "613823", .075)
			for side in [-1., 1.]:
				c.beam(Vector3(side * .63, .04, -.5), Vector3(side * .63, .8, 0), .07, "be8753")
				c.slab(Vector3(side * .63, 1.88, 0), Vector3(.22, .66, .22), "973930")
				c.slab(Vector3(side * .63, 1.57, 0), Vector3(.24, .07, .24), "ffd075")
		"bench":
			for x in [-.72, .72]:
				for z in [-.36, .36]:
					c.slab(Vector3(x, .46, z), Vector3(.14, .92, .14), Salt.TIMBER)
				c.slab(Vector3(x, .28, 0.), Vector3(.12, .13, 1.), "be8753")
			for row in 4:
				c.slab(Vector3(0., .95, (row - 1.5) * .26), Vector3(1.83, .14, .25), "be8753")
			c.slab(Vector3(.46, 1.03, .08), Vector3(.66, .04, 1.19), "8d3223")
			c.slab(Vector3(.46, .82, .65), Vector3(.66, .46, .04), "8d3223")
			for x in [-.57, -.19]:
				c.beam(Vector3(x, 1.02, -.13), Vector3(x, 1.59, -.13), .132, "4a2720", .16, 10)
				c.beam(Vector3(x, 1.51, -.13), Vector3(x, 1.59, -.13), .17, "dda458", .18, 10)
				c.beam(Vector3(x, 1.15, -.12), Vector3(x, 1.13, .26), .137, "663b28", .115, 10)
				c.slab(Vector3(x, 1.05, .01), Vector3(.29, .062, .57), "30211c")
			c.beam(Vector3(.29, 1.1, .32), Vector3(.54, 1.1, -.22), .039, Salt.TIMBER)
			c.beam(Vector3(.39, 1.11, -.28), Vector3(.69, 1.11, -.16), .07, IRON)
		"larder":
			for side in [-1., 1.]:
				var post := Vector3(1.34 * side, -.18, -1.24)
				c.beam(post, post + Vector3.UP * 3.15, .117, Salt.TIMBER)
				c.beam(post + Vector3.UP * 2.17, post + Vector3(0., .86, 1.63), .084, Salt.TIMBER)
				c.slab(Vector3(1.14 * side, .64, -.59), Vector3(.17, 1.28, 1.13), Salt.TIMBER)
			for i in 9:
				var p := Vector3(.406 * (i - 4), 2.76, -.612)
				var fabric := "84532b" if i % 2 else PARCHMENT
				c.slab(p, Vector3(2.54, .114, .414), fabric, PI * .5, .222)
				c.slab(p + Vector3(0., -.391, 1.225), Vector3(.409, .27, .082), fabric)
			for y in [.23, 1.14]:
				c.slab(Vector3(0., y, -.56), Vector3(2.94, .153, 1.25), Salt.TIMBER)
			for i in 6:
				var loaf := Vector3(.418 * (i % 3) - .38, 1.24, -.37 - .46 * floorf(i / 3.))
				c.crag(loaf, Vector3(.195, .237, .262), ["d18638", "ae5724", "e1a45a"])
				c.slab(loaf + Vector3.UP * .239, Vector3(.24, .018, .058), PARCHMENT, .26)
			c.beam(Vector3(-.98, 1.19, -.55), Vector3(-.98, 1.76, -.55), .276, Salt.PATINA, .199, 10)
			c.beam(Vector3(-.98, 1.76, -.55), Vector3(-.98, 1.94, -.55), .123, Salt.BRASS, .177, 10)
			for i in 3:
				var y := 1.22 + .157 * i
				c.beam(Vector3(.97, y, -.69), Vector3(.97, y + .154, -.69), .27, IRON, .31)
			c.beam(Vector3(.97, 1.69, -.69), Vector3(.97, 1.71, -.69), .261, "d18236")
		"gauge", "deep":
			for x in [-.56, .56]:
				var p := Vector3(x, .23, -.82)
				c.beam(p, p + Vector3.UP * 1.31, .314, Salt.PATINA, .29, 12)
				for y in [.14, 1.14, 1.32]:
					c.beam(p + Vector3.UP * y, p + Vector3.UP * (y + .088), .328, Salt.BRASS)
				c.beam(p + Vector3.UP * 1.37, Vector3(0., 2., -.82), .073, IRON)
			for i in 3:
				var p := Vector3(0., 2., -.85 + i * .1)
				var col: String = [IRON, Salt.BRASS, PARCHMENT][i]
				c.beam(p, p + Vector3.BACK * .115, .45 - .055 * i, col, .45 - .055 * i, 16)
			c.beam(Vector3(0., 2., -.51), Vector3(.19, 2.19, -.51), .033, "aa2622")
			c.rope(Vector3(-.74, 1.05, -.8), Vector3(-.14, .83, -.084), .66, .064, IRON)
			land.lamp(site.x, site.z, Color("88f9ed"), 1.22, 1.86)
		"grate", "gate":
			for x in [-.91, .91]:
				c.slab(Vector3(x, .86, -.82), Vector3(.2, 1.48, .45), Salt.STONE[1])
			c.arch(Vector3(0., 1.59, -.82), .81, .24, .44, Salt.STONE)
			for i in 9:
				var x := -.74 + i * .185
				c.beam(Vector3(x, .12, -.8), Vector3(x, 1.6 + sqrt(.68 - x*x), -.8), .039, IRON)
			c.slab(Vector3(0., 1.2, -.75), Vector3(1.84, .092, .12), Salt.BRASS)
			if key == "gate":
				c.beam(Vector3(.34, .22, -.31), Vector3(.54, 1.28, -.21), .093, Salt.PATINA)
				c.slab(Vector3(.54, 1.28, -.21), Vector3(.48, .146, .14), "bc4827")
		"cable":
			for x in [-.83, .83]:
				c.beam(Vector3(x, .12, -.72), Vector3(x, 1.42, -.72), .17, Salt.TIMBER)
			for i in 13:
				var p := Vector3(-.69 + i * .11, 1., -.71)
				c.beam(p, p + Vector3.RIGHT * .1, .44, "c39d63" if i % 2 else "947044")
			c.beam(Vector3(-1.17, 1., -.71), Vector3(1.17, 1., -.71), .12, IRON)
			c.beam(Vector3(.98, 1., -.71), Vector3(.98, 1.29, -.16), .078, Salt.BRASS)
			c.rope(Vector3(.3, .9, -.34), Vector3(-.45, .12, .7), .52, .061, "af8964")
		"chest":
			for side in [-1., 1.]:
				var pin := Vector3(side * .57, 1.55, -.96)
				c.beam(pin - Vector3.UP, pin + Vector3.UP * .17, .093, IRON)
				c.beam(pin, pin + Vector3.RIGHT * side * .14, .364, Salt.BRASS, .364, 12)
				var arm: Vector3 = pin + Vector3.RIGHT * side * .21
				var grip: Vector3 = arm + Vector3(side * .36, .25 if side < 0. else .61, .28)
				c.beam(arm, grip, .062, IRON)
				c.beam(grip, grip + Vector3.BACK * .42, .084, "ab3927" if side < 0. else Salt.BRASS)
			for i in 13:
				var cable := Vector3(-.55 + i * .085, 1.55, -.96)
				c.beam(cable, cable + Vector3.RIGHT * .082, .259, "d6b078" if i % 2 else "b98c56", .259, 12)
			c.slab(Vector3(0., .57, -.68), Vector3(1.61, .77, 1.04), Salt.TIMBER)
			c.slab(Vector3(0., 1., -.68), Vector3(1.69, .159, 1.09), Salt.PATINA)
			for x in [-.56, .56]:
				c.slab(Vector3(x, .62, -.68), Vector3(.114, .98, 1.12), IRON)
			c.slab(Vector3(0., .82, -.09), Vector3(.21, .34, .11), Salt.BRASS)
		"slate":
			c.slab(Vector3(0., 1.27, -.8), Vector3(1.71, 2.23, .24), IRON)
			for i in 11:
				c.slab(Vector3(-.1, .48 + i * .15, -.65), Vector3(.68 + (i % 5) * .13, .045, .034), PARCHMENT)
			c.slab(Vector3(0., 2.4, -.75), Vector3(1.81, .12, .28), Salt.BRASS)
		"lamp":
			c.beam(Vector3(0., .18, -.82), Vector3(0., 1.89, -.82), .18, IRON, .083)
			c.beam(Vector3(0., 1.89, -.82), Vector3(0., 2.57, -.82), .26, "ffc973", .36, 6)
			c.beam(Vector3(0., 2.57, -.82), Vector3(0., 2.94, -.82), .46, Salt.PATINA, .069, 6)
			land.lamp(site.x, site.z, Color("ff923c"), 2.13, 2.27)
		"desk", "die", "seal":
			for x in [-.67, .67]:
				c.slab(Vector3(x, .57, -.69), Vector3(.13, .86, .82), Salt.TIMBER)
			c.slab(Vector3(0., 1., -.69), Vector3(1.91, .139, .99), "905b31")
			for i in 5:
				c.slab(Vector3(-.26, 1.08 + i * .016, -.67), Vector3(.86, .014, .58), PARCHMENT, i * .052)
			if key == "die":
				c.slab(Vector3(0., 1.61, -.94), Vector3(.35, 1.23, .31), IRON)
				c.beam(Vector3(0., 1.18, -.61), Vector3(0., 2.36, -.61), .13, Salt.BRASS)
				c.slab(Vector3(0., 1.34, -.61), Vector3(.62, .12, .62), IRON)
				c.slab(Vector3(0., 2.33, -.61), Vector3(1.36, .08, .11), Salt.TIMBER)
			else:
				c.beam(Vector3(.55, 1.06, -.57), Vector3(.55, 1.38, -.57), .143, "a3352a")
				c.beam(Vector3(.55, 1.38, -.57), Vector3(.55, 1.79, -.57), .082, Salt.BRASS, .12)
		_:
			return
	Salt.add(land, c, at)
