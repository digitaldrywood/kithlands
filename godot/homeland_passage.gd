extends "res://wild_carving.gd"
## Each town's first crossing carries its own industry or rite overhead.
## Built in bridge-local metres. Z follows the road and the outer abutments
## sit beyond the navigation rectangles, including diagonal footpaths.

const HALF := 3.39
const OAK := "704735"
const BRONZE := "b57743"
const GILT := "e2b768"
const IRON := "35313a"
const HEMP := "cfb48a"


static func site(rooms: Array) -> Transform2D:
	for room in rooms:
		if room.key != "path_0":
			continue
		var r: Rect2 = room.rect
		var turn := PI / 2. if r.size.x > r.size.y else 0.
		var frame := Transform2D(-turn, r.get_center())
		for offset: float in [0., 1., -1., 2., -2., 3., -3.]:
			var test := frame.translated_local(Vector2(0, offset))
			if (
				_clear(rooms, test.x * HALF + test.origin)
				and _clear(rooms, -test.x * HALF + test.origin)
			):
				return test
	return Transform2D.IDENTITY


static func _clear(rooms: Array, p: Vector2) -> bool:
	for room in rooms:
		var r: Rect2 = room.rect
		if r.grow(.83).has_point(p):
			return false
	return true


func mount(region: Node3D, id: String, chapter: Dictionary, houses: Array[Vector2]) -> void:
	var frame := site(chapter.rooms)
	if frame == Transform2D.IDENTITY:
		return
	var height: float = region.footing.dressing.height(frame.origin)
	var base := Node3D.new()
	base.name = "Passage"
	base.position = Vector3(frame.origin.x, height, frame.origin.y)
	base.rotation.y = -frame.get_rotation()
	region._scenery(base)
	for side: float in [-1., 1.]:
		houses.append(frame.origin + frame.x * HALF * side)
	match id:
		"alden":
			_hoist()
		"rook":
			_buckets()
		"mira":
			_pergola()
		"brin":
			_siphon()
		"kest":
			_flight()
		"fenn":
			_shell()
		"vara":
			_winter()
		"oren":
			_grove()
		"sol":
			_ruin()
	var model := MeshInstance3D.new()
	model.mesh = finish()
	model.material_override = region.materials.Craft
	base.add_child(model)


func _posts(high: float, wood: String, radius := .23):
	for side: float in [-1., 1.]:
		var p := X * HALF * side
		beam(p - Y * 3., p + Y * high, radius, wood, radius * .84, 9)
		for h: float in [.23, 1., high - .46, high - .07]:
			beam(p + Y * h, p + Y * (h + .124), radius * 1.15, BRONZE, -1., 10)
		beam(p - Y * 3., p + Y * .67, radius * 1.78, "54474a", -1., 8)
		beam(p + Y * .67, p + Y * .84, radius * 1.87, IRON, radius * 1.35, 8)


func _hoist():
	_posts(5.28, OAK, .29)
	for face: float in [-1., 1.]:
		var p := Z * face * .28
		slab(p + 4.98 * Y, Vector3(8.23, .36, .23), "ab6234")
		for side: float in [-1., 1.]:
			beam(p + X * side * HALF + Y * 3.1, p + X * side * 1.72 + Y * 4.91, .145, OAK)
			var hub := X * side * 1.3 + Y * 4.73 + p
			beam(hub, hub + p * .64, .5, IRON, -1., 16)
			beam(hub + p * .64, hub + p * .78, .41, BRONZE, -1., 16)
			beam(hub + p * .78, hub + p, .13, GILT)
			for i in 8:
				var v := Y.rotated(Z, TAU * i / 8.)
				beam(hub + p * .78 + v * .08, hub + p * .78 + v * .4, .044, OAK)
			rope(hub + Y * .49, p + side * X * 3.49 + Y * 5.39, .17, .027, HEMP)
	for i in 12:
		var x: float = (i - 5.5) * .216
		slab(Vector3(x, 3.7, 0), Vector3(.21, .26, .68), "885131" if i % 2 else "ac7749")
	for side: float in [-1., 1.]:
		for face: float in [-1., 1.]:
			beam(
				Vector3(side * 1.28, 4.78, .36 * face),
				Vector3(side * 1.04, 3.53, .36 * face),
				.043,
				HEMP
			)
		slab(Vector3(side * 1.04, 3.53, 0), Vector3(.16, .1, .89), IRON)


