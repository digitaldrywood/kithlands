extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const BARK := "493024"
const SOOT := "292529"
const BRICK := ["64322d", "88452f", "a85f39", "6d3e37"]
const LIME := "dbcfaa"
const COPPER := "c77e43"
const GLASS := ["31718a", "5bb4ad", "446ca4", "477282"]
const FOLIAGE := ["8d5a26", "a56d28", "625626", "874126", "8e7829"]
const EMBER := "ff7c28"


static func _storehouse(land, at: Vector3, dairy: bool) -> void:
	var c := Carving.new("slate_dairy" if dairy else "weigh_house")
	var roof := "465869" if dairy else "8e392a"
	var flag := "2a7369" if dairy else "bf7432"
	c.slab(Vector3(0., -.45, 0.), Vector3(6.21, 1.55, 4.46), "635b54")
	c.slab(Vector3(0., 1.52, 0.), Vector3(5.94, 2.54, 4.19), "cbad80")
	for i in 7:
		var x := float(i - 3) * .96
		c.slab(Vector3(x, 1.51, 2.12), Vector3(.13, 2.59, .11), BARK)
		c.slab(Vector3(x, 2.85, .04), Vector3(.18, .2, 5.7), BARK)
	for side in [-1., 1.]:
		var x: float = side * 1.91
		c.slab(Vector3(x, 1.61, 2.21), Vector3(1.42, 1.3, .09), BARK)
		for j in 3:
			c.slab(Vector3(x + (j - 1) * .39, 1.6, 2.27), Vector3(.31, 1.03, .06), "eba340")
		c.slab(Vector3(x, 1.66, 2.32), Vector3(1.48, .12, .11), BARK)
		for j in 5:
			c.slab(Vector3(side * (3. - .67 * j), 3.18 + .33 * j, 0.), Vector3(.92, .17, 5.48), roof, 0., -.46 * side)
		c.slab(Vector3(0., 3.58, 2.09 * side), Vector3(2.17, 1.66, .16), BARK)
		c.slab(Vector3(x, 3.43, 2.09 * side), Vector3(2.12, .89, .14), BARK, 0., -.45 * side)
	for i in 7:
		c.slab(Vector3(.21 * (i - 3), 1.35, 2.25), Vector3(.196, 2.23, .15), Salt.TIMBER)
	c.slab(Vector3(0., 2.61, 2.72), Vector3(2.84, .19, 1.41), flag)
	c.slab(Vector3(0., 4.71, 0.), Vector3(.37, .26, 5.63), BARK)
	c.slab(Vector3(1.65, 3.76, -.88), Vector3(.83, 2.71, .87), BRICK[0])
	c.slab(Vector3(1.65, 5.14, -.88), Vector3(.98, .22, 1.02), BRICK[3])
	for i in 5:
		var p := Vector3(3.58 + .68 * (i % 2), 0., 1.29 - .8 * floorf(i * .5))
		c.beam(p, p + Vector3.UP * .68, .33, Salt.TIMBER, .33, 9)
		for y in [.09,.54]:
			c.beam(p + Vector3.UP * y, p + Vector3.UP * (y + .07), .35, SOOT, .35, 9)
		c.beam(p + Vector3.UP * .68, p + Vector3.UP * .73, .28, LIME if dairy else COPPER)
	Salt.add(land, c, at)
	land.lamp(at.x, at.z + 2.86, Color(EMBER), 3., 1.83)


static func _tip_yard(land, at: Vector3) -> void:
	var c := Carving.new("yard_sidings")
	for i in 15:
		var z := -5.56 + i * .57
		c.slab(Vector3(0., .016, z), Vector3(2.38, .064, .24), BARK, c.rng.randf_range(-.026, .026))
	for sign_x in [-1., 1.]:
		var x: float = sign_x * .92
		c.slab(Vector3(x, .069, -1.57), Vector3(.12, .086, 8.63), SOOT)
		c.slab(Vector3(x, .118, -1.57), Vector3(.15, .03, 8.63), "927b66")
		for i in 5:
			var post := Vector3(sign_x * (2.54 + i * 2.66), 0., -5.73)
			c.slab(post + Vector3.UP * .66, Vector3(.24, 1.48, .24), BARK)
			c.slab(post + Vector3.UP * 1.31, Vector3(.26, .12, .26), COPPER)
			if i > 0:
				c.rope(post + Vector3.UP * 1.17, post + Vector3(-sign_x * 2.66, 1.17, 0.), .36, .044, "c3905f")
		var shed := Vector3(8.7 * sign_x, 0., -3.48)
		for dx in [-2., 2.]:
			for dz in [-1.13, 1.13]:
				var foot := shed + Vector3(dx, 0., dz)
				c.beam(foot, foot + Vector3.UP * 2.5, .15, BARK)
				c.beam(foot, foot + Vector3.UP * .38, .225, SOOT)
			c.slab(shed + Vector3(.63 * dx, 2.88, 0.), Vector3(2.82, .14, 3.58), "933f2a", 0., -.16 * dx)
			for dz in [-1.72, 0., 1.72]:
				c.slab(shed + Vector3(.63 * dx, 2.98, dz), Vector3(2.88, .12, .11), "b7663f", 0., -.16 * dx)
		c.slab(shed + Vector3(0., 3.37, 0.), Vector3(.22, .19, 3.68), BARK)
		for layer in 4:
			for k in (5 - layer):
				var root := shed + Vector3((k - 2. + .5 * layer) * .56, .26 + layer * .46, 0.)
				if sign_x < 0.:
					c.beam(root + Vector3.BACK, root + Vector3.FORWARD, .28, BARK, .25)
					c.beam(root + Vector3.BACK, root + 1.02 * Vector3.BACK, .224, "cc955a")
				else:
					c.crag(root, Vector3(.45, .46, .97), [SOOT, "392f33", "54464b"], 5)
		land.lamp(shed.x, shed.z + at.z + 1.35, Color(EMBER), 2.6, 1.72)
	Salt.add(land, c, at)


