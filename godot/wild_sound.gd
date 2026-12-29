extends RefCounted

const Salt = preload("res://wild_salt.gd")
const Carving = preload("res://wild_carving.gd")
const IRON := "334248"
const HEMP := "ba9254"
const WAX := "ffeaa9"


static func position_for(site: Dictionary) -> Vector3:
	return Vector3(site.x + 2.54, 0., site.z - 1.14)


static func place(land, site: Dictionary) -> void:
	var at := position_for(site) if site.id == "toll_pier_sound_press" else Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var key: String = site.id.trim_prefix("toll_pier_sound_")
	var c := Carving.new(site.id)
	for i in 6:
		c.slab(Vector3(-.94 + .377 * i, .08, -.62), Vector3(.36, .14, 1.38), "795638" if i % 2 else Salt.TIMBER)
	match key:
		"west", "east":
			for x in [-.68, .68]:
				c.slab(Vector3(x, .52, -.87), Vector3(.16, .86, .54), Salt.TIMBER)
			c.slab(Vector3(0., .95, -.87), Vector3(1.73, .16, .64), Salt.TIMBER)
			c.slab(Vector3(0., 1.05, -.87), Vector3(1.32, .025, .51), WAX)
			for i in 7:
				c.slab(Vector3(.16 * (i - 3), 1.071, -.9), Vector3(.014, .019, .19 if i % 2 else .32), IRON)
			c.beam(Vector3(.56, 1.03, -.86), Vector3(.56, 1.35, -.86), .082, Salt.BRASS)
			c.beam(Vector3(.56, 1.35, -1.19), Vector3(.56, 1.35, -.51), .094, IRON, .167, 12)
		"gate":
			for side in [-1., 1.]:
				var foot := Vector3(1.04 * side, .15, -.91)
				for i in 6:
					c.slab(foot + Vector3.UP * (.18 + i * .35), Vector3(.55, .34, .78), Salt.STONE[i % 5])
				var horn := foot + Vector3.UP * 2.08
				var elbow := horn + Vector3(side * .35, .77, 0.)
				var tip := elbow + Vector3(-.41 if side > 0 else -.14, .68, .04)
				c.beam(horn, elbow, .23, Salt.PATINA, .14, 9)
				c.beam(elbow, tip, .14, Salt.BRASS, .013, 9)
				c.slab(horn + Vector3(.07 * side, .19, .15), Vector3(.41, .057, .19), WAX)
			c.arch(Vector3(0., 1.78, -.91), .79, .31, .65, Salt.STONE)
			c.beam(Vector3(0., 2.35, -.71), Vector3(0., 2.35, -.45), .21, Salt.BRASS, .21, 12)
			land.lamp(site.x, site.z, Color("a0e9ed"), 1.7, 2.1)
		"eye":
			for i in 3:
				var base := Vector3(.59 * cos(i * TAU / 3.), .14, -.67 + .59 * sin(i * TAU / 3.))
				c.beam(base, Vector3(0., 1.43, -.67), .075, Salt.TIMBER)
			c.beam(Vector3(-.96, 1.52, -.67), Vector3(.74, 1.43, -.67), .22, Salt.BRASS, .085, 12)
			c.beam(Vector3(-.98, 1.52, -.67), Vector3(-.94, 1.52, -.67), .175, "56aeb6", .175, 12)
			for i in 3:
				var p := Vector3(-.77 + .61 * i, 1.515 - i * .03, -.67)
				c.beam(p, p + Vector3.RIGHT * .08, .235 - i * .045, IRON)
		"mast":
			c.beam(Vector3(0., .14, -.71), Vector3(0., 3.44, -.71), .18, Salt.TIMBER, .082)
			c.slab(Vector3(0., 2.84, -.71), Vector3(2.66, .16, .19), Salt.TIMBER)
			for side in [-1., 1.]:
				var pulley := Vector3(1.14 * side, 2.73, -.71)
				c.beam(pulley, pulley + Vector3.BACK * .2, .155, Salt.BRASS)
				c.rope(pulley, Vector3(0., 3.42, -.71), .12, .03, HEMP)
				c.beam(pulley, pulley + Vector3.DOWN * 1.62, .025, HEMP)
			c.beam(Vector3(-1.14, .46, -.71), Vector3(-1.14, 1., -.71), .23, "bd6a23", .33, 9)
			c.beam(Vector3(-1.14, 1., -.71), Vector3(-1.14, 1.18, -.71), .33, WAX, .18)
			for i in 2:
				var tint := WAX if i == 0 else "247cb3"
				for j in 6:
					var knot := Vector3(1.14 + .132 * j, 2.39 - .57 * i - .014 * j, -.71 + .055 * sin(j * 1.25))
					c.slab(knot, Vector3(.145, .46 - .073 * j, .044), tint)
		"press":
			for side in [-1., 1.]:
				var post := Vector3(.83 * side, .15, -.83)
				c.beam(post, post + Vector3.UP * 2.26, .105, Salt.TIMBER)
				c.beam(post + Vector3.UP * 2.26, post + Vector3.UP * 2.38, .13, Salt.BRASS)
			for i in 5:
				c.slab(Vector3(0., .82 + .29 * i, -.85), Vector3(1.6, .28, .14), "67442e")
			c.slab(Vector3(0., 2.32, -.8), Vector3(2.06, .13, .55), Salt.PATINA, 0., -.15)
			c.slab(Vector3(0., 1.47, -.75), Vector3(1.07, 1.24, .055), "dec08c")
			for i in 7:
				c.slab(Vector3(-.06, 1.87 - .14 * i, -.705), Vector3(.55 + .17 * sin(i * 4.), .049, .025), "342921")
				c.slab(Vector3(.38, 1.87 - .14 * i, -.705), Vector3(.11, .048, .025), "8c3924")
		"shelf":
			for i in 5:
				c.crag(Vector3(i * .44 - .86, .17, -.86), Vector3(.41, .52 + .19 * (i % 3), .45), Salt.STONE)
			for i in 9:
				c.slab(Vector3(-.8 + .19 * i, .25 + .08 * (i % 2), -.36), Vector3(.12, .33, .08), "f5b653", i, .38)
			land.lamp(site.x, site.z, Color("ffb860"), 1.43, 1.28)
		"wheel":
			for y in [.17, .37, 1.12]:
				c.beam(Vector3(0., y, -.79), Vector3(0., y + .16, -.79), .66, IRON, .66, 12)
			c.beam(Vector3(0., .25, -.79), Vector3(0., 1.11, -.79), .42, Salt.TIMBER, .42, 12)
			for i in 5:
				var p := Vector3(0., .55 + .1 * i, -.79)
				c.beam(p, p + Vector3.UP * .075, .45, HEMP, .45, 12)
			for i in 3:
				c.slab(Vector3(0., 1.29, -.79), Vector3(2.51, .126, .1), Salt.BRASS, i * PI / 3.)
		"box", "hook":
			c.slab(Vector3(0., .5, -.67), Vector3(1.63, .74, .82), Salt.PATINA)
			c.slab(Vector3(0., 1.19, -1.11), Vector3(1.66, .77, .11), Salt.TIMBER, 0., -.2)
			for side in [-1., 1.]:
				c.slab(Vector3(.61 * side, .51, -.67), Vector3(.087, .78, .891), IRON)
			if key == "box":
				for i in 3:
					c.slab(Vector3(.45 * i - .45, .97, -.72), Vector3(.38, .28, .49), WAX)
					c.slab(Vector3(.45 * i - .45, .97, -.72), Vector3(.05, .31, .52), "a53428")
			else:
				c.beam(Vector3(0., .34, -.18), Vector3(0., 2.09, -.18), .077, IRON)
				c.arch(Vector3(0., 2.05, -.18), .139, .092, .09, [Salt.BRASS])
				for side in [-1., 1.]:
					var end := Vector3(.64 * side, .65, -.16)
					c.beam(Vector3(0., .33, -.18), end, .092, IRON)
					c.beam(end, end + Vector3(-.05 * side, .39, 0.), .156, IRON, .006)
		_:
			return
	Salt.add(land, c, at)
