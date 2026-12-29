extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const BRASS := "dc9c43"
const OAK := "653628"
const IRON := "363443"
const FIRE := "ff9638"
const TILE := ["70372a", "985034", "713940", "89433b"]


static func place(land, site: Dictionary) -> void:
	var key: String = site.id.trim_prefix("toll_pier_sow_")
	var at := Vector3(site.x, 0., site.z)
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
		"horn", "fork", "gong", "basin", "gauge":
			var base := Vector3.UP * 1.24
			c.beam(Vector3.DOWN * .2, base, .24, OAK, .14)
			c.beam(Vector3.UP * .81, Vector3.UP * .98, .24, BRASS)
			if key == "gong" or key == "gauge":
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
		"grate", "smith", "apple", "lure", "box", "stone":
			c.slab(Vector3.UP * .38, Vector3(1.62, .68, 1.03), OAK)
			c.slab(Vector3.UP * .77, Vector3(1.55, .14, .96), FIRE if key == "grate" else IRON)
			for i in 8:
				var x := (i - 3.5) * .194
				c.slab(Vector3(x, .88, 0.), Vector3(.084, .095, 1.09), IRON if key == "grate" else BRASS)
				if key in ["apple", "lure", "stone"]:
					c.crag(Vector3(x, .91, .22 * sin(i * 2.)), Vector3(.21, .32, .21), ["63a399"] if key == "stone" else ["cb4223", "de8228"])
			if key == "smith" or key == "box":
				c.beam(Vector3.UP * .94, Vector3.UP * 1.4, .2, IRON, .51)
				c.slab(Vector3.UP * 1.46, Vector3(1.37, .14, .74), BRASS)
		_:
			return
	Salt.add(land, c, at)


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
