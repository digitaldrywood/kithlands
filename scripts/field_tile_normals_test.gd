extends SceneTree

const LAND := preload("res://wilderness.gd")
const FLOORS := preload("res://homeland_terrain.gd")


func _initialize() -> void:
	call_deferred("run")


func _pool_matches(tile: LAND.TerrainTile, band: int) -> bool:
	var floor_data := tile.ground.surface_get_arrays(0)
	var bed: PackedVector3Array = floor_data[Mesh.ARRAY_VERTEX]
	var triangles: PackedInt32Array = floor_data[Mesh.ARRAY_INDEX]
	if band == 2 or tile.ground.get_aabb().position.y > LAND.WATER_LEVEL + FLOORS.SHORE_MARGIN:
		return tile.pool == null
	if not tile.pool:
		return false
	var pool := tile.pool.surface_get_arrays(0)
	var points: PackedVector3Array = pool[Mesh.ARRAY_VERTEX]
	var shore: PackedVector2Array = pool[Mesh.ARRAY_TEX_UV]
	var kept: PackedInt32Array = pool[Mesh.ARRAY_INDEX]
	if points.size() != bed.size() or shore.size() != bed.size():
		return false
	for i in points.size():
		if points[i] != Vector3(bed[i].x, LAND.WATER_LEVEL, bed[i].z):
			return false
		if absf(FLOORS.LEVEL - shore[i].y - (LAND.WATER_LEVEL - bed[i].y)) > .00001:
			return false
	var cursor := 0
	for i in range(0, triangles.size(), 3):
		var lowest := minf(bed[triangles[i]].y, minf(bed[triangles[i + 1]].y, bed[triangles[i + 2]].y))
		if lowest > LAND.WATER_LEVEL + FLOORS.SHORE_MARGIN:
			continue
		for j in 3:
			if cursor >= kept.size() or triangles[i + j] != kept[cursor]:
				return false
			cursor += 1
	return cursor == kept.size()


func _tracks(land: Node3D, family: int, centers: Array) -> bool:
	root.add_child(land)
	var key := "frontier" if family == 1 else "wilderness"
	land.setup({key: {"x": 0, "z": 0, "w": 200, "d": 1200}, "areas": []}, null)
	if land._ground_family() != family:
		return false
	var samples := 0
	var hot_edges := 0
	var dry_edges := 0
	var transitions := 0
	var last := -1.
	var edge := {}
	var size := LAND.TILE
	for z in range(centers.front() - size, centers.back() + size, size):
		var nearby: Array[Rect2] = [Rect2(-5., -200., 10., 800.), Rect2(6., z - 8., 16., 16.), Rect2(6., z + 12., 16., 16.)]
		var band: int = land._district(z + size / 2)
		var tile: LAND.TerrainTile = land._terrain_mesh(Vector2(0., z), nearby, band)
		if not _pool_matches(tile, band):
			push_error("Invalid waterline at %s %d" % [key, z])
			return false
		var arrays := tile.ground.surface_get_arrays(0)
		var tracks: PackedVector2Array = arrays[Mesh.ARRAY_TEX_UV]
		var colors: PackedColorArray = arrays[Mesh.ARRAY_COLOR]
		if (band == 2) != (tile.heat.size() == tracks.size()):
			return false
		land._terrain_cache[Vector2(0., z)] = tile
		var districts: PackedVector2Array = arrays[Mesh.ARRAY_TEX_UV2]
		if tracks.size() != (size + 1) ** 2 or tracks.size() != districts.size():
			return false
		for j in size + 1:
			var start := j * (size + 1)
			var district := districts[start].x
			if district < last or district - last > .18 and last >= 0.:
				return false
			if z + j in centers and not is_equal_approx(district, centers.find(z + j)):
				return false
			if district > last:
				transitions += 1
			last = district
			if tracks[start] != Vector2.ZERO or tracks[start + 1].x != 1. or districts[start].y != 1.:
				return false
			for i in size + 1:
				var index := start + i
				var height: float = arrays[Mesh.ARRAY_VERTEX][index].y
				var warmth := 1. - colors[index].a
				var pair := [tracks[index], districts[index], height, warmth]
				if band != 2 and warmth > 0.:
					return false
				if band == 2 and i > 0 and i < size and j > 0 and j < size:
					var lowest := height
					for offset in [-1, 1, -size - 1, size + 1]:
						lowest = minf(lowest, arrays[Mesh.ARRAY_VERTEX][index + offset].y)
					if lowest >= LAND.WATER_LEVEL:
						dry_edges += 1
						if warmth > 0.:
							return false
					elif height >= LAND.WATER_LEVEL and lowest < LAND.WATER_LEVEL - .26:
						hot_edges += 1
						var rock := Transform3D(Basis.IDENTITY, Vector3(i, -.28, z + j))
						var heat: PackedFloat32Array = land._bank_heat([rock, Transform3D(Basis.IDENTITY, Vector3(0., 0., z + j))])
						if warmth < .99 or heat.size() != 2 or heat[0] < .99 or heat[1] > 0.:
							return false
				if j == 0 and edge.has(i):
					if pair != edge[i]:
						return false
					samples += 1
				if j == size:
					edge[i] = pair
		if districts[14].y != 0. or tracks[14].x != 0. or tracks[10 * (size + 1) + 6].y <= 0.:
			return false
	print(key, " molten edges ", hot_edges, ", dry ", dry_edges)
	print(key, " matched track and shore seams ", samples, ", blend steps ", transitions)
	land.free()
	return samples > 0 and transitions > centers.size() and hot_edges > 0 and dry_edges > 0


