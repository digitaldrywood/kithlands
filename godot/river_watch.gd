extends RefCounted

const Carving := preload("res://wild_carving.gd")
const OAK := "795036"
const EDGE := "be8753"
const METAL := "3b4547"
const ROPE := "d1ac77"
var bounds := {}
var _landings := {}
var _leases := {}
var _open_lease := ""
var _hearth := {}
var _honey := {}
var _willows := {}
var _pipe_lamps := {}
var _lids: Array[MeshInstance3D] = []
var _lease_bounds := {}
var _signs: Array[MeshInstance3D] = []
var _pennants: Array[StandardMaterial3D] = []
var _glass: StandardMaterial3D
var _posts := {}
var _people := {}
var _shutter := ""
var _berths := {}
var _lintel: MeshInstance3D
var _line: MeshInstance3D


func marker(site: Dictionary, wood: Material) -> Node3D:
	var at := Vector3(site.x, 0., site.z)
	var piece := MeshInstance3D.new()
	piece.position = at
	piece.visibility_range_end = 42.
	var c := Carving.new(site.id)
	match site.id:
		"toll_pier_iva_drum", "toll_pier_iva_rope", "toll_pier_iva_gate", "toll_pier_iva_vent":
			var station: String = site.id.trim_prefix("toll_pier_iva_")
			if station == "drum":
				piece.position += Vector3(1.53, 0., .52)
			elif station == "gate":
				piece.position += Vector3(1.41, 0., -.46)
			elif station == "rope":
				piece.position += Vector3(.88, 0., -.65)
			_net_station(c, station)
		"toll_pier_cutting_west", "toll_pier_cutting_east":
			_willow(c, piece, site.id, wood)
		"toll_pier_knock_heath", "toll_pier_knock_ruin":
			piece.position += Vector3(1.48, 0., -.58)
			piece.material_override = wood
			_speaking_pipe(c, piece, site.id.get_slice("_", 3))
		"toll_pier_bloom_dawn", "toll_pier_bloom_dusk":
			_flowers(c, site.id == "toll_pier_bloom_dawn")
		"toll_pier_hull_north", "toll_pier_hull_south":
			c.beam(Vector3.ZERO, Vector3.UP * 1.38, .21, OAK, .185, 9)
			for row in 3:
				c.beam(Vector3.UP * (.46 + .125 * row), Vector3.UP * (.515 + .125 * row), .223, "342623", .22, 9)
			for side in [-1., 1.]:
				c.slab(Vector3(.101 * side, .87, .164), Vector3(.06, .06, .09), METAL)
			c.beam(Vector3.UP * 1.18, Vector3.UP * 1.25, .214, ROPE)
		"toll_pier_hull_rack":
			for side in [-1., 1.]:
				c.slab(Vector3(.71 * side, .31, 0.), Vector3(.16, .62, 1.), OAK)
			for row in 3:
				c.slab(Vector3(0., .67, .284 * (row - 1)), Vector3(1.78, .12, .272), EDGE)
			c.beam(Vector3.UP * .73, Vector3.UP * .742, .09, "483020")
			c.beam(Vector3(.48, .73, .21), Vector3(.48, 1.18, .21), .216, "534e48", .147, 7)
			c.rope(Vector3(.38, 1.18, .21), Vector3(.58, 1.18, .21), -.137, .026, ROPE)
		"toll_pier_hull_raft", "toll_pier_hull_deck":
			_berths[site.id] = at
			var west: bool = site.id == "toll_pier_hull_raft"
			var side := 1. if west else -1.
			for row in 6:
				c.slab(Vector3(.22 * side, .091, .271 * (row - 2.5)), Vector3(1.34, .17, .264), EDGE if row % 2 else OAK)
			for edge in [-1., 1.]:
				c.beam(Vector3(.62 * side, 0., edge * .62), Vector3(.62 * side, 1.04, edge * .62), .069, OAK)
				c.beam(Vector3(.62 * side, .82, edge * .62), Vector3(.62 * side, .93, edge * .62), .08, ROPE)
			if west:
				for row in 3:
					var from := Vector3(.62, .81, .62)
					c.rope(from, Vector3(.62, .81, -.62), .58 - row * .18, .036, ["b84f36", "317cc8", "f6eacd"][row])
			else:
				_lintel = _launch(wood)
				piece.add_child(_lintel)
			if _berths.has("toll_pier_hull_raft") and _berths.has("toll_pier_hull_deck"):
				var rope := Carving.new(site.id)
				var start: Vector3 = _berths.toll_pier_hull_raft - at + Vector3(.62, .89, -.62)
				var end: Vector3 = _berths.toll_pier_hull_deck - at + Vector3(-.62, .89, -.62)
				rope.rope(start, end, .48, .031, ROPE)
				_line = MeshInstance3D.new()
				_line.mesh = rope.finish()
				_line.material_override = wood
				_line.hide()
				piece.add_child(_line)
		"toll_pier_hull_pilot", "toll_pier_hull_mate":
			_berths[site.id] = at
			c.beam(Vector3.ZERO, Vector3.UP * 1.31, .063, OAK)
			c.slab(Vector3(0., 1.04, .15), Vector3(.19, .277, .188), "f8bd61")
			for y in [.88, 1.2]:
				c.slab(Vector3(0., y, .15), Vector3(.263, .069, .248), METAL)
			c.beam(Vector3(.19, .16, .037), Vector3(.63, .16, .037), .152, "776e50")
		"toll_pier_hull_scar", "toll_pier_hull_wreck":
			for row in 4:
				var z := (row - 1.5) * .159
				c.beam(Vector3(-.21, .07, z), Vector3(.24, .98 - .17 * row, z), .095, OAK, .068)
			for row in 3:
				c.beam(Vector3(-.51, .48 + .094 * row, .01), Vector3(.29, .48 + .094 * row, .01), .052, EDGE)
			c.rope(Vector3(-.49, .62, 0.), Vector3(-.17, .51, .26), .41, .044, "45916a")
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
		"toll_chart_line", "toll_chart_net", "toll_chart_pulley", "toll_chart_cleat", "toll_chart_brother", "toll_chart_winch", "toll_chart_raft":
			piece.position += Vector3(-1.2, 0., -.6) if site.id == "toll_chart_cleat" else Vector3(1.51, 0., -.68)
			_rescue_station(c, site.id.trim_prefix("toll_chart_"))
		"toll_chart_sight", "toll_chart_low":
			var stand := Vector3.UP * 1.24
			for i in 3:
				var leg := Vector3.RIGHT.rotated(Vector3.UP, TAU * i / 3.)
				c.beam(leg * .39 + Vector3.UP * .03, stand, .064, OAK, .045)
				c.beam(leg * .31 + Vector3.UP * .27, Vector3.UP * .56, .026, METAL)
			var axis := Vector3(-.89, -.24, .47) if site.id == "toll_chart_sight" else Vector3(.76, .17, -.65)
			c.beam(stand - axis * .46, stand + axis * .56, .094, "a27234", .156, 12)
			c.beam(stand + axis * .53, stand + axis * .61, .171, "f2c368", .171, 12)
			c.beam(stand + axis * .61, stand + axis * .62, .14, "467787", .14, 12)
			for i in 3:
				c.beam(stand - axis * (.15 * i), stand - axis * (.15 * i + .063), .142, METAL, .137, 12)
		"toll_chart_chain", "toll_chart_lift":
			c.slab(Vector3.UP * .09, Vector3(1.53, .18, 1.21), OAK)
			for side in [-1., 1.]:
				for z in [-.47, .47]:
					var start := Vector3(.63 * side, .12, z)
					c.beam(start, start + Vector3.UP * 1.97, .077, OAK)
					for y in [.31, 1.81]:
						c.beam(start + Vector3.UP * y, start + Vector3.UP * (y + .088), .098, METAL)
				c.slab(Vector3(0., 2.09, .47 * side), Vector3(1.54, .142, .16), EDGE)
				for row in 3:
					c.slab(Vector3(.648 * side, .29 + .22 * row, 0.), Vector3(.091, .17, .887), EDGE)
			c.beam(Vector3(-.59, 1.78, 0.), Vector3(.59, 1.78, 0.), .118, METAL)
			for ring in 7:
				var link := Vector3(0., .55 + ring * .182, 0.)
				var span := (Vector3.RIGHT if ring % 2 else Vector3.BACK) * .073
				for side in [-1., 1.]:
					c.beam(link + span * side, link + span * side + Vector3.UP * .208, .031, "b38347")
				c.beam(link - span, link + span, .036, METAL)
			c.beam(Vector3.UP * .14, Vector3.UP * .56, .22, METAL, .18)
			c.beam(Vector3(0., .45, .12), Vector3(.35, .9, .53), .046, ROPE)
		"toll_chart_plate", "toll_chart_tally":
			c.slab(Vector3.UP * .45, Vector3(.92, .9, .55), "495861")
			c.slab(Vector3.UP * .954, Vector3(1.07, .124, .66), "89734b")
			for side in [-1., 1.]:
				c.slab(Vector3(.223 * side, 1.285, 0.), Vector3(.414, .546, .082), "d6ac5a")
				for row in 5:
					c.slab(Vector3(.223 * side, 1.164 + .061 * row, .047), Vector3(.26, .023, .016), "6b4026")
				c.beam(Vector3(.223 * side, 1.48, .043), Vector3(.223 * side, 1.48, .062), .044, METAL)
		"toll_chart_bell":
			c.beam(Vector3.ZERO, Vector3.UP * .76, .375, "454d54", .196, 10)
			c.beam(Vector3.UP * .75, Vector3.UP * .84, .327, "e9bc62", .327, 12)
			c.beam(Vector3(-.14, .91, 0.), Vector3(.24, 1.76, 0.), .063, OAK)
			c.beam(Vector3(.07, 1.79, 0.), Vector3(.376, 1.66, 0.), .144, "c6a362", .136, 8)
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
	if site.id in ["toll_pier_hull_wreck", "toll_pier_hull_rack"]:
		var shelter := MeshInstance3D.new()
		shelter.mesh = _booth(site.id == "toll_pier_hull_wreck")
		shelter.material_override = wood
		shelter.visibility_range_end = 42.
		shelter.hide()
		piece.add_child(shelter)
		_leases[site.id] = shelter
	piece.mesh = c.finish()
	piece.material_override = wood
	bounds[site.id] = piece.transform * piece.get_aabb()
	if _leases.has(site.id):
		_lease_bounds[site.id] = bounds[site.id]
	return piece


