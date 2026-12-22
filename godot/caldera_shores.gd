extends "res://wild_carving.gd"
## Folded basalt, burned rootstocks and kiln-stone abutments. Fit the slopes
## directly on the submerged side of each shoulder. One surface per crossing.
const LAND := preload("res://homeland_terrain.gd")
const TALUS := ["342c37", "4b3b41", "60474b", "543e48", "80625a"]
const CLINKER := ["71342a", "582e30", "392833", "584045", "755345"]
const LAVA := -.244


static func build(region: Node3D, chapter: Dictionary, shore: PackedVector2Array) -> void:
	preload("res://caldera_plaza.gd").pave(region, chapter)
	var trail := new("cinderling")
	trail._ash_trail(region, chapter)
	var obstacles := PackedVector2Array()
	var groves := {}
	var sequence := RandomNumberGenerator.new()
	sequence.seed = "emberfruit-roots".hash()
	for key in region.batches:
		if key[0] in ["Basalt", "Caldera", "Cinder", "Kiln", "MotherTree"]:
			for placement: Transform3D in region.batches[key]:
				var at := Vector2(placement.origin.x, placement.origin.z)
				obstacles.append(at)
				if key[0] == "Kiln":
					new("kiln-sill")._kiln_sill(region, placement)
				elif key[0] == "Cinder":
					var local: Vector2 = at - chapter.center
					if LAND.height_at(local, shore) > LAVA - .11:
						var cell := Vector2i((local / 22.).floor())
						if not groves.has(cell):
							groves[cell] = new("grove")
							groves[cell].rng = sequence
						var clearance: float = region.distance_to_floor(at, chapter.rooms)
						groves[cell]._root_ball(local, placement, shore, clearance)
						if clearance > .8 and clearance < 5.5:
							var previous := sequence.state
							groves[cell]._graft(local, placement, shore, chapter)
							groves[cell]._understory(local, placement, shore, chapter)
							sequence.state = previous
	for grove in groves.values():
		grove._mount(region, chapter.center, "OrchardRoots")
	for room in chapter.rooms:
		if room.key.begins_with("path_"):
			var apron := new("kiln-" + room.key)
			apron._crossing(region, room.rect, chapter, shore, obstacles)
	# Stock remains are sparse, and never compete with the cart wrecks.
	for room in chapter.rooms:
		if room.key.begins_with("room_") or room.key == "refuge":
			var bank := new("orchard-" + room.key)
			if bank.rng.randf() < .66:
				bank._bank(region, room.rect, chapter, shore, obstacles)


func _kiln_sill(region: Node3D, kiln: Transform3D) -> void:
	var end := 2.98 / kiln.basis.z.length()
	var course := (end - 1.84) / 3.
	slab(Vector3(0., -.375, (end + 1.82) * .5), Vector3(1.91, .73, end - 1.82), "372932")
	for row in 3:
		var z := 1.84 + row * course
		var count := 5 if row != 1 else 6
		for column in count:
			var x := -.99 + column * 1.98 / count
			var pigment: String = CLINKER[rng.randi_range(0, CLINKER.size() - 1)]
			_firebrick(x + .006, z + .006, 1.98 / count - .012, course - .012, pigment)
	for i in _points.size():
		var p := _points[i]
		var along := clampf((p.z - 2.25) / (end - 2.25), 0., 1.)
		var edge := kiln * Vector3(p.x, 0., end)
		var rise: float = (region.footing.height(edge) - kiln.origin.y) / kiln.basis.y.length()
		_points[i].y += along * (rise - .03)
	for i in range(0, _points.size(), 4):
		var normal := (_points[i + 2] - _points[i]).cross(_points[i + 1] - _points[i]).normalized()
		for j in 4:
			_normals[i + j] = normal
	_vent_cage()
	var sill := MeshInstance3D.new()
	sill.name = "KilnSill"
	sill.mesh = finish()
	sill.transform = kiln
	sill.material_override = region.materials.LitSpan
	sill.visibility_range_end = 38.
	sill.visibility_range_end_margin = 4.
	region._scenery(sill)


