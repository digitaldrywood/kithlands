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
			prop.mesh = preload("res://hollow_coffer.gd").new(id).build(id)
			prop.material_override = region.materials.Craft
			prop.rotation.y = -.17
			region.hollow_chest(site.id, prop, id)
		else:
			prop.scale = Vector3.ONE * 1.25
			prop.material_override = region.materials.Craft
			_garden(region, id, Vector2(site.x, site.z))
		preload("res://harvest_contact.gd").attach(prop, region.footing.grade(prop.position))
	if chest == Vector2.ZERO:
		return
	var anchor := chest + (Vector2(-.75, -5.21) if id == "oren" else Vector2(1.3, -4.97))
	# Leave room for the suspended ore skip in front of the winch.
	if id == "brin":
		anchor.y -= .74
	elif id == "kest":
		anchor.x -= 4.2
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
	# A stalled winch still holds the last load of blue ore.
	var slate := ["51454a", "594f49", "795f53", "988470"]
	for i in range(-5, 6):
		crag(X * .86 * i - Y * 1.5 - Z * .68, Vector3(.86, 3.09 + absf(i) * .6, 1.), slate)
	for side: float in [-1., 1.]:
		var post := X * 2.32 * side + Z
		slab(post + Y, Vector3(.35, 6.74, .44), TIMBER[1])
		beam(post + Y * 2., post - X * side + Y * 3.59, .2, TIMBER[2], .21, 4)
	slab(Y * 3.65 + Z, Vector3(6., .44, .45), TIMBER[2])
	for side: float in [-1., 1.]:
		var post := X * 2.32 * side + Z
		slab(post - Y * .2, Vector3(.58, 1.42, .65), slate[1])
		for h: float in [.55, 3.65]:
			var band := post + Y * h
			slab(band, Vector3(.43, .25, .54), IRON)
			beam(band + .25 * Z, band + .32 * Z, .082, BRONZE, .08, 6)

	# Both shafts reach back into the frame. A few stripped teeth expose
	# the iron ring on the idle side of the wheel.
	var wheel := Vector3(-2.32, 1.72, 1.48)
	arch(wheel, .68, .16, .21, [IRON, "55413c"], 18, TAU)
	for i in 18:
		var a := TAU * i / 18.
		var d := X.rotated(Z, a)
		if i not in [7, 8, 13]:
			slab(wheel + d * .91, Vector3(.22, .17, .18), BRONZE, 0., a)
		if i % 3 == 0:
			beam(wheel, wheel + d * .75, .093, IRON, .067, 5)
	var drum := wheel + .35 * Z
	var sheave := Vector3(-.28, 3.65, drum.z)
	for hub: Vector3 in [drum, sheave]:
		beam(hub - Z * .72, hub + Z * .11, .16, IRON, .16, 8)
		beam(hub - Z * .19, hub + Z * .06, .28, "865739", .28, 12)
		beam(hub + Z * .06, hub + Z * .12, .32, IRON, .32, 12)
		beam(hub + Z * .12, hub + Z * .2, .14, BRONZE, .12, 6)
	var tangent := drum.direction_to(sheave).rotated(Z, PI / 2.) * .28
	beam(drum + tangent, sheave + tangent, .052, ROPE, .052, 5)
	var hitch := Vector3(0., 2.32, drum.z)
	beam(sheave + X * .28, hitch, .052, ROPE, .052, 5)
	beam(hitch + Y * .08, hitch - Y * .12, .107, IRON)

	# Four stays tie into iron straps on the front and back of the skip.
	var skip := Vector3(0., .38, hitch.z)
	slab(skip, Vector3(2.32, .16, .97), TIMBER[0])
	for side: float in [-1., 1.]:
		slab(skip + X * side * 1.09 + Y * .45, Vector3(.14, .86, .94), TIMBER[1])
		var face := skip + Z * side * .48
		for j in 3:
			slab(face + Y * (.2 + .275 * j), Vector3(2.34, .26, .12), TIMBER[j])
		for s: float in [-1., 1.]:
			var strap := face + X * s * .91
			slab(strap + Y * .42, Vector3(.153, 1., .165), IRON)
			beam(strap + Y * .89, hitch, .047, ROPE, .047, 5)
			beam(strap + Y * .75, strap + Y * .75 + Z * side * .12, .063, BRONZE, .025, 5)
	for i in 5:
		var ore := skip + X * ((i - 2) * .39) + Y * .48
		crag(ore, Vector3(.31, .64 + .14 * sin(4. * i), .37), slate, 5)
		if i % 2 == 0:
			beam(ore, ore + Y * (.96 - .05 * i) + X * (i - 2) * .1, .18, "80cddd", .009, 5)


