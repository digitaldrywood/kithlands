extends "res://wild_carving.gd"
## Refuge architecture. Coordinates are local to the existing fixtures in
## art/origin_courts.py. Nothing new stands on either central aisle.
const BRASS := "c78d48"
const IVORY := "f2dbc0"
const BEAM := "603729"
const BAND := "413440"


var _lamps: Array[OmniLight3D] = []

enum Finish { STONE = 0, OAK = 1, ALLOY = 2, ICE = 3, PETAL = 4, LAMP = 6, LINEN = 7, NACRE = 8, IRON = 13 }


func quad(a: Vector3, b: Vector3, c: Vector3, d: Vector3, color: String) -> void:
	var surface := Finish.STONE
	match color:
		BEAM, "6d5246", "63504a", "536244", "535638", "654632", "6a4935", "543928", "673d25", "634632":
			surface = Finish.OAK
		BRASS, "986530", "a98c50", "be9949", "bba88c", "876448":
			surface = Finish.ALLOY
		BAND, "394456", "4f5866":
			surface = Finish.IRON
		IVORY, "457b88", "68a9a3", "80bec2", "578895":
			surface = Finish.NACRE
		"7195b6", "6d7a9c", "accfdf", "aed5eb":
			surface = Finish.ICE
		"bf6535", "e5bf82", "b45b36", "d4a065", "8f3f30", "334c41":
			surface = Finish.LINEN
		"72f9ff", "ffac43", "79f5ff", "ffce77", "8bf8bf":
			surface = Finish.LAMP
		"48643d", "5a7538", "718345", "b76183", "dda1b6", "e7c1ca", "55653e", "92a462":
			surface = Finish.PETAL
	super.quad(a, b, c, d, color)
	for i in range(_texcoords.size(), _points.size()):
		_texcoords.append(Vector2(surface, 0.))


func _fringe(a: Vector3, b: Vector3, tip: Vector3, tint: String) -> void:
	quad(a, b, tip, a, tint)
	_texcoords[-1].y = 1.


static func build(region: Node3D, id: String, square: Vector2) -> Array[OmniLight3D]:
	var work := new(id + "-market")
	match id:
		"fenn":
			work._apothecary()
		"rook":
			work._drying_kiln()
		"vara":
			work._obelisk()
		"sol":
			work._cloister()
		"brin":
			work._derrick()
		"alden":
			work._bakery()
		"mira":
			work._trellis()
		"kest":
			work._windsock()
		"oren":
			work._willow()
		_:
			return []
	# One static surface per streamed homeland. Use the regional cutaway
	# shader so an orbit behind a canopy never hides the leader.
	var model := MeshInstance3D.new()
	model.name = id + "Market"
	model.position = Vector3(square.x, 0., square.y)
	model.mesh = work.finish()
	model.material_override = region.materials.Market
	model.visibility_range_end = 30.
	for light in work._lamps:
		model.add_child(light)
	region._scenery(model)
	return work._lamps


static func hearth(region: Node3D, site: String, kettle: Transform3D) -> void:
	var work := new(site)
	work._cookfire(site.trim_suffix("_camp"))
	var rack := MeshInstance3D.new()
	rack.name = site + "_rack"
	rack.mesh = work.finish()
	rack.material_override = region.materials.Market
	rack.transform = kettle
	rack.visibility_range_end = 24.
	region._scenery(rack)