func _vent_cage() -> void:
	var copper := "be7840"
	var iron := "493236"
	var collar := Y * 4.77
	beam(Y * 5.552, Y * 5.614, .225, copper, .195, 12)
	beam(collar, collar + Y * .124, .244, iron, .355, 12)
	beam(collar + Y * .099, collar + Y * .136, .371, "e68c42", .371, 12)
	for i in 12:
		var ray := X.rotated(Y, TAU * i / 12.)
		var next := X.rotated(Y, TAU * (i + 1) / 12.)
		var rim := Y * 5.245 + ray * .824
		beam(rim, Y * 5.245 + next * .824, .029, copper, .029, 5)
		beam(rim, Y * 5.576 + ray * .191, .022, "98603a", .014, 5)
	for i in 8:
		var ray := X.rotated(Y, TAU * i / 8.)
		var tangent := ray.cross(Y)
		var foot := collar + ray * .531
		beam(foot, foot + Y * .066, .091, copper, .066, 6)
		beam(foot + Y * .39, foot + Y * .479, .062, copper, .104, 6)
		for side: float in [-1., 1.]:
			var bend := foot + Y * .352 + tangent * (.079 * side)
			beam(foot + Y * .208, bend, .019, copper, .026, 5)
			beam(bend, foot + Y * .46 + tangent * (.194 * side), .026, copper, .019, 5)
		var stud := foot + ray * .154 - Y * .058
		var tip := stud + ray * .044
		for facet in 6:
			var a := stud + Y.rotated(ray, TAU * facet / 6.) * .047
			var b := stud + Y.rotated(ray, TAU * (facet + 1) / 6.) * .047
			quad(a, tip, b, a, "e2984a")


func _firebrick(x: float, z: float, width: float, depth: float, pigment: String) -> void:
	var corner := Vector3(x, .046, z)
	var u := X * width
	var v := Z * depth
	var rim := [corner, corner + u, corner + u + v, corner + v]
	var bevel := .017
	var face := [corner + (X + Z) * bevel, corner + u + (Z - X) * bevel,
		corner + u + v - (X + Z) * bevel, corner + v + (X - Z) * bevel]
	quad(face[0], face[1], face[2], face[3], pigment)
	for i in 4:
		var a: Vector3 = rim[i - 1] - Y * bevel
		var b: Vector3 = rim[i] - Y * bevel
		quad(a, b, face[i], face[i - 1], pigment)
		quad(a - Y * .06, b - Y * .06, b, a, "492e30")