func _nest():
	# A wind-scoured ledge. Roots find the joints between the columns.
	var shale := ["504943", "685c50", "89715b", "a3845e"]
	for i in range(-3, 4):
		var high := 3.14 - .67 * maxf(0., absf(i) - 1.) + rng.randf_range(-.18, .13)
		var p := X * i * 1.22 + Z * rng.randf_range(-.26, .26)
		crag(p - Y * 2., Vector3(1.23, high + 2., 1.44), shale)
		for j in 2:
			var ledge := p + Vector3(.36 * (2 * j - 1), high - .68 - .36 * j, 1.)
			crag(ledge - Y * 2.8, Vector3(.67, 2.8, .66), shale, 6, .83)
			crag(ledge - Y * .21, Vector3(.64, .28, .51), ["384525", "606833", "838040"], 6)
			var root := ledge - Z * .42 + Y * .18
			for step in 4:
				var end := ledge + Vector3(.17 * sin(i + 2 * step), -.54 * step, .39 + .095 * step)
				beam(root, end, .073 - step * .016, BARK[j], .056 - step * .016, 4)
				if step < 3 and end.y > .26:
					for side: float in [-1., 1.]:
						var bud := root.lerp(end, .42 + side * .26)
						var mid := bud + Vector3(.13 * side, -.12, .087)
						var tip := bud + Vector3(.22 * side, -.35, .16)
						var width := Vector3(.078, .06 * side, 0.)
						quad(bud, mid + width, tip, mid - width, "788231" if side > 0. else "485727")
				root = end
	# A dark bowl below the clutch prevents gaps between woven branches.
	beam(Y * 2.61, Y * 3.31, 1.27, BARK[0], 1.68, 13)
	for i in 24:
		var a := TAU * i / 12. + rng.randf_range(-.13, .13)
		var start := X.rotated(Y, a) * 1.63 + Y * rng.randf_range(2.55, 2.94)
		var end := X.rotated(Y, a + .86) * 2.24 + Y * rng.randf_range(3.12, 3.61)
		beam(start, end, .135, BARK[i % 4], .052, 5)
	for i in 64:
		var a := TAU * i / 13. + rng.randf_range(-.22, .22)
		var p := Y * (2.76 + i * .018)
		var span := Vector3(1.87 + i * .012, 1., 1.32 + i * .004)
		var u := X.rotated(Y, a) * span
		var v := X.rotated(Y, a + .82) * span
		var start := p + u
		var end := p + v + Y * rng.randf_range(-.12, .37)
		beam(start, end, .14, BARK[i % 4], .057, 5)
		var fork := start.lerp(end, .23)
		beam(fork, start + u * .18 + Y * rng.randf_range(.12, .55), .062, TIMBER[i % 4], .015, 4)
		if i % 3 == 0:
			beam(fork, end + v * .21 + Y * .29, .045, ROPE, .009, 4)
	_egg(Vector3(-1.03, 4., .19), .39, "88bfb5")
	_egg(Vector3(.06, 4.18, -.48), -.12, "b7d9ce")
	_egg(Vector3(.96, 3.98, .36), -.53, "90c5bb")


