extends "res://wild_carving.gd"

const GILT := "edbc67"
const COPPER := "bb7143"
const TEAL := "408780"
const BRONZE := "8f5532"
const IRON := "41414c"
const SHADE := "231e29"
const OAK := "70412d"
const WALNUT := "482936"
const MAPLE := "ae7548"
const STONE := ["504c53", "696066", "786e6b", "514951", "665d5e"]
const PAPER := "dec792"


static func build(region: Node, room: Dictionary, tiles: Dictionary, bays: Dictionary) -> void:
	var edge := Vector2i(room.x + room.w * .5, room.z)
	for i in range(-3, 3):
		if tiles.has(edge + Vector2i(0, i)) or tiles.has(edge + Vector2i(1, i)):
			return
	for i in range(-3, 3):
		bays[edge + Vector2i(0, i)] = "FloodCoping"
	var toll: bool = room.id == "toll"
	var carving := new(room.id)
	if toll:
		carving._tollhouse()
	else:
		carving._choir()
	var model := MeshInstance3D.new()
	model.name = "TollWindow" if toll else "ReedOrgan"
	model.mesh = carving.finish()
	model.material_override = region.materials.Craft
	model.position = Vector3(edge.x + 1., 0., edge.y)
	model.rotation.y = -PI * .5
	model.visibility_range_end = 38.
	region.add_child(model)
	region.lamp(edge.x - .62, edge.y + .64, Color("ffc572" if toll else "92cfff"), 4., 2.64 if toll else 3.48)


func quad(a: Vector3, b: Vector3, c: Vector3, d: Vector3, color: String) -> void:
	var first := _paint.size()
	super.quad(a, b, c, d, color)
	if color in [OAK, MAPLE, WALNUT]:
		for i in range(first, _paint.size()):
			_paint[i].a = .5


func _masonry(rows: int) -> void:
	slab(Vector3(0., rows * .244, -.4), Vector3(5.98, rows * .49, .41), SHADE)
	for row in rows:
		for col in 8:
			if row == rows - 1 and col in [1, 2, 7]:
				continue
			var pos := Vector3((col - 3.5) * .75, .25 + row * .5, -.122)
			slab(pos, Vector3(.735, .483, rng.randf_range(.22, .32)), STONE[rng.randi_range(0, 4)])
	slab(Vector3(0., .56, .34), Vector3(5.99, .13, .97), "756664")


func _tollhouse() -> void:
	_masonry(8)
	slab(Vector3(0., 1.87, .061), Vector3(3.67, 1.87, .1), SHADE)
	var center := Vector3(0., 2.25, .115)
	for i in 20:
		var a := PI * i / 20.
		var b := PI * (i + 1.) / 20.
		quad(center, center + Vector3(cos(b), sin(b), 0.) * 1.81, center + Vector3(cos(a), sin(a), 0.) * 1.81, center, SHADE)
	arch(center + Z * .128, 1.76, .392, .53, STONE)
	arch(center + Z * .206, 1.683, .081, .427, [COPPER, BRONZE])
	for side: float in [-1., 1.]:
		var pier := X * side * 1.96 + Z * .249
		slab(pier + Y * 1.44, Vector3(.39, 1.73, .49), STONE[1])
		for height: float in [.74, 2.24]:
			slab(pier + Y * height, Vector3(.55, .186, .58), BRONZE)
		for row in 4:
			var drawer := Vector3(side * 2.55, .875 + row * .54, .232)
			slab(drawer, Vector3(.702, .528, .451), WALNUT)
			slab(drawer + Z * .244, Vector3(.62, .403, .088), OAK)
			slab(drawer + Z * .293, Vector3(.316, .133, .031), COPPER)
			beam(drawer + Z * .306, drawer + Z * .39, .076, GILT, .054)
	for i in range(-5, 6):
		var x := i * .302
		var high := 2.27 + sqrt(1.73 * 1.73 - x * x)
		var low := 1.2 if abs(i) > 3 else 2.94
		beam(Vector3(x, low, .215), Vector3(x, high, .215), .034, IRON)
		beam(Vector3(x, low, .215), Vector3(x, low + .113, .215), .065, COPPER)
	slab(Vector3(0., 2.99, .231), Vector3(3.15, .114, .115), BRONZE)
	slab(Vector3(0., .87, .32), Vector3(3.68, .517, .554), WALNUT)
	slab(Vector3(0., 1.136, .47), Vector3(4.11, .161, .955), MAPLE)
	slab(Vector3(0., 1.136, .946), Vector3(3.84, .067, .025), GILT)
	_scales(Vector3(0., 1.213, .619))
	for i in 6:
		var foot := Vector3(1.178 + .184 * (i % 3), 1.219, .556 + .228 * floorf(i / 3.))
		_coins(foot, [7, 3, 2, 1, 5, 2][i])
	for i in 3:
		var book := Vector3(-1.355, 1.301 + .171 * i, .57)
		slab(book, Vector3(.59, .149, .411), PAPER, .047 * i)
		for side: float in [-1., 1.]:
			slab(book + Y * .078 * side, Vector3(.638, .024, .458), "783034", .047 * i)
		slab(book + Z * .215, Vector3(.596, .153, .046), "7b3735", .047 * i)
		slab(book + Z * .246, Vector3(.22, .046, .015), GILT, .047 * i)


