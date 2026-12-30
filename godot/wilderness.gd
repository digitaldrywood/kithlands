extends "res://frontier.gd"
## The Far Roads share the streamed kit with the Confluence. The coast becomes
## upland scree and forest ridges as the route climbs inland.
const EARTH_TONES := ["617e57", "686e34", "69402f", "a4b5bf", "72583b"]
const TRACKS := ["cab592", "946435", "a9724c", "767b89", "af885a"]
const GROVES := [
	["Alder", "Reeds", "Kelp", "Rosewood", "Maple", "Reeds"],
	["Alder", "Fir", "Maple", "Fir", "Rosewood", "Fern"],
	["Basalt", "Slate", "Basalt", "Cinder", "Azurite", "Basalt"],
	["Slate", "Frost", "Fir", "Frost", "Column", "Silverleaf"]
]
const VOICES := {
	"Spring": ["45dcec", .68, .48],
	"Glowcaps": ["ffd356", .57, .60],
	"Anvil": ["ff7541", .49, .72],
}
var _tern_lights := {}
var _stations: Script:
	get:
		if not _stations:
			_stations = load("res://wild_stations.gd")
		return _stations
var station_meshes := {}
var canvas_litters := {}
var sight_flags := {}
var bellows: Array[Dictionary] = []
var windfall_snare: MeshInstance3D
var pressure_plates: Array[Dictionary] = []
var ember_cloth: MeshInstance3D
var picker_tree := Vector3.ZERO
var picker_brake := Vector3.ZERO
var picker: Dictionary
var dray_sled: MeshInstance3D
var dray_shelter: MeshInstance3D
var dray_reset: MeshInstance3D
var test_wagon: MeshInstance3D
var braking_strip: MeshInstance3D
var retry_strip: MeshInstance3D
var slate_roofs := {}
var duct_wicks: Array[MeshInstance3D] = []
var belay_loads := {}
var _reeds := preload("res://wild_reed.gd").new()
var coal_fire: Node3D
var relief_car: MeshInstance3D
var _sound_bearing: Node3D
var _sound_cove: Node3D
var _sound_moth: Node3D
var cistern_ladders := []
var drain_rim: MeshInstance3D
var drain_timer: MeshInstance3D
var rescue_props := []
var rig_scarf: MeshInstance3D
var rescue_boats := {}
var boat_lead: Node3D
var _rein := preload("res://long_rein.gd").new()
var _launch := preload("res://shoal_launch.gd").new()
var _boat := preload("res://reedboat.gd").new()
var _basin := preload("res://wild_basin.gd").new()
var _shelf := preload("res://wild_shelf.gd").new()
var _wood := preload("res://wild_wood.gd").new()
var _handline := preload("res://wild_handline.gd").new()
var _witnesses := {}
var _carvings := {}
var specimens := {}
var evidence := preload("res://road_props.gd").new()
var _sunwash: Node3D
var _passages := preload("res://wild_passages.gd").new()
var _growth := FastNoiseLite.new()


func setup(world: Dictionary, weather: Node3D) -> void:
	residents.elevation = footing.resident_height
	residents.keep_host_portraits = false
	add_child(residents)
	_world = world
	_weather = weather
	hide()
	if not world.has("wilderness"):
		return
	_boundary = _rectangle(world.wilderness)
	for area in world.areas:
		if area.get("id") == "shoal_run":
			_launch.channel = _rectangle(area)
			scatter.append(_launch.channel)
		elif area.get("wild"):
			_areas.append(_rectangle(area))
	for c in EARTH_TONES:
		_soil.append(Color(c).srgb_to_linear())
	for c in TRACKS:
		_roads.append(Color(c).srgb_to_linear())
	_passages.prepare(scatter, world.areas)
	_growth.seed = 443
	_growth.frequency = 0.078


func _outdoor_kinds() -> Array:
	return ["Planks"]


func _ground_family() -> int:
	return 2


func _district(z: float) -> int:
	return 4 if z >= 460. else clampi(floori((z - 120.) / 80.), 0, 3)


func _blend(z: float) -> float:
	return 3. + smoothstep(431., 462., z) if z >= 420. else clampf((z - 160.) / 80., 0, 3)


func _elevation(p: Vector2, shore: float, bank: float) -> float:
	if _launch.channel.has_point(p):
		return -1.15
	if _world.has("basin") and _rectangle(_world.basin).has_point(p):
		for lane in _world.basin.get("ferry", []):
			if _rectangle(lane).has_point(p):
				return -1.
		for bridge in _world.basin.bridges:
			if _rectangle(bridge).has_point(p):
				return -1.
		return -.022 - 1.15 * shore
	if bank < 0.35:
		return -0.022
	if _world.has("choir") and _rectangle(_world.choir).has_point(p):
		return -.022 - 1.24 * shore
	if _world.has("mint") and _rectangle(_world.mint).has_point(p):
		return -.022 - 1.24 * shore
	var ridge := smoothstep(0.35, 9.0, bank)
	var slope := _growth.get_noise_2dv(p)
	if _world.has("wood") and _rectangle(_world.wood).has_point(p):
		var gap := absf(p.y - 1790.) < 10. and absf(p.x) < 66.
		if gap:
			return -.022 - 1.34 * shore
		return -.022 + ridge * (2.2 + slope * 1.89)
	if p.y >= 646.:
		return -.022 - 1.24 * shore + ridge * maxf(0., slope - .22) * 5.
	if p.y >= 434.:
		# The aqueduct breaks into channels and steep salt escarpments.
		var terrace := smoothstep(.17, .39, slope + .32 * sin(p.x * .048 + p.y * .072))
		var delta := lerpf(-.93 * shore, ridge * (4.6 + slope * 2.1), terrace)
		var snow := ridge * (4.9 + 3.1 * slope) + shore * slope * .47
		return -.022 + lerpf(snow, delta, smoothstep(434., 458., p.y))
	var stone := ridge * (4.9 + 3.1 * slope) + shore * slope * 0.47
	var inlet := smoothstep(0.05, 0.31, slope + 0.42 * smoothstep(182, 224, p.y))
	return _passages.basin(p, bank, -0.022 + lerpf(-shore * 0.86, stone, inlet))


static func _gallery_margin(q: Vector3) -> float:
	var hall := minf(minf(q.x - 16., 32. - q.x), minf(q.z + 19., 4. - q.z))
	var path := minf(minf(q.x - 4., 25. - q.x), 4. - absf(q.z))
	return maxf(hall, path)


func _well_bounds() -> Rect2:
	if _world.has("wood") and _world.wood.has("bounds"):
		return _rectangle(_world.wood.bounds)
	return Rect2()


func sheltered(at: Vector3) -> bool:
	if _well_bounds().has_point(Vector2(at.x, at.z)):
		return true
	if not _boundary.has_point(Vector2(at.x, at.z)):
		return false
	for room: Dictionary in _passages._galleries.values():
		var pose: Transform3D = room.pose
		if _gallery_margin(pose.inverse() * at) >= 0.:
			return true
	return false


