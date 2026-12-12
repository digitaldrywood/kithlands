extends RefCounted
## Shared walkable floor and waterline mesh for the current homeland.

const N := 93


# Match the diagonal of each pair of terrain triangles. Beyond the central
# metre grid, two longer intervals extend the hills to the horizon.
static func _cell(distance: float, inner := 44.) -> float:
	var d := absf(distance)
	if d <= inner:
		return distance
	var t := inner + (d - inner) / 10. if d <= inner + 10. else inner + 1. + (d - inner - 10.) / 26.
	return signf(distance) * minf(t, inner + 1.999)


static func height_at(offset: Vector2, shore: PackedVector2Array) -> float:
	var p := Vector2(_cell(offset.x), _cell(offset.y, 75.)) + Vector2(46., 77.)
	var i := floori(p.x) + floori(p.y) * N
	var d := p - p.floor()
	var low := shore[i].y
	var high := shore[i + N + 1].y
	if d.x > d.y:
		return low * (1. - d.x) + shore[i + 1].y * (d.x - d.y) + high * d.y
	return low * (1. - d.y) + shore[i + N].y * (d.y - d.x) + high * d.x


static func build(
	region: Node3D, id: String, chapter: Dictionary, water: bool
) -> PackedVector2Array:
	var focus: Vector2 = chapter.center
	var grade := preload("res://homeland_grade.gd").new(id, focus)
	var soil := Color(region.BIOMES[id][0]).srgb_to_linear()
	var road := Color(region.BIOMES[id][1]).srgb_to_linear()
	var mesh := ArrayMesh.new()
	var data := []
	data.resize(Mesh.ARRAY_MAX)
	var points := PackedVector3Array()
	var shore := PackedVector2Array()
	var verge := RandomNumberGenerator.new()
	verge.seed = id.hash() + 71
	var colors := PackedColorArray()
	var normals := PackedVector3Array()
	var triangles := PackedInt32Array()
	var upland: float = {"brin": 7.1, "vara": 5.4, "kest": 4.7, "fenn": 2.2, "mira": 3.6}.get(
		id, 0.
	)
	# Cull whole rows before rasterising the many small, angled trail segments.
	# Upland silhouettes extend 25 m beyond the walkable bank.
	for room in chapter.rooms:
		room.trail = room.key.get_slice("_", 0) in ["trail", "cut", "landing"]
	for j in 155:
		var z := _outer(j - 77, 75)
		var nearby: Array = []
		for room in chapter.rooms:
			var rect: Rect2 = room.rect
			if (
				absf(rect.get_center().y - focus.y - z)
				<= rect.size.y * .5 + (25. if upland > 0. else 7.)
			):
				nearby.append(room)
		for i in N:
			var p := focus + Vector2(_outer(i - 46), z)
			var bank := 100.0
			var built := false
			var path := 100.0
			var wave := sin(p.x * 0.59) * cos(p.y * 0.54)
			for room in nearby:
				var rect: Rect2 = room.rect
				var offset := (p - rect.get_center()).abs()
				var edges := offset - rect.size / 2
				if room.trail:
					bank = minf(bank, maxf(edges.x, edges.y))
					path = minf(path, offset.length() * .68)
					continue
				if room.key in ["hall", "door", "shop", "porch", "gallery", "steps"]:
					built = built or maxf(edges.x, edges.y) < 1.07
				elif rect.size.x == rect.size.y:
					var extent := Vector2(6.1, 3.8) if id == "alden" else Vector2(3.12, 3.12)
					built = built or (offset.x <= extent.x and offset.y <= extent.y)
					if room.key == "refuge":
						built = (
							built or (p - rect.get_center() - Vector2(-5, 2)).length_squared() < 2.2
						)
				elif id in ["alden", "brin", "oren", "rook", "sol", "vara"]:
					# Decks and masonry sit on the route. Keep verge plants off the walking surface.
					built = built or maxf(edges.x, edges.y) < 0.49
				bank = minf(bank, maxf(edges.x, edges.y))
				if rect.size.x == rect.size.y:
					path = minf(path, offset.length() * 0.72)
				elif rect.size.x > rect.size.y:
					path = minf(path, maxf(edges.x, offset.y))
				else:
					path = minf(path, maxf(edges.y, offset.x))
			var rise := grade.height(p)
			var h := rise - 0.018
			if water:
				h -= clampf(bank - 0.46 + wave * 0.32, 0, 1) * (0.66 + rise)
			elif bank > 8.:
				# Grade only the distant wilderness. Every lane, room and
				# building keeps the same server-authoritative level floor.
				var ridge := (
					.61 + .19 * sin(p.x * .19 + p.y * .28) + .16 * cos(p.y * .31 - p.x * .09)
				)
				h += upland * smoothstep(8., 25., bank) * (ridge + wave * .065)
			var mix := clampf(2.24 - path + wave * 0.51 + region.rng.randf_range(-0.42, 0.42), 0, 1)
			var tint := soil.lerp(road, mix)
			var value := clampf(
				(
					0.86
					+ wave * 0.34
					+ region.rng.randf_range(-0.18, 0.18)
					- clampf(bank * 0.1, 0, 0.4)
				),
				0.34,
				1.38
			)
			colors.append(Color(tint.r * value, tint.g * value, tint.b * value))
			# Shared bank height on both surfaces keeps foam and wet soil in register.
			shore.append(Vector2(mix, h))
			# Cluster rosettes and small stones along the edge of the route.
			if (
				not built
				and path >= 1.98
				and bank > -4.8
				and bank < 0.1
				and verge.randf() < 0.34 + wave * 0.2
			):
				var tuft_size := verge.randf_range(0.51, 1.08)
				var heading := verge.randf() * TAU
				var patch := p + Vector2.from_angle(heading) * .18
				region.place(region.VERGE[id], patch.x, patch.y, tuft_size, heading, h)
				if id in ["mira", "alden", "oren", "kest"] and bank < -1.4:
					# Low runners beneath the flowering stalks. Reuse the
					# batched Tuft mesh and keep the lanes clear of tall grass.
					var runner := p + Vector2.from_angle(heading + 1.74) * .38
					region.place("Tuft", runner.x, runner.y, tuft_size * .68, heading + .83, h)
				if verge.randf() < 0.63:
					var tip := patch + Vector2.from_angle(heading) * 0.43
					region.place(region.VERGE[id], tip.x, tip.y, tuft_size * 0.72, heading + 2.4, h)
			points.append(Vector3(p.x, h, p.y))
			normals.append(Vector3.UP)
			if i > 0 and j > 0:
				var n := j * N + i
				triangles.append_array(PackedInt32Array([n - N - 1, n - N, n, n - N - 1, n, n - 1]))
	for row in range(1, 154):
		var span_z := _outer(row - 76, 75) - _outer(row - 78, 75)
		for col in range(1, N - 1):
			var k := row * N + col
			var span_x := _outer(col - 45) - _outer(col - 47)
			normals[k] = (
				Vector3(
					(shore[k - 1].y - shore[k + 1].y) / span_x,
					1.,
					(shore[k - N].y - shore[k + N].y) / span_z
				)
				. normalized()
			)
	data[Mesh.ARRAY_TEX_UV] = shore
	data[Mesh.ARRAY_VERTEX] = points
	data[Mesh.ARRAY_INDEX] = triangles
	data[Mesh.ARRAY_NORMAL] = normals
	data[Mesh.ARRAY_COLOR] = colors
	mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
	var land := MeshInstance3D.new()
	land.mesh = mesh
	land.material_override = region.materials[id]
	land.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	region._scenery(land)
	if water:
		var lake := MeshInstance3D.new()
		var surface := ArrayMesh.new()
		for index in points.size():
			points[index].y = -0.244
		data[Mesh.ARRAY_VERTEX] = points
		normals.fill(Vector3.UP)
		data[Mesh.ARRAY_NORMAL] = normals
		data[Mesh.ARRAY_COLOR] = null
		surface.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, data)
		lake.mesh = surface
		lake.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		lake.material_override = region.materials.Lava if id == "rook" else region.materials.Pool
		region._scenery(lake)

	# Break up long views from the perimeter houses. Use only the
	# active biome's meshes and avoid shifting the settlement RNG.
	var fringe := RandomNumberGenerator.new()
	fringe.seed = id.hash() + 217
	for side in 4:
		for i in 24:
			var p := (
				focus
				+ (
					Vector2(
						fringe.randf_range(-2., 2.) + float(i) * 4. - 46.,
						fringe.randf_range(48.6, 52.2) + (31.0 if side % 2 == 0 else 0.)
					)
					. rotated(side * PI / 2.)
				)
			)
			var tree: String = region.BIOMES[id][5]
			region.place(
				tree,
				p.x,
				p.y,
				fringe.randf_range(.82, 1.81),
				fringe.randf() * TAU,
				-.62 if water else height_at(p - focus, shore) - .048
			)
	return shore


static func _outer(axis: int, inner := 44) -> float:
	if absi(axis) == inner + 2:
		return signi(axis) * (inner + 36.)
	if absi(axis) == inner + 1:
		return signi(axis) * (inner + 10.)
	return float(axis)
