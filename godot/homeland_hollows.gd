extends "res://wild_carving.gd"
## Off the signed circuit. The last chamber is framed from its far bank.
## Never add a solid footprint on the server's paths. Harvest and chest
## props remain ordinary interactables, removed with the active homeland.
const TIMBER := ["59372b", "865339", "b1794d", "714535"]
const BARK := ["3e3529", "534431", "745133", "806246"]
const BRONZE := "ba8046"
const ROPE := "cbb180"
const IRON := "3e3538"
const PEARL := "f3e4cc"


func mount(region: Node3D, id: String, land: Dictionary, houses: Array[Vector2]) -> void:
	var chest: Vector2
	for site in land.hollows:
		var prop: MeshInstance3D = region.prop(site.hollow, site.x, site.z - .46)
		region.harvest[site.id] = prop
		if site.kind == "chest":
			chest = Vector2(site.x, site.z)
			prop.material_override = region.materials.Craft
			prop.rotation.y = -.17
		else:
			prop.scale = Vector3.ONE * 1.25
			prop.material_override = region.materials.Craft
			_garden(region, id, Vector2(site.x, site.z))
	if chest == Vector2.ZERO:
		return
	var anchor := chest + (Vector2(-.75, -5.21) if id == "oren" else Vector2(1.3, -4.97))
	for j in [-4., -2., 0., 2., 4.]:
		houses.append(anchor + Vector2(j, 0))
	var model := MeshInstance3D.new()
	model.name = "Hollow"
	model.position = Vector3(anchor.x, region.footing.dressing.height(chest), anchor.y)
	model.mesh = carve(id)
	model.scale = Vector3(.91, .67 if id in ["kest", "oren", "vara"] else .79, .82)
	_garden(region, id, chest, true)
	model.material_override = region.materials.Craft
	model.visibility_range_end = 46.
	region._scenery(model)
	region.lamp(anchor.x, anchor.y + 2.1, Color(region.BIOMES[id][2]), 2.36, 2.1)
	# Scattered fragments lead away from the regular paving. Keep the
	# track clear and let local vegetation reclaim its edges.
	for room in land.rooms:
		if not room.key.begins_with("trail_hollow_"):
			continue
		var p: Vector2 = room.rect.get_center()
		if p.distance_squared_to(chest) < 32. or absf(p.y) < 31.:
			continue
		var side := Vector2.from_angle(rng.randf() * TAU)
		region.place(
			region.VERGE[id], p.x + 1.8 * side.x, p.y + 1.8 * side.y, .79, rng.randf() * TAU
		)


func _garden(region: Node3D, id: String, p: Vector2, ruins := false) -> void:
	# Offset patches leave a clean silhouette around each gatherable.
	# Low island plants flank the relic, rockier foliage stays behind it.
	for i in 16:
		var side := 1. if i < 10 else -1.
		var q := p + Vector2(side * rng.randf_range(1.31, 3.84), rng.randf_range(-2.84, .42))
		var size := rng.randf_range(.51, 1.)
		var kind: String = region.VERGE[id]
		if i % 4 == 0:
			kind = region.BIOMES[id][6]
			if id in ["brin", "rook", "fenn", "vara"]:
				size *= .49
		if ruins and i % 4 == 1:
			match id:
				"alden":
					kind = "Reeds"
				"rook":
					kind = "Embers"
				"fenn":
					kind = "Starfish"
				"oren":
					kind = "Fern"
				"mira":
					kind = "Foxglove"
				"sol":
					kind = "Candles"
				_:
					kind = "Pebbles"
		if kind == "Candles":
			size *= .53
		region.place(kind, q.x, q.y, size, i * 1.67)
	if not ruins:
		var glow := Color("ffeaa1") if id == "rook" else Color(region.BIOMES[id][2])
		region.lamp(p.x, p.y + .03, glow, 1.86 if id == "rook" else .94, 1.52)


