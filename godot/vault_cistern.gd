extends "res://wild_carving.gd"

const LIMESTONE := ["8b8983", "777d7d", "7c8180", "645f61", "979189"]
const MOSS := ["294c47", "36605a", "5d8071", "708c73"]
const VERDIGRIS := "448e85"
const BRONZE := "ba804a"
const BRASS := "dcac66"
const IRON := "39414b"
const BASALT := "34373f"


static func build(region: Node, room: Dictionary, tiles: Dictionary, bays: Dictionary) -> void:
	var pool: bool = room.id == "pool"
	var edge := Vector2i(room.x + room.w * .5, room.z) if pool else Vector2i(room.x, room.z - room.d * .5)
	for i in range(-3, 3) if pool else range(3, 7):
		var cell := edge + (Vector2i(0, i) if pool else Vector2i(i, -1))
		if tiles.has(cell) or tiles.has(cell + (Vector2i.RIGHT if pool else Vector2i.UP)):
			return
	var stone := new(room.id)
	var model := MeshInstance3D.new()
	if pool:
		for i in range(-3, 3):
			bays[edge + Vector2i(0, i)] = "FloodCoping"
		stone._cloister()
		model.name = "CloisterArcade"
		model.rotation.y = -PI * .5
		model.position = Vector3(edge.x + .55, -3., edge.y)
	else:
		stone._intake()
		model.name = "UndertowIntake"
		model.position = Vector3(edge.x + 4.68, 0., edge.y - .55)
	model.material_override = region.materials.Rock
	model.visibility_range_end = 42.
	model.mesh = stone.finish()
	region.add_child(model)


func _spill(p: Vector3, width: float, length: float) -> void:
	for i in 9:
		var a := p + X * width * (i - 4) * .106 + Z * rng.randf_range(.001, .009)
		var b := a - Y * length * rng.randf_range(.29, 1.)
		var r := width * .071
		quad(a - X * r, a + X * r, b + X * r * .28, b - X * r * .31, MOSS[i % 4])


func _intake() -> void:
	var throat := Vector3(0., 5.31, -.24)
	slab(Vector3(0., 4.04, -.13), Vector3(3.26, .22, .96), BASALT)
	arch(throat, 1.06, .392, .84, LIMESTONE, 17)
	beam(throat - Z * .39, throat - Z * .14, 1.098, "142831", 1.098, 24)
	slab(throat - Y * .62 - Z * .3, Vector3(2.2, 1.24, .31), "18252d")
	for side: float in [-1., 1.]:
		for i in 4:
			var block := Vector3(side * 1.258, 4.245 + .3 * i, -.213)
			slab(block, Vector3(.51, .286, .94), LIMESTONE[(i + 1) % 5])
			if i == 0:
				_spill(block + Vector3(0., .13, .26), .46, .25)
		slab(throat + X * side * 1.24, Vector3(.66, .18, 1.074), "636d70")
	for i in range(-5, 6):
		var x := .187 * i
		var foot := throat + Vector3(x, -1.198, .184)
		var top := throat + Vector3(x, sqrt(1.14 - x * x) + .045, .184)
		if i in [2, 3, 4]:
			var tear := foot + Vector3(.095, .51, .154)
			beam(foot, tear, .045, VERDIGRIS, .031, 6)
			beam(top, foot + Vector3(-.029, 1.14, .22), .047, IRON, .023)
		else:
			beam(top, foot, .043, IRON, .049)
	var hub := throat + Z * .416
	for i in 16:
		var p := X.rotated(Z, TAU * i / 16.)
		var q := X.rotated(Z, TAU * (i + 1) / 16.)
		beam(hub + p * .875, hub + q * .875, .078, VERDIGRIS, .078, 6)
		if i % 2 == 0:
			beam(hub, hub + p * .875, .062, BRONZE, .034, 5)
			beam(hub + p * .875, hub + p * .875 + Z * .105, .053, BRASS, .031)
	beam(hub - Z * .29, hub + Z * .157, .22, VERDIGRIS, .205, 12)
	beam(hub + Z * .155, hub + Z * .22, .134, BRASS, .091, 6)
	slab(Vector3(0., 4.198, .165), Vector3(2.26, .109, .46), "376460")
	for i in 4:
		_spill(Vector3((i - 1.5) * .5, 4.238, .408), .5, .226)
	var gauge := Vector3(1.343, 3.47, .505)
	slab(gauge, Vector3(.258, 3.46, .045), "2b4747")
	for i in 20:
		var mark := gauge + Y * (i - 9.5) * .166 + Z * .026
		slab(mark, Vector3(.212 if i % 4 == 0 else .1, .029, .022), BRASS)
	slab(gauge - Y * .43 + Z * .017, Vector3(.327, .08, .051), "da6734")