func _egg(center: Vector3, lean: float, shell: String) -> void:
	# Narrower toward the crown. Share the latitude rings for smooth lighting.
	var first := _points.size()
	const SIDES := 14
	const RINGS := 10
	for j in RINGS + 1:
		var angle := PI * j / RINGS
		var h := -cos(angle)
		var radius := .61 * (1. - .17 * h)
		var dr := radius * cos(angle) - .104 * sin(angle) * sin(angle)
		for i in SIDES:
			var spoke := X.rotated(Y, TAU * i / SIDES)
			var local := spoke * radius * sin(angle) + Y * .99 * h
			_points.append(center + local.rotated(Z, lean))
			var normal := (spoke * .99 * sin(angle) - Y * dr).normalized()
			_normals.append(normal.rotated(Z, lean))
			var shade := smoothstep(-.66, .32, h)
			_paint.append(paint("48382c").lerp(paint(shell), shade))
			if j == 0:
				continue
			var a := first + (j - 1) * SIDES + i
			var b := first + (j - 1) * SIDES + (i + 1) % SIDES
			if j > 1:
				_indices.append_array(PackedInt32Array([a, a + SIDES, b]))
			if j < RINGS:
				_indices.append_array(PackedInt32Array([b, a + SIDES, b + SIDES]))


func _shell():
	# The divers' old landing has collapsed into the bed. A mature bivalve
	# grows through the gap, cupping the pearl on its lower mantle.
	var limestone := ["2b4855", "426a70", "6b8581", "749a95"]
	for i in range(-6, 7):
		var foot := X * i * .73 + Z * rng.randf_range(-.45, .47)
		var h := rng.randf_range(.32, .72)
		crag(foot - Y * 3.36, Vector3(.74, h + 3.36, 1.11), limestone, 7, .8)
	for i in range(-8, 8):
		_flute(i)
	_pearl(Y * 1.85 + Z * .49)
	_landing(limestone)


func _rib(angle: float, t: float, lower: bool) -> Vector3:
	# Alternating raised pleats and recesses, with a scalloped outer lip.
	var ridge := cos(TAU * angle)
	var a := angle * .153
	var flare := 4.68 - .65 * pow(absf(angle) / 8., 2.) + .11 * ridge
	if lower:
		return Vector3(
			sin(a) * 3.51 * t,
			.51 + t * t * (.54 + .09 * ridge),
			-.19 + t * cos(a) * (2.19 + .079 * ridge)
		)
	return Vector3(
		sin(a) * flare * t,
		.54 + t * cos(a) * flare,
		-.27 + t * (.13 * ridge - .86 * sin(PI * t) - .34)
	)


func _flute(i: int) -> void:
	var pearl := ["517789", "60869b", "81a9b5", "aecac7", "e9c4aa"]
	var coral := ["7e596a", "98657b", "bf8186", "d79592", "edc7b1"]
	for lower in [false, true]:
		var colors := coral if lower else pearl
		for j in 5:
			var inner := j * .2
			var outer := inner + .2
			for half in 2:
				var a := i + half * .5
				var u := _rib(a, inner, lower)
				var v := _rib(a, outer, lower)
				var w := _rib(a + .5, outer, lower)
				var b := _rib(a + .5, inner, lower)
				var color: String = colors[j] if half == 0 else colors[maxi(0, j - 1)]
				# Craft is double sided. Wind each facet toward the nacre
				# interior, facing up on the lower valve and out on the fan.
				if lower:
					quad(u, v, w, b, color)
				elif j == 0:
					quad(u, w, v, u, color)
				else:
					quad(u, b, w, v, color)
				if j == 4:
					beam(v, w, .061, PEARL, .053, 5)
			if not lower:
				beam(
					_rib(i, inner, false),
					_rib(i, outer, false),
					.028 + .027 * inner,
					"b8cec6",
					.03 + .03 * outer,
					4
				)


func _pearl(core: Vector3) -> void:
	for i in range(-6, 6):
		var a := i * PI / 12
		var b := (i + 1) * PI / 12
		beam(
			core + Y * sin(a),
			core + Y * sin(b),
			maxf(.011, cos(a)),
			["8dbabb", "b6d6ce", "f4e9db"][(i + 6) / 4],
			maxf(.011, cos(b)),
			16
		)
	for i in 14:
		var a := i * TAU / 14.
		var p := Y * .46 + Z * .49 + X.rotated(Y, a) * .72
		beam(p, p + Y * .66 - X.rotated(Y, a) * .084, .16, "a85e77", .105, 6)


