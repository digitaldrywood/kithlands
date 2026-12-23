extends "res://wild_carving.gd"
## Two small, reusable outcrop profiles per homeland. The lower parts are
## buried into the bank. The upper silhouette changes with the local ecology.
const SCREE := ["454650", "595c67", "747684"]
const REEF := ["214965", "246573", "378488"]


func carve(id: String, tall: bool) -> Mesh:
	match id:
		"rook":
			_basalts(tall)
		"brin":
			_seam(tall)
		"vara":
			_ice(tall)
		"sol":
			_stack(tall)
		"fenn":
			_atoll(tall)
		"kest":
			_ridge(tall)
		"oren":
			_cypress(tall)
		"mira":
			_terrace(tall)
		"alden":
			_willow(tall)
	return finish()


func _radial() -> Vector3:
	return X.rotated(Y, rng.randf() * TAU)


func _outcrop(p: Vector3, size: Vector3, palette: Array, n := 7, tip := .64) -> void:
	var drift := Vector3(rng.randf_range(-.14, .14), 0., rng.randf_range(-.11, .11)) * size
	var tilt := _radial()
	var crown := p + drift + Y * size.y
	var offset := rng.randf_range(-.61, .61)
	var rows: Array[PackedVector3Array] = [PackedVector3Array(), PackedVector3Array(), PackedVector3Array(), PackedVector3Array()]
	for i in n:
		var a := offset + TAU * (i + rng.randf_range(-.14, .14)) / n
		var dir := Vector3(cos(a), 0., sin(a))
		var radius := dir * size * rng.randf_range(.87, 1.07)
		var slope := dir.dot(tilt)
		rows[0].append(p + radius - Y * size.y * .02)
		rows[1].append(p.lerp(crown, .31 + slope * .12 + rng.randf_range(-.1, .1)) + radius * rng.randf_range(.81, 1.06))
		rows[2].append(p.lerp(crown, .71 + slope * .14 + rng.randf_range(-.1, .075)) + radius * rng.randf_range(.68, .94))
		rows[3].append(p.lerp(crown, .94 + slope * .11 + rng.randf_range(-.045, .04)) + radius * tip * rng.randf_range(.77, 1.08))
	var stone := paint(palette[1]).lerp(paint(palette[-2]), rng.randf())
	for j in range(1, 4):
		for i in n:
			var start := _points.size()
			quad(rows[j - 1][i - 1], rows[j - 1][i], rows[j][i], rows[j][i - 1], palette[0])
			if j == 3:
				quad(crown, rows[j][i - 1], rows[j][i], crown, palette[-1])
			for v in range(start, _points.size()):
				var height := clampf((_points[v].y - p.y) / size.y, 0., 1.)
				var tint := stone.lerp(paint(palette[0]), .48 * (1. - height))
				tint = tint.lerp(paint(palette[-1]), .37 * smoothstep(.51, 1., height))
				tint.a = .625
				_paint[v] = tint


func _basalts(tall: bool) -> void:
	for i in 12:
		var p := X.rotated(Y, i * 2.4) * sqrt(i) * .47
		var h := (6.1 if tall else 3.4) * rng.randf_range(.68, 1.19) * (1. - i * .056)
		var stone := ["251a25", "382434", "4e3037", "763e3b"]
		crag(p, Vector3(.54, h, .56), stone, 6, .79)
		if i % 3 == 1:
			crag(p + Y * h * .58, Vector3(.5, .081, .49), ["d65020", "ff9030"], 6, .93)
	for i in 4:
		crag(_radial() * 1.62, Vector3(.47, .92, .59), ["65503a", "b0792c", "c6914a"], 5)


func _seam(tall: bool) -> void:
	var ore := ["284968", "307687", "62aeb6", "9ef1f2"]
	for i in 5:
		var p := X * (i - 2) * .68 + Z * rng.randf_range(-.3, .3)
		var h := (7.2 if tall else 3.6) * (1. - .16 * absi(i - 2)) * rng.randf_range(.68, 1.)
		_outcrop(p, Vector3(.82, h, .91), SCREE, 6, .38)
		for flank in [-1., 1.]:
			var vein := p + Vector3(.24, h * .31, .74 * flank)
			beam(vein - X * .75 - Y * .25, vein + X * .31, .075, "ae7949", .044, 4)
			crag(vein, Vector3(.25, h * .32, .26), ore, 5, .19)
			crag(vein + X * .27 + Z * .1, Vector3(.21, h * .18, .19), ore, 5, .17)


