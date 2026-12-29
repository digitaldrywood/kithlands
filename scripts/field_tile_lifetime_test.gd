extends SceneTree
## Run on an imported game with --script scripts/field_tile_lifetime_test.gd -- /path/to/init.json.
var failed := false


class TestSky extends Node3D:
	var noise := NoiseTexture2D.new()
	var surfaces: Array[ShaderMaterial] = []
	var current := 0


class TestFrontier extends "res://frontier.gd":
	var fixed_props := {}

	func flush() -> void:
		if fixed_props.is_empty():
			fixed_props = batches.duplicate()
		super.flush()


class TestRoads extends "res://wilderness.gd":
	var fixed_props := {}

	func flush() -> void:
		if fixed_props.is_empty():
			fixed_props = batches.duplicate()
		super.flush()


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
	var frontier := TestFrontier.new()
	var roads := TestRoads.new()
	for land in [frontier, roads]:
		root.add_child(land)
		land.setup(frame.world, sky)
	_check_edges()
	await _visit(frontier, Vector3(480, 0, -120))
	await _check_seam(frontier, Vector3(480., 0., -120.))
	_check_thresholds(frontier, 4)
	_check_ferry_view(frontier)
	await _check_archive(frontier)
	_check_salvage(frontier)
	_check_landing(frame, sky)
	await _visit(roads, Vector3(0, 0, 271))
	await _check_seam(roads, Vector3(27.5, 0., 320.))
	_check_thresholds(roads, 1)
	roads.follow(Vector3(0, 0, 419))
	if roads._sunwash:
		push_error("Delta loaded before its first visible tile")
		failed = true
	roads.follow(Vector3(0, 0, 420))
	if not roads._sunwash:
		push_error("Delta gateway missing on the meltwater road")
		failed = true
	_check_hearths(roads, frame.world.sites)
	_check_road_arrivals(roads, frame.world.sites)
	_check_host_lighting(roads, frame.world.sites)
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


func _check_landing(frame: Dictionary, sky: TestSky) -> void:
	var roads := TestRoads.new()
	root.add_child(roads)
	roads.setup(frame.world, sky)
	roads.prepare_arrival(frame)
	assert(not roads.visible and roads._initialized and roads._tiles.is_empty())
	var pier := Vector3(0, 0, 162)
	roads.prepare_landing(pier)
	var approach := roads._tiles.duplicate()
	assert(not roads.visible and approach.size() == 9 and roads._outskirts.is_empty())
	roads.follow(pier)
	assert(roads.visible and roads._tiles == approach and _check_rim(roads))
	roads.free()


func _check_hearths(roads: TestRoads, sites: Array) -> void:
	var designs := {}
	var hearths := sites.filter(func(site):
		return site.kind == "rest" and (site.get("wild", false) or site.id.ends_with("_camp"))
	)
	var frame := preload("res://settlement_architecture.gd").new("empty")
	frame._cookfire("")
	for site in hearths:
		var rack := roads.find_child(site.id + "_rack", true, false) as MeshInstance3D
		if not rack or not rack.mesh or rack.mesh.get_surface_count() != 1 or rack.material_override != roads.materials.Market:
			push_error("Missing camp rack at " + site.id)
			failed = true
			continue
		var bounds := rack.global_transform * rack.get_aabb()
		var pad := Vector3(site.x, rack.global_position.y, site.z)
		var clearance := pad - bounds.get_center()
		clearance = clearance.abs() - bounds.size * .5
		if Vector2(maxf(clearance.x, 0.), maxf(clearance.z, 0.)).length() < 1. or bounds.size.y > 2.1:
			push_error("Rack obstructs camp approach at " + site.id)
			failed = true
		var vertices: PackedVector3Array = rack.mesh.surface_get_arrays(0)[Mesh.ARRAY_VERTEX]
		var signature := hash(vertices)
		if vertices.size() <= frame._points.size():
			push_error("Empty rack at " + site.id)
			failed = true
		if designs.has(signature):
			push_error("Duplicate hearths at %s and %s" % [site.id, designs[signature]])
			failed = true
		designs[signature] = site.id
		print("Hearth ", site.id, " vertices ", vertices.size(), " bounds ", bounds)
	if hearths.is_empty() or designs.size() != hearths.size():
		push_error("Expected %d distinct roadside hearths, found %d" % [hearths.size(), designs.size()])
		failed = true


