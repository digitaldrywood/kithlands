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
		"lamp", "fork":
			var tall: bool = site.id.ends_with("_fork")
			var peak := 3.4 if tall else 2.07
			c.beam(Vector3(0., 0., -.68), Vector3(0., peak, -.68), .21, Salt.TIMBER, .11)
			c.slab(Vector3(0., peak, -.68), Vector3(2.3, .14, .14), WOOD)
			for x in [-.82, .82]:
				var p := Vector3(x, peak - 1., -.68)
				c.beam(p, p + Vector3.UP * .62, .24, "ffc15a" if tall else "61807c", .21, 8)
				c.beam(p + Vector3.UP * .62, p + Vector3.UP, .35, IRON, .055)
				c.beam(p, p + Vector3.UP * .08, .28, Salt.BRASS)
			if tall:
				c.slab(Vector3(.45, 2.1, -.66), Vector3(.86, 1.22, .05), CLOTH[0])
				land.lamp(site.x, site.z, Color("ffa643"), 2.45, peak - .67)
		"still":
			var base := Vector3(-.59, .05, -.81)
			c.beam(base, base + Vector3.UP * 1.43, .75, "b46638", .72, 16)
			c.beam(base + Vector3.UP * 1.43, base + Vector3.UP * 2.27, .78, Salt.BRASS, .13, 16)
			for y in [.23, 1.25]:
				c.beam(base + Vector3.UP * y, base + Vector3.UP * (y + .12), .76, IRON, -1., 16)
			c.beam(base + Vector3.UP * 2.28, Vector3(.85, 1.64, -.79), .11, Salt.PATINA)
			c.beam(Vector3(.85, 1.65, -.79), Vector3(.85, .68, -.79), .11, Salt.PATINA)
			c.beam(Vector3(.85, 0., -.79), Vector3(.85, .66, -.79), .31, WOOD, .4)
		"pyre":
			c.beam(Vector3(0., .05, -.72), Vector3(0., .91, -.72), .91, "565251", .62, 12)
			c.beam(Vector3(0., .91, -.72), Vector3(0., 1.47, -.72), .58, IRON, .96, 12)
			for i in 7:
				var p := Vector3(0., 1.49, -.72)
				c.beam(p, p + Vector3(.67, .4, 0.).rotated(Vector3.UP, i * TAU / 7.), .11, WOOD)
			var flame := MeshInstance3D.new()
			flame.mesh = land._outposts.plume_mesh()
			flame.position = at + Vector3(0., 1.65, -.72)
			flame.scale = Vector3.ONE * 1.8
			flame.visibility_range_end = 48.
			flame.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			land._scenery(flame)
			var light := OmniLight3D.new()
			light.light_color = Color("ff8030")
			light.omni_range = 5.
			light.light_energy = 3.
			light.position = Vector3.UP * .3
			flame.add_child(light)
			land.coal_fire = flame
		"oar":
			for i in 5:
				c.slab(Vector3(0., .13 + .163 * i, -.86), Vector3(2.4 + .42 * i, .156, .69 + i * .22), "352c27")
			c.beam(Vector3(-1.66, .88, -.68), Vector3(1.42, 1.19, -.42), .064, WOOD)
			c.slab(Vector3(1.56, 1.19, -.42), Vector3(.85, .31, .09), IRON, 0., .08)
		"winch":
			for x in [-.86, .86]:
				c.slab(Vector3(x, .64, -.86), Vector3(.24, 1.27, .59), WOOD)
			for i in 13:
				var p := Vector3(-.78 + .12 * i, 1.11, -.86)
				c.beam(p, p + Vector3.RIGHT * .115, .56 if i in [0, 12] else .42, IRON if i in [0, 12] else "c79a5f", -1., 14)
			c.beam(Vector3(1.05, 1.11, -.86), Vector3(1.05, 1.72, -.66), .07, IRON)
			c.beam(Vector3(1.05, 1.72, -.66), Vector3(1.48, 1.72, -.66), .089, Salt.BRASS)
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