static func _pears(land) -> void:
	for row in 3:
		var anchor := Vector3(-12., 0., 1042. + 7. * row)
		var c := Carving.new("coal_pear_row" + str(row))
		for i in 6:
			var at := anchor + Vector3(-5.25 * i, 0., c.rng.randf_range(-.55, .55))
			var base := Vector3(at.x - anchor.x, land.footing.height(at) - .29, at.z - anchor.z)
			var joint := base + Vector3(c.rng.randf_range(-.26, .26), 1.24, .18)
			var head := joint + Vector3(.18, .74, -.23)
			c.beam(base, joint, .23, SOOT, .17)
			c.beam(joint, head, .19, BARK, .123)
			for k in 5:
				var a := TAU * k * .2 + i + row
				var ray := Vector3(cos(a), 0., sin(a))
				var tip := head + ray * c.rng.randf_range(.96, 1.62)
				var end := tip + Vector3.UP * c.rng.randf_range(.33, .98)
				c.beam(joint, tip, .113, SOOT, .073, 5)
				c.beam(tip, end, .075, BARK, .024, 5)
				if row == 2 and i % 2 == 1:
					continue
				c.crag(end - Vector3.UP * .31, Vector3(.88, .86, .83), FOLIAGE, 6, .43)
				if k % 2 == 0:
					c.beam(end, end - Vector3.UP * .62, .014, BARK)
					c.beam(end - Vector3.UP * .69, end - Vector3.UP * .49, .093, "e6bc52", .044, 6)
			c.crag(head + Vector3.UP * .68, Vector3(1.06, 1.05, .94), FOLIAGE, 6, .39)
		Salt.add(land, c, anchor)


static func _kiln(land) -> void:
	var at := Vector3(36., 0., 1047.)
	at.y = land.footing.height(at) - .15
	var c := Carving.new("amber_bottle")
	for i in 3:
		var center := Vector3(-4.6 * i, 0., i % 2 * 3.)
		var h := 5.8 if i == 0 else 3.88
		c.beam(center, center + Vector3.UP * 2., 2.07, BRICK[i], 2., 12)
		c.beam(center + Vector3.UP * 2., center + Vector3.UP * h, 2., BRICK[i + 1], .87, 12)
		c.beam(center + Vector3.UP * h, center + Vector3.UP * (h + 1.6), .87, BRICK[0], .78, 12)
		for y in [.53, 1.8, h, h + 1.42]:
			var p: Vector3 = center + Vector3.UP * y
			c.beam(p, p + Vector3.UP * .19, 2.11 if y < 2. else .95, SOOT, -1., 12)
		for side in [-1., 1.]:
			var mouth := center + Vector3(0., 1.05, 1.97 * side)
			c.arch(mouth, .61, .28, .48, BRICK)
			c.slab(mouth - Vector3.UP * .24, Vector3(1.17, 1.54, .21), SOOT)
			for j in 4:
				c.slab(mouth + Vector3(-.39 + .26 * j, -.32, .11 * side), Vector3(.102, 1., .058), EMBER)
	Salt.add(land, c, at)
	land.lamp(at.x, at.z - 2., Color(EMBER), 2.9, 1.3)


static func _wheel(c, p: Vector3) -> void:
	for i in 12:
		var a := TAU * i / 12.
		var b := TAU * (i + 1) / 12.
		var radial := p + Vector3(cos(a), sin(a), 0.) * .51
		c.beam(radial, p + Vector3(cos(b), sin(b), 0.) * .51, .054, SOOT, .054, 4)
		if i % 2 == 0:
			c.beam(radial, p, .033, COPPER, .036, 4)
	c.beam(p - Vector3.BACK * .12, p + Vector3.BACK * .12, .105, SOOT)