func _check_road_arrivals(roads: TestRoads, sites: Array) -> void:
	const Pick = preload("res://field_pick.gd")
	var people := roads.residents
	var camera := Camera3D.new()
	root.add_child(camera)
	var pending := people._unvisited_hosts.size()
	var visited := {}
	for site in sites:
		if site.get("wild") and site.kind == "rest":
			var camp: String = "delta" if site.id == "sun_camp" else site.id.trim_suffix("_camp")
			if people.circles.has(camp):
				people.follow(Vector3(site.x, 0., site.z))
				var pair := people.locals.filter(func(person): return person.get("square") == camp and person.rig.visible)
				if pair.size() != 2 or pair[1].get("partner") != pair[0]:
					push_error("Broken camp conversation at " + site.id)
					failed = true
		if not site.get("wild") or site.get("prop") != "npc" or site.kind not in ["merchant", "wild", "npc", "toll"]:
			continue
		var at := Vector3(site.x, 0., site.z - .87)
		people.follow(at + Vector3.BACK * 20.)
		camera.position = at + Vector3(0., 3., 6.)
		camera.look_at(at + Vector3.UP)
		var area := Pick.host_area(camera, people.locals, site.id, false)
		if not area.has_area() or Pick.host(camera, people.locals, area.get_center(), false) != site.id:
			push_error("Missing visible speaker on approach to " + site.id)
			failed = true
		people.follow(Vector3.ZERO)
		people.follow(at)
		var count := 0
		for actor in people.locals:
			if actor.get("talk_site") == site.id and actor.rig.visible:
				count += 1
		if count != 1 or people._host_portraits:
			push_error("Duplicate or missing host or retained source geometry at " + site.id)
			failed = true
		visited[site.id] = true
	if visited.is_empty() or not pending or pending <= people._unvisited_hosts.size():
		push_error("Distant hosts must wait for the first approach")
		failed = true
	camera.free()
	print("Checked %d road arrivals" % visited.size())


func _check_host_lighting(roads: TestRoads, sites: Array) -> void:
	var lamps := roads.find_children("*", "Light3D", true, false)
	var expected := {}
	for site in sites:
		if site.get("wild") and site.get("prop") == "npc" and site.kind in ["merchant", "wild"]:
			expected[site.id] = Vector3(site.x, 0., site.z - .87)
	var count := expected.size()
	for resident in roads.residents.locals:
		var id: String = resident.get("talk_site", "")
		if not expected.has(id):
			continue
		var eyes: MeshInstance3D = resident.eyes
		var face := eyes.to_global(eyes.get_aabb().get_center())
		var nearest := INF
		var source := Vector3.ZERO
		for lamp: Light3D in lamps:
			if roads.residents.is_ancestor_of(lamp):
				continue
			var distance := lamp.global_position.distance_to(face)
			if distance < nearest:
				source = lamp.global_position
				nearest = distance
		if nearest < .95 or nearest > 3. or not resident.home.is_equal_approx(expected[id]):
			push_error("Check %s formation anchor and face lighting at %.2f m from %s to %s" % [id, nearest, source, face])
			failed = true
		expected.erase(id)
	if count == 0 or not expected.is_empty():
		push_error("Missing wilderness hosts " + str(expected.keys()))
		failed = true
	print("Checked %d wilderness hosts" % count)


