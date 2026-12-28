extends RefCounted

const Salt = preload("res://wild_salt.gd")
const Carving = preload("res://wild_carving.gd")
const WOOD := "78513b"
const IRON := "394046"
const CLOTH := ["9f3430", "306b88"]


static func place(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var c := Carving.new(site.id)
	match site.id.trim_prefix("toll_pier_house_"):
		"wash":
			for i in 3:
				var p := Vector3(-.82 + i * .64, .03, -.72 if i != 1 else -.18)
				c.beam(p, p + Vector3.UP * .72, .31, WOOD, .39, 12)
				for y in [.14, .66]:
					c.beam(p + Vector3.UP * y, p + Vector3.UP * (y + .06), .34 + y * .12, IRON, -1., 12)
				c.beam(p + Vector3.UP * .72, p + Vector3.UP * .73, .35, "211f24", -1., 12)
				c.beam(p + Vector3.UP * .65, p + Vector3(.26, 1.24, 0.), .045, "c09a65")
		"cradle":
			for x in [-1.3, 1.3]:
				c.slab(Vector3(x, .45, -.9), Vector3(.15, .9, 1.9), Salt.TIMBER)
			for i in 6:
				var w := .28 + .12 * i
				c.slab(Vector3(0., .67 + i * .13, -.85), Vector3(3.4 + i * .23, .119, w * 2.), WOOD if i < 5 else "c99754")
			for side in [-1, 1]:
				c.slab(Vector3(side * 1.1, .97, -.07), Vector3(.68, .94, .066), CLOTH[(side + 1) >> 1], 0., -.18)
			c.beam(Vector3(0., 1., -.72), Vector3(0., 3.1, -.72), .093, Salt.TIMBER)
			c.rope(Vector3(-2., 1.4, -.72), Vector3(0., 3., -.72), .27, .024, "dfbf82")
		"loft":
			for side in [-1, 1]:
				for z in [-3., -.68]:
					c.slab(Vector3(side * 2.53, 1.7, z), Vector3(.18, 3.45, .18), Salt.TIMBER)
				c.slab(Vector3(side * 1.48, 3.96, -1.8), Vector3(3.38, .18, 3.63), "45575a", 0., -side * .43)
				var x: float = side * 1.43
				c.slab(Vector3(x, 1.09, -1.44), Vector3(2., .19, 1.2), WOOD)
				c.slab(Vector3(x, 1.27, -1.44), Vector3(1.94, .23, 1.17), "e8cf99")
				for k in 8:
					c.slab(Vector3(x - .78 + k * .22, 1.95, -.78 + sin(k * 2.) * .06), Vector3(.24, 1.75, .12), CLOTH[(side + 1) >> 1])
			c.slab(Vector3(0., 4.65, -1.8), Vector3(.23, .19, 3.75), Salt.TIMBER)
			for i in 12:
				c.slab(Vector3(-2.53 + i * .46, 1.7, -3.), Vector3(.44, 3.4, .12), WOOD)
			c.slab(Vector3(0., 3.19, -.69), Vector3(5.55, .28, .22), Salt.TIMBER)
			c.beam(Vector3(0., 2.32, -.6), Vector3(0., 2.82, -.6), .18, "ffb747")
			c.beam(Vector3(0., 2.82, -.6), Vector3(0., 3.12, -.6), .26, IRON, .05)
			land.lamp(site.x, site.z - .42, Color("ffad54"), 2.14, 2.58)
		_:
			return
	Salt.add(land, c, at)
