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
		c.slab(Vector3(0., i * .16, 2.93 - i * .32), Vector3(2.47, .16, .46), STONE[i % STONE.size()])
	c.slab(Vector3(0., 1.48, 2.38), Vector3(1.44, 2.19, .19), OAK)
	c.arch(Vector3(0., 2.58, 2.38), .72, .19, .215, STONE)
	Salt.add(land, c, at)
	land.lamp(at.x, at.z, Color("ffc566"), 5., 7.65)


static func position_for(site: Dictionary) -> Vector3:
	var key: String = site.id.trim_prefix("toll_pier_shelf_")
	if key == "valve":
		return Vector3(site.x - 1.85, 0., site.z - .65)
	var distance := 0. if key in ["back", "sail"] else 2.18 if key in ["table", "fire"] else 1.47
	return Vector3(site.x, 0., site.z - distance)


var _signal: MeshInstance3D
var _glow: Light3D
var _signs := {}
var _stock := {}
var _tags := {}
var _launches := {}
var _pumps := {}
var _post: Courier
var _keel: MeshInstance3D
var _moorings := {}
var _tethers := {}
var _lift_state := Vector2i(-1, -1)
var _roll: Tween


class Courier extends Node3D:
	var bird := preload("res://roost_bird.gd").new()
	var props := {}
	var elapsed := 0.
	var target := Vector3.ZERO
	var flight := 0.


	func setup(land) -> void:
		add_child(bird)
		bird.build(true)
		bird.scale = Vector3.ONE * 1.24
		bird.hide()
		for part in ["wax", "relay", "letter", "office"]:
			var c := Carving.new("post_" + part)
			if part == "office":
				c.slab(Vector3(0., .86, 0.), Vector3(.21, 1.72, .21), OAK)
				c.slab(Vector3(0., 1.36, 0.), Vector3(1., .72, .56), LACQUER)
				c.slab(Vector3(0., 1.76, 0.), Vector3(1.15, .13, .71), BRASS)
				for face in [-1., 1.]:
					c.slab(Vector3(0., 1.52, face * .29), Vector3(.7, .1, .04), "15151f")
					c.slab(Vector3(0., 1.24, face * .29), Vector3(.46, .26, .04), IVORY)
					c.slab(Vector3(0., 1.24, face * .32), Vector3(.12, .12, .04), "bb3424")
			elif part == "letter":
				for i in 3:
					c.slab(Vector3(0., .05 * i, 0.), Vector3(.78, .045, .49), IVORY if i == 1 else "fff2cb", .15 * (i - 2))
				c.slab(Vector3(0., .055, 0.), Vector3(.061, .18, .68), "ad3828")
				c.beam(Vector3.UP * .14, Vector3.UP * .19, .103, "cf4120")
			else:
				c.beam(Vector3.ZERO, Vector3.UP * .084, .69, "b52e1a", .63, 24)
				c.beam(Vector3.UP * .084, Vector3.UP * .09, .52, "821d1a", .52, 24)
				c.slab(Vector3.UP * .10, Vector3(.38, .025, .23), IVORY)
				for side in [-1., 1.]:
					for i in 3:
						c.slab(Vector3(.245 * side, .101, (i - 1) * .101), Vector3(.175, .022, .04), IVORY, side * (1 - i) * .39)
					c.beam(Vector3(.23 * side, .1, -.21), Vector3(.23 * side, .13, -.21), .079, IVORY)
			var prop := MeshInstance3D.new()
			prop.mesh = c.finish()
			prop.material_override = land.materials.Craft
			add_child(prop)
			props[part] = prop


	func refresh(land, post: Dictionary) -> void:
		for part in props:
			var prop: MeshInstance3D = props[part]
			prop.visible = post.has(part)
			if prop.visible:
				var spot: Dictionary = post[part]
				var at := Vector3(spot.x, 0., spot.z)
				if part == "office":
					at.x += 1.18
				at.y = land.footing.height(at) + (.23 if part == "letter" else .06)
				prop.position = at
		var snap: bool = not visible or not bird.visible or land.still_apparatus
		show()
		bird.visible = post.has("bird")
		set_process(bird.visible and not land.still_apparatus)
		if bird.visible:
			target = Vector3(post.bird.x + .93, 0., post.bird.z)
			target.y = land.footing.height(target) + .22
			if snap:
				flight = 0.
				bird.position = target
				bird.rotation.y = PI * .5
				bird.pose(elapsed, 0., true)


	func _process(delta: float) -> void:
		elapsed += delta
		var offset := target - bird.position
		var distance := Vector2(offset.x, offset.z).length()
		flight = move_toward(flight, smoothstep(.08, 1.4, distance), delta * 3.6)
		if distance > .08:
			bird.rotation.y = lerp_angle(bird.rotation.y, atan2(-offset.x, -offset.z), 1. - exp(-delta * 10.))
		if distance <= .08:
			bird.rotation.y = lerp_angle(bird.rotation.y, PI * .5, 1. - exp(-delta * 5.))
		bird.position = bird.position.lerp(target + Vector3.UP * flight * 2.3, 1. - exp(-delta * 6.))
		bird.pose(elapsed, flight, false)


