extends RefCounted

const Carving := preload("res://wild_carving.gd")
const OAK := "795036"
const EDGE := "be8753"
const METAL := "3b4547"
const ROPE := "d1ac77"
var bounds := {}
var _landings := {}
var _signs: Array[MeshInstance3D] = []
var _glass: StandardMaterial3D
var _posts := {}
var _people := {}
var _shutter := ""


func marker(site: Dictionary, wood: Material) -> Node3D:
	var at := Vector3(site.x, 0., site.z)
	var piece := MeshInstance3D.new()
	piece.position = at
	piece.visibility_range_end = 42.
	var c := Carving.new(site.id)
	match site.id:
		"shift_pier", "shift_gull":
			piece.hide()
			_landings[site.id] = piece
			_posts[site.id] = at
			c.beam(Vector3.ZERO, Vector3.UP * 2.5, .105, OAK)
			for y in [.12, .25, 1.23, 2.31]:
				c.beam(Vector3.UP * y, Vector3.UP * (y + .083), .14, METAL)
			c.slab(Vector3(0, 1.8, .11), Vector3(1.08, .93, .13), EDGE)
			c.slab(Vector3(0, 1.8, .13), Vector3(.99, .84, .16), "18465b")
			for side in [-1., 1.]:
				var center := Vector3(0., 1.66, .13 + .09 * side)
				c.beam(center + Vector3.LEFT * .34, center + Vector3.RIGHT * .34, .053, "e4b85f")
				c.beam(center, center + Vector3.UP * .49, .024, ROPE)
				for i in 6:
					var length := (6 - i) * .046
					c.slab(center + Vector3(side * (.034 + length * .5), .095 + i * .061, 0.), Vector3(length, .064, .031), "fff2c4")
				c.slab(center + Vector3.DOWN * .1, Vector3(.81, .044, .043), "70c7ca")
		"shift_lantern":
			c.beam(Vector3.ZERO, Vector3.UP * 2.05, .12, OAK)
			for y in [.15, .26, 1.34, 1.95]:
				c.beam(Vector3.UP * y, Vector3.UP * (y + .08), .15, METAL)
			c.slab(Vector3(0, 1.87, 0), Vector3(1.46, .12, .14), EDGE)
			_glass = StandardMaterial3D.new()
			_glass.albedo_color = Color("fff4d6")
			_glass.emission_enabled = true
			_glass.emission = Color("ffdb86")
			for side in [-1., 1.]:
				var center := Vector3(.47 * side, 1.48, 0.)
				for edge in [-1., 1.]:
					c.slab(center + Vector3.UP * edge * .27, Vector3(.43, .10, .41), METAL)
					c.slab(center + Vector3(.16 * edge, 0, .16), Vector3(.04, .5, .04), EDGE)
				var lantern := MeshInstance3D.new()
				var lens := BoxMesh.new()
				lens.size = Vector3(.32, .5, .3)
				lantern.mesh = lens
				lantern.position = center
				lantern.material_override = _glass
				piece.add_child(lantern)
				var shutter := MeshInstance3D.new()
				var slats := Carving.new(site.id)
				for row in 4:
					slats.slab(Vector3(-side * .17, -.18 + .12 * row, 0.), Vector3(.34, .115, .038), OAK)
				slats.slab(Vector3(-side * .16, 0., .022), Vector3(.06, .48, .025), METAL)
				shutter.mesh = slats.finish()
				shutter.position = center + Vector3(side * .17, 0., .195)
				shutter.material_override = wood
				piece.add_child(shutter)
				_signs.append(shutter)
		"shift_signpost":
			for side in [-1., 1.]:
				var base := Vector3(.45 * side, 0., 0.)
				c.beam(base, base + Vector3.UP * 1.68, .084, OAK)
				for row in 5:
					c.slab(base + Vector3(0., .68 + row * .18, .08), Vector3(.84, .17, .071), EDGE if row % 2 else OAK)
				for y in [.75, 1.3]:
					c.slab(base + Vector3(0., y, .13), Vector3(.8, .06, .06), METAL)
				c.beam(base + Vector3(-.24 * side, .88, .23), base + Vector3(-.24 * side, 1.18, .23), .055, ROPE)
		"shift_ropewalk":
			for side in [-1., 1.]:
				var foot := Vector3(.91 * side, 0., 0.)
				c.beam(foot, foot + Vector3.UP * 1.65, .081, OAK)
				c.slab(foot + Vector3.UP * .09, Vector3(.21, .18, .86), OAK)
			c.slab(Vector3.UP * 1.53, Vector3(2.16, .14, .14), EDGE)
			for i in 3:
				var top := Vector3((i - 1) * .55, 1.55, .09)
				var tip := top - Vector3.UP * .95
				var tint: String = [ROPE, "578595", "c78757"][i]
				c.beam(top, tip, .035, tint)
				if i == 1:
					c.beam(tip + Vector3(-.15, .25, .04), tip + Vector3(.15, .25, .04), .036, tint)
				else:
					c.rope(tip + Vector3.UP * .26, tip + Vector3(.05, .23, .02), .31, .036, tint)
		"toll_prints", "shift_chalk", "shift_trail":
			var tint := "dbd4af" if site.id == "shift_chalk" else "362b24"
			for i in 7:
				var sole := Vector3(.14 if i % 2 else -.14, .064, (i - 3) * .47)
				c.slab(sole, Vector3(.133, .026, .18), tint)
				c.slab(sole + Vector3.BACK * .168, Vector3(.115, .026, .087), tint)
		"toll_gate":
			for side in [-1., 1.]:
				var x: float = .7 * side
				c.beam(Vector3(x, 0, 0), Vector3(x, 1.41, 0), .094, OAK)
				c.slab(Vector3(x, 1.14, .12), Vector3(.15, .27, .11), METAL)
			c.slab(Vector3(0, 1.13, .18), Vector3(1.78, .119, .079), EDGE)
		"toll_crates":
			for i in 3:
				var base := Vector3((i - 1) * .69, .35, .12 if i == 1 else 0.)
				c.slab(base, Vector3(.68, .68, .67), OAK)
				for side in [-1., 1.]:
					c.slab(base + Vector3.RIGHT * side * .21, Vector3(.076, .71, .7), METAL)
		_:
			for x in [-.53, .53]:
				for z in [-.28, .28]:
					c.slab(Vector3(x, .46, z), Vector3(.114, .92, .114), OAK)
			c.slab(Vector3.UP * .93, Vector3(1.33, .12, .84), EDGE)
			for i in 3:
				var leaf := Vector3((i - 1) * .37, 1. + .019 * i, 0.)
				c.slab(leaf, Vector3(.4, .02, .56), "f5ddac", .24 * (i - 1))
				c.slab(leaf + Vector3(.06, .021, .14), Vector3(.096, .022, .092), "972e27", .24)
	piece.mesh = c.finish()
	piece.material_override = wood
	bounds[site.id] = piece.transform * piece.get_aabb()
	return piece


