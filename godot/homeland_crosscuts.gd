extends "res://wild_carving.gd"
## Group the server's small walkable rectangles into lanes. Floor decoration
## follows those same bends, with every facet clipped to the actual grade.
const Kiln := preload("res://caldera_plaza.gd")
const LANDING_SIDES := {"rook": 6, "brin": 16, "kest": 4, "fenn": 20, "vara": 24, "sol": 16}
const LANDING_RADIUS := 1.46
const EMBER := "fa7027"
const ASH_STONE := ["75727b", "6e6772", "626373", "696775", "726667"]
const HUES := {
	"alden": ["6a4730", "885d43", "af804f", "d2a767"],
	"rook": ["442d38", "6e4444", "342d37", "ff9d45"],
	"mira": ["795840", "a48764", "eab284", "de7a79"],
	"brin": ["443739", "694d44", "656b78", "b88952"],
	"kest": ["3f453c", "4b4940", "766854", "d3b582"],
	"fenn": ["34676d", "8ab6aa", "dbd3a3", "9df4db"],
	"vara": ["456188", "7285a8", "acc7d9", "d8b46e"],
	"oren": ["51322c", "75443a", "9a7951", "b1df75"],
	"sol": ["765a4b", "c5a375", "4d626d", "edc36a"]
}
var _id: String
var _style: Array
var _grade: RefCounted
var _layer := 0.
var _firebrick := false
var _spans: Array[Rect2] = []
var _seams: Array[PackedVector2Array] = []


func mount(region: Node3D, id: String, chapter: Dictionary, houses: Array[Vector2]) -> void:
	_id = id
	_firebrick = id == "rook"
	_style = HUES[id]
	_grade = region.footing.dressing
	var paths: Dictionary = {}
	var stops: Dictionary = {}
	for room in chapter.rooms:
		var key: String = room.key
		var rect: Rect2 = room.rect
		if id == "fenn" and key.begins_with("path_"):
			var inset := Vector2(6., -.18) if rect.size.x > rect.size.y else Vector2(-.18, 6.)
			_spans.append(Rect2(rect.position + inset, rect.size - inset * 2.))
		if key.begins_with("landing_"):
			var number := key.get_slice("_", 1)
			stops[number] = rect.get_center()
			paths[number] = Curve2D.new()
		elif key.begins_with("cut_"):
			paths[key.get_slice("_", 1)].add_point(rect.get_center())
	if paths.is_empty():
		return
	for key: String in paths:
		var path: Curve2D = paths[key]
		var stop: Vector2 = stops[key]
		_layer = .003 * float(key)
		path.bake_interval = .19
		if _firebrick:
			_join_courts(path, chapter.rooms)
		for i in range(1, path.point_count - 1):
			var tangent: Vector2 = (
				(path.get_point_position(i + 1) - path.get_point_position(i - 1)) * .17
			)
			path.set_point_in(i, -tangent)
			path.set_point_out(i, tangent)
		_pave(path, stops.values())
		_emblem(stop, int(key))
		preload("res://wayside_traces.gd").new(id + key).mount(
			region, id, int(key), chapter.rooms, houses, stop
		)
		_verge(region, chapter.rooms, houses, path, stop)
	if id == "vara":
		_layer = 0.
		_seams.clear()
		for room in chapter.rooms:
			if room.key == "room_2":
				_winter_dial(room.rect.get_center())
	var road := MeshInstance3D.new()
	road.name = "Crosscuts"
	road.mesh = finish()
	road.material_override = region.materials.Firebrick if _firebrick else region.materials.Rock
	road.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	region._scenery(road)


func _winter_dial(p: Vector2) -> void:
	var hours: int = LANDING_SIDES.vara
	var step := TAU / hours
	for i in hours:
		var hand := Vector2.UP.rotated(i * step)
		var a := hand.rotated(-step * .5)
		var b := hand.rotated(step * .5)
		var left := hand.rotated(-step * .474)
		var right := hand.rotated(step * .474)
		var outer := 2.84 if i % 6 == 0 else 2.67
		_patch([p, p + a * 2.54, p + b * 2.54], "263c5d", .009)
		_patch([p + left * .49, p + left * 2.28, p + right * 2.28, p + right * .49], _style[i % 2], .011)
		_patch([p + a * 2.32, p + a * 2.4, p + b * 2.4, p + b * 2.32], "b58e56", .012)
		_patch([p + left * 2.44, p + left * outer, p + right * outer, p + right * 2.44], _style[2], .012)
		_patch([p + a * 1.66, p + a * 1.71, p + b * 1.71, p + b * 1.66], _style[3], .014)
		if i % 6 == 0:
			_leaf(p + hand * 1.41, hand, .82, .21, "203350", .016)
			_leaf(p + hand * 1.41, hand, .71, .135, "f3cd79", .018)
			_leaf(p + hand * 2.62, hand, .14, .085, "374c75", .016)
		else:
			_tile(p + hand * 2.07, hand, .14 if i % 2 else .19, .038, _style[2 if i % 2 else 3], .015)
		if i % 3 == 0:
			_leaf(p + hand * .29, hand, .25, .11, _style[3], .016)
			_leaf(p + hand * .29, hand, .17, .053, _style[2], .018)