func mail(land, post: Dictionary) -> void:
	if post.is_empty():
		if is_instance_valid(_post) and _post.visible:
			_post.hide()
			_post.set_process(false)
		return
	if not is_instance_valid(_post):
		_post = Courier.new()
		land.add_child(_post)
		_post.setup(land)
	_post.refresh(land, post)


func _shed(land) -> void:
	var base := Vector3(78., 0., 2041.)
	base.y = land.footing.height(base)
	var c := Carving.new("wick shed")
	for x in [-2.63, 0., 2.63]:
		for z in [-1.52, 1.52]:
			c.beam(Vector3(x, -.19, z), Vector3(x, 2.68, z), .138, OAK)
			c.beam(Vector3(x, 1.95, z), Vector3(x + .76 * signf(-x), 2.67, z), .089, BRASS)
	for row in 11:
		c.slab(Vector3(0., .12 + .232 * row, -1.51), Vector3(5.31, .226, .14), OAK if row % 3 else "86512f")
	for side in [-1., 1.]:
		for row in 7:
			var p := Vector3(0., 2.62 + row * .2, side * (1.98 - row * .319))
			c.slab(p, Vector3(.51, .13, 6.21), LACQUER if row % 2 else "355059", PI * .5, .54 * side)
		c.beam(Vector3(3.05 * side, 2.51, 2.09), Vector3(3.05 * side, 4., 0.), .112, OAK)
	for y in [.22, 1.26, 2.57]:
		c.slab(Vector3(0., y, 1.46), Vector3(5.5, .121, .52), OAK)
	for i in 13:
		var start := Vector3(.38 * i - 2.36, 1.31, 1.51)
		c.beam(start, start + Vector3.UP * (.42 + .17 * sin(i)), .097, IVORY)
	Salt.add(land, c, base)
	land.lamp(base.x, base.z + 1.76, Color("ffaf55"), 1.45, 1.89)
	for i in [1, 2]:
		var signboard := Carving.new("barter" + str(i))
		signboard.slab(Vector3(0., 2.32, 1.94), Vector3(1.82, 1.03, .15), "697936" if i == 1 else "397f78")
		for x in [-.28, .28]:
			for j in 12:
				var a := TAU * j / 12.
				signboard.slab(Vector3(x + .36 * cos(a), 2.32 + .36 * sin(a), 2.04), Vector3(.095, .2, .08), BRASS, 0., a)
		_signs[i] = Salt.add(land, signboard, base)


func refresh(setting: int, trade: int, buyer: int, launch := 0, pump := 0) -> void:
	for side in _pumps:
		_pumps[side].visible = side == pump
	for bit in _launches:
		_launches[bit].visible = (launch & bit) != 0
	for i in _tags:
		_tags[i].visible = setting == i
	for i in _stock:
		_stock[i].visible = buyer == i
	for i in _signs:
		_signs[i].visible = trade == i
	if is_instance_valid(_signal):
		_signal.visible = setting == 1
		_glow.visible = _signal.visible