func _landing(blocks: Array) -> void:
	# Part of the east arcade is still standing. The west quay has slumped
	# under its old tackle, leaving the divers' tarred catch bags hanging.
	for x: float in [-5.04, 3.64, 6.04]:
		var root := X * x - Z * 1.21
		var h := 1.14 if x < 0 else 2.62
		slab(root - Y * 1.36, Vector3(1.21, 3.76, 1.34), blocks[0])
		for i in 2 if x < 0 else 5:
			slab(
				root + Y * (.84 + i * .39),
				Vector3(.89, .374, .91),
				blocks[(i + 1) % 3],
				rng.randf_range(-.08, .08)
			)
		slab(root + Y * (h + .31), Vector3(1.24, .23, 1.23), blocks[3], .03 if x > 0 else .15)
		beam(root + Y * h, root + Y * (h + .21), .64, blocks[1], .78, 8)
		if x > 0:
			for j in 4:
				slab(
					root + Y * (1.14 + j * .4) + Z * .478,
					Vector3(.14, .17, .05),
					BRONZE,
					0.,
					PI * .25
				)
	var spring := Vector3(4.84, 3.02, -1.21)
	arch(spring, 1.18, .53, 1.02, blocks, 13)
	arch(spring + Z * .51, 1.18, .116, .16, ["88b8ac", "c1ab81"], 13)
	slab(spring + Y * 1.41, Vector3(.33, .78, 1.21), "cda265")
	# Broken upper course and a tide-worn ring for the diving rope.
	for i in 4:
		crag(
			spring + X * (i - 1.5) * .51 + Y * (1.64 - .15 * absf(i - 1.5)),
			Vector3(.31, .32, .41),
			blocks,
			6
		)
	beam(Vector3(4.84, 4.47, -1.22), Vector3(4.84, 4.47, .21), .089, BRONZE, .089)
	rope(Vector3(4.84, 4.48, .18), Vector3(5.96, 1.51, -.73), .61, .038, ROPE)
	var foot := Vector3(-4.86, .24, .48)
	var pivot := foot + Y * 2.95 - X * .42
	beam(foot - Y * 2.6, pivot, .178, TIMBER[0], .13)
	beam(pivot - X * .42, pivot + X * 2.2 - Y * .35, .117, TIMBER[2], .093)
	beam(foot + Y * 1.72 - X * .25, pivot + X * 1.29 - Y * .23, .086, TIMBER[1])
	for i in 3:
		beam(pivot - Y * (.18 + i * .112), pivot - Y * (.095 + i * .112), .175, ROPE, .17)
	for i in 2:
		var hook := pivot + X * (1.32 + i * .67) - Y * (.26 + i * .09)
		var neck := hook - Y * (.64 + i * .38)
		beam(hook, neck, .026, ROPE)
		beam(neck, neck - Y * .26, .11, "89623c", .29)
		beam(neck - Y * .26, neck - Y * .8, .29, "4f665d", .22)
		beam(neck - Y * .8, neck - Y * .9, .22, "876346", .139)
		for j in 4:
			var seam := neck - Y * (.27 + j * .15)
			beam(seam, seam - Y * .038, .308 - j * .019, ROPE, .302 - j * .019)
		for j in 5:
			var d := X.rotated(Y, j * TAU / 5.)
			beam(neck - Y * .26 + d * .298, neck - Y * .83 + d * .225, .019, ROPE, .018, 4)
	for i in 7:
		var root := Vector3(-5.11 + i * .47, .07, 1.38)
		slab(root, Vector3(.42, .29, .97), blocks[i % 3], -.15, .21 * sin(i))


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
	var after_ice := rng.state
	_frozen_register()
	rng.state = after_ice


