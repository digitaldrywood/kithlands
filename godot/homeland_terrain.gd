extends RefCounted
## Shared walkable floor and waterline mesh for the current homeland.


static func build(region: Node3D, id: String, chapter: Dictionary, water: bool) -> void:
	var focus: Vector2 = chapter.center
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
	const N := 93
	for j in N:
		for i in N:
			# The walkable floors end by 43 m. Spend the last two rings on
			# distant ground, including behind high-angle corner approaches.
			var p := focus + Vector2(_outer(i - 46), _outer(j - 46))
			var bank := 100.0
			var built := false
			var path := 100.0
			var wave := sin(p.x * 0.59) * cos(p.y * 0.54)
			for room in chapter.rooms:
				var rect: Rect2 = room.rect
				var offset := (p - rect.get_center()).abs()
				var edges := offset - rect.size / 2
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
			var h := -0.018
			if water:
				h -= clampf(bank - 0.46 + wave * 0.32, 0, 1) * 0.66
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
				region.place(region.VERGE[id], patch.x, patch.y, tuft_size, heading)
				if verge.randf() < 0.63:
					var tip := patch + Vector2.from_angle(heading) * 0.43
					region.place(region.VERGE[id], tip.x, tip.y, tuft_size * 0.72, heading + 2.4)
			points.append(Vector3(p.x, h, p.y))
			normals.append(Vector3.UP)
			if i > 0 and j > 0:
				var n := j * N + i
				triangles.append_array(PackedInt32Array([n - N - 1, n - N, n, n - N - 1, n, n - 1]))
	if water:
		for row in range(1, N - 1):
			for col in range(1, N - 1):
				var k := row * N + col
				normals[k] = (
					Vector3(
						points[k - 1].y - points[k + 1].y, 2., points[k - N].y - points[k + N].y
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
						fringe.randf_range(48.6, 52.2)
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
				-.62 if water else -.06
			)


static func _outer(axis: int) -> float:
	if absi(axis) == 46:
		return signi(axis) * 80.
	if absi(axis) == 45:
		return signi(axis) * 54.
	return float(axis)