func place(land, site: Dictionary) -> void:
	var at := position_for(site)
	at.y = land.footing.height(at)
	var key: String = site.id.trim_prefix("toll_pier_shelf_")
	var c := Carving.new(site.id)
	if key in ["bow", "stern", "capstan", "dryer"]:
		_flat_station(land, c, key, at)
		return
	if key in ["quaypump", "hutpump", "valve", "casement"]:
		_waterworks(land, c, key, at)
		return
	if key in ["pocket", "lintel", "rope"] or key.begins_with("wax_"):
		c.beam(Vector3.ZERO, Vector3.UP * .98, .115, OAK, .095)
		c.slab(Vector3.UP * .86, Vector3(.83, .42, .11), LACQUER)
		for side in [-1., 1.]:
			c.slab(Vector3(0., .86, side * .064), Vector3(.54, .25, .023), IVORY)
			c.slab(Vector3(0., .86, side * .09), Vector3(.105, .105, .04), "af2d20")
		Salt.add(land, c, at)
		return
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
		"tapw", "tape":
			for side in [-1., 1.]:
				var foot := Vector3(side * .72, 0., 0.)
				c.beam(foot, foot + Vector3.UP * 1.53, .084, OAK)
				c.rope(foot + Vector3.UP * 1.4, foot * .72 + Vector3.UP * .98, .03, .031, ROPE)
			for i in 3:
				c.slab(Vector3(0., .54 + i * .215, 0.), Vector3(1.2 - i * .08, .185, .13), "ae7042")
			c.beam(Vector3(-.21, 1.31, .22), Vector3(.17, .77, .22), .042, IVORY)
			c.beam(Vector3(.14, .82, .22), Vector3(.22, .7, .22), .105, BRASS)
		"yawl", "dory", "baitboat":
			_slip(c, key, land, at)
		"bowls", "locker", "shares", "bait", "stake", "creel", "reed", "sealpot", "stall":
			_net_row(c, key, land, at)
		"berth", "harbor", "cove":
			var cloth := "aa482c" if key == "harbor" else "35776e" if key == "cove" else LACQUER
			for i in range(-5, 6):
				c.slab(Vector3(.39 * i, .04, 0.), Vector3(.38, .13, 2.6), OAK if i % 3 else "885032")
			for side in [-1., 1.]:
				_star(c, Vector3(1.87 * side, -.14, -.96), 1.44)
				c.rope(Vector3(1.87 * side, 1.02, -.96), Vector3(side, .65, .53), .34, .04, ROPE)
				var post := Vector3(2.42 * side, 0., -.83)
				c.beam(post + Vector3.DOWN * .28, post + Vector3.UP * 4.26, .147, OAK)
				c.beam(post + Vector3.UP * 2.94, post + Vector3(-side, 4., 0.), .096, OAK)
				c.beam(post + Vector3.UP * .51, post + Vector3.UP * .64, .17, BRASS)
				c.beam(Vector3(side * 1.66, .19, -.35), Vector3(side * 1.66, .19, .35), .098, OAK)
				var hook := Vector3(1.26 * side, 3.64, -.83)
				c.beam(hook, hook + Vector3.UP * .42, .075, BRASS)
				c.beam(hook, hook + Vector3.BACK * .44, .17, OAK, .17, 12)
				for dx in [-.06, .06]:
					c.rope(hook + Vector3(dx, .04, .29), Vector3(1.24 * side + dx, .62, -.36), .19, .026, ROPE)
			c.slab(Vector3(0., 4.02, -.83), Vector3(5.69, .27, .29), OAK)
			for i in range(-3, 4):
				c.slab(Vector3(.66 * i, 3.99, -.64), Vector3(.61, .27, .094), cloth if i % 2 else IVORY)
			for i in range(-4, 4):
				var x := .4 * i
				var w := .66 - .21 * x * x
				var v := .66 - .21 * (x + .4) * (x + .4)
				for side in [-1., 1.]:
					var left := Vector3(x, .69 + .08 * x * x, side * w)
					var right := Vector3(x + .4, .69 + .08 * (x + .4) * (x + .4), side * v)
					c.beam(left, right, .052, BRASS)
					for j in 4:
						var down := Vector3(0., -.118 * j, -side * .044 * j)
						c.beam(left + down, right + down, .076, cloth if j < 2 else OAK)
				c.slab(Vector3(x, .48, 0.), Vector3(.23, .1, 1.8 * w), "935331")
			c.beam(Vector3(-.46, .29, 0.), Vector3(-.46, 3.15, 0.), .079, OAK)
			c.rope(Vector3(-.46, 3., 0.), Vector3(1.54, .91, 0.), .12, .025, ROPE)
			for i in 8:
				c.slab(Vector3(-.37, 1.12 + .19 * i, 0.), Vector3(1.31, .22, .16), IVORY if i % 3 else cloth, .7 - i * .13)
		"ledger", "parcel":
			for x in [-.87, .87]:
				c.slab(Vector3(x, .41, 0.), Vector3(.19, 1.03, .93), OAK)
			c.slab(Vector3.UP, Vector3(2.36, .14, 1.22), OAK)
			if key == "ledger":
				_star(c, Vector3(-.88, 1.03, -.32), .4)
				for side in [-1., 1.]:
					c.slab(Vector3(.32 * side, 1.12, .1), Vector3(.62, .12, .76), IVORY)
					for i in 6:
						c.slab(Vector3(.32 * side, 1.19, .09 * i - .14), Vector3(.45, .012, .023), LACQUER)
			else:
				for x in [-.48, .48]:
					c.slab(Vector3(x, 1.39, 0.), Vector3(.89, .65, .76), "9f4932" if x < 0 else ROPE)
					c.slab(Vector3(x, 1.4, 0.), Vector3(.08, .68, .8), IVORY)
					c.slab(Vector3(x, 1.4, 0.), Vector3(.93, .68, .08), IVORY)
		"lead", "buoy":
			c.beam(Vector3.ZERO, Vector3.UP * .47, .33, OAK, .76, 12)
			c.beam(Vector3.UP * .47, Vector3.UP * .64, .76, IVORY, .73, 12)
			c.beam(Vector3.UP * .64, Vector3.UP * 1.26, .73, "af4935" if key == "buoy" else LACQUER, .16, 12)
			_star(c, Vector3.UP * 1.26, .63)
			c.rope(Vector3(0., 1.63, 0.), Vector3(1., .27, .37), .38, .042, ROPE)
			c.beam(Vector3(1., .06, .37), Vector3(1., .35, .37), .17, BRASS, .057)
		"vane", "fan", "pennant":
			c.beam(Vector3.ZERO, Vector3.UP * 3.1, .146, OAK, .079)
			c.beam(Vector3.UP * 2.92, Vector3.UP * 3.35, .17, BRASS, .016)
			if key == "fan":
				for i in 8:
					var a := i * TAU / 8.
					c.slab(Vector3(.56 * sin(a), 2.11, .56 * cos(a)), Vector3(.27, .09, .89), BRASS if i % 2 else LACQUER, a, .36)
			elif key == "vane":
				c.beam(Vector3(-1.31, 2.61, 0.), Vector3(.97, 2.61, 0.), .061, BRASS)
				c.beam(Vector3(.93, 2.61, 0.), Vector3(1.46, 2.61, 0.), .24, BRASS, .015)
				c.slab(Vector3(-1., 2.61, 0.), Vector3(.64, .48, .066), LACQUER)
			else:
				for i in 9:
					c.slab(Vector3(.1 + .18 * i, 2.49 + .024 * i, sin(i * .67) * .12), Vector3(.2, .9 - .092 * i, .072), IVORY if i in [2, 3] else "a8432c", -.38 * cos(i * .67))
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
				c.beam(Vector3.UP * i * .25, Vector3.UP * (i + 1) * .25, 1.02 - .09 * i, STONE[i % STONE.size()], .98 - .09 * i, 10)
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
		"string", "tether":
			for x in [-1.38, 1.38]:
				c.beam(Vector3(x, -.08, 0.), Vector3(x, 2.96, 0.), .105, OAK, .078)
			for j in 6:
				var left := Vector3(-1.38, 2.68 - .33 * j, 0.)
				c.rope(left, left + Vector3.RIGHT * 2.76, .09, .026, ROPE)
			var tip := Vector3(.19, 3.18, .22)
			var low := Vector3(.19, 1.16, .22)
			for s in [-1., 1.]:
				var wing := Vector3(.19 + .82 * s, 2.45, .22)
				var mid := Vector3(.19, 2.45, .135)
				var color := "cf6037" if s < 0 else "318392"
				c.quad(tip, wing, low, mid, color)
				c.quad(tip, mid, low, wing, color)
				c.beam(tip, wing, .038, BRASS)
				c.beam(low, wing, .038, OAK)
				c.rope(low, Vector3(s * .59, .24, .33), .19, .049, ROPE)
			c.beam(tip, low, .036, IVORY)
		"horn":
			for x in [-.86, .86]:
				c.beam(Vector3(x, 0., 0.), Vector3(x, 1.33, 0.), .121, OAK)
			c.beam(Vector3(-1.22, 1.42, 0.), Vector3(.61, 1.63, 0.), .121, BRASS, .29, 14)
			c.beam(Vector3(.61, 1.63, 0.), Vector3(1.26, 1.84, 0.), .29, BRASS, .65, 14)
			c.beam(Vector3(1.23, 1.83, 0.), Vector3(1.28, 1.85, 0.), .58, LACQUER, .579, 14)
		"mirror":
			for x in [-.84, .84]:
				c.slab(Vector3(x, 1.36, 0.), Vector3(.19, 2.76, .18), OAK)
			c.beam(Vector3(0., 1.76, -.12), Vector3(0., 1.76, .17), .968, BRASS, .968, 16)
			c.beam(Vector3(0., 1.76, .17), Vector3(0., 1.76, .21), .854, "a3d6db", .854, 16)
		"hush", "tuft":
			for j in 15:
				var yaw := TAU * j / 15.
				var base := Vector3(.72 * sin(yaw), .14 + .14 * sin(j), .72 * cos(yaw))
				c.slab(base, Vector3(1.01, .175, .37), OAK if j % 2 else ROPE, yaw, .33)
			for j in 4:
				c.crag(Vector3(.4 * sin(j * 2.), .15, .36 * cos(j * 2.)), Vector3(.29, .4, .31), [IVORY, ROPE] if key == "hush" else ["864e41", "3e6385"])
		"tail":
			c.beam(Vector3.ZERO, Vector3.UP * 1.45, .73, ROPE, .73, 14)
			for y in [.09, 1.39]:
				c.beam(Vector3.UP * y, Vector3.UP * (y + .15), .94, OAK, .94, 14)
			c.rope(Vector3(.17, 1.48, .29), Vector3(1.56, .17, .86), .37, .056, BRASS)
		"weir", "dam", "sluice":
			for j in 13:
				var x := (j - 6) * .27
				var top := 1.29 + .14 * sin(j * 4.)
				c.beam(Vector3(x, -.09, 0.), Vector3(x, top, 0.), .091, OAK, .068)
				c.beam(Vector3(x, top, 0.), Vector3(x, top + .18, 0.), .069, IVORY if j % 2 else BRASS, .026)
			for y in [.33, 1.08]:
				c.slab(Vector3.UP * y, Vector3(3.6, .141, .24), LACQUER)
			if key != "weir":
				c.slab(Vector3.UP * 1.39, Vector3(1.24, 2.38, .32), OAK)
				for j in 6:
					c.slab(Vector3(0., 1.89, .31), Vector3(1.46, .091, .114), BRASS, 0., PI * j / 6.)
		"float", "pot":
			for j in 14:
				var a := TAU * j / 14.
				c.slab(Vector3(.843 * sin(a), .51, .843 * cos(a)), Vector3(.34, 1.05, .087), OAK, a)
			for j in 5:
				var y := .14 + j * .17
				c.beam(Vector3.UP * y, Vector3.UP * (y + .072), .884, ROPE, .882, 14)
			c.beam(Vector3.UP * .75, Vector3.UP * .83, .817, "428e95", .81, 14)
			for j in 8:
				var p := Vector3(.56 * sin(j * 2.4), .85, .56 * cos(j * 2.4))
				c.crag(p, Vector3(.169, .13, .132) if key == "float" else Vector3(.22, .125, .072), [BRASS, IVORY] if key == "float" else ["b2cbbe", "6596a3"])
		"board":
			for j in [-1., 1.]:
				c.beam(Vector3(1.86 * j, -.11, 0.), Vector3(1.86 * j, 3.11, 0.), .12, OAK)
			for j in 13:
				c.slab(Vector3((j - 6) * .337, 2.86, 0.), Vector3(2.66, .121, .337), LACQUER if j % 2 else "468581", PI * .5, .21)
			c.slab(Vector3.UP * 1.13, Vector3(3.98, .14, 1.12), OAK)
			for j in 8:
				var p := Vector3(.419 * j - 1.45, 1.27, 0.)
				c.crag(p, Vector3(.151, .218, .48), ["759999", "d7dbbe"])
				c.slab(p + Vector3(0., .082, .51), Vector3(.37, .062, .27), LACQUER)
		"wick", "tray":
			if key == "wick":
				_shed(land)
			for side in [-1., 1.]:
				c.slab(Vector3(.86 * side, .55, 0.), Vector3(.16, 1.14, 1.14), OAK)
				c.slab(Vector3(0., 1.15, .47 * side), Vector3(2.1, .31, .1), BRASS)
			c.slab(Vector3.UP, Vector3(2.11, .17, 1.02), OAK)
			c.slab(Vector3.UP * 1.09, Vector3(2.06, .09, .9), "fcc56c")
			if key == "wick":
				c.beam(Vector3(0., 1.17, 0.), Vector3(0., 2.54, 0.), .109, BRASS)
				c.slab(Vector3.UP * 1.42, Vector3(1.83, .17, .78), OAK)
				c.slab(Vector3.UP * 2.36, Vector3(2.37, .11, .13), OAK)
			else:
				for i in 7:
					var wax := Vector3(.241 * i - .7, 1.11, .16)
					c.beam(wax, wax + Vector3.UP * .68, .077, IVORY)
					c.beam(wax + Vector3.UP * .68, wax + Vector3.UP * .77, .014, OAK)
		"hatch":
			for i in 8:
				c.slab(Vector3(.33 * i - 1.16, .147 * i + .07, -.44), Vector3(.37, .15, 1.34), OAK)
			for x in [.28, 1.21]:
				c.slab(Vector3(x, .45, -.36), Vector3(.09, .9, 1.13), LACQUER)
			c.slab(Vector3(.76, .34, .16), Vector3(.86, .64, .12), OAK)
			c.slab(Vector3(.76, .37, .24), Vector3(.42, .1, .11), BRASS)
		"print":
			for i in 5:
				c.slab(Vector3(0., .24 + i * .46, -.54), Vector3(3.3, .45, .55), STONE[i % STONE.size()])
			for i in 4:
				for j in [-1., 0., 1.]:
					var toe := Vector3(.61 * i - .95, .04, .75 - .21 * i)
					c.beam(toe, toe + Vector3(.21, 0., .19 * j), .065, "ffcb54", .018)
		"roosting":
			for i in 9:
				c.beam(Vector3.UP * (.373 * i), Vector3.UP * (.373 * i + .36), .89 - .04 * i, STONE[i % STONE.size()], .86 - .04 * i, 8)
			for i in 2:
				c.slab(Vector3(0., .43 + .48 * i, .82), Vector3(.69, .44, .09), LACQUER)
		"shutters", "cage", "cargo", "screen", "cagelet":
			for x in [-.96, .96]:
				c.beam(Vector3(x, 0., 0.), Vector3(x, 2.36, 0.), .125, OAK)
			for y in [.58, 2.34]:
				c.slab(Vector3.UP * y, Vector3(2.38, .183, .93), OAK)
			if key in ["shutters", "screen"]:
				for j in 4:
					c.slab(Vector3.UP * (.85 + j * .41), Vector3(1.81, .36, .112), BRASS if j % 2 else LACQUER)
			elif key in ["cage", "cagelet"]:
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


