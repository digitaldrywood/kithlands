extends "res://wild_carving.gd"

const SHALE := ["4c5555", "687579", "515860", "706e66"]
const MOSS := ["5d702d", "778842", "8c993e"]
const HORN := ["765439", "946944", "b08b61", "cfab79", "dfc696", "f1dab1"]


func carve() -> ArrayMesh:
	for side in [-1., 1.]:
		var p: Vector3 = X * .82 * side
		crag(p - Y * .08, Vector3(.59, .47, .54), SHALE, 8, .8)
		crag(p + Y * .17, Vector3(.44, 1.34, .42), SHALE, 8, .72)
		for j in 15:
			var d := X.rotated(Y, j * 2.4)
			var r := rng.randf_range(.057, .174)
			var base := p + d * rng.randf_range(.44, .69)
			crag(base, Vector3(r, r * .87, r), MOSS if j % 2 else SHALE, 5)
		for j in 7:
			var d := X.rotated(Y, j * TAU / 7)
			crag(p + d * .26 + Y * 1.34, Vector3(.19, .16, .15), MOSS, 5)
		var stem := p + Y * 1.4
		beam(stem, stem + Y * .21, .208, "684926", .163, 10)
		for j in 3:
			var knot := stem + Y * (.09 + j * .057)
			beam(knot, knot + Y * .036, .218 - j * .016, "ce9e53", .21 - j * .016, 11)
		stem += Y * .21
		for j in 6:
			var step := Vector3(side * (.32 - j * .029), .083 + .043 * j, -.139 + .078 * j)
			var next := stem + step
			var r := .138 - .02 * j
			beam(stem, next, r, HORN[j], r - .016, 8)
			if j < 5:
				var reach := Vector3(
					-side * .149, rng.randf_range(.43, .77), -.337 if j == 0 else -.082
				)
				var mid := stem + reach * .55
				beam(stem, mid, r * .73, HORN[j + 1], .041)
				beam(mid, stem + reach + X * side * .12, .044, HORN[5], .007)
			stem = next
	return finish()


func wing() -> ArrayMesh:
	var root := Vector3(-.39, 0, .11)
	var rim := [
		Vector3(-.36, .02, .028),
		Vector3(-.14, .074, -.138),
		Vector3(.165, .147, -.241),
		Vector3(.39, .21, -.23),
		Vector3(.477, .23, -.16),
		Vector3(.433, .187, -.048),
		Vector3(.339, .133, -.007),
		Vector3(.393, .139, .017),
		Vector3(.267, .084, .111),
		Vector3(.146, .054, .145),
		Vector3(.03, .031, .192),
		Vector3(-.153, .022, .156),
		Vector3(-.26, .013, .117),
		root
	]
	var hub := Vector3(.054, .113, -.031)
	for i in rim.size() - 1:
		var edge: Vector3 = rim[i]
		var tip: Vector3 = rim[i + 1]
		var a := edge.lerp(hub, .21)
		var b := tip.lerp(hub, .21)
		quad(edge, tip, b, a, "245497" if i % 3 else "397bab")
		quad(a, b, hub, a, "36bced" if i % 3 else "6de8f7")
		beam(edge, tip, .011, "163664", .009, 4)
		if i % 2:
			beam(hub, tip, .008, "15557b", .004, 4)
	beam(root, hub, .015, "0b447b", .01, 4)
	return finish()
