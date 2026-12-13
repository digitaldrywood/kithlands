extends "res://crop_sprouts.gd"
## Four plants mature along the same row as the young vines.
const PROFILE := [
	Vector2(.04, .024), Vector2(.41, .005), Vector2(.79, .092),
	Vector2(.96, .288), Vector2(1., .55), Vector2(.91, .81),
	Vector2(.67, .986), Vector2(.42, 1.), Vector2(.17, .921), Vector2(0., .88)
]


func harvest() -> ArrayMesh:
	for i in 4:
		var root := Vector3((i - 1.5) * .385, 0., rng.randf_range(-.06, .06))
		var belly := root + Z * (.125 if i % 2 else -.108)
		var radius := rng.randf_range(.202, .226)
		var height := rng.randf_range(.32, .433)
		var angle := rng.randf_range(-.35, .35)
		_fruit(belly, radius, height, angle, ["de7926", "d66319", "db822c", "e47621"][i])
		var top := belly + Y * height * .9
		var elbow := top + Vector3(.018, .073, .014)
		var tip := elbow + Vector3(angle * .119, .043, .025)
		beam(top, elbow, .037, "657235", .021)
		beam(elbow, tip, .021, "90824c", .016)
		var front := -1. if i % 2 else 1.
		for j in 5:
			var out := (front * Z).rotated(Y, (j - 2.) * .58)
			var at := root + out * .217 + Y * (.136 + j * .023)
			beam(root, at, .012, STEM, .008, 5)
			_leaf(at, out, .205, -.038, .131, .073, "558633" if j % 2 else "739846", VEIN, true)
	return finish()


func _fruit(base: Vector3, radius: float, height: float, turn: float, color: String) -> void:
	# Close each rib on the next groove. Darker seams and the tilted crown
	# give the fruit volume even in the shadow of the market stall.
	const SLICES := 40
	var start := _points.size()
	for row in PROFILE.size():
		var p: Vector2 = PROFILE[row]
		for j in SLICES:
			var theta := TAU * j / SLICES + turn + p.y * .084
			var rib := pow(.5 + .5 * cos(TAU * j / 4.), 2.)
			var radial := Vector3(cos(theta), 0., sin(theta))
			var r: float = radius * p.x * (1. - .095 * rib)
			_points.append(base + radial * r + Y * height * p.y * (1. - .025 * rib))
			var tangent: Vector2 = PROFILE[mini(row+1, PROFILE.size()-1)] - PROFILE[maxi(0,row-1)]
			var normal := radial * tangent.y * height - Y * tangent.x * radius
			_normals.append(normal.normalized())
			var tint := paint(color) * ((.57 + p.y * .56) * (1. - .29 * rib))
			tint.a = 1.
			_paint.append(tint)
			if row > 0:
				var a := start + (row - 1) * SLICES + j
				var b := start + (row - 1) * SLICES + (j + 1) % SLICES
				_indices.append_array(PackedInt32Array([a, b, b + SLICES, a, b + SLICES, a + SLICES]))