func _cookfire(place: String) -> void:
	var bar := Vector3(0., 1.81, -.19)
	var shaft := BAND if place == "clinker" else "536244" if place == "rowan" else BEAM
	var trim := "bba88c" if place == "rime" else BRASS
	beam(bar - X * .59, bar + X * .59, .048, shaft, -1., 7)
	for side: float in [-1., 1.]:
		var ankle := X * side * .495
		var tenon := bar + X * side * .42
		for z: float in [-.44, .32]:
			var foot := ankle + Z * z
			beam(foot - Y * .09, tenon + Y * .12, .047, shaft, .034)
			beam(foot - Y * .07, foot.lerp(tenon, .09), .066, BAND, .055)
		for shift: float in [-.058, .058, .117]:
			var ring := tenon + X * shift * side
			beam(ring, ring + X * side * .022, .06, trim)
		var grip := X * side * .29 + Y * .69
		beam(grip, grip + X * side * .08, .045, trim)
		beam(grip + X * side * .08, grip + X * side * .04 + Y * .095, .024, BAND)
		beam(grip + X * side * .04 + Y * .095, grip + Y * .058, .024, BAND)
	for i in 16:
		var a := TAU * i / 16.
		var b := a + TAU / 16.
		beam(Y * .775 + Vector3(cos(a), 0, sin(a)) * .279, Y * .775 + Vector3(cos(b), 0, sin(b)) * .279, .018, trim, -1., 4)
	var spoon := Vector3(.47, 1.24, -.045)
	beam(Vector3(.08, .765, .03), spoon, .025, "654632", .035)
	beam(spoon, spoon + Vector3(.033, .04, 0.), .044, trim)
	match place:
		"reach", "coal_bunks":
			var board := bar - Y * .54
			slab(board, Vector3(.83, .046, .28), "654632")
			for side: float in [-1., 1.]:
				var hook := bar + X * side * .36
				for edge: float in [-1., 1.]:
					beam(hook, hook - Y * .56 + Z * edge * .12, .011, "d4a065", -1., 4)
				if place == "coal_bunks" and side > 0.:
					_hanging_pear(bar + X * .17, .21)
				else:
					var loaf := board + X * side * .176 + Y * .022
					crag(loaf, Vector3(.159, .139, .12), ["bf6535", "e5bf82", "d4a065"], 10)
					for score in 3:
						var cut := loaf + X * (score - 1) * .059 + Y * .139
						beam(cut - Z * .051, cut + Z * .051 + X * .027, .013, "986530", -1., 4)
		"salt":
			for side: float in [-1., 1.]:
				var hook := bar + X * side * .228
				beam(hook, hook - Y * .194, .014, BAND)
				_smoked_fish(hook - Y * .112, side)
			for i in 4:
				var scale := bar - Y * (.17 + .115 * i)
				beam(scale, scale + Y * .17, .009, "986530")
				beam(scale, scale - Y * .072, .098, "d99a77", .076, 8)
				beam(scale, scale - Y * .019, .103, IVORY, .099, 8)
		"mint", "coal_dorm":
			var balance := bar - Y * .205
			beam(bar, balance, .018, BAND)
			beam(balance - X * .33, balance + X * .33, .029, BRASS)
			for side: float in [-1., 1.]:
				var hook := balance + X * side * .23
				var pan := hook - Y * (.36 if place == "mint" else .45 + side * .07)
				for i in 3:
					beam(hook, pan + Z.rotated(Y, TAU * i / 3.) * .147, .01, BAND, -1., 4)
				beam(pan, pan - Y * (.049 if place == "mint" else .145), .159, "986530" if place == "mint" else BAND, .097, 12)
				beam(pan, pan + Y * .024, .165, BRASS, .16, 12)
				beam(pan, pan + Y * .026, .142, "bf6535", .144, 10)
		"coal":
			for i in 3:
				_hanging_pear(bar + X * (i - 1) * .252, .19 + .19 * (i % 2))
		"coal_fold":
			for side: float in [-1., 1.]:
				var tie := bar + X * side * .183
				var curds := tie - Y * (.34 + .067 * side)
				beam(tie, curds, .018, "d4a065")
				beam(curds, curds - Y * .204, .031, IVORY, .148, 9)
				beam(curds - Y * .204, curds - Y * .289, .148, IVORY, .075, 9)
				beam(curds, curds + Y * .042, .047, "8f3f30")
		"coal_bay":
			for side: float in [-1., 1.]:
				var stem := bar + X * side * .182
				beam(stem, stem - Y * .6, .014, "536244")
				for i in 10:
					var leaf := stem - Y * (.114 + i * .051)
					var ray := Z.rotated(Y, i * 2.4)
					_folded_leaf(leaf, leaf + ray * .163 - Y * .134, .063, "92a462" if i % 2 else "48643d")
		"brine":
			for i in 3:
				var tail := bar + X * (i - 1) * .23 - Y * (.21 + .10 * (i % 2))
				beam(tail - Y * .082, bar + X * (i - 1) * .23, .012, "986530")
				_smoked_fish(tail, 1. if i != 1 else -1.)
		"clinker":
			var skins := [["dd8235", "b75528", "f1a14c"], ["954423", "4c241b", "753523"], ["6f792e", "3b522b", "95a345"]]
			for i in 4:
				var spit := bar + X * (i - 1.5) * .185
				beam(spit + Y * .085, spit - Y * .72, .018, "bba88c", .009)
				for j in 5:
					var center := spit - Y * (.19 + .11 * j + rng.randf_range(0., .018))
					var radius := rng.randf_range(.063, .093)
					crag(center, Vector3(radius, .091, .071), skins[(i + j) % 3], 6)
		"rowan":
			for i in 3:
				var p := bar + X * (i - 1) * .249
				var knot := p - Y * (.18 + .09 * (i % 2))
				beam(p, knot, .012, BEAM)
				for j in 12:
					var ray := Z.rotated(Y, 2.4 * j)
					var tip := knot + ray * rng.randf_range(.059, .15) - Y * rng.randf_range(.21, .42)
					_folded_leaf(knot, tip, .043, ["48643d", "5a7538", "92a462"][j % 3])
				for j in 3:
					var bloom := knot + Z.rotated(Y, 2.1 * j) * .073 - Y * (.31 + .026 * j)
					beam(knot, bloom, .009, "5a7538", -1., 4)
					beam(bloom, bloom - Y * .099, .033, "b76183", .008, 5)
				beam(knot + Y * .006, knot - Y * .046, .034, "d4a065", .051)
		"rime":
			for i in 3:
				var hook := bar + X * (i - 1) * .238
				var cup := hook - Y * (.32 + .16 * (i % 2))
				beam(hook, cup + Y * .053, .014, "bba88c")
				beam(cup, cup + Y * .04, .075, trim, .059)
				beam(cup, cup - Y * .178, .073, "394456", .11, 10)
				beam(cup - Y * .152, cup - Y * .181, .116, trim, .117, 10)
				beam(cup - Y * .18, cup - Y * .183, .091, BAND, -1., 10)
				beam(cup + X * .07, cup + X * .139 - Y * .035, .018, trim)
				beam(cup + X * .139 - Y * .035, cup + X * .099 - Y * .131, .018, trim)
		"sun":
			for i in 3:
				var cord := bar + X * (i - 1) * .24
				beam(cord, cord - Y * .646, .012, BEAM)
				for j in 5:
					var fruit := cord - Y * (.13 + .125 * j)
					beam(fruit, fruit - Y * .056, .092, "a52e24" if j % 2 else "a2ae48", .087, 9)
					beam(fruit - Y * .056, fruit - Y * .06, .078, "ecd38a", -1., 9)
					_folded_leaf(fruit, fruit + Vector3(.09 * (-1 if j % 2 else 1), .064, .082), .039, "718345")