func _buckets():
	for side: float in [-1., 1.]:
		var p := X * side * HALF
		for i in 4:
			var a := TAU * i / 4.
			crag(
				p + Vector3(.3 * cos(a), -2.7, .31 * sin(a)),
				Vector3(.32, 7.56 + .6 * sin(a), .33),
				["522c32", "392735", "85352c"],
				6,
				.66
			)
		slab(p + 4.83 * Y, Vector3(1.23, .21, 1.14), IRON)
		slab(p + 5.01 * Y, Vector3(.88, .14, .91), "ff8a39")
		slab(p + 5.21 * Y, Vector3(1., .28, 1.), IRON)
	for face: float in [-1., 1.]:
		rope(
			X * -3.9 + 5.47 * Y + Z * face * .25,
			X * 3.9 + 5.47 * Y + Z * face * .25,
			.64,
			.061,
			IRON
		)
	for x: float in [-2.26, 0., 2.26]:
		var p := X * x + Y * (4.83 + .64 * pow(x / 3.9, 2))
		beam(p - Z * .42, p + Z * .42, .144, BRONZE)
		for face: float in [-1., 1.]:
			beam(p + Z * face * .25, p + Z * face * .52 - Y * .79, .063, IRON)
		p -= .92 * Y
		beam(p - Y * .54, p + Y * .4, .29, IRON, .554, 11)
		for h: float in [-.39, .04, .31]:
			beam(p + Y * h, p + Y * (h + .08), .486 + h * .29, BRONZE, -1., 11)
		beam(p + .4 * Y, p + .43 * Y, .47, "ff7838", .43, 11)
		for i in 6:
			crag(
				p + Vector3(rng.randf_range(-.22, .22), .4, rng.randf_range(-.22, .22)),
				Vector3(.17, .21, .16),
				["c75224", "ff9e42", "69262e"],
				5
			)


func _spray(p: Vector3, r: float, palette: Array):
	var start := rng.randf() * TAU
	for j in 9:
		var dir := X.rotated(Y, start + j * 2.4)
		var spread := dir.cross(Y) * r * .246
		var tip := p + (dir * rng.randf_range(.48, 1.) + Y * rng.randf_range(-.24, .83)) * r
		var stem := p.lerp(tip, .46) + Y * r * .37
		for side: float in [-1., 1.]:
			var edge := stem + spread * side - Y * .145 * r
			quad(p, stem, tip, edge, palette[j % 3])


func _pergola():
	_posts(3.87, "786444")
	for side: float in [-1., 1.]:
		beam(Vector3(HALF * side, 3.65, -1.67), Vector3(HALF * side, 3.65, 1.67), .13, "886238")
		for i in 4:
			var end := Vector3(HALF * side, 3.65, (i - 1.5) * .88)
			beam(X * side * HALF + Y * 2.52, end, .078, OAK)
	for i in 5:
		var p := Vector3(0, 3.56, (i - 2) * .72)
		beam(p - 4.18 * X, p + 4.18 * X, .108, "89633b")
		rope(p - X * HALF, p + X * HALF, .32, .038, "648245")
		for j in 19:
			var x: float = (j - 9) * .42
			var a := p + Vector3(x, -.32 + .32 * pow(x / HALF, 2), rng.randf_range(-.15, .15))
			_spray(a, .57, ["5b7238", "849945", "325839"])
			if (i + j) % 3 == 0:
				continue
			var hue: String = ["c9648e", "ef9fc7", "bd6e9f"][j % 3]
			for k in 2:
				var b := a + Vector3(k * .093, 0, k * .052)
				beam(b, b - Y * rng.randf_range(.23, .58), .112, hue, .02, 5)


