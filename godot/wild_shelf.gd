extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const BRASS := "e0a658"
const LACQUER := "223752"
const IVORY := "e1d2ab"
const OAK := "69402b"
const ROPE := "cea677"
const STONE := ["767277", "69646b", "92857a", "544f57"]


static func _star(c, at: Vector3, height: float) -> void:
	c.beam(at, at + Vector3.UP * height, .126, OAK, .082)
	c.beam(at + Vector3.UP * (height - .12), at + Vector3.UP * height, .29, BRASS)
	var top := at + Vector3.UP * height
	c.beam(top, top + Vector3.UP * .61, .226, "ffd288", .226, 6)
	c.beam(top + Vector3.UP * .6, top + Vector3.UP * .93, .37, LACQUER, .043, 6)
	for i in 4:
		var v := Vector3(cos(i * PI * .5), 0., sin(i * PI * .5)) * .203
		c.beam(top + v, top + v + Vector3.UP * .65, .031, OAK)


static func _tower(land, at: Vector3) -> void:
	var c := Carving.new("blind_quay")
	for j in 14:
		var r := 2.4 - .056 * j
		for i in 18:
			var a := (i + .5 * (j % 2)) * TAU / 18.
			var brick := Vector3(r * sin(a), j * .54 - .91, r * cos(a))
			c.slab(brick, Vector3(.351 * r, .53, .55), IVORY if j in [5, 6, 10] else STONE[(j * 7 + i) % 4], a)
	c.beam(Vector3.UP * 6.42, Vector3.UP * 6.79, 2.56, LACQUER, 2.59, 18)
	c.beam(Vector3.UP * 6.79, Vector3.UP * 8.76, 1.28, "fbc268", 1.28, 12)
	c.beam(Vector3.UP * 8.76, Vector3.UP * 10.49, 2.26, "448389", .32, 12)
	for i in 12:
		var a := i * TAU / 12.
		var v := Vector3(sin(a), 0., cos(a))
		c.beam(v * 1.39 + Vector3.UP * 6.78, v * 1.39 + Vector3.UP * 8.89, .1, OAK)
		c.beam(v * 2.36 + Vector3.UP * 6.78, v * 2.36 + Vector3.UP * 7.65, .063, BRASS)
		var end := a + TAU / 12.
		c.beam(v * 2.36 + Vector3.UP * 7.61, Vector3(2.36 * sin(end), 7.61, 2.36 * cos(end)), .055, BRASS)
	c.beam(Vector3.UP * 10.3, Vector3.UP * 12.1, .128, BRASS, .028)
	c.slab(Vector3(.71, 11.53, 0.), Vector3(1.45, .58, .057), "a8432c")
	for i in 4:
		c.slab(Vector3(0., i * .16, 2.93 - i * .32), Vector3(2.47, .16, .46), STONE[i])
	c.slab(Vector3(0., 1.48, 2.38), Vector3(1.44, 2.19, .19), OAK)
	c.arch(Vector3(0., 2.58, 2.38), .72, .19, .215, STONE)
	Salt.add(land, c, at)
	land.lamp(at.x, at.z, Color("ffc566"), 5., 7.65)


static func position_for(site: Dictionary) -> Vector3:
	var key: String = site.id.trim_prefix("toll_pier_shelf_")
	var distance := 0. if key in ["back", "sail"] else 2.18 if key in ["table", "fire"] else 1.47
	return Vector3(site.x, 0., site.z - distance)


var _signal: MeshInstance3D
var _glow: Light3D


func refresh(setting: int) -> void:
	if is_instance_valid(_signal):
		_signal.visible = setting == 1
		_glow.visible = _signal.visible