func _frozen_register() -> void:
	# An ice reader's instrument, with the lower rim split by the thaw.
	# Stretch in model space to compensate for the low glacier's Y scale.
	var hub := Vector3(-.32, 2.29, 1.46)
	var rim := Vector3(1., 1.32, 1.)
	var bronze := ["77412a", "366060", "986341", "528682"]
	beam(hub - Z * 1.15, hub + Z * .04, 1.12, "2c414f", 1.14, 32)
	for j in 48:
		var a := TAU * j / 48.
		var u := X.rotated(Z, a) * rim
		var v := X.rotated(Z, a + TAU / 48.) * rim
		var p := hub + Z * .08
		quad(p, p + v * 1.13, p + u * 1.13, p, "123045" if j % 4 else "284759")
		if j < 32 or j > 34:
			var edge := 1.29 + .025 * cos(a * 9.)
			var lip := p + Z * .115
			quad(lip + u * 1.08, lip + v * 1.08, lip + v * edge, lip + u * edge, bronze[(j / 3) % 4])
			quad(lip + u * edge, lip + v * edge, p + v * 1.18 - Z * .58, p + u * 1.18 - Z * .58, "4b3d35")
			quad(lip + u * 1.08, p + u, p + v, lip + v * 1.08, BRONZE)
			beam(lip + u * 1.18, lip + v * 1.18, .031, "ebba70", .031, 4)
		var major := j % 4 == 0
		var start := p + Z * .024
		beam(start + u * 1.04, start + u * (.75 if major else .945),
			.053 if major else .018, "f5d193" if major else "6db8c1", .014, 4)
		beam(start + u * .58, start + v * .58, .014, "7ebfcb", .014, 3)
	for hand: Vector3 in [Vector3(-.77, .66, .16), Vector3(.35, 1.22, .22)]:
		beam(hub + Z * hand.z - hand * .19, hub + hand, .081, "f8ce79", .018, 6)
	beam(hub + Z * .09, hub + Z * .33, .17, BRONZE, .12, 10)
	beam(hub + Z * .33, hub + Z * .38, .09, "90f6ed", .075, 8)
	# Rows of suspended name tablets. Melt has freed several from their pins.
	for side: float in [-1., 1.]:
		var rail := hub + X * side * 2.17 + Y * .48
		beam(rail - X * .81, rail + X * .81, .078, "483836")
		for end: float in [-.72, .72]:
			var pin := rail + X * end
			beam(pin - Z * 1.33, pin + Z * .1, .115, "32545a", .09, 6)
			beam(pin + Z * .1, pin + Z * .14, .089, BRONZE, .053, 6)
			beam(pin - Z * .06, pin - Z * 1.24 - Y * .54, .055, "32545a", .08, 4)
		for j in 5:
			var top := rail + X * (j - 2) * .314
			var h := rng.randf_range(.49, 1.4)
			var tag := top - Y * h
			beam(top, tag, .024, BRONZE, .02, 4)
			if (j == 1 and side < 0) or (j == 3 and side > 0):
				continue
			slab(tag - Y * .34, Vector3(.241, .74, .11), "305969")
			slab(tag - Y * .34 + Z * .057, Vector3(.188, .64, .029), "86d6e5")
			beam(tag + Z * .08, tag + Z * .11, .083, "be7134", .064, 6)
			for k in 4:
				beam(tag + Vector3(-.06, -.19 - k * .09, .079),
					tag + Vector3(.045, -.16 - k * .095, .079), .015, "335867", .009, 3)
		for j in 6:
			var foot := Vector3(side * (j * .62 + .53), -.81, rng.randf_range(.74, 1.31))
			var h := rng.randf_range(.95, 1.31)
			crag(foot, Vector3(.76, h, .64), ["82accd", "aacade", "bed9ee"], 6, .31)
			if j % 2 == 0:
				var splinter := foot + Z * .24 + Y * .65
				beam(splinter, splinter + Vector3(side * .39, .93, .16), .22, "699cca", .019, 5)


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
	# The low tide road fell away east of the bell founder's span.
	var stone := ["ad8361", "c09b75", "d7b98e", "bd926a"]
	var tide := ["525f56", "627260", "756956", "6e6957", "77806a", "9e8c69"]
	for i: int in [-1, 0, 1]:
		var p := X * i * 3.38
		for j in 9:
			var color: String = tide[j] if j < tide.size() else stone[(j + i) % 4]
			var width := 1.23 if j < 5 else 1.08
			slab(p + Y * (j * .49 - 1.91), Vector3(width, .48, width + .12), color, .025 * sin(j))
		slab(p + Y * 2.29, Vector3(1.43, .28, 1.48), stone[2])
		if i != 1:
			arch(p + Y * 2.41 + X * 1.69, 1.12, .57, 1.15, stone, 15, PI if i == -1 else .84)
	for i in range(-4, 2):
		# The last coping stone has already slipped into the breach.
		var broken := i == 1
		var p := Vector3(.61, -.18, .89) if broken else X * i * .88 + Y * 4.17
		slab(p, Vector3(.858, .32, 1.45), stone[1], .29 if broken else 0., -.31 if broken else 0.)
		slab(p + Y * .24 + Z * .61, Vector3(.85, .25, .27), stone[2], 0., -.31 if broken else 0.)
	for i in range(15):
		var p := Vector3(rng.randf_range(-4., 4.), -.68, rng.randf_range(.47, 1.64))
		crag(p, Vector3(.46, rng.randf_range(.58, 1.38), .39), tide, 5)

	# Keep the seeded verge beyond the ruin identical when adding details.
	var after_rubble := rng.state
	for i in range(-1, 2):
		var pier := X * 3.38 * i
		slab(pier + .74 * Y, Vector3(1.24, .14, 1.38), "d6c4a4")
		slab(pier + 2.1 * Y, Vector3(1.25, .13, 1.34), "876c56")
		# Tide marks inlaid on the face of each pier.
		var gauge := pier + Vector3(.29, 1.4, .616)
		slab(gauge, Vector3(.2, 1.23, .072), "39645f")
		for j in 7:
			slab(gauge + Y * ((j - 3) * .165) + Z * .042, Vector3(.17 if j % 2 else .1, .045, .033), "e3b66f")
		if i < 1:
			# Recessed spandrels carry the surviving deck down to the arch.
			for j in 4:
				var extent: float = [.56, .69, .94, 1.23][j]
				var offset := (extent - .8) * (-.5 if i == 0 else .5)
				slab(pier + Y * (2.63 + j * .4) + X * offset, Vector3(extent + .8, .39, .92), stone[j])
	# A matching pair of broken springers survives on either side of the gap.
	for j in 3:
		var a := .22 * j + .11
		var wedge := Vector3(1.69 - 1.41 * cos(a), 2.41 + 1.41 * sin(a), 0.)
		slab(wedge, Vector3(.57, .295, 1.13), stone[j], 0., -a)
	# Copper stays fix the yoke into the masonry at both ends.
	for side: float in [-1., 1.]:
		var pin := Vector3(-1.69 + side * 1.21, 2.31, .72)
		slab(pin, Vector3(.23, .39, .11), "37655e")
		beam(pin, pin + Z * .13, .09, BRONZE, .066, 6)
		beam(pin + Z * .04, pin - X * side * .4 - Z * .29, .064, "6a482c")
	_founder_bell(Vector3(-1.69, 2.32, .29))
	rng.state = after_rubble