func _rescue_station(c, kind: String) -> void:
	const RED := "c54b32"
	const BRASS := "e7b95c"
	const BLUE := "388e93"
	if kind == "raft":
		c.crag(Vector3(0., -.09, 0.), Vector3(1.46, .23, 1.69), ["305353", "446968"], 13, .93)
		for side in [-1., 1.]:
			var snag := Vector3(.86 * side, .04, -.65 * side)
			c.beam(snag, snag + Vector3(.05, .53, .18), .106, OAK, .071)
			c.beam(snag + Vector3(.02, .23, .07), snag + Vector3(-.32 * side, .45, .16), .069, EDGE, .04)
			for n in 4:
				var tip := snag + Vector3(.11 * n * side, .52 + .12 * (n % 3), -.09 * n)
				c.beam(snag, tip, .024, "849040", .015, 4)
				c.beam(tip, tip + Vector3.UP * .19, .042, "b87c38")
		for i in 5:
			c.slab(Vector3((i - 2) * .23, .21, 0.), Vector3(.223, .135, 1.95), "437875" if i % 2 else "396762")
		for end in [-.72, .72]:
			c.slab(Vector3(0., .31, end), Vector3(1.2, .08, .145), OAK)
			c.slab(Vector3(-.34, .37, end), Vector3(.52, .046, .074), METAL)
			c.beam(Vector3(-.58, .39, end - .1), Vector3(-.58, .39, end + .1), .047, BRASS)
		c.beam(Vector3(.42, .24, .27), Vector3(.42, .43, .27), .064, BRASS, .113)
		c.rope(Vector3(.42, .36, .27), Vector3(.91, .06, -.91), .115, .031, ROPE)
		c.crag(Vector3(0., .27, -.31), Vector3(.37, .31, .34), [RED, "a13426", "8a3525"], 9, .54)
		c.rope(Vector3(-.28, .49, -.16), Vector3(.31, .49, -.12), .09, .032, ROPE)
		c.beam(Vector3(-.3, .32, .19), Vector3(.23, .32, .54), .026, EDGE)
		c.beam(Vector3(.24, .3, .55), Vector3(.24, .35, .55), .073, EDGE, .096)
		return
	if kind in ["net", "line", "brother"]:
		for side in [-1., 1.]:
			var base := Vector3(.81 * side, 0., 0.)
			c.slab(base + Vector3.UP * .083, Vector3(.36, .17, .84), OAK)
			c.beam(base, base + Vector3.UP * 1.87, .089, OAK)
			c.beam(base + Vector3.UP * 1.51, base + Vector3.UP * 1.72, .105, BLUE)
		c.beam(Vector3(-.99, 1.78, 0.), Vector3(.99, 1.78, 0.), .094, EDGE)
		if kind == "net":
			for i in 8:
				var x := -.735 + i * .21
				c.beam(Vector3(x, 1.78, 0.), Vector3(x * .85, .41, .14), .018, ROPE, -1., 4)
				c.beam(Vector3(x * .85, .41, .14), Vector3(x * .85, .27, .14), .06, METAL)
			for i in 7:
				var end := Vector3(.735 - i * .018, 1.66 - i * .2, .015 + i * .02)
				c.beam(Vector3(-end.x, end.y, end.z), end, .021, ROPE, -1., 4)
			c.slab(Vector3(.6, 1.52, .1), Vector3(.21, .56, .05), RED)
		elif kind == "line":
			for depth in [0., .08]:
				c.rope(Vector3(-.81, 1.72, depth), Vector3(.81, 1.72, depth), .87, .042, ROPE)
			for i in 6:
				var u := (i - 2.5) * .25
				c.slab(Vector3(u, .85 + u * u * 1.3, .052), Vector3(.125, .148, .19), RED if i == 0 else BRASS)
			c.rope(Vector3(-.81, 1.73, 0.), Vector3(-.38, .15, .47), .27, .046, ROPE)
		else:
			for i in 3:
				var end := Vector3(-.5 + i * .48, 1.76, .07)
				c.rope(end, end + Vector3(.15, 0., .11), 1.32 - i * .31, .036, ROPE)
				c.slab(end + Vector3.DOWN * .18, Vector3(.18, .27, .06), RED if i == 2 else BLUE)
		return
	if kind == "cleat":
		c.beam(Vector3.ZERO, Vector3.UP * .97, .216, OAK)
		c.beam(Vector3(-.66, .92, 0.), Vector3(.66, .92, 0.), .093, METAL)
		for i in 5:
			c.beam(Vector3.UP * (.41 + i * .087), Vector3.UP * (.49 + i * .087), .256, RED if i == 4 else ROPE)
		c.rope(Vector3(0., .72, .26), Vector3(.86, .055, .69), .16, .039, ROPE)
		return
	for side in [-1., 1.]:
		var foot := Vector3(side * .47, 0., 0.)
		c.slab(foot + Vector3.UP * .095, Vector3(.23, .19, 1.18), OAK)
		c.slab(foot + Vector3.UP * .56, Vector3(.122, 1.06, .23), EDGE)
		c.beam(foot + Vector3.UP * .9, foot * 1.2 + Vector3.UP * .9, .404, METAL, -1., 14)
		for i in 6:
			var angle := i * TAU / 6.
			var hub := foot * 1.22 + Vector3.UP * .9
			c.beam(hub, hub + Vector3(0., cos(angle), sin(angle)) * .367, .036, BRASS)
	for i in 11:
		c.beam(Vector3(-.44 + i * .08, .9, 0.), Vector3(-.361 + i * .08, .9, 0.), .287, ROPE if kind == "pulley" else BLUE, -1., 12)
	c.beam(Vector3(-.68, .9, 0.), Vector3(.72, .9, 0.), .087, BRASS)
	c.beam(Vector3(.69, .9, 0.), Vector3(.69, 1.41, .22), .062, METAL)
	c.beam(Vector3(.69, 1.41, .22), Vector3(.97, 1.41, .22), .071, RED)
	if kind == "winch":
		c.beam(Vector3(-.47, 1., 0.), Vector3(-.47, 1.87, 0.), .067, OAK)
		c.beam(Vector3(-.47, 1.85, 0.), Vector3(.16, 1.85, 0.), .055, METAL)
		c.beam(Vector3(.03, 1.49, 0.), Vector3(.03, 1.84, 0.), .223, BRASS, .106, 12)