func _trim_landings(p: Vector2, stops: Array) -> void:
	var sides: int = LANDING_SIDES[_id]
	for center: Vector2 in stops:
		if p.distance_squared_to(center) > 9.:
			continue
		var rim := PackedVector2Array()
		for j in sides:
			rim.append(center + Vector2.from_angle(TAU * j / sides) * LANDING_RADIUS)
		_seams.append(rim)


func _pave(path: Curve2D, stops: Array) -> void:
	if _firebrick:
		_orchard_lane(path, stops)
		return
	var stride: float = {"alden": .43, "brin": .63, "fenn": .86, "sol": .81}.get(
		_id, 1.12
	)
	var n := ceili(path.get_baked_length() / stride)
	var step := path.get_baked_length() / n
	for i in n:
		var d := (i + .5) * step
		var p := path.sample_baked(d)
		var a := path.sample_baked(d - step * .5)
		var b := path.sample_baked(d + step * .5)
		var along := a.direction_to(b)
		var at_landing := stops.any(func(stop: Vector2): return p.distance_to(stop) < 1.55)
		if at_landing and _id != "fenn":
			continue
		var side := along.orthogonal()
		var u := _frame(path, i * step)
		var v := _frame(path, (i + 1) * step)
		var wood: String = _style[0] if at_landing else _style[rng.randi() % 3]
		var left := a.lerp(b, .025)
		var right := b.lerp(a, .025)
		match _id:
			"alden":
				var width := rng.randf_range(1.01, 1.22)
				_patch(
					[left - u * width, left + u * width, right + v * width, right - v * width],
					wood,
					0.
				)
				for s in [-.92, .92]:
					_tile(p + side * float(s), side, .046, .045, _style[3], .006)
			"brin":
				_tile(p, side, 1.04, .156, wood)
				for s in [-.68, .68]:
					_band(a, b, u, v, s, .061, _style[3], .009)
			"sol":
				_band(left, right, u, v, 0., .78, _style[1])
				for s in [-1., 1.]:
					_band(left, right, u, v, .96 * s, .14, _style[2])
					_tile(p + side * (.96 * s), side, .046, step * .114, _style[3], .005)
			"mira", "oren":
				var lean := .56 if _id == "mira" else .19
				for s in [-1., 1.]:
					var offset := side * float(s) * (.71 + .29 * sin(d * .57))
					_leaf(p + offset, along.rotated(lean * s), .53, .14, wood)
					if i % 2:
						_leaf(p + offset, along.rotated(-lean * s), .32, .069, _style[3], .004)
			"kest":
				for s in [-1., 1.]:
					_tile(p + side * float(s) * .22, side.rotated(.56 * s), .23, .058, _style[2])
				_tile(
					p + side * rng.randf_range(.81, 1.14),
					along.rotated(rng.randf()),
					.17,
					.11,
					wood
				)
			"fenn":
				_trim_landings(p, stops)
				_shell_course(left, right, u, v, i)
			"vara":
				for s in [-.79, .79]:
					_leaf(p + side * float(s), along, .52, .26, _style[2])
					_leaf(p + side * float(s), along, .38, .14, _style[0], .004)


