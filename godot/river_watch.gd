extends RefCounted

const Carving := preload("res://wild_carving.gd")
const OAK := "795036"
const EDGE := "be8753"
const METAL := "3b4547"
const ROPE := "d1ac77"
var bounds := {}
var _landings := {}
var _signs: Array[MeshInstance3D] = []
var _pennants: Array[StandardMaterial3D] = []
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
		"toll_case_hearing", "toll_case_landing":
			c.beam(Vector3.ZERO, Vector3.UP * 2.3, .081, OAK, .06)
			c.beam(Vector3.UP * 2.22, Vector3.UP * 2.37, .133, "d1a953", .012, 8)
			c.slab(Vector3(.34, 2.14, 0.), Vector3(.92, .06, .074), EDGE)
			c.slab(Vector3(0., .98, .10), Vector3(.77, .65, .085), OAK)
			c.slab(Vector3(0., .98, .16), Vector3(.63, .52, .041), "ecd5a3")
			for row in 4:
				c.slab(Vector3(0., .91 + .069 * row, .19), Vector3(.41, .024, .012), "725039")
			var cloth := StandardMaterial3D.new()
			cloth.albedo_color = Color("817263")
			_pennants.append(cloth)
			var flag := MeshInstance3D.new()
			var pleats := Carving.new(site.id)
			for i in 9:
				var length := .45 + .044 * absf(i - 4.)
				pleats.slab(Vector3(.131 + i * .071, 2.126 - length * .5, .027 * sin(i * 1.6)), Vector3(.073, length, .042), "ffffff")
			flag.mesh = pleats.finish()
			flag.material_override = cloth
			piece.add_child(flag)
		"toll_case_rope", "toll_case_oath":
			for side in [-1., 1.]:
				c.beam(Vector3(0., 0., .58 * side), Vector3(0., .97, .58 * side), .072, OAK)
				c.beam(Vector3(0., .81, .58 * side), Vector3(0., .95, .58 * side), .091, METAL)
			if site.id == "toll_case_oath":
				c.slab(Vector3.UP * .98, Vector3(.163, .073, 1.42), EDGE)
			else:
				for side in [-1., 1.]:
					var post := Vector3(.07, .78, .58 * side)
					c.rope(post, post + Vector3(.034, .01, -.19 * side), .41, .037, "295890" if side > 0 else "aa392c")
		"toll_case_bell":
			for side in [-1., 1.]:
				c.slab(Vector3(side * .54, .91, 0.), Vector3(.13, 1.82, .15), OAK)
				c.slab(Vector3(side * .54, .065, 0.), Vector3(.23, .13, .82), EDGE)
			c.slab(Vector3.UP * 1.86, Vector3(1.36, .12, .14), EDGE)
			c.beam(Vector3.UP * 1.58, Vector3.UP * 1.86, .077, METAL)
			c.beam(Vector3.UP * 1.12, Vector3.UP * 1.63, .31, "b47c39", .17, 16)
			c.beam(Vector3.UP * 1.04, Vector3.UP * 1.19, .39, "dfb758", .27, 16)
			c.beam(Vector3.UP * .89, Vector3.UP * 1.07, .09, METAL)
			c.beam(Vector3.UP * .39, Vector3.UP * .9, .033, ROPE)
		"toll_case_reeds", "toll_case_yard":
			if site.id == "toll_case_reeds":
				c.beam(Vector3.ZERO, Vector3.UP * .43, .32, OAK, .41, 10)
				for i in 5:
					var y := .083 * i + .062
					c.beam(Vector3.UP * y, Vector3.UP * (y + .041), .35 + .018 * i, EDGE, .35 + .018 * i, 10)
			else:
				c.slab(Vector3.UP * .155, Vector3(.94, .31, .85), "595351")
				for i in 5:
					c.slab(Vector3(.17 * (i - 2), .362, 0.), Vector3(.087, .103, .84), METAL)
			var tint := "35628a" if site.id == "toll_case_reeds" else "964334"
			c.beam(Vector3.UP * .4, Vector3.UP * .58, .165, tint, .116)
			c.beam(Vector3.UP * .58, Vector3.UP * .634, .119, ROPE, .118)
			c.beam(Vector3.UP * .63, Vector3.UP * .715, .118, tint, .158)
		"toll_pier_bell":
			for x in [-.63, .63]:
				c.beam(Vector3(x, 0, 0), Vector3(x, 2.42, 0), .094, OAK)
				c.beam(Vector3(x, .1, .45), Vector3(x, .8, 0), .07, EDGE)
			c.slab(Vector3.UP * 2.38, Vector3(1.68, .17, .19), EDGE)
			c.beam(Vector3.UP * 1.33, Vector3.UP * 2.36, .056, METAL)
			c.beam(Vector3.UP * 1.51, Vector3.UP * 2.19, .38, "bf8135", .19, 14)
			c.beam(Vector3.UP * 1.44, Vector3.UP * 1.6, .49, "ffd075", .34, 14)
			c.beam(Vector3.UP * .47, Vector3.UP * 1.38, .035, ROPE)
		"toll_pier_post":
			c.beam(Vector3.ZERO, Vector3.UP * 1.29, .27, "73877d", .23, 6)
			c.beam(Vector3.UP * 1.27, Vector3.UP * 1.46, .29, METAL, .05)
			for x in [-.09, .09]:
				for j in 3:
					c.slab(Vector3(x, .67 + j * .19, .24), Vector3(.08, .08, .07), "ffc876")
		"toll_pier_drum":
			for x in [-.75, .75]:
				c.slab(Vector3(x, .66, 0), Vector3(.2, 1.38, .21), OAK)
				c.slab(Vector3(x, .13, 0), Vector3(.29, .22, 1.23), EDGE)
				c.beam(Vector3(x, .99, 0), Vector3(x * .8, .99, 0), .51, METAL, .51, 14)
			for j in 12:
				c.beam(Vector3(j * .1 - .6, .99, 0), Vector3(j * .1 - .51, .99, 0), .36, ROPE, .36, 12)
			c.beam(Vector3(.8, .99, 0), Vector3(1.03, .99, 0), .074, METAL)
			c.beam(Vector3(1., .99, 0), Vector3(1., 1.44, 0), .064, EDGE)
			c.beam(Vector3(1., 1.44, 0), Vector3(1.35, 1.44, 0), .07, OAK)
			c.beam(Vector3(1.3, 1.44, 0), Vector3(1.3, 1.08, 0), .03, "cb3034", .11)
		"toll_pier_anchor":
			c.beam(Vector3.UP * .13, Vector3.UP * 1.32, .098, METAL, .071, 8)
			c.slab(Vector3.UP * 1.08, Vector3(1.14, .12, .17), OAK)
			for side in [-1., 1.]:
				var elbow := Vector3(side * .42, .19, 0.)
				c.beam(Vector3.UP * .1, elbow, .09, METAL)
				c.beam(elbow, Vector3(side * .66, .55, 0.), .087, METAL, .04)
				c.slab(Vector3(side * .55, .46, 0.), Vector3(.24, .23, .09), "9b6447", 0., side * .35)
				c.slab(Vector3(side * .42, 1.08, 0.), Vector3(.067, .14, .19), METAL)
			for i in 10:
				var tip := Vector3.UP * 1.44
				var a := Vector3.RIGHT.rotated(Vector3.BACK, TAU * i / 10.)
				var b := Vector3.RIGHT.rotated(Vector3.BACK, TAU * (i + 1) / 10.)
				c.beam(tip + a * .132, tip + b * .132, .035, "a97743")
		"toll_pier_pot":
			for leg in 3:
				var radial := Vector3.RIGHT.rotated(Vector3.UP, TAU * leg / 3.)
				c.beam(radial * .33, radial * .21 + Vector3.UP * .38, .056, METAL)
			c.beam(Vector3.UP * .19, Vector3.UP * .46, .23, METAL, .45, 14)
			c.beam(Vector3.UP * .46, Vector3.UP * .79, .45, "704332", .385, 14)
			c.beam(Vector3.UP * .75, Vector3.UP * .82, .43, "c17d48", .43, 14)
			c.beam(Vector3.UP * .82, Vector3.UP * .95, .416, METAL, .1, 14)
			c.beam(Vector3.UP * .95, Vector3.UP * 1.04, .094, EDGE)
			for side in [-1., 1.]:
				c.beam(Vector3(.37 * side, .67, 0.), Vector3(.55 * side, .72, 0.), .052, METAL)
				c.beam(Vector3(.55 * side, .72, -.14), Vector3(.55 * side, .72, .14), .057, EDGE)
		"toll_pier_kit":
			for i in 6:
				c.slab(Vector3.UP * (.07 + i * .092), Vector3(1.04, .085, .75), EDGE if i % 2 else OAK)
			for side in [-1., 1.]:
				c.slab(Vector3(.38 * side, .31, 0.), Vector3(.061, .61, .77), ROPE)
				var roll := Vector3(0., .65, side * .171)
				c.beam(roll + Vector3.LEFT * .45, roll + Vector3.RIGHT * .45, .162, "e8dbaf", .162, 10)
				for x in [-.24, .24]:
					c.beam(roll + Vector3.RIGHT * x, roll + Vector3.RIGHT * (x + .059), .173, "458289", .173, 10)
		"toll_pier_rivet":
			c.beam(Vector3.ZERO, Vector3.UP * .61, .41, OAK, .35, 11)
			c.beam(Vector3.UP * .46, Vector3.UP * .54, .384, METAL, .38, 11)
			c.slab(Vector3.UP * .72, Vector3(.93, .24, .59), METAL)
			for i in 2:
				c.slab(Vector3(0., .844, -.129 + i * .261), Vector3(.71, .012, .061 + i * .082), "ed8643")
			c.beam(Vector3(-.5, .072, .32), Vector3(-.18, .073, .64), .044, EDGE)
			c.slab(Vector3(-.52, .094, .31), Vector3(.16, .18, .35), METAL, .73)
		"toll_pier_stall":
			for side in [-1., 1.]:
				c.slab(Vector3(.82 * side, .99, 0.), Vector3(.11, 1.98, .11), OAK)
				c.slab(Vector3(.82 * side, 1.53, 0.), Vector3(.14, .084, .14), ROPE)
			for i in 8:
				var tint := "20616a" if i % 2 else "e1c288"
				var x := (i - 3.5) * .266
				c.slab(Vector3(x, 1.99, 0.), Vector3(1.36, .08, .266), tint, PI * .5, .19)
				c.slab(Vector3(x, 1.78, .653), Vector3(.266, .2, .053), tint)
			c.slab(Vector3.UP * .46, Vector3(1.52, .92, .72), OAK)
			c.slab(Vector3.UP * .94, Vector3(1.78, .088, .92), EDGE)
			for i in 3:
				c.beam(Vector3(.47 * (i - 1), .98, 0.), Vector3(.47 * (i - 1), 1.26, 0.), .163, ROPE, .118, 9)
		"toll_pier_bills", "toll_case_roll", "toll_case_log", "toll_case_book":
			c.slab(Vector3.UP * .46, Vector3(1.07, .9, .68), OAK)
			c.slab(Vector3.UP * .95, Vector3(1.33, .126, .84), EDGE)
			c.slab(Vector3.UP * 1.04, Vector3(.84, .059, .6), "5d3227")
			for side in [-1., 1.]:
				c.slab(Vector3(side * .19, 1.1, 0.), Vector3(.37, .06, .52), "f1deae")
				for i in 4:
					c.slab(Vector3(side * .19, 1.132, -.16 + i * .09), Vector3(.25, .01, .019), OAK)
			c.beam(Vector3(.52, 1., .26), Vector3(.52, 1.19, .26), .09, METAL)
			c.beam(Vector3(.52, 1.19, .26), Vector3(.7, 1.6, .26), .036, "edd6ba")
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
	var tint: String = ["817263", "f4b73b", "317dd9"][screen.get("ruling", 0)]
	for pennant in _pennants:
		if pennant.albedo_color != Color(tint):
			pennant.albedo_color = Color(tint)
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
