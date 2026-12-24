extends SceneTree
## Verify the atmospheric hand-off independently of the camera pixel test.
var failures := 0


func _initialize() -> void:
	call_deferred("_study")


func _check(ok: bool, label: String) -> void:
	if not ok:
		push_error(label)
		failures += 1


func _check_quarry(climate: Node, weather: Node) -> void:
	var land := Node3D.new()
	weather.add_child(land)
	var crystal := Transform3D(Basis.IDENTITY, Vector3(1., .34, 1.))
	var smaller := Transform3D(Basis.IDENTITY.scaled(Vector3.ONE * .5), Vector3(1.1, .2, 1.))
	var far_bank := crystal.translated(Vector3(4., 0., 2.))
	weather.quarry_banks(land, {["Azurite", 0, 0]: [smaller, crystal, far_bank], ["Slate", 1, 2]: [crystal.translated(Vector3.LEFT * 8.)]})
	var vapor: MultiMeshInstance3D = weather.quarry_mist
	_check(not vapor.visible and vapor.multimesh.instance_count == 4, "Crystal mist overlapped or leaked to slate")
	if DisplayServer.get_name() != "headless":
		for i in 4:
			var anchor := vapor.multimesh.get_instance_transform(i).origin
			var base := crystal.origin if i < 2 else far_bank.origin
			_check(is_zero_approx(anchor.x - base.x) and is_zero_approx(anchor.z - base.z) and anchor.y > base.y, "Mist detached from crystal foot")
	const Graphics := preload("res://graphics_profile.gd")
	root.set_meta(Graphics.SHIMMER, true)
	var report := {"minute": 720, "weather": "Mist", "look": "auto", "place": "brin"}
	for sheltered in [false, true, false]:
		climate.update(Vector3.ZERO, "brin", true, sheltered, report)
		_check(vapor.visible != sheltered and not weather.mist.visible, "Mist did not follow the doorway")
	root.set_meta(Graphics.SHIMMER, false)
	climate.update(Vector3.ZERO, "brin", true, false, report)
	_check(not vapor.visible, "Performance retained animated mist")
	root.set_meta(Graphics.SHIMMER, true)
	climate.update(Vector3.ZERO, "brin", true, false, report)
	_check(vapor.visible, "High detail failed to restore mist")
	report.minute = 1320
	climate.update(Vector3.ZERO, "brin", true, false, report)
	_check(vapor.material_override.get_shader_parameter("daylight") == 0., "Quarry mist retained full sunlight")
	report.weather = "Fair"
	climate.update(Vector3.ZERO, "brin", true, false, report)
	_check(not vapor.visible, "Clear sky kept mineral mist")
	report.look = "rain"
	climate.update(Vector3.ZERO, "brin", true, false, report)
	_check(vapor.visible, "Local rain override did not restore mist")
	climate.update(Vector3.ZERO, "fenn", true, false, report)
	_check(not vapor.visible, "Quarry mist leaked to reef")
	root.remove_meta(Graphics.SHIMMER)
	land.free()