func _hanging_pear(hook: Vector3, length: float) -> void:
	var stem := hook - Y * length
	var belly := stem - Y * .156
	beam(hook, stem, .011, BEAM)
	_folded_leaf(stem, stem + Vector3(.135, .024, .086), .061, "5a7538")
	beam(stem, belly, .038, "a2ae48", .115, 9)
	beam(belly, belly - Y * .077, .115, "bd9c38", .094, 9)
	beam(belly - Y * .077, belly - Y * .123, .094, "d4a065", .039, 9)


func _smoked_fish(tail: Vector3, side: float) -> void:
	var spine := tail - Y * .118
	for sign_x: float in [-1., 1.]:
		quad(tail - Y * .044, tail + X * sign_x * .087, spine, tail - Y * .044, "bf6535")
	var belly := spine - Y * .205
	var head := belly - Y * .155
	beam(spine, belly, .031, "578895", .089, 8)
	beam(belly, head, .089, "80bec2", .067, 8)
	beam(head, head - Y * .078, .067, "457b88", .024, 8)
	quad(belly, spine - Y * .075 + X * .119 * side, head, belly, "bf6535")
	for i in 3:
		var center := belly + Y * (.019 + .042 * i)
		var width := .086 - .012 * i
		for face: float in [-1., 1.]:
			beam(center - X * width * .68 + Z * width * .74 * face, center - Y * .023 + Z * width * face, .009, "306065", .005, 4)
	for face: float in [-1., 1.]:
		var eye := head + Z * .074 * face
		slab(eye, Vector3(.046, .046, .027), IVORY, 0., .7)
		slab(eye + Z * face * .015, Vector3(.031, .031, .004), BAND, 0., .7)


func _lamp(at: Vector3, tint: String, power: float, reach: float) -> void:
	var light := OmniLight3D.new()
	light.position = at
	light.light_color = Color(tint)
	light.light_energy = power
	light.light_specular = .42
	light.light_bake_mode = Light3D.BAKE_DISABLED
	light.light_volumetric_fog_energy = 0.
	light.omni_range = reach
	light.omni_attenuation = 1.25
	light.distance_fade_enabled = true
	light.distance_fade_begin = 12.
	light.distance_fade_length = 5.
	_lamps.append(light)


func _pillar(p: Vector3, height: float, r: float, color: String, trim: String) -> void:
	beam(p - Y * .08, p + Y * height, r, color, r * .78, 8)
	for h: float in [.06, .27, height - .24, height - .08]:
		beam(p + Y * h, p + Y * (h + .08), r * 1.22, trim, r * 1.28, 8)


func _apothecary() -> void:
	# A scallop vault of nacre fans forward from a single joint on the
	# seabed. Folded flutes and weathered copper seams crown the vial table.
	var base := Vector3(3.83, 0, -6.14)
	var hub := base + Y * 2.14
	_pillar(base, 2.2, .19, "306065", BRASS)
	for side: float in [-1., 1.]:
		var support := base + X * side * 1.33 + Z * .62
		_pillar(support, 2.15, .078, "497e75", BRASS)
		beam(support + Y * 1.62, hub + X * side * .69 + Y * .54 + Z * .64, .056, IVORY)
	var edge := PackedVector3Array()
	for i in 25:
		var a := (i - 12) * .122
		var dir := X * sin(a) + Z * cos(a)
		var flare := 1.65 + .23 * cos(a) + .12 * (i % 2)
		var lip := hub + dir * flare + Y * (.41 * cos(a) + .14 * (i % 2))
		var crown := hub + dir * .98 + Y * (.68 + .18 * cos(a) + .11 * (i % 2))
		if i:
			var tint: String = ["457b88", "68a9a3", "80bec2", "578895"][i % 4]
			quad(hub, edge[0], crown, hub, tint)
			quad(edge[0], edge[1], lip, crown, tint)
			beam(edge[1], lip, .038, IVORY, .045, 5)
		if i % 2 == 0:
			beam(hub, crown, .055, IVORY, .032, 5)
			beam(crown, lip, .032, BRASS, .054, 5)
			if i % 6 == 0:
				beam(lip, lip - Y * .26, .018, BRASS)
				beam(lip - Y * .26, lip - Y * .45, .086, "72f9ff", .022)
				if i == 12:
					_lamp(lip - Y * .36, "72f9ff", 1.12, 3.)
		edge = PackedVector3Array([crown, lip])
	# Graduated chambers echo the shell in the sand. Keep the lip flush.
	for i in 19:
		var a := -.9 + .219 * i
		var b := a + .202
		var radius := 2.55 + i * .059
		var u := X * cos(a) + Z * sin(a)
		var v := X * cos(b) + Z * sin(b)
		var y := Y * .022
		var tip := (u + v).normalized() * (radius + .32 + .39 * i / 19.)
		quad(y + u * radius, y + tip, y + v * radius, y + u * radius, "63898c")
		quad(
			y + u * radius, y + v * radius, y + v * (radius - .09), y + u * (radius - .09), "c6b487"
		)


