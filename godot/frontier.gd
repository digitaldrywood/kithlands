extends "res://region.gd"
## The Confluence shares the valley's Blender library and occlusion materials.
## Terrain and incidental dressing stream around the party in 20 metre tiles.
const CONTACTS := preload("res://soil_contacts.gd")
const WorldPacks := preload("res://world_packs.gd")
const TILE := WorldPacks.TERRAIN_TILE
const TERRAIN_CACHE_LIMIT := 48
const WATER_LEVEL := -.34
const APPROACH_HALF_WIDTH := 1.45
const HOUSES := {
	"reef": ["Glasshouse", "Lodge", "Stilthouse", "Kiln", "Watch"],
	"grove": ["Bower", "Foundry", "Nesthouse", "Ranger", "Apothecary"],
	"ember": ["Foundry", "Watch", "Kiln", "Stilthouse", "Sanctuary"],
	"archive": ["Sanctuary", "Glasshouse", "Inn", "Watch", "Arch"]
}
const SOIL := ["538e89", "5e8744", "41323b", "5c7289"]
const ROAD := ["d0b47d", "bc8b57", "9b5544", "a6adbc"]
const LIGHTS := ["58dffa", "fff1a3", "ff7d33", "89baff"]
const SHORES := [
	["Coral", "Fan", "Kelp", "Reeds", "Scallop", "Skiff"],
	["Rosewood", "Alder", "Fir", "Glowcaps", "Reeds", "Fern"],
	["Basalt", "Slate", "Azurite", "Cinder", "Maple", "Basalt"],
	["Frost", "Column", "Slate", "Silverleaf", "Frost", "Rune"]
]
const DETAILS := [
	["Pebbles", "Starfish", "Reeds", "Coral", "Scallop"],
	["Litter", "Daisy", "Tuft", "Fern", "Foxglove"],
	["Pebbles", "Embers", "Slate", "Pebbles", "Sunroot"],
	["Pebbles", "Frost", "Candles", "Moon", "Fern"]
]
const SYMBOLS := ["Tide", "Sun", "Forge", "Crown"]
const PAVING := ["65979b", "98866b", "6c554c", "8290aa"]
const COMPATIBILITY_PAVING := ["849087", "988a6c", "573933", "7d8395"]
const CREWS := {
	"cf01": "alden",
	"cf03": "fenn",
	"cf05": "mira",
	"cf07": "brin",
	"cf09": "oren",
	"cf11": "kest",
	"cf12": "sol",
	"cf14": "rook",
	"cf17": "vara"
}
const CREW_ROLES := {"cf03": "Warden", "cf07": "Miner", "cf11": "Courier"}
const LANDINGS := {"cf03": "cf04", "cf07": "cf08", "cf11": "cf14"}
var _world: Dictionary
var _weather: Node3D
var _bridge_finish: ShaderMaterial
var _boundary: Rect2
var _areas: Array[Rect2] = []
var _tiles: Dictionary = {}
var _thresholds := {}
var _fixed_contacts := {}
var _outskirts: Dictionary = {}
var _stream_center := Vector2i.ZERO
var _stream_origin := Vector2.ZERO
var _tile_indices := PackedInt32Array()
var _terrain_cache: Dictionary[Vector2, TerrainTile] = {}
var _progress: Dictionary = {}
var _markers: Dictionary = {}
var _globes: Array[Node3D] = []
var _soil: Array[Color] = []
var _roads: Array[Color] = []
var _focus: Node3D
var _pilot: Dictionary = {}
var _initialized := false


class TerrainTile:
	var ground := ArrayMesh.new()
	var pool: ArrayMesh
	var heat := PackedFloat32Array()


func setup(world: Dictionary, weather: Node3D) -> void:
	residents.elevation = footing.resident_height
	add_child(residents)
	_world = world
	_weather = weather
	hide()
	if not world.has("frontier"):
		return
	_boundary = _rectangle(world.frontier)
	for area in world.areas:
		if area.get("frontier", false):
			_areas.append(_rectangle(area))
	for c in SOIL:
		_soil.append(Color(c).srgb_to_linear())
	for c in ROAD:
		_roads.append(Color(c).srgb_to_linear())


func _rectangle(area: Dictionary) -> Rect2:
	var extent := Vector2(area.w, area.d)
	return Rect2(Vector2(area.x, area.z) - extent / 2, extent)