func _ice(tall: bool) -> void:
	for i in 9:
		var p := _radial() * rng.randf_range(.33, 1.35)
		var h := rng.randf_range(2.8, 6.9) * (1. if tall else .68)
		var top := p + Vector3(.13 * h, h, .079 * h)
		var start := _points.size()
		_outcrop(p, Vector3(.91, h, .68), ["365878", "5280a6", "6facc4", "8edaf1", "c1e9fa"], 5, .36)
		for j in range(start, _points.size()):
			_points[j] += Vector3(.13, 0, .079) * _points[j].y
			var normal := _normals[j]
			_normals[j] = (normal - Y * (.13 * normal.x + .079 * normal.z)).normalized()
		crag(top - Y * .14, Vector3(.41, .34, .36), ["c0d4eb", "f4fdff"], 6, .58)
	for i in 3:
		_outcrop(_radial() * 1.25, Vector3(1.06, 1.33, .78), ["799dbe", "99b9d2", "cedceb", "f4ffff"])


func _stack(tall: bool) -> void:
	var chalk := ["857363", "aa896b", "bb9b78", "e5c590"]
	for side in [-1., 1.]:
		var p: Vector3 = X * side * 1.26
		var h := 3.1 if tall else rng.randf_range(1.4, 3.7)
		_outcrop(p, Vector3(1.08, h, .98), chalk, 8, .69)
		for i in 3:
			crag(
				p + Y * (.77 + i * .55),
				Vector3(1.04 - i * .073, .11, .94 - i * .037),
				["927256", "c09b75"],
				7,
				.89
			)
		if not tall:
			_outcrop(p + Y * (h - .32), Vector3(.9, 1.49, .77), chalk, 6)
	if tall:
		# A sea arch eroded through the soft limestone.
		for i in 6:
			var p := X * (i - 2.5) * .52
			var v := absf(p.x)
			_outcrop(p + Y * (3.55 - v * .69), Vector3(.61, 2.14 - v * .28, .84), chalk, 7, .78)
		crag(Y * 5.19, Vector3(1.2, .6, .81), ["998452", "a2a957", "d6cd77"], 8)
		beam(Vector3(.25, 5.45, 0), Vector3(.25, 6.9, 0), .064, "534532")
		quad(
			Vector3(.25, 6.88, 0),
			Vector3(1.17, 6.53, .1),
			Vector3(.25, 6.39, 0),
			Vector3(.25, 6.88, 0),
			"ae492c"
		)


func _reef_fan(root: Vector3, outward: Vector3, reach: float, palette: Array) -> void:
	var side := outward.cross(Y)
	var spread := rng.randf_range(.76, 1.18)
	var lean := rng.randf_range(-.34, .34)
	var roll := rng.randf_range(-.24, .24)
	var pitch := rng.randf_range(-.12, .48)
	var phase := rng.randf_range(0., TAU)
	var previous := PackedVector3Array()
	for j in 11:
		var fraction := j * .2 - 1.
		var angle := fraction * spread
		var lobe := sin(phase + fraction * 8.) * .09 + rng.randf_range(-.04, .04)
		var length := reach * (1. + lobe - fraction * fraction * .22 + fraction * lean)
		var axis := outward * cos(angle) + side * sin(angle)
		var curl := .12 + lobe * .5 + fraction * fraction * .10
		var ray := (axis + Y * (pitch + roll * fraction)) * length
		var edge := root + ray + Y * (length * curl)
		var spine := root + ray * .54 + Y * (length * .22 * curl)
		var rib := PackedVector3Array([
			spine, edge.lerp(spine, .17), edge, edge - Y * .044, spine - Y * .105
		])
		if j:
			quad(root, previous[0], rib[0], root, palette[1])
			for k in 4:
				var tint: String = palette[[2, 3, 2, 0][k]]
				quad(previous[k], previous[k + 1], rib[k + 1], previous[k], tint)
				quad(previous[k], rib[k + 1], rib[k], previous[k], tint)
			quad(root, rib[4], previous[4], root, palette[0])
		if j == 0 or j == 10:
			var end := rib.duplicate()
			if j == 10:
				end.reverse()
			quad(root, end[4], end[0], root, palette[0])
			quad(end[0], end[4], end[1], end[0], palette[1])
			quad(end[1], end[4], end[3], end[1], palette[1])
			quad(end[1], end[3], end[2], end[1], palette[2])
		previous = rib