func _drying_kiln() -> void:
	# Convection hood over the fruit baskets, split terracotta flue and
	# bronze collectors. A vent remains open beneath the rain cap.
	var p := Vector3(3.5, 0., -5.38)
	for side: float in [-1., 1.]:
		_pillar(p + X * side * 1.27, 2.16, .135, BAND, BRASS)
		for depth: float in [-1., 1.]:
			var leg := p + X * side * 1.27
			beam(leg + Y * 1.42, leg + Y * 2.13 + Z * depth * .83, .073, "995343")
		slab(p + X * side * 1.27 + Y * 2.09, Vector3(.17, .15, 2.2), BAND)
	var base := p + Y * 2.16
	slab(base, Vector3(3.14, .12, 2.26), "ad5934")
	var lip := base + Y * .07
	for i in 12:
		var a := TAU * i / 12.
		var b := TAU * (i + 1) / 12.
		var u := X * 1.54 * cos(a) + Z * 1.1 * sin(a)
		var v := X * 1.54 * cos(b) + Z * 1.1 * sin(b)
		var neck := lip + Y * .78
		quad(
			lip + u, lip + v, neck + v * .31, neck + u * .31, ["70382c", "663131", "914131"][i % 3]
		)
		beam(lip + u, neck + u * .31, .045, BRASS, .025, 5)
		beam(neck + u * .29, neck + u * .29 + Y * .44, .044, BAND, .067, 5)
	for i in 2:
		var ring := lip + Y * (.76 + i * .42)
		beam(ring, ring + Y * .11, .57, BRASS, .62, 12)
	beam(lip + Y * .82, lip + Y * 1.19, .31, "ffac43", .25, 12)
	_lamp(lip + Y, "ff8134", 1.85, 3.9)
	beam(lip + Y * 1.29, lip + Y * 1.58, .62, "734335", .16, 12)
	for i in 7:
		var hang := base + X * (i - 3) * .4 + Z * 1.12
		beam(hang, hang - Y * (.22 + .08 * (i % 2)), .082, BRASS, .033, 4)


func _obelisk() -> void:
	# The clock has four longer compass needles. Set the split points in
	# the snow beyond the dial. A chipped ice shard marks the reading desk.
	for i in 8:
		var d := X.rotated(Y, PI * i / 4.)
		var across := d.cross(Y)
		var root := d * 2.28 + Y * .03
		var tip := root + d * (2.05 if i % 2 == 0 else 1.1)
		for side: float in [-1., 1.]:
			var corner := root + across * side * .37
			var knee := root + d * .55
			quad(corner, tip, knee, corner, "6993ac" if side < 0 else "44647e")
			quad(corner, knee, root, corner, "96c1cd")
			quad(corner, corner + across * side * .073, tip, corner, "bba88c")
	var p := Vector3(5.06, 0, -5.16)
	for i in 3:
		beam(p + Y * i * .12, p + Y * (i + 1) * .12, .57 - .072 * i, "485979", .51 - .07 * i, 8)
	for i in 6:
		var a := X.rotated(Y, TAU * i / 6.)
		var b := X.rotated(Y, TAU * (i + 1) / 6.)
		var peak := p + Y * 3.82
		var tint: String = ["7195b6", "6d7a9c", "accfdf"][i % 3]
		quad(p + a * .37, p + b * .37, peak + b * .19 - Y * .82, peak + a * .19 - Y * .82, tint)
		quad(peak, peak + a * .19 - Y * .82, peak + b * .19 - Y * .82, peak, "aed5eb")
	for h: float in [.38, .55, 2.67, 2.96]:
		var r := .423 - .061 * h
		beam(p + Y * h, p + Y * (h + .08), r, BRASS, r, 6)
	for i in 4:
		var at := p + Y * (1.07 + i * .36) + Z * (.283 - .021 * i)
		slab(at, Vector3(.14, .14, .034), "79f5ff", 0., PI / 4.)
		if i == 1:
			_lamp(at, "79eaff", 1.27, 2.85)


