extends "res://wild_carving.gd"
## Physical traces described by field_waysides, ordered by the landing
## keys in field_crosscuts. The story still belongs to the server.
const OAK := "734730"
const GRAIN := "d1a461"
const INK := "1f2230"
const PAPER := "ebdbb1"
const GOLD := "e7af42"
const TARNISH := "679a83"
const SILVER := "bbd4e1"
const LEAF := "86b74d"
const STONE := "625463"
const BLUE := "4471ec"
const TEAL := "50c8bc"


func mount(
	region: Node3D, id: String, index: int, rooms: Array, houses: Array[Vector2], stop: Vector2
) -> void:
	var at := _bank(rooms, houses, stop)
	if not at.is_finite():
		return
	var item := MeshInstance3D.new()
	item.name = "Wayside" + str(index)
	item.position = Vector3(at.x, region.footing.dressing.height(at), at.y)
	item.rotation.y = atan2(stop.x - at.x, stop.y - at.y)
	houses.append(at)
	var docked := id in ["alden", "oren", "sol", "kest"]
	if docked:
		for i in 5:
			slab(
				Vector3(0, .17, (i - 2) * .215),
				Vector3(1.64, .15, .206),
				OAK if i % 2 else "946b42"
			)
		for x: float in [-.635, .635]:
			for z: float in [-.38, .38]:
				var p := Vector3(x, 0, z)
				beam(p - Y * 3., p + Y * .27, .112, OAK)
				beam(p + Y * .27, p + Y * .293, .078, GRAIN)
	else:
		var rock: String = (
			{"mira": "b5a181", "fenn": "4b887d", "vara": "699ac7", "rook": "563136"}.get(id, STONE)
		)
		beam(-Y * 2., Y * .16, .74, rock, .91, 10)
		beam(Y * .16, Y * .25, .91, rock, .86, 10)
	match id:
		"alden":
			_grain(index)
		"rook":
			_orchard(index)
		"mira":
			_song(index)
		"brin":
			_shift(index)
		"kest":
			_shoal(index)
		"fenn":
			_tube(index)
		"vara":
			_sentence(index)
		"oren":
			_seed(index)
		"sol":
			_vigil(index)
	item.mesh = finish()
	item.material_override = region.materials.Craft
	item.visibility_range_end = 30.
	item.visibility_range_end_margin = 3.
	region._scenery(item)


# Search around the entire landing. Prefer the side visible beyond the
# player in the fixed view, while still leaving oblique trails clear.
func _bank(rooms: Array, houses: Array[Vector2], stop: Vector2) -> Vector2:
	var pick := Vector2.INF
	var best := INF
	var close: Array[Rect2] = []
	for room in rooms:
		var rect: Rect2 = room.rect
		if rect.grow(9.).has_point(stop):
			close.append(rect.grow(1.09))
	for i in 48:
		var n := Vector2.from_angle(TAU * i / 48.)
		for step in 15:
			var d := 4.65 + step * .2
			var penalty := d + .76 * n.y - .21 * n.x
			if penalty >= best:
				break
			var q := stop + n * d
			if _blocked(q, close, houses):
				continue
			pick = q
			best = penalty
			break
	return pick


func _blocked(p: Vector2, close: Array[Rect2], houses: Array[Vector2]) -> bool:
	for rect in close:
		if rect.has_point(p):
			return true
	for house in houses:
		if house.distance_squared_to(p) < 8.41:
			return true
	return false


func _board(tint: String):
	for side: float in [-1., 1.]:
		var a := X * side * .54
		beam(a + .24 * Y, a + 1.96 * Y, .092, OAK)
		beam(a + 1.91 * Y, a + 2.03 * Y, .112, GOLD, .042)
	for i in 5:
		slab(Vector3(0, .81 + i * .23, .09), Vector3(1.42, .219, .118), tint)
	for x: float in [-.54, .54]:
		for y: float in [.83, 1.72]:
			var p := Vector3(x, y, .15)
			beam(p, p + .04 * Z, .036, GOLD, .012, 6)