func _shell_course(a: Vector2, b: Vector2, u: Vector2, v: Vector2, index: int) -> void:
	const STONE := ["224955", "294d5b", "284956", "30565e"]
	const SHELL := ["6eafa8", "b6cbae", "cfba88", "83bbbb", "508f91"]
	for span in _spans:
		if span.grow(1.55).has_point(a.lerp(b, .5)):
			_seams.append(PackedVector2Array([
				span.position, Vector2(span.end.x, span.position.y),
				span.end, Vector2(span.position.x, span.end.y)
			]))
	_band(a, b, u, v, 0., .82, STONE[index % STONE.size()])
	for side: float in [-1., 1.]:
		_band(a, b, u, v, .86 * side, .026, "b9a166")
		for j in 3:
			var start := (j + .049) / 3.
			var stop := (j + .951) / 3.
			_band(
				a.lerp(b, start), a.lerp(b, stop), u.lerp(v, start), u.lerp(v, stop),
				.985 * side, .074, SHELL[(index + j + int(side) + 1) % SHELL.size()]
			)
	var root := a.lerp(b, .11)
	var axis := a.direction_to(b)
	var across := axis.orthogonal()
	for j in range(-3, 4):
		var left := (j - .445) * .21
		var right := (j + .445) * .21
		var tip := root + axis * (.668 - .039 * j * j)
		var lip := tip + axis * .042 + across * (j * .21)
		_patch(
			[
				root + across * left * .19, root + across * right * .19,
				tip + across * right, lip, tip + across * left
			],
			SHELL[absi(j) + index % 2], .004
		)
	_leaf(root, across, .197, .067, "dbbe82", .008)
	_seams.clear()


func _join_courts(path: Curve2D, rooms: Array) -> void:
	for room in rooms:
		if room.key not in ["room_2", "refuge"]:
			continue
		var hub: Vector2 = room.rect.get_center()
		var radius := Kiln.EDGE * (Kiln.NURSERY_SCALE if room.key == "refuge" else 1.)
		for at_start in [true, false]:
			var end := path.get_point_position(0 if at_start else path.point_count - 1)
			if hub.distance_to(end) < 9.:
				var join := hub + hub.direction_to(end) * (radius - .12)
				path.add_point(join, Vector2.ZERO, Vector2.ZERO, 0 if at_start else -1)


func _orchard_lane(path: Curve2D, stops: Array) -> void:
	var length := path.get_baked_length()
	var count := ceili(length / .69)
	var pitch := length / count
	for row in [-1, 0, 1]:
		var middle: bool = row == 0
		var shift := 0. if middle else .5
		for i in range(count if middle else count + 1):
			var start := maxf(0., i - shift) * pitch + .014
			var end := minf(count, i + 1. - shift) * pitch - .014
			var d := (start + end) * .5
			var p := path.sample_baked(d)
			var saved := rng.state
			_trim_landings(p, stops)
			var a := path.sample_baked(start)
			var b := path.sample_baked(end)
			var u := _frame(path, start)
			var v := _frame(path, end)
			var width := .98 + .36 * (1. - smoothstep(0., 2.7, minf(d, length - d)))
			var outside := width + rng.randf_range(-.058, .036)
			var lo := -.53 if middle else (.56 if row > 0 else -outside)
			var hi := .53 if middle else (outside if row > 0 else -.56)
			var corners := [a + u * lo, a + u * hi, b + v * hi, b + v * lo]
			var slab := []
			for j in 4:
				var corner: Vector2 = corners[j]
				var chip := rng.randf_range(.025, .16)
				slab.append(corner.lerp(corners[j - 1], chip))
				slab.append(corner.lerp(corners[(j + 1) % 4], chip * .68))
			var palette := ASH_STONE if middle else Kiln.HEARTH
			_patch(slab, palette[rng.randi() % palette.size()], 0.)
			if not middle:
				var rim: float = row * (outside - .12)
				_band(a, b, u, v, rim, .019, Kiln.RIM, .003)
				if end - start > .45:
					var axis := a.direction_to(b)
					var vein := p + _frame(path, d) * rim
					_leaf(vein, axis, .213, .065, Kiln.BRASS, .005)
			elif i % 3 == 1:
				_coal_inlay(p, a.direction_to(b))
			if stops.any(func(stop: Vector2): return p.distance_to(stop) < 1.36):
				rng.state = saved
			_seams.clear()


func _coal_inlay(p: Vector2, axis: Vector2) -> void:
	var across := axis.orthogonal()
	var rim := []
	var inset := []
	for point: Vector2 in [
		Vector2(-.428, 0.), Vector2(-.234, .138), Vector2(0., .19), Vector2(.234, .138),
		Vector2(.428, 0.), Vector2(.234, -.138), Vector2(0., -.19), Vector2(-.234, -.138)
	]:
		var offset := across * point.x + axis * point.y
		rim.append(p + offset)
		inset.append(p + offset * .86)
	_patch(rim, Kiln.RIM, .003)
	_patch(inset, Kiln.IRON, .006)
	for index: int in [-1, 0, 1]:
		var first := _paint.size()
		var live := index == 0
		var center := p + across * (.176 * index)
		var half_axis := axis * (.135 if live else .079)
		var edge := across * (.101 if live else .064)
		var tip := center + half_axis
		var base := center - half_axis * .84
		var shoulder := center - half_axis * .16
		_patch([tip, shoulder + edge, base], Kiln.BRASS, .009)
		_patch([tip, base, shoulder - edge], EMBER, .009)
		var chapter := 1 if live else (2 if index < 0 else 3)
		for vertex in range(first, _paint.size()):
			_paint[vertex].a = chapter / 16.