func _atoll(tall: bool) -> void:
	var h := 4.05 if tall else 2.43
	crag(Vector3.ZERO, Vector3(1.63, h, 1.48), REEF, 8, .48)
	var stone := _indices.size()
	for i in 7:
		var angle := 2.4 * i + rng.randf_range(-.27, .27)
		var count := rng.randi_range(1, 2 if i % 2 else 3)
		var palette := (
			["582f43", "a15952", "c57e5e", "f1b58a"] if i % 2 else ["492d55", "73406b", "9c6188", "d29ca9"]
		)
		for j in count:
			var n := X.rotated(Y, angle + j * rng.randf_range(.24, .46))
			var center := Y * (h * (.16 + .10 * i) + j * rng.randf_range(.14, .20))
			for k in range(0, stone, 3):
				var hit = Geometry3D.segment_intersects_triangle(
					center, center + n * 2., _points[_indices[k]], _points[_indices[k + 1]], _points[_indices[k + 2]]
				)
				if hit != null:
					var root: Vector3 = hit - n * .16
					var reach := minf(rng.randf_range(.64, 1.03), (2.5 - Vector2(root.x, root.z).length()) / 1.28)
					_reef_fan(root, n, reach, palette)
					break
	for i in 5:
		var s := _radial() * .51 + Y * (h - .13)
		var tip := s + Y * rng.randf_range(.69, 1.94) + _radial() * .36
		beam(s, tip, .19, "955178", .105, 5)
		for j in 4:
			var a := s.lerp(tip, .42 + j * .16)
			var b := a + _radial() * .28 + Y * .15
			beam(a, b, .078, "d96686", .062, 5)
			beam(b, b + Y * rng.randf_range(.15, .51), .081, "f1a277", .037, 5)


func _ridge(tall: bool) -> void:
	var granite := ["484746", "5f615a", "787268", "888571"]
	for i in 4:
		_outcrop(_radial() * .81, Vector3(1.17, 1.33 + i * .51, 1.25), granite, 6, .43)
	for j in 2 if tall else 1:
		var base := Vector3(-.42 + j * .91, 1., .09)
		var h := 5.79 if j == 0 and tall else 3.84
		var tip := base + Vector3(.78, h, .16)
		beam(base, tip, .26, "574130", .075)
		var phase := rng.randf_range(0., TAU)
		for i in 8:
			var tier := i / 7.
			var whorl := base.lerp(tip, .32 + tier * .655)
			var radius := lerpf(1.32, .36, tier) * minf(1., h / 4.5)
			for k in 5:
				var angle := phase + k * TAU / 5. + i * 2.4 + rng.randf_range(-.22, .22)
				var axis := X.rotated(Y, angle)
				var length := radius * rng.randf_range(.74, 1.14)
				var root := whorl + Y * rng.randf_range(-.09, .09)
				var reach := axis * length + X * .18 * radius
				var bend := Y * length * (tier * .42 - rng.randf_range(.13, .42))
				var green: String = ["284436", "345635", "496842", "6a844a"][i / 2]
				_spray(root, reach, bend, green)


func _spray(root: Vector3, reach: Vector3, bend: Vector3, green: String) -> void:
	var lateral := reach.cross(Y).normalized()
	var width := reach.length() * rng.randf_range(.42, .56)
	_texcoords.resize(_points.size())
	for side in [-1., 1.]:
		var across: Vector3 = lateral * side * width - Y * width * rng.randf_range(.38, .85)
		var previous := root
		var edge := root + across * .33
		var start := 0.
		for end: float in [.39, .76, 1.]:
			var stem := root + reach * end + bend * end + Y * width * end * end * end * .58
			var fringe := stem + across * (1. - .94 * end * end)
			var mid := 1.5
			var outer: float = mid + side * .5
			var a := Vector2(mid, start)
			var b := Vector2(mid, end)
			var c := Vector2(outer, end)
			var d := Vector2(outer, start)
			if side > 0:
				quad(previous, stem, fringe, edge, green)
				_texcoords.append_array(PackedVector2Array([a, b, c, d]))
			else:
				quad(previous, edge, fringe, stem, green)
				_texcoords.append_array(PackedVector2Array([a, d, c, b]))
			for i in range(_paint.size() - 4, _paint.size()):
				_paint[i].a = .25
			previous = stem
			edge = fringe
			start = end