func _cloister() -> void:
	slab(Vector3(0., 3.53, -.05), Vector3(6., .9, .89), BASALT)
	for i in 12:
		var block := Vector3((i - 5.5) * .5, 3.62, .28)
		slab(block, Vector3(.49, .61, .36), LIMESTONE[i % 5])
		_spill(block + Vector3(0., .31, .189), .42, .52)
	for i in 3:
		var outlet := Vector3((i - 1.) * 1.66, 4.13, -.33)
		beam(outlet, outlet + Y * 1.19, .132, VERDIGRIS, .112, 9)
		for height: float in [.49, .95]:
			var band := outlet + Y * height
			beam(band, band + Y * .061, .155, BRONZE, .155, 9)
	slab(Vector3(0., 4.04, -.01), Vector3(5.92, .22, .94), "4f6163")
	for i in 4:
		var p := Vector3((i - 1.5) * 1.66, 4.13, -.094)
		slab(p + Y * .102, Vector3(.675, .238, .805), LIMESTONE[i])
		beam(p + Y * .19, p + Y * 1.571, .238, LIMESTONE[i + 1], .184, 10)
		for y: float in [.282, .411, 1.372, 1.498]:
			var collar := p + Y * y
			beam(collar, collar + Y * .076, .272, VERDIGRIS if y < .5 else BRONZE, .255, 10)
		slab(p + Y * 1.641, Vector3(.63, .188, .712), LIMESTONE[i])
		_spill(p + Vector3(0., .204, .407), .554, .224)
	for i in 3:
		var center := Vector3((i - 1.) * 1.66, 5.836, -.101)
		if i == 2:
			arch(center, .578, .255, .606, LIMESTONE, 4, .788)
			for j in 3:
				slab(center + Vector3(-.705 + j * .026, .069 + j * .17, 0.), Vector3(.25, .176, .593), LIMESTONE[j], 0., -.167 * j)
		else:
			arch(center, .578, .255, .606, LIMESTONE, 11)
			slab(center + Y * .741, Vector3(.173, .361, .697), "aca395")
			beam(center + Vector3(0., .731, .329), center + Vector3(0., .731, .412), .115, BRONZE, .077, 6)
		var bowl := center - Y * 1.695 + Z * .149
		beam(bowl, bowl + Y * .256, .324, VERDIGRIS, .456, 14)
		beam(bowl + Y * .236, bowl + Y * .309, .469, BRONZE, .464, 14)
		if i < 2:
			beam(bowl + Y * .305, bowl + Y * .315, .388, "4fa8ae", .388, 14)
			_spill(bowl + Vector3(0., .22, .465), .313, .235)
		else:
			for j in 4:
				crag(bowl + Vector3(-.26 + j * .147, .271, .016), Vector3(.139, rng.randf_range(.14, .38), .128), LIMESTONE, 6)
		var outlet := bowl + Vector3(0., 1.146, -.38)
		beam(outlet, outlet + Z * .36, .103, VERDIGRIS, .088, 9)
		beam(outlet + Z * .3, outlet + Z * .391, .12, BRONZE, .119, 9)
		beam(outlet + Z * .39, outlet + Z * .401, .083, "193134", .08)