func _terrain_kit() -> void:
	_initialized = true
	var common: PackedScene = load(ORIGINS if ResourceLoader.exists(ORIGINS) else BASE)
	for pack in [KIT, VAULT, common]:
		var templates: Node = pack.instantiate()
		for item in templates.find_children("*", "MeshInstance3D", true, false):
			library[str(item.name)] = item.mesh
		templates.free()
	_load_kit("frontier")
	var exposed := _terrain_materials(_weather, _outdoor_kinds())
	_bridge_finish = _outdoor_floors.Planks
	if _ground_family() == 1:
		_outdoor_floors.Planks.set_shader_parameter("floor_lift", Vector2(.22, .19))
		_bridge_finish = _outdoor_floors.Planks.duplicate(false)
		_bridge_finish.set_shader_parameter("floor_lift", Vector2(.28, .13))
		_weather.surfaces.append(_bridge_finish)
		exposed.append(_bridge_finish)
	materials.Ground.set_shader_parameter("streamed_ground", _ground_family())
	materials.Ground.set_shader_parameter("canopy_or_bed", null)
	materials.Ground.set_shader_parameter("channel_level", WATER_LEVEL)
	_facades.Glasshouse = materials.Conservatory
	_facades.Kiln = materials.Furnace
	for finish in [materials.Conservatory, materials.Furnace]:
		finish.remove_meta("exterior")
		exposed.append(finish)
	var inlay: ShaderMaterial = materials.Sun.duplicate(false)
	inlay.set_shader_parameter("exterior_finish", true)
	_weather.surfaces.append(inlay)
	exposed.append(inlay)
	inlay.set_shader_parameter("waystone", true)
	var paving := COMPATIBILITY_PAVING if RenderingServer.get_current_rendering_method() == "gl_compatibility" else PAVING
	for band in SYMBOLS.size():
		var motif: String = SYMBOLS[band]
		library[motif] = SURFACES.pave_inlay(library[motif], Color(paving[band]).srgb_to_linear())
		_outdoor_floors[motif] = inlay
	for base in ["Rock", "Wood"]:
		var finish: ShaderMaterial = materials[base].duplicate(false)
		finish.set_shader_parameter("exterior_finish", true)
		if base == "Rock":
			_facades.Column = finish
			_facades.Arcade = finish
		_weather.surfaces.append(finish)
		exposed.append(finish)
		for styles in HOUSES.values():
			for kind in styles:
				if not _facades.has(kind) and (kind in TIMBER) == (base == "Wood"):
					_facades[kind] = finish
	if _ground_family() == 2:
		for kind in ["SunHouse", "SunTower", "SunArch"]:
			_facades[kind] = _facades.Column
		var pillar: ShaderMaterial = _facades.Column.duplicate(false)
		var bounds: AABB = library.Column.get_aabb()
		pillar.set_shader_parameter("pillar", true)
		pillar.set_shader_parameter("house_size", bounds.size)
		pillar.set_shader_parameter("house_center", bounds.get_center())
		_weather.surfaces.append(pillar)
		SURFACES.camera_blend(pillar, _weather)
		exposed.append_array([pillar, pillar.next_pass])
		_facades.Column = pillar
		var mosaic: ShaderMaterial = materials.Sun.duplicate(false)
		var stall: ShaderMaterial = materials.Craft.duplicate(false)
		for surface in [mosaic, stall]:
			surface.set_shader_parameter("exterior_finish", true)
			_weather.surfaces.append(surface)
			exposed.append(surface)
		_outdoor_floors.SunFloor = mosaic
		_outdoor_floors.SunPath = mosaic
		_facades.SunMarket = stall
	materials.Boulder.set_shader_parameter("exterior_finish", true)
	materials.Boulder.next_pass.set_shader_parameter("exterior_finish", true)
	exposed.append(materials.Boulder.next_pass)
	exposed.append(materials.Boulder)
	for kind in ["Basalt", "Slate"]:
		var stone: ShaderMaterial = materials.Basalt if kind == "Basalt" else materials.Boulder
		var bank: ShaderMaterial = stone.duplicate(false)
		bank.set_shader_parameter("channel_rock", true)
		bank.set_shader_parameter("channel_level", WATER_LEVEL)
		if kind == "Slate":
			SURFACES.camera_blend(bank, _weather)
			exposed.append(bank.next_pass)
		materials["Bank" + kind] = bank
		_weather.surfaces.append(bank)
		exposed.append(bank)
	materials.Ground.set_meta("exposed", exposed)


func _outdoor_kinds() -> Array:
	return ["Planks", "Flag0", "Flag1", "Flag2"]


func _ground_family() -> int:
	return 1


func _place_lamp(at: Vector3, tint: Color, energy: float, street := false) -> Light3D:
	var glow := super._place_lamp(at, tint, energy, street)
	if _district(at.z) == 0 and RenderingServer.get_current_rendering_method() == "gl_compatibility":
		var falloff := 1.18 if street else 1.86
		if _ground_family() == 1:
			var strength := smoothstep(2.3, 2.8, energy) if street else smoothstep(3.2, 4., energy)
			falloff += .16 * strength
			var filtered := Vector3(1.12, .79, .96) if street else Vector3(.96, .8, 1.48)
			var response := Vector3.ONE.lerp(filtered, strength)
			glow.light_color = (tint * Color(response.x, response.y, response.z)).clamp()
		glow.set_param(Light3D.PARAM_ATTENUATION, falloff)
	return glow


func _light_house(kind: String, house: Transform3D) -> bool:
	if kind not in ["Glasshouse", "Kiln"]:
		return false
	_thresholds.get_or_add([kind], []).append(house)
	var kiln := kind == "Kiln"
	var tint := Color("ff9845") if kiln else Color("6beaff")
	for bulb in BRIDGE_LIGHTS.doorway_bulbs(kind):
		var glow := _place_lamp(house * bulb, tint, 2.3 if kiln else 1.25, true)
		glow.set_param(Light3D.PARAM_RANGE, 3.7)
	return true


func _door_banner(block: Dictionary, side: int) -> void:
	place("Banner", block.x + side * (block.w * .5 - .14), block.z + 1.55, .66, side * .63)


func _approach_clearance(p: Vector2) -> float:
	var clearance := INF
	for key in _thresholds:
		for house: Transform3D in _thresholds[key]:
			var delta := p - Vector2(house.origin.x, house.origin.z)
			if delta.y > 1.8 and delta.y < 6.8:
				clearance = minf(clearance, absf(delta.x))
	return clearance


