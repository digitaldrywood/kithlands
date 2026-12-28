extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const COPPER := "cb7941"
const SOOT := "2d2931"
const BRASS := "e5ab5c"
const HOT := "ffad39"
const WATER := "3dada7"
const SLATE := ["4c4750", "584f5f", "756e72", "61595f"]


static func place(land, site: Dictionary) -> void:
	var key: String = site.id.trim_prefix("toll_pier_choir_")
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var c := Carving.new(site.id)
	match key:
		"hoist", "return":
			for x in [-1.42, 1.42]:
				for z in [-1., 1.]:
					c.beam(Vector3(x, -.38, z), Vector3(x, 4.03, z), .19, SOOT)
					for i in 5:
						c.beam(Vector3(x, i * .94, z), Vector3(x, i * .94 + .1, z), .22, COPPER)
			for i in 11:
				c.slab(Vector3((i - 5) * .29, .09, 0.), Vector3(.264, .18, 2.52), "804e35")
			for i in 7:
				c.slab(Vector3(0., 3.46, (i - 3) * .36), Vector3(3.26, .21, .34), SOOT)
			for i in 6:
				c.beam(Vector3((i - 2.5) * .47, .11, -1.), Vector3((i - 2.5) * .47, 3.46, -1.), .064, COPPER)
			c.beam(Vector3(0., 3.93, -.45), Vector3(0., 3.93, .45), .54, BRASS, .54, 16)
			c.beam(Vector3(0., 3.93, -.49), Vector3(0., 3.93, .49), .36, SOOT, .36, 16)
			c.beam(Vector3(.54, 3.93, .5), Vector3(.54, 1.74, .5), .038, COPPER)
			c.beam(Vector3(.54, 1.74, .5), Vector3(.54, 1.37, .5), .14, "d94328")
		"lamp", "shade", "flame", "sump":
			var tint := WATER if key == "sump" else HOT
			c.beam(Vector3.DOWN * .3, Vector3.UP * .7, .47, SOOT, .29)
			c.beam(Vector3.UP * .7, Vector3.UP * 1.06, .31, COPPER, .68, 13)
			c.beam(Vector3.UP * 1.06, Vector3.UP * 1.09, .61, tint, .61, 13)
			if key != "sump":
				for i in 7:
					var root := Vector3(.31 * cos(i), 1., .31 * sin(i))
					c.beam(root, root * .64 + Vector3.UP * (.78 + .15 * sin(i * 4.)), .137, HOT, .008)
				c.beam(Vector3.UP, Vector3.UP * 1.81, .26, "fced8d", .021)
			land.lamp(at.x, at.z, Color(tint), 2.7, 1.42)
		"east", "west", "rail":
			c.beam(Vector3.DOWN * .14, Vector3.UP * 1.21, .211, SOOT)
			var center := Vector3.UP * 1.25
			for i in 16:
				var a := i * TAU / 16.
				var b := a + TAU / 16.
				var u := center + Vector3(cos(a), sin(a), 0.) * .79
				var v := center + Vector3(cos(b), sin(b), 0.) * .79
				c.beam(u, v, .076, WATER if key == "west" else BRASS)
				if i % 4 == 0:
					c.beam(center, u, .055, COPPER)
			c.beam(center + Vector3.FORWARD * .28, center + Vector3.BACK * .28, .204, COPPER)
		"pipe", "bell":
			for i in 5:
				var x := (i - 2) * .49
				var h := 1.35 + (4 - i if key == "bell" else i) * .59
				var top := Vector3(x, h, 0.)
				c.beam(Vector3(x, -.25, 0.), top, .196, COPPER)
				c.beam(top, top + Vector3.UP * .25, .196, BRASS, .241)
				c.beam(top, top + Vector3.UP * .26, .13, SOOT, .185)
				c.slab(Vector3(x, h - .27, .188), Vector3(.19, .28, .045), HOT)
			c.slab(Vector3.UP * .21, Vector3(2.81, .44, .74), SOOT)
		"drum":
			c.beam(Vector3.DOWN * .1, Vector3.UP * 1.61, 1.31, "953a21", 1.31, 21)
			for h in [.14, 1.42]:
				c.beam(Vector3.UP * h, Vector3.UP * (h + .18), 1.38, BRASS, 1.38, 21)
			c.beam(Vector3.UP * 1.59, Vector3.UP * 1.64, 1.21, "ffbe6a", 1.21, 21)
			for i in 16:
				var a := i * TAU / 16.
				c.beam(Vector3(cos(a), .12, sin(a)) * 1.32, Vector3(cos(a + .18), 1.13, sin(a + .18)) * 1.32, .042, SOOT)
		"cart":
			c.slab(Vector3.UP * .522, Vector3(2.52, .17, 1.34), "824432")
			for side in [-1., 1.]:
				for x in [-.81, .81]:
					c.beam(Vector3(x, .37, .65 * side), Vector3(x, .37, .86 * side), .39, SOOT, .39, 12)
					c.beam(Vector3(x, .37, .64 * side), Vector3(x, .37, .91 * side), .15, COPPER)
			for i in 8:
				c.slab(Vector3(sin(i) * .13, .69 + .126 * i, 0.), Vector3(1.97, .119, 1.28), SLATE[i % 4])
		_:
			return
	Salt.add(land, c, at)