func _floor_zones(corner: Vector2, points: PackedVector3Array, districts: PackedVector2Array, colors: PackedColorArray) -> void:
	if _world.has("basin") and _rectangle(_world.basin).intersects(Rect2(corner, Vector2.ONE * TILE)):
		var marsh := _rectangle(_world.basin)
		var sedge := Color("76894d").srgb_to_linear()
		var moss := Color("435636").srgb_to_linear()
		var peat := Color("694b33").srgb_to_linear()
		for i in points.size():
			var pos := Vector2(points[i].x, points[i].z)
			if marsh.has_point(pos):
				var grass := sedge.lerp(moss, smoothstep(-.24, .39, _growth.get_noise_2dv(pos)))
				var bank := grass.lerp(peat, smoothstep(.06, .51, _growth.get_noise_2dv(pos * 1.77) - points[i].y))
				districts[i] = Vector2(1.5, -1.)
				colors[i] = Color(bank.r, bank.g, bank.b, colors[i].a)
	if _world.has("shelf") and _rectangle(_world.shelf).intersects(Rect2(corner, Vector2.ONE * TILE)):
		var cliffs := _rectangle(_world.shelf)
		var slate := Color("354451").srgb_to_linear()
		var stone := Color("8e9188").srgb_to_linear()
		var lichen := Color("6f7355").srgb_to_linear()
		for i in points.size():
			var pos := Vector2(points[i].x, points[i].z)
			if cliffs.has_point(pos):
				var coat := smoothstep(-.45, .45, _growth.get_noise_2dv(pos * 1.15))
				var color := slate.lerp(stone, coat).lerp(lichen, smoothstep(.05, .46, _growth.get_noise_2dv(pos * .52)))
				districts[i] = Vector2(1.5, -2.)
				colors[i] = Color(color.r, color.g, color.b, colors[i].a)
	if _world.has("wood") and _rectangle(_world.wood).intersects(Rect2(corner, Vector2.ONE * TILE)):
		var grove := _rectangle(_world.wood)
		var vault := _well_bounds().grow(.6)
		var shale := Color("29333c").srgb_to_linear()
		var silt := Color("546461").srgb_to_linear()
		var fern := Color("52612e").srgb_to_linear()
		var duff := Color("62432f").srgb_to_linear()
		var rut := Color("a27a4e").srgb_to_linear()
		for i in points.size():
			var pos := Vector2(points[i].x, points[i].z)
			if vault.has_point(pos):
				var rock := shale.lerp(silt, smoothstep(-.43, .41, _growth.get_noise_2dv(pos * .9)))
				districts[i] = Vector2(1.5, -2.)
				colors[i] = Color(rock.r, rock.g, rock.b, colors[i].a)
			elif grove.has_point(pos):
				var field := fern.lerp(duff, smoothstep(-.31, .26, _growth.get_noise_2dv(pos)))
				var lane := minf(absf(pos.x), absf(absf(pos.y - 1790.) - 20.))
				var clay := field.lerp(rut, 1. - smoothstep(1., 4.9, lane + _growth.get_noise_2dv(pos * 4.)))
				districts[i] = Vector2(1.5, -1.)
				colors[i] = Color(clay.r, clay.g, clay.b, colors[i].a)
	if _world.has("shoals") and _rectangle(_world.shoals).intersects(Rect2(corner, Vector2.ONE * TILE)):
		var shore := _rectangle(_world.shoals)
		var shingle := Color("867968").srgb_to_linear()
		var heath := Color("708850").srgb_to_linear()
		var salt := Color("c3b287").srgb_to_linear()
		for index in points.size():
			var pos := Vector2(points[index].x, points[index].z)
			if shore.has_point(pos):
				var strand := smoothstep(.18, .49, absf(_growth.get_noise_2dv(pos * .71)))
				var loam := shingle.lerp(heath, smoothstep(-.3, .42, _growth.get_noise_2dv(pos)))
				var sand := loam.lerp(salt, strand)
				districts[index] = Vector2(1.5, -1.)
				colors[index] = Color(sand.r, sand.g, sand.b, colors[index].a)
	if _world.has("choir") and _rectangle(_world.choir).intersects(Rect2(corner, Vector2.ONE * TILE)):
		var bounds := _rectangle(_world.choir)
		var coke := Color("322f32").srgb_to_linear()
		var brick := Color("954f34").srgb_to_linear()
		var bronze := Color("c08549").srgb_to_linear()
		for index in points.size():
			var p := Vector2(points[index].x, points[index].z)
			if not bounds.has_point(p):
				continue
			var rail := minf(absf(p.x), minf(absf(p.y - 1255.), absf(p.y - 1282.)))
			var bay := minf(absf(p.x), absf(absf(p.x) - 48.))
			var warm := smoothstep(1228., 1255., p.y) * (.52 + .44 * _growth.get_noise_2dv(p))
			var tint := coke.lerp(brick, warm * (1. - smoothstep(9., 18., bay)))
			tint = tint.lerp(bronze, .6 * (1. - smoothstep(.1, .82, absf(rail - 2.))))
			districts[index] = Vector2(1.5, -2.)
			colors[index] = Color(tint.r, tint.g, tint.b, colors[index].a)
	if _world.has("coal") and _rectangle(_world.coal).intersects(Rect2(corner, Vector2.ONE * TILE)):
		var bounds := _rectangle(_world.coal)
		var ash := Color("4b4540").srgb_to_linear()
		var loam := Color("956033").srgb_to_linear()
		var grass := Color("788342").srgb_to_linear()
		for index in points.size():
			var p := Vector2(points[index].x, points[index].z)
			if bounds.has_point(p):
				var tint := ash.lerp(loam, smoothstep(-.28, .28, _growth.get_noise_2dv(p)))
				var meadow := smoothstep(53., 68., -p.x) * (1. - smoothstep(1085., 1100., p.y))
				tint = tint.lerp(grass, meadow * .82)
				districts[index].x = 1.65 - meadow * .65
				colors[index] = Color(tint.r, tint.g, tint.b, colors[index].a)
	if _world.has("mint") and _rectangle(_world.mint).intersects(Rect2(corner, Vector2.ONE * TILE)):
		var bounds := _rectangle(_world.mint)
		var slate := Color("67767b").srgb_to_linear()
		for index in points.size():
			var p := points[index]
			if bounds.has_point(Vector2(p.x, p.z)):
				districts[index] = Vector2(1.5, -2.)
				colors[index] = Color(slate.r, slate.g, slate.b, colors[index].a)
	for room: Dictionary in _passages._galleries.values():
		var pose: Transform3D = room.pose
		var center := pose * Vector3(17., 0., -7.)
		if not Rect2(corner, Vector2.ONE * TILE).grow(19.).has_point(Vector2(center.x, center.z)):
			continue
		var stone := Color({"cave": "625545", "mine": "513938", "vault": "7793ac"}[room.kind]).srgb_to_linear()
		var local := pose.inverse()
		for index in points.size():
			var q := local * points[index]
			var inside := smoothstep(-2., 1., _gallery_margin(q))
			if inside > 0.:
				colors[index] = colors[index].lerp(stone.darkened(.22 * absf(sin(q.x * .7 + q.z * .29))), inside)
				districts[index].y = lerpf(districts[index].y, -1., inside)


func _water_piers() -> PackedVector4Array:
	var piers := PackedVector4Array()
	for i in 4:
		var post: Vector3 = _stations.RELICS.pier(i)
		var center: Vector2 = _passages.ANCHORS.chapel + Vector2(post.x, post.z)
		piers.append(Vector4(center.x, center.y, .53, post.y - WATER_LEVEL))
	for item in _world.get("sunwash", {}).get("decor", []):
		if item[0] != "SunArch":
			continue
		for side in [-2.4, 2.4]:
			var center := Vector2(item[1], item[2]) + Vector2(side * item[3], 0.).rotated(-item[4])
			piers.append(Vector4(center.x, center.y, .49 * item[3], item[5] + 3.05 * item[3] - WATER_LEVEL))
	return piers


