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
	if id.begins_with("toll_pier_thrush_"):
		return _perch(c, id.ends_with("south"))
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


static func _perch(c, salt: bool) -> ArrayMesh:
	var fork := Vector3(-.08, 1.18, -.6)
	var rail := Vector3(.77, 1.39, -.63)
	c.beam(Vector3(.12, -.18, -.65), fork, .135, "604431", .093)
	c.beam(fork, Vector3(-.61, 1.81, -.54), .092, "735039", .036)
	c.beam(fork, rail, .078, "835538", .038)
	for i in 4:
		var base := fork + Vector3(.024, -.12 - i * .044, 0.)
		c.beam(base, base + Vector3.UP * .038, .125, "e0b473" if i % 2 else "387b7e")
	for i in 3:
		var pin := fork.lerp(rail, .16 + i * .14)
		var end := pin - Vector3.UP * (.32 + .09 * i)
		c.beam(pin, end, .013, "392515")
		c.beam(end, end - Vector3.UP * .23, .044, "ffcb65", .059)
	if salt:
		for i in 12:
			var a := TAU * i / 12.
			c.beam(Vector3(.41 + .23 * cos(a), 1.43, -.61 + .23 * sin(a)), Vector3(.41 + .26 * cos(a + .62), 1.5, -.61 + .26 * sin(a + .62)), .051, "b67b42")
	else:
		var breast := Vector3(.49, 1.57, -.62)
		c.beam(breast - Vector3(.12, .03, 0.), breast + Vector3(.1, .05, 0.), .113, "d48d42", .089)
		c.beam(breast, breast + Vector3(-.34, -.07, .02), .08, "49352a", .026)
		c.crag(breast + Vector3(.09, .07, 0.), Vector3(.09, .13, .089), ["765138", "684631"])
		c.beam(breast + Vector3(.15, .12, 0.), breast + Vector3(.26, .1, 0.), .027, "fdb344", .003)
	return c.finish()
