extends SceneTree

const Climate := preload("res://field_climate.gd")
const Region := preload("res://region.gd")
const Profile := preload("res://graphics_profile.gd")

var failures := 0
var samples := 0
var review := {}


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failures += 1


func _check_camera(climate: Climate, sky: Environment, id: String) -> void:
	if sky.fog_mode != Environment.FOG_MODE_DEPTH:
		return
	for level in Profile.FAR_PLANES.size():
		var far_plane: float = Profile.FAR_PLANES[level]
		for arm in [4., 20.7]:
			climate.camera_depth(arm, far_plane)
			var label: String = id + " " + Profile.LABELS[level]
			_check(sky.fog_depth_begin < arm and sky.fog_depth_end > arm, label + " hero outside haze")
			if sky.fog_depth_end >= far_plane:
				review[label] = sky.fog_depth_end - far_plane


func _run() -> void:
	var weather := preload("res://atmosphere.gd").new()
	var climate := Climate.new()
	var camera := Camera3D.new()
	var region := Region.new()
	root.add_child(weather)
	weather.add_child(camera)
	weather.add_child(region)
	weather.setup(region, camera)
	region.setup({"areas": [], "blocks": [], "sites": []}, weather)
	root.add_child(climate)
	climate.environment = weather
	climate.add_child(climate.daylight)
	climate.add_child(climate.ground_weather)
	var origins: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_origins.json"))
	var book: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_almanac.json"))
	var daylight := {}
	var skies := {}
	var terrain := {}
	for story in origins.stories:
		var id: String = story.id
		var material: ShaderMaterial = region.materials.get(id)
		if not (material and book.places.has(id) and Climate.PALETTES.has(id) and climate.daylight.LIGHT.has(id)):
			_check(false, id + " missing starter surface, climate, sun bearing or almanac entry")
			continue
		_check(material not in terrain.values(), id + " shares a mutable weather surface")
		terrain[id] = material
		_check(material.get_meta("homeland") == id and material in weather.surfaces, id + " detached paving")
		_check(material.get_shader_parameter("ground") and material.get_shader_parameter("habitat") > 0, id + " missing terrain")
		for texture in ["geology", "lithic", "cleft", "moraine", "scatter", "grain"]:
			_check(material.get_shader_parameter(texture) is Texture2D, id + " missing " + texture)
		var fronts: Array = book.places[id].weather
		_check(fronts.size() == 8, id + " incomplete weather cycle")
		for slot in fronts.size():
			var front: String = fronts[slot]
			var report := {"minute": slot * 180 + 30, "change": slot * 180 + 120, "look": "auto", "weather": front, "place": id}
			climate.update(Vector3.ZERO, id, true, false, report)
			var label := "%s %s %d " % [id, front, slot]
			_check(climate.active == id and climate.daylight.key[2] == front, label + "wrong weather")
			_check(weather.sun.light_energy > 0 and weather.sky.fog_density > 0, label + "unlit or missing haze")
			_check(weather.backdrop.get_shader_parameter("horizon") == weather.sky.fog_light_color, label + "sky seam")
			_check(weather.shelf.visible == (id == "fenn"), label + "reef shelf")
			_check(weather.backdrop.get_shader_parameter("kiln") == (id == "rook"), label + "kiln sky")
			_check(material.get_shader_parameter("submerged") == (id == "fenn"), label + "underwater lighting")
			_check(climate.daylight.emitting == (front in ["Storm", "Rain", "Ash", "Swell", "Snow"]), label + "precipitation")
			_check((weather.sky.adjustment_color_correction != null) == Climate.GRADES.has(id), label + "grade leaked")
			if id != "fenn":
				var layer: Vector4 = material.get_shader_parameter("deposits")
				_check(layer.is_finite(), label + "invalid deposits")
				if front == "Snow":
					_check(layer.y > 0, label + "missing snow")
				elif front == "Ash":
					_check(layer.z > 0, label + "missing ash")
				elif front in ["Storm", "Rain"]:
					_check(layer.x > 0, label + "missing rain")
			_check_camera(climate, weather.sky, id)
			var wind: float = material.get_shader_parameter("wind_strength")
			_check(wind > 0 and (wind > 1.) == (front in ["Rain", "Storm", "Swell"]), label + "wrong wind")
			climate.update(Vector3.ZERO, id, true, true, report)
			_check(not climate.daylight.visible, label + "weather inside shelter")
			climate.update(Vector3.ZERO, id, true, false, report)
			_check(climate.daylight.visible, label + "weather missing after leaving shelter")
			samples += 1
		var noon := {"minute": 720, "look": "sun", "weather": "Fair", "place": id}
		climate.update(Vector3.ZERO, id, true, false, noon)
		daylight[weather.sun.rotation_degrees] = true
		skies[weather.sky.fog_light_color] = true
		var sun := weather.sun.light_energy
		noon.look = "moon"
		climate.update(Vector3.ZERO, id, true, false, noon)
		_check(weather.sun.light_energy < sun, id + " missing night transition")
	var count: int = origins.stories.size()
	_check(count >= 9 and skies.size() == count and daylight.size() == count, "Missing distinct daylight or horizon")
	_check(samples == count * 8, "Missed regional weather samples")
	climate.free()
	weather.free()
	print("Depth fog beyond camera range in metres, inspect visually ", review)
	print(RenderingServer.get_current_rendering_method(), " climate regions ", count, ", samples ", samples, ", failures ", failures)
	quit(int(failures > 0))