func _coin(p: Vector3, r: float, tint: String):
	beam(p, p + .049 * Z, r, tint, r, 14)
	beam(p + .051 * Z, p + .066 * Z, r * .83, tint, r * .71, 14)


func _shoot(p: Vector3, h: float, c: String):
	var tip := p + Y * h
	beam(p, tip, .017, c, .01, 5)
	for s: float in [-1., 1.]:
		var a := tip - h * .52 * Y
		var b := tip + Vector3(s * .26, .18, -.043) * h
		var v := Z * .06 + Y * .036
		quad(a, a.lerp(b, .52) + v, b, a.lerp(b, .52) - v, c)


func _grain(i: int):
	if i == 0:
		_board(OAK)
		for j in 40:
			var a := Vector3((j % 10 - 4.5) * .105, 1.29 + floorf(j / 10.) * .128, .156)
			beam(a, a + Y * .083, .013, PAPER, -1., 4)
		for j in 3:
			var a := Vector3((j - 1) * .328, .913, .17)
			_coin(a, .106, GRAIN)
			_shoot(a + Z * .082, .246, LEAF)
	elif i == 1:
		var p := Y * .98
		for z: float in [-.22, .22]:
			var last := p + X * .69 + Z * z
			for j in range(1, 21):
				var end := p + X.rotated(Z, TAU * j / 20) * .69 + Z * z
				beam(last, end, .066, OAK)
				if j % 2 == 0:
					beam(p + Z * z, end, .042, GRAIN)
				last = end
		beam(p - Z * .43, p + Z * .42, .16, OAK)
		beam(p + Z * .42, p + Z * .46, .092, GOLD)
		for j in 9:
			slab(
				Vector3(-.37 + j * .089, 1.61 + .047 * sin(j), .28),
				Vector3(.091, .47, .03),
				PAPER,
				0,
				-.13
			)
			beam(
				Vector3(-.37 + j * .089, 1.68, .31), Vector3(-.37 + j * .089, 1.56, .31), .014, OAK
			)
	else:
		for row in 3:
			var c := Z * (row - 1) * .31 + Y * .31
			slab(c, Vector3(1.57, .16, .29), "543626")
			for x: float in [-.72, .72]:
				var a := c + X * x
				beam(a, a + .58 * Y, .042, OAK)
				for h: float in [.26, .34]:
					beam(a + Y * h, a + Y * (h + .063), .061, PAPER)
			for j in 11:
				var a := c + X * (j - 5) * .117
				var h := rng.randf_range(.65, 1.18)
				_shoot(a, h, "a19645")
				beam(a + Y * h, a + Y * (h + .28), .058, GOLD, .009, 6)


func _orchard(i: int):
	if i == 0:
		crag(Y * .25, Vector3(.76, .45, .63), ["2d2333", "51363f", "22192d"], 9, .86)
		beam(Y * .59, Y * .76, .66, INK, .69, 8)
		for s: float in [-1., 1.]:
			beam(Vector3(-.53, .81, s * .091 - .1), Vector3(.54, .81, -.16 * s - .1), .033, SILVER)
		for j in 5:
			var p := Vector3((j - 2) * .177, .77, .34)
			beam(p, p + .173 * Y, .05, "72555a", .075)
			beam(p + .173 * Y, p + .195 * Y, .078, INK)
	else:
		for j in 5:
			var p := X.rotated(Y, TAU * j / 5.) * .48 + Y * .25
			var h := .8 + .208 * j
			_shoot(p, h, LEAF)
			beam(p + .89 * Y * h, p + 1.08 * Y * h, .115, INK, .075)
			beam(p + 1.07 * Y * h, p + 1.1 * Y * h, .076, GOLD, .034)


