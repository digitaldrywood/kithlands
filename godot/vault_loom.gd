extends RefCounted


static func build(region: Node, room: Dictionary, tiles: Dictionary, bays: Dictionary) -> void:
	var edge := Vector2i(room.x + room.w * .5, room.z)
	for i in range(-3, 3):
		if tiles.has(edge + Vector2i(0, i)) or tiles.has(edge + Vector2i(1, i)):
			return
	for i in range(-3, 3):
		bays[edge + Vector2i(0, i)] = "FloodCoping"
	var model := MeshInstance3D.new()
	model.name = "CopperLoom"
	model.mesh = Loom.new("CopperLoom").compose()
	model.material_override = region.materials.Craft
	model.position = Vector3(edge.x + 1., 0., edge.y)
	model.rotation.y = -PI * .5
	model.visibility_range_end = 38.
	region.add_child(model)
	region.lamp(edge.x - .46, edge.y - .74, Color("ffbb72"), 3.2, 3.12)


class Loom extends "res://wild_carving.gd":
	const COPPER := "b6793a"
	const GILT := "ffc468"
	const IRON := "45515c"
	const EMBER := "e98548"
	const PATINA := "40847b"
	const DARK := "282129"
	const WOOD := "704027"
	const OAK := "986038"


	func quad(a: Vector3, b: Vector3, c: Vector3, d: Vector3, color: String) -> void:
		var first := _paint.size()
		super.quad(a, b, c, d, color)
		if color == WOOD or color == OAK:
			for i in range(first, _paint.size()):
				_paint[i].a = .5
		elif color in [COPPER, GILT, IRON, EMBER]:
			var pigment := Color(color)
			var alloy := Color(pow(pigment.r, 2.2), pow(pigment.g, 2.2), pow(pigment.b, 2.2))
			for i in range(first, _paint.size()):
				_paint[i] = alloy


	func compose() -> ArrayMesh:
		slab(Vector3(0., 1.89, -.41), Vector3(5.99, 4.02, .3), DARK)
		for row in 8:
			for col in 7:
				if row == 7 and col > 4:
					continue
				var p := Vector3((col - 3) * .85, .28 + row * .5, -.22)
				slab(p, Vector3(.834, .482, rng.randf_range(.21, .34)), ["38323a", "3e3b40", "474047"][rng.randi_range(0, 2)])
		slab(Vector3(0., .37, .17), Vector3(5.96, .58, .88), "524642")
		slab(Vector3(0., .69, .31), Vector3(5.91, .14, 1.12), WOOD)
		for side: float in [-1., 1.]:
			var post := Vector3(1.53 * side, 0., .22)
			slab(post + Y * 2.22, Vector3(.27, 3.05, .42), WOOD)
			slab(post + Y * 2.22 + Z * .21, Vector3(.106, 2.94, .024), OAK)
			for y: float in [.86, 2.85, 3.47]:
				var pin := post + Y * y
				slab(pin, Vector3(.33, .151, .51), PATINA)
				beam(pin + Z * .24, pin + Z * .32, .067, GILT, .032)
			slab(Vector3(side * 2.79, 2.22, .08), Vector3(.22, 3.08, .28), IRON)
			slab(Vector3(side * 2.14, 3.05, .11), Vector3(1.33, .14, .28), WOOD, 0., -.69 * side)
		slab(Vector3(-.4, 3.62, .22), Vector3(5.09, .24, .51), OAK)
		slab(Vector3(2.44, 3.45, .22), Vector3(.91, .206, .43), WOOD, 0., -.38)
		for y: float in [1.09, 3.14]:
			var p := Vector3(0., y, .31)
			beam(p - X * 1.81, p + X * 1.81, .149, IRON, .149, 12)
			for side: float in [-1., 1.]:
				var cap := p + X * side * 1.33
				beam(cap - X * .047, cap + X * .047, .202, COPPER, .202, 12)
		_warp()
		_wheel(Vector3(2.16, 2.16, .57))
		for j in 3:
			_bobbin(Vector3(-2.2, 1.16 + .728 * j, .28), .202 - .048 * j)
		_lamp(Vector3(-.74, 3.19, .74))
		return finish()


	func _warp() -> void:
		for i in 27:
			var x := (i - 13) * .093
			var top := Vector3(x, 3.15, .458)
			var bottom := Vector3(x, 1.06, .46)
			var wire := COPPER if i % 4 else GILT
			if i in [17, 18, 19, 20]:
				var split := top + Vector3(.043 * (i - 18), -.46 - .14 * (i % 3), .056)
				beam(top, split, .014, wire, .014, 5)
				beam(split, split + Vector3(.144, -.24, .144), .014, wire, .009, 5)
				beam(bottom, bottom + Vector3(.087, .42, .07), .012, wire, .009, 5)
			else:
				beam(top, bottom, .014, wire, .014, 5)
		for row in 12:
			var span := 2.46 - maxf(0., row - 6.) * .19
			var dye := PATINA if row % 4 else "21534f"
			var p := Vector3(-1.23 + span * .5, 1.23 + .049 * row, .477)
			slab(p, Vector3(span, .046, .025), dye)
		slab(Vector3(-.127, 2.23, .535), Vector3(2.61, .108, .11), OAK, 0., -.14)
		for j in 12:
			var p := Vector3(-1.24 + j * .192, 2.39 - j * .027, .534)
			beam(p, p - Y * .208, .017, COPPER, .012, 5)
		rope(Vector3(1.15, 2.06, .6), Vector3(2.17, .88, .702), .46, .017, GILT)
		var shuttle := Vector3(2.16, .85, .72)
		for side: float in [-1., 1.]:
			beam(shuttle, shuttle + X * side * .4, .091, OAK, .022)
		beam(shuttle - X * .114, shuttle + X * .114, .1, COPPER)


	func _bobbin(p: Vector3, radius: float) -> void:
		slab(p, Vector3(1.21, .094, .136), WOOD)
		for side: float in [-1., 1.]:
			var flange := p + X * side * .396
			beam(flange - X * .04, flange + X * .04, .264, PATINA, .264, 12)
		beam(p - X * .36, p + X * .36, radius, COPPER, radius, 10)
		for i in 8:
			var end := p + X * (i - 3.5) * .086
			beam(end - X * .019, end + X * .019, radius + .012, GILT if i == 2 else "dc824b", radius + .012, 10)


	func _wheel(p: Vector3) -> void:
		beam(p - Z * .73, p + Z * .12, .139, IRON, .132, 10)
		for i in 20:
			var d := X.rotated(Z, i * TAU / 20.)
			var next := X.rotated(Z, (i + 1) * TAU / 20.)
			if i not in [3, 4]:
				beam(p + d * .58, p + next * .58, .053, PATINA, .053, 6)
				beam(p + d * .538, p + d * .655, .048, COPPER, .043, 4)
			if i % 4 == 0:
				beam(p, p + d * (.32 if i == 4 else .587), .049, COPPER, .033)
		beam(p + Z * .11, p + Z * .17, .114, GILT, .072, 8)
		var grip := p - Y * .58
		beam(grip, grip + Z * .28, .052, WOOD, .069)


	func _lamp(p: Vector3) -> void:
		beam(p + Y * .38, p + Y * .38 - Z * .61, .045, IRON)
		beam(p + Y * .15, p + Y * .38, .032, IRON)
		beam(p - Y * .16, p + Y * .147, .109, EMBER, .128, 8)
		beam(p + Y * .14, p + Y * .259, .189, COPPER, .055, 8)
		beam(p - Y * .219, p - Y * .153, .083, IRON, .155, 8)
		for side: float in [-1., 1.]:
			var rib := p + X * side * .125
			beam(rib - Y * .155, rib + Y * .15, .017, IRON)