func _slip(c: Carving, key: String, land, at: Vector3) -> void:
	for i in range(-4, 5):
		c.slab(Vector3(i * .32, .035, 0.), Vector3(.303, .12, 1.46), "975933" if i % 2 else OAK)
	for side in [-1., 1.]:
		var base := Vector3(side * 1.18, 0., -.48)
		c.beam(base, base + Vector3.UP * .59, .112, OAK)
		c.beam(base + Vector3(-.29, .53, 0.), base + Vector3(.29, .53, 0.), .082, BRASS)
	c.rope(Vector3(-1.18, .45, -.48), Vector3(1.18, .45, -.48), .32, .04, ROPE)
	if key == "baitboat":
		for x in [-.62, .62]:
			c.slab(Vector3(x, .19, 0.), Vector3(.17, .19, 1.85), OAK)
			for side in [-1., 1.]:
				c.beam(Vector3(x, .18, side * .86), Vector3(x, .56, side * .53), .073, ROPE)
				c.beam(Vector3(x, .43, side * .65), Vector3(x, .55, side * .55), .086, BRASS)
		for side in [-1., 1.]:
			c.beam(Vector3(-1.4, .21, side * .46), Vector3(1.41, .21, side * .46), .092, "985232")
		for i in range(-4, 5):
			var width := .68 - .029 * i * i
			var x := i * .26
			c.slab(Vector3(x, .42, 0.), Vector3(.25, .23, width * 2.), OAK)
			for side in [-1., 1.]:
				c.slab(Vector3(x, .64 + .009 * i * i, side * width), Vector3(.29, .38, .086), LACQUER, side * .21 * i)
		for x in [-.52, .52]:
			c.slab(Vector3(x, .72, 0.), Vector3(.24, .08, 1.18), ROPE)
		c.slab(Vector3(-1.23, .8, 0.), Vector3(.34, .92, .12), "ae4929")
		c.beam(Vector3(-1.28, 1.25, 0.), Vector3(-.38, 1.3, 0.), .061, BRASS)
		return
	var bit := 1 if key == "yawl" else 2
	var pole := Vector3(-.85 if bit == 1 else .85, 0., -.56)
	c.beam(pole, pole + Vector3.UP * 2.31, .055, OAK)
	var flag := Carving.new(key)
	for i in 5:
		flag.slab(pole + Vector3(.09 + i * .164, 1.94, sin(i * 1.4) * .061), Vector3(.17, .53 - i * .089, .045), BRASS if i == 1 else IVORY)
	_launches[bit] = Salt.add(land, flag, at)
	_launches[bit].hide()