func _song(i: int):
	if i == 1:
		_board("925d4d")
		slab(Vector3(0, 1.3, .167), Vector3(1.02, .88, .021), PAPER)
		for j in 5:
			slab(Vector3(0, 1.03 + .086 * j, .18), Vector3(.91, .011, .009), INK)
		for j in [-2, -1, 1, 2]:
			var a := Vector3(j * .18, 1.094 + sin(j) * .08, .2)
			_coin(a, .046, INK)
			beam(a, a + .234 * Y, .009, INK)
		beam(Vector3(0, 1.496, .21), Vector3(0, 1.69, .21), .144, BLUE, .038)
		_coin(Vector3(0, 1.482, .225), .045, GOLD)
		return
	var base := Y * .25
	var h := .68 if i == 0 else 1.12
	for j in 4:
		var a := base + Y * h * j * .25
		beam(a, a + Y * h * .235, .65 - j * .056, "ccb994", .584 - j * .066, 11)
	var top := base + Y * h
	beam(top, top + Y * .13, .65, "83746c", .736, 14)
	beam(top + Y * .13, top + Y * .16, .646, TEAL, -1., 14)
	var elbow := top + Z * .68
	var tip := elbow + X * .47 - Y * .19
	beam(elbow - Y * .14, tip, .05, TARNISH, .033)
	beam(tip, tip - Y * .092, .016, "9cfcff", .048)
	if i == 2:
		beam(top + Y * .148, elbow + Y * .15, .033, TEAL)
		beam(elbow + Y * .15, elbow - Y * .075, .032, TEAL, .011)
	for j in 7:
		_shoot(X.rotated(Y, PI * j / 7) * .73 + base, .63 + .09 * j, LEAF)


func _shift(i: int):
	if i == 0:
		_board(INK)
		for x: float in [-.45, .45]:
			beam(Vector3(x, 1.68, .212), Vector3(0, 1.28, .18), .026, GRAIN)
		_coin(Vector3(0, 1.21, .24), .35, GOLD)
		for j in 16:
			var p := Vector3(0, 1.21, .3) + X.rotated(Z, TAU * j / 16.) * .324
			beam(p, p + .024 * Z, .015, GRAIN)
	elif i == 1:
		beam(.215 * Y, 1.09 * Y, .29, STONE, .236)
		slab(Y * 1.097, Vector3(1.35, .144, .84), OAK)
		for s: float in [-1., 1.]:
			var page := X * s * .312 + Y * 1.24
			slab(page, Vector3(.612, .117, .736), PAPER)
			for j in 7:
				if j == 3:
					continue
				slab(page + Vector3(0, .063, (j - 3) * .08), Vector3(.46, .01, .015), INK)
			beam(page + Vector3(.153, .063, .23), page + Vector3(.153, .091, .23), .073, "992823")
	else:
		var mid := Vector3(0, 1.08, -.15)
		for s: float in [-1., 1.]:
			var p := mid + X * s * .51
			beam(p - .84 * Y, p + .17 * Y, .098, OAK)
			beam(p, p - X * s * .08, .425, GOLD)
		beam(mid - X * .52, mid + X * .62, .192, OAK)
		for j in 12:
			var p := mid + (j - 6) * X * .066
			beam(p, p + X * .059, .275, GRAIN)
		beam(mid + .25 * Z, mid + .25 * Z - .74 * Y, .031, GRAIN)
		var hand := mid + X * .62
		beam(hand, hand + .39 * Z, .052, INK)
		beam(hand + .39 * Z, hand + .39 * Z + X * .29, .045, OAK)
		crag(Vector3(-.25, .24, .423), Vector3(.375, .36, .306), [PAPER, "c99580"], 9, .48)


func _fish(p: Vector3, f: float):
	var a := p - X * .087 * f
	beam(a, p + X * .09 * f, .039 * f, "99cbdb", .022 * f)
	beam(a, a - X * .043 * f, .01 * f, "4885b9", .036 * f)
	beam(p + X * .048 * f, p + Vector3(.05, 0, .034) * f, .012 * f, INK)