func _initialize_land() -> void:
	_terrain_kit()
	if not library.has("SunkenWinch"):
		var machines: Node = load("res://assets/frontier_salvage.glb").instantiate()
		for part: MeshInstance3D in machines.get_children():
			library[part.name] = part.mesh
		machines.free()
	for kind in ["SunkenWinch", "SlagSluice"]:
		_facades[kind] = materials.Craft
	rng.seed = 1489
	for way in _world.areas:
		if way.get("frontier", false) and way.w != way.d:
			_route(way)
	for block in _world.blocks:
		var p := Vector2(block.x, block.z)
		if not _boundary.has_point(p):
			continue
		var band := _district(p.y)
		var homes: Array = HOUSES[["reef", "grove", "ember", "archive"][band]]
		var index := (
			(roundi((p.x - 480) / 80) + band + (0 if p.x < roundf(p.x / 80) * 80 else 2))
			% homes.size()
		)
		var home: String = homes[index]
		var scale_factor := 0.765 if home in ["Lodge", "Inn", "Apothecary", "Foundry"] else 0.88
		var house := place(home, p.x, p.y, scale_factor, 0)
		if home in ["Glasshouse", "Kiln"] and band != 2:
			_door_banner(block, -1)
		else:
			place("Banner" if band != 2 else "Ember", p.x - 1.94, p.y + 2.24, 0.82, 0)
		if not _light_house(home, house):
			lamp(p.x, p.y + 2.46, Color(LIGHTS[band]), 3.2)
		scatter.append(_rectangle(block).grow(0.42))
	for site in _world.sites:
		if site.kind == "frontier":
			_landmark(site)
	_flush_landmarks()
	_focus = Node3D.new()
	add_child(_focus)
	_focus.add_child(_ring(0.92, 0.043, Color("f7d984")))
	_focus.add_child(_ring(1.08, 0.018, Color("fee9ac")))
	_sync()


func refresh(data: Dictionary) -> void:
	_progress = data.get("frontier", {})
	if _initialized:
		_sync()


func _sync() -> void:
	_outposts.still_flames(still_apparatus)
	var repaired: Array = _progress.get("repaired", [])
	var rescued: Array = _progress.get("rescued", [])
	var target: String = _progress.get("next_site", "")
	_focus.visible = _markers.has(target)
	for id in _markers:
		var marker: Dictionary = _markers[id]
		if id == target:
			_focus.position = marker.position + Vector3.UP * 0.046
		if marker.has("shard"):
			var revealed: bool = id == target and _progress.get("active", false) and _progress.get("aftermath", false)
			marker.shard.visible = revealed
			marker.shelf.visible = revealed
		if marker.has("damaged"):
			marker.damaged.visible = not repaired.has(id)
		if marker.has("fixed"):
			var restored := repaired.has(id)
			if marker.has("boards") and marker.fixed.visible != restored:
				footing.repair(marker.boards, restored)
			marker.fixed.visible = restored
		if marker.has("cage"):
			marker.cage.visible = not rescued.has(id)
			marker.actor.captive = marker.cage.visible
		if marker.has("lights"):
			for i in 3:
				marker.lights[i].visible = rescued.size() > i
	_sync_crew(rescued, repaired)


func _sync_crew(rescued: Array, repaired: Array) -> void:
	for uid in LANDINGS:
		var landing: String = LANDINGS[uid]
		if not _markers.has(uid) or not _markers.has(landing):
			continue
		var crew: Dictionary = _markers[uid]
		var actor: Dictionary = crew.actor
		var arrived := "cf15" in repaired or int(_progress.get("stage", 0)) > landing.trim_prefix("cf").to_int()
		if uid in rescued and arrived:
			actor.home = _markers[landing].position + Vector3(2.2, 0., 1.9)
			actor.rescue_target = actor.home
		elif rescued and uid == rescued.back() and _progress.get("crew"):
			var route: Dictionary = _progress.crew
			actor.rescue_target = Vector3(route.x, 0., route.z)
		elif actor.erase("rescue_target"):
			residents.reset_escort(actor)
			actor.home = crew.home
			actor.rig.position = crew.home
	var pilot = _progress.get("pilot")
	if not pilot:
		if _pilot:
			_pilot.erase("talk_site")
			_pilot.rescue_target = Vector3.INF
			_pilot.rig.hide()
		return
	var at := Vector3(pilot.x, 0., pilot.z)
	if _pilot.is_empty():
		residents.townsfolk("Trader", at)
		_pilot = residents.locals.back()
		_pilot.prop.hide()
	if _progress.get("bell"):
		_pilot.erase("talk_site")
		_pilot.rescue_target = at
	else:
		if _pilot.erase("rescue_target"):
			residents.reset_escort(_pilot)
			_pilot.rig.position = at
		_pilot.home = at
		_pilot.talk_site = _progress.next_site


# Only terrain and incidental dressing belong to the streaming ring.
# Keep authored landmarks and their current quest state across visits.
func _show_region(p: Vector2) -> bool:
	visible = _boundary.has_point(p)
	if not visible and not _tiles.is_empty():
		for tile: Node3D in _tiles.values():
			tile.queue_free()
		_tiles.clear()
		for tile: Node3D in _outskirts.values():
			tile.queue_free()
		_outskirts.clear()
		materials.Ground.set_shader_parameter("canopy_or_bed", null)
		materials.Ground.set_shader_parameter("ground_spill", false)
		if _ground_family() == 1:
			materials.Pool.set_shader_parameter("canopy_or_bed", null)
			materials.Pool.set_shader_parameter("ground_spill", false)
	return visible


func follow(point: Vector3, visitors: Array[Rect2] = []) -> void:
	var p := Vector2(point.x, point.z)
	if not _show_region(p):
		return
	if not _initialized:
		_initialize_land()
	residents.follow(point, false, visitors)
	_stream(p)
	var t := Time.get_ticks_msec() * 0.001
	_focus.scale = Vector3.ONE * (1.0 + sin(t * 3.2) * 0.08)
	for globe in _globes:
		if globe.position.distance_squared_to(point) > 600:
			continue
		globe.rotation = Vector3(t * 0.48, t * 0.81, 0.51)
		globe.position.y = 1.95 + sin(t * 2.1) * 0.14