func _check_salvage(land: TestFrontier) -> void:
	var machinery := {"cf06": "SunkenWinch", "cf10": "SlagSluice"}
	for id in machinery:
		var kind: String = machinery[id]
		var center: Vector3 = land._markers[id].position
		land.follow(center)
		var machines: Array[AABB] = []
		var caches: Array[AABB] = []
		for key in land.fixed_props:
			if key[0] not in [kind, "Cache"]:
				continue
			for pose: Transform3D in land.fixed_props[key]:
				if pose.origin.distance_to(center) < 5.:
					var bounds: AABB = pose * land.library[key[0]].get_aabb()
					if key[0] == kind:
						machines.append(bounds)
					else:
						caches.append(bounds)
		if machines.size() != 1 or caches.size() != 1:
			push_error("Missing salvage landmarks at " + id)
			failed = true
			continue
		var equipment := machines.front() as AABB
		if equipment.intersects(caches[0]) or equipment.end.z > center.z - 1. or absf(equipment.position.y) > .03:
			push_error("Salvage clearance at %s: %s, %s" % [id, equipment, caches[0]])
			failed = true
		_check_fixed_contacts(land)


func _archive_bounds(prop: MeshInstance3D) -> AABB:
	var bounds := AABB()
	var first := true
	for surface in prop.mesh.get_surface_count():
		var vertices: PackedVector3Array = prop.mesh.surface_get_arrays(surface)[Mesh.ARRAY_VERTEX]
		for vertex in vertices:
			var point := prop.to_global(vertex)
			if not point.is_finite():
				push_error("Nonfinite archive vertex in " + prop.name)
				failed = true
				return AABB()
			if first:
				bounds.position = point
				first = false
			else:
				bounds = bounds.expand(point)
	if not bounds.has_volume():
		push_error("Empty archive prop " + prop.name)
		failed = true
	return bounds


func _check_archive(frontier: Node3D) -> void:
	var archive: Dictionary = frontier._markers.get("cf16", {})
	if not archive.get("shelf") is MeshInstance3D or not archive.get("shard") is MeshInstance3D:
		push_error("Missing Archivist shelf or shard")
		failed = true
		return
	var shelf: MeshInstance3D = archive.shelf
	var shard: MeshInstance3D = archive.shard
	var lamps := shard.find_children("*", "OmniLight3D", true, false)
	if lamps.size() != 1 or lamps[0].light_energy <= 0. or lamps[0].omni_range <= 0.:
		push_error("Missing or duplicated archive light")
		failed = true
		return
	frontier.follow(archive.position)
	var wood := _archive_bounds(shelf)
	var glass := _archive_bounds(shard)
	if wood.end.y >= 1.2 or glass.position.y < .55 or glass.position.y > .62:
		push_error("Archive height mismatch %s %s" % [wood, glass])
		failed = true
	var camera := Camera3D.new()
	root.add_child(camera)
	camera.position = glass.get_center() + Vector3(1., 2., 4.)
	camera.look_at(glass.get_center())
	var cursor := camera.unproject_position(glass.get_center())
	var count := frontier.find_children("*", "", true, false).size()
	var ready := {"active": true, "next_site": "cf16", "aftermath": true}
	var stages := [
		{"active": true, "next_site": "cf16"}, ready, ready,
		{"active": true, "next_site": "cf17", "aftermath": true}, ready,
		{"active": false, "next_site": "cf16", "aftermath": true}, ready, {}, ready
	]
	for stage in stages:
		frontier.refresh({"frontier": stage})
		var shown: bool = stage == ready
		for node: Node3D in [shelf, shard, lamps[0]]:
			if node.is_visible_in_tree() != shown:
				push_error("Archive visibility %s during %s" % [node.name, stage])
				failed = true
		for touch in [false, true]:
			if frontier.pick_shard(camera, cursor, touch) != ("cf16" if shown else ""):
				push_error("Archive hit target during " + str(stage))
				failed = true
	frontier.follow(Vector3.ZERO)
	await process_frame
	if shard.is_visible_in_tree() or frontier.pick_shard(camera, cursor, false) != "":
		push_error("Archive shard remained available outside the Confluence")
		failed = true
	frontier.follow(archive.position)
	await process_frame
	if not shelf.is_visible_in_tree() or not lamps[0].is_visible_in_tree() or frontier.pick_shard(camera, cursor, false) != "cf16":
		push_error("Archive presentation lost on return")
		failed = true
	if frontier.find_children("*", "", true, false).size() != count or archive.shelf != shelf or archive.shard != shard:
		push_error("Recreated archive props on return")
		failed = true
	frontier.refresh({})
	frontier.follow(Vector3.ZERO)
	await process_frame
	camera.free()
	print("Archive shelf top ", wood.end.y, " shard base ", glass.position.y)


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