func _shoal(i: int):
	if i == 0:
		_board(OAK)
		var base := Vector3(0, 1.09, .181)
		for j in range(-4, 5):
			var tip := base + Y.rotated(Z, j * .305) * .64
			beam(base, tip, .022, "bd6d36", .096, 6)
			beam(tip, tip + (tip - base) * .093, .1, PAPER, .02, 6)
		slab(Vector3(0, .887, .199), Vector3(.75, .061, .053), GOLD)
		beam(Vector3(.352, .887, .2), Vector3(.58, .887, .2), .113, GOLD, .01)
	elif i == 1:
		for j in 3:
			var p := Vector3(0, .31 + j * .209, (1 - j) * .313)
			slab(p, Vector3(1.57, .214, .331), STONE)
			slab(p + Y * .11, Vector3(1.44, .04, .33), "347d8b")
			for k in 2:
				_fish(p + X * (k - .5) * .62 + Y * .166, 1.94)
			for s: float in [-1., 1.]:
				_shoot(p + X * s * .723, .41 + j * .09, LEAF)
	else:
		for s: float in [-1., 1.]:
			beam(X * s * .64 + .25 * Y, X * s * .64 + 1.75 * Y, .069, OAK)
		var p := Y * 1.35
		beam(p - X * .67, p + X * .67, .187, GRAIN)
		for j in 9:
			var a := p + Vector3((j - 4) * .143, 0, .19)
			beam(a, a - Y * .95, .015, PAPER, -1., 4)
			beam(a + Y * .12, a + Y * .12 - Z * .38, .036, OAK)
		for j in 9:
			var a := p + Y * (-.1 * j) + Z * .191
			beam(a - X * .58, a + X * .58, .012, PAPER, -1., 4)
		slab(p + Vector3(.37, -.32, .227), Vector3(.323, .48, .031), PAPER, -.11, .14)


func _tube(i: int):
	if i == 2:
		for j in 3:
			var q := Vector3(-.29, .263, (j - 1) * .32)
			beam(q - X * .31, q + X * .29, .015, PAPER)
			for k in 6:
				var a := q + X * (k - 3) * .077
				beam(a + Z * .108, a - Z * .108, .013, PAPER)
				_coin(Vector3(.14 + k * .083, .278, q.z), .036, SILVER)
		for j in 7:
			var a := Vector3(.5, .247, (j - 3) * .18)
			_shoot(a, .88 + .25 * sin(j), TEAL)
		return
	for x: float in [-.58, .58]:
		beam(Vector3(x, .24, 0), Vector3(x, 1.39 if i == 0 else 1.68, 0), .113, TARNISH)
	for j in 1 if i == 0 else 3:
		var p := Y * (.94 if i == 0 else .566 + j * .491)
		var r := .37 if i == 0 else .21
		for t: float in [-.61, .61]:
			var last := p + X * t + Y * r
			for k in range(1, 17):
				var end := p + X * t + Y.rotated(X, TAU * k / 16) * r
				beam(last, end, .038, GOLD, -1., 4)
				if k % 4 == 0 and t > 0:
					beam(end, end - X * 1.22, .015, "abf5ff", .015, 5)
				last = end
		if i == 0:
			for k in 7:
				_fish(p + Vector3((k - 3) * .132, .15 * cos(k * 2.), 0), .93)
		else:
			rope(p - X * .82, p + X * .82, .105, .067, "76d269")
			beam(p + X * .82, p + X * .88 + Y * .35, .066, LEAF, .016)


func _sentence(i: int):
	if i == 2:
		for x: float in [-.58, .58]:
			var p := Vector3(x, .25, 0)
			beam(p, p + Y * .58, .15, STONE)
			beam(p - .27 * Z, p + Y * 1.45 - Z * .27, .084, SILVER)
		slab(Y * .843, Vector3(1.58, .195, .77), "89b6d7")
		slab(Vector3(0, 1.379, -.264), Vector3(1.456, .54, .115), "66748f")
		for j in 7:
			slab(Vector3((j - 3) * .127, 1.4, -.201), Vector3(.046, .33, .034), PAPER)
		return
	_board("466085")
	slab(Vector3(0, 1.258, .166), Vector3(.96, .94, .045), PAPER)
	for j in 7:
		var a := Vector3((j - 3) * .115, 1.02, .195)
		beam(a, a + X * .05 + Y * .112, .021, BLUE)
		if i == 1:
			_coin(a + Y * .282, .051, GOLD)
			beam(a + Y * .34, a + Y * .563, .022, BLUE)
	if i == 0:
		_coin(Vector3(0, 1.444, .206), .204, SILVER)
		for j in 8:
			var a := Vector3(0, 1.444, .282)
			beam(a, a + Y.rotated(Z, j * PI / 4.) * .12, .021, BLUE, .005)


