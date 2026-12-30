extends Node
## Sun, haze, particles and original stereo loops follow the current world.
const COMPATIBILITY_DAY_SHADOWS := {
	"mira": .78,
	"fenn": .46,
	"rook": .8,
	"sol": .86,
	"vara": .66
}
const ISLANDS := ["fenn", "oren", "rook", "brin"]
var neighbor := ""
var neighbor_weight := 0.

const PALETTES := {
	"delta": ["ffda90", "a5cfe8", "c29569", "ffe2a6", 1.04, .002, "river"],
	"alden": ["ffdba8", "abc5d0", "698693", "ffc65d", 1.25, 0.004, "river"],
	"rook": ["ffcca1", "909bbb", "593845", "ff962d", 1.09, 0.008, "caldera"],
	"mira": ["ffeed3", "bfdbcd", "bfc692", "fff588", 1.27, 0.004, "grove"],
	"brin": ["bedbff", "a7c2eb", "505366", "84dcff", 1.31, 0.009, "cavern"],
	"kest": ["ffdf9d", "c0d5de", "93a98f", "fde593", 1.75, 0.005, "grove"],
	"fenn": ["a1e8fc", "5281b2", "034063", "befbff", 1.07, 0.022, "reef"],
	"vara": ["d1d5ff", "b3bfff", "767f9e", "ebeeff", 1.21, 0.016, "cavern"],
	"oren": ["7bdfdb", "b7b6fc", "396572", "afff96", 1.26, 0.012, "grove"],
	"sol": ["ffc177", "b7afd8", "865745", "ffac3c", 1.39, 0.007, "caldera"],
	"court": ["ffd1a1", "dac9ac", "442539", "fec452", 1.03, 0.009, "cavern"],
	"vault": ["91aac9", "8fa8ce", "142337", "92dedb", 0.39, 0.012, "cavern"]
}
# Distant relief, forest cover and high cloud veils.
const SKYLINE := {
	"brine": Vector3(1.2, .38, .34),
	"rowan": Vector3(1.04, 1.2, .24),
	"clinker": Vector3(1.86, .07, .72),
	"rime": Vector3(2.15, .41, .46),
	"delta": Vector3(.82, .33, .43),
	"alden": Vector3(.71, .28, .02),
	"rook": Vector3(1.82, 0., .7),
	"mira": Vector3(.92, .52, .2),
	"brin": Vector3(2.34, 0., .13),
	"kest": Vector3(1.76, .82, .06),
	"vara": Vector3(1.49, 0., .27),
	"oren": Vector3(1.06, 1.74, .32),
	"sol": Vector3(.58, 0., .3),
}
const RIDGE_TINT := {
	"brine": Vector3(.87, 1., 1.06),
	"rowan": Vector3(.79, 1., .81),
	"clinker": Vector3(1.19, .83, .74),
	"rime": Vector3(.75, .92, 1.12),
	"delta": Vector3(1.12, .93, .81),
	"alden": Vector3(.93, 1., .9),
	"mira": Vector3(.88, .98, .81),
	"brin": Vector3(.81, .93, 1.13),
	"kest": Vector3(.77, .95, .84),
	"vara": Vector3(.82, .93, 1.12),
	"oren": Vector3(.74, 1., .94),
	"sol": Vector3(1.15, .98, .84),
}
const SNOWLINE := {"vara": .083, "rime": .137}
var ground_weather := preload("res://ground_weather.gd").new()
var daylight := preload("res://daylight.gd").new()
var players: Dictionary = {}
var environment
var initialized := false
var active := ""
const ROAD_LIGHT := {
	"brine": ["ffe0b9", "adcddd", "78a6b3", "ffce64", 1.52, .002],
	"rowan": ["ffe5b6", "b4d1ca", "88a198", "ffce64", 1.54, .002],
	"clinker": ["ffcb98", "b6bace", "ae7a65", "ffce64", 1.49, .002],
	"rime": ["e3efff", "b5cbe8", "97b0cb", "ffce64", 1.51, .002]
}
const ROAD_SEAMS := {
	200.: ["brine", "rowan"],
	280.: ["rowan", "clinker"],
	360.: ["clinker", "rime"],
	448.: ["rime", "delta"]
}
var district := ""
var open_horizon: bool:
	get: return active.is_empty() or not district.is_empty()
