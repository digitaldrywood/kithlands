extends "res://wild_carving.gd"
## A shoot emerges from the hollow in rookTrace4. Each fork grows from
## the previous season's wood. The central path in front remains open.


static func model(stage: int, choice := 0) -> ArrayMesh:
	var tree := new("orchard-graft")
	tree._grow(stage)
	if stage >= 2:
		if choice == 1:
			tree._ember_nursery()
		elif choice == 2:
			tree._kiln_school()
	return tree.finish()


func _ember_nursery() -> void:
	for side: float in [-1., 1.]:
		var post := Vector3(side * 1.53, -.04, .14)
		var crown := post + Vector3(.08 * side, 1.98, 0.)
		beam(post, crown, .072, "703c2c", .045, 7)
		beam(post, post + Y * .32, .145, "493336", .097, 8)
		beam(crown - Y * .095, crown + Y * .045, .082, "ca9247", .06, 9)
		var start := Vector3(-.17, 1.92, -.46)
		rope(start, crown, .105, .022, "c19354")
		for i in 3:
			var t := .4 + .244 * i
			var knot := start.lerp(crown, t) - Y * .105 * 4. * t * (1. - t)
			var lid := knot - Y * (.32 if i == 1 else .6)
			var clay: String = ["c85833", "218eab", "b96235"][i]
			for sign_x: float in [-1., 1.]:
				beam(knot, lid - Y * .086 + X * .135 * sign_x, .013, "e5b878", .011, 4)
			beam(lid - Y * .35, lid - Y * .21, .091, clay, .165, 10)
			beam(lid - Y * .21, lid - Y * .084, .155, "ffad36", .139, 10)
			beam(lid - Y * .093, lid, .164, clay, .083, 10)
			beam(lid - Y * .02, lid + Y * .046, .04, "b68a44", .045, 7)
			for j in 6:
				var ray := X.rotated(Y, j * TAU / 6.)
				beam(lid - Y * .22 + ray * .16, lid - Y * .08 + ray * .145, .016, "693225", .013, 4)


func _kiln_school() -> void:
	for side: float in [-1., 1.]:
		var center := Vector3(side * 1.28, .57 if side < 0. else .43, .23)
		var edge := .39 if side < 0. else .31
		for i in 3:
			var axis := Z.rotated(Y, i * TAU / 3. + side * .26)
			var foot := center + axis * edge * .87 - Y * (center.y + .04)
			beam(foot, center + axis * edge * .58, .054, "68352c", .075, 7)
			beam(foot, foot + Y * .12 - axis * .022, .065, "bd8545", .062, 7)
		beam(center - Y * .08, center, edge, "643329", edge, 12)
		beam(center, center + Y * .036, edge + .006, "cd903f", edge, 12)
		beam(center + Y * .036, center + Y * .099, edge * .94, "ab4531", edge * .89, 12)
	var hub := Vector3(1.29, 1.51, -.28)
	for side: float in [-1., 1.]:
		var post := hub + X * side * .524
		beam(post - Y * 1.56, post + Y * .62, .076, "592b25", .056, 8)
		beam(post + Y * .54, post + Y * .67, .09, "d5a157", .072, 8)
		beam(post + Y * .5, hub + X * side * .21 + Y * .33, .019, "dfad6a", .017, 5)
	beam(hub + Y * .51 - X * .75, hub + Y * .51 + X * .75, .079, "783524", .079, 8)
	beam(hub - Z * .04, hub + Z * .035, .398, "bc813e", .4, 24)
	beam(hub + Z * .035, hub + Z * .05, .345, "65413a", .324, 24)
	beam(hub + Z * .05, hub + Z * .069, .294, "c58d49", .283, 24)
	beam(hub + Z * .069, hub + Z * .149, .141, "733427", .095, 12)
	var handle := hub + Vector3(.59, -.31, .13)
	beam(hub + Vector3(.525, -.19, 0.), handle + Y * .12, .048, "bd8545", .04, 6)
	beam(handle, handle + Y * .71, .028, "a46b34", .028, 6)
	beam(handle + Y * .4 - X * .14, handle + Y * .4, .082, "332831", .087, 8)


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