func _seed(i: int):
	if i == 0:
		for j in 3:
			var c := X * (j - 1) * .451 + Y * .26
			beam(c, c + Y * .56, .181, OAK)
			for y: float in [.23, .34]:
				beam(c + y * Y, c + Y * (y + .062), .195, GRAIN)
			for k in 9:
				var p := c + Y * .5 + X.rotated(Y, TAU * k / 9.) * .126
				_shoot(p, rng.randf_range(.58, 1.34), LEAF)
	elif i == 1:
		beam(Y * .25, Y * .77, .27, OAK, .655, 16)
		beam(Y * .77, Y * .87, .683, GRAIN, .675, 16)
		beam(Y * .87, Y * .882, .59, "342430", .56, 16)
		for j in 10:
			_shoot(Y * .88 + X.rotated(Y, TAU * j / 10.) * .44, .47 + .18 * cos(j * 4.), LEAF)
	else:
		for s: float in [-1., 1.]:
			var a := X * .67 * s
			beam(a + Y * .24, a + Y * 1.89, .114, OAK)
			rope(a + Y * 1.63, Y * 1.11 + a * .48, .08, .034, GRAIN)
			beam(a + Y * 1.89, a + Y * 2.12, .098, TEAL, .011)
		for j in 18:
			var a := Y * 1.02 + Y.rotated(Z, TAU * j / 18) * .414
			var b := Y * 1.02 + Y.rotated(Z, TAU * (j + 1) / 18) * .414
			beam(a, b, .094, LEAF if j % 2 else GRAIN)


func _vigil(i: int):
	if i == 0:
		_board(INK)
		for j in 18:
			var a := Vector3((j % 6 - 2.5) * .17, 1.52 - .268 * floorf(j / 6.), .184)
			beam(a, a + Y * .071, .043, PAPER if j < 12 else GOLD, .074)
		for k in 6:
			var a := X * (k - 2.5) * .21 + Y * .255 + Z * .32
			beam(a, a + Y * .127, .065, "9e4f36", .105)
			beam(a + Y * .127, a + Y * .171, .106, STONE)
	elif i == 1:
		for j in 6:
			var p := X * (j - 2.5) * .274
			var top := p + Y * (1.83 + .169 * cos(j * 1.26))
			beam(p + .24 * Y, top, .061, OAK)
			beam(top, top + .24 * Z, .046, GOLD)
			beam(top + .24 * Z, top + .24 * Z - Y * .136, .026, GOLD)
		slab(Vector3(0, 1., .097), Vector3(1.524, .43, .056), TARNISH)
		beam(Vector3(0, .88, .17), Vector3(0, 1.17, .17), .124, GOLD, .031)
	else:
		for j in 4:
			var p := Vector3(0, .32 + .174 * j, .414 - j * .272)
			slab(p, Vector3(1.51, .19, .27), STONE)
			beam(
				p + Y * .1 + X * (.152 if j % 2 else -.25),
				p + Y * .1 + X * (.472 if j % 2 else -.57),
				.026,
				INK
			)
		for j in 4:
			slab(Vector3(.112, 1.014 + j * .043, -.37), Vector3(.86, .052, .321), PAPER, .032 * j)
		beam(Vector3(-.24, 1.213, -.37), Vector3(.38, 1.213, -.37), .021, SILVER)
		beam(Vector3(-.24, 1.171, -.37), Vector3(-.24, 1.216, -.37), .075, SILVER, .128)