func _siphon():
	_posts(4.82, IRON, .39)
	for side: float in [-1., 1.]:
		var p := X * side * HALF
		beam(p - Y * .6, p + Y * 3.66, .55, "5c777a", -1., 14)
		for h: float in [.57, 1.62, 2.64, 3.58]:
			beam(p + Y * h, p + Y * (h + .144), .626, BRONZE, -1., 14)
		for i in 6:
			var a := i * PI / 12.
			var b := a + PI / 12
			var c := p - X * 1.39 * side + Y * 3.65
			var u := Vector3(side * cos(a), sin(a), 0)
			var v := Vector3(side * cos(b), sin(b), 0)
			beam(c + u * 1.39, c + v * 1.39, .53, "b16f47", -1., 14)
			beam(c + u * 1.39, c + u * 1.39 + (v - u) * .25, .59, "476761", -1., 14)
	beam(Y * 5.04 - X * 2.1, Y * 5.04 + X * 2.1, .53, "bb754b", -1., 16)
	for i in 6:
		var p := Y * 5.04 + X * (i - 2.5) * .73
		beam(p - X * .068, p + X * .068, .613, IRON, -1., 18)
		for j in 12:
			var q := p + Y.rotated(X, j * PI / 6.) * .57
			beam(q - X * .088, q + X * .088, .056, GILT, -1., 5)


func _flight():
	_posts(6.31, "6a4732", .197)
	for side: float in [-1., 1.]:
		var mast := X * HALF * side + Y * 6.24
		rope(mast, 4.49 * Y, .42, .046, HEMP)
		rope(mast - Y * .87, 4.75 * Y + X * side * 2.73, .14, .042, HEMP)
		beam(mast, mast + Y * .47, .13, BRONZE, .01)
		var hub := 4.67 * Y
		var spar := hub
		var sail := hub
		for j in 12:
			var t := j / 11.
			var a := hub + X * side * t * 2.89 + Y * sin(t * PI) * .54
			var b := a + Vector3(.67 * side, -.97 + t * .92, .63 + .42 * t)
			# A continuous hide sail between the ribs catches wind above the road.
			var cloth := a.lerp(b, .54)
			if j > 0:
				beam(spar, a, .062, BRONZE)
				quad(spar, a, cloth, sail, "912d2a" if j % 3 else "e7ac5e")
			spar = a
			sail = cloth
			var n := X * .178 + Y * (.074 * side)
			var mid := a.lerp(b, .73) + Z * .14
			quad(a, mid + n, b, mid - n, "754839" if j % 2 else "995339")
			quad(a, a + n, mid + n, mid - n, "e6be81")
			beam(a, b, .025, HEMP)
			if j % 3 == 0:
				rope(b, b - Y * .63 + Z * .44, .16, .039, "d9402d")
		beam(hub + Z * .28, hub + X * side * 2.94, .17, "a76847", .08)
	beam(Y * 4.68 - Z * .52, Y * 4.68 + Z * 1.63, .23, HEMP, .06)
	beam(Y * 4.67 - Z * .39, Y * 4.51 - Z * .86, .184, GILT, .01)


func _shell():
	for side: float in [-1., 1.]:
		var p := X * HALF * side
		for j in 8:
			var a := TAU * j / 8
			var v := Vector3(cos(a), 0, sin(a))
			var q := p + v * .4 + Y * (2.78 + .44 * sin(3. * a))
			beam(p - 3. * Y + v * .35, q, .254, "287c89", .156, 7)
			beam(q - Y * .06, q + Y * .19, .184, "69d1bf", .17, 7)
			beam(q + Y * .19, q + Y * .2, .117, "165271", .117, 7)
		var apex := Y * 3.52
		beam(p + Y * 2.98, apex, .3, "467e71", .21)
		var prev := apex + Y * 2.96
		for j in range(1, 17):
			var t := j * 1.82 / 16.
			var v := apex + Vector3(side * 3.59 * sin(t), 2.96 * cos(t), -.58 * sin(t))
			var tip := apex.lerp(v, .51) + Z * .444
			var last := apex.lerp(prev, .51) + Z * .444
			var tint: String = ["ed9978", "ffcb9b", "efad91"][j % 3]
			quad(apex, last, tip, apex, "deb9a1")
			quad(last, prev, v, tip, tint)
			beam(apex, tip, .036, "fcdfbf", .055)
			beam(tip, v, .055, "fcdfbf", .1)
			beam(v, prev, .107, "fbd9b6")
			prev = v
	for i in 9:
		var n := Y.rotated(X, TAU * i / 9)
		beam(Y * 3.62, Y * 3.62 + n * .42, .316, "a9ffef", .12, 9)


