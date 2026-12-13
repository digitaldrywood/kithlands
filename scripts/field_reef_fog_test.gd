extends SceneTree
## Verify the atmospheric hand-off independently of the camera pixel test.
var failures := 0


func _initialize() -> void:
	call_deferred("_study")


func _check(ok: bool, label: String) -> void:
	if not ok:
		push_error(label)
		failures += 1


func _study() -> void:
	var weather := preload("res://atmosphere.gd").new()
	var climate := preload("res://field_climate.gd").new()
	var camera := Camera3D.new()
	var valley := Node3D.new()
	root.add_child(weather)
	weather.add_child(valley)
	weather.add_child(camera)
	weather.setup(valley, camera)
	root.add_child(climate)
	# Exercise the real climate without loading or playing the ambience tracks.
	climate.environment = weather
	climate.add_child(climate.daylight)
	climate.add_child(climate.ground_weather)
	_check(weather.shelf.get_parent() == camera, "Shelf detached from camera")
	var rim := weather.shelf.mesh as CylinderMesh
	_check(rim.top_radius < 36. and rim.flip_faces, "Shelf outside Performance view")
	var sky := weather.sky
	for front in ["Clear tide", "Swell", "Clear tide"]:
		for minute in [720, 1320]:
			var report := {"minute": minute, "weather": front, "look": "auto", "place": "fenn"}
			climate.update(Vector3.ZERO, "fenn", true, false, report)
			_check(sky.fog_mode == Environment.FOG_MODE_DEPTH, "Missing reef depth")
			_check(is_equal_approx(sky.fog_density, 1.), "Visible terrain at the clip plane")
			_check(weather.backdrop.get_shader_parameter("submerged"), "Missing water")
			_check(weather.backdrop.get_shader_parameter("horizon") == sky.fog_light_color, "Palette mismatch")
			_check(weather.shelf.visible, "Missing distant reef")
			_check(weather.reef.get_shader_parameter("water") == sky.fog_light_color, "Shelf palette mismatch")
			var old := .98 if front == "Swell" else .89
			_check(absf(pow(.5, sky.fog_depth_curve) - old * pow(.5, 1.18)) < .005, "Midpoint changed")
			for arm in [4., 9., 15., 20.7]:
				climate.camera_depth(arm)
				_check(sky.fog_depth_begin < arm and sky.fog_depth_end > arm, "Hero outside haze interval")
				_check(sky.fog_depth_end < 36., "Performance preset clips before full haze")
	climate.update(Vector3.ZERO, "rook", true, false, {"minute": 720, "weather": "Fair", "look": "sun"})
	_check(not weather.shelf.visible, "Reef leaked into orchard")
	_check(not weather.backdrop.get_shader_parameter("submerged"), "Water leaked into orchard")
	_check(sky.fog_density < 1. and is_equal_approx(sky.fog_depth_curve, 1.28), "Orchard curve changed")
	climate.update(Vector3.ZERO, "alden", true, false, {"minute": 720, "weather": "Fair", "look": "sun"})
	_check(not weather.shelf.visible, "Reef leaked into valley")
	_check(sky.fog_mode == Environment.FOG_MODE_EXPONENTIAL, "Valley fog did not reset")
	climate.free()
	weather.free()
	print("Reef fog checks, failures ", failures)
	quit(int(failures > 0))