func pick_shard(camera: Camera3D, mouse: Vector2, touch: bool) -> String:
	var id: String = _progress.get("next_site", "")
	var marker: Dictionary = _markers.get(id, {})
	if not marker.has("shard") or not marker.shard.is_visible_in_tree():
		return ""
	var shard: MeshInstance3D = marker.shard
	var shelf: MeshInstance3D = marker.shelf
	var bounds := (shard.global_transform * shard.get_aabb()).merge(shelf.global_transform * shelf.get_aabb())
	return id if preload("res://field_pick.gd").story_object(camera, mouse, bounds, touch) else ""


func pick_bell(camera: Camera3D, mouse: Vector2, touch: bool) -> String:
	if not _progress.get("bell") or not _vault_bells.has(_progress.next_site):
		return ""
	var shell: MeshInstance3D = _vault_bells[_progress.next_site].shell
	var frame := shell.get_parent() as MeshInstance3D
	var bounds := frame.global_transform * frame.get_aabb()
	return _progress.next_site if preload("res://field_pick.gd").story_object(camera, mouse, bounds, touch) else ""


func _district(z: float) -> int:
	return clampi(floori((z + 160) / 80), 0, 3)


func _load_tiles(key: Vector2i, radius: int) -> void:
	# Load the nearby cells before they can enter the camera frustum.
	for x in range(key.x - radius, key.x + radius + 1):
		for z in range(key.y - radius, key.y + radius + 1):
			var cell := Vector2i(x, z)
			var distant := maxi(absi(key.x - x), absi(key.y - z)) == 2
			if _tiles.has(cell) or distant and _outskirts.has(cell):
				continue
			var pos := Vector2(cell) * TILE
			var bounds := Rect2(pos, Vector2.ONE * TILE).grow(14)
			var nearby: Array[Rect2] = []
			for area in _areas:
				if bounds.intersects(area):
					nearby.append(area)
			if distant:
				_outskirts[cell] = _landscape(cell, nearby)
			else:
				_tiles[cell] = _tile(cell, nearby)


func _stream(p: Vector2) -> void:
	var key := Vector2i((p / TILE).floor())
	if _stream_origin.is_finite() and not _tiles.is_empty() and (
		key == _stream_center or p.distance_squared_to(_stream_origin) < .75 * .75
	):
		return
	_stream_origin = p
	_stream_center = key
	_load_tiles(key, 2)
	for cell: Vector2i in _outskirts.keys():
		if (cell - key).length_squared() > 8:
			_outskirts[cell].queue_free()
			_outskirts.erase(cell)
	for cell: Vector2i in _tiles.keys():
		if (cell - key).length_squared() >= 13:
			_tiles[cell].queue_free()
			_tiles.erase(cell)
	CONTACTS.cover_road(materials.Ground, _tiles, key, TILE, _thresholds)
	if _ground_family() == 1:
		for uniform in ["canopy_or_bed", "bed_area", "ground_spill"]:
			materials.Pool.set_shader_parameter(uniform, materials.Ground.get_shader_parameter(uniform))


func _landscape(cell: Vector2i, nearby: Array[Rect2]) -> Node3D:
	var corner := Vector2(cell) * TILE
	var band := _district(corner.y + TILE / 2)
	var root := Node3D.new()
	add_child(root)
	_ground(root, corner, band, nearby)
	return root


func _flush_landmarks() -> void:
	_fixed_contacts.clear()
	for key in batches:
		if key[0] not in CONTACTS.RADIUS and key[0] not in CONTACTS.POOLS:
			continue
		for pose: Transform3D in batches[key]:
			if pose.origin.y > .3:
				continue
			var cell := Vector2i((Vector2(pose.origin.x, pose.origin.z) / TILE).floor())
			var local: Dictionary = _fixed_contacts.get_or_add(cell, {})
			local.get_or_add(key, []).append(pose)
	flush()


func _tile(cell: Vector2i, nearby: Array[Rect2]) -> Node3D:
	var corner := Vector2(cell) * TILE
	var band := _district(corner.y + TILE / 2)
	var root: Node3D = _outskirts.get(cell)
	if root:
		_outskirts.erase(cell)
	else:
		root = _landscape(cell, nearby)
	var start := get_child_count()
	rng.seed = hash(cell)
	_wilds(corner, band, nearby)
	root.set_meta("road_patch", CONTACTS.road_patch(corner + Vector2.ONE * (TILE / 2.), TILE, batches, _fixed_contacts.get(cell, {})))
	flush()
	# Own only this tile's batch instances. Fixed landmarks survive unloads.
	while get_child_count() > start:
		get_child(start).reparent(root, false)
	return root


func _elevation(_p: Vector2, shore: float, _bank: float) -> float:
	return -0.022 - shore * 0.86


func _blend(z: float) -> float:
	return clampf((z + 160) / 80 - 0.5, 0, 3)


func _floor_zones(_corner: Vector2, _points: PackedVector3Array, _districts: PackedVector2Array, _colors: PackedColorArray) -> void:
	pass


func _bank_heat(transforms: Array) -> PackedFloat32Array:
	var heat := PackedFloat32Array()
	for i in transforms.size():
		var origin: Vector3 = transforms[i].origin
		var point := Vector2(origin.x, origin.z)
		var corner := (point / TILE).floor() * TILE
		var tile: TerrainTile = _terrain_cache.get(corner)
		if not tile or tile.heat.is_empty():
			continue
		var local := point - corner
		var index := roundi(local.y) * (TILE + 1) + roundi(local.x)
		if heat.is_empty():
			heat.resize(transforms.size())
		heat[i] = tile.heat[index]
	return heat