func _cloister() -> void:
	# Arcades over the votives. The west arch collapsed down to its first
	# springing stones. Its mate frames an intact lantern and bronze gong.
	for side: float in [-1., 1.]:
		var p := Vector3(-3.61 if side < 0. else 3.82, 0., -6.32)
		for j: float in [-1., 1.]:
			var post := p + X * j * 1.07
			var high := 1.16 if side < 0 and j < 0 else 2.12
			_pillar(post, high, .194, "ccc2a5", "986530")
			for h: float in [.13, high - .12]:
				slab(post + Y * h, Vector3(.56, .18, .56), "d2b896")
		var rim := p + Y * 2.12
		arch(
			rim,
			.92,
			.31,
			.4,
			["cfbf9f", "bda787", "d7c198"],
			13 if side > 0 else 4,
			PI if side > 0 else .9
		)
		if side > 0:
			slab(rim + Y * 1.05, Vector3(.34, .52, .51), BRASS)
			beam(rim + Y * 1.31, rim + Y * 1.67, .17, "ffce77", .044)
			_lamp(rim + Y * 1.48, "ffb85a", 1.65, 3.95)
	# A processional strip picks up the first westbound bridge.
	for i in range(-6, -2):
		for j in range(-1, 2):
			var p := Vector3(i, .024, j)
			var d := X * .49
			var w := Z * .49
			quad(p - d - w, p + d - w, p + d + w, p - d + w, ["b5a187", "c2af98", "978a79"][j + 1])
			var a := p + Y * .004
			quad(a - X * .4, a - Z * .26, a + X * .4, a + Z * .26, "9b6145" if j == 0 else "d5b579")


func _derrick() -> void:
	# Cantilevered ore hoist next to the tram. Put the chain over the cart.
	var p := Vector3(5.12, 0., -5.08)
	_pillar(p, 3.47, .174, "394456", BRASS)
	var top := p + Y * 3.11
	slab(top, Vector3(3.25, .18, .23), "6d5246")
	beam(p + Y * 1.6, top - X * 1.28, .098, "63504a")
	beam(top - X * 1.22 - Z * .18, top - X * 1.22 + Z * .18, .237, BAND, .237, 12)
	rope(top - X * 1.22 + Y * .19, top + X * 1.09 + Y * .21, .083, .029, BRASS)
	for side: float in [-1., 1.]:
		var a := top - X * 1.22 + Z * .172 * side
		for i in 10:
			var center := a - Y * (.065 + i * .114)
			var axis := X if i % 2 else Z
			var previous := center + Y * .075
			for j in range(1, 9):
				var angle := PI * j * .25
				var point := center + axis * (.042 * sin(angle)) + Y * (.075 * cos(angle))
				beam(previous, point, .014, BRASS, .014, 4)
				previous = point
		beam(a - Y * 1.14, a - Y * 1.48 + Z * .24 * side, .055, "876448")
	for i in 3:
		slab(top + X * 1.02 - Y * (.23 * i + .22), Vector3(.63, .21, .51), "4f5866")
	beam(top + X * 1.02, top + X * 1.02 - Y * .81, .053, BRASS)


func _awning(at: Vector3, stripe: float, depth: float) -> Vector3:
	var fold := sin(PI * depth) * (.115 + .026 * sin(PI * stripe) ** 2)
	return at + X * ((stripe - 5.5) * .243) + Y * (2.46 - .43 * depth - fold) + Z * (1.49 * depth)


func _bakery() -> void:
	var at := Vector3(4.08, 0., -5.65)
	var hem := at + Y * 1.957 + Z * 1.49
	for side: float in [-1., 1.]:
		var post := at + X * 1.22 * side
		_pillar(post, 2.38, .091, BEAM, BRASS)
		beam(post + Y * 1.25, hem + X * 1.22 * side, .057, BEAM)
	beam(hem - X * 1.37, hem + X * 1.37, .065, BEAM)
	beam(at + Y * 2.38 - X * 1.37, at + Y * 2.38 + X * 1.37, .064, BEAM)
	for i in 11:
		var tint := "bf6535" if i % 2 == 0 else "e5bf82"
		for j in 8:
			var near := j / 8.
			var far := (j + 1) / 8.
			for k in 2:
				var x := i + k * .5
				quad(_awning(at, x, near), _awning(at, x + .5, near), _awning(at, x + .5, far), _awning(at, x, far), tint)
			if i > 0:
				var a := _awning(at, i, near) + Y * .004
				var b := _awning(at, i, far) + Y * .004
				quad(a, a + X * .008, b + X * .008, b, "e5bf82")
		var left := _awning(at, i, 1.)
		var right := _awning(at, i + 1, 1.)
		var tip := (left + right) * .5 - Y * .27 + Z * .087
		_fringe(left, right, tip, tint)
		beam(left + Z * .067 - Y * .046, left - Z * .022 - Y * .046, .023, BRASS, .023, 6)


