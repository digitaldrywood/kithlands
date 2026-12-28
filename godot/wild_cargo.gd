extends RefCounted


static func place(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var shape := MeshInstance3D.new()
	shape.mesh = carve(site.id)
	shape.position = at
	shape.material_override = land.materials.Craft
	shape.visibility_range_end = 42.
	land._scenery(shape)


static func carve(id: String) -> ArrayMesh:
	var c := preload("res://wild_carving.gd").new(id)
	var key := id.trim_prefix("toll_pier_load_")
	var brass := "c99a50"
	var iron := "494143"
	var wood := "73422d"
	for x in [-.86, .86]:
		var h := 1.95 if key == "rack" else .95
		c.beam(Vector3(x, 0., -.64), Vector3(x, h, -.64), .105, wood)
		c.beam(Vector3(x, h - .18, -.64), Vector3(x, h - .05, -.64), .12, iron)
	for i in 5:
		c.slab(Vector3(0, .59, -.2 - .21 * i), Vector3(1.86, .12, .197), "9b6d42" if i % 2 else "98633f")
	match key:
		"sieve":
			for i in 12:
				c.beam(Vector3(-.77 + i * .14, .77, -.12), Vector3(-.77 + i * .14, 1.24, -1.18), .046, iron)
			for x in [-.82,.82]:
				c.beam(Vector3(x, .77, -.12), Vector3(x, 1.24, -1.18), .093, wood)
			for i in 9:
				c.crag(Vector3(-.56 + i % 4 * .36, .87 + floori(i / 4.) * .13, -.38 - floori(i / 4.) * .28), Vector3(.21, .28, .19), ["393334", "534841", "27242a"], 5)
		"pump":
			c.beam(Vector3(-.27, .64, -.54), Vector3(-.27, 1.88, -.54), .25, iron)
			for i in 4:
				var y := .7 + i * .34
				c.beam(Vector3(-.27, y, -.54), Vector3(-.27, y + .08, -.54), .28, brass)
			c.beam(Vector3(-.59, 1.96, -.54), Vector3(.81, 1.53, -.54), .08, wood)
			c.beam(Vector3(-.27, 1.17, -.54), Vector3(.49, 1.11, -.54), .096, brass)
			c.beam(Vector3(.49, 1.11, -.54), Vector3(.49, .86, -.54), .1, brass)
		"rack":
			c.beam(Vector3(-1., 1.83, -.64), Vector3(1., 1.83, -.64), .1, wood)
			for i in 8:
				var x := -.61 + .172 * i
				var y := 1.03 + (i % 3) * .05
				c.beam(Vector3(x, y, -.56), Vector3(x, 1.72, -.56), .056, "efe1b5" if i % 2 else "ead498")
				c.rope(Vector3(x, 1.81, -.68), Vector3(x, 1.68, -.56), .04, .019, "bc9f72")
		"dray":
			for x in [-.96, .96]:
				var center := Vector3(x, .46, -.62)
				for i in 10:
					var a := TAU * i / 10
					var b := TAU * (i + 1) / 10
					var rim := center + Vector3(0., cos(a), sin(a)) * .42
					c.beam(center, rim, .031, "ab8349")
					c.beam(rim, center + Vector3(0., cos(b), sin(b)) * .42, .058, iron)
			c.slab(Vector3(0, .96, -.64), Vector3(1.4, .62, .77), "774426")
			c.slab(Vector3(0, 1.27, -.64), Vector3(1.46, .13, .84), "346492")
			for x in [-.51,.51]:
				c.slab(Vector3(x, 1., -.64), Vector3(.095, .7, .87), brass)
	return c.finish()