func _terrain_mesh(corner: Vector2, nearby: Array[Rect2], band: int) -> TerrainTile:
	var points := PackedVector3Array()
	var colors := PackedColorArray()
	var tracks := PackedVector2Array()
	var districts := PackedVector2Array()
	var normals := PackedVector3Array()
	if _tile_indices.is_empty():
		_tile_indices = LAND._grid(TILE, TILE)
	var heights := PackedFloat32Array()
	for j in range(-1, TILE + 2):
		var blend := _blend(corner.y + j)
		var a := floori(blend)
		var b := mini(a + 1, _soil.size() - 1)
		var weight := smoothstep(0.29, 0.71, blend - a)
		var soil := _soil[a].lerp(_soil[b], weight)
		var road := _roads[a].lerp(_roads[b], weight)
		for i in range(-1, TILE + 2):
			var p := corner + Vector2(i, j)
			var bank := 100.0
			var lane := 100.0
			var plaza := 100.0
			for area in nearby:
				var offset := (p - area.get_center()).abs()
				var edge := offset - area.size * 0.5
				bank = minf(bank, maxf(edge.x, edge.y))
				if area.size.x == area.size.y:
					plaza = minf(plaza, maxf(edge.x, edge.y))
					lane = minf(lane, offset.length() * 0.37)
				elif area.size.x > area.size.y:
					lane = minf(lane, maxf(edge.x, offset.y))
				else:
					lane = minf(lane, maxf(offset.x, edge.y))
			var wave := sin(p.x * 0.82) * cos(p.y * 0.62) + 0.31 * sin(p.y * 2.4 + p.x)
			var shore := clampf((bank - 0.42 + wave * 0.24) * 0.78, 0, 1)
			var height := _elevation(p, shore, bank)
			heights.append(height)
			if i < 0 or i > TILE or j < 0 or j > TILE:
				continue
			tracks.append(Vector2(minf(lane, 4.), shore))
			districts.append(Vector2(a + weight, smoothstep(-1., 2., plaza)))
			var trail := smoothstep(3.21, 0.43, lane + wave * 0.62)
			var color := soil.lerp(road, trail)
			var light := clampf(0.92 + wave * 0.21 - shore * 0.48, 0.39, 1.26)
			points.append(Vector3(p.x, height, p.y))
			colors.append(Color(color.r * light, color.g * light, color.b * light))
	var tile := TerrainTile.new()
	if band == 2:
		tile.heat.resize(points.size())
	for j in TILE + 1:
		var molten := band == 2 and _district(corner.y + j - .5) == 2 and _district(corner.y + j + .5) == 2
		for i in TILE + 1:
			var n := (j + 1) * (TILE + 3) + i + 1
			var dx := heights[n - 1] - heights[n + 1]
			var dz := heights[n - TILE - 3] - heights[n + TILE + 3]
			normals.append(Vector3(dx, 2., dz).normalized())
			if molten:
				var lowest := minf(heights[n], minf(heights[n - 1], heights[n + 1]))
				lowest = minf(lowest, minf(heights[n - TILE - 3], heights[n + TILE + 3]))
				tile.heat[j * (TILE + 1) + i] = smoothstep(0., .26, WATER_LEVEL - lowest)
	_floor_zones(corner, points, districts, colors)
	for i in tile.heat.size():
		tile.heat[i] *= 1. + minf(0., districts[i].y)
		colors[i].a = 1. - tile.heat[i]
	var arrays := []
	arrays.resize(Mesh.ARRAY_MAX)
	arrays[Mesh.ARRAY_VERTEX] = points
	arrays[Mesh.ARRAY_NORMAL] = normals
	arrays[Mesh.ARRAY_COLOR] = colors
	arrays[Mesh.ARRAY_TEX_UV] = tracks
	arrays[Mesh.ARRAY_TEX_UV2] = districts
	arrays[Mesh.ARRAY_INDEX] = _tile_indices
	tile.ground.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays)
	if band == 2 or tile.ground.get_aabb().position.y > WATER_LEVEL + LAND.SHORE_MARGIN:
		return tile
	var shore_uv := PackedVector2Array()
	shore_uv.resize(points.size())
	for index in points.size():
		shore_uv[index] = Vector2(0., LAND.LEVEL + points[index].y - WATER_LEVEL)
		points[index].y = WATER_LEVEL
	normals.fill(Vector3.UP)
	arrays[Mesh.ARRAY_VERTEX] = points
	arrays[Mesh.ARRAY_NORMAL] = normals
	arrays[Mesh.ARRAY_COLOR] = null
	arrays[Mesh.ARRAY_TEX_UV] = shore_uv
	arrays[Mesh.ARRAY_TEX_UV2] = null
	arrays[Mesh.ARRAY_INDEX] = LAND._exposed(TILE, TILE, shore_uv, LAND.Layer.WATER)
	tile.pool = ArrayMesh.new()
	tile.pool.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, arrays)
	return tile


func _ground(root: Node3D, corner: Vector2, band: int, nearby: Array[Rect2]) -> void:
	if not _terrain_cache.has(corner):
		if _terrain_cache.size() >= TERRAIN_CACHE_LIMIT:
			_terrain_cache.erase(_terrain_cache.keys()[0])
		_terrain_cache[corner] = _terrain_mesh(corner, nearby, band)
	var tile := _terrain_cache[corner]
	var earth := MeshInstance3D.new()
	earth.mesh = tile.ground
	earth.material_override = materials.Ground
	earth.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	root.add_child(earth)
	if band != 2 and not tile.pool:
		return
	var water := MeshInstance3D.new()
	if band == 2:
		water.mesh = PlaneMesh.new()
		water.mesh.size = Vector2.ONE * TILE
		water.material_override = materials.Lava
		water.position = Vector3(corner.x + TILE / 2, WATER_LEVEL, corner.y + TILE / 2)
	else:
		water.mesh = tile.pool
		water.material_override = materials.Pool
		water.extra_cull_margin = .03
	water.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	root.add_child(water)


func _rim_rock(p: Vector2, band: int, size: float, angle: float, base: float) -> void:
	var seam := sin(p.x * .71 + p.y * .62) * cos(p.y * .41 - p.x * .23)
	var crest := smoothstep(-.48, .63, seam)
	var depth := lerpf(.24, .0, crest)
	place("Slate" if band > 1 else "Stone", p.x, p.y, size, angle, base - depth * size)