func _check_ferry_view(frontier: Node3D) -> void:
	var pad: Vector3 = frontier._markers.cf00.position
	var feet := pad + Vector3(.9, 0., -2.4)
	var eye := feet + Vector3(1., 2.75, 4.25)
	for globe in frontier._globes:
		var offset := Vector2(globe.position.x - pad.x, globe.position.z - pad.z)
		if offset.length() > 4.:
			continue
		var pedestal := AABB(pad + Vector3(offset.x - .8, 0., offset.y - .8), Vector3(1.6, 2.9, 1.6))
		if pedestal.intersects_segment(eye, feet) != null or pedestal.intersects_segment(eye, feet + Vector3.UP) != null:
			push_error("Ferry rings obscure the player at Saltwind")
			failed = true
		return
	push_error("Missing Saltwind ferry marker")
	failed = true


func _check_approach(land, origin: Vector3) -> void:
	var lane := AABB(origin + Vector3(-1.45, .3, 2.15), Vector3(2.9, 1.7, 4.55))
	var door := origin + Vector3(0., 1., 2.1)
	for key in land.fixed_props:
		var kind: String = key[0]
		if kind not in ["Banner", "Frost", "Basalt", "Prism", "Watch"]:
			continue
		for pose: Transform3D in land.fixed_props[key]:
			if pose.origin.distance_squared_to(origin) > 121.:
				continue
			var box: AABB = pose * land.library[kind].get_aabb()
			if box.intersects(lane):
				push_error(kind + " blocks the path to " + str(origin))
				failed = true
			for side in [-4.2, 0., 4.2]:
				var eye := origin + Vector3(side, 3.05, 8.65)
				if box.intersects_segment(eye, door) != null:
					push_error(kind + " obscures the door at " + str(origin) + " from " + str(eye))
					failed = true


func _check_thresholds(land, expected: int) -> void:
	const Contacts := preload("res://soil_contacts.gd")
	var material := ShaderMaterial.new()
	material.shader = preload("res://region.gdshader")
	var lights: Array = land.find_children("*", "Light3D", false, false)
	for kind in ["Glasshouse", "Kiln"]:
		var count := 0
		var kiln: bool = kind == "Kiln"
		var finish: ShaderMaterial = land.materials.Furnace if kiln else land.materials.Conservatory
		for batch in land.get_children():
			if not batch is MultiMeshInstance3D or batch.multimesh.mesh != land.library[kind]:
				continue
			if batch.material_override != finish or not finish.get_shader_parameter("furnace" if kiln else "conservatory"):
				push_error(kind + " missing facade")
				failed = true
			count += batch.multimesh.instance_count
		var houses: Array = land._thresholds.get([kind], [])
		if houses.size() != count:
			push_error(kind + " missing threshold transforms")
			failed = true
		for house: Transform3D in houses:
			_check_approach(land, house.origin)
			var center := Vector2(house.origin.x, house.origin.z)
			var cell := Vector2i((center / land.TILE).floor())
			var bed := Contacts.cover_road(material, {}, cell, land.TILE, land._thresholds)
			var area: Vector4 = material.get_shader_parameter("bed_area")
			var wall := house * Vector3(2.04 if kiln else 2.55, 0., 0.)
			if _contact_pixel(bed, area, wall).r > .7:
				push_error("Missing wall contact at " + str(wall))
				failed = true
			for side: float in ([0.] if kiln else [-1., 1.]):
				var lamp := house * (Vector3(0., .96, 2.26) if kiln else Vector3(side * .998, 1.685, 2.39))
				var point := house * Vector3(side * .998, 0., 2.61)
				var spill := _contact_pixel(bed, area, point).g
				var lit := lights.any(func(light): return light.position.is_equal_approx(lamp))
				if not lit or (spill < .59 if kiln else spill > .39):
					push_error(kind + " missing threshold light at " + str(lamp))
					failed = true
		if count != expected:
			push_error("Unexpected %s count %d, expected %d" % [kind, count, expected])
			failed = true


