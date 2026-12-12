extends "res://wild_carving.gd"
## Refuge architecture. Coordinates are local to the existing fixtures in
## art/origin_courts.py. Nothing new stands on either central aisle.
const BRASS := "c78d48"
const IVORY := "f2dbc0"
const BEAM := "603729"
const BAND := "413440"


static func build(region: Node3D, id: String, square: Vector2) -> void:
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
			return
	# One static surface per streamed homeland. Use the regional cutaway
	# shader so an orbit behind a canopy never hides the leader.
	var model := MeshInstance3D.new()
	model.name = id + "Market"
	model.position = Vector3(square.x, 0., square.y)
	model.mesh = work.finish()
	model.material_override = region.materials.ExteriorRock
	model.visibility_range_end = 30.
	region._scenery(model)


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
		beam(a, a - Y * 1.16, .022, BRASS)
		beam(a - Y * 1.14, a - Y * 1.48 + Z * .24 * side, .055, "876448")
	for i in 3:
		slab(top + X * 1.02 - Y * (.23 * i + .22), Vector3(.63, .21, .51), "4f5866")
	beam(top + X * 1.02, top + X * 1.02 - Y * .81, .053, BRASS)


func _bakery() -> void:
	var at := Vector3(4.08, 0., -5.65)
	for side: float in [-1., 1.]:
		var post := at + X * 1.22 * side
		_pillar(post, 2.43, .091, BEAM, BRASS)
		beam(post + Y * 1.25, post + Y * 2.06 + Z * 1.21, .067, BEAM)
	var hem := at + Y * 2.03 + Z * 1.49
	beam(hem - X * 1.34, hem + X * 1.34, .065, BEAM)
	# Woven canvas sags between the ridge pole and brass eyelets.
	for i in 11:
		var tint := "bf6535" if i % 2 == 0 else "e5bf82"
		var w := X * .243
		var a := at + w * (i - 5.5) + Y * 2.46
		var b := a - Y * .32 + Z * .66
		var c := hem + w * (i - 5.5)
		quad(a, a + w, b + w, b, tint)
		quad(b, b + w, c + w, c, tint)
		quad(c, c + w, c + w * .5 - Y * .23, c, tint)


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
		for j in 6:
			var sprig := bar + Z * rng.randf_range(-.84, .83) + X * rng.randf_range(-.22, .22)
			var leaf := sprig + Y * rng.randf_range(.06, .27)
			beam(sprig, leaf, .159, ["48643d", "5a7538", "718345"][j % 3], .035, 5)
		if i % 2 == 0:
			var bloom := bar + Z * .69
			var length := rng.randf_range(.42, .83)
			for j in 5:
				var bud := bloom - Y * length * j * .2
				beam(
					bud,
					bud - Y * length * .24,
					.148 - j * .019,
					["b76183", "dda1b6", "e7c1ca"][j % 3],
					.075,
					5
				)


func _windsock() -> void:
	# Stitched falcon kite on a launch mast. The tail trails out over the
	# drying lines rather than crossing the first archery lane.
	var p := Vector3(5.13, 0., -5.12)
	_pillar(p, 3.34, .093, BEAM, BRASS)
	var hub := p + Y * 3.12
	var beak := hub + Z * .68
	var tail := hub - Z * 1.16
	beam(tail, beak, .046, BRASS)
	for side: float in [-1., 1.]:
		var wing := hub + X * 1.42 * side - Z * .47 + Y * .53
		beam(wing, beak, .043, BEAM)
		quad(wing, beak, hub, wing, "b45b36")
		quad(wing, hub, tail, wing, "d4a065")
		for i in 5:
			var a := wing.lerp(tail, i * .18)
			var b := wing.lerp(tail, (i + 1) * .18)
			quad(a, b, (a + b) * .5 - Z * .36 - Y * .19, a, "8f3f30" if i % 2 == 0 else "334c41")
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
		beam(lamp, lamp - Y * .36, .132, "8bf8bf", .218, 8)
		beam(lamp - Y * .36, lamp - Y * .47, .23, "be9949", .053, 8)