func _wilds(corner: Vector2, band: int, nearby: Array[Rect2]) -> void:
	for i in 14:
		for j in 14:
			var p := corner + Vector2(i + rng.randf(), j + rng.randf()) * (TILE / 14.0)
			if contains(scatter, p):
				continue
			var nearest := 100.0
			var path := 100.0
			for area in nearby:
				var dist := (p - area.get_center()).abs()
				var edge := dist - area.size / 2
				nearest = minf(nearest, maxf(edge.x, edge.y))
				if area.size.x == area.size.y:
					path = minf(path, dist.length() * 0.49)
				elif area.size.x > area.size.y:
					path = minf(path, maxf(edge.x, dist.y))
				else:
					path = minf(path, maxf(edge.y, dist.x))
			var roll := rng.randf()
			var angle := rng.randf() * TAU
			var scale_factor := rng.randf_range(0.67, 1.27)
			if nearest > 0.8:
				if nearest > 10 or roll < 0.21:
					continue
				var kind: String = SHORES[band][rng.randi() % 6]
				var y := -0.43
				if kind == "Skiff":
					if roll > 0.46:
						continue
					y = -0.348
				elif kind == "Column":
					scale_factor *= 1.31
				place(kind, p.x, p.y, scale_factor, angle, y)
			elif nearest > -0.76:
				_rim_rock(p, band, scale_factor * .74, angle, -.31)
			elif path > 2.11 and roll > 0.39:
				var kind: String = DETAILS[band][rng.randi() % 5]
				if _approach_clearance(p) < APPROACH_HALF_WIDTH:
					continue
				place(
					kind,
					p.x,
					p.y,
					scale_factor * (0.47 if band == 3 or kind == "Coral" else 0.59),
					angle
				)
			elif roll < 0.19:
				place("Litter" if band == 1 else "Pebbles", p.x, p.y, scale_factor * 0.52, angle)


func _ring(radius: float, width: float, tint: Color) -> MeshInstance3D:
	var ring := MeshInstance3D.new()
	var mesh := TorusMesh.new()
	mesh.inner_radius = radius - width
	mesh.outer_radius = radius + width
	mesh.rings = 40
	mesh.ring_segments = 5
	var paint := StandardMaterial3D.new()
	paint.albedo_color = tint
	paint.emission_enabled = true
	paint.emission = tint
	paint.emission_energy_multiplier = 0.71
	paint.metallic = 0.56
	mesh.material = paint
	ring.mesh = mesh
	ring.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	ring.visibility_range_end = 29
	return ring


func _sphere(p: Vector3) -> void:
	var frame := Node3D.new()
	add_child(frame)
	frame.position = p
	for i in 3:
		var ring := _ring(0.51 + i * 0.13, 0.025, Color("76eff2" if i == 1 else "e7a547"))
		ring.rotation = Vector3(0.64 * i, 0, 0.91 * i)
		frame.add_child(ring)
	_globes.append(frame)


# The brass conch flares up from a pair of low carved stone supports.
func _horn(p: Vector3) -> void:
	var brass := StandardMaterial3D.new()
	brass.albedo_color = Color("df983a")
	brass.metallic = 0.66
	brass.roughness = 0.34
	brass.cull_mode = BaseMaterial3D.CULL_DISABLED
	var step := Vector3(0.73, 0.46, 0.36).normalized()
	var axis := Vector3.UP.cross(step).normalized()
	var orientation := Basis(axis, acos(step.y))
	var start := p + Vector3(-0.68, 0.68, -0.29)
	var widths := [0.082, 0.083, 0.149, 0.287, 0.579]
	for i in 4:
		var segment := MeshInstance3D.new()
		var tube := CylinderMesh.new()
		tube.height = 0.538
		tube.bottom_radius = widths[i]
		tube.top_radius = widths[i + 1]
		tube.cap_top = false
		tube.cap_bottom = i == 0
		tube.radial_segments = 14
		tube.material = brass
		segment.mesh = tube
		segment.visibility_range_end = 28
		segment.transform = Transform3D(orientation, start + step * 0.538 * (i + 0.5))
		add_child(segment)
		var rim := _ring(widths[i + 1], 0.035, Color("eaaf49"))
		rim.transform = Transform3D(orientation, start + step * 0.538 * (i + 1))
		add_child(rim)
	for i in [0.36, 1.31]:
		var base: Vector3 = start + step * i
		var support := prop("Column", base.x, base.z)
		support.scale = Vector3(0.24, base.y / support.mesh.get_aabb().size.y, 0.24)


func _rescue_cage(p: Vector3) -> Node3D:
	var cage := Node3D.new()
	add_child(cage)
	cage.position = p
	var mesh := CylinderMesh.new()
	mesh.height = 2.32
	mesh.top_radius = 0.032
	mesh.bottom_radius = 0.055
	mesh.radial_segments = 6
	var steel := StandardMaterial3D.new()
	steel.albedo_color = Color("906a53")
	steel.metallic = 0.61
	mesh.material = steel
	for j in 9:
		var bar := MeshInstance3D.new()
		bar.mesh = mesh
		bar.position = Vector3(sin(j * TAU / 9.0) * 0.86, 1.16, cos(j * TAU / 9.0) * 0.86)
		bar.visibility_range_end = 26
		cage.add_child(bar)
	for h in [0.11, 0.38, 2.17, 2.32]:
		var band := _ring(0.873, 0.043, Color("b68243"))
		band.position.y = h
		cage.add_child(band)
	return cage


