extends "res://homeland_crosscuts.gd"
## Traffic and erosion on the district and outer paths. Start with the actual
## navigation strip centres, respecting gaps, junctions and flat interior
## floors. Break the surface at incline boundaries like the village paths.
var _clearings: Array[Vector2] = []


func weather_paths(region: Node3D, id: String, land: Dictionary) -> void:
	_id = id
	_style = HUES[id]
	_grade = region.footing.dressing
	for site in land.outposts + land.hollows:
		_clearings.append(Vector2(site.x, site.z))
	var last := Vector2.ZERO
	var path := Curve2D.new()
	var outer := false
	for room in land.rooms:
		var key: String = room.key
		if not key.begins_with("trail_"):
			continue
		var p: Vector2 = room.rect.get_center()
		var edge := key.begins_with("trail_hollow_")
		if outer != edge or p.distance_squared_to(last) > 28.:
			_wear(path, outer)
			path = Curve2D.new()
		if p != last:
			path.add_point(p)
		last = p
		outer = edge
	_wear(path, outer)
	if _points.is_empty():
		return
	var tracks := MeshInstance3D.new()
	tracks.name = "Tracks"
	tracks.mesh = finish()
	tracks.material_override = region.materials.Rock
	tracks.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	region._scenery(tracks)


func _wear(path: Curve2D, outer: bool):
	if path.point_count < 2:
		return
	path.bake_interval = .24
	for j in range(1, path.point_count - 1):
		var v: Vector2 = (path.get_point_position(j + 1) - path.get_point_position(j - 1)) * .16
		path.set_point_in(j, -v)
		path.set_point_out(j, v)
	var distance := path.get_baked_length()
	var stride := 1.06 if outer else .88
	var n := ceili(distance / stride)
	for i in n:
		var a := path.sample_baked(distance * i / n)
		var b := path.sample_baked(distance * (i + 1) / n)
		var p := a.lerp(b, .5)
		if a.distance_squared_to(b) < .22 or (absf(p.y) < 31.5 and (not outer or i < 8)):
			continue
		if _clearings.any(func(site: Vector2): return p.distance_squared_to(site) < 12.):
			continue
		var along := a.direction_to(b)
		var side := along.orthogonal()
		var d: float = i * stride
		var wave := sin(d * .66 + cos(d * .24))
		var drift := side * (wave * .19)
		_layer = .001 * (i % 3)
		var stain: String = _style[rng.randi_range(0, 2)]
		var fade := rng.randf()
		match _id:
			"alden":
				# Paired cart ruts and improvised boards across muddy patches.
				for s: float in [-1., 1.]:
					var c := s * .69
					if fade > .16:
						var u := _frame(path, distance * i / n)
						var v := _frame(path, distance * (i + 1) / n)
						_band(a, b, u, v, c, .096, "68462f")
						_band(a, b, u, v, c - .093, .027, "c39463", .002)
					if wave > .68:
						_tile(p + side * c, side.rotated(fade * .33), .557, .142, stain, .005)
			"rook":
				# Cracked cooling crust, brightest along the old flow line.
				var u := p + side * (.62 * wave)
				if fade > .24:
					var axis := along.rotated(.52 * sin(d))
					_tile(u, axis, .56, .28, "321f26")
					_leaf(u, axis, .55, .106, "ba4827", .003)
					_leaf(u, axis, .37, .043, "ffae44", .006)
					_chip(u + side * .48, .26, "5e3f3d")
				elif outer:
					_chip(u - side * .33, .41, "a14531")
			"mira":
				# Loose windrows of flower petals catch on the sunken stones.
				if fade > .36:
					_chip(p + drift, .49, "997954")
				for j in 5:
					var q := (
						p
						+ side * (wave * 1.1 + rng.randf_range(-.31, .31))
						+ along * rng.randf_range(-.4, .4)
					)
					_leaf(
						q,
						side.rotated(rng.randf() * PI),
						.177,
						.078,
						["e89283", "a94065", "ffdda6"][j % 3],
						.004
					)
			"brin":
				# Sleeper sockets. Copper rails survive on the working route.
				var intact := not outer or wave > .24
				_tile(p, side.rotated(.045 * wave), 1.17, .131, "473739")
				if intact:
					_tile(p, side, .98, .08, "83644d", .003)
				for s: float in [-.72, .72]:
					if intact and fade > .08:
						_band(
							a,
							b,
							_frame(path, distance * i / n),
							_frame(path, distance * (i + 1) / n),
							s,
							.069,
							"be8757",
							.005
						)
					else:
						_chip(p + side * s, .19, "746969", .004)
			"kest":
				# Staggered three-toed prints follow the roost's approach.
				if fade > .17:
					var s := 1. if i % 2 else -1.
					var foot := p + drift + side * s * .197
					_chip(foot, .164, "372f20")
					for j: int in [-1, 0, 1]:
						var toe := along.rotated(j * .57 + s * .21)
						_leaf(foot + toe * .27, toe, .255, .082, "433222", .002)
				if i % 5 == 0:
					_plume(p + side * 1.16, along.rotated(wave))
			"fenn":
				# Ripples gather around shell fragments in the tidal channel.
				for j in 3:
					var q := p + along * (j - 1) * .28 + drift
					var extent := .68 + .46 * sin(d + j * .38)
					_leaf(q, side.rotated(.37 * wave), extent, .053, "659592")
					_leaf(
						q + along * .09,
						side.rotated(.37 * wave),
						extent * .87,
						.045,
						"bcc7b2",
						.002
					)
				if fade > .59:
					_chip(p - side * 1.34, .17, "f1ddba")
			"vara":
				# Hoarfrost borders hairline fractures across the old ice.
				if fade > .48:
					var axis := side.rotated(wave * .53)
					for j: int in [-1, 0, 1]:
						var u := p + axis * (j * .67)
						var v := axis.rotated(j * wave * .4)
						_leaf(u, v, .62, .148, "ced9e4")
						_leaf(u, v, .57, .083, "41648a", .002)
						_leaf(u, v, .44, .033, "74b1cc", .004)
			"oren":
				# The broad roots split and twist back under the peat.
				if i % 3 == 1:
					var outward := side * (-1. if fade < .5 else 1.)
					var base := p + outward * 1.55
					for j in 3:
						var sprout := outward.rotated(wave * .56 + (j - 1) * .69)
						var elbow := base - sprout * rng.randf_range(.43, .8)
						var root := (
							elbow - sprout.rotated(sin(d + j) * .81) * rng.randf_range(.59, 1.26)
						)
						_bough(base, elbow, .161, .093)
						_bough(elbow, root, .097, .027)
						var stem := elbow.lerp(root, .59)
						_bough(stem, stem - outward.rotated(wave * .91) * .52, .048, .012)
					_chip(base, .247, "554331", .003)
			"sol":
				# Broken tesserae from a processional road at low tide.
				if wave > -.66:
					for s: float in [-1., 1.]:
						_tile(p + side * s * .91, along, .39, .118, "715844")
						_leaf(p + side * s * .91, along, .209, .096, "ccb07d", .003)
				if fade > .47:
					_tile(p, along.rotated(PI / 4.), .39, .39, "665955")
					_tile(p, along.rotated(PI / 4.), .291, .291, "769084", .003)
					_tile(p, along, .159, .159, "c5aa74", .006)
				else:
					_chip(p + drift, .29, stain)


func _bough(a: Vector2, b: Vector2, r: float, s: float):
	var axis := a.direction_to(b).orthogonal()
	_patch([a - axis * r, b - axis * s, b + axis * s, a + axis * r], "594032", .002)
	_patch(
		[a - axis * r * .54, b - axis * s * .54, b + axis * s * .27, a + axis * r * .27],
		"957043",
		.004
	)


func _chip(p: Vector2, r: float, c: String, bias := 0.) -> void:
	var ring := []
	for i in 6:
		ring.append(p + Vector2.from_angle(TAU * i / 6) * r * rng.randf_range(.58, 1.14))
	_patch(ring, c, bias)


func _plume(p: Vector2, u: Vector2):
	_leaf(p, u, .49, .117, "debc75", .003)
	_tile(p - u * .057, u, .53, .014, "ffeac3", .005)
	for j in range(-2, 3):
		_leaf(p + u * j * .131, u.rotated(.58), .18, .046, "886749", .004)