func _bind_piers() -> void:
	var piers := _water_piers()
	var bounds := Rect2(Vector2(piers[0].x, piers[0].y), Vector2.ZERO)
	for pier in piers:
		bounds = bounds.expand(Vector2(pier.x, pier.y))
	var origin := bounds.position.floor() - Vector2.ONE * 4.
	var extent := Vector2i(bounds.end.ceil() - origin) + Vector2i(4, 4)
	var field := Image.create_empty(extent.x, extent.y, false, Image.FORMAT_RGBA8)
	for pier in piers:
		var center := Vector2(pier.x, pier.y) - origin
		var cell := Vector2i(center)
		for y in range(cell.y - 2, cell.y + 3):
			for x in range(cell.x - 2, cell.x + 3):
				var offset := center - Vector2(x + .5, y + .5)
				if offset.length_squared() > 3.61:
					continue
				var old := field.get_pixel(x, y)
				if old.a > 0. and Vector2(old.r - .5, old.g - .5).length_squared() * 16. <= offset.length_squared():
					continue
				field.set_pixel(x, y, Color(.5 + offset.x * .25, .5 + offset.y * .25, pier.z, pier.w * .125))
	materials.Pool.set_shader_parameter("bed_area", Vector4(origin.x, origin.y, extent.x, extent.y))
	materials.Pool.set_shader_parameter("canopy_or_bed", ImageTexture.create_from_image(field))
	materials.Pool.set_shader_parameter("pier_field", true)


func prepare_arrival(frame: Dictionary, stations: Script = null) -> void:
	if stations:
		_stations = stations
	refresh(frame)
	_initialize_land()


func prepare_landing(at: Vector3) -> void:
	residents._approach_hosts(at)
	if not _world.has("sunwash") or at.z < WorldPacks.sunwash_entry(_world.sunwash):
		_stream_origin = Vector2.INF
		_load_tiles(Vector2i((Vector2(at.x, at.z) / TILE).floor()), 1)


func _initialize_land() -> void:
	_terrain_kit()
	_bind_piers()
	for block in _world.blocks:
		if block.get("house") == "RaftSnag":
			if _launch.channel.has_point(Vector2(block.x, block.z)):
				_launch.snag(self, block)
			continue
		if not block.get("wild") or block.get("delta"):
			continue
		if block.has("hunt"):
			evidence.workshop(self, block)
			scatter.append(_rectangle(block).grow(.4))
			continue
		var house := place(block.house, block.x, block.z, 0.81, block.yaw)
		var side := 1 if block.yaw == 0 else -1
		if block.house in ["Glasshouse", "Kiln"]:
			_door_banner(block, 1)
		else:
			place("Banner", block.x + 2.33, block.z + side * 2.3, 0.98, 0.16)
		if not _light_house(block.house, house):
			lamp(block.x, block.z + side * 2.8, Color(LIGHTS[_district(block.z)]), 3.6)
		scatter.append(_rectangle(block).grow(0.9))
	for item in _world.wilderness.decor + _world.get("crossing", {}).get("decor", []):
		if item[0] == "LanternWindow":
			evidence.window(self, item)
		else:
			var size: float = item[3]
			if item[0] in ["Frost", "Basalt"]:
				var gap := _approach_clearance(Vector2(item[1], item[2]))
				if gap < APPROACH_HALF_WIDTH:
					continue
				size *= smoothstep(APPROACH_HALF_WIDTH, 4.6, gap)
			place(item[0], item[1], item[2], size, item[4], item[5])
		scatter.append(Rect2(item[1] - 0.64, item[2] - 0.64, 1.28, 1.28))
	for site in _world.sites:
		if site.get("wild") and not site.get("delta"):
			_station(site)
	evidence.connect_foundry(self, _world.blocks)
	_flush_landmarks()
	_sync()


func _station(site: Dictionary) -> void:
	if site.id.begins_with("toll_pier_rein_"):
		_rein.station(self, site)
		return
	if _launch.channel.has_area() and _launch.station(self, site):
		return
	if site.kind == "utility":
		var kind: String = site.id.get_slice("_", 1)
		if not utilities.has(kind):
			utilities[kind] = UTILITIES[kind].new()
			utilities[kind].ground = footing
			add_child(utilities[kind])
		utilities[kind].place(site, materials.Wood)
		return
	if site.kind == "search":
		return
	if not site.has("prop"):
		site = site.duplicate()
		site.prop = "Reeds" if site.kind == "fish" else "Planks"
	var p := Vector2(site.x, site.z)
	var band := 1 if site.get("delta") else _district(site.z)
	if band == 4:
		var foundry: bool = (_world.has("coal") and _rectangle(_world.coal).has_point(p)) or (_world.has("mint") and _rectangle(_world.mint).has_point(p))
		band = 2 if foundry else 0
	scatter.append(Rect2(p - Vector2(2, 2), Vector2(4, 4)))
	if site.kind == "rest" and _world.has("almanac"):
		residents.roadside(_world.almanac, site)
	if site.id.ends_with("_inscription") and site.id.get_slice("_", 0) in _passages.TUNNELS:
		place(site.prop, site.x, site.z, .69, .41, -.06)
		if site.prop != "Rune":
			place("Rune", site.x, site.z - .57, .52, 0., .02)
		lamp(site.x, site.z, Color("ffcb77"), 1.72, 1.48)
		return
	if site.id == "toll_pier_basin_launch":
		_boat.mooring(self, site)
		return
	if site.id.begins_with("toll_pier_basin_") and site.prop == "Planks":
		_basin.place(self, site)
		return
	if site.id.begins_with("toll_pier_shelf_"):
		_shelf.place(self, site)
		return
	if site.id.begins_with("toll_pier_wood_"):
		_wood.place(self, site)
		return
	if site.id.begins_with("toll_pier_line_"):
		_handline.place(self, site)
		return
	if site.id == "salt_clerk":
		preload("res://wild_salt.gd").customs(self, site)
	if site.id.begins_with("toll_pier_rush_"):
		_reeds.place(self, site)
		return
	if site.id != "toll_pier_choir_tova" and site.id.begins_with("toll_pier_") and site.id.get_slice_count("_") >= 4:
		var station: Script = _stations.PIERS.get(site.id.get_slice("_", 2))
		if station:
			station.place(self, site)
			return
	if site.id == "toll_pier_relief" or (site.id.begins_with("toll_pier_ice_") and site.prop == "Planks"):
		_tern_station(site)
		return
	if site.prop.begins_with("Road"):
		evidence.mount(self, site)
	elif site.prop == "npc":
		var actor := {
			"id": site.id,
			"kind": site.kind,
			"prop": site.prop,
			"x": site.x,
			"z": site.z - 0.87,
			"model": site.get("model", "Trader" if site.kind == "merchant" else "Warden")
		}
		if site.id in ["toll_pier_basin_westfloat", "toll_pier_basin_eastfloat"]:
			residents.populate(site.race, [actor], [])
			_boat.mooring(self, site)
			return
		residents.road_host(site.race, actor)
		if site.id in ["wood_berna", "shelf_tomas"]:
			_whale_bench(site, 1 if site.id == "wood_berna" else 2)
		if site.kind == "merchant":
			place("Bushel", site.x + 1.2, site.z - 0.7, 0.8, 0.1)
			place("Elixirs", site.x + 1, site.z + 0.1, 1, 0.4)
		else:
			place(SYMBOLS[band], site.x, site.z, 0.83, 0.0, 0.017)
	elif site.resource or site.kind == "secret":
		var model: String = _world.get("specimens", {}).get(site.id, "")
		if specimens.has(model):
			library[model] = specimens[model]
		else:
			model = site.prop
		harvest[site.id] = prop(model, site.x, site.z - 0.46)
		if site.kind == "secret":
			_watch_chest(site.id, harvest[site.id])
		preload("res://harvest_contact.gd").attach(harvest[site.id])
	elif site.get("crossing", false) and VOICES.has(site.get("emblem", site.prop)):
		_witness(site, band)
	elif site.prop == "Arch":
		place("Arch", site.x, site.z - 1.3, 0.83, 0)
		for sign_x in [-1, 1]:
			place("Spirit", site.x + 1.78 * sign_x, site.z - 1, 1, 0)
	elif site.prop == "Skiff":
		_landing(site, band)
	elif site.kind == "rest":
		var kettle := place("Kettle", site.x - 1.18, site.z - 1.44, 1, 0)
		preload("res://settlement_architecture.gd").hearth(self, site.id, kettle)
		var bowl := place("Ember", site.x, site.z - 1, 0.82, 0)
		_place_lamp(bowl * Vector3(0., 1.96, 0.), Color("ff963c"), 2.83)
		place("Bushel", site.x + 1.13, site.z - 1.2, 0.91, 0.23)
	else:
		place(site.prop, site.x, site.z - 1.27, 1.26, 0)
		for sign_x in [-1, 1]:
			place("Column", site.x + 1.84 * sign_x, site.z - 1.18, 0.73, 0)
		place(SYMBOLS[band], site.x, site.z, 0.64, 0, 0.018)
	if site.prop == "npc":
		lamp(site.x + .76, site.z + .39, Color(LIGHTS[band]), .82, 2.78)
	elif not site.resource and site.kind not in ["secret", "rest"]:
		var energy := 1.33 if site.prop.begins_with("Road") else 2.83
		lamp(site.x, site.z - 0.64, Color(LIGHTS[band]), energy)


