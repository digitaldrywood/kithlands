extends SceneTree

const LAND := preload("res://wilderness.gd")


func _initialize() -> void:
	call_deferred("run")


func run() -> void:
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
