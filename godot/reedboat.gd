extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const OAK := "67402b"
const CORD := "d3b57b"
const CANE := ["976635", "b1874a", "997443", "c5a061"]

var hull: MeshInstance3D
var dock := Vector3.ZERO
var riders := {}
var current_flags: Array[Node3D] = []
var paddles: Array[Node3D] = []
var last_pos := Vector3.INF
var stroke := 0.


func mooring(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	var launch: bool = site.id.ends_with("_launch")
	var c := Carving.new(site.id)
	for i in 9:
		c.slab(Vector3(0., -.084, (i - 4) * .35), Vector3(3.1, .16, .34), CANE[i % 4])
	if launch:
		for side in [-1., 1.]:
			for plank in 13:
				c.slab(Vector3(2.76 * side, -.084, (plank - 4) * .35), Vector3(2.4, .16, .34), CANE[plank % 4])
			for post_z in [-1.35, 2.78]:
				var post := Vector3(3.84 * side, -.89, post_z)
				c.beam(post, post + Vector3.UP * 1.74, .137, OAK)
				c.beam(post + Vector3.UP * 1.5, post + Vector3.UP * 1.67, .16, CORD)
	for x in [-1.42, 1.42]:
		for z in [-1.31, 1.31]:
			var post := Vector3(x, -.91, z)
			c.beam(post, post + Vector3.UP * 1.8, .127, OAK)
			c.beam(post + Vector3.UP * 1.54, post + Vector3.UP * 1.73, .143, CORD)
	Salt.add(land, c, at)
	if launch:
		dock = at + Vector3.BACK * 3.53
	else:
		var seat := 1 if site.id.ends_with("_westfloat") else 2
		riders[seat] = {"person":land.residents.locals.back(), "at":at + Vector3.FORWARD * .87, "site":site.id}


func build(land, basin: Dictionary) -> void:
	var c := Carving.new("reedboat")
	for n in 11:
		var x := (n - 5.) * .27
		var tip := 2.1 - .26 * x * x
		c.beam(Vector3(x, -.21, -tip), Vector3(x, -.21, tip), .15, CANE[n % 4], .145, 9)
	for n in 12:
		var z := (n - 5.5) * .284
		c.slab(Vector3(0., -.051, z), Vector3(2.73, .093, .27), CANE[n % 4])
	for side in [-1., 1.]:
		var rail := Vector3(1.39 * side, .046, 0.)
		c.beam(rail + Vector3.FORWARD * 1.64, rail + Vector3.BACK * 1.64, .097, OAK)
		for n in 7:
			var tie := rail + Vector3.BACK * (.49 * (n - 3))
			c.beam(tie, tie + Vector3.BACK * .087, .113, CORD)
	hull = Salt.add(land, c, dock)
	for side in [-1., 1.]:
		var paddle := Carving.new("oar")
		paddle.beam(Vector3.UP * .88, Vector3.DOWN * 1.33, .052, OAK)
		paddle.slab(Vector3.DOWN * 1.15, Vector3(.115, .64, .31), "ae502d")
		var oar := MeshInstance3D.new()
		oar.mesh = paddle.finish()
		oar.material_override = land.materials.Craft
		oar.position = Vector3(side * 1.51, .49, .19)
		oar.rotation.z = side * .57
		hull.add_child(oar)
		paddles.append(oar)
	for snag in basin.snags:
		var root := Vector3(snag.x, -.42, snag.z)
		var timber := Carving.new("snag")
		for i in 9:
			var a := Vector3(sin(i * 2.4) * snag.w * .43, -.56, cos(i * 2.4) * snag.d * .44)
			var tip := a + Vector3(sin(i) * .39, 1.12 + .15 * (i % 4), .16)
			timber.beam(a, tip, .32, OAK, .11)
			timber.beam(tip, tip + Vector3.UP * .25, .13, "f6d2a3", .019)
		timber.beam(Vector3(-1.4, .23, -1.86), Vector3(1.39, .29, 1.84), .31, "483728")
		Salt.add(land, timber, root)
		var cloth := Carving.new("current")
		cloth.slab(Vector3(.63, 0., 0.), Vector3(1.22, .43, .055), "b94732")
		cloth.slab(Vector3(1.24, 0., 0.), Vector3(.12, .43, .061), CORD)
		current_flags.append(Salt.add(land, cloth, root + Vector3.UP * 1.17))


func follow(state: Dictionary, leader: Node3D, dt: float) -> void:
	if not hull:
		return
	var boating := bool(state.get("boating", false))
	var at := Vector3(leader.position.x, 0., leader.position.z) if boating else dock
	var distance := at.distance_to(last_pos)
	var heading := leader.rotation.y if boating else 0.
	hull.rotation.y = heading if distance > 4. else lerp_angle(hull.rotation.y, heading, 1. - exp(-dt * 9.))
	hull.position = at
	if distance < 4.:
		stroke += distance * 1.35
	for oar in paddles:
		oar.rotation.x = sin(stroke) * .58
		oar.position.y = .46 + .32 * maxf(0., cos(stroke))
	for flag in current_flags:
		flag.rotation.y = PI if state.get("current", 1) < 0 else 0.
	last_pos = at
	for index in riders:
		var rider: Dictionary = riders[index]
		var person: Dictionary = rider.person
		var aboard: bool = state.get("passenger", 0) == index and boating
		var safe: bool = (int(state.get("rescued", 0)) & index) != 0
		var target: Vector3 = rider.at
		if aboard:
			target = hull.to_global(Vector3(0., 0., 1.05))
		elif safe:
			target = dock + Vector3(-1.12 if index == 1 else 1.12, 0., -4.6)
		person.home = target
		person.rig.position = target
		person.talk_site = "" if safe or aboard else rider.site