func carve(id: String) -> ArrayMesh:
	match id:
		"alden":
			_wreck()
		"rook":
			_orchard()
		"mira":
			_house()
		"brin":
			_quarry()
		"kest":
			_nest()
		"fenn":
			_shell()
		"vara":
			_chasm()
		"oren":
			_cathedral()
		"sol":
			_tideway()
	return finish()


func _wreck():
	# Split ferry, hull ribs raked to the sides under a torn flood pennant.
	for i in range(-6, 7):
		var u := i / 6.
		var foot := Vector3(u * 4.2, -.65 + .67 * u * u, 0)
		for sign_z: float in [-1., 1.]:
			var rim := foot + Y * (1.98 - .28 * u) + Z * sign_z * (1.36 - .95 * u * u)
			beam(foot, rim, .13, TIMBER[1], .089, 5)
			for n in 5:
				if (i in [-3, -2, -1] and n >= 2) or i == 6:
					continue
				var t := .31 + n * .145
				var r: float = u + 1. / 6.
				var end := Vector3(
					r * 4.2,
					-.65 + .67 * r * r + t * (1.98 - .28 * r),
					sign_z * (1.36 - .95 * r * r) * t
				)
				beam(foot.lerp(rim, t), end, .143, TIMBER[n % 4], .134, 5)
	beam(X * .95 - Y, X * .5 + Y * 4.65, .14, TIMBER[0], .085)
	var top := X * .52 + Y * 4.43
	rope(X * -4. + Y * 1.86, top, .61, .037, ROPE)
	rope(top, X * 4 + Y * 1.71, .46, .036, ROPE)
	for i in 3:
		var a := top - Y * i * .18
		quad(
			a,
			a - X * 1.14 + Z * .29 - Y * .18,
			a - X * .94 + Z * .29 - Y * .36,
			a - Y * .18,
			"cc5036" if i != 1 else PEARL
		)


func _orchard():
	# Columns split by heat. A scorched branch carries the last fruit.
	var rock := ["322433", "4c2d36", "74382f", "29232b"]
	for i in range(-6, 7):
		var p := X * i * .68 + Z * rng.randf_range(-.7, .28)
		var h := rng.randf_range(.31, 1.76) + absf(i) * .44
		crag(p - Y * 1.5, Vector3(.55, h + 1.5, .68), rock, 6, .93)
		beam(p + Z * .55, p + Z * .54 + Y * h * .67, .063, "ff7624", .018, 5)
	for i in 11:
		var root := Vector3(-.57, .43, .85)
		var elbow := Vector3(.08, 2.8, 1.)
		var tip := Vector3(
			rng.randf_range(-2.46, 2.46), rng.randf_range(3.3, 5.36), rng.randf_range(.45, 1.68)
		)
		if i == 0:
			beam(root - Y, elbow, .53, "261f27", .32)
		var fork := elbow.lerp(tip, .57) - Y * .33
		beam(elbow, fork, .13, "3d2428", .089)
		beam(fork, tip, .091, "301f2a", .023)
		for n in 3:
			var p := tip + X * rng.randf_range(-.32, .32)
			beam(tip, p, .032, TIMBER[0], .014, 4)
			crag(p - Y * .27, Vector3(.14, .24, .14), ["fe6c25", "eca039", "cc3725"], 6)


