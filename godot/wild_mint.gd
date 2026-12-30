extends RefCounted

const Salt = preload("res://wild_salt.gd")
const Carving = preload("res://wild_carving.gd")
const SLATE := ["374750", "47575c", "444f56", "33474b", "516665"]
const COPPER := "b97646"
const IRON := "25333e"
const SILVER := "c0d6d9"
const LIT := "ffd693"


static func _outside(at: Vector2, rooms: Array[Rect2]) -> bool:
	for room in rooms:
		if room.has_point(at):
			return false
	return true


static func _walls(land) -> void:
	var rooms: Array[Rect2] = []
	for floor_area in land._world.areas:
		if floor_area.get("district") == "mint":
			rooms.append(land._rectangle(floor_area))
	for room in rooms:
		var center := room.get_center()
		var c := Carving.new("mint_wall" + str(center))
		for normal in [Vector2.UP, Vector2.DOWN, Vector2.RIGHT, Vector2.LEFT]:
			var axis: Vector2 = normal.orthogonal()
			var depth: float = absf(room.size.dot(normal))
			var length := int(absf(room.size.dot(axis)))
			var start: Vector2 = normal * (depth * .5 + .38) - axis * length * .5
			var i := 0
			while i < length:
				var span := 0
				while span < 4 and i + span < length:
					if not _outside(center + start + axis * (i + span + .5), rooms):
						break
					span += 1
				if span > 0:
					var edge: Vector2 = start + axis * (i + span * .5)
					var p := Vector3(edge.x, 0., edge.y)
					var width := Vector3(absf(axis.x), 0., absf(axis.y))
					var girth := Vector3(absf(normal.x), 0., absf(normal.y))
					var h := 1.28 + (.7 if normal.y < 0. else 0.) + ((i * 7) % 3) * .19
					c.slab(p + Vector3.UP * (h * .5 - .22), width * (span - .035) + Vector3.UP * (h + .44) + girth * .68, SLATE[i % 5])
					c.slab(p + Vector3.UP * h, width * span + Vector3.UP * .29 + girth * .82, SLATE[(i + 3) % 5])
					var rib := p - Vector3(axis.x, 0., axis.y) * (span * .5 - .17)
					c.slab(rib + Vector3.UP * (h * .5), Vector3(.86, h + 1., .86), SLATE[1])
					c.slab(rib + Vector3.UP * (h + .29), Vector3(.93, .11, .93), Salt.PATINA)
				i += maxi(1, span)
		var walls := Salt.add(land, c, Vector3(center.x, -.022, center.y))
		walls.visibility_range_end += maxf(room.size.x, room.size.y) * .5


static func _wheel(c, p: Vector3, radius: float, tint: String) -> void:
	for i in 12:
		var a := i * TAU / 12.
		var b := (i + 1) * TAU / 12.
		var start := p + Vector3(cos(a), sin(a), 0.) * radius
		var end := p + Vector3(cos(b), sin(b), 0.) * radius
		c.beam(start, end, .067, tint, .067, 5)
		if i % 2 == 0:
			c.beam(p, start, .041, tint)
	c.beam(p - Vector3.BACK * .49, p + Vector3.BACK * .15, .128, IRON)


static func _machine(c, scale: float) -> void:
	for side in [-1., 1.]:
		var foot := Vector3(.76 * side, .21, -.86) * scale
		c.beam(foot, foot + Vector3.UP * 2.17 * scale, .155 * scale, IRON, .15 * scale, 9)
		for h in [.22, 1.85, 2.14]:
			c.slab(foot + Vector3.UP * h * scale, Vector3(.49, .13, .63) * scale, COPPER)
	for h in [.61, 2.34]:
		c.slab(Vector3(0., h, -.86) * scale, Vector3(2.13, .21, .99) * scale, IRON)
	c.beam(Vector3(0., 1.32, -.86) * scale, Vector3(0., 2.87, -.86) * scale, .24 * scale, Salt.PATINA, .25 * scale, 10)
	c.beam(Vector3(0., 1.11, -.86) * scale, Vector3(0., 1.46, -.86) * scale, .45 * scale, COPPER, .35 * scale, 10)
	c.beam(Vector3(0., .74, -.86) * scale, Vector3(0., .85, -.86) * scale, .4 * scale, SILVER, .4 * scale, 14)