static func _bowl(c: Carving, at: Vector3, full: bool) -> void:
	c.beam(at, at + Vector3.UP * .18, .097, "a35133", .197, 12)
	c.beam(at + Vector3.UP * .18, at + Vector3.UP * .19, .174, "f7b54b" if full else "592919", .174, 12)
	if full:
		for i in 3:
			c.slab(at + Vector3(.078 * sin(i * 2.), .195, .08 * cos(i * 2.)), Vector3(.072, .032, .047), "778b3e", i)


func _net_row(c: Carving, key: String, land, at: Vector3) -> void:
	match key:
		"stake", "reed", "creel":
			for x in [-.92, .92]:
				c.beam(Vector3(x, -.29, 0.), Vector3(x, 2.24, 0.), .115, OAK, .097)
				for i in 5:
					var h := Vector3(x, .37 * i + .26, 0.)
					c.beam(h, h + Vector3.UP * .112, .129, IVORY if i % 2 else "b84730")
			c.rope(Vector3(-.92, 2., 0.), Vector3(.92, 2., 0.), .16, .037, ROPE)
			if key == "stake":
				for i in 6:
					c.beam(Vector3(-.76 + .3 * i, 1.83, 0.), Vector3(-.76 + .3 * i, 1.44, 0.), .049, IVORY, .012)
			else:
				var fiber := ROPE if key == "reed" else "a76b38"
				for i in 18:
					var ray := Vector3(cos(i * TAU / 18.), 0., sin(i * TAU / 18.))
					c.beam(.78 * ray, .36 * ray + Vector3.UP * 1.3, .047, fiber)
				for j in 5:
					var center := Vector3.UP * (.12 + j * .29)
					var r := .75 - j * .095
					for i in 12:
						var a := TAU * i / 12.
						var b := TAU * (i + 1) / 12.
						c.beam(center + Vector3(cos(a), 0., sin(a)) * r, center + Vector3(cos(b), 0., sin(b)) * r, .044, OAK)
		"shares":
			for x in [-1.13, 1.13]:
				c.slab(Vector3(x, .88, 0.), Vector3(.17, 2.22, .18), OAK)
			c.slab(Vector3.UP * 1.47, Vector3(2.39, 1.33, .15), LACQUER)
			for i in 3:
				c.slab(Vector3(0., 1.04 + .4 * i, .085), Vector3(1.93, .035, .033), IVORY)
				for j in 4:
					c.slab(Vector3(-.79 + j * .19, 1.18 + .4 * i, .085), Vector3(.043, .21, .033), IVORY)
		"bait", "sealpot":
			var tint := "803e36" if key == "sealpot" else "347379"
			c.beam(Vector3.DOWN * .1, Vector3.UP * .57, .41, tint, .69, 14)
			c.beam(Vector3.UP * .57, Vector3.UP * 1.04, .69, tint, .39, 14)
			c.beam(Vector3.UP * 1.04, Vector3.UP * 1.16, .42, BRASS, .45, 14)
			c.beam(Vector3.UP * 1.16, Vector3.UP * 1.17, .36, "b83220" if key == "sealpot" else LACQUER, .36, 14)
			c.beam(Vector3(.18, 1., 0.), Vector3(.67, 1.91, .06), .051, OAK)
		_:
			for x in [-1.37, 1.37]:
				c.slab(Vector3(x, .46, 0.), Vector3(.13, 1.22, 1.02), OAK)
			c.slab(Vector3.UP * 1.07, Vector3(3.14, .16, 1.24), OAK)
			if key == "bowls":
				for i in 7:
					_bowl(c, Vector3(.43 * i - 1.29, 1.15, -.28), false)
				for i in 5:
					_bowl(c, Vector3(.47 * i - .94, 1.15, .28), false)
			elif key == "locker":
				c.slab(Vector3.UP * 1.36, Vector3(2.77, .44, 1.08), LACQUER)
				c.slab(Vector3(0., 2., -.59), Vector3(2.82, .93, .11), OAK, .0, -.11)
				for i in 6:
					var fish := Vector3(.42 * i - 1.04, 1.62, .13)
					c.beam(fish - Vector3.BACK * .41, fish + Vector3.BACK * .21, .041, "97aeab", .141, 8)
					c.beam(fish + Vector3.BACK * .21, fish + Vector3.BACK * .36, .141, "728a87", .035)
				for decision in [1, 2]:
					var tags := Carving.new("fish_tally" + str(decision))
					for i in (1 if decision == 1 else 3):
						var v := Vector3(.42 * i - 1.04, 1.73, .32)
						tags.slab(v, Vector3(.176, .095, .26), "368abc")
						tags.slab(v + Vector3(0., -.07, .18), Vector3(.176, .29, .07), "368abc")
					_tags[decision] = Salt.add(land, tags, at)
			else:
				for x in [-1.37, 1.37]:
					c.beam(Vector3(x, 1.1, -.51), Vector3(x, 2.8, -.51), .097, OAK)
				for choice in [1, 2]:
					var stock := Carving.new("net_share" + str(choice))
					for i in 10:
						var shade := "976033" if choice == 1 else "3e7571"
						stock.slab(Vector3(.34 * i - 1.53, 2.64, 0.), Vector3(.337, .084, 1.96), shade if i % 2 else IVORY, 0., .26)
					for i in 5:
						var v := Vector3(.56 * i - 1.12, 1.15, 0.)
						if choice == 1:
							_bowl(stock, v, true)
						else:
							stock.beam(v, v + Vector3.UP * .43, .178, IVORY, .178, 12)
							stock.beam(v + Vector3.UP * .19, v + Vector3.UP * .28, .183, BRASS, .183, 12)
					_stock[choice] = Salt.add(land, stock, at)