func _ash_trail(region: Node3D, chapter: Dictionary) -> void:
	var ends := {}
	for site in chapter.get("evidence", []):
		if site.id in ["origin_rook_0", "origin_rook_1"]:
			ends[site.id] = Vector2(site.x, site.z)
	if ends.size() != 2:
		return
	var jar: Vector2 = ends.origin_rook_0
	var den: Vector2 = ends.origin_rook_1
	var distance := den.y - jar.y
	var grade = region.footing.grade(Vector3(jar.x, 0., jar.y))
	var center := Vector3(0., grade.height(jar) + .032, -.66)
	var prior := center + X * 1.04
	for segment in 49:
		var angle := (segment + 1) * TAU / 48.
		var radial := X.rotated(Y, angle)
		var next := center + radial * (1.02 + .058 * sin(3. * angle) + .031 * cos(7. * angle))
		var width := .025 + .011 * sin(angle * 4.)
		var edge := (prior - center).normalized()
		quad(prior - edge * width, next - radial * width, next + radial * width, prior + edge * width, "e0bc8d")
		for corner in 4:
			_paint[-1 - corner].a = .43 + .17 * cos(angle * 5. + corner)
		prior = next
	var exit := jar.y
	for room in chapter.rooms:
		var lane: Rect2 = room.rect
		if room.key.begins_with("path_") and lane.has_point((jar + den) * .5) and lane.size.y > lane.size.x:
			exit = lane.get_center().y + ceilf((lane.size.y - 14.) / 3.) * 1.5
			break
	var steps := roundi((distance - 2.) / .53)
	for i in steps:
		var z := .73 + i * .53 + rng.randf_range(-.06, .06)
		var side := 1. if i % 2 else -1.
		var x := (den.x - jar.x) * smoothstep(0., 5.4, z) + .32 * sin(z * .87)
		var point := Vector2(x + side * .19, z)
		var world := point + jar
		var height: float = grade.height(world)
		height += .032 if world.y <= exit + .2 else .002
		var foot := Vector3(point.x, height, point.y)
		var yaw := side * .32 - .83 * (1. - smoothstep(2.8, 5.4, z)) + .23 * cos(z * .87)
		var forward := Z.rotated(Y, yaw)
		var ink := rng.randf_range(.63, .96) if i % 7 != 4 else .37
		_pad(foot, forward, .089, .075, ink)
		for digit in 4:
			var ray := forward.rotated(Y, (digit - 1.5) * .54)
			var reach := .11 if digit in [0, 3] else .15
			_pad(foot + ray * reach * .76, ray, .031, reach * .57, ink)
	_jar_contact(center)
	var prints := MeshInstance3D.new()
	prints.name = "CinderlingTracks"
	prints.mesh = finish()
	prints.position = Vector3(jar.x, 0., jar.y)
	prints.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var ash := StandardMaterial3D.new()
	ash.vertex_color_use_as_albedo = true
	ash.vertex_color_is_srgb = false
	ash.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
	ash.roughness = 1.
	prints.material_override = ash
	prints.visibility_range_end = 26.
	region._scenery(prints)


func _jar_contact(center: Vector3) -> void:
	const RADII := [.23, .34, .52, .78]
	const OPACITY := [.89, .83, .32, 0.]
	var previous := X
	for step in range(1, 25):
		var ray := X.rotated(Y, -TAU * step / 24.)
		for band in 3:
			var inner: float = RADII[band]
			var outer: float = RADII[band + 1]
			quad(center + previous * inner, center + previous * outer,
				center + ray * outer, center + ray * inner, "190e18")
			_paint[-4].a = OPACITY[band]
			_paint[-3].a = OPACITY[band + 1]
			_paint[-2].a = OPACITY[band + 1]
			_paint[-1].a = OPACITY[band]
		previous = ray


func _pad(at: Vector3, forward: Vector3, width: float, reach: float, strength: float) -> void:
	var right := Y.cross(forward)
	var previous := at + right * width
	for j in range(1, 8):
		var angle := TAU * j / 7.
		var edge := at + right * width * cos(angle) + forward * reach * sin(angle)
		quad(at, previous, edge, at, "ffdfb2")
		_paint[-3].a = strength
		_paint[-2].a = strength * .16
		_paint[-1].a = strength * .16
		previous = edge


func _root_ball(p: Vector2, placement: Transform3D, shore: PackedVector2Array, clearance: float) -> void:
	var basis := placement.basis
	var scale := basis.x.length()
	var reach := minf(clearance - .11, scale * 1.24)
	if reach < .64:
		return
	var base := Vector3(p.x, placement.origin.y, p.y)
	for i in 5:
		var angle := TAU * i / 5. + rng.randf_range(-.28, .28)
		var out := basis.x.normalized().rotated(Y, angle)
		var side := out.cross(Y)
		var length := reach * rng.randf_range(.82, 1.)
		var bend := rng.randf_range(-.24, .24) * length
		var start := base + basis * Vector3(-.065, rng.randf_range(.56, .84), .021) + out * scale * .13
		var left := start - side * .115 * scale
		var ridge := start + out * .137 * scale + Y * .049
		var right := start + side * .115 * scale
		for j in 4:
			var t := float(j + 1) / 4.
			var step := out * length * (.29 + .71 * t) + side * bend * sin(t * 5.1)
			var soil := LAND.height_at(p + Vector2(step.x, step.z), shore)
			var center := Vector3(p.x, maxf(soil, LAVA) - .052, p.y) + step
			var width := scale * lerpf(.175, .02, t)
			var a := center - side * width
			var b := center + Y * (width * 1.71) + side * (.31 * width)
			var c := center + side * width
			quad(left, a, b, ridge, "633726")
			quad(ridge, b, c, right, "452b28")
			if j == 1 and i % 2 == 0:
				crag(center - side * .11 - Y * .05, Vector3(.14, .21, .16) * scale, TALUS, 4)
			left = a
			ridge = b
			right = c


