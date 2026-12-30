extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const BRASS := "dc9c43"
const OAK := "653628"
const IRON := "363443"
const FIRE := "ff9638"
const TILE := ["70372a", "985034", "713940", "89433b"]


static func _windfall(land, c, at: Vector3) -> void:
	const Coal = preload("res://wild_coal.gd")
	const WOOD := ["683a22", "884126", "ac6337"]
	const FRUIT := ["ae2716", "c73e1c", "e69324", "ada337"]
	for i in 8:
		c.slab(Vector3(.26 * i - .91, .66, 0.), Vector3(.25, .11, 1.19), WOOD[i % 3])
	c.beam(Vector3(-.12, .54, -.91), Vector3(-.12, .54, .91), .087, IRON)
	for side in [-1., 1.]:
		Coal._wheel(c, Vector3(-.12, .54, side * .78))
		c.beam(Vector3(.35, .58, side * .41), Vector3(2.27, .07, side * .47), .066, WOOD[1], .049)
		for row in 3:
			var h := .76 + row * .135
			c.slab(Vector3(0., h, .59 * side), Vector3(2.18, .112, .05), WOOD[row])
			c.slab(Vector3(side * 1.02, h, 0.), Vector3(.07, .112, 1.13), WOOD[2 - row])
		for x in [-.88, .88]:
			c.slab(Vector3(x, .87, side * .63), Vector3(.075, .62, .055), IRON)
			c.beam(Vector3(x, 1.04, side * .64), Vector3(x, 1.04, side * .68), .031, BRASS)
	c.slab(Vector3(0., .87, 0.), Vector3(1.99, .28, 1.1), "b9914f")
	for i in 36:
		var fruit := Vector3((i % 8 - 3.5) * .239, 1.066, (floorf(i / 8.) - 1.5) * .236)
		if i >= 32:
			fruit = Vector3((i - 33.5) * .231, 1.21, 0.)
		fruit.y += c.rng.randf_range(-.027, .038)
		c.crag(fruit, Vector3(.205, .202, .205), [FRUIT[c.rng.randi_range(0, 3)]], 6)
		c.beam(fruit + Vector3.UP * .07, fruit + Vector3(.034, .148, 0.), .012, OAK, .009, 4)
	var pig := Carving.new("windfall_snare")
	var base := Vector3(-.52, 0., 1.38)
	var spine := base + Vector3.UP * .44
	pig.beam(spine + Vector3.LEFT * .47, spine + Vector3.LEFT * .24, .115, "773c2a", .29, 10)
	pig.beam(spine + Vector3.LEFT * .24, spine + Vector3.RIGHT * .27, .29, "a45a35", .235, 10)
	pig.beam(spine + Vector3.RIGHT * .27, spine + Vector3(.52, -.04, 0.), .235, "be7547", .068, 10)
	var nose := spine + Vector3(.47, -.08, .06)
	pig.beam(nose, nose + Vector3(.18, -.035, .035), .114, "d89064", .096, 9)
	for side in [-1., 1.]:
		var ear := spine + Vector3(.27, .13, side * .126)
		pig.beam(ear, ear + Vector3(-.07, .164, side * .107), .083, "713021", .008, 5)
		var eye := spine + Vector3(.413, .047, .137 * side)
		pig.beam(eye, eye + Vector3(.012, 0., .022 * side), .027, "211611")
		for x in [-.25, .214]:
			var hoof := base + Vector3(x + .035 * side, .05, side * .131)
			pig.beam(hoof, hoof + Vector3.UP * .27, .048, "7f482d", .082)
			pig.beam(hoof - Vector3.UP * .057, hoof, .059, IRON)
		for j in 2:
			var stripe := spine + Vector3(-.31, .117 + j * .071, side * (.24 - .053 * j))
			pig.beam(stripe, stripe + Vector3(.52, -.012, -.025 * side), .022, "eac37c", .01)
	pig.rope(Vector3(-.88, .75, .66), base + Vector3(-.26, .176, .13), .19, .018, BRASS)
	land.windfall_snare = Salt.add(land, pig, at)
	land.windfall_snare.visible = land._progress.get("windfall_snare", false)