func _frame(path: Curve2D, d: float) -> Vector2:
	return (
		path
		. sample_baked(maxf(0, d - .83))
		. direction_to(path.sample_baked(minf(path.get_baked_length(), d + .83)))
		. orthogonal()
	)


func _band(
	a: Vector2,
	b: Vector2,
	u: Vector2,
	v: Vector2,
	offset: float,
	width: float,
	c: String,
	bias := 0.
) -> void:
	var lo := offset - width
	var hi := offset + width
	_patch([a + u * lo, a + u * hi, b + v * hi, b + v * lo], c, bias)


func _emblem(p: Vector2, index: int) -> void:
	# A wheel, furnace mark, bloom, gear, feather, tidal spiral, crescent,
	# leaf crown or compass rose. The number of rim pins marks the landing.
	var n: int = LANDING_SIDES.get(_id, 8 + index * 2)
	for j in n:
		var a := Vector2.from_angle(TAU * j / n)
		var b := Vector2.from_angle(TAU * (j + 1) / n)
		var mid := (a + b).normalized()
		_patch([p, p + a * 1.35, p + b * 1.35], _style[0], .011)
		var edge := 1.56 if _id == "brin" and j % 2 == 0 else LANDING_RADIUS
		_patch([p + a * 1.35, p + a * edge, p + b * edge, p + b * 1.35], _style[1 + j % 2], .012)
		if _id != "kest":
			_patch([p + a * 1.21, p + a * 1.26, p + b * 1.26, p + b * 1.21], _style[3], .014)
		match _id:
			"alden":
				_tile(p + mid * .72, mid, .48, .07, _style[2], .015)
				_tile(p + mid * 1.04, mid, .091, .17, _style[3], .016)
			"rook":
				_patch([p + mid * .19, p + a * 1.04, p + b * 1.04], _style[2 if j % 2 else 1], .014)
				if j % 2 == 0:
					_leaf(p + mid * .53, mid, .53, .16, _style[3], .016)
			"mira":
				_leaf(p + mid * .51, mid.rotated(.41), .53, .19, _style[3 if j % 2 else 2], .015)
			"brin":
				if j % 2:
					_tile(p + a * .85, a, .33, .14, _style[3], .015)
					_tile(p + a * .93, a, .069, .069, _style[0], .016)
				_patch([p + a * .41, p + a * .68, p + b * .68, p + b * .41], _style[2], .016)
			"oren":
				_leaf(p + mid * .68, mid, .46 if j % 2 == 0 else .31, .12, _style[3], .015)
			"sol":
				var r := 1.15 if j % 4 == 0 else (.83 if j % 2 == 0 else .57)
				_patch(
					[p + mid * .12, p + a * .42, p + mid * r, p + b * .42],
					_style[3 if j % 2 == 0 else 1],
					.015
				)
			"vara":
				var phase := j * TAU / n
				_patch(
					[
						p + a * .79,
						p + b * .79,
						p + Vector2(.28, -.12) + b * .61,
						p + Vector2(.28, -.12) + a * .61
					],
					_style[2],
					.015
				)
				if phase < 1.4:
					_leaf(p + Vector2(.28, -.12) + a * .23, a, .17, .061, _style[3], .016)
		if _id not in ["vara", "kest", "fenn", "rook"]:
			_patch([p, p + a * .225, p + b * .225], _style[3] if _id == "brin" else _style[2], .016)
	if _id == "kest":
		var shaft := Vector2.from_angle(-.81)
		_tile(p, shaft, 1.09, .043, _style[3], .015)
		for i in 6:
			for side in [-1., 1.]:
				var offset: Vector2 = shaft * (.24 * i - .64) + shaft.orthogonal() * side * .165
				_leaf(p + offset, shaft.rotated(-side * .69), .24, .086, _style[2 + i % 2], .015)
	if _id == "fenn":
		for i in 32:
			var u := Vector2.from_angle(i * .35)
			var v := Vector2.from_angle((i + 1) * .35)
			var r := .11 + i * .029
			_patch(
				[p + u * r, p + u * (r + .146), p + v * (r + .175), p + v * (r + .029)],
				_style[3 if i % 4 else 2],
				.015
			)
	for i in index + 1:
		_tile(
			p + Vector2((i - index * .5) * .167, 1.37), Vector2.RIGHT, .046, .042, _style[3], .017
		)


