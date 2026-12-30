extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const COPPER := "cb7941"
const SOOT := "2d2931"
const BRASS := "e5ab5c"
const HOT := "ffad39"
const WATER := "3dada7"
const SLATE := ["4c4750", "584f5f", "756e72", "61595f"]


static func _indicator(land, at: Vector3, thickness: float) -> MeshInstance3D:
	var rim := MeshInstance3D.new()
	var torus := TorusMesh.new()
	torus.inner_radius = 1. - thickness
	torus.outer_radius = 1.
	torus.rings = 64
	torus.ring_segments = 6
	rim.mesh = torus
	var surface := StandardMaterial3D.new()
	surface.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	rim.material_override = surface
	rim.visible = false
	rim.position = at + Vector3.UP * .14
	land._scenery(rim)
	return rim


static func bellows(land, state: Dictionary) -> void:
	if state.is_empty() or int(state.phase) > 4:
		for part in land.bellows:
			part.base.queue_free()
		land.bellows.clear()
		return
	if land.bellows.is_empty():
		for side in ["blue", "red"]:
			var at: Dictionary = state[side]
			var point := Vector3(at.x, 0., at.z)
			point.y = land.footing.height(point)
			var part := preload("res://wild_soundings.gd").plate(land, side == "red", false)
			part.base.position = point
			part.height = point.y
			part.base.scale = Vector3(state.radius, 1., state.radius)
			land.bellows.append(part)
	for i in 2:
		var item: Dictionary = land.bellows[i]
		var active := int(state.plate) == i + 1
		var down := int(state.phase) == 4 or (int(state.phase) == 3 and not active)
		item.base.position.y = item.height - (.09 if down else 0.)
		var color := Color("58ceff") if i == 0 else Color("ff543b")
		item.rim.albedo_color = Color("89e3a0") if down else (color if active else color.darkened(.54))


static func refresh(land, state: Dictionary) -> void:
	for ladder in land.cistern_ladders:
		if is_instance_valid(ladder):
			ladder.visible = state.get("ladder", false)
	if not is_instance_valid(land.drain_rim):
		return
	var cue: String = state.get("cue", "idle")
	var active := cue in ["drain", "vented"]
	land.drain_rim.visible = active
	land.drain_timer.visible = cue == "drain"
	if not active:
		return
	var radius := float(state.radius)
	var caught := cue == "vented" or bool(state.occupied)
	land.drain_rim.scale = Vector3(radius, 1., radius)
	land.drain_rim.material_override.albedo_color = Color("7effb9") if caught else Color("ffd465")
	if cue == "drain":
		var size := maxf(.05, radius * float(state.remaining) / maxf(.01, state.duration))
		land.drain_timer.scale = Vector3(size, 1., size)
		land.drain_timer.material_override.albedo_color = Color("bffff3") if caught else Color("fff2d2")


