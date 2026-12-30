extends RefCounted


static func place(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	if site.id in ["toll_pier_load_rig", "toll_pier_load_west"]:
		at += Vector3(1.64, 0., -.43)
	at.y = land.footing.height(at)
	var shape := MeshInstance3D.new()
	shape.mesh = carve(site.id)
	shape.position = at
	shape.material_override = land.materials.Craft
	shape.visibility_range_end = 42.
	if site.id == "toll_pier_load_rig":
		var scarf := preload("res://wild_carving.gd").new("Joss")
		scarf.slab(Vector3(1.29, 1.53, -.3), Vector3(.22,.15,.16), "ee412a", .24)
		for i in 2:
			var end := Vector3(1.39 + .16 * i, .91 + .19 * i, -.19)
			scarf.beam(Vector3(1.29, 1.54, -.3), end, .081, "cc2523", .05, 5)
		land.rig_scarf = MeshInstance3D.new()
		land.rig_scarf.mesh = scarf.finish()
		land.rig_scarf.material_override = shape.material_override
		land.rig_scarf.visibility_range_end = 35.
		land.rig_scarf.hide()
		shape.add_child(land.rig_scarf)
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
		"east", "west":
			var base := Vector3(0., .65, -.64)
			var trim := "ffda81"
			var copper := "824126"
			c.beam(base, base + Vector3.UP * .25, .47, iron, .27, 8)
			c.beam(base + Vector3.UP * .25, base + Vector3.UP * .69, .16, brass, .2, 8)
			var sill := base + Vector3.UP * .69
			c.beam(sill, sill + Vector3.UP * .14, .29, brass, .49, 8)
			var panes := sill + Vector3.UP * .14
			var roof := panes + Vector3.UP * .79
			c.beam(panes, roof, .36, "ffdc8d", .42, 8)
			for i in 8:
				var spoke := Vector3(cos(i * PI / 4.), 0., sin(i * PI / 4.))
				c.beam(panes + spoke * .37, roof + spoke * .43, .037, copper, .045, 4)
			c.beam(roof, roof + Vector3.UP * .09, .56, trim, .56, 8)
			c.beam(roof + Vector3.UP * .09, roof + Vector3.UP * .43, .59, copper, .12, 8)
			c.beam(roof + Vector3.UP * .43, roof + Vector3.UP * .64, .12, brass, .065, 8)
			for side in [-1., 1.]:
				c.beam(base + Vector3.RIGHT * side * .85, sill, .047, brass, .047, 5)
		"rig":
			c.slab(Vector3(0., 2.81, -.64), Vector3(2.46,.18,.23), wood)
			for side in [-1., 1.]:
				var post := Vector3(.86 * side, 0., -.64)
				c.beam(post, post + Vector3.UP * 2.92, .117, wood)
				c.beam(post + Vector3.UP * 2.13, Vector3(.31 * side, 2.8, -.64), .086, wood)
				c.beam(post + Vector3.UP * 2.53, post + Vector3.UP * 2.73, .135, iron)
				var seat := Vector3(.34 * side, 1.04, -.51)
				c.slab(seat, Vector3(.55, .11, .64), "c49054")
				for edge in [-1., 1.]:
					var anchor := seat + Vector3(.24 * edge, 0., 0.)
					c.beam(anchor, anchor + Vector3.UP * .39, .032, brass)
					c.beam(anchor + Vector3.UP * .39, seat + Vector3.UP * 1.37, .023, "dfba7b")
				c.beam(seat + Vector3.UP * 1.37, seat + Vector3.UP * 1.73, .046, "dfba7b")
				var hub := seat + Vector3.UP * 1.65
				c.beam(hub, hub + Vector3.BACK * .11, .154, brass, .154, 12)
			var axle := Vector3(.92, 1.45, -.61)
			c.beam(axle, axle + Vector3.BACK * .24, .116, iron)
			for i in 12:
				var a := TAU * i / 12
				var b := TAU * (i + 1) / 12
				var rim := axle + Vector3(.37 * cos(a), .37 * sin(a), .21)
				if i % 2 == 0:
					c.beam(axle + Vector3.BACK * .21, rim, .035, wood)
				c.beam(rim, axle + Vector3(.37 * cos(b), .37 * sin(b), .21), .054, brass)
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


static func _medicine_sled(land) -> MeshInstance3D:
	var c := preload("res://wild_carving.gd").new("hospice runners")
	var reins := preload("res://wild_carving.gd").new("sled reins")
	for side in [-1., 1.]:
		var x: float = side * .36
		c.slab(Vector3(x, .08, 0.), Vector3(.08, .13, 1.52), "512f20")
		c.slab(Vector3(x, .025, 0.), Vector3(.084, .035, 1.54), "686673")
		c.beam(Vector3(x, .08, -.75), Vector3(x, .27, -.95), .062, "b38450")
		c.beam(Vector3(x, .27, -.95), Vector3(x, .38, -.92), .052, "c69954")
		reins.rope(Vector3(x, .28, 0.), Vector3(0., .83, -1.), .09, .027, "b58349")
	for i in 7:
		c.slab(Vector3(0., .19, -.66 + .21 * i), Vector3(.95, .095, .195), "a56e3e" if i % 2 else "825130")
	c.slab(Vector3(0., .48, .05), Vector3(.77, .49, .93), "6b3d25")
	c.slab(Vector3(0., .77, .05), Vector3(.84, .12, 1.), "216791")
	for z in [-.29, .39]:
		c.slab(Vector3(0., .56, z), Vector3(.86, .61, .075), "d4a451")
	c.slab(Vector3(0., .85, .05), Vector3(.33, .036, .33), "e7d5a4", PI * .25)
	c.slab(Vector3(0., .878, .05), Vector3(.19, .032, .19), "0e4c71", PI * .25)
	var sled := MeshInstance3D.new()
	sled.mesh = c.finish()
	sled.material_override = land.materials.Craft
	var traces := MeshInstance3D.new()
	traces.name = "Traces"
	traces.mesh = reins.finish()
	traces.material_override = land.materials.Craft
	traces.position.z = -.94
	sled.add_child(traces)
	sled.hide()
	land._scenery(sled)
	return sled


static func _windbreak(land, retry: bool) -> MeshInstance3D:
	var c := preload("res://wild_carving.gd").new("hospice flags")
	var cloth := "e35b27" if retry else "138a9e"
	for i in 32:
		var a := Vector3.RIGHT.rotated(Vector3.UP, TAU * i / 32.)
		var b := a.rotated(Vector3.UP, TAU / 32.)
		c.beam(a, b, .042, cloth if i % 4 else "f1c560", -1., 5)
	for sign_z in [-1., 1.]:
		var base := Vector3(0., -.1, sign_z)
		c.beam(base, base + Vector3.UP * .99, .034, "693f2a")
		for i in 3:
			var pos := base + Vector3(0., .58 + i * .15, 0.)
			c.beam(pos, pos + Vector3.UP * .1, .038, "efbb5f")
		var flag := Vector3(-.38 if retry else .38, -.1, .08)
		var tip := base + Vector3.UP * .94
		var hem := tip - Vector3.UP * .24
		c.quad(tip, tip + flag, hem, tip, cloth)
		c.quad(tip, hem, tip + flag, tip, cloth)
	var marker := MeshInstance3D.new()
	marker.mesh = c.finish()
	marker.material_override = land.materials.Craft
	marker.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	marker.hide()
	land._scenery(marker)
	return marker


static func pull_dray(land, state: Dictionary, point: Vector3) -> void:
	if not land.dray_sled:
		land.dray_sled = _medicine_sled(land)
		land.dray_shelter = _windbreak(land, false)
		land.dray_reset = _windbreak(land, true)
	var sled: MeshInstance3D = land.dray_sled
	var retry := bool(state.get("reset", false))
	land.dray_shelter.visible = not state.is_empty() and not retry
	land.dray_reset.visible = not state.is_empty() and retry
	if state.is_empty():
		sled.hide()
		return
	var marker: MeshInstance3D = land.dray_reset if retry else land.dray_shelter
	var target := Vector3(state.x, 0., state.z)
	target.y = land.footing.height(target) + .09
	marker.position = target
	marker.scale = Vector3(state.radius, 1., state.radius)
	var link := point - sled.position
	link.y = 0.
	var length := link.length()
	if not sled.visible or length > 6.:
		link = Vector3.RIGHT
		length = 2.
	elif length < .1:
		link = -sled.basis.z
	var heading := link.normalized()
	var reach := clampf(length, 1.3, 2.)
	var at := point - heading * reach
	sled.get_node("Traces").scale.z = reach - .94
	at.y = land.footing.height(at)
	sled.position = at
	sled.rotation.y = atan2(-heading.x, -heading.z)
	sled.show()