static func _heat_gauge(c) -> void:
	c.slab(Vector3(0., .13, 0.), Vector3(1.34, .41, 1.02), TILE[0])
	c.beam(Vector3.UP * .32, Vector3.UP * 1.31, .29, IRON, .19, 12)
	for h in [.38, .62, .92]:
		c.beam(Vector3.UP * h, Vector3.UP * (h + .075), .31, BRASS, .31, 12)
	for side in [-1., 1.]:
		var valve := Vector3(side * .96, .62, 0.)
		c.beam(Vector3.UP * .62, valve, .108, "a4542b")
		c.beam(valve, Vector3(side * .96, -.18, 0.), .112, BRASS)
		c.beam(valve, valve + Vector3.UP * .25, .17, IRON)
		c.beam(valve + Vector3.UP * .25, valve + Vector3.UP * .33, .235, "ac3828", .235, 10)
	var dial := Vector3.UP * 1.35
	var normal := Vector3(0., .78, .625).normalized()
	var top := normal.cross(Vector3.RIGHT)
	c.beam(dial - normal * .21, dial, .74, IRON, .86, 28)
	c.beam(dial, dial + normal * .11, .89, BRASS, .86, 28)
	c.beam(dial + normal * .11, dial + normal * .135, .745, "c9b684", .745, 28)
	var face := dial + normal * .15
	for tick in 17:
		var angle := (tick - 8) * PI / 12.
		var direction := top * cos(angle) + Vector3.RIGHT * sin(angle)
		c.beam(face + direction * (.46 if tick % 4 == 0 else .55), face + direction * .68, .032, "c43719" if tick >= 12 else IRON, .032, 4)
	c.beam(face, face + top * .24 + Vector3.RIGHT * .52, .092, "b92516", .025)
	c.beam(face, face + normal * .09, .1, IRON)


static func position_for(site: Dictionary) -> Vector3:
	return Vector3(site.x + 1.72, 0., site.z - .75)


static func place(land, site: Dictionary) -> void:
	var key: String = site.id.trim_prefix("toll_pier_sow_")
	var at := position_for(site) if key in ["gauge", "apple"] else Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var c := Carving.new(site.id)
	match key:
		"door", "hatch":
			var h := 3.4 if key == "door" else 1.56
			for side in [-1., 1.]:
				var x: float = side * h * .85
				for i in 9:
					c.slab(Vector3(x, h * (.06 + .111 * i), 0.), Vector3(h * .31, h * .109, h * .52), TILE[i % 4])
				c.beam(Vector3(x, -.2, h * .28), Vector3(x, h, h * .28), h * .068, BRASS)
				c.beam(Vector3(x, h, 0.), Vector3(x, h * 1.95, 0.), h * .21, IRON, h * .12)
				c.beam(Vector3(x, h * 1.81, 0.), Vector3(x, h * 1.9, 0.), h * .16, FIRE)
			c.arch(Vector3.UP * h, .7 * h, h * .31, h * .52, TILE)
			c.arch(Vector3(0., h, .27 * h), .748 * h, h * .064, h * .07, [BRASS])
			c.beam(Vector3.UP * h * 1.19, Vector3.UP * h * 1.59, .24 * h, BRASS, .11 * h)
			c.rope(Vector3(-h * .85, h * 1.81, 0.), Vector3(h * .85, h * 1.81, 0.), h * .31, .041, IRON)
		"gauge":
			_heat_gauge(c)
		"horn", "fork", "gong", "basin":
			var base := Vector3.UP * 1.24
			c.beam(Vector3.DOWN * .2, base, .24, OAK, .14)
			c.beam(Vector3.UP * .81, Vector3.UP * .98, .24, BRASS)
			if key == "gong":
				var center := base + Vector3.UP * .38
				c.beam(center, center + Vector3.BACK * .16, .74, BRASS, .7, 22)
				c.beam(center, center + Vector3.BACK * .21, .58, IRON, .54, 22)
				c.beam(center, center + Vector3.BACK * .34, .24, FIRE, .105)
				c.beam(center + Vector3.BACK * .24, center + Vector3(.32, .31, .25), .042, BRASS)
			else:
				var aim := Vector3.UP if key == "basin" else Vector3(1. if key == "horn" else -1., .42, 0.)
				c.beam(base - aim * .45, base, .091, IRON, .19)
				c.beam(base, base + aim * .46, .19, BRASS, .32)
				c.beam(base + aim * .46, base + aim * .81, .32, BRASS, .68)
				c.beam(base + aim * .7, base + aim * .84, .38, "287f87" if key == "basin" else IRON, .59, 12)
		"pillar", "coil":
			var h := 2.18 if key == "pillar" else 1.26
			c.beam(Vector3.DOWN * .3, Vector3.UP * h, .49, IRON, .31)
			for i in 7:
				var p := Vector3.UP * h * (.09 + i * .15)
				c.beam(p, p + Vector3.UP * .125, .506 - i * .021, BRASS)
			c.beam(Vector3.UP * h, Vector3.UP * (h + .45), .25, FIRE, .05)
			if key == "pillar":
				for i in 24:
					var a := TAU * i / 24.
					c.slab(Vector3(sin(a) * 4.1, .06, cos(a) * 4.1), Vector3(.61, .13, .17), BRASS, a)
		"pan", "vote", "hedge":
			for side in [-1., 1.]:
				c.beam(Vector3(side * 1.11, -.14, 0.), Vector3(side * 1.11, 2.08, 0.), .12, OAK)
			for i in 4:
				c.slab(Vector3(0., .76 + i * .31, .12), Vector3(2.6, .302, .13), "975938")
			if key == "vote":
				for i in 3:
					c.slab(Vector3((i - 1) * .61, 1.26, .21), Vector3(.46, .74, .05), "e9cd87", 0., .12 * (i - 1))
			if key == "pan":
				c.slab(Vector3(0., 2.1, 0.), Vector3(3., .16, 2.), IRON)
		"apple":
			_windfall(land, c, at)
		"grate", "smith", "lure", "box", "stone":
			c.slab(Vector3.UP * .38, Vector3(1.62, .68, 1.03), OAK)
			c.slab(Vector3.UP * .77, Vector3(1.55, .14, .96), FIRE if key == "grate" else IRON)
			for i in 8:
				var x := (i - 3.5) * .194
				c.slab(Vector3(x, .88, 0.), Vector3(.084, .095, 1.09), IRON if key == "grate" else BRASS)
				if key in ["lure", "stone"]:
					c.crag(Vector3(x, .91, .22 * sin(i * 2.)), Vector3(.21, .32, .21), ["63a399"] if key == "stone" else ["cb4223", "de8228"])
			if key == "smith" or key == "box":
				c.beam(Vector3.UP * .94, Vector3.UP * 1.4, .2, IRON, .51)
				c.slab(Vector3.UP * 1.46, Vector3(1.37, .14, .74), BRASS)
		_:
			return
	var model := Salt.add(land, c, at)
	if key == "gauge":
		var enamel := StandardMaterial3D.new()
		enamel.vertex_color_use_as_albedo = true
		enamel.cull_mode = BaseMaterial3D.CULL_DISABLED
		enamel.roughness = .56
		enamel.metallic = .18
		model.material_override = enamel