func _trellis() -> void:
	# Rain garden pergola at the bend, with racemes on shaded hooks.
	var p := Vector3(3.94, 0., -4.86)
	for side: float in [-1., 1.]:
		var leg := p + X * side * 1.26
		_pillar(leg, 2.27, .105, "536244", "a98c50")
		beam(leg + Y * 1.21, leg - X * side * .67 + Y * 2.16, .065, "535638")
	for z: float in [-.64, .61]:
		beam(p - X * 1.57 + Y * 2.12 + Z * z, p + X * 1.57 + Y * 2.12 + Z * z, .071, "654632")
	for i in 9:
		var bar := p + X * ((i - 4) * .34) + Y * 2.25
		slab(bar, Vector3(.108, .15, 1.76), "6a4935")
		for j in 7:
			var sprig := bar + Z * (j - 3) * .25 + Y * .067
			var stem := sprig + Y * rng.randf_range(.09, .21) + X * rng.randf_range(-.14, .14)
			beam(sprig, stem, .014, "48643d", .008, 3)
			for k in 3:
				var radial := X.rotated(Y, TAU * k / 3. + j * 2.4 + i)
				var tip := stem + radial * rng.randf_range(.19, .31) + Y * rng.randf_range(-.15, .09)
				_folded_leaf(stem, tip, .086, ["48643d", "5a7538", "718345"][k])
		var hook := bar + Z * (.74 if i % 2 == 0 else .42)
		_raceme(hook, rng.randf_range(.52, .85) * (1. if i % 2 == 0 else .66))


func _folded_leaf(stem: Vector3, tip: Vector3, width: float, tint: String) -> void:
	var rim := (tip - stem).cross(Y).normalized() * width
	var waist := stem.lerp(tip, .47)
	var vein := waist + Y * width * .36
	for side: float in [-1., 1.]:
		var edge := waist + side * rim
		quad(stem, edge, vein, stem, tint)
		quad(vein, edge, tip, vein, tint)


func _raceme(hook: Vector3, length: float) -> void:
	var end := hook - Y * length + X * rng.randf_range(-.07, .07)
	beam(hook, end, .014, "48643d", .006, 4)
	for j in 18:
		var u := float(j) / 18.
		var bud := hook.lerp(end, .16 + u * .84)
		var radial := Z.rotated(Y, 2.4 * j + rng.randf_range(-.29, .29))
		var size := (.135 - .079 * u) * rng.randf_range(.84, 1.12)
		var rim := radial.cross(Y) * size * .54
		var lip := bud + (radial * .84 - Y * .27) * size
		var tip := lip + (radial * .24 - Y * .59) * size
		var left := lip - rim
		var right := lip + rim
		var curl := radial * size * .15
		var tint := "dda1b6" if j % 3 else "e7c1ca"
		quad(bud, left, right, bud, "b76183")
		quad(left, tip - rim * .48 + curl, tip, lip, tint)
		quad(lip, tip, tip + rim * .48 + curl, right, tint)
		quad(bud, right, tip, bud, "dda1b6")
		quad(bud, tip, left, bud, "b76183")


func _windsock() -> void:
	# Stitched falcon kite on a launch mast. The tail trails out over the
	# drying lines rather than crossing the first archery lane.
	var p := Vector3(5.13, 0., -5.12)
	_pillar(p, 3.34, .093, BEAM, BRASS)
	var socket := p + Y * 2.91
	var arm := socket + X * 1.12 - Z * .14
	beam(socket, arm, .046, BEAM)
	beam(socket - Y * .38, socket.lerp(arm, .53), .032, BRASS)
	var cap := arm - Y * .17
	var heart := cap - Y * .19
	var foot := heart - Y * .17
	beam(arm, cap, .017, BRASS)
	beam(cap + Y * .063, cap, .041, BAND, .172, 8)
	beam(cap, heart, .082, "ffce77", .127, 8)
	beam(heart, foot, .127, "ffac43", .068, 8)
	beam(foot, foot - Y * .063, .105, BRASS, .035, 8)
	for k in 4:
		var edge := X.rotated(Y, k * PI * .5)
		beam(cap + edge * .143, heart + edge * .14, .013, BRASS, .013, 4)
		beam(heart + edge * .14, foot + edge * .09, .013, BRASS, .013, 4)
	var power := .19 if RenderingServer.get_current_rendering_method() == "forward_plus" else .65
	_lamp(heart, "ffb461", power, 2.65)
	var hub := p + Y * 3.12
	var beak := hub + Z * .68
	var tail := hub - Z * 1.16
	beam(tail, beak, .046, BRASS)
	for side: float in [-1., 1.]:
		var wing := hub + X * 1.42 * side - Z * .47 + Y * .53
		beam(wing, beak, .043, BEAM)
		var shoulder := wing.lerp(hub, .55) + Y * .11
		quad(wing, beak, shoulder, wing, "b45b36")
		quad(shoulder, beak, hub, shoulder, "334c41")
		quad(shoulder, hub, tail, shoulder, "d4a065")
		for j in 6:
			var start := wing.lerp(tail, j / 6.)
			var end := wing.lerp(tail, (j + 1) / 6.)
			var feather := shoulder.lerp((start + end) * .5, .58) + Y * .042
			quad(shoulder, start, feather, shoulder, "e5bf82")
			quad(shoulder, feather, end, shoulder, "d4a065")
			quad(start, end, feather, start, "334c41" if j % 2 else "8f3f30")
		for i in 5:
			var a := wing.lerp(tail, i * .18)
			var b := wing.lerp(tail, (i + 1) * .18)
			_fringe(a, b, (a + b) * .5 - Z * .36 - Y * .19, "8f3f30" if i % 2 == 0 else "334c41")
		rope(tail, p - Z * 1.36 + X * side * .73 + Y * 2.02, .15, .026, BRASS)