func _witness(site: Dictionary, band: int) -> void:
	const Casting = preload("res://rime_chimes.gd")
	var bell := site.has("emblem")
	var model: String = site.get("emblem", site.prop)
	var voice: Array = VOICES[model]
	var tint: String = voice[0]
	var frame := MeshInstance3D.new()
	frame.position = Vector3(site.x, 0., site.z - 1.3)
	frame.position.y = footing.height(frame.position)
	_scenery(frame)
	var carving = Casting.new(site.id)
	if bell:
		frame.mesh = carving.vault_frame(tint)
		_hang_bell(frame, site.id, Vector3.UP * 1.98, voice[1], tint)
		carving = Casting.new(site.id)
	else:
		place(model, site.x, site.z - 1.27, 1.06, 0.)
		frame.material_override = materials.Craft
		frame.visibility_range_end = 36.
	var crest := MeshInstance3D.new()
	crest.mesh = carving.witness_mount(tint, not bell)
	crest.material_override = materials.Craft
	crest.visibility_range_end = 36.
	frame.add_child(crest)
	var mark := MeshInstance3D.new()
	mark.mesh = Casting.new(site.id).witness_inlay(model)
	mark.visibility_range_end = 36.
	mark.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var enamel := StandardMaterial3D.new()
	enamel.albedo_color = Color(tint)
	enamel.emission_enabled = true
	enamel.emission = Color(tint)
	mark.material_override = enamel
	frame.add_child(mark)
	var rays := MeshInstance3D.new()
	rays.mesh = Casting.new(site.id).witness_rays()
	rays.visibility_range_end = 36.
	rays.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var gold := StandardMaterial3D.new()
	gold.albedo_color = Color("ffbf4f")
	gold.emission_enabled = true
	gold.emission = Color("ffad32")
	rays.material_override = gold
	rays.visible = false
	frame.add_child(rays)
	_witnesses[site.id] = {"rays": rays, "enamel": enamel, "pitch": voice[2], "lit": null}
	place(SYMBOLS[band], site.x, site.z, .7, 0., .018)


func _light_witnesses(lit: Array) -> void:
	for id in _witnesses:
		var witness: Dictionary = _witnesses[id]
		var active := lit.has(id)
		if witness.lit != active:
			witness.lit = active
			witness.rays.visible = active
			witness.enamel.emission_energy_multiplier = 3.4 if active else .17
		if still_apparatus and _vault_bells.has(id) and _vault_bells[id].get("swing"):
			ring_bell(id)
			_vault_bells[id].erase("swing")


func sound_witness(id: String) -> float:
	if not _witnesses.has(id):
		return 0.
	ring_bell(id)
	return _witnesses[id].pitch


func _landing(site: Dictionary, band: int) -> void:
	const Cradle := preload("res://skiff_cradle.gd")
	var origin := Vector3(site.x, 0., site.z)
	scatter.append(Rect2(site.x - 4.86, site.z - 3.89, 6.21, 4.64))
	var boat := origin + Cradle.BOAT
	place("Skiff", boat.x, boat.z, 1., PI * .5, boat.y)
	place("Planks", site.x + .2, site.z + .15, .94, 0., -.087)
	for i in 3:
		place("Planks", site.x - 1.65, site.z + .15 - i * 1.25, .94, 0., -.087)
	place("Banner", site.x - 1.57, site.z - 3.2, .84, .11)
	var frame := MeshInstance3D.new()
	frame.name = site.id + "_cradle"
	frame.mesh = Cradle.new(site.id).build(band)
	frame.material_override = materials.Craft
	frame.position = origin + Vector3.UP * footing.height(origin)
	frame.visibility_range_end = 38.
	frame.visibility_range_end_margin = 4.
	preload("res://harvest_contact.gd").attach(frame)
	_scenery(frame)