func refresh(screen: Dictionary, residents: Node3D) -> void:
	var crew: String = screen.get("crew", "")
	for key in _landings:
		_landings[key].visible = not crew.is_empty()
	for person in _people.values():
		person.rescue_target = Vector3.INF
	if crew:
		for key in _posts:
			_post(residents, key + crew, "Weaver" if crew == "families" else "Trader", _posts[key] + Vector3.RIGHT * .72, key)
	if screen.get("runner"):
		_post(residents, "runner", "Courier", Vector3(screen.runner.x, 0., screen.runner.z))
	var lamp_state: String = screen.get("signal", "ready" if screen.get("shuttered") else "bare")
	if lamp_state == _shutter or not _glass:
		return
	_shutter = lamp_state
	_glass.emission_energy_multiplier = 1.7 if lamp_state == "bare" else 3.
	for i in _signs.size():
		var door := _signs[i]
		door.visible = lamp_state != "bare"
		var closed := lamp_state == "pair" or (lamp_state == "close" and i == 0)
		var angle := 0. if closed else (-1.93 if i == 0 else 1.93)
		door.create_tween().tween_property(door, "rotation:y", angle, .4).set_trans(Tween.TRANS_SINE)


func _post(residents: Node3D, key: String, role: String, at: Vector3, site := "") -> void:
	if not _people.has(key):
		residents.townsfolk(role, at, site)
		_people[key] = residents.locals.back()
	_people[key].rescue_target = at