static func place(land, site: Dictionary) -> void:
	var key: String = site.id.trim_prefix("toll_pier_coal_")
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var c := Carving.new(site.id)
	if key == "leaf":
		land.picker_tree = at + Vector3(-1.95, 0., -1.67)
		_picker_tree(land, land.picker_tree)
	elif key == "roots":
		land.picker_brake = at + Vector3(1.46, 0., -.78)
		land.picker_brake.y = land.footing.height(land.picker_brake)
	if key == "flock_pail":
		_storehouse(land, at + Vector3(8., 0., 2.), true)
	elif key == "leat_stall":
		_storehouse(land, at + Vector3(-2., 0., -18.), false)
	if key in ["relief_roll", "relief_pot", "relief_reel", "relief_pear"]:
		_call_board(land, c, at, key)
		return
	if key in ["relief_north", "relief_south", "relief_apron", "relief_drop"]:
		_cradle(land, c, at, key)
		return
	if key.begins_with("yard_"):
		_hoist(land, c, at, key.trim_prefix("yard_"))
		return
	if key.begins_with("flock_"):
		_flock(land, c, at, key.trim_prefix("flock_"))
		return
	if key.begins_with("leat_"):
		land.station_meshes[site.id] = _leat(land, c, at, key.trim_prefix("leat_"))
		return
	match key:
		"tram", "home":
			if key == "home":
				_tip_yard(land, at)
				_pears(land)
				_kiln(land)
			for x in [-.89, .89]:
				_wheel(c, Vector3(x, .54, -.09))
				_wheel(c, Vector3(x, .54, -1.44))
			for i in 5:
				c.slab(Vector3(0., .64 + i * .18, -.76), Vector3(2.36 + .09 * i, .16, 1.14 + .07 * i), BARK if i % 2 else Salt.TIMBER)
			for i in 8:
				c.crag(Vector3((i % 4 - 1.5) * .56, 1.4, -.5 - floorf(i * .25) * .47), Vector3(.45, .31 + .11 * (i % 3), .43), [SOOT, "413834", "534039"], 5)
			for x in [-.95, .95]:
				c.slab(Vector3(x, 1.83, -1.53), Vector3(.1, 2.83, .17), SOOT)
			c.slab(Vector3(0., 2.84, -1.53), Vector3(2.42, .58, .14), "a14524")
			for x in [-.32, .32]:
				c.slab(Vector3(x, 2.84, -1.44), Vector3(.5, .23, .07), LIME)
		"vane":
			for i in 4:
				c.slab(Vector3(0., .12 + .24 * i, -.75), Vector3(1.99 - .22 * i, .21, 1.58 - .14 * i), BRICK[i])
			c.beam(Vector3(0., .94, -.75), Vector3(0., 4.46, -.75), .17, SOOT, .073, 9)
			c.beam(Vector3(-1.59, 3.31, -.75), Vector3(1.59, 3.31, -.75), .059, COPPER)
			var wind := -1. if site.get("west", false) else 1.
			var neck := Vector3(-.48 * wind, 4.68, -.75)
			c.beam(neck, Vector3(.66 * wind, 4.51, -.75), .29, COPPER, .118, 9)
			c.beam(neck, Vector3(-1.23 * wind, 4.83, -.75), .18, LIME, .015, 7)
			for side in [-1., 1.]:
				c.beam(Vector3(0., 4.65, -.75), Vector3(.33 * wind, 5.37, -.75 + .92 * side), .193, COPPER, .019, 6)
				c.beam(Vector3(.63 * wind, 4.51, -.75), Vector3(1.27 * wind, 4.56 + .31 * side, -.75), .095, COPPER, .024, 6)
		"pear", "bin", "leaf", "fork":
			for side in [-1., 1.]:
				c.slab(Vector3(.85 * side, .91, -.74), Vector3(.16, 1.82, .19), BARK)
			for y in [.67, 1.56]:
				c.slab(Vector3(0., y, -.75), Vector3(2.21, .12, .21), SOOT)
			if key in ["pear", "bin"]:
				c.slab(Vector3(0., 1.17, -.74), Vector3(1.52, .93, .051), LIME)
				for i in 11:
					c.slab(Vector3(-.64 + .119 * i, .98 + .065 * (i % 4), -.74), Vector3(.104, .149, .081), GLASS[i % 4])
			else:
				for i in 11:
					c.beam(Vector3(-.7 + i * .14, .33, -.43), Vector3(-.7 + i * .14, 1.54, -.72), .031, COPPER)
		"brazier", "roots", "kiln", "grub":
			for i in 5:
				var p := Vector3(0., i * .18, -.74)
				c.beam(p, p + Vector3.UP * .16, .69, BRICK[i % 4], .68, 10)
			c.beam(Vector3(0., .87, -.74), Vector3(0., 1., -.74), .79, SOOT, .83, 12)
			for i in 7:
				c.crag(Vector3(.53 * sin(i), 1., -.73 + .32 * cos(i)), Vector3(.22, .27 + .08 * (i % 4), .19), [SOOT, EMBER, COPPER], 5)
			if key in ["roots", "kiln"]:
				var fire := Carving.new(site.id + "_fire")
				for i in 15:
					var p := Vector3((i - 7) * .43, 0., -1.48)
					fire.beam(p, p + Vector3.UP * .24, .32, LIME, .27, 5)
					fire.beam(p + Vector3.UP * .19, p + Vector3(.14, .48 + .24 * (i % 3), 0.), .18, EMBER if i % 2 else "ffd571", .018, 5)
				_effect(land, fire, at, "coal_burn", 1 if key == "roots" else 2)
			if key == "brazier":
				land.lamp(at.x, at.z, Color(EMBER), 2.6, 1.37)
		_:
			return
	land.station_meshes[site.id] = Salt.add(land, c, at)


static func _picker_tree(land, root: Vector3) -> void:
	var tree := Carving.new("comb_pear")
	var fork := Vector3(-.76, 1.73, -.26)
	tree.beam(Vector3(-.52, -.38, -.36), fork, .41, SOOT, .29)
	tree.beam(fork, Vector3(.83, 1.82, .21), .27, BARK, .12)
	for i in 5:
		var angle := i * 1.22
		var tip := Vector3(-1.89 + cos(angle) * .82, 3.38 + .29 * (i % 3), -1.47 + sin(angle) * .71)
		tree.beam(fork, tip, .19, BARK, .071)
		tree.crag(tip, Vector3(.99, .87, .96), FOLIAGE, 7, .45)
		tree.beam(tip - Vector3.UP * .91, tip - Vector3.UP * .59, .11, "e6bc52", .04)
	Salt.add(land, tree, root)


static func signal_picker(land, point: Vector3, stage: int) -> void:
	var at: Vector3 = land.picker_tree + Vector3.UP * 2. if stage == 1 else land.picker_brake
	if not stage or at.distance_squared_to(point) > 38. * 38.:
		if land.picker:
			land.picker.rig.hide()
		return
	if not land.picker:
		land.picker = land.residents.resident("alden", at, 1, "Weaver", false)
		land.picker.prop.hide()
	var rig: Node3D = land.picker.rig
	rig.show()
	rig.position = at
	rig.rotation.y = 2.56 if stage == 1 else -2.4
	var clock := 0. if land.still_apparatus else Time.get_ticks_msec() * .001
	preload("res://pose.gd").pose(rig, clock, false, 0., false)
	if stage == 1:
		var arm: Node3D = land.picker.body.get_node("GloveR")
		arm.rotation.x = -2.45
		arm.rotation.z = .42 * sin(clock * 5.)


