extends "res://wild_carving.gd"
## A shoot emerges from the hollow in rookTrace4. Each fork grows from
## the previous season's wood. The central path in front remains open.


static func model(stage: int) -> ArrayMesh:
	var tree := new("orchard-graft")
	tree._grow(stage)
	return tree.finish()


func _grow(stage: int) -> void:
	var root := Vector3(-.11, .51, -.21)
	var joints := [
		root,
		Vector3(.08, 1.23, -.26),
		Vector3(-.17, 1.92, -.46),
		Vector3(.12, 2.5, -.42),
		Vector3(.08, 3., -.61)
	]
	for i in range(stage + 1):
		var width := .044 + .046 * (stage - i)
		beam(joints[i], joints[i + 1], width, "542a27", width * .68, 9)
		# The bright seam in the bark follows the living coal.
		beam(joints[i] + Z * width, joints[i + 1] + Z * width * .68, .018, "ffae38", .008, 4)
		for side in [-1, 1]:
			var stem: Vector3 = joints[i].lerp(joints[i + 1], .38 if side < 0 else .72)
			var span: Vector3 = X.rotated(Y, .85 * i + .41 * side) * side
			var bend: Vector3 = stem + span * (.24 + width * 2.42) + Y * .24
			beam(stem, bend, width * .59, "6d3221", .034, 6)
			for twig in [-1, 1]:
				var out: Vector3 = span.rotated(Y, .52 * twig)
				var tip: Vector3 = bend + out * (.39 + width * 2.1) + Y * (.26 + .14 * twig)
				beam(bend, tip, .034, "904735", .013, 5)
				_spray(tip, out, stage)
				if stage > 1:
					_spray(tip.lerp(bend, .53), out.rotated(Y, 1.2), stage)


func _spray(p: Vector3, out: Vector3, stage: int) -> void:
	for i in 13:
		var blade := out.rotated(Y, i * 2.4)
		var base := p - out * rng.randf_range(.0, .22)
		var tip: Vector3 = base + blade * rng.randf_range(.19, .38) + Y * rng.randf_range(-.17, .28)
		var edge := base.lerp(tip, .46) + Y * .034
		var rib := edge + Y * .036
		var w := blade.cross(Y) * rng.randf_range(.048, .083)
		var point := edge.lerp(tip, .52) + Y * .016
		var vein := point + Y * .014
		var bright: String = ["518046", "82a23a", "8eba57"][i % 3]
		var dark: String = ["316243", "597739", "446c34"][i % 3]
		quad(base, edge - w, rib, base, bright)
		quad(base, rib, edge + w, base, dark)
		quad(edge - w, point - w * .62, vein, rib, bright)
		quad(rib, vein, point + w * .62, edge + w, dark)
		quad(point - w * .62, tip, vein, point - w * .62, bright)
		quad(vein, tip, point + w * .62, vein, dark)
	if stage < 2:
		return
	var bud := p + Y * .112
	beam(p, bud, .016, "ab7532", .012, 4)
	if stage == 2:
		crag(bud, Vector3(.085, .105, .085), ["f38339", "bf3242"], 5)
		return
	var face := (out + Y * .83).normalized()
	var petal := face.cross(Y).normalized()
	for j in 6:
		var v := petal.rotated(face, j * TAU / 6.)
		var edge := bud + v * .093 + face * .034
		var w := v.cross(face) * .059
		quad(
			bud,
			edge + w,
			bud + v * .148 + face * .071,
			edge - w,
			["ff5540", "ef2531", "ff7451"][j % 3]
		)
	beam(bud, bud + face * .074, .041, "ffd352", .029, 6)