var sound := ""
var weather_sound := ""
var _ambience_pending := false
var _ambience_failures := 0
var weather_db := -16.
var fades: Dictionary = {}
var indoors := false


# Output values at black, deep shade, shadow, midtone, sun and white.
# These curves apply after tone mapping, before canvas layers. Compatibility
# lacks the Forward+ ACES shoulder, so give its darker middle tones more room.
const GRADES := {
	"vale": [
		["020405", "181c1d", "3e4241", "7e817c", "cecdc5", "fffef9"],
		["030607", "282d2d", "676d68", "adae9f", "e3dfd3", "fffefa"]
	],
	"brine": [
		["030506", "191d1d", "3d4142", "7b8081", "c9cdcb", "fcfefd"],
		["040708", "272d2f", "626969", "aeb6b5", "e0e5e1", "fdfffe"]
	],
	"rowan": [
		["030505", "191c1c", "3e4140", "7f807b", "cecfc6", "fffefa"],
		["040606", "272e2c", "646c65", "b7b9a9", "e3e2d7", "fffefa"]
	],
	"clinker": [
		["030306", "1b1b20", "414043", "827e7c", "d0ccc7", "fffdfa"],
		["050508", "2a2a32", "666467", "b4aca4", "e4dcd4", "fffcf8"]
	],
	"rime": [
		["030508", "191b20", "3d4046", "7f8084", "c8cbd2", "f6f9ff"],
		["030509", "272b31", "636771", "afb5bd", "dadddf", "f8fbff"]
	],
	"delta": [
		["030405", "191b1d", "3f4141", "81807b", "d3cfc7", "fffef9"],
		["040607", "262c2f", "646969", "adaea1", "e2ded0", "fffef9"]
	],
	"vault": [
		["020408", "181d24", "3e434a", "7e8287", "ccd1d7", "fbfdff"],
		["02050a", "232931", "59616a", "989da4", "d5dbe2", "fbfdff"]
	],
	"court": [
		["040306", "1c191e", "424043", "837f7c", "d5cdc6", "fffcf7"],
		["060508", "27242a", "605b5c", "afa499", "e5dace", "fffcf8"]
	],
	"alden": [
		["020306", "171b1f", "3e4142", "80817f", "d1cfc9", "fffefa"],
		["030508", "191e21", "454b4c", "94948e", "dbd8cd", "fffefa"]
	],
	"mira": [
		["020506", "181d1c", "3d4240", "80817e", "d1d0c9", "fffefb"],
		["030507", "171c1d", "393e3c", "999b93", "e0dfd6", "fffffa"]
	],
	"brin": [
		["030407", "191a1f", "3e4044", "7f8083", "ccced3", "fcfdff"],
		["030509", "17191e", "3f4247", "8b8e93", "d6d9de", "fafdff"]
	],
	"kest": [
		["020406", "191c1c", "40413f", "82827e", "d3cfc8", "fffefb"],
		["020406", "171a1b", "424443", "898b86", "d5d2cb", "fffefc"]
	],
	"vara": [
		["030408", "191a20", "3e4046", "7f8084", "cdced2", "fcfdff"],
		["030407", "171a1f", "34373d", "80848b", "c3c8d2", "f2f7ff"]
	],
	"oren": [
		["020506", "171c1e", "3c4243", "7c8281", "cbd2ce", "fbfffc"],
		["020506", "13191b", "363f40", "7e8583", "cfd6d1", "fafffd"]
	],
	"sol": [
		["040307", "1b191e", "423f43", "82807f", "d4cfc9", "fffdf8"],
		["050409", "221f24", "4c4848", "98938c", "dfd8ce", "fffdf7"]
	],
	"fenn": [
		["030509", "1c2025", "3e454a", "7e8286", "cdd2d6", "ffffff"],
		["04060a", "20262c", "47545b", "8e989c", "d6e1e6", "ffffff"]
	],
	"rook": [
		["030307", "191e25", "3a464b", "828282", "d4cfca", "fffdf9"],
		["040509", "1c222a", "404e55", "92938e", "dedbd7", "fffefa"]
	]
}
var _curves: Dictionary[String, GradientTexture1D] = {}
var _reef_weight := -1.
var _island := false
const MOTE_COUNTS := {"vara": 390, "rook": 270, "oren": 217, "sol": 172}
const MOTE_DRIFT := {
	"vara": Vector3(.11, -.23, 0.),
	"fenn": Vector3(-.05, .31, 0.),
	"rook": Vector3(.21, .48, 0.),
	"oren": Vector3(-.19, .07, .04),
	"kest": Vector3(.41, -.29, -.19),
	"sol": Vector3(.06, .03, -.17)
}
const MOTE_SIZE := {"fenn": Vector2(.059, .061), "oren": Vector2(.046, .071), "kest": Vector2(.085, .023)}
var _island_day := false
var _wood_front := ""
var _crossing_curve: GradientTexture1D
const GROVE_DAY := ["030608", "161d20", "404b4e", "7a8181", "c2cdd0", "f9fdfd"]