func _net_station(c, kind: String) -> void:
	var copper := "ce7840"
	var faded := "467678"
	var tar := "402c25"
	if kind == "rope":
		c.beam(Vector3.ZERO, Vector3.UP * 1.72, .156, OAK, .123, 9)
		for i in 3:
			var hook := Vector3(0., .46 + .44 * i, .17)
			c.slab(hook, Vector3(.35, .19, .1), METAL)
			c.beam(hook, hook + Vector3(0., -.07, .25), .045, copper)
			c.beam(hook + Vector3(0., -.07, .25), hook + Vector3(0., .08, .28), .045, copper)
		for i in 5:
			var y := .08 + .066 * i
			c.beam(Vector3(0., y, 0.), Vector3(0., y + .061, 0.), .38 - i * .023, ROPE, -1., 12)
		c.rope(Vector3(.25, .29, .15), Vector3(0., 1.32, .35), .22, .028, ROPE)
		c.rope(Vector3(0., 1.32, .35), Vector3(-.49, .58, .16), .2, .028, ROPE)
		c.beam(Vector3(-.49, .36, .16), Vector3(-.49, .63, .16), .13, copper, .09)
		return
	if kind == "vent":
		for side in [-1., 1.]:
			c.crag(Vector3(.69 * side, .06, 0.), Vector3(.32, .33, .44), ["5b5951", "746956", "5c624a"])
		c.beam(Vector3(0., -.09, .28), Vector3(0., .037, .28), .79, "2b5451", .7, 11)
		c.arch(Vector3(0., .35, 0.), .49, .21, .62, ["776653", "93816b", "685953"], 11)
		c.slab(Vector3(0., .35, 0.), Vector3(1.37, .7, .55), tar)
		c.beam(Vector3(0., .35, 0.), Vector3(0., .35, .28), .48, "152d2d", -1., 14)
		for i in range(-2, 3):
			var x := .18 * i
			c.beam(Vector3(x, .03, .32), Vector3(x, .35 + sqrt(.24 - x * x), .32), .031, METAL)
			c.rope(Vector3(x, .45, .34), Vector3(x + .088, .04, .58), .14, .022, "779642")
		c.slab(Vector3(0., .42, .35), Vector3(1.27, .095, .06), copper)
		return
	var drum := kind == "drum"
	for side in [-1., 1.]:
		var x: float = side * .73
		c.slab(Vector3(x, .1, 0.), Vector3(.22, .2, .86), tar)
		c.beam(Vector3(x, 0., 0.), Vector3(x, 1.15, 0.), .122, OAK)
		c.beam(Vector3(x, .93, 0.), Vector3(x, 1.02, 0.), .133, copper)
		if drum:
			c.beam(Vector3(x * .67, .76, 0.), Vector3(x * .79, .76, 0.), .44, EDGE, -1., 14)
	if drum:
		c.beam(Vector3(-.92, .76, 0.), Vector3(1., .76, 0.), .081, METAL)
		for i in 13:
			var x := -.49 + .075 * i
			c.beam(Vector3(x, .76, 0.), Vector3(x + .073, .76, 0.), .34, faded if i % 3 else ROPE, -1., 12)
		c.beam(Vector3(.98, .76, 0.), Vector3(.98, 1.05, .2), .047, METAL)
		c.beam(Vector3(.98, 1.05, .2), Vector3(1.21, 1.05, .2), .06, EDGE)
		for i in 6:
			var x := -.4 + i * .16
			c.rope(Vector3(x, .81, .33), Vector3(x * 1.23, .03, .78), .23, .012, ROPE)
		for i in 4:
			var z := .36 + .096 * i
			c.rope(Vector3(-.47, .72 - .19 * i, z), Vector3(.47, .72 - .19 * i, z), .053, .013, faded)
	else:
		for i in 3:
			c.slab(Vector3(0., .28 + .2 * i, 0.), Vector3(1.42, .175, .105), faded if i != 1 else OAK)
		c.rope(Vector3(-.74, 1.1, 0.), Vector3(.74, 1.1, 0.), .15, .028, ROPE)
		for i in 5:
			var x := (i - 2) * .265
			var y := .95 + .28 * x * x
			c.beam(Vector3(x, y - .12, 0.), Vector3(x, y + .065, 0.), .086, copper if i % 2 else ROPE)