static func place(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var key: String = site.id.trim_prefix("toll_pier_mint_")
	var c := Carving.new(site.id)
	if key == "cast":
		at += Vector3(.75, 0., -1.25)
	if key == "return":
		_walls(land)
	for i in 3:
		c.slab(Vector3(0., .052 + i * .09, -.82), Vector3(2.44 - i * .18, .093, 1.66 - i * .11), SLATE[i])
	match key:
		"lift", "return":
			for side in [-1., 1.]:
				var p := Vector3(.96 * side, .16, -1.18)
				c.slab(p + Vector3.UP * 1.39, Vector3(.31, 2.78, .49), IRON)
				c.beam(p + Vector3.UP * 2.73, p + Vector3.UP * 3.27, .24, LIT, .11, 6)
				for height in [.48, 2.38]:
					c.slab(p + Vector3.UP * height, Vector3(.48, .16, .61), COPPER)
			c.arch(Vector3(0., 2.41, -1.18), .82, .31, .49, SLATE)
			for i in 7:
				var p := Vector3(-.72 + i * .24, .25, -1.41)
				c.beam(p, p + Vector3.UP * 2.41, .043, Salt.PATINA)
			_wheel(c, Vector3(0., 2.6, -.74), .38, COPPER)
			land.lamp(site.x, site.z, Color(LIT), 2.28, 2.46)
		"west", "east", "split", "cast":
			var tint := COPPER if key in ["east", "cast"] else Salt.PATINA
			c.beam(Vector3(0., .18, -.98), Vector3(0., 2.13, -.98), .41, tint, .43, 12)
			c.beam(Vector3(-1.27, .64, -.98), Vector3(1.27, .64, -.98), .33, tint, .34, 10)
			for h in [.26, 1.06, 2.09]:
				c.beam(Vector3(0., h, -.98), Vector3(0., h + .12, -.98), .49, IRON, .49, 12)
			_wheel(c, Vector3(0., 1.59, -.37), .59, SILVER)
			if key == "split":
				for side in [-1., 1.]:
					c.slab(Vector3(.89 * side, 1.34, -.94), Vector3(.28, 1.86, .28), COPPER if side > 0. else Salt.PATINA)
		"horn":
			c.beam(Vector3(0., .24, -.95), Vector3(0., 3.21, -.95), .12, Salt.TIMBER)
			c.slab(Vector3(0., 3., -.95), Vector3(2., .18, .28), IRON)
			for i in 12:
				var p := Vector3(.74, 2.81 - .17 * i, -.95)
				c.slab(p, Vector3(.19 if i % 2 else .08, .21, .17), SILVER if i % 2 else IRON)
			c.beam(Vector3(-.62, 2.11, -.95), Vector3(-.62, 2.93, -.95), .41, COPPER, .14, 11)
		"stamp", "test", "dais":
			_machine(c, 1.62 if key == "dais" else .81)
			land.lamp(site.x, site.z, Color("ffab61"), 2.15, 1.43)
		"assay":
			_machine(c, .94)
			_wheel(c, Vector3(0., 2.46, -.56), .51, COPPER)
			for side in [-1., 1.]:
				var stem := Vector3(side * .72, 2.31, -.82)
				c.beam(stem, stem + Vector3.UP * .25, .12, COPPER, .23, 8)
				c.beam(stem + Vector3.UP * .25, stem + Vector3.UP * .63, .15, "82edeb", .01, 5)
			for j in 4:
				var plate := Vector3(-.25 + j * .16, .82, -.67)
				c.slab(plate, Vector3(.12, .05, .24), LIT, .13 * j)
			land.lamp(site.x, site.z - .82, Color("85deed"), 2.65, 2.05)
		"ink":
			for side in [-1., 1.]:
				c.slab(Vector3(.81 * side, .75, -.88), Vector3(.22, 1.01, .84), Salt.TIMBER)
				c.slab(Vector3(.81 * side, .42, -.88), Vector3(.33, .17, .93), COPPER)
			c.slab(Vector3(0., 1.21, -.88), Vector3(2.21, .19, 1.08), Salt.TIMBER)
			c.slab(Vector3(0., 1.33, -.88), Vector3(2.15, .06, 1.05), SLATE[2])
			c.beam(Vector3(-.47, 1.36, -.89), Vector3(-.47, 1.78, -.89), .24, COPPER, .39, 12)
			c.beam(Vector3(-.47, 1.78, -.89), Vector3(-.47, 1.79, -.89), .33, IRON, .33, 12)
			c.beam(Vector3(-.47, 1.79, -.89), Vector3(-.87, 2.28, -.97), .1, SILVER, .065)
			c.slab(Vector3(.41, 1.38, -.71), Vector3(.7, .04, .47), "e6c894", -.16)
			for j in 3:
				var jar := Vector3(.17 + .3 * j, 1.36, -1.19)
				c.beam(jar, jar + Vector3.UP * .28, .12, Salt.PATINA, .1, 9)
				c.beam(jar + Vector3.UP * .28, jar + Vector3.UP * .39, .065, LIT)
			land.lamp(site.x, site.z - .96, Color(LIT), 1.92, 1.63)
		"pay", "writ", "weigh":
			c.slab(Vector3(0., .56, -.9), Vector3(1.78, .63, .81), Salt.TIMBER)
			c.slab(Vector3(0., .93, -.9), Vector3(1.91, .15, .93), SLATE[2])
			for i in 7:
				var coin := Vector3(-.72 + i * .24, 1.02, -.59)
				c.beam(coin, coin + Vector3.UP * (.04 + (i % 3) * .051), .105, SILVER, .105, 10)
			if key == "weigh":
				c.beam(Vector3(0., .9, -1.), Vector3(0., 2.18, -1.), .05, COPPER)
				c.slab(Vector3(0., 2.06, -1.), Vector3(1.53, .09, .1), COPPER)
				for side in [-1., 1.]:
					var p := Vector3(.57 * side, 1.48, -1.)
					c.beam(p, p + Vector3.UP * .58, .029, IRON)
					c.beam(p, p + Vector3.UP * .09, .22, COPPER, .26)
			else:
				c.slab(Vector3(0., 1.04, -1.1), Vector3(1.1, .06, .39), "dfbc84", .05)
		_:
			return
	Salt.add(land, c, at)
