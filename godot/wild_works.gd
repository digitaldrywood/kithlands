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