static func plate(land, hot: bool, steam := true) -> Dictionary:
	var c := Carving.new("blowoff" if hot else "cold_cap")
	c.beam(Vector3.ZERO, Vector3.UP * .085, 1., IRON, 1., 32)
	c.beam(Vector3.UP * .084, Vector3.UP * .106, .94, BRASS, .93, 32)
	c.beam(Vector3.UP * .105, Vector3.UP * .119, .87, "ba421c" if hot else "297781", .86, 32)
	if hot:
		for i in 5:
			c.slab(Vector3(.24 * (i - 2), .126, 0.), Vector3(.105, .036, 1.16), IRON)
	else:
		for side in [-1., 1.]:
			c.slab(Vector3(.43 * side, .147, 0.), Vector3(.13, .06, .82), "9ae2dd")
		c.beam(Vector3.UP * .12, Vector3.UP * .18, .29, "b4e8dc", .29, 8)
	var plate := Salt.add(land, c, Vector3.ZERO)
	var ring := TorusMesh.new()
	ring.inner_radius = .91
	ring.outer_radius = 1.
	ring.rings = 36
	ring.ring_segments = 6
	var rim := MeshInstance3D.new()
	rim.mesh = ring
	rim.position.y = .135
	var metal := StandardMaterial3D.new()
	metal.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	rim.material_override = metal
	plate.add_child(rim)
	var jet: CPUParticles3D
	if hot and steam:
		jet = preload("res://ash_nursery.gd").steam(plate)
		jet.position.y = .25
	return {"base": plate, "rim": metal, "jet": jet}


static func pressure(land, state: Dictionary) -> void:
	if state.is_empty():
		for part in land.pressure_plates:
			part.base.queue_free()
		land.pressure_plates.clear()
		return
	var fresh: bool = land.pressure_plates.is_empty()
	for i in state.safe.size():
		for side in 2:
			var hot := side == 1
			if fresh:
				var part := plate(land, hot)
				var at: Dictionary = state.hot[i] if hot else state.safe[i]
				var point := Vector3(at.x, 0., at.z)
				point.y = land.footing.height(point)
				part.base.position = point
				part.height = point.y
				part.base.scale = Vector3(state.radius, 1., state.radius)
				land.pressure_plates.append(part)
			var item: Dictionary = land.pressure_plates[2 * i + side]
			if hot:
				item.rim.albedo_color = Color("ff722b")
				item.jet.emitting = not land.still_apparatus
			else:
				item.rim.albedo_color = Color("79fbff") if i == state.next else Color("529e95")
				item.base.position.y = item.height - (.1 if i < state.next else 0.)