func _waterworks(land, c: Carving, key: String, at: Vector3) -> void:
	var green := "36665f"
	c.slab(Vector3.ZERO, Vector3(1.85, .24, 1.18), STONE[1])
	if key == "casement":
		c.slab(Vector3.UP * .49, Vector3(1.54, .78, .89), OAK)
		c.slab(Vector3.UP * .91, Vector3(1.38, .065, .74), IVORY)
		for x in [-.56, .56]:
			c.beam(Vector3(x, .99, -.4), Vector3(x, .99, .4), .079, ROPE)
			c.beam(Vector3(x, .27, .46), Vector3(x, .78, .46), .057, BRASS)
		c.beam(Vector3(0., .96, .43), Vector3(0., .96, -.24), .093, BRASS)
		for side in [-1., 1.]:
			c.beam(Vector3(0., .96, -.04), Vector3(side * .56, .96, -.31), .079, STONE[3] if side < 0. else "a95435")
	elif key == "valve":
		c.beam(Vector3(-1., .45, 0.), Vector3(1., .45, 0.), .31, green)
		c.beam(Vector3.UP * .48, Vector3.UP * 1.25, .18, BRASS)
		for i in 12:
			var a := TAU * i / 12.
			var b := TAU * (i + 1) / 12.
			var hub := Vector3.UP * 1.22
			var rim := hub + Vector3(cos(a), 0., sin(a)) * .62
			c.beam(rim, hub + Vector3(cos(b), 0., sin(b)) * .62, .066, "ac4931")
			if i % 3 == 0:
				c.beam(hub, rim, .045, BRASS)
	else:
		var side := 1 if key == "quaypump" else 2
		c.beam(Vector3(-.48, .09, 0.), Vector3(-.48, .35, 0.), .31, STONE[3])
		c.beam(Vector3(.37, .1, 0.), Vector3(.37, .54, 0.), .31, OAK, .39, 12)
		var pump := Carving.new(key)
		c.beam(Vector3(-.48, .32, 0.), Vector3(-.48, 1.97, 0.), .21, green, .15, 10)
		for y in [.39, 1.16, 1.84]:
			c.beam(Vector3(-.48, y, 0.), Vector3(-.48, y + .1, 0.), .24, BRASS)
		c.beam(Vector3(-.48, 1.34, 0.), Vector3(.37, 1.34, 0.), .105, green)
		c.beam(Vector3(.37, 1.43, 0.), Vector3(.37, 1.14, 0.), .115, BRASS)
		pump.beam(Vector3(-.48, 1.95, 0.), Vector3(-1.08, 1.68, 0.), .066, LACQUER)
		pump.beam(Vector3(-1.08, 1.68, 0.), Vector3(-1.37, .85, 0.), .079, OAK)
		pump.beam(Vector3(.37, 1.14, 0.), Vector3(.37, .56, 0.), .031, "8fdce4")
		pump.beam(Vector3(.37, .54, 0.), Vector3(.37, .56, 0.), .34, "6cb9c7", .34, 12)
		_pumps[side] = Salt.add(land, pump, at)
		_pumps[side].hide()
	Salt.add(land, c, at)