func place(land, site: Dictionary) -> void:
	var at := position_for(site)
	at.y = land.footing.height(at)
	var key: String = site.id.trim_prefix("toll_pier_shelf_")
	var c := Carving.new(site.id)
	if key in ["sail", "back"]:
		if key == "back":
			_tower(land, Vector3(9., 0., 1930.))
			for i in 31:
				var x := (i - 15) * .81
				c.slab(Vector3(x, .004, .53), Vector3(.783, .064, 4.2), "88684e" if i % 3 else OAK)
				if i % 6 == 0 and absf(x) > 4.5:
					_star(c, Vector3(x, -.21, -1.45), 2.2)
		land._landing(site, land._district(site.z))
		if key == "back":
			Salt.add(land, c, at)
		return
	match key:
		"west", "east":
			for i in 3:
				var a := i * TAU / 3.
				c.beam(Vector3(cos(a), 0., sin(a)) * 1.13, Vector3.UP * 1.56, .084, OAK)
			c.beam(Vector3.UP * 1.36, Vector3.UP * 1.61, .446, BRASS, .419, 16)
			c.arch(Vector3.UP * 1.72, .64, .065, .088, [BRASS], 16)
			var bearing := Vector3(-1. if key == "east" else 1., .39, -.23).normalized()
			var center := Vector3.UP * 1.94
			c.beam(center - bearing, center + bearing, .146, LACQUER, .312, 12)
			for i in 4:
				var a := center + bearing * (i * .62 - .87)
				c.beam(a, a + bearing * .11, .197 + i * .053, BRASS, .202 + i * .053, 12)
			c.beam(center + bearing * 1.08, center + bearing * 1.11, .289, "63b8aa", .287, 12)
		"table":
			c.beam(Vector3.ZERO, Vector3.UP, .45, OAK, .21, 8)
			c.beam(Vector3.UP, Vector3.UP * 1.14, 1.27, BRASS, 1.27, 20)
			c.beam(Vector3.UP * 1.14, Vector3.UP * 1.16, 1.14, LACQUER, 1.14, 20)
			for i in 16:
				var a := i * PI / 8.
				c.slab(Vector3(sin(a), 0., cos(a)) * .81 + Vector3.UP * 1.19, Vector3(.072, .039, .89 if i % 4 == 0 else .39), IVORY, a)
			c.slab(Vector3.UP * 1.23, Vector3(.16, .091, 1.9), "ce4837", .58)
		"fire":
			for i in 4:
				c.beam(Vector3.UP * i * .25, Vector3.UP * (i + 1) * .25, 1.02 - .09 * i, STONE[i], .98 - .09 * i, 10)
			c.beam(Vector3.UP, Vector3.UP * 1.41, .31, BRASS, 1., 10)
			var flame := Carving.new("lantern")
			for i in 11:
				var p := Vector3(.52 * sin(i), 1.35, .52 * cos(i))
				flame.beam(p, p * .8 + Vector3.UP * (1.2 + .51 * sin(i)), .225, "ff9024" if i % 2 else "ffd578", .017)
			_signal = Salt.add(land, flame, at)
			_glow = land._place_lamp(at + Vector3.UP * 1.88, Color("ff9937"), 4.)
		"drum", "trace":
			for x in [-1.33, 1.33]:
				c.beam(Vector3(x, -.26, 0.), Vector3(x, 3.37, 0.), .162, OAK)
				c.beam(Vector3(x, 1.98, 0.), Vector3(x * .41, 3.04, 0.), .111, OAK)
			c.slab(Vector3.UP * 3.16, Vector3(3.26, .32, .43), LACQUER)
			c.beam(Vector3.UP * 1.28, Vector3.UP * 2.06, .91, BRASS, .48, 16)
			c.beam(Vector3.UP * 2.06, Vector3.UP * 2.87, .48, BRASS, .33, 16)
			c.beam(Vector3.UP * 1.23, Vector3.UP * 1.42, 1., BRASS, .94, 16)
			c.beam(Vector3.UP * .54, Vector3.UP * 3.12, .068, OAK)
			c.beam(Vector3.UP * .76, Vector3.UP * 1.09, .183, LACQUER)
			if key == "trace":
				for j in 5:
					c.beam(Vector3.UP * (1.3 + j * .11), Vector3.UP * (1.392 + j * .11), .98 - .055 * j, ROPE, .97 - .055 * j, 14)
		"tack", "cleat":
			c.beam(Vector3.DOWN * .18, Vector3.UP * 5.93, .19, OAK, .104)
			for side in [-1., 1.]:
				c.rope(Vector3(0., 5.4, 0.), Vector3(side * 2.84, .01, 0.), .53, .057, ROPE)
			c.beam(Vector3(-1.55, 4.53, 0.), Vector3(1.55, 4.53, 0.), .118, OAK)
			for j in 6:
				c.slab(Vector3(j * .42 - 1.05, 3.47, .21 + .22 * sin(j)), Vector3(.445, 2., .06), IVORY if j in [1, 4] else LACQUER)
		"shutters", "cage", "cargo":
			for x in [-.96, .96]:
				c.beam(Vector3(x, 0., 0.), Vector3(x, 2.36, 0.), .125, OAK)
			for y in [.58, 2.34]:
				c.slab(Vector3.UP * y, Vector3(2.38, .183, .93), OAK)
			if key == "shutters":
				for j in 4:
					c.slab(Vector3.UP * (.85 + j * .41), Vector3(1.81, .36, .112), BRASS if j % 2 else LACQUER)
			elif key == "cage":
				for j in 9:
					c.beam(Vector3(.21 * j - .84, .59, .37), Vector3(.21 * j - .84, 2.34, .37), .038, BRASS)
				_star(c, Vector3.UP * .52, .76)
			else:
				for x in [-.53, .39]:
					c.crag(Vector3(x, .59, 0.), Vector3(.54, .88, .51), [IVORY, ROPE])
		_:
			for s in [-1., 1.]:
				var base := Vector3(s * .89, 0., -.67)
				c.beam(base, base + Vector3.UP * 2.86, .123, OAK)
				c.rope(base + Vector3.UP * 2.58, base + Vector3.BACK * 2.41, .29, .045, ROPE)
			c.slab(Vector3(0., 2.67, -.67), Vector3(2.54, .19, .24), OAK)
			if key == "ladder":
				for i in 8:
					c.slab(Vector3(0., .19 + i * .319, -.66), Vector3(1.74, .083, .15), IVORY)
			else:
				for i in 8:
					c.rope(Vector3(-.88, 2.47, -.68), Vector3(.88, 2.47, -.68), 1.16 + .094 * i, .037, ROPE)
	Salt.add(land, c, at)