func _willow() -> void:
	# Cantilevered fish lanterns grow from two willow knees at the outer
	# corners of the raised boardwalk. Each has its own drooping profile.
	for i in 2:
		var side := -1. if i == 0 else 1.
		var p := Vector3(3.69 * side, 0., 3.85 * -side)
		var h := 2.36 - .59 * i
		var head := p + Y * h - X * .49 * side
		var tip := head + Y * .21 - X * .76 * side
		beam(p - Y * .1, head, .243, "543928", .116)
		beam(head, tip, .13, "673d25", .052)
		beam(p + Y * .39, p + Y * .91 + Z * .4, .14, "634632", .036)
		for j in 6:
			var hook := tip.lerp(head, j * .16)
			var bud := hook - Y * (.59 + .28 * sin(j * 2.1)) + Z * (.06 * j)
			beam(hook, bud, .018, "55653e")
			beam(bud, bud - Y * .17, .048, "92a462", .012)
		beam(tip, tip - Y * .4, .017, BRASS)
		var lamp := tip - Y * .41
		var belly := lamp - Y * .22
		_lamp(belly, "77fbbb", .95, 2.45)
		var nose := lamp - Y * .48
		beam(lamp, belly, .081, "8bf8bf", .208, 12)
		beam(belly, nose, .208, "8bf8bf", .075, 12)
		beam(belly + Y * .019, belly - Y * .016, .218, "be9949", .216, 12)
		beam(nose, nose + Y * .043, .087, BRASS, .109, 10)
		for fin: float in [-1., 1.]:
			var edge := belly + X * fin * .37
			quad(belly + X * fin * .18, edge + Y * .16, edge - Y * .031, belly + X * fin * .125 - Y * .132, BRASS)
			var eye := belly + X * fin * .082 - Y * .107
			beam(eye, eye + Z * .15, .046, BRASS, .041, 8)
			var lens := eye + Z * .15
			for k in 8:
				var a := X.rotated(Z, k * PI * .25)
				var b := X.rotated(Z, (k + 1) * PI * .25)
				quad(lens + a * .041, lens + b * .041, lens + b * .025, lens + a * .025, BRASS)
				quad(lens + a * .025, lens + b * .025, lens + Z * .016, lens + a * .025, BAND)
			quad(lamp - Y * .035, lamp + X * fin * .165 + Y * .144, lamp + Y * .087, lamp - Y * .035, "be9949")


static func bulb_height(id: String) -> float:
	return 1.96 if id in ["fenn", "oren", "sol", "vara"] else 2.125


static func street_lamp(id: String) -> ArrayMesh:
	var work := new(id + "-lamp")
	var height := bulb_height(id)
	work._lantern(id, Y * height)
	for i in work._points.size():
		if work._texcoords[i].x == Finish.LAMP:
			work._texcoords[i].y = 1. + work._points[i].y - height
	return work.finish()