func _contact_pixel(bed: Image, area: Vector4, point: Vector3) -> Color:
	var uv := Vector2(point.x - area.x, point.z - area.y) * area.z + Vector2.ONE * .5
	return bed.get_pixelv(Vector2i(uv * Vector2(bed.get_size())))


func _check_edges() -> void:
	const Contacts := preload("res://soil_contacts.gd")
	const Tile := preload("res://frontier.gd")
	var material := ShaderMaterial.new()
	material.shader = preload("res://region.gdshader")
	var tile := Node3D.new()
	var at := Vector2i(-1, -1)
	var center := Vector2.ONE * (-Tile.TILE * .5)
	var batches := {
		["Glowcaps", 0]: [Transform3D(Basis.IDENTITY, Vector3(-.1, 0., -5.))],
		["Basalt", 0]: [Transform3D(Basis.IDENTITY, Vector3(-.1, 0., -15.))],
		["Fir", 0]: [Transform3D(Basis.IDENTITY, Vector3(-.1, 0., -10.))]
	}
	tile.set_meta("road_patch", Contacts.road_patch(center, Tile.TILE, batches))
	for cell in [at, at + Vector2i.RIGHT]:
		var bed := Contacts.cover_road(material, {at: tile}, cell, Tile.TILE)
		var area: Vector4 = material.get_shader_parameter("bed_area")
		var anchor := Vector2i(Vector2(bed.get_size()) * .5 - Vector2(area.x, area.y) * Contacts.ROAD_DENSITY)
		var cool := bed.get_pixelv(anchor + Vector2i(2, -5 * Contacts.ROAD_DENSITY))
		var warm := bed.get_pixelv(anchor + Vector2i(2, -15 * Contacts.ROAD_DENSITY))
		var base := bed.get_pixelv(anchor + Vector2i(0, -10 * Contacts.ROAD_DENSITY))
		if cool.g >= .48 or warm.g <= .52 or base.r > .69:
			push_error("Lost spill or contact at tile edge " + str([cell, cool, warm, base]))
			failed = true
	tile.free()


func _check_seam(land, edge: Vector3) -> void:
	var side := Vector3.BACK * .2
	land.follow(edge - side)
	var before: Vector2i = land._stream_center
	var rim: Dictionary = land._outskirts.duplicate()
	for tick in 12:
		land.follow(edge + (side if tick % 2 == 0 else -side))
		if land._stream_center != before or land._outskirts != rim:
			push_error("Short reversals rebuilt terrain at " + str(edge))
			failed = true
			break
	land.follow(edge + Vector3.BACK)
	var next := before + Vector2i.DOWN
	for x in range(-2, 3):
		for z in range(-2, 3):
			var cell := next + Vector2i(x, z)
			var full: bool = land._tiles.has(cell)
			if full == land._outskirts.has(cell) or (not full and maxi(absi(x), absi(z)) < 2):
				push_error("Incomplete terrain after crossing " + str(cell))
				failed = true
	if land._stream_center != next:
		push_error("Terrain did not advance beyond " + str(edge))
		failed = true
	land.follow(Vector3.ZERO)
	await process_frame
	land.follow(edge - side)
	if land._stream_center != before or not _check_rim(land):
		push_error("Terrain did not resume after re-entry at " + str(edge))
		failed = true
	land.follow(Vector3.ZERO)
	await process_frame