func _tern_station(site: Dictionary) -> void:
	var c := preload("res://wild_carving.gd").new(site.id)
	var at := Vector3(site.x, 0., site.z)
	at.y = footing.height(at)
	for i in 5:
		c.slab(Vector3(0., .08, -.38 - i * .25), Vector3(2.25, .115, .234), "95623e" if i % 2 else "865638")
	for x in [-.95, .95]:
		c.beam(Vector3(x, 0., -.45), Vector3(x, 1., -.45), .112, "583528")
		for i in 3:
			c.beam(Vector3(x, .71 + i * .061, -.45), Vector3(x, .76 + i * .061, -.45), .135, "debc81")
	match site.id:
		"toll_pier_relief":
			c.slab(Vector3(0., 1.18, -1.15), Vector3(1.8, .84, .14), "55372b")
			for x in [-.72, .72]:
				c.beam(Vector3(x, .1, -1.15), Vector3(x, 1.72, -1.15), .081, "835233")
				c.beam(Vector3(x, .1, -.51), Vector3(x, .59, -.51), .12, "785339")
				c.beam(Vector3(x, .57, -.51), Vector3(x, .65, -.51), .28, "c99454")
			for i in 3:
				var x := (i - 1) * .48
				c.slab(Vector3(x, 1.18, -1.06), Vector3(.392, .59, .045), "efdbaa")
				c.slab(Vector3(x, 1.39, -1.026), Vector3(.106, .096, .05), "af4029")
				for j in 3:
					c.slab(Vector3(x, 1.25 - j * .094, -1.026), Vector3(.27, .027, .025), "634936")
		"toll_pier_ice_spar":
			c.beam(Vector3(-.8, .18, -.96), Vector3(.7, 2.25, -.96), .23, "824324", .16)
			for y in [.9, 1.15]:
				var band := Vector3(-.8 + (y - .18) * .72, y, -.96)
				c.beam(band, band + Vector3(.09, .125, 0.), .238, "ecb04a")
			for i in 4:
				var top := Vector3(.56 + .08 * i, 2.18, -.94)
				c.beam(top, top + Vector3(.19, .25 + i % 2 * .21, 0.), .064, "ffdd98", .012)
		"toll_pier_ice_mill":
			c.beam(Vector3(0., .13, -1.), Vector3(0., 3.1, -1.), .09, "643f29")
			c.beam(Vector3(-1., 2.64, -1.), Vector3(1., 2.64, -1.), .056, "dcb365")
			for i in 3:
				c.rope(Vector3(0., 2.57 - i * .2, -1.), Vector3(-1.55, 2.3 - i * .2, -1.19), .12, .075, "ce5137" if i != 1 else "f6cd78")
		"toll_pier_ice_blind":
			for i in 6:
				c.slab(Vector3(0., .26 + i * .26, -1.31), Vector3(2.1, .228, .17), "68554a" if i % 2 else "896851")
			for i in 4:
				c.crag(Vector3(-.8 + i * .35, .26, -.79), Vector3(.49, .84 - i * .16, .4), ["dce8e8", "bdccde", "fbfaff"])
		"toll_pier_ice_hinge", "toll_pier_ice_link", "toll_pier_ice_stove":
			c.slab(Vector3(0., .45, -.94), Vector3(1.7, .57, .78), "45424a")
			c.slab(Vector3(0., .75, -.94), Vector3(1.55, .08, .68), "ff632a" if site.id.ends_with("stove") else "538096")
			c.beam(Vector3(-.93, 1., -.45), Vector3(.93, 1.96, -.45), .07, "443632")
			for i in 3:
				var center := Vector3(-.52 + i * .52, .97 + i * .27, -.45)
				for k in 10:
					var a := TAU * k / 10.
					var b := TAU * (k + 1) / 10.
					c.beam(center + Vector3(.15 * cos(a), .246 * sin(a), 0.), center + Vector3(.15 * cos(b), .246 * sin(b), 0.), .047, "b0b6b7")
		"toll_pier_ice_wills", "toll_pier_ice_press", "toll_pier_ice_wax":
			for x in [-.71, .71]:
				c.slab(Vector3(x, .52, -.91), Vector3(.14, .84, .82), "513227")
			c.slab(Vector3(0., .94, -.91), Vector3(1.95, .13, .92), "76422c")
			for x in [-.42, .42]:
				c.slab(Vector3(x, 1.02, -.91), Vector3(.56, .047, .7), "ebd19b", x * .23)
				c.beam(Vector3(x, 1.043, -.72), Vector3(x, 1.09, -.72), .096, "a8211c")
			if site.id.ends_with("press"):
				c.slab(Vector3(0., 1.49, -1.28), Vector3(.22, 1., .19), "343438")
				c.beam(Vector3(-.74, 2.27, -.86), Vector3(.54, 1.47, -.86), .073, "aa7044")
				c.beam(Vector3(.42, 1.11, -.86), Vector3(.42, 1.56, -.86), .19, "ca8e41", .055)
			elif site.id.ends_with("wax"):
				for i in 5:
					c.beam(Vector3(.08, 1.05 + i * .12, -.89), Vector3(.08, 1.16 + i * .12, -.89), .26, "ffc451" if i % 2 else "ce8732")
		"toll_pier_ice_shed":
			for i in 4:
				var base := Vector3(-.52 + .34 * i, .18, -1.16)
				c.beam(base, base + Vector3.UP * 1.94, .046, "edbf7e")
				c.slab(base + Vector3.UP * 1.81, Vector3(.226, .63, .068), "86523a", -.33)
				c.slab(base + Vector3.UP * 1.98, Vector3(.23, .088, .071), "93c5b5", -.33)
			c.slab(Vector3(0., 1., -1.07), Vector3(2., .123, .155), "4b332d")
		"toll_pier_ice_reed":
			c.beam(Vector3(-.95, .68, -.45), Vector3(.95, .68, -.45), .16, "472b21")
			for j in 16:
				c.beam(Vector3(-.8 + .1 * j, .68, -.45), Vector3(-.703 + .1 * j, .68, -.45), .395, "c49d5f", .39, 14)
			c.beam(Vector3(.95, .7, -.45), Vector3(.95, 1.82, -.76), .083, "536267")
			c.slab(Vector3(.95, 1.8, -.76), Vector3(.35, .15, .18), "c7412b")
		_:
			c.beam(Vector3(.94, .1, -.45), Vector3(.94, 2.65, -.45), .072, "553829")
			c.slab(Vector3(.64, 2.51, -.45), Vector3(.88, .115, .14), "996546")
			c.beam(Vector3(.42, 1.86, -.45), Vector3(.42, 2.47, -.45), .19, "393838", .09)
			c.beam(Vector3(.42, 1.96, -.45), Vector3(.42, 2.29, -.45), .2, "efb254")
			var light := OmniLight3D.new()
			light.light_color = Color("ffab4e")
			light.omni_range = 4.
			light.position = at + Vector3(.42, 2.12, -.45)
			light.light_energy = 2.
			add_child(light)
			_tern_lights[site.id] = light
	var shape := MeshInstance3D.new()
	shape.mesh = c.finish()
	shape.position = at
	shape.material_override = materials.Craft
	shape.visibility_range_end = 38.
	_scenery(shape)


func refresh(data: Dictionary) -> void:
	_progress = data
	if _initialized:
		_sync()


func _whale_bench(site: Dictionary, side: int) -> void:
	const Carving = preload("res://wild_carving.gd")
	const Salt = preload("res://wild_salt.gd")
	var at := Vector3(site.x + 1.78, 0., site.z - 1.)
	at.y = footing.height(at)
	var table := Carving.new("boatwright" + str(side))
	for x in [-.79, .79]:
		table.slab(Vector3(x, .41, 0.), Vector3(.137, 1.14, .81), "4f3224")
	for z in [-.38, 0., .38]:
		table.slab(Vector3(0., .94, z), Vector3(2.26, .16, .37), "9c6743")
	table.slab(Vector3(.32, 1.04, .39), Vector3(.62, .03, .28), "f1d5a6", -.18)
	table.beam(Vector3(.41, 1.05, .44), Vector3(.41, 1.09, .44), .078, "a43424")
	var head := Carving.new("whale_head")
	var tail := Carving.new("whale_tail")
	var y := Vector3.UP * 1.32
	var blue := "327685"
	var ivory := "f8deb0"
	head.beam(y + Vector3.LEFT * .91, y + Vector3.LEFT * .69, .12, blue, .296, 14)
	head.beam(y + Vector3.LEFT * .69, y, .296, blue, .237, 14)
	head.beam(y + Vector3(-.89, -.076, 0.), y + Vector3(-.67, -.124, 0.), .079, ivory, .185)
	head.beam(y + Vector3(-.67, -.124, 0.), y + Vector3.DOWN * .103, .185, ivory, .149)
	for z in [-1., 1.]:
		var eye := y + Vector3(-.61, .025, z * .286)
		head.beam(eye, eye + Vector3.BACK * z * .032, .052, "19222a", .04, 10)
		head.beam(y + Vector3(-.37, -.02, z * .23), y + Vector3(-.05, -.17, z * .46), .105, blue, .024)
	tail.beam(y, y + Vector3(.43, .02, 0.), .237, blue, .128, 14)
	tail.beam(y + Vector3(.43, .02, 0.), y + Vector3(.73, .33, 0.), .128, blue, .073, 12)
	for z in [-1., 1.]:
		tail.beam(y + Vector3(.73, .33, 0.), y + Vector3(.8, .38, z * .18), .077, blue, .122)
		tail.beam(y + Vector3(.8, .38, z * .18), y + Vector3(.95, .43, z * .39), .122, blue, .012)
	for x in [.27, .48]:
		table.beam(Vector3(x, 1., 0.), Vector3(x, 1.28, 0.), .057, "c4924a")
	Salt.add(self, table, at)
	_carvings[side] = [Salt.add(self, head, at), Salt.add(self, tail, at)]