func _broken_shelf(marker: Dictionary, at: Vector3) -> void:
	const Carving := preload("res://wild_carving.gd")
	var wood := Carving.new("archive driftwood")
	for i in 4:
		var x := -.77 + i * .29
		var height := [.93, .68, .54, .5][i] as float
		wood.slab(Vector3(x, height * .5, -.27), Vector3(.278, height, .068), "503128")
		wood.beam(Vector3(x - .07, height, -.27), Vector3(x + .02, height + .13, -.27), .05, "996038", .003, 4)
	for side: float in [-1., 1.]:
		var x := .84 * side
		var height := .98 if side < 0. else .49
		wood.slab(Vector3(x, height * .5, 0.), Vector3(.11, height, .61), "482722")
		for y: float in [.07, .42]:
			wood.slab(Vector3(x, y, .0), Vector3(.137, .06, .64), "a76a35")
			wood.beam(Vector3(x, y, .32), Vector3(x, y, .34), .022, "e4be6b")
	wood.slab(Vector3(0., .11, 0.), Vector3(1.62, .075, .55), "764832")
	wood.slab(Vector3(.04, .512, .0), Vector3(1.66, .08, .57), "895034")
	wood.slab(Vector3(.04, .51, .292), Vector3(1.68, .043, .021), "c1894a")
	wood.slab(Vector3(.98, .246, -.03), Vector3(.75, .073, .52), "6a3928", .16, -.64)
	for i in 9:
		var x := -.68 + .148 * i
		var height := wood.rng.randf_range(.22, .31)
		var color: String = ["6c2231", "28495e", "1c5959", "a64f2a"][i % 4]
		wood.slab(Vector3(x, .15 + height * .5, .064), Vector3(.132, height, .41), color)
		for y: float in [.19, height + .1]:
			wood.slab(Vector3(x, y, .274), Vector3(.125, .022, .018), "e5b965")
	var shelf := MeshInstance3D.new()
	shelf.mesh = wood.finish()
	shelf.material_override = materials.Wood
	shelf.position = at
	shelf.rotation.y = -.23
	shelf.visibility_range_end = 30.
	_scenery(shelf)
	marker.shelf = shelf
	var glass := Carving.new("reefglass")
	glass.crag(Vector3.ZERO, Vector3(.197, .62, .148), ["034839", "0fbe87", "19e09e", "aeffda"], 5, .09)
	var shard := MeshInstance3D.new()
	shard.mesh = glass.finish()
	var polish := StandardMaterial3D.new()
	polish.vertex_color_use_as_albedo = true
	polish.roughness = .12
	polish.metallic = .23
	polish.emission_enabled = true
	polish.emission = Color("058551")
	polish.emission_energy_multiplier = 1.6
	shard.material_override = polish
	shard.position = at + Vector3(.11, .578, .02)
	shard.visibility_range_end = 30.
	_scenery(shard)
	marker.shard = shard
	var light := OmniLight3D.new()
	light.light_color = Color("4bffbc")
	light.light_energy = 1.35
	light.omni_range = 2.35
	light.position = Vector3(0., .33, .27)
	shard.add_child(light)


func _restored_lamp(kind: String, x: float, z: float, tint: Color) -> MeshInstance3D:
	var post := prop(kind, x, z)
	var beacon := kind == "Beacon"
	var glow := _place_lamp(post.position + Vector3.UP * (2.12 if beacon else 1.96), tint, 1.15 if beacon else 3.15, true)
	glow.reparent(post)
	return post


