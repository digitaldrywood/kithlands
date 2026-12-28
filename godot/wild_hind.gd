extends RefCounted


static func place(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var shape := MeshInstance3D.new()
	shape.mesh = carve(site.id)
	shape.position = at
	shape.material_override = land.materials.Craft
	shape.visibility_range_end = 38.
	land._scenery(shape)


static func carve(id: String) -> ArrayMesh:
	var c := preload("res://wild_carving.gd").new(id)
	var key := id.trim_prefix("toll_pier_hind_")
	for x in [-.78, .78]:
		var h := 1.86 if key in ["bend", "hut"] else 1.22
		c.beam(Vector3(x, 0, -.54), Vector3(x, h, -.54), .104, "653f29", .084)
		for i in 3:
			var y := h - .24 + i * .045
			c.beam(Vector3(x, y, -.54), Vector3(x, y + .041, -.54), .104, "dfb379")
	match key:
		"rail":
			for x in [-1., 1.]:
				c.beam(Vector3(.93 * x, .96, -.54), Vector3(.19 * x, .66 + x * .23, -.54), .11, "ac7246", .066)
				for i in 3:
					c.slab(Vector3(.3 * x + .13 * i, .016, .36 - .25 * i), Vector3(.11, .038, .19), "53332a", -.42)
		"salt":
			c.slab(Vector3(0., .48, -.54), Vector3(1.67, .18, .71), "79462d")
			c.crag(Vector3(0, .57, -.54), Vector3(.55, .58, .34), ["cdc4a8", "eadaba", "fff3d1"])
		"bend", "hut":
			for i in 8:
				c.slab(Vector3(0, .12 + .123 * i, -.54), Vector3(1.69, .11, .12), "95552c" if i % 2 else "a86738")
			for i in 9:
				c.slab(Vector3(-.96 + i * .24, 1.82, -.54), Vector3(.23, .11, 1.24), "69633a" if key == "bend" else "97452d", 0., -.21)
			if key == "hut":
				c.slab(Vector3(0., .95, -.26), Vector3(1.95, .12, .65), "c08a50")
				for i in 5:
					c.beam(Vector3(-.56 + .28 * i, 1., -.3), Vector3(-.56 + .28 * i, 1.24, -.3), .104, "537764", .067)
			else:
				for i in 7:
					c.beam(Vector3(-.52 + i * .17, .02, -.36), Vector3(-.65 + i * .21, 1.14 + i % 3 * .11, -.36), .034, "c1a357")
		"ford":
			c.rope(Vector3(-.78, .93, -.54), Vector3(.78, .93, -.54), .2, .026, "ceab7c")
			for i in 5:
				c.crag(Vector3(-.7 + .36 * i, 0, -.29), Vector3(.2, .26, .16), ["526268", "707b7e", "8a8884"])
		"wire":
			for i in 7:
				var pos := -.75 + i * .25
				var y := .24 + .13 * i
				c.rope(Vector3(-.78, y, -.54), Vector3(.78, y, -.54), .16, .022, "564534")
				c.beam(Vector3(pos, .11, -.54), Vector3(pos, 1., -.54), .018, "d1ac78")
			c.slab(Vector3(.72, .91, -.44), Vector3(.14, .53, .09), "dc3e24", .17)
		"horn":
			c.beam(Vector3(-.84, .73, -.54), Vector3(.24, .73, -.54), .08, "ae7444", .25)
			c.beam(Vector3(.24, .73, -.54), Vector3(.81, 1., -.54), .25, "b88441", .4)
			c.beam(Vector3(.8, 1., -.54), Vector3(.89, 1.04, -.54), .41, "edc066")
			c.beam(Vector3(.89, 1.04, -.54), Vector3(.91, 1.05, -.54), .34, "412d23")
	return c.finish()