func _curve(place: String, compatibility: bool) -> GradientTexture1D:
	var grove := compatibility and _island_day and place == "oren"
	var key := "grove_day" if grove else place
	if not _curves.has(key):
		var curve := Gradient.new()
		var colors := PackedColorArray()
		var stops: Array = GROVE_DAY if grove else GRADES[place][int(compatibility)]
		for color in stops:
			colors.append(Color(color))
		curve.colors = colors
		curve.offsets = PackedFloat32Array([0., .10, .25, .5, .81, 1.])
		var texture := GradientTexture1D.new()
		texture.width = 256
		texture.gradient = curve
		_curves[key] = texture
	return _curves[key]


func _grade(sky: Environment) -> void:
	var compatibility := RenderingServer.get_current_rendering_method() == "gl_compatibility"
	sky.adjustment_saturation = .81
	var place := district if district else active
	if place.is_empty():
		place = "vale"
	if place not in GRADES:
		sky.adjustment_color_correction = null
		return
	var grade := _curve(place, compatibility)
	if compatibility:
		sky.adjustment_saturation = .74 if active == "rook" else .77
	if neighbor_weight > 0. and neighbor in GRADES:
		if not _crossing_curve:
			_crossing_curve = GradientTexture1D.new()
			_crossing_curve.gradient = grade.gradient.duplicate()
		var colors := grade.gradient.colors
		var other := _curve(neighbor, compatibility).gradient.colors
		for i in colors.size():
			colors[i] = colors[i].lerp(other[i], neighbor_weight)
		_crossing_curve.gradient.colors = colors
		grade = _crossing_curve
		if compatibility:
			sky.adjustment_saturation = .77 - .03 * influence("rook")
	if sky.adjustment_color_correction != grade:
		sky.adjustment_color_correction = grade


func setup(weather: Node3D) -> void:
	environment = weather
	add_child(daylight)
	add_child(ground_weather)
	for name_id in ["river", "grove", "reef", "cavern", "caldera", "drizzle", "wind", "night"]:
		var layer := AudioStreamPlayer.new()
		add_child(layer)
		layer.bus = &"Ambience"
		layer.playback_type = (
			AudioServer.PLAYBACK_TYPE_SAMPLE if OS.has_feature("web") else AudioServer.PLAYBACK_TYPE_STREAM
		)
		layer.volume_db = -70
		players[name_id] = layer


func influence(zone: String) -> float:
	if active == zone:
		return 1. - neighbor_weight
	return neighbor_weight if neighbor == zone else 0.


func _shadow(zone: String, daylight_fill: bool) -> float:
	var opacity := .68 if zone == "fenn" else 1.
	return COMPATIBILITY_DAY_SHADOWS.get(zone, opacity) if daylight_fill else opacity


func _road_crossing(road: String, z: float) -> void:
	for seam: float in ROAD_SEAMS:
		if absf(z - seam) >= 16.:
			continue
		var sides: Array = ROAD_SEAMS[seam]
		if road in sides:
			var near: bool = road == sides[0]
			neighbor = sides[1 if near else 0]
			neighbor_weight = smoothstep(-16., 16., z - seam if near else seam - z)
		return