func _understory(p: Vector2, placement: Transform3D, shore: PackedVector2Array, chapter: Dictionary) -> void:
	var start := rng.randf_range(0., TAU)
	var reach := clampf(placement.basis.x.length(), .85, 1.35)
	for i in 6:
		var axis := Z.rotated(Y, start + i * 2.4)
		var site := p + Vector2(axis.x, axis.z) * reach * rng.randf_range(.71, 1.31)
		var soil := LAND.height_at(site, shore)
		if soil < LAVA + .08 or absf(soil - placement.origin.y) > .46:
			continue
		var size := rng.randf_range(.92, 1.17) * (1. if i < 3 else .68)
		var width := .65 * size
		var clear := true
		for room in chapter.rooms:
			if room.rect.grow(width).has_point(site + chapter.center):
				clear = false
				break
		if not clear:
			continue
		var base := Vector3(site.x, soil - .045, site.y)
		var warm := i % 3 == 0 or soil < LAVA + .13
		for j in 8:
			var length := size * rng.randf_range(.84, 1.)
			var out := axis.rotated(Y, j * 2.4 + rng.randf_range(-.2, .2))
			_frond(base, out, length, j / 7., warm)


func _frond(base: Vector3, out: Vector3, size: float, rank: float, warm: bool) -> void:
	var side := Y.cross(out)
	var span := size * lerpf(.55, .13, rank)
	var rise := size * lerpf(.36, .67, rank)
	var curl := size * rng.randf_range(-.15, .15)
	var root := base + out * (.047 * size)
	var palette := ["37212a", "883a28", "cf5021", "f08b27", "ffce52"] if warm else ["222530", "42442a", "838033", "b3a64a", "e7c66a"]
	var first := _points.size()
	for k in 5:
		var t := k * .25
		var arc := 1.68 - .68 * rank
		var spine := root + out * span * pow(t, 1.7) + side * curl * t * t + Y * rise * t * (2.2 - arc * t)
		var tangent := out * (span * 1.7 * pow(t, .7)) + side * curl * (2. * t) + Y * rise * (2.2 - 2. * arc * t)
		var normal := tangent.cross(side).normalized()
		var width := size * (.016 + .071 * sin(t * PI))
		var tone := paint(palette[k])
		for edge in range(-1, 2):
			if k == 4 and edge != 0:
				continue
			_points.append(spine + (side * edge - normal * .43 * absi(edge)) * width)
			_normals.append((normal + side * edge * .43).normalized())
			_paint.append(tone if edge == 0 else tone.lerp(paint("321928"), .39))
		if k == 0:
			continue
		var a := first + (k - 1) * 3
		if k == 4:
			_indices.append_array(PackedInt32Array([a, a+1, a+3, a+1, a+2, a+3]))
		else:
			for b in [a, a+1]:
				_indices.append_array(PackedInt32Array([b, b+1, b+4, b, b+4, b+3]))