func _sync() -> void:
	var belay: Dictionary = _progress.get("shoal_belay", {})
	var load_at := Vector2i(belay.get("side", 0), belay.get("phase", 0))
	for slot in belay_loads:
		belay_loads[slot].visible = slot == load_at
	var sights: Dictionary = _progress.get("shoal_sights", {})
	for site_id in canvas_litters:
		canvas_litters[site_id].visible = site_id == _progress.get("shoal_litter", "")
	for key: String in sight_flags:
		var side := 1 if key.begins_with("west") else 2
		var chosen := key.ends_with("outer") == (int(sights.get("lens", 0)) == 1)
		sight_flags[key].visible = chosen and (int(sights.get("checked", 0)) & side) != 0
	var home := int(_progress.get("whale_home", 0))
	for side in _carvings:
		_carvings[side][0].visible = side == home or (side == 1 and not _progress.get("whale_head", false))
		_carvings[side][1].visible = side == home or (side == 2 and not _progress.get("whale_tail", false))
	var skiff_at: String = _progress.get("skiff_at", "")
	for mooring in rescue_boats:
		if is_instance_valid(rescue_boats[mooring]):
			rescue_boats[mooring].visible = mooring == skiff_at
	if is_instance_valid(rig_scarf):
		rig_scarf.visible = _progress.get("rig_rescued", false)
	_shelf.mail(self, _progress.get("post", {}))
	_shelf.lift(_progress.get("shelf_tow", {}))
	_shelf.refresh(int(_progress.get("shelf_light", 0)), int(_progress.get("shelf_trade", 0)), int(_progress.get("shelf_shares", 0)), int(_progress.get("shelf_launch", 0)), int(_progress.get("shelf_pump", 0)))
	_rein.refresh(self, _progress.get("rein", {}))
	_wood.refresh(_progress.get("wood", {}))
	if _progress.has("lamps") or bellows:
		_stations.PIERS.choir.bellows(self, _progress.get("lamps", {}))
	_stations.PIERS.choir.refresh(self, _progress.get("cistern", {}))
	_handline.refresh(_progress.get("handline", {}))
	if is_instance_valid(windfall_snare):
		windfall_snare.visible = _progress.get("windfall_snare", false)
	if _progress.has("sow_pressure") or pressure_plates:
		_stations.PIERS.sow.pressure(self, _progress.get("sow_pressure", {}))
	_stations.PIERS.coal.refresh(self, _progress)
	_stations.PIERS.rescue.refresh(rescue_props, _progress.get("manifest", {}))
	for kind in utilities:
		utilities[kind].sync(_progress.get("utility", {}))
	if is_instance_valid(coal_fire):
		coal_fire.visible = _progress.get("lamp_lit", false)
	_reeds.shelter(int(_progress.get("hospice_roof", 0)))
	_stations.PIERS.choir.roof_choice(self, int(_progress.get("choir_roof", 0)))
	for id in _tern_lights:
		_tern_lights[id].visible = id == _progress.get("tern", "") or id == _progress.get("winter_berth", "")
	_outposts.still_flames(still_apparatus)
	_light_witnesses(_progress.get("crossing_lit", []))
	evidence.sync(_progress.get("quests", []))
	_refresh_harvest(_progress)


func follow(point: Vector3, visitors: Array[Rect2] = []) -> void:
	var p := Vector2(point.x, point.z)
	if not _show_region(p):
		return
	if not _initialized:
		_initialize_land()
	if _launch.channel.has_area() and is_instance_valid(boat_lead) and (_progress.has("launch") or _launch.boat.hull):
		_launch.follow(self, _progress.get("launch", {}), boat_lead, get_process_delta_time())
	if _progress.has("dray") or (dray_sled and dray_sled.visible):
		_stations.PIERS["load"].pull_dray(self, _progress.get("dray", {}), point)
	if _progress.has("night_crew") or (is_instance_valid(relief_car) and relief_car.visible):
		_stations.PIERS.coal.escort(self, _progress.get("night_crew", {}), get_process_delta_time())
	if _progress.has("wood"):
		_wood.follow_watch(self, point)
	if picker or _progress.has("coal_picker"):
		_stations.PIERS.coal.signal_picker(self, point, int(_progress.get("coal_picker", 0)))
	if test_wagon and (test_wagon.visible or _progress.has("choir_cart")):
		_stations.PIERS.choir.roll(self, _progress.get("choir_cart", {}), get_process_delta_time())
	for strip in duct_wicks:
		if strip.position.distance_squared_to(point) < 40. * 40.:
			var phase := Time.get_ticks_msec() * .012 + strip.position.x * 5.
			var draw := 2
			if _progress.has("choir_wicks"):
				draw = int(_progress.choir_wicks[0 if strip.position.x < 0. else 1])
			var wave := 0. if still_apparatus else sin(phase) * .085 + sin(phase * .57) * .042
			strip.rotation.x = 1.68 - draw * .39 + wave
	if not _sound_bearing and _progress.has("bearing"):
		_sound_bearing = preload("res://sound_bearing.gd").new()
		add_child(_sound_bearing)
		_sound_bearing.build(self)
	if _sound_bearing:
		_sound_bearing.follow(_progress.get("bearing", {}), get_process_delta_time())
	if not _sound_cove and _progress.has("cove"):
		_sound_cove = preload("res://sound_cove.gd").new()
		add_child(_sound_cove)
		_sound_cove.build(self)
	if _sound_cove:
		_sound_cove.follow(_progress.get("cove", {}), footing, get_process_delta_time())
	if not _sound_moth and _progress.has("moth"):
		_sound_moth = preload("res://sound_moth.gd").new()
		add_child(_sound_moth)
	if _sound_moth:
		_sound_moth.follow(_progress.get("moth", {}), footing, get_process_delta_time())
	if _world.has("basin") and _rectangle(_world.basin).has_point(p):
		if _basin.routes.is_empty():
			_basin.prepare(self, _world.basin)
			if _world.basin.has("ferry"):
				_boat.build(self, _world.basin)
		if is_instance_valid(boat_lead):
			_boat.follow(_progress.get("basin", {}), boat_lead, get_process_delta_time())
		_basin.update(_progress.get("basin", {}), get_process_delta_time())
	if not _sunwash and _world.has("sunwash") and point.z >= WorldPacks.sunwash_entry(_world.sunwash):
		_sunwash = preload("res://sunwash.gd").new()
		add_child(_sunwash)
		_sunwash.setup(self, _world)
		_sync()
	if _sunwash:
		_sunwash.follow(point, _progress)
	residents.report = _progress.get("sky", {})
	residents.follow(point, _weather.current == 2, visitors)
	evidence.follow(point)
	_handline.follow(point)
	_stream(p)