func _check_boulders(land) -> void:
	for kind in ["Slate", "Stone"]:
		var arrays: Array = land.library[kind].surface_get_arrays(0)
		var positions: PackedVector3Array = arrays[Mesh.ARRAY_VERTEX]
		var normals: PackedVector3Array = arrays[Mesh.ARRAY_NORMAL]
		var colors: PackedColorArray = arrays[Mesh.ARRAY_COLOR]
		var first := {}
		for i in positions.size():
			var j: int = first.get_or_add(positions[i], i)
			if normals[i].dot(normals[j]) < .97 or colors[i] != colors[j]:
				push_error("Split rock seam on " + kind)
				failed = true
				break
	for finish in [land.materials.Boulder, land.materials.BankSlate]:
		if not finish.get_shader_parameter("boulder") or not finish.get_shader_parameter("exterior_finish") or finish not in land.materials.Ground.get_meta("exposed"):
			push_error("Missing bank weather or sightline cutaway")
			failed = true


func _check_fixed_contacts(land) -> void:
	const Contacts := preload("res://soil_contacts.gd")
	var count := 0
	for key in land.fixed_props:
		if key[0] not in ["Kettle", "Banner", "Ember", "Spirit", "Elixirs", "Beacon", "SunkenWinch", "SlagSluice"]:
			continue
		for pose: Transform3D in land.fixed_props[key]:
			var point := Vector2(pose.origin.x, pose.origin.z)
			var cell := Vector2i((point / land.TILE).floor())
			if not land._tiles.has(cell):
				continue
			var patch: Image = land._tiles[cell].get_meta("road_patch")
			var local: Vector2 = point - Vector2(cell) * land.TILE + Vector2.ONE * Contacts.ROAD_MARGIN
			var pixel := patch.get_pixelv(Vector2i(local * Contacts.ROAD_DENSITY))
			if pixel.a < .35 or pixel.r > .3:
				push_error("Missing fixed contact for %s at %s" % [key[0], point])
				failed = true
			count += 1
	if count == 0:
		push_error("No permanent fixtures near the test route")
		failed = true
	print("Fixed contacts checked ", count)


func _visit(land, point: Vector3) -> void:
	land.follow(point)
	_check_fixed_contacts(land)
	_check_boulders(land)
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
	_check_fixed_contacts(land)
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
	var soil: ShaderMaterial = land.materials.Ground
	var atlas: ImageTexture = soil.get_shader_parameter("canopy_or_bed")
	var map := atlas.get_image()
	var pool: ShaderMaterial = land.materials.Pool
	if not map.has_mipmaps() or map.get_format() != Image.FORMAT_RG8 or map.get_data_size() > 600000:
		push_error("Unexpected contact texture budget")
		failed = true
	if (pool.get_shader_parameter("canopy_or_bed") == atlas) != (land._ground_family() == 1):
		push_error("Wrong reflection map for streamed water")
		failed = true
	land.follow(point + Vector3.RIGHT * land.TILE)
	if soil.get_shader_parameter("canopy_or_bed") != atlas or ground.material_override != soil:
		push_error("Terrain promotion replaced weather material or texture")
		failed = true
	print("Shared contact texture bytes ", map.get_data_size())
	if land._tiles.get(east) != outer or land._outskirts.has(east) or outer.get_child(0) != ground:
		push_error("Distant ground was not reused at " + str(point))
		failed = true
	land.follow(Vector3.ZERO)
	await process_frame
	if soil.get_shader_parameter("canopy_or_bed") or pool.get_shader_parameter("canopy_or_bed") == atlas:
		push_error("Retained tile contacts after departure")
		failed = true
	if is_instance_valid(outer) or is_instance_valid(ground):
		push_error("Promoted ground survived departure")
		failed = true