static func place(land, site: Dictionary) -> void:
	var key: String = site.id.trim_prefix("toll_pier_choir_")
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var c := Carving.new(site.id)
	match key:
		"test":
			at.z -= 1.64
			at.y = land.footing.height(at)
			_test_line(land, at, c)
		"grille_west", "grille_east":
			at.z -= 1.08
			for i in 5:
				c.slab(Vector3(.38 * (i - 2), .045, 0.), Vector3(.36, .14, 1.19), "734531" if i % 2 else "87553b")
			c.slab(Vector3(0., .64, 0.), Vector3(1.53, 1.09, .48), SOOT)
			for j in 6:
				c.slab(Vector3(0., .23 + j * .167, .26), Vector3(1.32, .071, .16), SLATE[2])
			for x in [-.7, .7]:
				c.beam(Vector3(x, .11, .26), Vector3(x, 1.27, .26), .067, COPPER)
			c.beam(Vector3(-.84, 1.25, .26), Vector3(.84, 1.25, .26), .074, BRASS)
			for x in [-.4, 0., .4]:
				var wick := Carving.new(key + str(x))
				wick.slab(Vector3(0., 0., .39), Vector3(.15, .025, .78), "f7edd1")
				wick.slab(Vector3(0., 0., .69), Vector3(.154, .029, .045), "b54723")
				land.duct_wicks.append(Salt.add(land, wick, at + Vector3(x, 1.24, .29)))
		"drain":
			c.beam(Vector3.DOWN * .32, Vector3.UP * .045, 1.8, SOOT, 1.8, 36)
			for i in 17:
				var x := (i - 8) * .19
				c.slab(Vector3(x, .071, 0.), Vector3(.086, .05, sqrt(2.85 - x * x) * 2.), COPPER)
			for i in 24:
				var a := TAU * i / 24.
				c.slab(Vector3(sin(a) * 1.74, .094, cos(a) * 1.74), Vector3(.41, .063, .129), BRASS, a)
			land.drain_rim = _indicator(land, at, .046)
			land.drain_timer = _indicator(land, at, .026)
		"cistern":
			at.z -= 1.3
			for x in [-.73, .73]:
				c.slab(Vector3(x, .58, 0.), Vector3(.24, 1.95, .45), SOOT)
			c.beam(Vector3(-1., 1.21, 0.), Vector3(1., 1.21, 0.), .29, COPPER, .29, 14)
			for i in 10:
				var x := (i - 5) * .118
				c.beam(Vector3(x, 1.21, 0.), Vector3(x + .098, 1.21, 0.), .34, BRASS, .34, 14)
			c.beam(Vector3(1., 1.21, 0.), Vector3(1., 1.87, 0.), .075, SOOT)
			c.beam(Vector3(1., 1.87, 0.), Vector3(1.41, 1.87, 0.), .11, BRASS)
		"hamper", "sled":
			at.z -= 1.3
			if key == "sled":
				for z in [-.59, .59]:
					c.slab(Vector3(0., .11, z), Vector3(3., .31, .15), SOOT)
					c.beam(Vector3(1.48, .12, z), Vector3(1.81, .51, z), .098, COPPER)
				c.slab(Vector3.UP * .29, Vector3(2.93, .16, 1.41), "85442b")
			for i in (3 if key == "sled" else 1):
				var pos := Vector3((i - 1) * .91, .37, 0.) if key == "sled" else Vector3.ZERO
				for j in 6:
					c.slab(pos + Vector3.UP * (.06 + j * .115), Vector3(.83, .104, .73), "ba8648" if j % 2 else "865332")
				c.slab(pos + Vector3.UP * .72, Vector3(.86, .087, .76), "ebd29e")
				for x in [-.25, .25]:
					c.slab(pos + Vector3(x, .4, 0.), Vector3(.058, .78, .78), SOOT)
		"hoist", "return":
			for x in [-1.42, 1.42]:
				for z in [-1., 1.]:
					c.beam(Vector3(x, -.38, z), Vector3(x, 4.03, z), .19, SOOT)
					for i in 5:
						c.beam(Vector3(x, i * .94, z), Vector3(x, i * .94 + .1, z), .22, COPPER)
			for i in 11:
				c.slab(Vector3((i - 5) * .29, .09, 0.), Vector3(.264, .18, 2.52), "804e35")
			for i in 7:
				c.slab(Vector3(0., 3.46, (i - 3) * .36), Vector3(3.26, .21, .34), SOOT)
			for i in 6:
				c.beam(Vector3((i - 2.5) * .47, .11, -1.), Vector3((i - 2.5) * .47, 3.46, -1.), .064, COPPER)
			c.beam(Vector3(0., 3.93, -.45), Vector3(0., 3.93, .45), .54, BRASS, .54, 16)
			c.beam(Vector3(0., 3.93, -.49), Vector3(0., 3.93, .49), .36, SOOT, .36, 16)
			c.beam(Vector3(.54, 3.93, .5), Vector3(.54, 1.74, .5), .038, COPPER)
			c.beam(Vector3(.54, 1.74, .5), Vector3(.54, 1.37, .5), .14, "d94328")
		"lamp", "shade", "flame", "sump":
			var tint := WATER if key == "sump" else HOT
			c.beam(Vector3.DOWN * .3, Vector3.UP * .7, .47, SOOT, .29)
			c.beam(Vector3.UP * .7, Vector3.UP * 1.06, .31, COPPER, .68, 13)
			c.beam(Vector3.UP * 1.06, Vector3.UP * 1.09, .61, tint, .61, 13)
			if key != "sump":
				for i in 7:
					var root := Vector3(.31 * cos(i), 1., .31 * sin(i))
					c.beam(root, root * .64 + Vector3.UP * (.78 + .15 * sin(i * 4.)), .137, HOT, .008)
				c.beam(Vector3.UP, Vector3.UP * 1.81, .26, "fced8d", .021)
			land.lamp(at.x, at.z, Color(tint), 2.7, 1.42)
		"east", "west", "rail":
			c.beam(Vector3.DOWN * .14, Vector3.UP * 1.21, .211, SOOT)
			var center := Vector3.UP * 1.25
			for i in 16:
				var a := i * TAU / 16.
				var b := a + TAU / 16.
				var u := center + Vector3(cos(a), sin(a), 0.) * .79
				var v := center + Vector3(cos(b), sin(b), 0.) * .79
				c.beam(u, v, .076, WATER if key == "west" else BRASS)
				if i % 4 == 0:
					c.beam(center, u, .055, COPPER)
			c.beam(center + Vector3.FORWARD * .28, center + Vector3.BACK * .28, .204, COPPER)
		"pipe", "bell":
			for i in 5:
				var x := (i - 2) * .49
				var h := 1.35 + (4 - i if key == "bell" else i) * .59
				var top := Vector3(x, h, 0.)
				c.beam(Vector3(x, -.25, 0.), top, .196, COPPER)
				c.beam(top, top + Vector3.UP * .25, .196, BRASS, .241)
				c.beam(top, top + Vector3.UP * .26, .13, SOOT, .185)
				c.slab(Vector3(x, h - .27, .188), Vector3(.19, .28, .045), HOT)
			c.slab(Vector3.UP * .21, Vector3(2.81, .44, .74), SOOT)
		"drum":
			c.beam(Vector3.DOWN * .1, Vector3.UP * 1.61, 1.31, "953a21", 1.31, 21)
			for h in [.14, 1.42]:
				c.beam(Vector3.UP * h, Vector3.UP * (h + .18), 1.38, BRASS, 1.38, 21)
			c.beam(Vector3.UP * 1.59, Vector3.UP * 1.64, 1.21, "ffbe6a", 1.21, 21)
			for i in 16:
				var a := i * TAU / 16.
				c.beam(Vector3(cos(a), .12, sin(a)) * 1.32, Vector3(cos(a + .18), 1.13, sin(a + .18)) * 1.32, .042, SOOT)
		"cart":
			at.z -= 1.5
			c.slab(Vector3.UP * .522, Vector3(2.52, .17, 1.34), "824432")
			for side in [-1., 1.]:
				for x in [-.81, .81]:
					c.beam(Vector3(x, .37, .65 * side), Vector3(x, .37, .86 * side), .39, SOOT, .39, 12)
					c.beam(Vector3(x, .37, .64 * side), Vector3(x, .37, .91 * side), .15, COPPER)
			var load_slates := Carving.new("roof_wagon_load")
			for i in 8:
				load_slates.slab(Vector3(sin(i) * .13, .69 + .126 * i, 0.), Vector3(1.97, .119, 1.28), SLATE[i % 4])
			land.slate_roofs[0] = Salt.add(land, load_slates, at)
			roof_choice(land, int(land._progress.get("choir_roof", 0)))
		_:
			return
	Salt.add(land, c, at)
	if key == "return":
		_bunkhouse(land, at + Vector3(8.2, 0., -6.8))
		_roof(land, 2, at + Vector3.UP * 4.54, 2.34, 2.16)
		roof_choice(land, int(land._progress.get("choir_roof", 0)))
	if key in ["cart", "sled"]:
		_ladder(land, at + Vector3(1.86, 0., .28), site.id)