func update(
	pos: Vector3, id: String, _muted: bool, sheltered := false, report: Dictionary = {}, on_frontier := false
) -> void:
	var zone := "vault" if pos.x > 150 and not on_frontier else id
	if pos.x > 310 and not on_frontier:
		zone = "court"
	var previous_weight := neighbor_weight
	var previous_neighbor := neighbor
	neighbor = ""
	neighbor_weight = 0.
	var island: bool = pos.x > 400. and report.get("place") != "delta"
	if island:
		var band := clampi(floori((pos.z + 160.) / 80.), 0, ISLANDS.size() - 1)
		zone = ISLANDS[band]
		var offset := pos.z - (band * 80. - 120.)
		var other := band + (1 if offset > 0. else -1)
		if absf(offset) > 24. and other >= 0 and other < ISLANDS.size():
			neighbor = ISLANDS[other]
			neighbor_weight = smoothstep(24., 56., absf(offset))
	if report.get("place") == "delta":
		zone = "delta"
	var look: int = environment.current
	if zone in ["court", "vault"]:
		look = 0
	elif report:
		look = 2 if report.minute < 330 or report.minute >= 1110 else 1
		if report.weather in ["Rain", "Storm"]:
			look = 0
		look = {"moon": 2, "rain": 0, "sun": 1}.get(report.look, look)
	var place: String = report.get("place", "")
	var road := place if place == "delta" or ROAD_LIGHT.has(place) else ""
	if road and not island:
		_road_crossing(road, pos.z)
	var added := ground_weather.register_surfaces(environment.surfaces)
	var island_day := pos.x > 400. and road.is_empty() and look == 1 and not sheltered
	var grade_changed := _island_day != island_day or previous_weight != neighbor_weight or previous_neighbor != neighbor
	_island_day = island_day
	var changed: bool = added or island != _island or not initialized or road != district or zone != active or look != environment.current
	if changed:
		_island = island
		initialized = true
		district = road
		daylight.key.clear()
		environment.current = look
		active = zone
		change()
	elif grade_changed:
		_grade(environment.sky)
		_skyline(false)
		_drift()
	if changed or sheltered != indoors or grade_changed:
		var fill := look == 1 and not sheltered and road.is_empty() and RenderingServer.get_current_rendering_method() == "gl_compatibility"
		environment.sun.shadow_opacity = lerpf(_shadow(zone, fill), _shadow(neighbor, fill), neighbor_weight)
	if report:
		var palette: Array = ROAD_LIGHT.get(district, PALETTES.get(zone, []))
		daylight.render(environment, zone, palette, pos, report, sheltered,
				neighbor, ROAD_LIGHT.get(neighbor, PALETTES.get(neighbor, [])), neighbor_weight, island)
	if open_horizon:
		environment.sky.fog_density = 1.
	# Match the visible front, including explicit look overrides and the
	# local conversion of ordinary rain to mist or a clear tide.
	var front: String = daylight.key[2] if report else ""
	if zone.is_empty() and road.is_empty() and (changed or sheltered != indoors or front != _wood_front):
		_wood_front = front
		environment.shelf.visible = not sheltered
		environment.woods.set_shader_parameter("visibility", .26 if front == "Mist" else .46 if front in ["Rain", "Storm"] else .82)
	if report:
		var shared := "roads" if road else "confluence" if pos.x > 400. else ""
		var terrain := road if road else zone if zone else "vale"
		ground_weather.observe(environment.surfaces, terrain, front, report, shared)
	preload("res://field_drape.gd").climate(get_viewport(), zone, front, sheltered)
	_soundscape(pos, zone, sheltered, front)


func _soundscape(pos: Vector3, zone: String, sheltered: bool, front: String) -> void:
	var ambience: String = PALETTES[zone][6] if zone else ("river" if absf(pos.x) < 7 else "grove")
	var air: String = ["drizzle", "wind", "night"][environment.current]
	if zone in ["court", "vault", "brin", "rook", "sol", "fenn"]:
		air = ""
	elif zone == "vara":
		air = "wind"
	var air_db := -21. if air == "night" else -16.
	if zone not in ["court", "vault"]:
		match front:
			"Storm":
				air = "drizzle"
				air_db = -12.
			"Swell":
				# A second, distant current below the ordinary reef wash.
				air = "river"
				air_db = -22.
			"Ash", "Snow", "Breeze":
				air = "wind"
				air_db = {"Ash": -23., "Snow": -14., "Breeze": -18.}[front]
			"Mist":
				air_db = -29.
	if ambience == sound and air == weather_sound and air_db == weather_db and sheltered == indoors:
		return
	var previous := sound
	indoors = sheltered
	sound = ambience
	weather_sound = air
	weather_db = air_db
	if _ambience_pending:
		return
	var packs = get_tree().get_first_node_in_group("hero_packs")
	var missing: bool = packs != null and packs.missing.has("ambience")
	var crossing := (previous == "river" and sound == "grove") or (previous == "grove" and sound == "river")
	if missing or (crossing and not players[sound].stream and players[sound].playback_type == AudioServer.PLAYBACK_TYPE_SAMPLE):
		_ambience_pending = true
		await RenderingServer.frame_post_draw
		await RenderingServer.frame_post_draw
		if missing:
			_request_ambience()
			return
		await get_tree().process_frame
		_ambience_pending = false
		if not players[previous].playing:
			return
	_mix_ambience()