func _study() -> void:
	var weather := preload("res://atmosphere.gd").new()
	var climate := preload("res://field_climate.gd").new()
	var camera := Camera3D.new()
	var valley := Node3D.new()
	root.add_child(weather)
	weather.add_child(valley)
	weather.add_child(camera)
	weather.setup(valley, camera)
	var surfaces := {}
	preload("res://region_materials.gd").create(surfaces, weather)
	_check(surfaces.Nursery.get_shader_parameter("nursery") == true, "Missing pearl finish")
	_check(surfaces.Rock.get_shader_parameter("nursery") != true, "Pearl finish leaked to rocks")
	root.add_child(climate)
	# Exercise the real climate without loading or playing the ambience tracks.
	climate.environment = weather
	climate.add_child(climate.daylight)
	climate.add_child(climate.ground_weather)
	climate.update(Vector3.ZERO, "", true, false, {"minute": 720, "weather": "Rain", "look": "rain"})
	_check(weather.sky.fog_mode == Environment.FOG_MODE_DEPTH, "First rainy Vale frame exposed")
	_check(weather.shelf.get_parent() == camera, "Shelf detached from camera")
	_check(weather.shelf.visible and weather.shelf.material_override == weather.woods, "Missing Vale woods")
	var rain_visibility: float = weather.woods.get_shader_parameter("visibility")
	var mist := {"minute": 720, "weather": "Mist", "look": "auto"}
	climate.update(Vector3.ZERO, "", true, false, mist)
	_check(weather.woods.get_shader_parameter("visibility") < rain_visibility, "Mist left woods exposed")
	climate.update(Vector3.ZERO, "", true, true, mist)
	_check(not weather.shelf.visible, "Indoor woods visible")
	climate.update(Vector3.ZERO, "", true, false, mist)
	_check(weather.shelf.visible, "Missing woods after leaving shelter")
	var rim := weather.shelf.mesh as CylinderMesh
	_check(rim.top_radius < 36. and rim.flip_faces, "Shelf outside Performance view")
	var sky := weather.sky
	_check_quarry(climate, weather)
	for front in ["Clear tide", "Swell", "Clear tide"]:
		for minute in [720, 1320]:
			var report := {"minute": minute, "weather": front, "look": "auto", "place": "fenn"}
			climate.update(Vector3.ZERO, "fenn", true, false, report)
			_check(weather.shelf.visible and weather.shelf.material_override == weather.reef, "Missing reef shelf")
			_check(sky.fog_mode == Environment.FOG_MODE_DEPTH, "Missing reef depth")
			_check(is_equal_approx(sky.fog_density, 1.), "Visible terrain at the clip plane")
			_check(weather.backdrop.get_shader_parameter("reef_weight") == 1., "Missing water")
			_check(weather.backdrop.get_shader_parameter("horizon") == sky.fog_light_color, "Palette mismatch")
			_check(weather.shelf.visible, "Missing distant reef")
			for key in ["Colony", "Conservatory", "ExteriorRock", "Kelp"]:
				_check(surfaces[key].get_shader_parameter("reef_weight") == 1., "Missing water light on " + key)
			_check(weather.reef.get_shader_parameter("water") == sky.fog_light_color, "Shelf palette mismatch")
			var old := .98 if front == "Swell" else .89
			_check(absf(pow(.5, sky.fog_depth_curve) - old * pow(.5, 1.18)) < .005, "Midpoint changed")
			for arm in [32., 42., 52.]:
				climate.camera_depth(arm, arm + 16.)
				_check(sky.fog_depth_end > arm + 5. and sky.fog_depth_end < arm + 16., "Reef party obscured on phone")
			for arm in [4., 9., 15., 20.7]:
				climate.camera_depth(arm)
				_check(sky.fog_depth_begin < arm and sky.fog_depth_end > arm, "Hero outside haze interval")
				_check(sky.fog_depth_end < 36., "Performance preset clips before full haze")
	climate.update(Vector3.ZERO, "rook", true, false, {"minute": 720, "weather": "Fair", "look": "sun"})
	_check(not weather.shelf.visible, "Reef leaked into orchard")
	_check(surfaces.ExteriorRock.get_shader_parameter("reef_weight") == 0., "Water light leaked into orchard")
	_check(weather.backdrop.get_shader_parameter("reef_weight") == 0., "Water leaked into orchard")
	_check(sky.fog_density < 1. and is_equal_approx(sky.fog_depth_curve, 1.28), "Orchard curve changed")
	climate.update(Vector3.ZERO, "alden", true, false, {"minute": 720, "weather": "Fair", "look": "sun"})
	_check(not weather.shelf.visible, "Reef leaked into valley")
	_check(sky.fog_mode == Environment.FOG_MODE_EXPONENTIAL, "Valley fog did not reset")
	var clear := {"minute": 720, "weather": "Fair", "look": "sun"}
	climate.update(Vector3.ZERO, "", true, false, clear)
	_check(weather.shelf.visible and weather.shelf.material_override == weather.woods, "Missing woods on return")
	_check(weather.woods.get_shader_parameter("visibility") > rain_visibility, "Rain lingered in woods")
	var valley_density: float = sky.fog_density
	var colors := {}
	var relief := {}
	for region in ["brine", "rowan", "clinker", "rime", "delta"]:
		var day := clear.duplicate()
		day.place = region
		climate.update(Vector3.ZERO, "", true, false, day)
		_check(not weather.shelf.visible, "Woods leaked into " + region)
		colors[sky.fog_light_color] = true
		relief[weather.backdrop.get_shader_parameter("relief")] = true
		_check(weather.backdrop.get_shader_parameter("horizon") == sky.fog_light_color, "Road palette mismatch")
	_check(colors.size() == 5 and relief.size() == 5, "Road landscape did not change with district")
	climate.update(Vector3.ZERO, "", true, false, clear)
	_check(is_equal_approx(sky.fog_density, valley_density), "Vale density changed at the same hour")
	for front in ["Fair", "Rain", "Mist", "Storm"]:
		var report := {"minute": 760, "weather": front, "look": "", "place": "brine"}
		climate.update(Vector3(0, 0, 160), "", true, false, report)
		_check(sky.fog_mode == Environment.FOG_MODE_DEPTH and sky.fog_density == 1., "Road horizon exposed")
		_check(weather.backdrop.get_shader_parameter("highlands"), "Missing road backdrop")
		for far_plane in [36., 42., 112.]:
			for arm in [5., 12., 20.7]:
				climate.camera_depth(arm, far_plane)
				_check(sky.fog_depth_begin >= arm and sky.fog_depth_end < far_plane, "Road camera clips before horizon")
	climate.update(Vector3.ZERO, "", true, false, clear)
	_check(weather.backdrop.get_shader_parameter("highlands"), "Missing Vale backdrop")
	_check(sky.fog_mode == Environment.FOG_MODE_DEPTH and sky.fog_density == 1., "Vale horizon exposed")
	_check(weather.backdrop.get_shader_parameter("horizon") == sky.fog_light_color, "Vale palette mismatch")
	for far_plane in [36., 42., 112.]:
		for arm in [5., 12., 20.7]:
			climate.camera_depth(arm, far_plane)
			_check(sky.fog_depth_begin >= arm and sky.fog_depth_end < far_plane, "Vale clips before horizon")
	climate.update(Vector3.ZERO, "alden", true, false, clear)
	_check(not weather.backdrop.get_shader_parameter("highlands"), "Vale backdrop leaked into origin")
	_check(sky.fog_mode == Environment.FOG_MODE_EXPONENTIAL, "Origin fog did not reset")
	climate.free()
	weather.free()
	print("Reef fog checks, failures ", failures)
	quit(int(failures > 0))