static func _call_board(land, c, at: Vector3, key: String) -> void:
	var width := .48 if key == "relief_pear" else .95
	var height := 2.13 if key == "relief_roll" else .74
	for side in [-1., 1.]:
		var base := Vector3(width * side, 0., -.73)
		c.beam(base, base + Vector3.UP * height, .11, BARK, .095, 6)
		c.beam(base + Vector3.UP * .63, base + Vector3.BACK * .45, .07, Salt.TIMBER)
	c.slab(Vector3(0., .74, -.68), Vector3(width * 2.4, .17, .91), Salt.TIMBER)
	match key:
		"relief_roll":
			c.slab(Vector3(0., 1.5, -.73), Vector3(1.84, 1.23, .16), SOOT)
			c.slab(Vector3(0., 2.14, -.73), Vector3(2.38, .16, .46), COPPER)
			for i in 8:
				var pin := Vector3(-.7 + .46 * (i % 4), 1.74 - .54 * floorf(i / 4.), -.62)
				c.slab(pin, Vector3(.35, .46, .045), LIME, .08 * (i % 3 - 1))
				c.slab(pin + Vector3(0., .17, .035), Vector3(.054, .054, .044), BRICK[1])
				for j in 3:
					c.slab(pin + Vector3(0., .05 - j * .086, .047), Vector3(.21 - .04 * (j % 2), .029, .015), BARK)
		"relief_pot":
			for i in 4:
				var foot := Vector3((i - 1.5) * .49, .83, -.69)
				var rim := foot + Vector3.UP * (.28 + .16 * (i % 2))
				c.beam(foot, rim, .14, BRICK[i], .205, 10)
				c.beam(rim, rim + Vector3.UP * .042, .215, COPPER, .215, 10)
				c.beam(rim + Vector3.UP * .042, rim + Vector3.UP * .05, .17, SOOT, .17, 10)
		"relief_reel":
			for z in [-1.03, -.34]:
				_wheel(c, Vector3(0., 1.39, z))
			for i in 7:
				var start := Vector3(0., 1.39, -.99 + i * .09)
				c.beam(start, start + Vector3.BACK * .081, .33, LIME, .33, 10)
		"relief_pear":
			for i in 3:
				var bud := Vector3((i - 1) * .28, .94, -.64)
				c.crag(bud, Vector3(.15, .15, .15), FOLIAGE, 7, .49)
				c.beam(bud, bud + Vector3(.058, .22, 0.), .024, BARK)
	Salt.add(land, c, at)


static func _cradle(land, c, at: Vector3, key: String) -> void:
	var north := key in ["relief_north", "relief_apron"]
	var paint := "438e8a" if north else "c16135"
	for z in [-.94, .94]:
		var foot := Vector3(0., 0., z)
		c.slab(foot + Vector3.UP * 1.72, Vector3(.24, 3.62, .25), BARK)
		c.slab(foot + Vector3.UP * .2, Vector3(.48, .53, .48), SOOT)
		c.slab(foot + Vector3.UP * 2.1, Vector3(.27, .52, .28), paint)
		for x in [-.72, .72]:
			c.beam(foot + Vector3.RIGHT * x, foot + Vector3.UP * 1.47, .082, Salt.TIMBER)
	c.slab(Vector3(0., 3.33, 0.), Vector3(.38, .24, 2.54), Salt.TIMBER)
	_wheel(c, Vector3(0., 1.46, 1.18))
	Salt.add(land, c, at)
	if key in ["relief_apron", "relief_drop"]:
		return
	var end_id := "toll_pier_coal_relief_" + ("apron" if north else "drop")
	for site in land._world.sites:
		if site.id != end_id:
			continue
		var end := Vector3(site.x, 0., site.z)
		end.y = land.footing.height(end)
		var span := end - at
		var line := Carving.new(key)
		var center := span * .5 + Vector3.UP * 2.97
		for z in [-.68, .68]:
			var start := Vector3(0., 3.42, z)
			line.rope(start, start + span, .45, .047, LIME)
			var hook: Vector3 = center + Vector3.BACK * z
			line.beam(hook - Vector3.RIGHT * .29, hook + Vector3.RIGHT * .29, .105, SOOT)
			for x in [-.83, .83]:
				var corner: Vector3 = hook + Vector3(x, -2.14, 0.)
				line.beam(corner, hook, .04, COPPER)
				line.beam(corner, corner + Vector3.UP * .8, .054, SOOT)
			for y in [-1.47, -1.94]:
				line.slab(hook + Vector3.UP * y, Vector3(1.76, .16, .09), paint)
		for i in 7:
			line.slab(center + Vector3((i - 3) * .26, -2.15, 0.), Vector3(.25, .15, 1.47), Salt.TIMBER)
		_effect(land, line, at, "coal_cradle", 1 if north else 2)
		return


static func _effect(land, shape, at: Vector3, channel: String, choice: int) -> void:
	var mesh := Salt.add(land, shape, at)
	mesh.visible = false
	var effects: Array = land.get_meta("leat_effects", [])
	effects.append([mesh, channel, choice])
	land.set_meta("leat_effects", effects)