func _speaking_pipe(c, piece: MeshInstance3D, route: String) -> void:
	var brass := "d39347"
	var verdigris := "36736a"
	var stone := "72685e"
	c.slab(Vector3.UP * .12, Vector3(1.22, .33, .89), stone)
	c.slab(Vector3.UP * .34, Vector3(1.04, .16, .76), "ab9579")
	c.beam(Vector3.UP * .4, Vector3.UP * 1.45, .158, verdigris, .14, 12)
	for y in [.47, .62, 1.21]:
		c.beam(Vector3.UP * y, Vector3.UP * (y + .062), .18, brass, .18, 12)
	var neck := Vector3(0., 1.45, .18)
	var mouth := Vector3(0., 1.61, .49)
	var axis := (mouth - neck).normalized()
	c.beam(Vector3.UP * 1.32, neck, .148, verdigris, .14, 12)
	c.beam(neck, mouth, .13, brass, .306, 16)
	c.beam(mouth, mouth + axis * .04, .335, "ffc574", .335, 16)
	c.beam(mouth + axis * .042, mouth + axis * .048, .276, "352627", .276, 16)
	c.beam(Vector3(-.41, .44, .1), Vector3(-.23, 1.02, .1), .04, OAK)
	c.beam(Vector3(-.34, 1.04, .1), Vector3(-.13, .98, .1), .082, METAL)
	var post := Vector3(.87, .43, .1)
	c.beam(Vector3(.14, .49, .1), post, .071, verdigris)
	c.beam(Vector3(.35, .42, .1), post + Vector3.UP * .32, .042, brass)
	c.beam(post, post + Vector3.UP * .36, .062, METAL)
	c.slab(post + Vector3.UP * .38, Vector3(.27, .06, .27), brass)
	var light := Carving.new(route)
	light.beam(Vector3.ZERO, Vector3.UP * .34, .15, "ffcf68", .15, 8)
	c.beam(post + Vector3.UP * .75, post + Vector3.UP * .91, .205, verdigris, .04, 8)
	for side in [-1., 1.]:
		var rail: Vector3 = post + Vector3.RIGHT * .15 * side
		c.beam(rail + Vector3.UP * .39, rail + Vector3.UP * .75, .021, brass)
	var lamp := _fitting(piece, light, post + Vector3.UP * .41)
	var glass := StandardMaterial3D.new()
	glass.albedo_color = Color("fff0af")
	glass.emission_enabled = true
	glass.emission = Color("ffac42")
	glass.emission_energy_multiplier = 1.75
	lamp.material_override = glass
	_pipe_lamps[route] = lamp