static func _ladder(land, at: Vector3, id: String) -> void:
	var c := Carving.new(id + "_ladder")
	c.slab(Vector3(0., 3.19, -.61), Vector3(1.77, .23, .28), "74412a")
	for side in [-1., 1.]:
		var x: float = side * .69
		c.slab(Vector3(x, 1.55, -.61), Vector3(.19, 3.22, .2), "613a29")
		for y in [.27, 2.89]:
			c.slab(Vector3(x, y, -.61), Vector3(.23, .17, .24), SOOT)
		c.beam(Vector3(x, .04, -1.42), Vector3(x, 1.77, -.61), .09, "754934")
		c.beam(Vector3(x, 3.23, -.61), Vector3(x, 3.68, -.61), .078, SOOT)
		c.beam(Vector3(x, 3.51, -.61), Vector3(x, 3.75, -.61), .103, HOT)
	for x in [-.4, .4]:
		c.beam(Vector3(x, -.12, .45), Vector3(x, 3.34, -.42), .052, SOOT)
		c.beam(Vector3(x, 3.34, -.42), Vector3(x, 3.34, -.82), .09, COPPER)
		c.beam(Vector3(x, 3.34, -.82), Vector3(x, 3.06, -.82), .075, SOOT)
	for i in 10:
		var y := .23 + .32 * i
		var z := .42 - .25 * y
		c.slab(Vector3(0., y, z), Vector3(.96, .095, .16), BRASS if i % 3 == 0 else COPPER)
		for x in [-.4, .4]:
			c.beam(Vector3(x, y - .09, z), Vector3(x, y + .09, z), .083, SLATE[i % 4])
	var ladder := Salt.add(land, c, at)
	ladder.visible = false
	land.cistern_ladders.append(ladder)


