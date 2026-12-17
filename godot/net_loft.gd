extends "res://wild_carving.gd"


func build(completed: bool) -> void:
	for side: float in [-1., 1.]:
		var p := X * side * 1.04
		beam(p - Y * .04, p + Y * 2.16, .105, "6b4330", .074, 9)
		for end: float in [-1., 1.]:
			beam(p + Z * end * .46, p + Y * .83, .064, "965538", .047)
		for y in [.16, .78, 1.89, 1.94, 2.04]:
			beam(p + Y * y, p + Y * (y + .046), .11, "d49e59" if y > 1. else "3c4646", .112, 9)
	beam(Vector3(-1.23, 1.96, .04), Vector3(1.23, 1.98, .04), .083, "a27044", .072, 9)
	for i in 10:
		var a := _knot(i, 0)
		var b := _knot(i + 1, 0)
		beam(a, b, .027, "e0b36b", .027, 5)
		var float_color := "df5632" if i % 3 == 0 else "ffda93"
		var center := a.lerp(b, .5)
		beam(center - X * .062, center + X * .062, .064, float_color, .064, 8)
	for row in 8:
		for i in 11 - row % 2:
			var a := _knot(i, row)
			for offset in 2:
				var j := i + offset - 1 + row % 2
				if j < 0 or j > 10 - (row + 1) % 2:
					continue
				var b := _knot(j, row + 1)
				if not completed and absf(b.x) < .14 + .078 * row:
					if row > 0 and absf(a.x) >= .14 + .078 * (row - 1) and offset == 0:
						beam(a, a - Y * .24 + Z * .049, .012, "b98c51", .006, 4)
					continue
				beam(a, b, .013, "59b9a7" if completed else "c49c67", .012, 4)
	if completed:
		for i in 5:
			var a := _knot(i * 2 + 1, 0)
			_fish(a + Z * .105, .67 + .16 * sin(i * 2.8))
	else:
		for i in 4:
			rope(_knot(1, 6), _knot(9, 6), .48 + i * .05, .018, "926646")


func _knot(i: int, row: int) -> Vector3:
	var x := (i + .5 * (row % 2)) * .2 - 1.
	var sag := (1. - x * x) * .22
	return Vector3(x, 1.86 - row * .144 - sag, .1 + sag * .5 * sin(row * .66))


func _fish(hook: Vector3, length: float) -> void:
	var p := hook - Y * .27
	beam(hook - .12 * Z, p, .012, "f7d19a", .012, 4)
	var axis := -Y * length + X * rng.randf_range(-.18, .18)
	var widths := [.014, .072, .121, .094, .027]
	var palette := ["e2d6a3", "abc4bd", "529bab", "286581", "244862", "3d7886", "a5c6bb", "ebd7a4"]
	for i in 8:
		var a := TAU * i / 8
		var b := a + TAU / 8
		var u := X * cos(a) + Z * sin(a) * .56
		var v := X * cos(b) + Z * sin(b) * .56
		for j in 4:
			var top := p + axis * j * .25
			var bottom := top + axis * .25
			quad(top + u * widths[j], bottom + u * widths[j + 1], bottom + v * widths[j + 1], top + v * widths[j], palette[i])
	var tail := p + axis
	for side: float in [-1., 1.]:
		var tip := tail + X * side * .112 - Y * .14
		quad(tail, tip, tail - Y * .078, tail, "c18546")
	beam(p + axis * .18, p + axis * .18 + Z * .043, .024, "152a36", .012, 7)
