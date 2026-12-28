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
	var key := id.trim_prefix("toll_pier_pass_")
	var wood := "855a36"
	var endgrain := "ac824f"
	var brass := "e3b255"
	var iron := "423c38"
	var wax := "9a3830"
	match key:
		"roll":
			for i in 5:
				c.slab(Vector3(0, .13 + i * .16, 0), Vector3(1.53, .14, .83), wood if i % 2 else endgrain)
			for x in [-.64, .64]:
				c.slab(Vector3(x, .43, 0), Vector3(.12, .86, .91), iron)
			for z in [-.21, .21]:
				c.beam(Vector3(-.68, .99, z), Vector3(.68, .99, z), .2, wax if z > 0 else "302a29")
				for x in [-.38, .28]:
					c.beam(Vector3(x, .99, z), Vector3(x+.065, .99, z), .211, brass)
		"cart":
			c.slab(Vector3(0, .69, 0), Vector3(1.74, .14, 1.2), wood)
			for z in [-.56, .56]:
				for y in [.86, 1.1]:
					c.slab(Vector3(0, y, z), Vector3(1.74, .19, .1), endgrain)
				for x in [-.76, .76]:
					c.slab(Vector3(x, .86, z), Vector3(.09, .72, .22), wood)
				var hub := Vector3(-.29, .58, z * 1.31)
				for i in 10:
					var a := TAU * i / 10.
					var rim := hub + Vector3.RIGHT.rotated(Vector3.BACK, a) * .51
					c.beam(hub, rim, .039, wood)
					c.slab(rim, Vector3(.088, .35, .11), iron, 0, a)
				c.beam(hub-.11*Vector3.BACK, hub+.11*Vector3.BACK, .134, brass)
				c.beam(Vector3(.45, .68, z*.74), Vector3(1.49, .05, z*.74), .054, wood)
			c.slab(Vector3(0, 1.08, 0), Vector3(1.32, .58, .77), "6f8d7a")
			c.beam(Vector3(.62, .97, .6), Vector3(.62, .97, .69), .139, brass, .139, 6)
		"brass":
			c.slab(Vector3(0, .14, 0), Vector3(.86, .28, .69), iron)
			c.beam(Vector3(0, .23, 0), Vector3(0, 1.92, 0), .12, brass, .07)
			c.slab(Vector3(0, 1.68, 0), Vector3(2.22, .105, .12), brass, 0, .08)
			for x in [-1., 1.]:
				var top := Vector3(x, 1.68+.08*x, 0)
				var pan := top - Vector3.UP*.89
				for i in 3:
					c.beam(top, pan + Vector3.RIGHT.rotated(Vector3.UP, TAU*i/3.)*.39, .019, iron, .019, 4)
				c.beam(pan-.15*Vector3.UP, pan, .14, brass, .42, 12)
				if x < 0:
					c.slab(pan+.14*Vector3.UP, Vector3(.46, .28, .37), wax)
		"desk":
			for x in [-.81, .81]:
				for z in [-.35, .35]:
					c.slab(Vector3(x, .42, z), Vector3(.135, .84, .13), wood)
			c.slab(Vector3(0, .87, 0), Vector3(1.96, .14, .94), endgrain)
			c.slab(Vector3(-.35, .97, 0), Vector3(1., .06, .71), "754334", .19)
			for x in [-.56, -.12]:
				c.slab(Vector3(x, 1.025, 0), Vector3(.42, .05, .62), "eee2bf", .19)
			c.beam(Vector3(.55, .93, 0), Vector3(.55, 1.21, 0), .19, iron, .148)
			c.beam(Vector3(.55, 1.2, 0), Vector3(.82, 1.8, .21), .044, "e7d5ae", .016)
			c.beam(Vector3(.56, .95, .31), Vector3(.56, 1.04, .31), .08, wax)
	return c.finish()