static func _relief_car(land) -> MeshInstance3D:
	var c := Carving.new("orchard_relief")
	for row in 7:
		c.slab(Vector3((row - 3) * .29, .67, 0.), Vector3(.28, .12, 1.2), Salt.TIMBER if row % 2 else BARK)
	for side in [-1., 1.]:
		c.beam(Vector3(.68 * side, .55, -.81), Vector3(.68 * side, .55, .81), .074, SOOT)
		for end in [-1., 1.]:
			c.slab(Vector3(.91 * end, 1., .54 * side), Vector3(.085, .85, .09), COPPER)
		for y in [.85, 1.14]:
			c.slab(Vector3(0., y, .55 * side), Vector3(1.98, .21, .052), "256f70")
		c.slab(Vector3(.97 * side, 1., 0.), Vector3(.08, .46, 1.06), BARK)
		c.slab(Vector3(-.42, 1.32, .26 * side), Vector3(.8, .09, .42), LIME)
		c.rope(Vector3(-.92, 1.39, .45 * side), Vector3(.91, 1.39, .45 * side), .11, .028, LIME)
	c.slab(Vector3(-.42, 1.02, 0.), Vector3(.86, .56, .9), BARK)
	c.beam(Vector3(.74, .68, -.41), Vector3(.74, 1.95, -.41), .044, SOOT)
	c.beam(Vector3(.74, 1.55, -.41), Vector3(.74, 1.86, -.41), .129, "ffdb72", .129, 6)
	c.beam(Vector3(.74, 1.86, -.41), Vector3(.74, 1.98, -.41), .19, COPPER, .05)
	var body := Salt.add(land, c, Vector3.ZERO)
	body.hide()
	var wheel := Carving.new("relief_wheel")
	_wheel(wheel, Vector3.ZERO)
	var rim := wheel.finish()
	for side in [-1., 1.]:
		for axle in [-.68, .68]:
			var tire := MeshInstance3D.new()
			tire.mesh = rim
			tire.material_override = land.materials.Craft
			tire.position = Vector3(axle, .55, .7 * side)
			body.add_child(tire)
	return body


static func escort(land, state: Dictionary, delta: float) -> void:
	if not is_instance_valid(land.relief_car):
		if state.is_empty():
			return
		land.relief_car = _relief_car(land)
	var car: MeshInstance3D = land.relief_car
	if state.is_empty():
		car.hide()
		return
	var target := Vector3(state.x, 0., state.z)
	var offset := target - car.position
	offset.y = 0.
	if not car.visible or offset.length_squared() > 36.:
		car.position = target
		car.show()
	elif offset.length_squared() > .0001:
		var step := offset * (1. if land.still_apparatus else 1. - exp(-14. * delta))
		car.position += step
		car.rotation.y = lerp_angle(car.rotation.y, atan2(-offset.z, offset.x), 1. - exp(-9. * delta))
		if not land.still_apparatus:
			for wheel in car.get_children():
				wheel.rotate_z(-step.length() / .55)
	car.position.y = land.footing.height(car.position)


static func _shift_bells(land, stops: Array) -> void:
	if stops == land.get_meta("shift_stops", []):
		return
	land.set_meta("shift_stops", stops)
	var bells: Dictionary = land.get_meta("shift_bells", {})
	for id in bells:
		if is_instance_valid(bells[id]):
			bells[id].visible = id in stops
	for id in stops:
		if is_instance_valid(bells.get(id)):
			continue
		for site in land._world.sites:
			if site.id != id:
				continue
			var offset := Vector3(2.9, 0., 1.97) if id == "toll_pier_sow_door" else Vector3(1.85, 0., .55)
			var at := Vector3(site.x, 0., site.z) + offset
			at.y = land.footing.height(at)
			var c := Carving.new("shift_bell")
			for side in [-1., 1.]:
				var post := Vector3(.51 * side, 0., 0.)
				c.beam(post - Vector3.UP * .25, post + Vector3.UP * 2.65, .115, BARK, .085)
				for y in [.44, 1.96, 2.08]:
					c.beam(post + Vector3.UP * y, post + Vector3.UP * (y + .095), .128, "43b8ac")
				c.slab(Vector3(.34 * side, 2.74, 0.), Vector3(.84, .09, .94), "285860", 0., -side * .38)
			c.slab(Vector3(0., 2.49, 0.), Vector3(1.46, .16, .23), BARK)
			c.beam(Vector3.UP * 2.45, Vector3.UP * 2.22, .074, SOOT)
			c.beam(Vector3.UP * 2.28, Vector3.UP * 2.1, .11, "f3c467", .23, 12)
			c.beam(Vector3.UP * 2.1, Vector3.UP * 1.77, .23, COPPER, .31, 12)
			c.beam(Vector3.UP * 1.77, Vector3.UP * 1.67, .31, "f3c467", .41, 12)
			c.beam(Vector3.UP * 1.7, Vector3.UP * .86, .027, LIME)
			c.beam(Vector3.UP * 1.04, Vector3.UP * .84, .075, COPPER, .11)
			bells[id] = Salt.add(land, c, at)
			land.set_meta("shift_bells", bells)
			break