func _flat_station(land, c: Carving, key: String, at: Vector3) -> void:
	if key == "dryer":
		for x in [-1.44, 1.44]:
			c.beam(Vector3(x, -.18, 0.), Vector3(x, 2.4, 0.), .11, OAK)
			c.beam(Vector3(x, 2.28, 0.), Vector3(x, 2.45, 0.), .13, BRASS)
			c.slab(Vector3(x, .16, 0.), Vector3(.27, .27, 1.52), OAK)
		c.beam(Vector3(-1.6, 2.1, 0.), Vector3(1.6, 2.1, 0.), .084, OAK)
		for i in 4:
			var x := (i - 1.5) * .64
			c.slab(Vector3(x, 1.46, 0.), Vector3(.55, 1.42, .07), ["17626a", IVORY, "924629", LACQUER][i])
			c.slab(Vector3(x, .92, 0.), Vector3(.56, .09, .08), BRASS)
	else:
		for i in 6:
			c.slab(Vector3(0., .07, (i - 2.5) * .28), Vector3(1.89, .18, .265), OAK)
		for sign_x in [-1., 1.]:
			c.slab(Vector3(.55 * sign_x, .75, 0.), Vector3(.19, 1.18, .51), LACQUER)
			var hub := Vector3(.71 * sign_x, 1.16, 0.)
			for j in 8:
				var ray := Vector3.UP.rotated(Vector3.RIGHT, TAU * j / 8.)
				c.beam(hub, hub + ray * .59, .047, OAK)
				c.beam(hub + ray * .46, hub + ray.rotated(Vector3.RIGHT, PI / 4.) * .46, .051, BRASS)
			c.beam(hub, hub + Vector3.RIGHT * .12 * sign_x, .114, BRASS)
		for i in 9:
			var axle := Vector3(-.45 + .1 * i, 1.16, 0.)
			c.beam(axle, axle + Vector3.RIGHT * .098, .32, ROPE if i % 2 else "a17743", -1., 12)
	Salt.add(land, c, at)
	if key not in ["bow", "stern"]:
		return
	_moorings[key] = at + Vector3.UP * 1.16
	if _moorings.size() != 2 or is_instance_valid(_keel):
		return
	var center: Vector3 = (_moorings.bow + _moorings.stern) * .5
	center.z -= 1.75
	center.y = land.footing.height(center) + .91
	_keel = Salt.add(land, _rescue_boat(), center)
	_keel.hide()
	for end in _moorings:
		var line := Carving.new(end)
		line.rope(Vector3.ZERO, Vector3.FORWARD, .043, .039, ROPE)
		_tethers[end] = Salt.add(land, line, _moorings[end])
		_tethers[end].hide()


