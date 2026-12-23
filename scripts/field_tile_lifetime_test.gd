extends SceneTree
## Run on an imported game with --script scripts/field_tile_lifetime_test.gd -- /path/to/init.json.
var failed := false


class TestSky extends Node3D:
	var noise := NoiseTexture2D.new()
	var surfaces: Array[ShaderMaterial] = []
	var current := 0


func _initialize() -> void:
	_run.call_deferred()


func _run() -> void:
	var args := OS.get_cmdline_user_args()
	if args.is_empty():
		push_error("Supply a field init frame")
		quit(1)
		return
	var frame: Dictionary = JSON.parse_string(FileAccess.get_file_as_string(args[0]))
	for site in frame.world.sites:
		site.resource = site.kind in ["plant", "gather", "fish", "mine", "herbs"]
	var sky := TestSky.new()
	root.add_child(sky)
	var frontier := preload("res://frontier.gd").new()
	var roads := preload("res://wilderness.gd").new()
	for land in [frontier, roads]:
		root.add_child(land)
		land.setup(frame.world, sky)
	await _visit(frontier, Vector3(480, 0, -120))
	await _visit(roads, Vector3(0, 0, 271))
	roads.follow(Vector3(0, 0, 419))
	if roads._sunwash:
		push_error("Delta loaded before its first visible tile")
		failed = true
	roads.follow(Vector3(0, 0, 420))
	if not roads._sunwash:
		push_error("Delta gateway missing on the meltwater road")
		failed = true
	await _check_galleries(roads, frame.world.areas)
	_check_reflections(roads)
	if OS.has_environment("STUDIO_OUT"):
		await _water_views(roads, OS.get_environment("STUDIO_OUT"))
	for z in range(440, 601, roads.TILE):
		roads.follow(Vector3(0, 0, z))
		await process_frame
	if roads._terrain_cache.size() > roads.TERRAIN_CACHE_LIMIT:
		push_error("Terrain cache exceeded its limit")
		failed = true
	_check_bank_colors(frontier, Vector3(520., 0., 40.))
	_check_bank_colors(roads, Vector3(43., 0., 320.))
	frontier.free()
	roads.free()
	sky.free()
	quit(int(failed))


func _check_bank_colors(land, point: Vector3) -> void:
	land.follow(point)
	var banks := 0
	for tile in land._tiles.values():
		for batch in tile.find_children("*", "MultiMeshInstance3D", true, false):
			if batch.material_override not in [land.materials.BankSlate, land.materials.BankBasalt]:
				continue
			var mesh: MultiMesh = batch.multimesh
			banks += 1
			if not mesh.use_colors or not mesh.use_custom_data:
				push_error("Missing bank color or heat channel")
				failed = true
				continue
			if DisplayServer.get_name() == "headless":
				continue
			for i in mesh.instance_count:
				if mesh.get_instance_color(i) != Color.WHITE:
					push_error("Bank material lost its stone color")
					failed = true
					break
	if not banks:
		push_error("Missing molten banks at " + str(point))
		failed = true
	print("Volcanic bank batches ", banks, " at ", point)


func _check_galleries(roads: Node3D, areas: Array) -> void:
	for area in areas:
		if not area.id.ends_with("_adit"):
			continue
		var pose: Transform3D = roads._passages.gallery_pose(area)
		var key: String = area.id.replace("_adit", "_gallery")
		for point in [Vector3.ZERO, Vector3(9., 0., 0.), Vector3(24., 0., 0.), Vector3(24., 0., -15.), Vector3.ZERO]:
			var at: Vector3 = pose * point
			roads.follow(at)
			await process_frame
			var rooms := roads.find_children(key, "MeshInstance3D", true, false)
			if rooms.size() != 1 or rooms[0].get_child_count() != 1:
				push_error("Gallery or ceiling missing at " + str(at))
				failed = true
			if roads.sheltered(at) != (point.x > 0.):
				push_error("Incorrect weather shelter at " + str(at))
				failed = true
			if point.x == 0.:
				continue
			var cell := Vector2i((Vector2(at.x, at.z) / roads.TILE).floor())
			var tile: MeshInstance3D = roads._tiles[cell].get_child(0)
			var zones: PackedVector2Array = tile.mesh.surface_get_arrays(0)[Mesh.ARRAY_TEX_UV2]
			var index: int = posmod(roundi(at.x), roads.TILE) + posmod(roundi(at.z), roads.TILE) * (roads.TILE + 1)
			if zones[index].y > -.95:
				push_error("Missing floor at " + str(at))
				failed = true
		roads.follow(Vector3.ZERO)
		await process_frame
		if roads.find_child(key, true, false):
			push_error("Retained gallery " + key)
			failed = true