static func _ember_cloth(land, state: Dictionary) -> void:
	var old: MeshInstance3D = land.ember_cloth
	if state.is_empty() or state.get("radius", 0.) <= 0.:
		if is_instance_valid(old):
			old.hide()
			old.queue_free()
			land.ember_cloth = null
		return
	var spent := bool(state.get("spent", false))
	var limit := maxf(1., float(state.get("limit", 1)))
	var left := 0. if spent else clampf(float(state.get("remaining", limit)) / limit, 0., 1.)
	var wide := bool(state.get("wide", false))
	var shape := Vector4(state.x, state.z, state.radius, float(int(spent) + 2 * int(wide)))
	if is_instance_valid(old):
		if old.get_meta("weave") == shape:
			if old.get_meta("left") != left:
				old.set_meta("left", left)
				old.get_child(0).material_override.set_shader_parameter("remaining", left)
			return
		old.hide()
		old.queue_free()
	var at := Vector3(state.x, 0., state.z)
	at.y = land.footing.height(at)
	var radius := float(state.radius)
	var canvas := Carving.new("ember_cloth")
	var hem := Carving.new("ember_hem")
	var pegs := 8 if wide else 4
	var steps := pegs * 8
	var last := Vector3.ZERO
	var last_top := Vector3.ZERO
	var dye := "2d4150" if wide else "186c66"
	for i in steps + 1:
		var angle := TAU * i / steps
		var outward := Vector3(cos(angle), 0., sin(angle))
		var edge := outward * radius
		edge.y = land.footing.height(at + edge) - at.y + .067
		var drop := sin(PI * float(i % 8) / 8.)
		var top := edge + Vector3.UP * (.48 - .29 * drop if not spent else .18 * (1. - drop))
		if i > 0 and (not spent or i % 8 in [0, 1, 2, 7]):
			hem.beam(last, edge, .046, "79f7dd" if not spent else "ba683c", .046, 5)
			if i % 8 in [0, 1, 2, 7]:
				var color := SOOT if spent else LIME if i % 8 in [2, 7] else dye
				canvas.quad(last, last_top, top, edge, color)
				canvas.quad(edge, top, last_top, last, color)
		if i % 8 == 0 and i < steps:
			var foot := edge + outward * .065
			var cap := foot + Vector3.UP * (.23 if spent else .59)
			canvas.beam(foot - Vector3.UP * .22, cap, .057, BARK)
			canvas.beam(cap, cap + Vector3.UP * .061, .084, COPPER)
			if not spent:
				var inward := edge - outward * .46
				for side in [-1., 1.]:
					hem.beam(inward, edge + outward.cross(Vector3.UP) * side * .23, .035, "fff1b8")
		last = edge
		last_top = top
	var frame := Salt.add(land, canvas, at)
	frame.set_meta("weave", shape)
	frame.set_meta("left", left)
	frame.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var rim := MeshInstance3D.new()
	rim.mesh = hem.finish()
	rim.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var thread := ShaderMaterial.new()
	thread.shader = preload("res://ember_hem.gdshader")
	thread.set_shader_parameter("remaining", left)
	rim.material_override = thread
	frame.add_child(rim)
	land.ember_cloth = frame


static func refresh(land, data: Dictionary) -> void:
	if data.has("ember_cloth") or is_instance_valid(land.ember_cloth):
		_ember_cloth(land, data.get("ember_cloth", {}))
	_shift_bells(land, data.get("shift_line", []))
	var effects: Array = land.get_meta("leat_effects", [])
	for i in range(effects.size() - 1, -1, -1):
		var row: Array = effects[i]
		if not is_instance_valid(row[0]):
			effects.remove_at(i)
			continue
		row[0].visible = int(data.get(row[1], 0)) == row[2]


static func _leat(land, c, at: Vector3, key: String) -> MeshInstance3D:
	var axis := Vector3(0., 0., -.8)
	match key:
		"feed":
			for x in [-1., 1.]:
				c.beam(Vector3(x, 0., -1.), Vector3(0., 3.9, -1.), .24, SOOT, .18)
			c.slab(Vector3(0., 3.82, -1.), Vector3(6.15, .46, .44), BARK, 0.)
			for x in [-2.7, 2.7]:
				var foot := Vector3(x, 0., -1.)
				c.beam(foot, foot + Vector3.UP * 3., .69, COPPER, .67, 10)
				c.beam(foot + Vector3.UP * 3., foot + Vector3.UP * 4.2, .13, SOOT)
				for y in 4:
					c.beam(foot + Vector3.UP * .76 * y, foot + Vector3.UP * (.76 * y + .12), .74, SOOT)
			_sight_glass(land, c, at)
		"gate":
			for side in [-1., 1.]:
				var foot := Vector3(1.1 * side, 0., -.86)
				c.slab(foot + Vector3.UP, Vector3(1.94, 2., .45), BRICK[1])
				c.arch(foot + Vector3.UP, .63, .28, .61, BRICK)
				c.slab(foot + Vector3.UP * .71, Vector3(.97, 1.36, .55), SOOT)
				_wheel(c, foot + Vector3(0., 2.23, .12))
				var water := Carving.new("water" + str(side))
				for k in 9:
					var origin := foot + Vector3((k - 4) * .09, 1.1, .31)
					var end := foot + Vector3((k - 4) * .126, .12, 1.57)
					water.beam(origin, end, .071, GLASS[k % 4])
					water.beam(end, end + Vector3(.68 * side, -.06, .47), .09, "a2e1d3")
				_effect(land, water, at, "coal_water", 1 if side < 0 else 2)
		"scale":
			c.beam(axis, axis + Vector3.UP * 2.1, .091, SOOT)
			c.beam(Vector3(-.93, 1.93, -.8), Vector3(.93, 2.15, -.8), .059, COPPER)
			for x in [-.81, .81]:
				var pan := Vector3(x, 1.03 + x * .132, -.8)
				for side in [-.33, .33]:
					c.beam(pan + Vector3(side, 0., 0.), pan + Vector3.UP, .018, COPPER)
				c.beam(pan, pan + Vector3.UP * .092, .29, COPPER, .38, 10)
				c.crag(pan + Vector3.UP * .08, Vector3(.21, .34, .21), [LIME, "ccb881"])
		"stall":
			for x in [-1.23, 1.23]:
				c.slab(Vector3(x, 1.16, -.97), Vector3(.18, 2.33, .18), BARK)
			c.slab(axis + Vector3.UP, Vector3(2.84, .24, 1.17), BARK)
			for i in 11:
				var p := Vector3((i - 5) * .264, 2.37, -.93)
				c.slab(p, Vector3(.265, .153, 1.97), LIME if i % 2 else "507366", 0., .21)
			for i in 3:
				c.beam(Vector3(i - 1., 1.11, -.84), Vector3(i - 1., 1.42, -.84), .29, COPPER, .21)
		"brush", "hedge":
			for i in 19:
				var p := Vector3((i - 9) * .137, 0., -.75)
				c.beam(p, p + Vector3(.47, 1.3 + .33 * (i % 2), -.21), .077, FOLIAGE[i % 5], .044)
				c.beam(p, p + Vector3(-.59, 1.45, .13), .059, SOOT, .032)
		"pick", "rod":
			for x in [-.95, .95]:
				c.slab(Vector3(x, .81, -.87), Vector3(.24, 1.68, .22), BARK)
			c.slab(axis + Vector3.UP * 1.13, Vector3(2.39, .21, .26), BARK)
			for x in [-.49, .49]:
				c.beam(Vector3(x, .06, -.46), Vector3(x, 1.93, -.69), .067, COPPER)
				c.slab(Vector3(x, 1.85, -.69), Vector3(.69, .39 if x > 0 else .12, .13), SOOT)
		_:
			for z in [-1.42, -.39]:
				c.slab(Vector3(0., .42, z), Vector3(2.44, .94, .22), BRICK[2])
			for x in [-1.09, 1.09]:
				c.slab(Vector3(x, .42, -.92), Vector3(.24, .94, 1.05), BRICK[0])
			for i in 9:
				c.beam(Vector3((i - 4) * .21, .89, -1.32), Vector3((i - 4) * .21, .89, -.43), .057, SOOT)
			c.crag(axis + Vector3.UP * .71, Vector3(.66, .62, .59), [LIME, BRICK[3]])
	return Salt.add(land, c, at)