func _landmark(site: Dictionary) -> void:
	var x: float = site.x
	var z: float = site.z
	var band := _district(z)
	var center := Vector3(x, 0, z)
	var marker: Dictionary = {"position": center}
	_markers[site.id] = marker
	var motif: String = SYMBOLS[band]
	# Leave the target circle and through roads clear. The three north
	# approaches open onto an offset station beside the central causeway.
	var side := 3.16 if site.prop in ["station", "bridge"] else 0.0
	if site.id == "cf09":
		side = -side
	elif site.prop in ["signal", "rescue", "salvage"]:
		side = -1.34 if band == 1 else 2.22
	elif site.prop == "bridge":
		scatter.append(Rect2(x - 8, z - 2, 16, 4))
	scatter.append(Rect2(x - 4.6, z - 4.3, 9.2, 7.5))
	place(motif, x, z, 1.63 if site.prop == "boss" else 0.92, 0, 0.015)
	if CREWS.has(site.id):
		var near: bool = site.prop == "rescue"
		var person := {
			"id": site.id + "_-2",
			"x": x + side if near else x - 2.26 if side >= 0 else x + 2.26,
			"z": z - 2.02 if near else z - 1.76,
			"model": CREW_ROLES.get(site.id, "Trader")
		}
		residents.populate(CREWS[site.id], [person], [])
		marker.actor = residents.locals.back()
		marker.home = marker.actor.home
	match site.prop:
		"exit", "return", "archive":
			var prism := center + (Vector3(-2.32, 0., .96) if site.prop == "exit" else Vector3.FORWARD * 2.51)
			place("Prism", prism.x, prism.z, 1.14, 0)
			_sphere(prism)
			lamp(x, z, Color("70e7ff"), 4)
		"camp":
			if site.id == "cf01":
				_mount_bell({"id": site.id, "x": x + 1.87, "z": z - .58, "tone": .52})
			place("Banner", x + 2.52, z - 2.94, 1.02, 0)
			place("Kettle", x + 2.46, z - 1.77, 1, 0)
			marker.lights = []
			for j in 3:
				var bx := x + (j - 1) * 1.17
				place("Flag2", bx, z - 2.62, 1, 0, 0.014)
				marker.lights.append(_restored_lamp("Beacon", bx, z - 2.62, Color("ffab55")))
		"rescue":
			marker.cage = _rescue_cage(marker.home)
			for dx in [-1.94, 1.94]:
				var bowl := place("Spirit", x + side + dx, z - 2.36, 0.84, 0)
				_place_lamp(bowl * Vector3(0., 1.96, 0.), Color(LIGHTS[band]), 2.8, true)
		"station", "watch":
			place(
				"Spring" if site.prop == "station" else "Banner", x + side + 0.23, z - 2.54, 1.05, 0
			)
			var beacon := place("Beacon", x + side + 1.64, z - 3.51, 0.94, 0)
			place("Elixirs", x + (2.39 if side >= 0 else -2.39), z - 1.24, 1, 0)
			_place_lamp(beacon * Vector3(0., 2.12, 0.), Color(LIGHTS[band]), 3.1, true)
		"gate":
			marker.damaged = prop("Arch", x, z - 3.23)
			marker.fixed = prop("Arcade", x, z - 3.23)
			marker.damaged.material_override = _facades.Arch
			marker.fixed.material_override = _facades.Arcade
			for i in [-1, 1]:
				place("Column", x + 2.73 * i, z - 2.71, 1.19, 0)
			lamp(x, z - 2, Color(LIGHTS[band]), 3.15)
		"bridge":
			marker.fixed = Node3D.new()
			marker.fixed.hide()
			marker.boards = []
			add_child(marker.fixed)
			for i in range(-3, 4):
				for j in [-1, 1]:
					var board := prop("Planks", x + i * 2.04, z + j * 0.68)
					board.position.y = -0.076
					board.scale = Vector3.ONE * 1.02
					board.material_override = _bridge_finish
					if abs(i) <= 1:
						board.reparent(marker.fixed, false)
						marker.boards.append(board)
					else:
						footing.place(board.mesh, board.transform, false)
			for i in [-1, 1]:
				place("Watch", x + 3.48 * i, z - 4.66, .5, 0)
			marker.damaged = prop("Cache", x + side, z - 2.37)
			_restored_lamp("Spirit", x + side, z - 2.37, Color(LIGHTS[band])).reparent(marker.fixed, false)
		"forge":
			place("Anvil", x + 2.16, z - 1.98, 1, 0.5)
			marker.fixed = _restored_lamp("Ember", x, z - 2.37, Color(LIGHTS[band]))
			marker.damaged = prop("Ore", x, z - 2.37)
		"signal":
			_horn(Vector3(x + side, 0, z - 2.37))
			marker.fixed = _restored_lamp("Spirit", x + side - 1.87, z - 2.37, Color(LIGHTS[band]))
		"salvage":
			if site.id == "cf06":
				place("SunkenWinch", x - 1.6, z - 2.45, 1., -.3)
				place("Cache", x + .83, z - 2.38, 1.18, -.19)
				place("Track", x - 1.6, z - 3.2, 1., 0., -.046)
			else:
				var sluice := place("SlagSluice", x + side, z - 2.46, 1., 0.)
				place("Cache", x + .04, z - 2.49, 1.16, .17)
				place("Ore", x + side, z - 1.03, .58, .44)
				var fire := _place_lamp(sluice * Vector3(0., 1.05, .48), Color("ff7733"), 1.12)
				fire.set_param(Light3D.PARAM_RANGE, 2.55)
		"escort", "crossing":
			place("Banner", x - 2, z - 2.12, 1, 0)
			place("Skiff" if site.prop == "crossing" else "Bushel", x + 1.09, z - 2.69, 1, 0.31)
		"boss":
			_broken_shelf(marker, center + Vector3(.78, 0., -1.24))
			scatter.append(Rect2(x - 7, z - 7, 14, 14))
			for i in 8:
				var d := Vector2.from_angle(TAU * i / 8)
				var p := Vector2(x, z) + d * 9.2
				place("Seal", p.x, p.y, 0.41, 0, 0.023)
				if i % 2:
					place("Rune", p.x, p.y, 0.94, 0)
					lamp(p.x, p.y, Color("83dfff"), 4.2)
			for i in [-1, 1]:
				place("Sanctuary", x + 6.4 * i, z - 15.73, 1.23, 0)
			place("Arch", x, z - 15.4, 1.51, 0)


func _route(way: Dictionary) -> void:
	var center := Vector2(way.x, way.z)
	var along := Vector2.RIGHT if way.w > way.d else Vector2.DOWN
	var side := along.orthogonal()
	var yaw := PI / 2 if way.w > way.d else 0.0
	# Four pairs of lamps mark the approach through each causeway.
	for t in [-19, -7, 7, 19]:
		var p := center + along * float(t)
		var band := _district(p.y)
		for sign_side in [-1, 1]:
			var post := p + side * float(sign_side) * 4.91
			var light: String = ["Spirit", "Beacon", "Ember", "Spirit"][band]
			var pose := place(light, post.x, post.y, 0.95, yaw)
			place("Flag1", post.x, post.y, 1, 0, 0.011)
			var source := pose * Vector3(0., 2.12 if light == "Beacon" else 1.96, 0.)
			var glow := _place_lamp(source, Color(LIGHTS[band]), 2.34, true)
			glow.distance_fade_begin = 13.
			glow.distance_fade_length = 5.
		if absi(t) == 19:
			place(SYMBOLS[band], p.x, p.y, 0.51, 0, 0.012)
	for i in range(-12, 13):
		var p := center + along * i * 1.96
		var band := _district(p.y)
		if band == 1:
			place("Planks", p.x, p.y, 1, PI * .5 - yaw, -0.089)
		elif band == 3:
			place("Flag1", p.x, p.y, 1, yaw, 0.001)
			place("Flag0", p.x + along.x * 0.98, p.y + along.y * 0.98, 1, yaw, 0.001)
		for sign_side in [-1, 1]:
			var edge := p + side * float(sign_side) * 5.43
			place(
				"Slate" if band > 1 else "Stone",
				edge.x,
				edge.y,
				rng.randf_range(0.66, 1.39),
				rng.randf() * TAU,
				-0.46
			)