func passage(route: String) -> void:
	for key in _pipe_lamps:
		_pipe_lamps[key].visible = key == route


func fry_window(bank: String, wood: Material) -> MeshInstance3D:
	var rack := MeshInstance3D.new()
	var c := Carving.new(bank)
	for x in [-.43, .43]:
		var foot := Vector3(x, 0., 0.)
		c.beam(foot - Vector3.UP * .38, foot + Vector3.UP * 1.17, .061, OAK)
		c.beam(foot + Vector3.UP * .87, foot + Vector3.UP * 1.04, .074, ROPE)
		for i in 5:
			var knot := foot + Vector3.UP * (.08 + .12 * i)
			c.rope(knot, knot + Vector3(.32 * signf(x), -.03, .5), .038, .013, ROPE)
	c.beam(Vector3(-.58, .96, 0.), Vector3(.58, .96, 0.), .063, EDGE)
	c.beam(Vector3(-.76, .06, .5), Vector3(.76, .06, .5), .046, OAK)
	for i in 3:
		var base := Vector3((i - 1) * .26, .07, 0.)
		c.beam(base, base + Vector3.UP * .69, .108, "469faa", .093, 12)
		c.beam(base + Vector3(0., .08, .105), base + Vector3(0., .63, .095), .016, "bbf1de")
		for y in [.04, .64]:
			var band: Vector3 = base + Vector3.UP * y
			c.beam(band, band + Vector3.UP * .05, .123, "cc9149", .123, 12)
		c.beam(base + Vector3.UP * .7, base + Vector3.UP * .89, .019, ROPE)
	rack.mesh = c.finish()
	rack.material_override = wood
	rack.visibility_range_end = 32.
	rack.hide()
	return rack