static func _sight_glass(land, c, at: Vector3) -> void:
	const BASE := .94
	const STEP := .27
	var axis := Vector3(0., BASE, -.34)
	c.slab(axis + Vector3.UP * (4. * STEP), Vector3(.36, STEP * 8., .36), "1c292f")
	for y in [0., 8. * STEP]:
		c.slab(axis + Vector3.UP * y, Vector3(.56, .09, .56), COPPER)
	for i in range(1, 9):
		var line := axis + Vector3.UP * (STEP * i)
		c.slab(line, Vector3(.74 if i == 5 else .52, .06 if i == 5 else .025, .52), LIME if i == 5 else COPPER)
		var water := Carving.new("pump_water_" + str(i))
		for row in i:
			var center := axis + Vector3.UP * (STEP * (row + .5))
			water.slab(center, Vector3(.42, STEP - .035, .42), "85f4ed" if row == i - 1 else "299ec0")
		_effect(land, water, at, "coal_level", i)


static func _kid(land, at: Vector3, stage: int) -> void:
	var c := Carving.new("Pip")
	var lying := stage == 2
	var hip := Vector3(-.24, .34 if lying else .63, 0.)
	var chest := hip + Vector3(.51, .024, 0.)
	var poll := chest + Vector3(.13, .27 if lying else .37, .064)
	var muzzle := poll + Vector3(.19, -.115, .077)
	c.beam(hip, chest, .237, LIME, .211, 11)
	c.beam(hip - Vector3.RIGHT * .123, hip, .135, LIME, .237, 11)
	c.beam(hip - Vector3.RIGHT * .1, hip + Vector3(-.232, .18, 0.), .057, "eddfad", .043)
	c.beam(chest, poll, .183, "c8ab82", .119, 10)
	c.beam(chest.lerp(poll, .44), chest.lerp(poll, .61), .17, "bf3323", .16, 11)
	c.beam(poll, muzzle, .149, LIME, .093, 10)
	c.beam(muzzle, muzzle + Vector3(.045, 0., .014), .081, SOOT, .069, 9)
	for side in [-1., 1.]:
		var side_head := poll + Vector3(.013, .082, .074 * side)
		c.beam(side_head, side_head + Vector3(-.074, .182, .018 * side), .052, "704c37", .008)
		c.beam(side_head, side_head + Vector3(-.156, -.081, .162 * side), .061, BARK, .025)
		var eye := poll + Vector3(.073, .006, .025 + .119 * side)
		c.beam(eye, eye + Vector3(.019, 0., .016 * side), .026, SOOT)
		for forward in [false, true]:
			var upper := (chest if forward else hip) + Vector3(0., -.065, side * .129)
			var joint := upper + Vector3(.084 if forward else -.092, -.169 if lying else -.257, 0.)
			var foot := Vector3(upper.x + (.182 if lying else .031 * side), .083, side * .153)
			c.beam(upper, joint, .091 if forward else .117, "dfbd91", .055)
			c.beam(joint, foot, .055, BARK, .04)
			c.beam(foot, foot + Vector3(.023, -.073, 0.), .043, SOOT, .054)
	_effect(land, c, at, "coal_kid", stage)


