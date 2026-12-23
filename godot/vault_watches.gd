extends "res://wild_carving.gd"

const ASHLAR := ["767780", "677080", "797f89", "656977", "666978"]
const GILT := "edbc64"
const PALE := "c0e2e9"
const COPPER := "996335"
const PATINA := "4c807d"


static func build(region: Node, room: Dictionary, tiles: Dictionary) -> void:
	var east := int(room.x + room.w * .5)
	for dz in range(-4, 4):
		if tiles.has(Vector2i(east, room.z + dz)):
			return
	var dawn: bool = room.id == "dawn"
	var carving := new(room.id)
	for side: float in [-1., 1.]:
		carving._mural(side, dawn)
	carving._crown(dawn)
	var relief := MeshInstance3D.new()
	relief.name = "DawnWatch" if dawn else "DuskWatch"
	relief.position = Vector3(east, 0., room.z)
	relief.rotation.y = -PI * .5
	relief.mesh = carving.finish()
	relief.material_override = region.materials.Rock
	relief.visibility_range_end = 39.
	region.add_child(relief)


func _mural(side: float, dawn: bool) -> void:
	var p := Vector3(side * 2.37, 2.16, -.054)
	var tint := COPPER if dawn else PATINA
	var sky := "803f38" if dawn else "213554"
	var chipped := side < 0. if dawn else side > 0.
	slab(p - Y * .775, Vector3(1.56, 1.55, .054), sky)
	beam(p - Z * .026, p + Z * .031, .781, sky, .781, 20)
	for flank: float in [-1., 1.]:
		var jamb := p + X * .836 * flank
		for row in 5:
			if chipped and row == 2 and flank == side:
				continue
			slab(jamb - Y * (.16 + row * .31), Vector3(.155, .294, .136), ASHLAR[row])
		slab(jamb - Y * .041, Vector3(.24, .109, .153), tint)
	slab(p - Y * 1.565, Vector3(1.865, .143, .164), tint)
	arch(p, .757, .184, .152, ASHLAR, 11, PI * .76 if chipped else PI)
	if chipped:
		slab(p + Vector3(-.817, .157, 0.), Vector3(.189, .268, .145), ASHLAR[1], 0., -.21)
	if dawn:
		_sun(p + Z * .05)
	else:
		_moon(p + Z * .05)
	for row in 7:
		for col in 5:
			if chipped and col == 2 and row in [1, 2, 4]:
				continue
			var x := (col - 2.) * .294
			var v := Vector3(x, -.57 - row * .132 + .038 * sin(5. * x + row), .048)
			var shade: String = ["43757a", "385869", "75aaa1", "334657"][row % 4]
			if absf(x) < .31 and row % 2 == 0:
				shade = "f0a457" if dawn else "97bcd7"
			slab(p + v, Vector3(.268, .084, .048), shade, 0., .12 * sin(row + col))


func _sun(p: Vector3) -> void:
	var center := p - Y * .191
	beam(center - Z * .018, center + Z * .027, .313, GILT, .288, 20)
	beam(center + Z * .023, center + Z * .036, .255, "ffd082", .184, 16)
	for i in 11:
		var a := PI * i * .1
		var radial := X.rotated(Z, a)
		var tangent := Y.rotated(Z, a)
		var root := center + radial * .364
		var tip := center + radial * (.675 + .142 * sin(a) - .113 * (i % 2))
		var ridge := root + Z * .024
		quad(root - tangent * .068, ridge, tip, root - tangent * .068, GILT)
		quad(ridge, root + tangent * .068, tip, ridge, "ffdf97")
	slab(center - Y * .205, Vector3(1.456, .064, .072), "cc7943")


func _moon(p: Vector3) -> void:
	var center := p + Y * .089
	for i in 15:
		var a := PI * i / 15.
		var b := PI * (i + 1) / 15.
		var upper := center + Y * cos(a) * .487
		var lower := center + Y * cos(b) * .487
		var outer := upper - X * sin(a) * .472
		var inner := upper - X * sin(a) * .154 + Z * .015 * sin(a)
		var next_outer := lower - X * sin(b) * .472
		var next_inner := lower - X * sin(b) * .154 + Z * .015 * sin(b)
		if i == 0:
			quad(outer, next_inner, next_outer, outer, PALE)
		elif i == 14:
			quad(outer, inner, next_outer, outer, PALE)
		else:
			quad(outer, inner, next_inner, next_outer, PALE)
	for star: Vector2 in [Vector2(.28, .377), Vector2(.464, -.17), Vector2(.192, -.073)]:
		var pin := p + Vector3(star.x, star.y, .017)
		slab(pin, Vector3(.115, .115, .038), GILT, 0., PI * .25)
		slab(pin, Vector3(.036, .264, .047), PALE)


func _crown(dawn: bool) -> void:
	var lintel := Vector3(0., 4.054, -.44)
	var metal := COPPER if dawn else PATINA
	slab(lintel, Vector3(3.69, .19, .823), ASHLAR[2])
	slab(lintel + Y * .112, Vector3(3.24, .073, .842), metal)
	for side: float in [-1., 1.]:
		var root := lintel + X * side * 1.56
		var intact := dawn == (side > 0.)
		for i in (4 if intact else 2):
			slab(root + Y * (.218 + i * .225), Vector3(.376, .216, .45), ASHLAR[i])
		var top := root + Y * (1.02 if intact else .564)
		if intact:
			slab(top, Vector3(.49, .102, .58), metal)
			beam(top + Y * .03, top + Y * .431, .223, GILT if dawn else PALE, .023, 5)
		else:
			crag(top - Y * .066, Vector3(.17, .192, .21), ASHLAR, 6)
	var p := lintel + Y * .129
	arch(p, .65, .223, .44, ASHLAR, 11)
	for i in 9:
		var radial := X.rotated(Z, PI * (i + 1) * .1)
		if dawn:
			beam(p + radial * .848, p + radial * (1.325 if i % 2 == 0 else 1.094), .092, GILT, .013, 5)
		else:
			beam(p + radial * .695 + Z * .197, p + radial * .695 + Z * .252, .044, PALE, .033, 6)
	if not dawn:
		beam(p + Y * .331, p + Y * .705, .028, PATINA)
		beam(p + Y * .366, p + Y * .168, .134, PALE, .022, 5)