func _island_houses(tile: Rect2) -> void:
	for island in 3:
		for x in [-65., -9., 9., 65.]:
			var anchor := Vector2(x, 1368. + island * 70. + (3. if absf(x) > 40. else 0.))
			if not tile.has_point(anchor):
				continue
			var c := preload("res://wild_carving.gd").new(str(anchor))
			var paint: String = ["39716a", "a4562b", "3b577b"][island]
			var roof: String = ["4d5158", "713b2a", "34555c"][island]
			var oak := "55382b"
			var timber := "a3744f"
			for side in [-1., 1.]:
				for z in [-1.8, .3, 2.4]:
					c.beam(Vector3(2.35 * side, -2.2, z), Vector3(2.35 * side, 3.05, z), .19, oak)
				for row in 7:
					var u := 2.43 - row * .334
					c.slab(Vector3(u * side, 2.92 + row * .314, 0.), Vector3(.76, .14, 5.56), roof, 0., -side * .75)
				c.beam(Vector3(side * 2.94, 2.57, 2.83), Vector3(0., 5.29, 2.83), .14, timber)
				c.beam(Vector3(side * 2.36, 1.45, 2.42), Vector3(side * 1.19, 2.72, 2.42), .11, oak)
				c.slab(Vector3(1.46 * side, 1.65, 2.19), Vector3(1., 1.12, .12), oak)
				for k in 2:
					for j in 2:
						c.slab(Vector3(1.46 * side + .4 * k - .2, 1.43 + .44 * j, 2.28), Vector3(.34, .37, .09), "ffc269")
			for i in 15:
				var width := minf(4.7, (15. - i) * .71)
				c.slab(Vector3(0., .51 + i * .309, 0.), Vector3(width, .303, 4.23), paint if i < 8 else timber)
			c.slab(Vector3(0., .18, .56), Vector3(5.75, .31, 6.5), oak)
			for i in 6:
				c.slab(Vector3(0., .36, 2.31 + i * .27), Vector3(5.71, .09, .255), timber)
			c.slab(Vector3(0., 1.48, 2.21), Vector3(1.39, 2.13, .17), oak)
			c.slab(Vector3(0., 2.81, 2.28), Vector3(5.62, .23, .23), "ddc69a")
			c.beam(Vector3(0., 5.17, -2.96), Vector3(0., 5.17, 2.98), .17, oak)
			c.beam(Vector3(0., 3.54, 2.1), Vector3(0., 3.54, 2.32), .42, "d99854")
			c.beam(Vector3(0., 3.54, 2.32), Vector3(0., 3.54, 2.35), .31, "233948")
			for i in 3:
				var base := Vector3(-2.15 + .68 * i, .41, 3.11)
				c.beam(base, base + Vector3.UP * .8, .31, oak, .31, 10)
				for y in [.11, .64]:
					c.beam(base + Vector3.UP * y, base + Vector3.UP * (y + .07), .325, "40505a")
			if island == 0:
				c.beam(Vector3(1.4, 3.4, -.8), Vector3(1.4, 7., -.8), .088, oak)
				for i in 4:
					c.slab(Vector3(1.5 + i * .28, 6.45, -.74 + .1 * sin(i * 1.4)), Vector3(.32, .87 - .17 * i, .07), "d88545")
			elif island == 1:
				c.slab(Vector3(-1.44, 4., -.8), Vector3(.89, 3.3, .87), "67403a")
				c.slab(Vector3(-1.44, 5.59, -.8), Vector3(1.09, .35, 1.08), "51312d")
			else:
				for side in [-1., 1.]:
					c.beam(Vector3(side * 1.96, .3, 3.51), Vector3(side * 1.96, 2.82, 3.51), .11, oak)
				for k in 12:
					c.slab(Vector3(-2.2 + .4 * k, 2.78, 3.04), Vector3(.406, .1, 1.71), "e2d3b1" if k % 2 else paint)
			preload("res://wild_salt.gd").add(self, c, Vector3(anchor.x, 0., anchor.y))


func _well_wall(tile: Rect2, vault: Rect2) -> void:
	const STONES := ["474346", "394042", "676155", "586063"]
	for i in 10:
		var x := vault.position.x + 3.5 + i * 7.
		var at := Vector2(x, vault.position.y - .6)
		if not tile.has_point(at):
			continue
		var c := preload("res://wild_carving.gd").new(str(at))
		c.slab(Vector3(0., 1.4, -.54), Vector3(7.1, 6.6, 1.), "26272b")
		for side in [-1., 1.]:
			c.slab(Vector3(side * 3.1, 1.1, 0.), Vector3(.8, 4.2, 1.2), STONES[i % 4])
			c.slab(Vector3(side * 3.1, 2.82, 0.), Vector3(1.1, .23, 1.47), "827358")
		c.arch(Vector3.UP * 2.9, 2.65, .65, 1.25, STONES)
		for j in 6:
			var foot := Vector3(-2.4 + .93 * j, -.6, .67)
			var bend := foot + Vector3(.9 * sin(i + j), 2.8, -.18)
			c.beam(foot, bend, .036, "554133", .16)
			c.beam(bend, Vector3(.34 * j, 5.45, .79), .18, "49362c", .32)
		preload("res://wild_salt.gd").add(self, c, Vector3(x, 0., at.y))
		lamp(x - 2.96, at.y + .95, Color("ffb764"))


func _kiln_bays(tile: Rect2) -> void:
	var brick := ["64352b", "874831", "552e29", "9a5033"]
	for row in [Vector2(0, 1216), Vector2(-48, 1242), Vector2(48, 1242), Vector2(-9, 1271), Vector2(9, 1271), Vector2(-11, 1293), Vector2(11, 1293)]:
		if not tile.has_point(row):
			continue
		var c := preload("res://wild_carving.gd").new(str(row))
		var trim := "d68d49" if row.x >= 0. else "578e89"
		for side in [-1., 1.]:
			var base := Vector3(side * 2.86, 0., 0.)
			c.slab(base, Vector3(1.38, 3.3, 1.74), "30272a")
			for i in 6:
				c.slab(base + Vector3.UP * (1.8 + .37 * i), Vector3(.78, .355, 1.2), brick[i % 4])
			c.slab(base + Vector3.UP * 3.78, Vector3(1.2, .24, 1.54), trim)
			c.beam(base + Vector3(0., .24, .77), base + Vector3(0., 3.75, .77), .108, trim)
		c.arch(Vector3.UP * 3.9, 2.46, .84, 1.34, brick)
		c.arch(Vector3(0., 3.9, .71), 2.56, .11, .12, [trim])
		for i in 7:
			var x := (i - 3) * .56
			var top := 5.96 - x * x * .24
			c.beam(Vector3(x, 1.46, 0.), Vector3(x, top, 0.), .245, "473b36")
			c.beam(Vector3(x, top - .12, 0.), Vector3(x, top, 0.), .3, trim)
			c.slab(Vector3(x, top - .57, .25), Vector3(.24, .37, .08), "fc9238")
		c.slab(Vector3.ZERO, Vector3(6., 3., 1.2), "4b3c38")
		preload("res://wild_salt.gd").add(self, c, Vector3(row.x, 0., row.y))
	for side in [-1., 1.]:
		for cell in [Vector2(16, 1228), Vector2(14, 1245), Vector2(14, 1266), Vector2(32, 1248), Vector2(39, 1267), Vector2(48, 1241), Vector2(63, 1255), Vector2(55, 1274), Vector2(30, 1289), Vector2(16, 1293), Vector2(26, 1314), Vector2(14, 1336)]:
			var at := Vector2(cell.x * side, cell.y)
			if not tile.has_point(at):
				continue
			var form := preload("res://wild_carving.gd").new(str(at))
			var heat := "ff8b36" if side > 0. else "56a3a3"
			var tall := 5.8 if cell.y < 1300. else 8.2
			form.slab(Vector3.UP * .06, Vector3(3.2, 3.3, 3.1), "373038")
			for row in 7:
				var y := 1.84 + row * .38
				form.slab(Vector3.UP * y, Vector3(2.7, .37, 2.65), brick[row % 4])
			for edge in [-1., 1.]:
				form.slab(Vector3(edge * 1.22, 2.3, 1.34), Vector3(.12, 4.6, .12), "b6834a")
				form.slab(Vector3(0., 2.8, edge * 1.34), Vector3(1.6, 2., .1), "2c2423")
				for n in 4:
					form.slab(Vector3((n - 1.5) * .38, 2.8, edge * 1.41), Vector3(.13, 1.52, .11), heat)
			form.beam(Vector3.UP * 4.3, Vector3.UP * tall, 1.33, "4b3733", .77)
			for height in [4.31, tall - .32, tall]:
				var r := 1.54 if height < 4.4 else .98
				form.beam(Vector3.UP * height, Vector3.UP * (height + .18), r, "b6834a")
			preload("res://wild_salt.gd").add(self, form, Vector3(at.x, 0., at.y))