func _request_ambience() -> void:
	var packs = get_tree().get_first_node_in_group("hero_packs")
	if packs and packs.ensure("ambience", _ambience_ready):
		_ambience_ready("ambience", true)


func _ambience_ready(_id: String, success: bool) -> void:
	if not success:
		if not _ambience_failures:
			push_warning("Ambience pack unavailable. Retrying in the background.")
		var delay := mini(60, 3 << mini(_ambience_failures, 5))
		_ambience_failures += 1
		get_tree().create_timer(delay).timeout.connect(_request_ambience)
		return
	_ambience_pending = false
	_mix_ambience()
	print("Expedition ambience ready")


func _mix_ambience() -> void:
	for key in players:
		var layer: AudioStreamPlayer = players[key]
		var audible: bool = key == sound or key == weather_sound
		if not audible and not layer.playing:
			continue
		if fades.has(key):
			fades[key].kill()
		if audible and not layer.playing:
			if not layer.stream:
				var stream: AudioStreamOggVorbis = load("res://audio/" + key + ".ogg")
				stream.loop = true
				layer.stream = stream
			layer.play()
		var fade := layer.create_tween()
		fades[key] = fade
		var level := -10.0 if key == sound else weather_db
		if indoors:
			level -= 8. if key == sound else 14.
		fade.tween_property(layer, "volume_linear", db_to_linear(level) if audible else 0.0, 1.6)
		if not audible:
			fade.tween_callback(layer.stop)


# Keep the hero's silhouette clear in fog as the camera pulls back.
func camera_depth(distance: float, far_plane := 112.) -> void:
	if not open_horizon and not _island and active not in daylight.HAZE_WIDTH:
		return
	var sky: Environment = environment.sky
	var start := maxf(.2, distance - (2.5 if active == "fenn" else 4.))
	var end: float
	if open_horizon:
		end = minf(distance + 32., far_plane - 1.)
		start = minf(distance + 3., end - 7.)
	elif _island:
		var reef := influence("fenn")
		var kiln := influence("rook")
		var reef_start := maxf(.2, distance - 2.5)
		var kiln_start := maxf(.2, distance - 4.)
		start = lerpf(.2, reef_start, reef)
		start = lerpf(start, kiln_start, kiln)
		var reef_end := minf(reef_start + daylight.HAZE_WIDTH.fenn, maxf(34., distance + 10.))
		end = lerpf(daylight.ISLAND_REACH, reef_end, reef)
		end = lerpf(end, kiln_start + daylight.HAZE_WIDTH.rook, kiln)
	else:
		end = start + daylight.HAZE_WIDTH[active]
	if active == "fenn" or _island:
		end = minf(end, far_plane - 2.)
		if active == "fenn" and not _island:
			end = minf(end, maxf(34., distance + 10.))
	if absf(sky.fog_depth_begin - start) > .025 or absf(sky.fog_depth_end - end) > .025:
		sky.fog_depth_begin = start
		sky.fog_depth_end = end