func _willow(c, piece: MeshInstance3D, id: String, wood: Material) -> void:
	if id.ends_with("_west"):
		c.beam(Vector3.ZERO, Vector3.UP * .73, .42, OAK, .58, 14)
		for i in 12:
			var at := Vector3.UP * (.06 + .057 * i)
			c.beam(at, at + Vector3.UP * .036, .46 + .013 * i, EDGE if i % 3 else ROPE, -1., 14)
		for i in 12:
			var side := Vector3.RIGHT.rotated(Vector3.UP, TAU * i / 12.)
			c.beam(side * .44, side * .61 + Vector3.UP * .75, .024, OAK)
		c.arch(Vector3.UP * .73, .54, .046, .07, [EDGE, ROPE])
		c.slab(Vector3(.7, .09, .31), Vector3(.46, .18, .23), "b55a39", .3)
	else:
		for end in [-.61, .61]:
			for side in [-.38, .38]:
				var base := Vector3(end, 0., side)
				c.beam(base, base + Vector3.UP * 1.01, .069, OAK)
			c.beam(Vector3(end,.93,-.47), Vector3(end,.93,.47), .075, EDGE)
		for i in 7:
			c.slab(Vector3((i-3)*.19, .45, 0.), Vector3(.18, .084, .86), EDGE)
		for side in [-.43, .43]:
			for y in [.59, .79]:
				c.slab(Vector3(0., y, side), Vector3(1.32,.155,.06), OAK)
	var tree := Carving.new(id)
	var trunk := Vector3(.06, 1.66, .03)
	tree.beam(Vector3.ZERO, trunk, .13, OAK, .065)
	for i in 7:
		var axis := Vector3.RIGHT.rotated(Vector3.UP, 2.4 * i)
		var top := trunk + axis * (.48 + .064 * i) + Vector3.UP * (.89 - .1 * i)
		tree.beam(trunk, top, .047, OAK, .016)
		for j in 4:
			var start := top + axis.cross(Vector3.UP) * (.088 * j - .13)
			tree.beam(top, start + Vector3.UP * .025, .018, "7e923d")
			var tip := start + axis * .15 - Vector3.UP * (.4 + .19 * ((j + i) % 4))
			tree.beam(start, tip, .028, "658638", .007, 4)
			for k in 5:
				var stem := start.lerp(tip, k * .19)
				var leaf := stem + axis.rotated(Vector3.UP, 1.1 if k % 2 else -1.1) * .14 - Vector3.UP * .23
				var mid := stem.lerp(leaf, .42)
				var side := axis * .05
				tree.quad(stem, mid + side, leaf, mid - side, "94ad4c")
				tree.quad(stem, mid - side, leaf, mid + side, "779539")
	var crown := MeshInstance3D.new()
	crown.mesh = tree.finish()
	crown.material_override = wood
	crown.position.x = -.91 if id.ends_with("_west") else .98
	crown.visibility_range_end = 42.
	crown.hide()
	piece.add_child(crown)
	_willows[id] = crown


func planted(site: String) -> void:
	for id in _willows:
		_willows[id].visible = id == site


func _flowers(c, white: bool) -> void:
	var tint := "fff8dd" if white else "709dff"
	var lower := "f3cd7f" if white else "393784"
	for i in 7:
		var angle := i * 2.4
		var stem := Vector3(.195 * sqrt(float(i)), 0., 0.).rotated(Vector3.UP, angle)
		var top := stem * 1.2 + Vector3.UP * (1.35 - i * .093)
		c.beam(stem, top, .028, "4c7731", .016, 5)
		for j in 3:
			var base := stem.lerp(top, .19 + j * .19)
			var mid := Vector3(.185, .155, 0.).rotated(Vector3.UP, angle + j * 2.1)
			var width := mid.cross(Vector3.UP) * .52
			c.quad(base, base + mid - width, base + mid * 1.92, base + mid + width, "6e9d43")
			c.quad(base, base + mid + width, base + mid * 1.92, base + mid - width, "467838")
		var up := Vector3.UP if white else Vector3(.46, -.8, .2).rotated(Vector3.UP, angle).normalized()
		if not white:
			c.beam(top, top + up * -.13, .021, "5c7b36")
			top -= up * .13
		var across := up.cross(Vector3.BACK).normalized()
		c.beam(top, top + up * .115, .071, lower, .09, 7)
		c.beam(top + up * .092, top + up * .202, .051, "ffc83b", .044, 7)
		for p in 7:
			var ray := across.rotated(up, TAU * p / 7.)
			var tip := top + up * .156 + ray * (.198 if white else .155)
			var mid := top + up * .077 + ray * .122
			var radius := up.cross(ray) * .096
			c.quad(top, mid + radius, tip, mid - radius, tint)
			c.quad(top, mid - radius, tip, mid + radius, tint)


func apiary(site: Dictionary, wood: Material) -> Node3D:
	var piece := MeshInstance3D.new()
	piece.material_override = wood
	piece.position = Vector3(site.x + 1.56, 0., site.z - .55)
	piece.visibility_range_end = 33.
	var bench := Carving.new("honeyhill")
	for side in [-1., 1.]:
		bench.slab(Vector3(side * .48, .24, 0.), Vector3(.15, .52, .61), OAK)
	bench.slab(Vector3.UP * .53, Vector3(1.46, .106, .88), EDGE)
	piece.mesh = bench.finish()
	var hive := Carving.new("honey box")
	for i in 4:
		hive.slab(Vector3.UP * (.72 + i * .279), Vector3(.914, .262, .715), "d99539" if i % 2 else "ffe0a1")
		hive.slab(Vector3(0., .72 + i * .279, .366), Vector3(.33, .056, .064), "5b3523")
	for side in [-1., 1.]:
		hive.slab(Vector3(.287 * side, 1.806, 0.), Vector3(.672, .112, .98), "395855", 0., -.361 * side)
	var orchard := Carving.new("grafts")
	for i in 3:
		var pot := Vector3((i - 1) * .461, .59, 0.)
		orchard.beam(pot, pot + Vector3.UP * .342, .135, "ba6245", .215, 8)
		orchard.beam(pot + Vector3.UP * .324, pot + Vector3.UP * 1.07, .044, OAK)
		for j in 6:
			var end := pot + Vector3.UP * (.612 + j * .101) + Vector3(.211, 0., 0.).rotated(Vector3.UP, 2.4 * j)
			orchard.beam(pot + Vector3.UP * (.46 + j * .1), end, .087, "79a052", .013, 5)
			orchard.beam(end, end + Vector3.DOWN * .1, .062, "d94f2d", .044, 7)
	_honey.hive = _fitting(piece, hive, Vector3.ZERO)
	_honey.orchard = _fitting(piece, orchard, Vector3.ZERO)
	bounds[site.id] = AABB(piece.position - Vector3(.74, 0., .53), Vector3(1.48, 2., 1.06))
	return piece