func _wilds(corner: Vector2, band: int, nearby: Array[Rect2]) -> void:
	_passages.mount(self, corner)
	if _world.has("shoals") and corner.y + TILE >= 1360.:
		_island_houses(Rect2(corner, Vector2.ONE * TILE))
	var vault := _well_bounds()
	if vault.has_area() and vault.grow(2.).intersects(Rect2(corner, Vector2.ONE * TILE)):
		_well_wall(Rect2(corner, Vector2.ONE * TILE), vault)
	if _world.has("choir"):
		var tile := Rect2(corner, Vector2.ONE * TILE)
		if _rectangle(_world.choir).intersects(tile):
			_kiln_bays(tile)
	for i in 15:
		for j in 15:
			var p := corner + Vector2(i + rng.randf(), j + rng.randf()) * (TILE / 15.0)
			if vault.has_point(p):
				continue
			if _world.has("choir") and _rectangle(_world.choir).has_point(p):
				continue
			if _world.has("mint") and _rectangle(_world.mint).has_point(p):
				continue
			if contains(scatter, p):
				continue
			var bank := 100.0
			for area in nearby:
				var edge := (p - area.get_center()).abs() - area.size / 2
				bank = minf(bank, maxf(edge.x, edge.y))
			var size := rng.randf_range(0.62, 1.6)
			var angle := rng.randf() * TAU
			var density := _growth.get_noise_2dv(p)
			if _world.has("basin") and _rectangle(_world.basin).has_point(p):
				if bank > .35 and bank < 2.8 and density < .28:
					place("Reeds", p.x, p.y, size * 1.24, angle, -.37)
				continue
			if _world.has("shelf") and _rectangle(_world.shelf).has_point(p):
				if bank > .64 and bank < 12.:
					var y := _elevation(p, clampf((bank - .42) * .78, 0., 1.), bank)
					var outcrop := "Fir" if density > .22 and bank > 3. and y > -.21 else "Slate"
					place(outcrop if rng.randf() < .73 else "Reeds", p.x, p.y, size * 1.36, angle, y - .24)
				continue
			if _world.has("wood") and _rectangle(_world.wood).has_point(p):
				var y := _elevation(p, clampf((bank - .42) * .78, 0., 1.), bank)
				if bank > .9 and bank < 18. and y > -.4:
					var tree := "Alder" if density > -.12 else "Maple"
					place(tree if rng.randf() < .57 else "Fern", p.x, p.y, size * 1.21, angle, y - .17)
				elif bank < -.4 and bank > -4. and rng.randf() < .29:
					place("Fern" if density > -.15 else "Flax", p.x, p.y, size * .79, angle, y - .071)
				continue
			if _world.has("shoals") and _rectangle(_world.shoals).has_point(p):
				if bank > 1. and bank < 9. and rng.randf() < .53:
					var y := _elevation(p, clampf((bank - .42) * .78, 0, 1), bank)
					var plant := "Reeds" if density > -.19 else "Slate"
					if y > -.35:
						plant = "Fir" if density > .29 and bank > 4. else "Basalt"
					place(plant, p.x, p.y, size * .87, angle, y - .14)
				elif absf(bank) < 1. and rng.randf() < .65:
					place("Pebbles" if density < .14 else "Fern", p.x, p.y, size * .48, angle)
				continue
			if _world.has("coal") and _rectangle(_world.coal).has_point(p):
				if bank > 1.1 and bank < 14 and rng.randf() < .52:
					var y := _elevation(p, clampf((bank - .42) * .78, 0, 1), bank)
					if density < -.13 or y < -.41:
						place("Basalt" if density < -.13 else "Slate", p.x, p.y, size, angle, y - .16)
					else:
						place("Maple" if rng.randf() < .7 else "Rosewood", p.x, p.y, size * .61, angle, y - .16)
				elif absf(bank) < .85 and rng.randf() < .42:
					place("Pebbles", p.x, p.y, size * .68, angle)
				continue
			if band == 4:
				if not _sunwash:
					continue
				if bank > .71 and bank < 11 and rng.randf() < .29:
					var y := _elevation(p, clampf((bank - .42) * .78, 0, 1), bank)
					var tree: String
					if y < -.37:
						tree = "Reeds" if rng.randf() < .62 else "Slate"
					elif density > .19:
						tree = "Slate"
					else:
						tree = "DatePalm" if rng.randf() < .27 else "SunFan"
					place(
						tree, p.x, p.y, size * (.69 if tree == "DatePalm" else .92), angle, y - .16
					)
				elif absf(bank) < .96 and rng.randf() < .44:
					place("SunFan" if density > -.06 else "Pebbles", p.x, p.y, size * .68, angle)
				elif bank < -1. and rng.randf() < .041:
					place("Pebbles", p.x, p.y, size * .56, angle)
				continue
			if bank > 0.84 and bank < 12 and rng.randf() < 0.48 + density:
				var y := _elevation(p, clampf((bank - 0.42) * 0.78, 0, 1), bank)
				var tree: String = GROVES[band][rng.randi() % 6]
				if y < -0.4:
					tree = "Reeds" if band == 0 else "Slate"
				# Leave room to read targeting circles along narrow ridgelines.
				if tree in CANOPY:
					size *= lerpf(0.51, 0.79, smoothstep(1, 8, bank))
				place(tree, p.x, p.y, size, angle, y - 0.15)
			elif absf(bank) < 1.14:
				_rim_rock(p, band, size * .78, angle, -.28)
			elif bank < -1 and rng.randf() < 0.16 + density * 0.23:
				var detail: String = DETAILS[band][rng.randi() % 5]
				if _approach_clearance(p) >= APPROACH_HALF_WIDTH:
					place(detail, p.x, p.y, size * 0.42, angle)