func _lantern(id: String, p: Vector3) -> void:
	var base := p - Y * .31
	var shaft := BEAM
	var trim := BRASS
	var radius := .109
	match id:
		"brin", "rook":
			shaft = BAND
			radius = .165
		"vara", "sol":
			shaft = "6d7a9c" if id == "vara" else "bda28a"
			radius = .214
		"oren", "mira":
			shaft = "536244"
			trim = "bba88c"
		"fenn":
			shaft = "457b88"
			trim = IVORY
			radius = .16
	beam(-Y * .065, Y * .16, radius * 1.81, BAND, radius * 1.63, 8)
	beam(Y * .15, Y * .34, radius * 1.64, shaft, radius, 8)
	beam(Y * .31, base, radius, shaft, radius * .74, 8)
	for at: Vector3 in [Y * .16, Y * .34, base - Y * .18]:
		beam(at, at + Y * .044, radius * (1.68 if at.y < .3 else 1.12), trim, -1., 8)
	beam(base - Y * .12, base + Y * .062, radius * .88, shaft, .256, 8)
	beam(base + Y * .057, base + Y * .096, .267, trim, -1., 8)
	match id:
		"alden", "kest":
			beam(p - Y * .22, p + Y * .22, .196, "ffce77", .23, 8)
			for i in 8:
				var d := X.rotated(Y, TAU * i / 8.)
				beam(p + d * .196 - Y * .22, p + d * .23 + Y * .22, .018, BAND, .024, 4)
			beam(p + Y * .204, p + Y * .261, .331, trim, .335, 8)
			beam(p + Y * .26, p + Y * .49, .34, "986530" if id == "alden" else BAND, .054, 8)
			beam(p + Y * .46, p + Y * .62, .068, trim, .009, 6)
			for side: float in [-1., 1.]:
				var root := p - Y * .36 + X * .132 * side
				if id == "kest":
					for j in 5:
						var tip := root + side * X * (.33 + .045 * j) + Y * (.025 + .104 * j)
						var keel := root.lerp(tip, .54) + Z * .038
						var edge := (tip - root).normalized().cross(Z) * .052
						for face: float in [-1., 1.]:
							var lip := keel + edge * face - Z * .044
							quad(root, lip, tip, keel, "be9949" if face == side else "986530")
						beam(root, tip, .027, trim, .006, 4)
				else:
					var bow := root + side * X * .23 + Y * .24
					beam(root, bow, .032, BAND)
					beam(bow, p + Y * .22 + X * side * .31, .026, BAND)
					for j in 4:
						var seed := bow + Y * j * .071
						beam(seed, seed + X * .066 * side + Y * .097, .038, trim, .011, 5)
		"brin", "vara":
			beam(p - Y * .25, p + Y * .045, .121, "72f9ff", .23, 6)
			beam(p + Y * .045, p + Y * .45, .23, "79f5ff", .008, 6)
			for i in 4:
				var arm := X.rotated(Y, TAU * i / 4.)
				var heel := base + arm * .197
				var elbow := p + arm * .39
				if id == "brin":
					beam(heel, elbow, .062, BAND, .074, 5)
					beam(elbow, p + Y * .56, .074, BAND, .044, 5)
					beam(elbow, elbow + arm * .088, .081, trim, .049, 6)
				else:
					beam(heel, elbow, .069, "7195b6", .096, 5)
					beam(elbow, elbow + Y * (.41 if i % 2 else .6) + arm * .085, .096, "aed5eb", .006, 5)
					beam(elbow, elbow - Y * .31, .066, "accfdf", .006, 5)
			if id == "brin":
				beam(p + Y * .51, p + Y * .61, .102, trim, .079, 6)
		"mira", "oren", "fenn":
			var hue := "ffce77" if id == "mira" else ("72f9ff" if id == "fenn" else "8bf8bf")
			beam(p - Y * .23, p + Y * .04, .083, hue, .215, 10)
			beam(p + Y * .04, p + Y * .35, .215, hue, .02, 10)
			for i in 8:
				var d := X.rotated(Y, TAU * i / 8.)
				var tip := p + d * .49 + Y * (.06 if i % 2 else .23)
				var stem := base + d * .129
				if id == "mira":
					_folded_leaf(stem, tip, .175, "dda1b6" if i % 2 else "b76183")
					_folded_leaf(stem, p + d * .55 - Y * .18, .146, "718345")
				elif id == "oren":
					var fork := p + d * .34
					beam(stem, fork, .058, shaft, .035, 6)
					beam(fork, p + Y * .38 + d * .067, .036, trim, .013, 5)
					_folded_leaf(fork, tip + d * .07 - Y * .25, .125, "5a7538")
				else:
					var end := tip + Y * (.11 - .38 * d.z)
					_folded_leaf(stem, end, .181, "68a9a3" if i % 2 else IVORY)
					beam(stem, end, .027, IVORY, .012, 4)
		"rook", "sol":
			if id == "rook":
				beam(p - Y * .23, p, .143, "ffac43", .242, 10)
				beam(p, p + Y * .26, .242, "ffce77", .062, 10)
				for i in 8:
					var d := X.rotated(Y, TAU * i / 8.)
					var lip := p + d * .343 + Y * .16
					beam(base + d * .162, lip, .049, BAND, .031, 5)
					beam(lip, p + d * .14 + Y * .36, .036, "986530", .018, 5)
				beam(p + Y * .34, p + Y * .49, .25, BAND, .18, 8)
				beam(p + Y * .47, p + Y * .54, .202, trim, .215, 8)
			else:
				for j in 8:
					var a := PI * (j + .04) / 8.08
					var b := PI * (j + 1.04) / 8.08
					beam(p - Y * .25 * cos(a), p - Y * .25 * cos(b), .25 * sin(a), "ffce77", .25 * sin(b), 12)
				beam(p - Y * .016, p + Y * .016, .265, trim, -1., 12)
				for i in 16:
					var d := X.rotated(Z, TAU * i / 16.)
					var rim := p + d * .4
					beam(rim, p + X.rotated(Z, TAU * (i + 1) / 16.) * .4, .037, trim, -1., 5)
					beam(rim, rim + d * (.111 if i % 2 else .224), .054, trim, .003, 4)