func _crown(p: Vector3, w: float, palette: Array) -> void:
	var first := _paint.size()
	var phase := rng.randf_range(0., TAU)
	for j in 4:
		var axis := X.rotated(Y, phase + j * 2.4)
		var center := p + (axis * .44 + Y * rng.randf_range(-.13, .26)) * w
		var top := center + (Y * rng.randf_range(.45, .73) + axis * .14) * w
		var bottom := center - Y * .21 * w
		var rim := PackedVector3Array()
		var shoulder := PackedVector3Array()
		for k in 7:
			var ray := axis.rotated(Y, TAU * k / 7.)
			var reach := ray * rng.randf_range(.48, .77) * w
			rim.append(center + reach + Y * rng.randf_range(-.19, .16) * w)
			shoulder.append(center.lerp(top, .61) + reach * rng.randf_range(.53, .91))
		for k in 7:
			var shade := rng.randi_range(0, 1)
			quad(bottom, rim[k - 1], rim[k], bottom, palette[0])
			quad(rim[k - 1], shoulder[k - 1], shoulder[k], rim[k], palette[1 + shade])
			quad(top, shoulder[k], shoulder[k - 1], top, palette[2 + shade])
			var spray := rim[k] - center
			var tip := rim[k] + spray * .32 - Y * .14 * w
			quad(center.lerp(shoulder[k], .74), rim[k - 1].lerp(rim[k], .68), tip, rim[k].lerp(rim[(k + 1) % 7], .24), palette[1 + shade])
	for i in range(first, _paint.size()):
		_paint[i].a = .25


func _trail(p: Vector3, h: float, color: String) -> void:
	var first := _paint.size()
	var w := _radial() * .072
	var a := p
	for i in 5:
		var b := a - Y * h * .2 + _radial() * .093
		quad(a - w, a + w, b + w * .82, b - w * .82, color)
		a = b
		w = w.rotated(Y, .65) * .84
	for i in range(first, _paint.size()):
		_paint[i].a = .25


func _willow(tall: bool) -> void:
	_outcrop(Vector3.ZERO, Vector3(1.91, 1., 1.37), ["655344", "897153", "839244"])
	var elbow := Vector3(-.37, 2.36 if tall else 1.58, .26)
	beam(Y * .37, elbow, .46, "51432d", .26)
	for i in 6:
		var n := X.rotated(Y, i * 2.4)
		var top := elbow + n * 1.41 + Y * rng.randf_range(.58, 1.62)
		beam(elbow - Y * .27, top, .21, "6a4b31", .08)
		_crown(top, 1.22, ["515732", "7f8439", "9f9c45", "b6aa51"])
		for j in 8:
			_trail(
				top + _radial() * 1.08 + Y * .17,
				rng.randf_range(1.11, 2.73),
				"89953f" if j % 2 else "b1b454"
			)


func _cypress(tall: bool) -> void:
	var h := 6.38 if tall else 4.13
	var joint := Y * h * .44
	beam(Y * .48, joint, .94, "534531", .55, 9)
	beam(joint, joint + Vector3(.48, h * .48, 0), .56, "564031", .23, 9)
	for i in 8:
		var n := X.rotated(Y, TAU * i / 8.)
		var knuckle := n * 1.27 + Y * rng.randf_range(.76, 1.38)
		beam(joint - Y * .52, knuckle, .43, "483529", .27)
		beam(knuckle, n * 1.89 - Y * .17, .28, "584736", .21)
		var tip := Y * h + n * 1.55 + Y * rng.randf_range(-.42, .39)
		beam(joint + Y * .93, tip, .26, "614736", .115)
		_crown(tip, 1.03, ["193f30", "27533c", "407049", "55773d"])
		for j in 3:
			_trail(tip + _radial() * .72, rng.randf_range(1.1, 3.68), "6e8b51")
		crag(n * .64 + Y * 1.42, Vector3(.39, .11, .29), ["2d856b", "9ada87", "a4ffcc"], 6, .86)


func _terrace(tall: bool) -> void:
	var h := 3.2 if tall else 1.81
	var stone := ["887060", "aa8a72", "bd9d7c", "d4b88f"]
	_outcrop(Vector3.ZERO, Vector3(1.86, h, 1.33), stone, 8, .67)
	for i in 3:
		var p := Y * (h - .26) + X * (i - 1) * .93
		var top := p + X * (i - 1) * .51 + Y * rng.randf_range(.78, 2.64)
		beam(p - Y * .53, top, .19, "765449", .08)
		for j in 2:
			var blossom := top + Z * (j - .5) * 1.13
			beam(top - Y * .34, blossom, .088, "835049", .04)
			_crown(blossom, 1.07, ["a94c69", "d45f83", "e8889c", "ffb5ae"])
			for k in 5:
				_trail(blossom + _radial() * .94, rng.randf_range(.58, 1.31), "db7896")