func run() -> void:
	if not _tracks(preload("res://frontier.gd").new(), 1, [-120, -40, 40, 120]) or not _tracks(LAND.new(), 2, [160, 240, 320, 400, 480]):
		push_error("Invalid streamed ground attributes")
		quit(1)
		return
	var land := LAND.new()
	root.add_child(land)
	land.setup({"wilderness": {"x": 0, "z": 381, "w": 218, "d": 530}, "areas": []}, null)
	land.materials = {"Reef": null, "Ground": null, "Pool": null, "Lava": null}
	var nearby: Array[Rect2] = [Rect2(-16, 145, 15, 14)]
	var indices := PackedInt32Array()
	var heights := {}
	var seams := {}
	var elapsed := 0
	for i in 40:
		var tile := Node3D.new()
		var corner := Vector2((i & 1) - 1, ((i >> 1) & 1) - 1) * LAND.TILE + Vector2(0, 160)
		var start := Time.get_ticks_usec()
		land._ground(tile, corner, 0, nearby)
		elapsed += Time.get_ticks_usec() - start
		if i < 4:
			var arrays: Array = tile.get_child(0).mesh.surface_get_arrays(0)
			if indices.is_empty():
				indices = arrays[Mesh.ARRAY_INDEX]
			elif indices != arrays[Mesh.ARRAY_INDEX]:
				quit(1)
				return
			var points: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
			for k in points.size():
				var p := Vector2i(points[k].x, points[k].z)
				heights[p] = points[k].y
				if p.x == 0 or p.y == 160:
					if not seams.has(p):
						seams[p] = []
					seams[p].append(arrays[Mesh.ARRAY_NORMAL][k])
		tile.free()
	land.free()
	var samples := 0
	var worst := 0.
	var tilted := 0
	for p: Vector2i in seams:
		if absi(p.x) == LAND.TILE or absi(p.y - 160) == LAND.TILE:
			continue
		var dx: float = heights[p + Vector2i.LEFT] - heights[p + Vector2i.RIGHT]
		var dz: float = heights[p + Vector2i.UP] - heights[p + Vector2i.DOWN]
		var expected := Vector3(dx, 2., dz).normalized()
		if expected.y < .999:
			tilted += 1
		for normal: Vector3 in seams[p]:
			samples += 1
			worst = maxf(worst, normal.distance_to(expected))
	print("Sloped seam vertices %d, max normal error %.6f, mean %d us per tile" % [tilted, worst, elapsed / 40])
	quit(int(indices.size() != 6 * LAND.TILE * LAND.TILE or samples != 8 * LAND.TILE - 4 or tilted < 10 or worst > .0002))