func _verge(
	region: Node3D, rooms: Array, houses: Array[Vector2], path: Curve2D, stop: Vector2
) -> void:
	var distance := path.get_closest_offset(stop)
	var along := path.sample_baked(distance - .8).direction_to(path.sample_baked(distance + .8))
	for side in [-1., 1.]:
		var n := along.orthogonal() * float(side)
		for i in 9:
			var q := stop + n * (3.74 + i * .26)
			if region.distance_to_floor(q, rooms) < .43:
				continue
			if houses.any(func(h: Vector2): return h.distance_squared_to(q) < 10.):
				break
			houses.append(q)
			region.place(_id + "Post", q.x, q.y, 1.16, atan2(-n.x, -n.y))
			for j in range(-3, 4):
				if j == 0:
					continue
				var plant := q + along * j * .419
				region.place(region.VERGE[_id], plant.x, plant.y, .87, rng.randf() * TAU, -.061)
			region.lamp(q.x, q.y, Color(region.BIOMES[_id][2]), 1.43, 1.54)
			break


func _tile(p: Vector2, dir: Vector2, w: float, h: float, c: String, bias := 0.) -> void:
	var across := dir * w
	var down := -dir.orthogonal() * h
	_patch([p - across - down, p + across - down, p + across + down, p - across + down], c, bias)


func _leaf(p: Vector2, dir: Vector2, w: float, h: float, c: String, bias := 0.) -> void:
	var across := dir * w
	var down := -dir.orthogonal() * h
	_patch([p - across, p - down, p + across, p + down], c, bias)


func _patch(poly: Array, c: String, bias: float) -> void:
	if _seams.is_empty():
		_on_grade(PackedVector2Array(poly), c, bias)
		return
	var pieces: Array[PackedVector2Array] = [PackedVector2Array(poly)]
	for seam in _seams:
		var trimmed: Array[PackedVector2Array] = []
		for piece in pieces:
			trimmed.append_array(Geometry2D.clip_polygons(piece, seam))
		pieces = trimmed
	for piece in pieces:
		var faces := Geometry2D.triangulate_polygon(piece)
		for i in range(0, faces.size(), 3):
			var triangle := PackedVector2Array([piece[faces[i]], piece[faces[i + 1]], piece[faces[i + 2]]])
			_on_grade(triangle, c, bias)


func _on_grade(clip: PackedVector2Array, c: String, bias: float) -> void:
	# Corners on opposite sides of a break cannot share a flat triangle.
	for limit: float in [_grade.offset, _grade.offset + _grade.rise]:
		var low := PackedVector2Array()
		var high := PackedVector2Array()
		var prev := clip[-1]
		var last: float = (prev - _grade.center).dot(_grade.gradient) - limit
		for cur in clip:
			var d: float = (cur - _grade.center).dot(_grade.gradient) - limit
			if (last > 0 and d < 0) or (last < 0 and d > 0):
				var cut := prev.lerp(cur, last / (last - d))
				low.append(cut)
				high.append(cut)
			if d <= 0:
				low.append(cur)
			if d >= 0:
				high.append(cur)
			prev = cur
			last = d
		_emit(low, c, bias)
		if high.size() < 3:
			return
		clip = high
	_emit(clip, c, bias)


func _emit(poly: PackedVector2Array, c: String, bias: float) -> void:
	if poly.size() < 3:
		return
	var verts := PackedVector3Array()
	for p in poly:
		verts.append(Vector3(p.x, _grade.height(p) - .011 + _layer + bias, p.y))
	var first := _paint.size()
	for j in range(2, verts.size()):
		quad(verts[0], verts[j - 1], verts[j], verts[0], c)
	if _firebrick:
		var tint := _paint[first]
		if c == Kiln.BRASS:
			tint.a = .25
		elif c == Kiln.IRON:
			tint.a = .5
		elif c in Kiln.HEARTH:
			tint.a = .75
		for i in range(first, _paint.size()):
			_paint[i] = tint
