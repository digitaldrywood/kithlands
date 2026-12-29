extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const OAK := "684734"
const RUSH := "c8ab6e"
const RED := "b74c36"

var routes := {}
var wheel: MeshInstance3D
var fry: MeshInstance3D
var vanes := {}
var prior_school := ""
var distance := 0.


func prepare(land, basin: Dictionary) -> void:
	for key in basin.channels:
		var curve := Curve3D.new()
		for p in basin.channels[key]:
			curve.add_point(Vector3(p.x, -.25, p.z))
		routes[key] = curve
	for bridge in basin.bridges:
		var c := Carving.new("basin_walk")
		var count := ceili(bridge.w / .45)
		var stride: float = bridge.w / count
		for i in count:
			c.slab(Vector3((i + .5) * stride - bridge.w * .5, -.064, 0.), Vector3(stride - .015, .16, bridge.d), ["936849", "966f52", "80614d"][i % 3])
		for side in [-1., 1.]:
			for i in 5:
				var foot := Vector3((i - 2) * bridge.w * .24, -.75, side * (bridge.d * .5 - .15))
				c.beam(foot, foot + Vector3.UP * 1.48, .135, OAK)
				c.beam(foot + Vector3.UP * 1.32, foot + Vector3.UP * 1.44, .15, RUSH)
		Salt.add(land, c, Vector3(bridge.x, 0., bridge.z))
	var rotor := Carving.new("flour_wheel")
	for i in 16:
		var a := i * TAU / 16.
		var v := Vector3(cos(a), sin(a), 0.)
		var w := Vector3(cos(a + TAU / 16.), sin(a + TAU / 16.), 0.)
		rotor.beam(v * 2.52 - Vector3.BACK, v * 2.52 + Vector3.BACK, .31, "986340", .31, 4)
		for face in [-.82, .82]:
			var hub: Vector3 = Vector3.BACK * face
			rotor.beam(hub + v * 2.28, hub + w * 2.28, .15, OAK)
			if i % 2 == 0:
				rotor.beam(hub, hub + v * 2.35, .11, OAK)
	var axle := Vector3(basin.wheel.x, 2., basin.wheel.z)
	wheel = Salt.add(land, rotor, axle)
	var frame := Carving.new("race")
	frame.beam(Vector3.FORWARD * 2., Vector3.BACK * 2., .29, "453532")
	for face in [-1.7, 1.7]:
		for foot in [-1.6, 1.6]:
			frame.beam(Vector3(foot, -3.4, face), Vector3(0., 0., face), .23, OAK)
	Salt.add(land, frame, axle)
	var fish := Carving.new("fry")
	for i in 17:
		var p := Vector3(sin(i * 2.4) * 1.1, .08 * sin(i), i * .21 - 1.7)
		fish.beam(p, p + Vector3.BACK * .38, .12, "ffd479", .025)
		fish.beam(p, p + Vector3.FORWARD * .18, .12, "fff2ce", .04)
	fry = Salt.add(land, fish, axle)
	fry.hide()


func place(land, site: Dictionary) -> void:
	var key: String = site.id.get_slice("_", 3)
	var c := Carving.new(key)
	var at := Vector3(site.x, 0., site.z - 1.1)
	match key:
		"basket", "millpool", "reedpool":
			for i in 9:
				c.beam(Vector3.UP * i * .084, Vector3.UP * (i * .084 + .081), .59 + .026 * i, RUSH if i % 3 else OAK, -1., 14)
			c.beam(Vector3.UP * .76, Vector3.UP * .78, .73, "367974", .73, 14)
			for i in 5:
				var p := Vector3(sin(i * 4.) * .39, .81, (i - 2) * .19)
				c.beam(p, p + Vector3.RIGHT * .24, .063, "ffcc71", .014)
		"cache":
			c.slab(Vector3.UP * .39, Vector3(1.68, .78, .93), OAK)
			c.slab(Vector3.UP * .83, Vector3(1.76, .16, 1.), RUSH)
			for side in [-.61, .61]:
				c.slab(Vector3(side, .48, 0.), Vector3(.12, .94, 1.02), "465457")
			c.slab(Vector3(.0, .4, .48), Vector3(.43, .43, .04), "f3e4be", 0.)
			c.beam(Vector3(-.12, .26, .51), Vector3(.12, .54, .51), .065, RED)
		"west", "east", "snag", "split":
			for side in [-1.3, 1.3]:
				c.beam(Vector3(side, -.6, 0.), Vector3(side, 1.47, 0.), .13, OAK)
			for i in 6:
				var p := Vector3(0., .42 + i * .18, 0.)
				c.rope(p + Vector3.LEFT * 1.3, p + Vector3.RIGHT * 1.3, .32, .026, RUSH)
			for i in 11:
				var x := (i - 5.) * .235
				var h := .1 + .32 * pow(x / 1.3, 2.)
				c.beam(Vector3(x, h, 0.), Vector3(x, h + .9, 0.), .025, RUSH)
			if key != "snag":
				var flag := Carving.new("flow")
				flag.slab(Vector3(.4, 0., 0.), Vector3(.81, .32, .075), RED)
				var channel: String = {"west":"mill", "east":"marsh", "split":"bypass"}[key]
				vanes[channel] = Salt.add(land, flag, at + Vector3(1.3, 1.46, 0.))
	Salt.add(land, c, at)


func update(state: Dictionary, delta: float) -> void:
	if not fry:
		return
	var route: Curve3D = routes.get(state.get("school", ""))
	fry.visible = route != null
	if state.is_empty():
		return
	wheel.rotate_z(delta * float(state.mill) * .12)
	for key in vanes:
		vanes[key].rotation.z = (float(state[key]) / 10. - .5) * PI * .8
	if route:
		var offset := float(state.fraction) * route.get_baked_length()
		if prior_school != state.school or offset < distance or offset - distance > 4.:
			distance = offset
		else:
			distance = lerpf(distance, offset, 1. - exp(-delta * 14.))
		prior_school = state.school
		fry.position = route.sample_baked(distance)
		var heading := route.sample_baked(distance + .5) - route.sample_baked(distance - .5)
		fry.rotation.y = atan2(heading.x, heading.z)