func bloom(choice: String) -> void:
	for key in _honey:
		_honey[key].visible = key == choice


func works(site: Dictionary, wood: Material) -> Node3D:
	var piece := MeshInstance3D.new()
	piece.material_override = wood
	piece.position = Vector3(site.x + .35, 0., site.z - 1.47)
	piece.visibility_range_end = 38.
	var c := Carving.new(site.id)
	if site.id == "toll_pier_ember_flue":
		c.slab(Vector3.UP * .27, Vector3(2.36, .63, .74), "615b55")
		for i in 3:
			var at := Vector3((i - 1) * .74, .55, 0.)
			c.beam(at, at + Vector3.UP * .81, .277, METAL, .225, 10)
			for h in [.01, .55, .79]:
				c.beam(at + Vector3.UP * h, at + Vector3.UP * (h + .077), .284, "b07840", .284, 10)
			c.beam(at + Vector3.UP * .87, at + Vector3.UP * .89, .198, "ffa22f", .198, 10)
			var lid := Carving.new("damper")
			lid.beam(Vector3.ZERO, Vector3.UP * .087, .294, METAL, .243, 10)
			lid.slab(Vector3(0., .089, .178), Vector3(.103, .084, .457), EDGE)
			_lids.append(_fitting(piece, lid, at + Vector3.UP * .9))
	else:
		for side in [-1., 1.]:
			var post := Vector3(side * 1.18, -.13, -.48)
			c.beam(post, post + Vector3.UP * 2.55, .107, OAK)
			c.beam(post + Vector3.UP * 1.63, post + Vector3(0., 2.28, .96), .066, EDGE)
			for row in 5:
				c.slab(Vector3(.61 * side, 2.61, -.49 + .28 * row), Vector3(1.47, .121, .267), "57614c" if row % 2 else "455547", 0., -.37 * side)
		for row in 12:
			c.slab(Vector3(0., .096 + .187 * row, -.55), Vector3(2.47, .175, .143), OAK)
		c.slab(Vector3.UP * .42, Vector3(2.18, .91, .89), "675449")
		for col in 5:
			c.slab(Vector3((col - 2) * .401, .18, .459), Vector3(.385, .26, .1), "90644f")
		c.slab(Vector3(0., .56, .466), Vector3(.69, .363, .062), METAL)
		for i in 4:
			c.slab(Vector3((i - 1.5) * .127, .564, .503), Vector3(.073, .18, .019), "ff8b30")
		var tray := Carving.new("seed bench")
		var grate := Carving.new("kitchen")
		for i in 8:
			grate.slab(Vector3((i - 3.5) * .26, .05, 0.), Vector3(.08, .1, .94), METAL)
			var pot := Vector3((i % 4 - 1.5) * .485, .01, -.22 if i < 4 else .21)
			tray.beam(pot, pot + Vector3.UP * .246, .115, "b35939", .185)
			tray.beam(pot + Vector3.UP * .24, pot + Vector3.UP * .257, .148, "472f1a")
			for j in 3:
				var leaf := Vector3(.183, .174, 0.).rotated(Vector3.UP, TAU * j / 3. + i)
				tray.beam(pot + Vector3.UP * .25, pot + Vector3.UP * .25 + leaf, .059, "9bb44c" if j == 1 else "568847", .009, 4)
		for x in [-.52, .47]:
			var pan := Vector3(x, .107, .02)
			grate.beam(pan, pan + Vector3.UP * .423, .227, "373d41", .345, 12)
			grate.beam(pan + Vector3.UP * .41, pan + Vector3.UP * .465, .367, "b47745", .367, 12)
			grate.beam(pan + Vector3.UP * .465, pan + Vector3.UP * .471, .316, "d09744", .316, 12)
		_hearth.seeds = _fitting(piece, tray, Vector3.UP * .88)
		_hearth.grate = _fitting(piece, grate, Vector3.UP * .88)
	piece.mesh = c.finish()
	bounds[site.id] = piece.transform * piece.get_aabb()
	return piece


func _fitting(parent: MeshInstance3D, kit, at: Vector3) -> MeshInstance3D:
	var part := MeshInstance3D.new()
	part.position = at
	part.mesh = kit.finish()
	part.material_override = parent.material_override
	part.visibility_range_end = parent.visibility_range_end
	part.hide()
	parent.add_child(part)
	return part