static func _test_line(land, at: Vector3, rails) -> void:
	for i in range(-34, 35):
		rails.slab(Vector3(i, .045, 0.), Vector3(.26, .09, 1.97), "633e30" if i % 2 else "503730")
	for side in [-1., 1.]:
		rails.slab(Vector3(0., .114, .73 * side), Vector3(68., .105, .115), "918a80")
		rails.slab(Vector3(33.7 * side, .38, 0.), Vector3(.28, .68, 2.12), "713e24")
		rails.slab(Vector3(33.7 * side, .735, 0.), Vector3(.31, .075, 2.15), BRASS)
	var bed := Carving.new("test_wagon")
	bed.slab(Vector3.UP * .67, Vector3(2.54, .18, 1.44), "8a4e2f")
	for side in [-1., 1.]:
		for x in [-.8, .8]:
			bed.beam(Vector3(x, .49, .64 * side), Vector3(x, .49, .83 * side), .326, SOOT, .326, 16)
			bed.beam(Vector3(x, .49, .83 * side), Vector3(x, .49, .9 * side), .14, COPPER)
			bed.slab(Vector3(x, 1.09, .68 * side), Vector3(.091, .86, .09), BRASS)
		bed.slab(Vector3(0., 1.52, side * .68), Vector3(2.39, .092, .09), COPPER)
	for i in 5:
		bed.slab(Vector3(0., .82 + .13 * i, 0.), Vector3(2.18, .112, 1.2), SLATE[i % 4])
	land.test_wagon = Salt.add(land, bed, at)
	land.test_wagon.visible = false
	land.braking_strip = _paint(land, at, "faf3dd")
	land.retry_strip = _paint(land, at, "ffc438")


static func _paint(land, at: Vector3, color: String) -> MeshInstance3D:
	var paint := Carving.new(color)
	for side in [-1., 1.]:
		paint.slab(Vector3(.47 * side, .183, .82), Vector3(.06, .027, 4.47), color)
		paint.slab(Vector3(0., .18, .82 + 2.09 * side), Vector3(.89, .022, .29), color)
	var mark := Salt.add(land, paint, at)
	mark.visible = false
	return mark


static func roll(land, state: Dictionary, delta: float) -> void:
	var wagon: MeshInstance3D = land.test_wagon
	var phase := int(state.get("phase", 0))
	land.braking_strip.visible = phase in [1, 2, 3]
	land.retry_strip.visible = phase == 4
	if phase == 0:
		wagon.visible = false
		return
	var x := float(state.x)
	if not wagon.visible or land.still_apparatus or phase == 1:
		wagon.position.x = x
	else:
		wagon.position.x = lerpf(wagon.position.x, x, 1. - exp(-18. * delta))
	wagon.visible = true
	land.braking_strip.position.x = float(state.stop)
	land.braking_strip.scale.x = float(state.band) * 2.
	if phase == 4:
		land.retry_strip.position.x = float(state.reset)


static func roof_choice(land, side: int) -> void:
	for id in land.slate_roofs:
		var roof: MeshInstance3D = land.slate_roofs[id]
		if is_instance_valid(roof):
			roof.visible = id == side