func _founder_bell(yoke: Vector3) -> void:
	slab(yoke, Vector3(2.83, .26, .34), TIMBER[0])
	for s: float in [-1., 1.]:
		slab(yoke + X * .84 * s, Vector3(.16, .32, .39), IRON)
		beam(yoke + X * .16 * s, yoke + X * .16 * s - Y * .39, .076, BRONZE, .076, 6)
	# Turn a hollow bronze casting. Green patina collects under the raised bands.
	var crown := yoke - Y * .34
	var profile := [
		Vector2(.09, .03), Vector2(.39, -.025), Vector2(.46, -.14),
		Vector2(.47, -.22), Vector2(.45, -.25), Vector2(.51, -.68),
		Vector2(.59, -.86), Vector2(.62, -.91), Vector2(.72, -.99),
		Vector2(.73, -1.08), Vector2(.63, -1.08), Vector2(.38, -.32), Vector2(.09, -.18)
	]
	var finish_colors := [
		"b18c55", "94724b", "e9b05b", "68472e", "407672", "658976",
		"e4a95a", "885e3d", "da9d4f", "7a5437", "3c352f", "483631"
	]
	for i in 16:
		var u := X.rotated(Y, TAU * i / 16.)
		var v := X.rotated(Y, TAU * (i + 1) / 16.)
		for j in finish_colors.size():
			var a: Vector2 = profile[j]
			var b: Vector2 = profile[j + 1]
			var top := crown + Y * a.y
			var base := crown + Y * b.y
			quad(top + u * a.x, top + v * a.x, base + v * b.x, base + u * b.x, finish_colors[j])
	beam(crown + Y * .06, crown - Y * 1.26, .094, IRON)
	beam(crown - Y * 1.14, crown - Y * 1.36, .15, BRONZE, .11)