static func _rescue_boat() -> Carving:
	var c := Carving.new("Luce")
	var bands := ["513428", "773e25", "994b29", "bf753f", LACQUER, "19626d", BRASS]
	for i in 16:
		var a := i / 8. - 1.
		var b := (i + 1) / 8. - 1.
		for side in [-1., 1.]:
			for j in bands.size():
				var base := j / 7.
				var top := (j + 1) / 7.
				var p := _plank(a, base, side)
				var q := _plank(b, base, side)
				var r := _plank(b, top, side)
				var s := _plank(a, top, side)
				c.quad(p, q, r, s, bands[j])
				c.quad(s, r, q, p, OAK)
			c.beam(_plank(a, 1., side), _plank(b, 1., side), .061, ROPE)
		c.beam(_plank(a, 0., 0.), _plank(b, 0., 0.), .073, OAK)
	for x in [-1.5, 0., 1.5]:
		c.slab(Vector3(x, .14, 0.), Vector3(.39, .1, 1.73 - .21 * x * x), "b47943")
	return c


static func _plank(u: float, height: float, side: float) -> Vector3:
	return Vector3(3.3 * u, -.52 + height * .93 + .35 * pow(u, 4.), side * (1. - u * u) * sqrt(height))


func lift(state: Dictionary) -> void:
	if not is_instance_valid(_keel):
		return
	var load_pair := Vector2i(state.get("bow", -1), state.get("stern", -1))
	if load_pair == _lift_state:
		return
	var was_visible := _keel.visible
	_lift_state = load_pair
	if _roll and _roll.is_valid():
		_roll.kill()
	_keel.visible = not state.is_empty()
	for tether in _tethers.values():
		tether.visible = _keel.visible
	if not _keel.visible:
		return
	var limit := maxf(1., float(state.limit))
	var fraction := float(mini(load_pair.x, load_pair.y)) / limit
	var pose := Vector3(PI * (1. - fraction), 0., (load_pair.y - load_pair.x) * .052)
	if was_visible:
		_roll = _keel.create_tween().set_trans(Tween.TRANS_SINE).set_ease(Tween.EASE_IN_OUT)
		_roll.tween_method(_tilt, _keel.rotation, pose, .68)
	else:
		_tilt(pose)


func _tilt(pose: Vector3) -> void:
	_keel.rotation = pose
	for end in _tethers:
		var attachment := Vector3(-3.15 if end == "bow" else 3.15, .58, 0.)
		var span: Vector3 = _keel.transform * attachment - _moorings[end]
		var cable: MeshInstance3D = _tethers[end]
		cable.basis = Basis.looking_at(span).scaled_local(Vector3(1., 1., span.length()))