func _graft(p: Vector2, placement: Transform3D, shore: PackedVector2Array, chapter: Dictionary) -> void:
	var basis := placement.basis
	var reach := clampf(basis.x.length() * 1.31, 1.19, 1.46)
	var start := Vector3(p.x, placement.origin.y, p.y) + basis * Vector3(-.14, 1.02, .084)
	for attempt in 9:
		var out := Z.rotated(Y, PI / 3. + 2.4 * attempt)
		var side := out.cross(Y)
		var site := p + Vector2(out.x, out.z) * reach
		var soil := LAND.height_at(site, shore)
		if soil < maxf(LAVA + .052, start.y - 1.45) or soil > start.y - .32:
			continue
		var clear := true
		var span := Rect2(p + chapter.center, site - p).abs().grow(.56)
		for room in chapter.rooms:
			if span.intersects(room.rect):
				clear = false
				break
		if not clear:
			continue
		var foot := Vector3(site.x, soil, site.y)
		var joint := foot + Y * rng.randf_range(1.05, 1.28)
		var elbow := start.lerp(joint, .52) + Y * .16 - side * .06
		beam(start, elbow, .073, "61352b", .052, 5)
		beam(elbow, joint, .054, "723d27", .029, 5)
		beam(foot - Y * .16, joint - Y * .05, .049, "ad6740", .036, 5)
		for s in [-1., 1.]:
			var tip: Vector3 = joint + side * s * .19 + Y * .12
			beam(joint - Y * .14, tip, .035, "b57549", .022, 4)
			beam(joint, tip, .032, "663523", .017, 4)
			_emberfruit(tip, side * s, .151)
		beam(joint - Y * .15, joint - Y * .08, .058, "ecaa51", -1., 6)
		_emberfruit(elbow, -side, .165)
		return


func _emberfruit(tip: Vector3, side: Vector3, r: float) -> void:
	var shoulder := tip - Y * .123 + side * .04
	beam(tip, shoulder, .015, "965629", .011, 4)
	var axis := side.cross(Y)
	var leaf := tip + side * .31 - Y * .096
	var mid := tip.lerp(leaf, .46) + Y * .067
	var left := tip.lerp(leaf, .48) + axis * .079
	var right := tip.lerp(leaf, .48) - axis * .079
	quad(tip, mid, left, tip, "ed8038")
	quad(left, mid, leaf, left, "ff9b48")
	quad(tip, right, mid, tip, "a73226")
	quad(mid, right, leaf, mid, "c34a27")
	var start := _points.size()
	var core := shoulder - Y * r * .68
	var rings := [Vector2(.65, .81), Vector2(1., .21), Vector2(.74, -.65)]
	var colors := ["ffc552", "ef6322", "a32321"]
	for row in rings.size():
		var ring: Vector2 = rings[row]
		for i in 8:
			var ray := side.rotated(Y, TAU * i / 8.)
			_points.append(core + (ray * ring.x + Y * ring.y) * r)
			_normals.append((ray * ring.x + Y * ring.y).normalized())
			_paint.append(paint(colors[row]).lerp(paint("ffc340"), .29 if i % 3 == 0 else 0.))
			if row:
				var a := start + row * 8 + i
				var b := start + row * 8 + (i + 1) % 8
				_indices.append_array(PackedInt32Array([a - 8, b - 8, b, a - 8, b, a]))
	for i in 8:
		var a := start + i
		var b := start + (i + 1) % 8
		quad(shoulder, _points[b], _points[a], shoulder, "cb6325")
		quad(_points[a + 16], _points[b + 16], core - Y * r * .85, _points[a + 16], "892125")


func _unobstructed(center: Vector2, obstacles: PackedVector2Array, clearance: float) -> bool:
	for item in obstacles:
		if item.distance_squared_to(center) < clearance * clearance:
			return false
	return true


func _bank(
	region: Node3D, rect: Rect2, chapter: Dictionary,
	shore: PackedVector2Array, obstacles: PackedVector2Array
) -> void:
	# One isolated, fire-split stock on an open bank. The apron also acts
	# as its root ball, half in the melt and half fused into the cliff.
	var mid := rect.get_center()
	var start := rng.randi_range(0, 7)
	for i in 8:
		var edge := (start + i) % 8
		var out := Vector2.RIGHT.rotated(PI * .5 * (edge >> 1))
		var tangent := out.orthogonal()
		var p := mid + out * 8.74 + tangent * (4.86 if edge % 2 else -4.86)
		if region.distance_to_floor(p, chapter.rooms) < 1.36 or not _unobstructed(p, obstacles, 1.95):
			continue
		if LAND.height_at(p - chapter.center, shore) > LAVA:
			continue
		var u := Vector3(tangent.x, 0., tangent.y)
		var v := Vector3(out.x, 0., out.y)
		var crown: float = region.footing.height(Vector3(mid.x, 0., mid.y))
		var foot := Y * LAVA
		crag(foot - v * .57 - Y * .31, Vector3(.9, .83 + crown * .8, .9), TALUS)
		crag(foot + u * .53 - Y * .31, Vector3(.62, .67, .62), CLINKER)
		_stock(foot, u, v)
		obstacles.append(p)
		_mount(region, p)
		break