static func _bunkhouse(land, at: Vector3) -> void:
	var c := Carving.new("pickers_hall")
	var wood := ["75452d", "895a3e", "683c2c", "885035"]
	for side in [-1., 1.]:
		for x in [-3.4, 0., 3.4]:
			c.slab(Vector3(x, -.57, side * 1.99), Vector3(.39, 5.14, .4), SOOT)
			c.slab(Vector3(x, -.12, side * 1.99), Vector3(.49, .23, .51), COPPER)
		c.beam(Vector3(0., -1.8, side * 2.), Vector3(side * 3.42, .23, side * 2.), .16, wood[2])
	c.slab(Vector3.ZERO, Vector3(7.9, .48, 4.89), SOOT)
	for j in 10:
		c.slab(Vector3(0., .37 + .265 * j, 0.), Vector3(6.94, .25, 3.83), wood[j % 4])
	for x in [-3.49, -1.2, 1.2, 3.49]:
		c.slab(Vector3(x, 1.57, 1.98), Vector3(.2, 2.99, .23), SOOT)
	for x in [-2.3, 2.3]:
		c.slab(Vector3(x, 1.56, 1.98), Vector3(1.46, 1.52, .18), SOOT)
		for i in 3:
			for j in 2:
				c.slab(Vector3(x + (i - 1) * .4, 1.27 + .58 * j, 2.08), Vector3(.34, .51, .05), "ffc278" if j else "d77839")
		c.slab(Vector3(x, .81, 2.14), Vector3(1.65, .14, .41), BRASS)
	c.slab(Vector3(0., 1.33, 1.99), Vector3(1.72, 2.24, .16), SOOT)
	for i in 6:
		c.slab(Vector3((i - 2.5) * .23, 1.28, 2.1), Vector3(.214, 2.05, .15), wood[(i + 1) % 4])
	for y in [.57, 1.95]:
		c.slab(Vector3(0., y, 2.21), Vector3(1.46, .09, .08), COPPER)
	c.slab(Vector3(0., 2.88, 0.), Vector3(7.37, .24, 4.27), SOOT)
	for i in 7:
		c.slab(Vector3(0., 3.07 + .26 * i, 0.), Vector3(6.94 - .93 * i, .254, 3.75), wood[(i + 2) % 4])
	for i in 12:
		c.slab(Vector3(0., .19 - .015 * i, 2.53 + .26 * i), Vector3(2.45, .13, .25), wood[i % 4])
	for side in [-1., 1.]:
		for z in [2.45, 3.9, 5.29]:
			var post := Vector3(1.23 * side, 0., z)
			c.beam(post + Vector3.DOWN * 1.9, post + Vector3.UP * 1.22, .087, SOOT)
			c.beam(post + Vector3.UP * 1.18, post + Vector3.UP * 1.28, .11, BRASS)
		for h in [.65, 1.11]:
			c.beam(Vector3(1.23 * side, h, 2.45), Vector3(1.23 * side, h - .12, 5.29), .058, wood[1])
		var post := Vector3(1.23 * side, 1.27, 5.29)
		c.beam(post, post + Vector3.UP * .47, .123, "ffd282", .11, 6)
		c.beam(post + Vector3.UP * .47, post + Vector3.UP * .68, .213, SOOT, .025)
		c.beam(Vector3(3.57 * side, -.7, 2.35), Vector3(3.57 * side, 1.4, 2.35), .13, wood[0])
		c.beam(Vector3(3.57 * side, 1.12, 2.35), Vector3(1.23 * side, 1.12, 2.35), .05, wood[1])
	Salt.add(land, c, at)
	_roof(land, 1, at + Vector3.UP * 2.94, 3.85, 2.51)


static func _roof(land, side: int, at: Vector3, half_width: float, depth: float) -> void:
	var frame := Carving.new("truss" + str(side))
	var slate := Carving.new("slate" + str(side))
	var ridge := half_width * .54
	for sign_x in [-1., 1.]:
		for i in 5:
			var z := depth * (i * .5 - 1.)
			frame.beam(Vector3(0., ridge, z), Vector3(half_width * sign_x, 0., z), .129, "713e24")
		frame.slab(Vector3(half_width * sign_x, 0., 0.), Vector3(.19, .18, depth * 2.1), COPPER)
		for row in 7:
			var x := half_width * (row + .5) / 7.
			var y := ridge - x * .54 + .15
			for col in 8:
				var z := (col - 3.5) * depth * .25
				var tint: String = ["405367", "566e83", "47586c", "607589"][(row * 7 + col * 3) % 4]
				slate.slab(Vector3(sign_x * x, y, z), Vector3(half_width * .162, .095, depth * .245), tint, 0., -sign_x * atan(.54))
			if row % 2 == 1:
				frame.slab(Vector3(sign_x * x, y - .14, 0.), Vector3(.12, .12, depth * 2.), "926047")
	frame.beam(Vector3(0., ridge, -depth), Vector3(0., ridge, depth), .143, SOOT)
	slate.beam(Vector3(0., ridge + .18, -depth), Vector3(0., ridge + .18, depth), .142, BRASS)
	Salt.add(land, frame, at)
	land.slate_roofs[side] = Salt.add(land, slate, at)