func warmth(plan: String, vents: int) -> void:
	for key in _hearth:
		_hearth[key].visible = key == plan
	for i in _lids.size():
		_lids[i].visible = (vents & (1 << i)) == 0


func lease(site: String) -> void:
	if site == _open_lease:
		return
	_open_lease = site
	for key in _leases:
		var booth: MeshInstance3D = _leases[key]
		booth.visible = key == site
		var extent: AABB = _lease_bounds[key]
		if booth.visible:
			extent = extent.merge(booth.get_parent().transform * booth.transform * booth.get_aabb())
		bounds[key] = extent


func _booth(rest: bool) -> ArrayMesh:
	var c := Carving.new("willowbank")
	var canvas := "377b79" if rest else "ad4e32"
	for side in [-1., 1.]:
		var post := Vector3(1.12 * side, 0., -.67)
		c.beam(post, post + Vector3.UP * 2.29, .073, OAK)
		c.beam(post + Vector3.UP * 1.8, post + Vector3(0., 2.07, .86), .052, EDGE)
		c.beam(post + Vector3(0., 2.26, -.19), post + Vector3(0., 2.02, 1.38), .057, EDGE)
		for y in [.15, 1.82, 2.19]:
			c.beam(post + Vector3.UP * y, post + Vector3.UP * (y + .09), .086, ROPE)
	for i in 9:
		var x := (i - 4) * .289
		var dye := canvas if i % 3 else "e6ca94"
		c.slab(Vector3(x, 2.19, -.09), Vector3(1.62, .055, .29), dye, -PI / 2., -.155)
		c.slab(Vector3(x, 2., .704), Vector3(.29, .171 + .046 * (i % 2), .042), dye)
	if rest:
		var stove := Vector3(-.78, 0., .12)
		c.beam(stove, stove + Vector3.UP * .78, .31, METAL, .245, 10)
		for y in [.09, .64, .79]:
			c.beam(stove + Vector3.UP * y, stove + Vector3.UP * (y + .056), .329, "995535", .329, 10)
		c.beam(stove + Vector3.UP * .8, stove + Vector3.UP * 2.83, .105, METAL)
		c.beam(stove + Vector3.UP * 2.79, stove + Vector3.UP * 2.91, .211, METAL, .075)
		c.slab(stove + Vector3(0., .41, .269), Vector3(.346, .27, .077), "f57729")
		for bar in 4:
			c.slab(stove + Vector3((bar - 1.5) * .088, .41, .314), Vector3(.034, .28, .035), METAL)
		for row in 3:
			c.slab(Vector3(.74, .18 + row * .32, -.29), Vector3(.64, .264, .54), [OAK, "945136", canvas][row])
			c.slab(Vector3(.74, .18 + row * .32, -.29), Vector3(.13, .278, .561), ROPE)
	else:
		for row in 5:
			c.slab(Vector3(0., 1.11 + .154 * row, -.632), Vector3(2.19, .145, .081), OAK)
		for i in 4:
			var grip := Vector3((i - 1.5) * .45, 1.24, -.538)
			c.beam(grip, grip + Vector3.UP * .417, .036, EDGE)
			c.slab(grip + Vector3.UP * .391, Vector3(.27, .132, .106), METAL, 0., -.14)
	return c.finish()


func _launch(wood: Material) -> MeshInstance3D:
	var ship := MeshInstance3D.new()
	var c := Carving.new("Lintel")
	for row in 13:
		var z := (row - 6.) * .307
		var width := 1.6 - .235 * maxf(0., absf(row - 6.) - 3.)
		c.slab(Vector3(0., .13, z), Vector3(width, .38, .307), OAK)
		c.slab(Vector3(0., .348, z), Vector3(width, .076, .294), EDGE)
		for side in [-1., 1.]:
			c.slab(Vector3(width * .5 * side, .41, z), Vector3(.112, .51, .314), "235666")
			c.slab(Vector3(width * .5 * side, .684, z), Vector3(.132, .064, .317), ROPE)
	for z in [-1.18, 1.18]:
		c.slab(Vector3(0., .514, z), Vector3(1.34, .1, .295), EDGE)
	c.beam(Vector3.UP * .38, Vector3.UP * 2.16, .079, OAK)
	c.slab(Vector3(.277, 1.88, 0.), Vector3(.544, .395, .066), "cd8841")
	c.slab(Vector3(.277, 1.88, .001), Vector3(.547, .116, .074), "f4e5b8")
	ship.mesh = c.finish()
	ship.material_override = wood
	ship.position = Vector3(-1.95, 0., 1.67)
	ship.hide()
	return ship


func _barge(stage: int, residents: Node3D) -> void:
	if _line:
		_line.visible = stage >= 1
	if not _lintel:
		return
	_lintel.visible = stage >= 2
	if stage < 2:
		return
	for role in ["pilot", "mate"]:
		var key: String = "toll_pier_hull_" + role
		if not _berths.has(key):
			continue
		var site: String = "toll_pier_hull_deck" if stage == 3 else key
		var at: Vector3 = _berths[site] + Vector3(.62, 0., (.72 if role == "mate" else -.72) if stage == 3 else 0.)
		_post(residents, key, "Clerk" if role == "mate" else "Warden", at, site)
		_people[key].talk_site = site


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
	_barge(screen.get("barge", 0), residents)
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