static func _flock(land, c, at: Vector3, key: String) -> void:
	match key:
		"low", "milk", "high", "gate", "lure":
			for x in [-1.12, 1.12]:
				c.beam(Vector3(x, 0., -.76), Vector3(x, 1.88, -.76), .133, BARK, .104)
			for i in 3:
				c.slab(Vector3(0., .39 + .47 * i, -.73), Vector3(2.36, .163, .1), Salt.TIMBER)
			c.slab(Vector3(0., .86, -.82), Vector3(2.22, .144, .101), BARK, 0., .434)
			var wool: String = {"high":"edc44b", "milk":"468ec6", "low":"b72824"}.get(key, LIME)
			for i in 4:
				c.slab(Vector3(.42 + i * .088, 1.126, -.63), Vector3(.071, .589 + .083 * (i % 3), .071), wool, 0., -.089)
		"rock", "den":
			for side in [-1., 1.]:
				c.crag(Vector3(side * 1.26, -.26, -1.35), Vector3(.73, 2.37, 1.), Salt.STONE)
			c.slab(Vector3(0., 1.83, -1.4), Vector3(3.79, .34, 1.88), "526169", .05, -.12)
			if key == "rock":
				_kid(land, at + Vector3(0., 0., -.84), 0)
		"hutch":
			for x in [-.94, .94]:
				c.slab(Vector3(x, .69, -1.27), Vector3(.17, 1.48, 1.65), BARK)
				c.slab(Vector3(x * .67, 1.47, -1.29), Vector3(1.51, .17, 2.08), "ae7843", 0., -.31 * signf(x))
			c.slab(Vector3(0., .093, -1.1), Vector3(1.84, .189, 1.66), "ad8244")
			_kid(land, at + Vector3(1.43, 0., -.41), 1)
			_kid(land, at + Vector3(0., .2, -.57), 2)
		"pail", "pack":
			for side in [-.52, .52]:
				var foot := Vector3(side, 0., -.8)
				c.beam(foot, foot + Vector3.UP * .773, .289, BARK, .36, 12)
				c.beam(foot + Vector3.UP * .66, foot + Vector3.UP * .74, .37, COPPER, .37, 12)
				if key == "pail":
					c.beam(foot + Vector3.UP * .77, foot + Vector3.UP * .78, .312, LIME)
				else:
					c.crag(foot + Vector3.UP * .707, Vector3(.29, .34, .34), [LIME, "b75137"])
		_:
			c.crag(Vector3(0., -.09, -.91), Vector3(.74, .96, .67), [BARK, "835e4a", "af8b67"])
			for side in [-.21, .21]:
				c.slab(Vector3(side, .87, -.91), Vector3(.27, .14, .56), LIME if key == "brine" else SOOT)
	Salt.add(land, c, at)


static func _hoist(land, c, at: Vector3, key: String) -> void:
	match key:
		"kiln", "ballast", "drum":
			for x in [-1.58, 1.58]:
				var foot := Vector3(x, 0., -1.26)
				c.beam(foot, foot + Vector3.UP * 5.32, .36, BARK, .22, 6)
				for i in 5:
					var collar := foot + Vector3.UP * 1.26 * i
					c.beam(collar, collar + Vector3.UP * .23, .388 - .032 * i, SOOT, -1., 7)
				c.beam(foot + Vector3.UP * 3.54, Vector3(0., 5.18, -1.26), .16, COPPER)
			c.slab(Vector3(0., 5.31, -1.26), Vector3(4.38, .39, .46), BARK)
			_wheel(c, Vector3(0., 5.36, -.91))
			for x in [-.47, .47]:
				c.beam(Vector3(x, 2.21, -.91), Vector3(x, 5.36, -.91), .05, LIME)
			c.slab(Vector3(0., 2.16, -.91), Vector3(1.98, .196, 1.55), SOOT)
			c.slab(Vector3(0., .74, -.91), Vector3(1.98, .196, 1.55), SOOT)
			for x in [-.89, .89]:
				c.slab(Vector3(x, 1.45, -.33), Vector3(.17, 1.59, .17), COPPER)
			if key == "kiln":
				c.beam(Vector3(0., .79, -.91), Vector3(0., 2.11, -.91), .76, BRICK[1], .634, 12)
				c.arch(Vector3(0., 1.25, -.31), .39, .19, .22, BRICK)
				c.slab(Vector3(0., 1.137, -.214), Vector3(.62, .46, .12), EMBER)
			else:
				for i in 4:
					c.slab(Vector3(0., .974 + .32 * i, -.91), Vector3(1.57, .28, 1.17), BRICK[i] if key == "ballast" else COPPER)
		"glaze", "lamp", "rope":
			for x in [-.81, .81]:
				c.beam(Vector3(x, 0., -.88), Vector3(x, 2.43, -.88), .133, SOOT)
			c.slab(Vector3(0., 2.26, -.88), Vector3(1.83, .243, .31), COPPER)
			if key == "rope":
				for x in [-.4, .4]:
					_wheel(c, Vector3(x, 2.37, -.57))
					c.beam(Vector3(x, 2.36, -.45), Vector3(x, .85, -.45), .045, LIME)
					c.slab(Vector3(x, .86, -.45), Vector3(.46, .14, .18), BARK)
			else:
				for i in 5:
					c.slab(Vector3((i - 2) * .29, 1.47, -.85), Vector3(.264, 1.24, .14), GLASS[i % 4])
				if key == "lamp":
					c.beam(Vector3(0., 2.47, -.87), Vector3(0., 3.13, -.87), .24, "ffcb68", .25)
					c.beam(Vector3(0., 3.13, -.87), Vector3(0., 3.46, -.87), .37, SOOT, .04)
					land.lamp(at.x, at.z - .87, Color("ffcb68"), 3.2, 2.81)
		"rinse", "silver":
			for i in 5:
				var base := Vector3(0., .207 * i, -.77)
				c.beam(base, base + Vector3.UP * .226, .66, SOOT if i % 2 == 0 else COPPER, .676, 12)
			c.beam(Vector3(0., 1.04, -.77), Vector3(0., 1.064, -.77), .612, "779c89" if key == "rinse" else "b4d7e3", .615, 12)
		_:
			for side in [-.94, .94]:
				c.slab(Vector3(side, .475, -.85), Vector3(.231, .95, 1.04), BARK)
			c.slab(Vector3(0., .965, -.83), Vector3(2.27, .189, 1.13), BARK)
			if key in ["pawl", "wreck", "fitter"]:
				_wheel(c, Vector3(0., 1.67, -.72))
				c.slab(Vector3(0., 1.39, -.91), Vector3(.31, .69, .18), SOOT)
			else:
				for i in 4:
					var p := Vector3((i - 1.5) * .47, 1.04, -.83)
					var color: String = GLASS[i] if key == "brace" else COPPER
					c.beam(p, p + Vector3.UP * .44, .163, color, .132, 8)
					c.beam(p + Vector3.UP * .44, p + Vector3.UP * .59, .081, color, .08)
	Salt.add(land, c, at)