func _house():
	# A ruined conservatory with surviving blossom-covered ribs.
	var metal := ["416351", "36746a", "599889", BRONZE]
	for depth: float in [-1.23, .02, 1.27]:
		for side: float in [-1., 1.]:
			var foot := X * 2.9 * side + Z * depth
			beam(foot - Y * 2, foot + Y * 1.91, .194, metal[0], .157, 9)
			beam(foot + Y * 1.68, foot + Y * 1.97, .26, BRONZE)
		arch(Z * depth + Y * 1.89, 2.81, .19, .21, metal, 24, 2.16 if depth > 1 else PI)
	for j in 16:
		var a := PI * j / 16.
		var p := Vector3(2.93 * cos(a), 1.89 + 2.93 * sin(a), 0.)
		var q := Vector3(2.93 * cos(a + PI / 16), 1.89 + 2.93 * sin(a + PI / 16), 0.)
		if j % 4:
			quad(p - 1.22 * Z, q - 1.22 * Z, q, p, ["639490", "8fb8ae", "abc4ab"][j % 3])
		beam(p - Z * 1.32, p + Z * (1.35 if j < 11 else 0.), .042, BRONZE)
		for i in 4:
			var flower := p + Vector3(rng.randf(), rng.randf(), rng.randf()) * .59 + Z * .79
			beam(p + Z * .77, flower, .039, "497449", .019)
			crag(flower, Vector3(.22, .28, .24), ["bd5361", "dd7e89", "fdc4a3"], 6)


func _quarry():
	# Half buried lift, abandoned gear and spoil.
	var slate := ["51454a", "594f49", "795f53", "988470"]
	for i in range(-5, 6):
		crag(X * .86 * i - Y * 1.5 - Z * .68, Vector3(.86, 3.09 + absf(i) * .6, 1.), slate)
	for side: float in [-1., 1.]:
		var post := X * 2.32 * side + Z
		slab(post + Y, Vector3(.35, 6.74, .44), TIMBER[1])
		beam(post + Y * 2., post - X * side + Y * 3.59, .2, TIMBER[2], .21, 4)
	slab(Y * 3.65 + Z, Vector3(6., .44, .45), TIMBER[2])
	for i in 5:
		slab(Y * (.31 * i) + Z, Vector3(2.71, .29, .37), TIMBER[i % 3], 0., i * .025)
	for i in 24:
		var d := X.rotated(Z, TAU * i / 24.)
		var p := Z * 1.55 + Y * 3.39 + X * 1.01
		slab(p + d * 1.26, Vector3(.39, .237, .22), BRONZE, 0., TAU * i / 24.)
		beam(p + d * 1.13, p + d.rotated(Z, TAU / 24.) * 1.13, .139, IRON)
		if i % 3 == 0:
			beam(p, p + 1.11 * d, .092, IRON)


func _nest():
	# The deserted nest of a giant raptor. Broken stone flanks the old roost.
	for i in range(-3, 4):
		var h := 3.6 - .66 * absf(i)
		crag(X * i * 1.3 - Y * 2., Vector3(1.21, h + 2., 1.46), ["5b4c45", "756455", "a3845e"])
	for i in 52:
		var a := TAU * i / 13. + rng.randf_range(-.27, .27)
		var p := Y * (2.81 + i * .023)
		var span := Vector3(2. + i * .011, 1., 1.34)
		var u := X.rotated(Y, a) * span
		var v := X.rotated(Y, a + .77) * span
		beam(p + u, p + v + Y * .21, .13, TIMBER[i % 4], .043, 5)
		beam(p + u, p + u * 1.22 + Y * .45, .06, ROPE, .017, 4)
	for i in 3:
		var p := Vector3(i * 1.14 - 1, 3.17, .25 - .39 * (i % 2))
		beam(p, p + Y * .93, .55, "cabf91", .48, 12)
		crag(p + Y * .87, Vector3(.48, .52, .48), ["c2dacf", "a2c9c4", "d1d5bd"], 12, .24)


func _shell():
	# A fluted giant clam. The umbo and mantle shelter a nacre sphere.
	for i in range(-7, 8):
		var a := i * .157
		var dir := Y.rotated(Z, a)
		var foot := Y * .16
		var tip := dir * (5. - .1 * absf(i)) - Z * .77
		var other := dir.rotated(Z, .157) * (5. - .1 * absf(i + 1)) - Z * .77
		if i < 7:
			quad(foot, tip, other, foot, "638ba0" if i % 2 else "a7acbe")
		beam(foot, tip, .06, "dcaea8", .17, 6)
		beam(tip - dir * .27, tip + dir * .22, .23, "efd5ca", .15, 7)
		beam(foot, X * 3.8 * sin(a) + Z * 1.46 * cos(a) + Y * .43, .075, "c78793", .26)
	var core := Y * 1.97 + Z * .58
	for i in range(-6, 6):
		var a := i * PI / 12
		var b := (i + 1) * PI / 12.
		beam(
			core + Y * sin(a),
			core + Y * sin(b),
			maxf(.011, cos(a)),
			["afdbd8", "d0f1e0", PEARL][(i + 6) / 4],
			maxf(.011, cos(b)),
			16
		)