func _water_views(roads: Node3D, out: String) -> void:
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.fov = 40.
	camera.make_current()
	var sun := DirectionalLight3D.new()
	root.add_child(sun)
	sun.rotation = Vector3(-.91, -.48, 0.)
	for location in [Vector3(36., 0., 151.3), Vector3(23., 0., 476.)]:
		var area := "brine" if location.z < 200. else "delta"
		roads.follow(location)
		camera.global_position = location + Vector3(-1.3, 1.87, -7.)
		camera.look_at(location + Vector3(0., .14, 0.))
		for reflected in [false, true]:
			roads.materials.Pool.set_shader_parameter("pier_field", reflected)
			await RenderingServer.frame_post_draw
			await RenderingServer.frame_post_draw
			var file := out.path_join("%s-%d.png" % [area, int(reflected)])
			if root.get_texture().get_image().save_png(file) != OK:
				push_error("Capture failed " + file)
				failed = true
	sun.free()
	camera.free()


func _check_reflections(roads: Node3D) -> void:
	var pool: ShaderMaterial = roads.materials.Pool
	var area: Vector4 = pool.get_shader_parameter("bed_area")
	var texture: Texture2D = pool.get_shader_parameter("canopy_or_bed")
	var field := texture.get_image()
	var origin := Vector2(area.x, area.y)
	var positions := PackedVector2Array()
	var chapel: Vector2 = roads._passages.ANCHORS.chapel
	for i in 4:
		positions.append(chapel + Vector2(3.06 * (i - 1.5), 0.))
	for item in roads._world.sunwash.decor:
		if item[0] == "SunArch":
			var pose := Transform3D(Basis(Vector3.UP, item[4]), Vector3(item[1], item[5], item[2]))
			for x in [-2.4, 2.4]:
				var pillar: Vector3 = pose * Vector3(x * item[3], 0., 0.)
				positions.append(Vector2(pillar.x, pillar.z))
	for center in positions:
		var cell := Vector2i(center - origin)
		var pixel := field.get_pixelv(cell)
		var decoded := origin + Vector2(cell) + Vector2(.5, .5) + 4. * Vector2(pixel.r - .5, pixel.g - .5)
		if decoded.distance_to(center) > .025 or pixel.a * 8. < 1.4 or pixel.b < .4:
			push_error("Water column missed the footing at " + str(center))
			failed = true
	if positions.size() <= 4 or field.get_pixel(0, 0).a > 0. or not pool.get_shader_parameter("pier_field"):
		push_error("Incomplete pier map")
		failed = true
	print("Verified ", positions.size(), " reflected supports in ", field.get_data_size(), " bytes")


func _check_rim(land) -> bool:
	if land._outskirts.size() != 16:
		return false
	for cell: Vector2i in land._outskirts:
		var tile: Node3D = land._outskirts[cell]
		var corner: Vector2 = Vector2(cell) * land.TILE
		var cached = land._terrain_cache[corner]
		var lava: bool = land._district(corner.y + land.TILE / 2) == 2
		if tile.get_child_count() != (2 if lava or cached.pool else 1):
			return false
		if tile.get_child(0).mesh != cached.ground:
			return false
		if lava and not tile.get_child(1).mesh is PlaneMesh:
			return false
		if cached.pool and tile.get_child(1).mesh != cached.pool:
			return false
	return true


func _visit(land, point: Vector3) -> void:
	land.follow(point)
	var old: Array = land._tiles.values()
	var surface: Mesh = old[0].get_child(0).mesh
	var rim: Array = land._outskirts.values()
	if not _check_rim(land):
		push_error("Missing distant ground or duplicate dressing at " + str(point))
		failed = true
	var count: int = land.find_children("*", "", true, false).size()
	if not land.visible or old.size() != 9:
		push_error("Missing initial terrain ring at " + str(point))
		failed = true
	land.follow(Vector3.ZERO)
	await process_frame
	var released: int = count - land.find_children("*", "", true, false).size()
	print(point, " descendants released: ", released)
	if land.visible or not land._tiles.is_empty() or not land._outskirts.is_empty() or old.any(is_instance_valid) or rim.any(is_instance_valid):
		push_error("Retained hidden tiles at " + str(point))
		failed = true
	var start := Time.get_ticks_usec()
	land.follow(point)
	print(point, " tiles on return: ", land._tiles.size(), ", us: ", Time.get_ticks_usec() - start)
	var restored: int = land.find_children("*", "", true, false).size()
	if land._tiles.values()[0].get_child(0).mesh != surface:
		push_error("Rebuilt cached terrain on return at " + str(point))
		failed = true
	if not land.visible or land._tiles.size() != 9 or count != restored:
		push_error("Terrain or fixed landmarks changed on re-entry at " + str(point))
		failed = true
	var key := Vector2i((Vector2(point.x, point.z) / land.TILE).floor())
	var east := key + Vector2i.RIGHT * 2
	var outer: Node3D = land._outskirts[east]
	var ground: Node3D = outer.get_child(0)
	land.follow(point + Vector3.RIGHT * land.TILE)
	if land._tiles.get(east) != outer or land._outskirts.has(east) or outer.get_child(0) != ground:
		push_error("Distant ground was not reused at " + str(point))
		failed = true
	land.follow(Vector3.ZERO)
	await process_frame
	if is_instance_valid(outer) or is_instance_valid(ground):
		push_error("Promoted ground survived departure")
		failed = true