func _crossing(
	region: Node3D, rect: Rect2, chapter: Dictionary,
	shore: PackedVector2Array, obstacles: PackedVector2Array
) -> void:
	var along := Vector2.RIGHT if rect.size.x > rect.size.y else Vector2.DOWN
	var mid := rect.get_center()
	var half := (maxf(rect.size.x, rect.size.y) - 14.) * .5
	var grade: RefCounted = region.footing.grade(Vector3(mid.x, 0., mid.y))
	var wreck := false
	for side: float in [-1., 1.]:
		var out := along.orthogonal() * side
		for sign_dir: float in [-1., 1.]:
			var face := along * sign_dir
			var joint := mid + face * (half - 1.12) + out * 3.21
			# A side path or a landing can cut through either approach.
			if region.distance_to_floor(joint, chapter.rooms) < .67:
				continue
			var level: float = grade.height(joint)
			var base := Vector3(joint.x - mid.x, level, joint.y - mid.y)
			_abutment(base)
			var outer := joint + out * 1.12 - face * .81
			if region.distance_to_floor(outer, chapter.rooms) < 1.07:
				continue
			if LAND.height_at(outer - chapter.center, shore) > LAVA:
				continue
			var foot := Vector3(outer.x - mid.x, LAVA, outer.y - mid.y)
			var u := Vector3(face.x, 0., face.y)
			var v := Vector3(out.x, 0., out.y)
			# Each ledge steps down towards the stream. Leave an unbroken
			# ribbon of visible lava between the shelves and the next bank.
			for k in 3:
				var p := foot - u * (.68 * k) - v * rng.randf_range(.13, .59)
				var width := rng.randf_range(.57, .75)
				var h := lerpf(.68 + level * .66, .26, k / 2.)
				var sample := mid + Vector2(p.x, p.z)
				if region.distance_to_floor(sample, chapter.rooms) < width + .08:
					continue
				crag(p - Y * .24, Vector3(width, h + .24, width), CLINKER, 6, .78)
				if k == 0:
					var chip := p + v * .63 + u * .16
					var gap := mid + Vector2(chip.x, chip.z)
					if region.distance_to_floor(gap, chapter.rooms) > .52:
						crag(chip - Y * .21, Vector3(.39, .54, .44), TALUS, 6, .64)
			if wreck or region.distance_to_floor(outer - face, chapter.rooms) < 1.21:
				continue
			if not _unobstructed(outer - face * .57, obstacles, 1.56):
				continue
			if rng.randf() < .45:
				_stock(foot - u * .57, u, v)
			else:
				_cart(foot - u * .57, u, v)
			obstacles.append(outer - face * .57)
			wreck = true
	# The bucket hoist is on the first clear section of the bridge.
	var passage := preload("res://homeland_passage.gd")
	var gate := passage.site(chapter.rooms)
	if gate != Transform2D.IDENTITY and rect.has_point(gate.origin):
		for side: float in [-1., 1.]:
			var site := gate.origin + gate.x * passage.HALF * side
			var plinth := Vector3(site.x - mid.x, grade.height(site), site.y - mid.y)
			crag(plinth - Y * .71, Vector3(.76, 1.16, .76), CLINKER, 8, .72)
			beam(plinth + Y * .39, plinth + Y * .54, .57, "965036", .49, 8)
			beam(plinth + Y * .54, plinth + Y * .59, .5, "de9453", .49, 8)
	_mount(region, mid)


