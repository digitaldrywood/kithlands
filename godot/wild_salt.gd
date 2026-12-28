extends RefCounted

const Carving = preload("res://wild_carving.gd")
const STONE := ["58767a", "6e8480", "8e9a83", "889792", "557479"]
const PATINA := "3f8982"
const BRASS := "d2974e"
const TIMBER := "5a3725"


static func add(land, c, at: Vector3) -> MeshInstance3D:
	var mesh := MeshInstance3D.new()
	mesh.mesh = c.finish()
	mesh.material_override = land.materials.Craft
	mesh.position = at
	mesh.visibility_range_end = 52.
	land._scenery(mesh)
	return mesh


static func customs(land, site: Dictionary) -> void:
	var c := Carving.new(site.id)
	for i in 4:
		var x := -6. + i * 4.
		for j in 6:
			var p := Vector3(x, .24 + j * .49, 0.)
			c.slab(p, Vector3(.81, .478, .92), STONE[(i + j) % 5])
			if j in [0, 5]:
				c.slab(p, Vector3(1.1, .27, 1.04), "c7b28a")
		if i < 2:
			c.arch(Vector3(x + 2., 2.92, 0.), 1.64, .51, .88, STONE)
			for k in 8:
				c.slab(Vector3(x + .25 + k * .5, 5.13, 0.), Vector3(.484, .24, 1.), "ac956e")
		if i == 2:
			c.arch(Vector3(x + 2., 2.92, 0.), 1.64, .51, .88, STONE, 6, 1.27)
	for i in 3:
		var x := -5.3 + i * 1.32
		c.slab(Vector3(x, 1.7, .14), Vector3(1.24, 3., .15), TIMBER)
		for j in 5:
			c.slab(Vector3(x, .7 + .47 * j, .25), Vector3(1.17, .39, .086), PATINA)
			c.slab(Vector3(x, .7 + .47 * j, .31), Vector3(.19, .046, .073), BRASS)
	for i in 8:
		var start := Vector3(2.5 + .55 * i, -.05, .51)
		c.crag(start, Vector3(.45, .44 + .51 * absf(sin(i * 2.)), .53), STONE)
	var at := Vector3(site.x - 2., 0., site.z - 6.4)
	at.y = land.footing.height(at)
	add(land, c, at)
	land.scatter.append(Rect2(at.x - 7., at.z - 1., 14., 2.))
	land.lamp(at.x - .5, at.z + .76, Color("5effdf"), 1.35, 2.18)


static func place(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var key: String = site.id.trim_prefix("toll_pier_salt_")
	var c := Carving.new(site.id)
	match key:
		"staff":
			c.beam(Vector3(-1.4, -1.4, 0.), Vector3(-1.4, 1.9, 0.), .071, TIMBER)
			c.rope(Vector3(-1.4, 1.72, 0.), Vector3(0., 1.27, -.45), .24, .025, "d8ba72")
			for i in 8:
				c.slab(Vector3(-.19 * i, .086, -.37), Vector3(.177, .14, 1.1), "815634" if i % 2 else "724126")
			for i in 13:
				var p := Vector3(0., .2 * i, -.45)
				c.beam(p, p + Vector3.UP * .2, .112, "c13c23" if i % 2 else "f7d695")
				c.slab(p, Vector3(.44 if i % 3 == 0 else .23, .046, .26), TIMBER)
			c.slab(Vector3(0., .71, -.45), Vector3(.77, .16, .7), PATINA)
		"slab":
			for i in 4:
				c.slab(Vector3(0., .13 + i * .17, -.57), Vector3(1.8 - .13 * i, .16, 1.02), STONE[i])
			for i in 7:
				c.slab(Vector3(-.1, .74, -.91 + .11 * i), Vector3(.98 - .05 * i, .03, .042), BRASS)
		"cache":
			c.slab(Vector3(.1, .28, -.45), Vector3(.97, .52, .48), "815438", .22)
			for x in [-.22, .38]:
				c.slab(Vector3(x, .31, -.45), Vector3(.086, .62, .59), "382221", .22)
			for i in 4:
				var p := Vector3(-.31 + i * .26, .64, -.45)
				c.beam(p, p + Vector3(.06, .23 + i * .06, -.06), .11, "e6c689")
		"rail":
			for x in [-1., 1.]:
				c.beam(Vector3(x, 0., -.42), Vector3(x, 1.64, -.42), .096, PATINA)
			c.slab(Vector3(0., 1.36, -.42), Vector3(2.2, .16, .16), TIMBER)
			for i in 6:
				var p := Vector3(-.78 + .31 * i, 1.25, -.43)
				c.beam(p, p - Vector3.UP * (.44 + .09 * i), .086, BRASS)
		"weights":
			for i in 2:
				var p := Vector3(-.42 + .84 * i, .06, -.58)
				c.beam(p, p + Vector3.UP * .67, .39, "435056" if i == 0 else "8b9d9c", .33, 9)
				c.arch(p + Vector3.UP * .67, .12, .084, .09, [BRASS], 11)
		"bell":
			for x in [-1.5, 1.5]:
				c.beam(Vector3(x, .02, -1.75), Vector3(x, 3.46, -1.47), .105, TIMBER)
				c.beam(Vector3(x, 2.51, -1.55), Vector3(.55 * x, 3.36, -1.42), .094, TIMBER)
			c.slab(Vector3(0., 3.49, -1.33), Vector3(3.53, .19, .53), TIMBER)
			c.beam(Vector3(0, 3.31, -1.14), Vector3(0., 2.61, -.98), .034, "4b3b24")
			var p := Vector3(0., 0., -.98)
			for i in 8:
				var y := .12 + .24 * i
				c.beam(p + Vector3.UP * y, p + Vector3.UP * (y + .24), .94 - i * .052, BRASS if i in [0, 5, 7] else PATINA, .89 - i * .052, 16)
			c.beam(p + Vector3.UP * 2.04, p + Vector3.UP * 2.43, .54, BRASS, .14, 16)
			c.arch(p + Vector3.UP * 2.4, .13, .066, .12, [TIMBER])
			for i in 6:
				var v := Vector3(sin(i * PI / 3.), 0., cos(i * PI / 3.))
				var center := p + Vector3.UP + v * .72
				c.beam(center, center + v * .14, .23, BRASS, .24, 12)
				c.beam(center + v * .14, center + v * .17, .17, "19373a", .17, 12)
			land.lamp(site.x, site.z, Color("74f3df"), 1.24, 1.46)
		_:
			return
	add(land, c, at)