func _chasm():
	# A lamellar ice shelf over mineral-blue vertical fractures.
	var blue := ["24416b", "305988", "699cca", "9edced", "e2f5ff"]
	for i in range(-7, 8):
		var p := X * i * .59 + Z * rng.randf_range(-.44, .37)
		var h := 5.1 + sin(i * .65) * .91
		crag(p - Y * 1.89, Vector3(.69, h + 1.89, 1.05), blue, 6, .97)
		if abs(i) > 3:
			beam(p + Z * .9, p + Z * .92 + X * i * .15 + Y * h, .45, blue[3], .016, 5)
		else:
			slab(p + Z + Y * h, Vector3(.82, .43, 1.2), blue[4], 0., .19 * cos(i * .68))
			for j in range(-1, 2):
				var tip := p + Z * 1.47 + Y * h + X * j * .17
				beam(
					tip,
					tip - Y * rng.randf_range(.58, 2.56),
					.116,
					blue[rng.randi_range(2, 4)],
					.009,
					6
				)


func _cathedral():
	for s: float in [-1., 1.]:
		var p := X * 3.55 * s
		for j in range(11):
			var a := TAU * j / 11.
			var root := p + X.rotated(Y, a) * 1.51 - Y * .84
			var knee := p + X.rotated(Y, a + .58) * .8 + Y * 2.28
			var bend := p * .77 + Y * 4.08 + X.rotated(Y, a + 1.16) * .63
			var cusp := Y * 5.85 + X.rotated(Y, a) * .56
			var bark: String = BARK[j % 4]
			beam(root, knee, .53, bark, .34)
			beam(knee, bend, .35, bark, .26)
			beam(bend, cusp, .28, bark, .15)
			var b := bend.lerp(cusp, rng.randf())
			rope(b, b - Y * rng.randf_range(.55, 2.5) + X * .25, .2, .038, "628447")
			crag(b + Y * .65, Vector3(.92, 1.38, .83), ["1f4535", "3a6937", "83a44f"])
	rope(-X * 2.9 + Y * 3.21, X * 2.9 + Y * 3.21, .53, .055, ROPE)
	for i in range(-2, 3):
		var bell := X * i * .64 + Y * (2.68 + .026 * i * i)
		beam(bell, bell - Y * .25, .04, ROPE)
		beam(bell - Y * .24, bell - Y * .52, .093, BRONZE, .18)


func _tideway():
	var stone := ["8a6750", "b9906b", "d7b98e", "9c705a"]
	for i: int in [-1, 0, 1]:
		var p := X * i * 3.38
		for j in range(9):
			slab(p + Y * (j * .49 - 1.91), Vector3(1.11, .47, 1.22), stone[j % 4], .016 * sin(j))
		slab(p + Y * 2.29, Vector3(1.43, .28, 1.48), stone[2])
		if i != 1:
			arch(p + Y * 2.41 + X * 1.69, 1.12, .57, 1.15, stone, 15, PI if i == -1 else 1.19)
	for i in range(-4, 2):
		slab(X * i * .88 + Y * 4.17, Vector3(.858, .32, 1.45), stone[1])
		slab(X * i * .88 + Y * 4.41 + Z * .61, Vector3(.85, .25, .27), stone[2])
	for i in range(15):
		var p := Vector3(rng.randf_range(-4., 4.), -.68, rng.randf_range(.47, 1.64))
		crag(p, Vector3(.46, rng.randf_range(.58, 1.38), .39), stone, 5)