func _mount(region: Node3D, mid: Vector2, label := "KilnApron") -> void:
	if _points.is_empty():
		return
	var model := MeshInstance3D.new()
	model.name = label
	model.position = Vector3(mid.x, 0., mid.y)
	model.mesh = finish()
	model.material_override = region.materials.Rock
	model.visibility_range_end = 25. if label == "OrchardRoots" else 32.
	model.visibility_range_end_margin = 2.
	region._scenery(model)


func _abutment(base: Vector3) -> void:
	# Heat-darkened courses below a pale, chamfered coping. The two
	# contrasting bands pick out the end of the rail in either direction.
	crag(base - Y * 1.62, Vector3(.55, 1.97, .55), TALUS, 7, .87)
	var yaw := rng.randf_range(-.035, .035)
	slab(base + Y * .27, Vector3(.8, .185, .8), "49323a", yaw)
	slab(base + Y * .39, Vector3(.81, .058, .81), "b36c42", yaw)
	slab(base + Y * .51, Vector3(.74, .19, .74), "624345", yaw)
	slab(base + Y * .64, Vector3(.81, .08, .81), "c2925d", yaw)
	crag(base + Y * .66, Vector3(.45, .17, .45), TALUS, 8, .67)


func _stock(p: Vector3, u: Vector3, v: Vector3) -> void:
	var bend := sin(p.x * 2.2 + p.z * .83 + u.z)
	var knee := p + Y * .94 - v * .12 + u * (.11 * bend)
	var fork := p + Y * (1.33 + bend * .22) + v * .09 - u * .17
	var elbow := fork - u * .33 + Y * .19 - v * .14
	beam(p - Y * .2, knee, .25, "34232c", .198, 8)
	beam(knee, fork, .202, "42282d", .141, 8)
	beam(knee + u * .19, fork + u * .13, .034, "ba502e", .008, 4)
	beam(fork, elbow, .145, "512d2e", .112)
	var tip := elbow + Y * .32 - u * .16
	beam(elbow, tip, .115, "432528", .07)
	beam(tip, tip + Y * .043, .068, "d0763c", .059)
	beam(tip - u * .04, tip - u * .095 + Y * .22, .033, "613632", .003)
	beam(elbow, elbow - u * .44 + v * .13, .071, "35212a", .018)
	var snag := fork + u * .37 + Y * .32 + v * .24
	beam(fork, snag, .134, "46292c", .087)
	beam(snag, snag + v * .27 + Y * .31, .092, "522a2d", .036)
	beam(snag, snag + u * .38 - Y * .04, .074, "732f24", .045)
	for i in 5:
		var dir := u.rotated(Y, TAU * i / 5. + .35 * bend)
		var collar := p + dir * .31 + Y * (.62 + .1 * sin(i * 3.8))
		var root := p + dir.rotated(Y, bend * .35) * .68 + Y * .26
		beam(knee, collar, .118, "4f3032", .11, 5)
		beam(collar, root, .11, "472428", .071, 5)
		beam(root, root + dir * .18 - Y * .37, .075, "291d24", .019, 5)


func _cart(p: Vector3, u: Vector3, v: Vector3) -> void:
	# A fractured fruit wagon wheel caught on its axle, canted towards
	# the heat. The lower spokes vanish into the clinkered foot.
	var hub := p + Y * .93 + v * .12
	var tilt := (Y + v * .46).normalized()
	var axle := tilt.cross(u)
	beam(hub - axle * .61, hub + axle * .21, .109, "58372f", .1)
	beam(hub - axle * .22, hub + axle * .22, .146, "845138")
	for edge: float in [-1., 1.]:
		beam(hub + axle * edge * .17, hub + axle * edge * .23, .16, "b98650")
		beam(hub + axle * edge * .23, hub + axle * edge * .28, .078, "35232b")
	for i in range(-2, 9):
		var a := hub + u.rotated(axle, i * PI / 7.) * .69
		var b := hub + u.rotated(axle, (i + 1) * PI / 7.) * .69
		beam(a, b, .071, "774135", .065, 5)
		beam(a + axle * .043, b + axle * .043, .024, "c07843", .022, 4)
		if i % 2 == 0:
			beam(hub, a, .044, "915335", .033, 5)