func _winter():
	for side: float in [-1., 1.]:
		var p := X * side * HALF
		for i in 5:
			var a := i * TAU / 5.
			var b := p + Vector3(.346 * sin(a), 2.8 + i * .39, .346 * cos(a))
			beam(b - Y * 6., b, .331, "6292ae", .32, 6)
			beam(b, b + Y * 1.24, .32, "b3e0ed", .017, 6)
	arch(Y * 2.21, 3.05, .58, .62, ["7bbcdb", "9ed9ef", "6686b7"], 19)
	for i in range(-6, 7):
		var a := i * .189
		var p := Y.rotated(Z, a) * 3.09 + Y * 2.21
		var q := p - Y * (.51 + .58 * cos(i * 1.57))
		beam(p, q, .027, GILT)
		beam(q + Y * .19, q, .056, "d2e5ef", .166, 5)
		beam(q, q - Y * .37, .166, "aad9ff", .008, 5)
		for face: float in [-1., 1.]:
			var pin := p + Z * face * .34 + Y.rotated(Z, a) * .23
			beam(pin, pin + Z * face * .085, .157, GILT, .08, 4)


func _grove():
	for side: float in [-1., 1.]:
		var p := X * side * HALF
		for j in 6:
			var a := j * TAU / 6.
			var last := p + Vector3(.34 * sin(a), -2.8, .34 * cos(a))
			for i in 12:
				var t := i / 11.
				var bend := a + t * 6.2
				var r := maxf(0., (t - .5) * 2.)
				var q := (
					p
					+ Vector3(.42 * sin(bend), t * 5.95, .42 * cos(bend))
					- X * side * 4.04 * r * r
				)
				beam(last, q, .282 - .163 * t, "664028" if j % 2 else "815139", .267 - .153 * t, 5)
				if i > 7 and j % 2 == 0:
					var foliage := q + Y * rng.randf_range(.13, .49)
					_spray(foliage, 1.08, ["356344", "408455", "819641"])
					var end := q - Y * rng.randf_range(.54, 1.04)
					rope(q, end, .09, .048, "568442")
					beam(end, end - Y * .27, .154, "ecc15d", .013)
				last = q


func _ruin():
	var colors := ["866a53", "b89c77", "a28b69", "d8c090"]
	for side: float in [-1., 1.]:
		var p := X * side * HALF
		beam(p - 3. * Y, p + Y * .51, .71, colors[0], -1., 10)
		for j in 6:
			var a := p + Y * (.51 + j * .49)
			beam(a, a + Y * .47, .547, colors[j % 3], .54, 14)
			for i in 12:
				var q := a + X.rotated(Y, i * PI / 6.) * .518
				beam(q, q + Y * .47, .07, colors[2], .057, 5)
		slab(p + Y * 3.52, Vector3(1.45, .21, 1.45), colors[3])
		slab(p + Y * 3.74, Vector3(1.27, .22, 1.27), "4c7773")
	arch(Y * 3.83, 3.06, .67, .87, colors, 10, 1.26)
	arch(Y * 3.83, -3.61, .52, .85, colors, 6, -.89)
	for i in 9:
		var a := X * (i - 4) * .78 + Y * 3.79
		var b := a + X * .39
		beam(a - X * .39, b, .12, "547977")
		if i % 2 == 0:
			beam(a, a - Y * .38, .023, BRONZE)
			beam(a - Y * .38, a - Y * .69, .1, GILT, .196, 10)
			beam(a - Y * .69, a - Y * .77, .2, BRONZE, -1., 10)