func _coins(p: Vector3, count: int) -> void:
	for i in count:
		var base := p + Vector3(.009 * sin(i), .027 * i, 0.)
		beam(base, base + Y * .027, .082, COPPER if i % 3 else GILT, .078, 9)


func _scales(foot: Vector3) -> void:
	beam(foot, foot + Y * .114, .246, BRONZE, .14, 12)
	var pivot := foot + Y * 1.282
	beam(foot, pivot + Y * .259, .071, TEAL, .042, 9)
	beam(pivot + Y * .198, pivot + Y * .32, .09, GILT, .002)
	beam(pivot - Z * .083, pivot + Z * .105, .108, COPPER, .088, 12)
	beam(pivot + Z * .104, pivot + Z * .135, .081, GILT, .057)
	for side: float in [-1., 1.]:
		var end := pivot + Vector3(side * .746, -side * .167, 0.)
		beam(pivot, end, .059, GILT, .037)
		var pan := end - Y * .739
		for i in 3:
			var point := pan + X.rotated(Y, i * TAU / 3.) * .269
			beam(end, point, .012, GILT, .012, 4)
		beam(pan - Y * .136, pan, .106, COPPER, .283, 12)
		beam(pan, pan + Y * .027, .294, GILT, .295, 12)
		if side > 0.:
			for i in 3:
				_coins(pan + X.rotated(Y, i * TAU / 3.) * .12 + Y * .027, i + 2)


func _choir() -> void:
	_masonry(7)
	slab(Vector3(0., 1.054, .31), Vector3(5.6, .971, .643), WALNUT)
	for i in range(-3, 4):
		var center := Vector3(i * .767, 1.081, .649)
		slab(center, Vector3(.707, .786, .075), OAK)
		slab(center + Z * .05, Vector3(.577, .64, .063), "502539")
		for side: float in [-1., 1.]:
			slab(center + X * side * .152 + Z * .104, Vector3(.053, .461, .035), COPPER, 0., side * .48)
	slab(Vector3(0., 1.583, .396), Vector3(5.83, .166, .724), MAPLE)
	for i in range(-8, 9):
		var height := 3.99 - absf(i) * .321
		if i in [-6, 3, 4]:
			height *= .51
		_pipe(Vector3(i * .307, 1.66, .248), height, i in [-6, 3, 4])
	for side: float in [-1., 1.]:
		var post := Vector3(side * 2.749, 2.552, .249)
		slab(post, Vector3(.246, 1.959, .55), WALNUT)
		slab(post + Y * .97, Vector3(.391, .172, .658), BRONZE)
		beam(post + Y * 1.05, post + Y * 1.39, .165, TEAL, .012, 8)
	slab(Vector3(0., 2.262, .463), Vector3(5.4, .086, .076), COPPER)
	slab(Vector3(0., 1.387, .775), Vector3(2.475, .132, .35), WALNUT)
	for i in 32:
		if i in [5, 6, 24]:
			continue
		var key := Vector3((i - 15.5) * .073, 1.469, .815)
		slab(key, Vector3(.068, .035, .271), PAPER)
		if i % 7 in [0, 1, 3, 4, 5]:
			slab(key + Vector3(.035, .033, -.051), Vector3(.047, .037, .153), SHADE)
	slab(Vector3(0., 1.864, .617), Vector3(1.489, .506, .088), WALNUT)
	for side: float in [-1., 1.]:
		var page := Vector3(side * .31, 1.866, .682)
		slab(page, Vector3(.589, .469, .03), PAPER)
		for i in 5:
			slab(page + Vector3(0., (i - 2.) * .054, .016), Vector3(.498, .01, .005), BRONZE)
		for i in 4:
			var ink := page + Vector3((i - 1.5) * .1, .054 * sin(i * side), .022)
			slab(ink, Vector3(.046, .035, .01), SHADE, 0., .42)
			slab(ink + Vector3(.021, .05, 0.), Vector3(.009, .098, .01), SHADE)


func _pipe(foot: Vector3, height: float, broken: bool) -> void:
	var mouth := foot + Y * .498
	beam(foot, mouth, .051, BRONZE, .137, 10)
	var axis := Y if not broken else Vector3(.04, 1., .17).normalized()
	var high := mouth + axis * (height - .498)
	beam(mouth, high, .139, TEAL if broken else COPPER, .139, 12)
	slab(mouth + Vector3(0., .179, .134), Vector3(.161, .091, .016), SHADE)
	beam(mouth, mouth + axis * .048, .15, GILT, .148, 12)
	if broken:
		for i in 5:
			var rim := high + X.rotated(Y, i * TAU / 5.) * .115
			beam(rim, rim + axis * rng.randf_range(.06, .27), .034, TEAL, .002, 4)
	else:
		beam(high - Y * .081, high, .15, GILT, .148, 12)
	beam(high, high + axis * .004, .111, SHADE, .111, 12)