func _skyline(refresh: bool) -> void:
	var reef := influence("fenn")
	if refresh or reef != _reef_weight:
		_reef_weight = reef
		var valley := active.is_empty() and district.is_empty()
		environment.shelf.material_override = environment.woods if valley else environment.reef
		environment.shelf.visible = valley or reef > 0.
		environment.reef.set_shader_parameter("reef_weight", reef)
		for surface in environment.surfaces:
			if surface.shader == preload("res://region.gdshader"):
				surface.set_shader_parameter("reef_weight", reef)
				var fade := surface.next_pass as ShaderMaterial
				if fade:
					fade.set_shader_parameter("reef_weight", reef)
	var skyline := district if not district.is_empty() else active
	var relief: Vector3 = SKYLINE.get(skyline, Vector3.RIGHT)
	var tint: Vector3 = RIDGE_TINT.get(skyline, Vector3.ONE)
	var snowline: float = SNOWLINE.get(skyline, 1.)
	if neighbor_weight > 0.:
		relief = relief.lerp(SKYLINE.get(neighbor, Vector3.RIGHT), neighbor_weight)
		tint = tint.lerp(RIDGE_TINT.get(neighbor, Vector3.ONE), neighbor_weight)
		snowline = lerpf(snowline, SNOWLINE.get(neighbor, 1.), neighbor_weight)
	environment.backdrop.set_shader_parameter("reef_weight", reef)
	environment.backdrop.set_shader_parameter("kiln_weight", influence("rook"))
	environment.backdrop.set_shader_parameter("relief", relief)
	environment.backdrop.set_shader_parameter("ridge_tint", tint)
	environment.backdrop.set_shader_parameter("snowline", snowline)


func change() -> void:
	environment.set_look(environment.current)
	var sky: Environment = environment.sky
	_grade(sky)
	var layered: bool = open_horizon or _island or active in daylight.HAZE_WIDTH
	environment.backdrop.set_shader_parameter("highlands", open_horizon)
	environment.backdrop.set_shader_parameter("cavern", active in ["vault", "court"])
	sky.fog_mode = Environment.FOG_MODE_DEPTH if layered else Environment.FOG_MODE_EXPONENTIAL
	if open_horizon:
		sky.fog_depth_curve = 1.85 if district.is_empty() else 1.55
	elif active == "fenn":
		daylight.reef_fog(sky, false)
	elif layered:
		sky.fog_depth_curve = 1.28
	_skyline(true)
	_drift()
	if not active or not PALETTES.has(active):
		return
	var palette: Array = PALETTES[active]
	environment.mist.hide()
	environment.sun.light_color = Color(palette[0])
	environment.sun.light_energy = palette[4]
	environment.sky.ambient_light_color = Color(palette[1])
	environment.sky.ambient_light_energy = 0.58 if active == "vault" else 0.74
	if RenderingServer.get_current_rendering_method() == "gl_compatibility":
		environment.sky.ambient_light_energy *= 1.22
	environment.sky.fog_light_color = Color(palette[2])
	environment.horizon(Color(palette[2]), Color(palette[1]).darkened(.53), Color(palette[0]))
	if active != "fenn":
		environment.sky.fog_density = palette[5]


func _drift() -> void:
	var flecks: CPUParticles3D = environment.motes
	var dust: ShaderMaterial = flecks.mesh.material
	var count: int = MOTE_COUNTS.get(active, 110)
	var capacity: int = MOTE_COUNTS.rook if _island else count
	if flecks.amount != capacity:
		flecks.amount = capacity
	var gravity := Vector3(.035, .12, 0.)
	var size := Vector2(.052, .052)
	var drift: Vector3 = MOTE_DRIFT.get(active, gravity)
	var dimensions: Vector2 = MOTE_SIZE.get(active, size)
	var road_tint := Color("ffce64") if environment.current == 1 else Color("52faff")
	var tint := road_tint if district else flecks.color
	if PALETTES.has(active):
		flecks.show()
		tint = Color(PALETTES[active][3])
	if neighbor_weight > 0.:
		drift = drift.lerp(MOTE_DRIFT.get(neighbor, gravity), neighbor_weight)
		dimensions = dimensions.lerp(MOTE_SIZE.get(neighbor, size), neighbor_weight)
		var adjacent := road_tint if neighbor in ROAD_LIGHT else Color(PALETTES[neighbor][3])
		tint = tint.lerp(adjacent, neighbor_weight)
	flecks.gravity = drift
	flecks.color = tint
	dust.set_shader_parameter("mote_size", dimensions / flecks.mesh.size)
	dust.set_shader_parameter("populations", Vector4(count, MOTE_COUNTS.get(neighbor, 110), neighbor_weight, capacity) if _island else Vector4.ZERO)
