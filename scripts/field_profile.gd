extends Node
## Only for an isolated expedition build with a disposable save.
## Measure actual rendered frame intervals. Timers, dt and displayed average
## FPS cannot capture loading stalls or infrequent slow frames.
var game
var _stamps: Array[int] = []
var _draws: Array[int] = []
var _triangles: Array[int] = []
var _gpu_times: Array[float] = []
var _timed_viewport := RID()
var _fighting := 0
var _frame_start := 0
var _draw_start := 0
var _sampling := false
var _failed := false
var _tones := OS.get_environment("FIELD_TONES") == "1"
var _road_doors := OS.get_environment("FIELD_ROAD_DOORS") == "1"
var _facades := _road_doors or OS.get_environment("FIELD_FACADES") == "1"
var _deck_stride := OS.get_environment("FIELD_DECK_STRIDE") == "1"
var _landings := _deck_stride or OS.get_environment("FIELD_LANDINGS") == "1"
var _paving := _landings or OS.get_environment("FIELD_PAVING") == "1"
var _deck_walk := _deck_stride or OS.get_environment("FIELD_DECK_WALK") == "1"
var _quay := OS.get_environment("FIELD_QUAY") == "1"
var _road_seams := OS.get_environment("FIELD_ROAD_SEAMS") == "1"
var _track_weather := _quay or _road_seams or _facades or _paving or OS.get_environment("FIELD_TRACK_WEATHER") == "1"
var _tracks := _track_weather or OS.get_environment("FIELD_TRACKS") == "1"
var _tide_clock := int(OS.get_environment("FIELD_TIDE_CLOCK")) if OS.has_environment("FIELD_TIDE_CLOCK") else -1
var _sigils := OS.get_environment("FIELD_SIGILS") == "1"
var _causeways := OS.get_environment("FIELD_CAUSEWAYS") == "1"
var _confluence := _causeways or OS.get_environment("FIELD_CONFLUENCE") == "1"
var _galleries := OS.get_environment("FIELD_GALLERIES") == "1"
var _works := OS.get_environment("FIELD_CAVERNS") == "works"
var _wards := OS.get_environment("FIELD_CAVERNS") == "wards"
var _caverns := _works or _wards or OS.get_environment("FIELD_CAVERNS") == "1"
var _hearths := OS.get_environment("FIELD_HEARTHS") == "1"
var _foothills := OS.get_environment("FIELD_FOOTHILLS") == "1"
var _beyond := _hearths or _foothills or _sigils or _confluence or _galleries or _caverns or _tracks or OS.get_environment("FIELD_BEYOND") == "1"
var _banks := OS.get_environment("FIELD_BANKS") == "1"
var _roots := OS.get_environment("FIELD_ROOTS") == "1"
var _rails := OS.get_environment("FIELD_RAILS") == "1"
var _axles := OS.get_environment("FIELD_AXLES") == "1"
var _interiors := _axles or OS.get_environment("FIELD_INTERIORS") == "1"
var _shop_fronts := OS.get_environment("FIELD_SHOP_FRONTS") == "1"
var _shop_roofs := _shop_fronts or OS.get_environment("FIELD_SHOP_ROOFS") == "1"
var _foundations := _shop_roofs or OS.get_environment("FIELD_FOUNDATIONS") == "1"
var _booths := OS.get_environment("FIELD_BOOTH_WALK") == "1"
var _outcrops := OS.get_environment("FIELD_OUTCROPS") == "1"
var _slopes := OS.get_environment("FIELD_SLOPES") == "1"
var _ridges := OS.get_environment("FIELD_RIDGES") == "1"
var _coast_motion := false
var _coast_recording: CoastRecording
var _bridge_angles := false
var _bank_jump := false
var _bridge_turn := false
var _backing := false
var _foot_bridge := false


func _ready() -> void:
	game = get_parent()
	if OS.get_environment("FIELD_TRACE_FRAMES") == "1":
		get_tree().process_frame.connect(func(): _frame_start = Time.get_ticks_usec())
		RenderingServer.frame_pre_draw.connect(func(): _draw_start = Time.get_ticks_usec())
	RenderingServer.frame_post_draw.connect(_sample)
	call_deferred("_tour")


func _sample() -> void:
	if not _sampling:
		return
	_stamps.append(Time.get_ticks_usec())
	if _stamps.size() > 1 and _stamps[-1] - _stamps[-2] >= 50000 and _frame_start >= _stamps[-2] and _draw_start >= _frame_start:
		print("PROFILE hitch ", JSON.stringify({
			"elapsed_ms": (_stamps[-1] - _stamps.front()) * .001,
			"between_ms": (_frame_start - _stamps[-2]) * .001,
			"scene_ms": (_draw_start - _frame_start) * .001,
			"draw_ms": (_stamps[-1] - _draw_start) * .001,
			"combat": game.state.get("combat", false),
			"warnings": game.ground_warnings.size(),
			"events": game.state.events.map(func(hit): return hit.get("kind", "")) if game.state.get("events") else []
		}))
	if _timed_viewport.is_valid():
		var elapsed := RenderingServer.viewport_get_measured_render_time_gpu(_timed_viewport)
		if is_finite(elapsed) and elapsed > 0.:
			_gpu_times.append(elapsed)
	_draws.append(int(Performance.get_monitor(Performance.RENDER_TOTAL_DRAW_CALLS_IN_FRAME)))
	_triangles.append(int(Performance.get_monitor(Performance.RENDER_TOTAL_PRIMITIVES_IN_FRAME)))
	if game.state.get("combat", false):
		_fighting += 1


func _benchmark_camera() -> Array:
	var camera: Camera3D = game.camera
	var pose := camera.get_camera_transform()
	var size := get_viewport().get_visible_rect().size
	var values := [camera.fov, size.x, size.y]
	for axis in [pose.origin, pose.basis.x, pose.basis.y, pose.basis.z]:
		values.append_array([axis.x, axis.y, axis.z])
	var sky: Environment = game.climate.environment.sky
	values.append_array([sky.fog_depth_begin, sky.fog_depth_end])
	return values


func _focus_study(target: Vector3) -> void:
	var camera: Camera3D = game.camera
	camera.look_at(target)
	game.climate.camera_depth(camera.global_position.distance_to(target), camera.far)


func _travel_key(code: Key, pressed: bool) -> void:
	var event := InputEventKey.new()
	event.keycode = code
	event.pressed = pressed
	Input.parse_input_event(event)
	Input.flush_buffered_events()


func _window(label: String, ms: int, expected_camera: Array = [], walking := false) -> void:
	_stamps.clear()
	_gpu_times.clear()
	_draws.clear()
	_triangles.clear()
	_fighting = 0
	var held := KEY_NONE
	var quarter_us := ms * 1000. / 4.
	_sampling = true
	var start := Time.get_ticks_msec()
	# A fully occluded desktop window may stop presenting altogether.
	# Count from the first actual draw and allow a brief foreground recovery.
	while Time.get_ticks_msec() - start < ms + 12000:
		await get_tree().process_frame
		if walking and not _stamps.is_empty():
			var phase := floori(float(_stamps.back() - _stamps.front()) / quarter_us)
			var next := KEY_S if phase % 2 == 0 else KEY_W
			if next != held and phase < 4:
				if held != KEY_NONE:
					_travel_key(held, false)
				_travel_key(next, true)
				held = next
		if _stamps.size() > 1 and _stamps.back() - _stamps.front() >= ms * 1000:
			break
	_sampling = false
	if held != KEY_NONE:
		_travel_key(held, false)
	if _stamps.size() < 2 or _stamps.back() - _stamps.front() < ms * 1000:
		push_error("Insufficient rendered frames for " + label + ". Keep the window visible.")
		_failed = true
		return
	var intervals: Array[int] = []
	for i in range(1, _stamps.size()):
		intervals.append(_stamps[i] - _stamps[i - 1])
	intervals.sort()
	_draws.sort()
	_triangles.sort()
	var n := intervals.size()
	var paired := not expected_camera.is_empty()
	var camera := _benchmark_camera() if paired else []
	var expected_hud: bool = paired and game.world.origins.any(func(zone): return zone.id == label)
	var atmosphere: Environment = game.climate.environment.sky
	var layered := atmosphere.fog_mode == Environment.FOG_MODE_DEPTH
	if paired and (
		camera != expected_camera
		or game.hud.visible != expected_hud
		or game.sky.visible != expected_hud
	):
		push_error("Mismatched benchmark view " + label)
		_failed = true
	print(
		"PROFILE ",
		label,
		" ",
		JSON.stringify(
			{
				"frames": n + 1,
				"layered": layered,
				"density": atmosphere.fog_density,
				"curve": atmosphere.fog_depth_curve if layered else 0.,
				"camera": camera,
				"hud": game.hud.visible,
				"combat_frames": _fighting,
				"fps": snappedf(1e6 * n / (_stamps.back() - _stamps.front()), .1),
				"median_ms": intervals[n >> 1] * .001,
				"p95_ms": intervals[floori(.95 * n)] * .001,
				"slowest_ms": intervals.back() * .001,
				"calls": _draws[n >> 1],
				"primitives": _triangles[n >> 1],
				"nodes": Performance.get_monitor(Performance.OBJECT_NODE_COUNT),
				"static_bytes": OS.get_static_memory_usage(),
				"texture_bytes": Performance.get_monitor(Performance.RENDER_TEXTURE_MEM_USED),
				"buffer_bytes": Performance.get_monitor(Performance.RENDER_BUFFER_MEM_USED),
				"resources": Performance.get_monitor(Performance.OBJECT_RESOURCE_COUNT),
				"gpu_bytes": Performance.get_monitor(Performance.RENDER_VIDEO_MEM_USED)
			}
		)
	)
	if OS.has_feature("web"):
		await get_tree().create_timer(.6, true, false, true).timeout
		if paired:
			await _wait_for_capture(label)
	elif not (walking and OS.get_environment("FIELD_LIVE_NO_CAPTURE") == "1"):
		_save_capture(label)


func _wait_for_capture(label: String) -> void:
	if not OS.has_feature("web"):
		return
	var browser = JavaScriptBridge.get_interface("window")
	var deadline := Time.get_ticks_msec() + 8000
	while browser.benchmarkCaptured is String and browser.benchmarkCaptured != label:
		if Time.get_ticks_msec() >= deadline:
			push_error("Missing capture for " + label)
			_failed = true
			break
		await get_tree().process_frame


func _save_capture(label: String) -> void:
	var prefix := OS.get_environment("PROFILE_OUT")
	if prefix.is_empty():
		return
	var image := get_viewport().get_texture().get_image()
	if not image or image.is_empty() or image.save_png(prefix + "-" + label + ".png") != OK:
		push_error("Unable to save native capture for " + label)
		_failed = true


class CoastRecording:
	const ARCS := ["fenn-coast", "rook-coast", "rook-vent"]
	const FRAMES := 145
	const BYTE_LIMIT := 192 * 1024 * 1024
	var folder: String
	var count := 0
	var bytes := 0

	func start(prefix: String) -> Error:
		if prefix.is_empty():
			return ERR_INVALID_PARAMETER
		folder = prefix + "-coast"
		if DirAccess.dir_exists_absolute(folder):
			return ERR_ALREADY_EXISTS
		return DirAccess.make_dir_absolute(folder)

	func capture(label: String, frame: int, image: Image) -> Error:
		if count >= ARCS.size() * FRAMES or label != ARCS[count / FRAMES] or frame != count % FRAMES:
			return ERR_INVALID_DATA
		if not image or image.is_empty() or image.get_size() != Vector2i(1280, 720):
			return ERR_INVALID_DATA
		var data := image.save_jpg_to_buffer(.92)
		if data.is_empty():
			return ERR_FILE_CORRUPT
		if bytes + data.size() > BYTE_LIMIT:
			return ERR_OUT_OF_MEMORY
		var name := "%s-%03d.jpg" % [label, frame]
		if OS.has_feature("web"):
			var browser = JavaScriptBridge.get_interface("window")
			browser.recordCoastFrame(name, Marshalls.raw_to_base64(data))
			bytes += data.size()
			count += 1
			return OK
		var path := folder.path_join(name)
		var file := FileAccess.open(path, FileAccess.WRITE)
		if not file:
			return FileAccess.get_open_error()
		var written := file.store_buffer(data)
		file.flush()
		var valid := written and file.get_error() == OK and file.get_length() == data.size()
		file.close()
		if not valid:
			DirAccess.remove_absolute(path)
			return ERR_FILE_CANT_WRITE
		bytes += data.size()
		count += 1
		return OK


func _stage_region(snapshot: Dictionary, zone: Dictionary) -> void:
	snapshot.story.id = zone.id
	snapshot.story.name = zone.name
	snapshot.sky.place = zone.id
	snapshot.events = []
	snapshot.combat = false
	snapshot.target = ""
	for key in ["scout_id", "can_scout", "focus", "reinforcements"]:
		snapshot.erase(key)
	snapshot.nearby = []
	snapshot.can_swap = false
	snapshot.hide_objective = true
	snapshot.erase("interrupted")
	snapshot.erase("mount")
	if snapshot.has("storage"):
		snapshot.storage.mailbox = false
		snapshot.storage.accessible = false


func _gesture_button(button: Control) -> Array:
	var center := button.get_global_transform_with_canvas() * (button.size * .5)
	return [center.x, center.y]


func _caster_study() -> void:
	game.link.set_process(false)
	while game.link.in_flight:
		await get_tree().process_frame
	game.set_process(false)
	var browser = JavaScriptBridge.get_interface("window")
	var caster = game.actors[game.state.party[2].id]
	var tank = game.actors[game.state.party[0].id]
	var enemy = game.actors[game.state.scout_id]
	var origin: Vector3 = caster.position + Vector3.UP * caster.anchor_height * .63
	var destination: Vector3 = enemy.position + Vector3(-1.45, 0., 1.66)
	destination.y = tank._surface_height(destination)
	var quiet: bool = game.shelf.settings.values.motion > 0
	for actor in game.actors.values():
		actor.set_process(false)
	get_tree().paused = true
	tank.position = destination
	tank.reset_physics_interpolation()
	enemy.telegraph({"radius": 1.65, "duration": 1., "remaining": .4, "aoe_x": destination.x, "aoe_z": destination.z})
	enemy.update_ground_warning(0.)
	for school in ["mend", "Springkeeper", "Field Alchemist", "Fen Druid", "Oathkeeper"]:
		var healing: bool = school == "mend"
		var body = tank if healing else enemy
		var target: Vector3 = body.position + Vector3.UP * body.anchor_height * .55
		var shot: String = "" if healing else game.feedback.school_shot("leaf", school)
		var tween: Tween = game.feedback.spell(origin, target, Color("9efddd"), healing, false, func(): pass, body, shot, false, quiet)
		tween.pause()
		var stream: MeshInstance3D = game.feedback.get_child(-1)
		var paint: ShaderMaterial = stream.material_override
		var distance: float = origin.distance_to(target)
		var duration := clampf(distance * .032, .14, .29) if healing else .19 if quiet else clampf(distance * .056, .25, .46)
		for step in 3:
			tween.custom_step(duration * (.24 if step == 0 else .18))
			await RenderingServer.frame_post_draw
			var label: String = school.to_snake_case() + "-" + str(step)
			browser.casterSample = JSON.stringify({"label": label, "camera": _benchmark_camera(), "quiet": quiet, "age": paint.get_shader_parameter("age"), "shot": shot, "distance": distance})
			await _wait_for_capture(label)
		tween.kill()
		stream.free()
	get_tree().paused = false
	browser.casterSample = "done"


func _gesture_study() -> void:
	var window = JavaScriptBridge.get_interface("window")
	while is_inside_tree():
		await RenderingServer.frame_post_draw
		var actor = game.actors[game.state.party[int(game.state.leader)].id]
		var picker = game.gestures
		window.gestureSample = JSON.stringify({
			"action": actor.social.action,
			"combat": game.state.combat,
			"recovering": game.state.party.any(func(m): return not game.actors[m.id].social._departure.is_empty()),
			"leader": game.state.leader,
			"busy": game.state.party.filter(func(m): return game.actors[m.id].social.action != "").size(),
			"entry": picker.field.is_visible_in_tree(),
			"picker": picker.commands.sit.is_visible_in_tree(),
			"guide": game.bag.visible and game.bag.secondary_id == "gestures",
			"trigger": _gesture_button(game.bag.secondary),
			"sit": _gesture_button(picker.commands.sit),
			"jump": actor.jumping,
			"time": actor.social._time,
			"seat": actor.social._seat,
			"mounting": actor.mounting,
			"mounted": actor.mount != null,
			"dismounting": not actor._seat_pose.is_empty(),
			"reduced": actor.reduced_windup
		})


func _vault_preview(id: String) -> bool:
	if game.state.get("scout_id") != id or not game.actors.has(id) or game.state.get("target"):
		return false
	var leader: Node3D = game.actors[game.state.party[int(game.state.leader)].id]
	var start := leader.position
	if id == "lock_captain":
		game._orbit_view(524. * .006, -47. * .004)
	await get_tree().create_timer(.45).timeout
	await RenderingServer.frame_post_draw
	_save_capture(id + "-preview")
	for pressed in [true, false]:
		var key := InputEventKey.new()
		key.keycode = KEY_TAB
		key.physical_keycode = KEY_TAB
		key.pressed = pressed
		get_viewport().push_input(key, true)
	var deadline := Time.get_ticks_msec() + 5000
	while game.state.get("target") != id:
		if Time.get_ticks_msec() > deadline:
			return false
		await get_tree().process_frame
	var settle := Time.get_ticks_msec() + 1200
	while Time.get_ticks_msec() < settle:
		await get_tree().process_frame
		var focus: Dictionary = game.state.get("focus", {})
		if game.state.get("target") != id or game.state.combat or focus.get("closing") or not focus.get("scouting") or not leader.position.is_equal_approx(start):
			return false
	await RenderingServer.frame_post_draw
	_save_capture(id + "-selected")
	var actor = game.actors[id]
	var point: Vector3 = actor.position + Vector3.UP * actor.anchor_height * .58
	var pixel: Vector2 = game.camera.unproject_position(point)
	var hit: Dictionary = game._pick_field(pixel, "")
	print("PROFILE scout ", id, " ", pixel, " ", hit)
	return not _failed and actor.visible and game.camera.is_position_in_frustum(point) and hit.get("target") == id


func _dive_study() -> void:
	var deadline := Time.get_ticks_msec() + 18000
	while Time.get_ticks_msec() < deadline:
		await RenderingServer.frame_post_draw
		for actor in game.ground_warnings:
			if actor.kind != "bat" or not actor.warning.visible:
				continue
			var paint: ShaderMaterial = actor.warning.material_override
			var age: float = paint.get_shader_parameter("charge")
			if age < .42 or age > .68:
				continue
			game.link.set_process(false)
			while game.link.in_flight and Time.get_ticks_msec() < deadline:
				await get_tree().process_frame
			if game.link.in_flight or not actor.warning.visible:
				push_error("Dive ended before capture")
				_failed = true
				return
			age = paint.get_shader_parameter("charge")
			var pattern: int = paint.get_shader_parameter("pattern")
			if pattern != 6:
				push_error("Missing wing warning")
				_failed = true
				return
			get_tree().paused = true
			for variant in [0, pattern]:
				paint.set_shader_parameter("pattern", variant)
				await RenderingServer.frame_post_draw
				await RenderingServer.frame_post_draw
				if paint.get_shader_parameter("pattern") != variant:
					push_error("Dive changed during capture")
					_failed = true
					get_tree().paused = false
					return
				var label := "dive-" + str(variant)
				_capture_motion(label, {"charge": age, "radius": actor.warning.scale.x, "camera": _benchmark_camera()})
				if OS.has_feature("web"):
					await _wait_for_capture(label)
			get_tree().paused = false
			return
	push_error("No flying enemy reached mid-cast")
	_failed = true


func _tour() -> void:
	var strides := OS.get_environment("FIELD_STRIDE_STUDY") == "1"
	if not OS.has_feature("web") and (strides or OS.get_environment("FIELD_JUMP_STUDY") == "1") and OS.has_environment("FIELD_JUMP_ROSTER"):
		var laps := 1
		if strides and OS.get_environment("FIELD_LIVE_FRAMES") == "1" and OS.has_environment("FIELD_LIVE_LAPS"):
			laps = OS.get_environment("FIELD_LIVE_LAPS").to_int()
		var passed := laps > 0 and laps <= 30
		if passed:
			for lap in range(1, laps + 1):
				if not await _native_motion(strides, lap):
					passed = false
					break
		var result := "PROFILE headless samples validated" if DisplayServer.get_name() == "headless" else "PROFILE finished"
		print(result if passed else "PROFILE incomplete")
		await game.shutdown(int(not passed))
		return
	while not game.booted:
		await get_tree().process_frame
	await RenderingServer.frame_post_draw
	print("PROFILE first_frame_ms ", Time.get_ticks_msec())
	print("PROFILE revision ", ProjectSettings.get_setting("kithlands/benchmark_revision", "unknown"))
	print("PROFILE renderer ", RenderingServer.get_current_rendering_driver_name(), " ", RenderingServer.get_current_rendering_method())
	game.curtain.hide()
	var dive := OS.get_environment("FIELD_DIVE_STUDY") == "1"
	if OS.has_feature("web"):
		dive = "dive_study=1" in str(JavaScriptBridge.get_interface("window").location.search).trim_prefix("?").split("&")
	if dive:
		await _dive_study()
		print("PROFILE incomplete" if _failed else "PROFILE finished")
		if not OS.has_feature("web"):
			await game.shutdown(int(_failed))
		return
	await get_tree().create_timer(2.).timeout
	var preview := OS.get_environment("FIELD_VAULT_PREVIEW")
	if not OS.has_feature("web") and not preview.is_empty():
		var selected := await _vault_preview(preview)
		print("PROFILE finished" if selected else "PROFILE incomplete")
		await game.shutdown(int(not selected))
		return
	var benchmark := OS.get_environment("FIELD_BENCHMARK") == "1"
	var plaza_center := OS.get_environment("FIELD_PLAZA_CENTER") == "1"
	var air := OS.get_environment("FIELD_AIR") == "1"
	_bank_jump = OS.get_environment("FIELD_BANK_JUMP") == "1"
	_bridge_angles = _bank_jump or OS.get_environment("FIELD_BRIDGE_ANGLES") == "1"
	_foot_bridge = OS.get_environment("FIELD_FOOT_BRIDGE") == "1"
	_bridge_turn = OS.get_environment("FIELD_BRIDGE_TURN") == "1"
	var bound := _bridge_turn or _foot_bridge or _bridge_angles or OS.get_environment("FIELD_BRIDGE_JUMP") == "1"
	_backing = OS.get_environment("FIELD_REIN_BACK") == "1"
	var riding := _backing or OS.get_environment("FIELD_RIDER_GRADE") == "1" or bound
	var guardian_stride := false
	var guardian_contact := false
	var newt_bite := false
	var lockjaw_bite := false
	var receiver := "rook"
	var turning_guardian := false
	var lunging_guardian := false
	var local_lunge := false
	var slow_pivot := false
	var pursuit := false
	var braking := false
	var standing_lunge := false
	var goblin_turn := false
	var slow_goblin := false
	var pivot := OS.get_environment("FIELD_PIVOT") == "1"
	var school_shadows := OS.get_environment("FIELD_SCHOOL_SHADOWS") == "1"
	var shoal := OS.get_environment("FIELD_SHOAL") == "1"
	var lens_pass := OS.get_environment("FIELD_LENS_PASS") == "1"
	var roost := false
	var quivers := OS.get_environment("FIELD_QUIVERS") == "1"
	var blocked_trail := OS.get_environment("FIELD_TRAIL_FEET") == "blocked"
	var trail_feet := blocked_trail or OS.get_environment("FIELD_TRAIL_FEET") == "1"
	var forage := false
	var court_flight := OS.get_environment("FIELD_COURT_FLIGHT") == "1"
	var escape_path := false
	var wolf_fit := OS.get_environment("FIELD_WOLF_FIT") == "1"
	var goblin_fit := OS.get_environment("FIELD_GOBLIN_FIT") in ["1", "knees"]
	var knee_fit := OS.get_environment("FIELD_GOBLIN_FIT") == "knees" or OS.get_environment("FIELD_NEWT_FIT") == "knees"
	var lockjaw_fit := OS.get_environment("FIELD_LOCKJAW_FIT") == "1"
	var newt_face := OS.get_environment("FIELD_NEWT_FACE") == "1"
	var newt_fit := newt_face or OS.get_environment("FIELD_NEWT_FIT") in ["1", "knees"]
	var mist_study := OS.get_environment("FIELD_MIST_STUDY") == "1"
	var flame_study := OS.get_environment("FIELD_FLAME_STUDY") == "1"
	var stone_flight := false
	var tide_flight := OS.get_environment("FIELD_TIDE_FLIGHT") == "1"
	var archive_frames: Array = []
	var necks: Array = []
	var forms: Array = []
	if not OS.has_feature("web") and OS.has_environment("FIELD_ARCHIVE_FRAMES"):
		var frames = JSON.parse_string(FileAccess.get_file_as_string(OS.get_environment("FIELD_ARCHIVE_FRAMES")))
		if not frames is Array or frames.is_empty() or not frames.all(func(frame): return frame is Dictionary and frame.get("kind") == "archivist" and frame.has_all(["id", "hp", "phase", "cast", "remaining"])):
			push_error("Invalid Archivist encounter frames")
			await game.shutdown(1)
			return
		archive_frames = frames
		benchmark = true
	if not OS.has_feature("web") and OS.has_environment("FIELD_ENEMY_ROSTER"):
		forms = JSON.parse_string(FileAccess.get_file_as_string(OS.get_environment("FIELD_ENEMY_ROSTER")))
		if forms.is_empty():
			push_error("Missing enemy forms")
			await game.shutdown(1)
			return
	var cross_slope := false
	var flight := OS.get_environment("FIELD_FLIGHT") == "1"
	var ash_trail := OS.get_environment("FIELD_ASH_TRAIL") == "1"
	var shift := OS.get_environment("FIELD_SQUARE") == "shift"
	var square := shift or OS.get_environment("FIELD_SQUARE") == "1"
	var conversation := OS.get_environment("FIELD_CONVERSATION") == "1"
	var glass := OS.get_environment("FIELD_GLASS") == "1"
	var doorways := OS.get_environment("FIELD_DOORWAYS") == "1"
	var crowns := OS.get_environment("FIELD_CROWNS") == "1"
	var sweep := OS.get_environment("FIELD_REEF_SWEEP") == "1"
	var bounce := OS.get_environment("FIELD_LAVA_BOUNCE") == "1"
	_coast_motion = OS.get_environment("FIELD_COAST_MOTION") == "1"
	if OS.get_environment("FIELD_COAST_RECORD") == "1" and not OS.has_feature("web"):
		_coast_motion = true
		benchmark = true
		_coast_recording = CoastRecording.new()
		var result := _coast_recording.start(OS.get_environment("PROFILE_OUT"))
		if result != OK:
			push_error("Coast recording needs a fresh PROFILE_OUT prefix: " + error_string(result))
			print("PROFILE incomplete")
			await game.shutdown(1)
			return
	var geology := OS.get_environment("FIELD_GEOLOGY") == "1" or sweep or bounce or _coast_motion
	var orbit := OS.get_environment("FIELD_ORBIT") == "1"
	var exposures := OS.get_environment("FIELD_EXPOSURES") == "1"
	var all_arrivals := OS.get_environment("FIELD_ALL_ARRIVALS") == "1"
	var garden := OS.get_environment("FIELD_GARDEN") == "1"
	var patrol_sites := OS.get_environment("FIELD_PATROL_SITES") == "1"
	var caches := OS.get_environment("FIELD_HOLLOW") == "all"
	var hollow := caches or OS.get_environment("FIELD_HOLLOW") == "1"
	var crossing := OS.get_environment("FIELD_CROSSING") == "1"
	var exhibit := OS.get_environment("FIELD_WILDLIFE")
	var contact_study := OS.get_environment("FIELD_CONTACT_STUDY") == "1" or OS.get_environment("FIELD_WARD_STUDY") == "1"
	var frontline := OS.get_environment("FIELD_SLASH_STUDY") == "1"
	var chord_study := OS.get_environment("FIELD_CHORD_STUDY") == "1"
	var final_study := OS.get_environment("FIELD_FINISHER_STUDY") == "1"
	var pulse_study := OS.get_environment("FIELD_PULSE_STUDY") == "1"
	var mend_study := OS.get_environment("FIELD_MEND_STUDY") == "1"
	var ankle_fit := false
	var brake_turn := false
	var jump_study := false
	var jump_views := ["side", "rear", "play"]
	var jump_modes := ["standing", "moving"]
	var gather_turn := OS.get_environment("FIELD_GATHER_TURN") == "1"
	var retarget := OS.get_environment("FIELD_RETARGET") == "1"
	var cross_strike := OS.get_environment("FIELD_CROSS_STRIKE") == "1"
	var strike_turn := retarget or cross_strike
	var air_strike := false
	var rear_draw := false
	var close_draw := false
	var wrist_study := false
	var cuff_study := ""
	var grip_study := false
	var strike_height := 0.
	var far_planes := false
	var climate_fronts := {}
	var laps := int(OS.get_environment("FIELD_TRAVEL_LAPS"))
	if OS.has_feature("web"):
		var search := str(JavaScriptBridge.get_interface("window").location.search)
		var flags := search.trim_prefix("?").split("&")
		if "caster_study=1" in flags:
			await _caster_study()
			return
		if "gesture_study=1" in flags:
			await _gesture_study()
			return
		far_planes = "far_planes=1" in flags
		if "climate=1" in flags:
			_axles = "axles=1" in flags
			_interiors = "interiors=1" in flags
			_shop_fronts = "shop_fronts=1" in flags
			_shop_roofs = _shop_fronts or "shop_roofs=1" in flags
			_foundations = _shop_roofs or "foundations=1" in flags
			_outcrops = "outcrops=1" in flags
			_slopes = "slopes=1" in flags
			_ridges = "ridges=1" in flags
			_booths = "booth_walk=1" in flags
			climate_fronts = JSON.parse_string(JavaScriptBridge.get_interface("window").climateFronts)
		contact_study = "contact_study=1" in flags
		frontline = "slash_study=1" in flags
		chord_study = "chord_study=1" in flags
		final_study = "finisher_study=1" in flags
		mend_study = "mend_study=1" in flags
		pulse_study = "pulse_study=1" in flags
		ankle_fit = "ankle_turn=1" in flags
		brake_turn = ankle_fit or "brake_turn=1" in flags
		gather_turn = "gather_turn=1" in flags
		jump_study = "jump_study=1" in flags
		if jump_study:
			for view in jump_views:
				if "aspect=" + view in flags:
					jump_views = [view]
					break
			for mode in jump_modes:
				if "motion=" + mode in flags:
					jump_modes = [mode]
					break
		air_strike = "air_strike=1" in flags
		cross_strike = "cross_strike=1" in flags
		strike_turn = air_strike or brake_turn or cross_strike or "strike_turn=1" in flags
		rear_draw = "rear_draw=1" in flags
		retarget = "retarget=1" in flags
		close_draw = "close_draw=1" in flags
		wrist_study = "wrist_study=1" in flags
		for mode in ["rigid", "flex"]:
			if "cuff=" + mode in flags:
				cuff_study = mode
		grip_study = "grip_study=1" in flags
		if "strike_low=1" in flags:
			strike_height = 1.12
		elif "strike_high=1" in flags:
			strike_height = 3.36
		benchmark = jump_study or strike_turn or "benchmark=1" in flags
		plaza_center = "plaza_center=1" in flags
		air = "air=1" in flags
		_bank_jump = "bank_jump=1" in flags
		_bridge_angles = _bank_jump or "bridge_angles=1" in flags
		_foot_bridge = "foot_bridge=1" in flags
		_bridge_turn = "bridge_turn=1" in flags
		bound = _bridge_turn or _foot_bridge or _bridge_angles or "bridge_jump=1" in flags
		_backing = "rein_back=1" in flags
		riding = _backing or "rider_grade=1" in flags or bound
		pivot = "pivot=1" in flags
		goblin_turn = "goblin_turn=1" in flags
		slow_goblin = goblin_turn and "slow_goblin=1" in flags
		school_shadows = "school_shadows=1" in flags
		shoal = "shoal=1" in flags
		lens_pass = "lens_pass=1" in flags
		roost = "roost=1" in flags
		quivers = "quivers=1" in flags
		blocked_trail = "trail_feet=blocked" in flags
		trail_feet = blocked_trail or "trail_feet=1" in flags
		forage = "forage=1" in flags
		court_flight = "court_flight=1" in flags
		escape_path = "escape_path=1" in flags
		wolf_fit = "wolf_fit=1" in flags
		goblin_fit = "goblin_fit=1" in flags
		knee_fit = (goblin_fit or "newt_fit=1" in flags) and "knee_fit=1" in flags
		newt_face = "newt_face=1" in flags
		newt_fit = newt_face or "newt_fit=1" in flags
		lockjaw_fit = "lockjaw_fit=1" in flags
		mist_study = "mist_study=1" in flags
		flame_study = "flame_study=1" in flags
		stone_flight = "stone_flight=1" in flags
		tide_flight = "tide_flight=1" in flags
		if "neck_fit=1" in flags:
			necks = JSON.parse_string(JavaScriptBridge.get_interface("window").neckRoster)
		if "archive_phases=1" in flags:
			archive_frames = JSON.parse_string(JavaScriptBridge.get_interface("window").archiveFrames)
		if "enemy_forms=1" in flags:
			forms = JSON.parse_string(JavaScriptBridge.get_interface("window").enemyForms)
		cross_slope = "cross_slope=1" in flags
		flight = "flight=1" in flags
		ash_trail = "ash_trail=1" in flags
		shift = "square=shift" in flags
		square = shift or "square=1" in flags
		conversation = "conversation=1" in flags
		glass = "glass=1" in flags
		doorways = "doorways=1" in flags
		crowns = "crowns=1" in flags
		sweep = "reef_sweep=1" in flags
		bounce = "lava_bounce=1" in flags
		_coast_motion = "coast_motion=1" in flags
		if _coast_motion and "coast_record=1" in flags:
			_coast_recording = CoastRecording.new()
			_coast_recording.folder = "coast"
		geology = "geology=1" in flags or sweep or bounce or _coast_motion
		orbit = "orbit=1" in flags
		exposures = "exposures=1" in flags
		_tones = "tones=1" in flags
		_road_doors = "road_doors=1" in flags
		_facades = _road_doors or "facades=1" in flags
		_deck_stride = "deck_stride=1" in flags
		_landings = _deck_stride or "landings=1" in flags
		_paving = _landings or "paving=1" in flags
		_deck_walk = _deck_stride or "deck_walk=1" in flags
		_road_seams = "road_seams=1" in flags
		_quay = "quay=1" in flags
		_track_weather = _quay or _road_seams or _facades or _paving or "track_weather=1" in flags
		_tracks = _track_weather or "tracks=1" in flags
		_sigils = "sigils=1" in flags
		_causeways = "causeways=1" in flags
		_confluence = _causeways or "confluence=1" in flags
		for flag in flags:
			if flag.begins_with("tide_clock="):
				_tide_clock = int(flag.get_slice("=", 1))
		_galleries = "galleries=1" in flags
		_works = "caverns=works" in flags
		_wards = "caverns=wards" in flags
		_caverns = _works or _wards or "caverns=1" in flags
		_hearths = "hearths=1" in flags
		_foothills = "foothills=1" in flags
		_beyond = _hearths or _foothills or _sigils or _confluence or _galleries or _caverns or _tracks or "beyond=1" in flags
		_roots = "roots=1" in flags
		_rails = "rails=1" in flags
		_banks = "banks=1" in flags
		all_arrivals = "all_arrivals=1" in flags
		garden = "garden=1" in flags
		patrol_sites = "patrol_sites=1" in flags
		caches = "hollow=all" in flags
		hollow = caches or "hollow=1" in flags
		crossing = "crossing=1" in flags
		exhibit = "pack" if "wildlife=pack" in flags else ("1" if "wildlife=1" in flags else "")
		guardian_stride = "guardian_stride=1" in flags and exhibit == "pack"
		pursuit = "predator_chase=1" in flags
		slow_pivot = "predator_pivot=1" in flags
		braking = "predator_stop=1" in flags
		standing_lunge = pursuit or slow_pivot or braking or "standing_lunge=1" in flags
		local_lunge = standing_lunge or "local_lunge=1" in flags
		lunging_guardian = local_lunge or "guardian_lunge=1" in flags
		turning_guardian = lunging_guardian or "guardian_turn=1" in flags
		guardian_contact = lunging_guardian and not local_lunge and "guardian_contact=1" in flags
		newt_bite = guardian_contact and "newt_bite=1" in flags
		lockjaw_bite = guardian_contact and "lockjaw_bite=1" in flags
		if lockjaw_bite or (guardian_contact and "mantis_strike=1" in flags):
			receiver = "fenn"
		if "wildlife=wings" in flags:
			exhibit = "wings"
		if "wildlife=footing" in flags:
			exhibit = "footing"
		laps = 8 if "travel=1" in flags else 0
		if laps:
			for flag in flags:
				if flag.begins_with("laps="):
					laps = clampi(int(flag.trim_prefix("laps=")), 1, 100)
	elif not _banks and not _road_seams and OS.has_environment("FIELD_CLIMATE_FRONTS"):
		var fronts = JSON.parse_string(OS.get_environment("FIELD_CLIMATE_FRONTS"))
		if not fronts is Dictionary or game.world.origins.any(func(zone): return not fronts.get(zone.id)):
			push_error("Missing regional weather for the native climate study")
			await game.shutdown(1)
			return
		climate_fronts = fronts
		benchmark = true
	benchmark = benchmark or gather_turn or strike_turn or _tones or _backing or contact_study or frontline or chord_study or pulse_study or mend_study or final_study or quivers or court_flight or _beyond or _roots or _rails or _foundations or _banks or caches or patrol_sites or bounce or wolf_fit or goblin_fit or newt_fit or lockjaw_fit
	var wildlife := exhibit in ["1", "pack", "footing", "wings"]
	if laps <= 0 and not benchmark:
		await _window("fight", 15000)
	# Reuse real world data for a controlled rendering-only transition.
	# Disconnect input and block further world updates during the tour.
	game.link.set_process(false)
	while game.link.in_flight:
		await get_tree().process_frame
	game.link.delay = 3600.
	if contact_study or pulse_study or mend_study or chord_study or frontline or final_study:
		await _spell_study(chord_study, frontline, final_study, contact_study, pulse_study)
		return
	if jump_study:
		await _jump_study(jump_views, jump_modes)
		return
	if gather_turn:
		await _gather_turn()
		return
	if brake_turn:
		await _brake_turn(ankle_fit)
		return
	if strike_turn:
		await _strike_turn(rear_draw, air_strike, wrist_study, grip_study, strike_height, cuff_study, close_draw, retarget, cross_strike)
		return
	var routes := OS.get_environment("KITHLANDS_SQUARE_ROUTES")
	if benchmark and routes and not OS.has_feature("web"):
		await _square_routes(JSON.parse_string(FileAccess.get_file_as_string(routes)))
		print("PROFILE incomplete" if _failed else "PROFILE finished")
		await game.shutdown(int(_failed))
		return
	if benchmark and (garden or _beyond or _tones):
		if _tones:
			await _tone_study()
		elif _beyond:
			await _beyond_study()
		else:
			await _garden()
		print("PROFILE incomplete" if _failed else "PROFILE finished")
		if not OS.has_feature("web"):
			await game.shutdown(int(_failed))
		return
	if benchmark and (tide_flight or lockjaw_fit or exhibit == "pack" or not forms.is_empty() or not archive_frames.is_empty()) and OS.has_feature("web"):
		for land in ["frontier", "sunwash"]:
			if not await _guardian_pack(land):
				push_error("Missing guardian archive " + land)
				print("PROFILE incomplete")
				return
	var study_models := [receiver] if guardian_contact else []
	if not archive_frames.is_empty():
		study_models.append("archivist")
	for model in study_models:
		var heroes = game.landscapes.heroes
		if not heroes.ensure(model, Callable()):
			while heroes.requests.has(model):
				await get_tree().process_frame
			if heroes.missing.has(model):
				push_error("Missing %s for guardian study" % model)
				print("PROFILE incomplete")
				return
	if laps > 0:
		await _travel(laps)
		return
	var groups := OS.get_environment("PROFILE_GROUPS") == "1"
	if OS.has_feature("web"):
		var query := str(JavaScriptBridge.get_interface("window").location.search)
		groups = "groups=1" in query.trim_prefix("?").split("&")
	if groups:
		await _groups("field")
	var previous := ""
	var route := ["fenn", "rook"] if benchmark else ["alden", "mira", "alden"]
	if far_planes:
		route = ["rook", "mira", "kest", "vara"]
	if benchmark and flight:
		route.append_array(["alden", "kest", "sol"])
	if riding:
		route = ["kest"]
	if _banks:
		route = ["alden", "rook", "oren", "sol"]
	elif all_arrivals or court_flight or caches or patrol_sites or _roots or _rails or _foundations or not climate_fronts.is_empty():
		route.clear()
		for zone in game.world.origins:
			route.append(zone.id)
	if archive_frames or tide_flight:
		route = ["fenn"]
	elif mist_study:
		route = ["brin"]
	elif forms or necks or flame_study:
		route = ["rook"]
	elif wolf_fit or goblin_fit or newt_fit or lockjaw_fit or stone_flight:
		route = ["rook" if goblin_fit or newt_fit or stone_flight else "fenn"]
	elif escape_path:
		route = ["fenn", "alden"]
	elif quivers:
		route = ["alden"]
	elif trail_feet:
		route = ["alden", "rook", "fenn", "kest"]
	elif forage:
		route = ["kest"]
	elif cross_slope:
		route = ["brin"]
	elif roost:
		route = ["alden"]
	if all_arrivals and OS.get_environment("FIELD_REVERSE_ARRIVALS") == "1":
		route.reverse()
	for place in route:
		var start := Time.get_ticks_msec()
		var snapshot: Dictionary = game.state.duplicate(true)
		var landmark := Vector3.ZERO
		for zone in game.world.origins:
			if zone.id == place:
				_stage_region(snapshot, zone)
				if all_arrivals:
					snapshot.sky.look = "sun"
					snapshot.sky.minute = 720
					snapshot.sky.weather = "Fair"
				# The square's center is a patrol waypoint in Fenn and a
				# gathering node in Rook. Keep those visible in the study.
				landmark = Vector3(zone.x, 0., zone.z)
				var offset := -3. if benchmark and not (plaza_center or hollow or crossing or wildlife) else 0.
				for member in snapshot.party:
					member.x = zone.x + offset + 1.2 * int(member.id)
					member.z = zone.z + offset
		if riding:
			var offer: Dictionary = game.state.get("mount", {})
			if offer.get("hero") != snapshot.party[int(snapshot.leader)].hero_id or not offer.get("model"):
				push_error("Missing bridge rider's mount offer")
				_failed = true
				break
			snapshot.mount = offer.duplicate(true)
			snapshot.mount.owned = true
			snapshot.mount.riding = true
		game.receive(snapshot)
		while game.region._active_land != place:
			await get_tree().process_frame
		game.link.set_process(false)
		await RenderingServer.frame_post_draw
		print("PROFILE transition ", place, " ", Time.get_ticks_msec() - start, " ms")
		game.curtain.hide()
		await get_tree().create_timer(.7).timeout
		if archive_frames:
			await _archive_phases(snapshot, archive_frames)
		elif necks:
			await _neck_fit(necks)
		elif forms:
			await _enemy_forms(forms)
		elif mist_study:
			await _mist_study(snapshot)
		elif flame_study:
			await _flame_study(snapshot)
		elif stone_flight or tide_flight:
			await _shot_flight(snapshot, tide_flight)
		elif wolf_fit or goblin_fit or newt_fit or lockjaw_fit:
			await _limb_fit(snapshot, goblin_fit, newt_fit, lockjaw_fit, knee_fit, newt_face)
		elif court_flight or escape_path:
			await _escape_study(place, court_flight)
			game.set_process(true)
		elif quivers:
			await _quiver_study(snapshot)
		elif trail_feet:
			await _trail_study(place, blocked_trail)
			game.set_process(true)
		elif forage:
			await _forage_study()
		elif cross_slope:
			await _trader_study(snapshot, landmark)
		elif roost:
			await _roost_study()
		elif far_planes:
			await _far_plane_study(place, snapshot)
		elif _banks or _roots or _rails or _foundations or not climate_fronts.is_empty():
			await _climate_study(place, snapshot, snapshot.sky.weather if _roots or _rails or _foundations or _banks else climate_fronts[place])
		elif riding:
			await _rider_grade(snapshot, landmark, bound)
		elif patrol_sites:
			await _patrol_sites(place)
		elif caches:
			await _cache_study(snapshot, place)
		elif benchmark and flight and place in ["alden", "kest", "sol"]:
			game.set_process(false)
			game.hud.hide()
			game.sky.hide()
			await _flight_study(place, landmark)
			game.hud.show()
			game.sky.show()
			game.set_process(true)
		elif benchmark:
			var visitor: Node3D
			var target: Vector3
			if hollow:
				target = _at_cache(snapshot)
				await get_tree().create_timer(1.2).timeout
			elif crossing or wildlife:
				_at_rail(snapshot, wildlife)
				if wildlife:
					visitor = _pack(snapshot) if exhibit == "pack" else _wildlife(snapshot, exhibit == "footing", exhibit == "wings")
				await get_tree().create_timer(1.2).timeout
			game.set_process(false)
			if exhibit == "footing":
				target = visitor.global_position + Vector3.UP * .43
				var angle := Vector3(-.5, .25, 2.65) if place == "fenn" else Vector3(1.9, .4, 1.35)
				game.camera.position = target + angle
				game.camera.look_at(target)
				await get_tree().create_timer(.32).timeout
			if hollow:
				game.actors[snapshot.party[int(snapshot.leader)].id].hide()
				game.camera.position = target + Vector3(-.64, 2.42, 4.15)
				game.camera.look_at(target)
				await get_tree().create_timer(.32).timeout
			var expected_camera := _benchmark_camera()
			await _window(place, 3200, expected_camera)
			game.hud.hide()
			game.sky.hide()
			await _window(place + "-clean", 1600, expected_camera)
			if school_shadows and place == "fenn":
				await _school_shadows(expected_camera)
			if OS.get_environment("FIELD_SEDIMENT") == "1":
				await _sediment_study(place, landmark)
			if conversation:
				await _conversation_study(place)
			var sky: Environment = game.climate.environment.sky
			var arrival_fog := Vector2(sky.fog_depth_begin, sky.fog_depth_end)
			if glass or doorways or crowns:
				await _roof_study(place, landmark, doorways, crowns)
			if geology:
				for kind in (["Atoll"] if place == "fenn" else ["Basalt", "Caldera"]):
					await _geology_study(place, kind, landmark, sweep, bounce)
			sky.fog_depth_begin = arrival_fog.x
			sky.fog_depth_end = arrival_fog.y
			if pivot:
				await _pivot_study(place, game.actors[snapshot.party[int(snapshot.leader)].id], goblin_turn, slow_goblin)
			if flight:
				await _flight_study(place, landmark)
			if lens_pass and place == "fenn":
				await _lens_pass(landmark)
			if shoal and place == "fenn":
				await _flight_study(place, landmark, true)
			if ash_trail and place == "fenn":
				await _shell_study()
			if ash_trail and place == "rook":
				await _ash_study()
			if square and place in ["rook", "fenn"]:
				await _square_study(place, shift)
				if shift and place == "rook":
					await _kiln_sill_study()
			if orbit:
				await _orbit_study(place)
			if air:
				await _air_study(place, landmark, snapshot if exposures else {})
			if exposures and not air:
				await _exposure_study(place, snapshot)
			if exhibit == "wings":
				await _wing_study(place, visitor)
			if guardian_stride:
				if local_lunge:
					var local := _wildlife(snapshot)
					local.reparent(visitor)
					await _guardian_stride(place, visitor, not standing_lunge, true, -1, braking, slow_pivot, pursuit)
					if not standing_lunge:
						await _guardian_stride(place, visitor, true, true, 0)
				elif guardian_contact and place == receiver:
					await _guardian_contact(place, visitor, game.actors[snapshot.party[int(snapshot.leader)].id].position, newt_bite, lockjaw_bite)
				else:
					await _guardian_stride(place, visitor, turning_guardian, lunging_guardian)
			if visitor or hollow:
				if visitor:
					visitor.free()
				game.actors[snapshot.party[int(snapshot.leader)].id].show()
			game.hud.show()
			game.sky.show()
			game.set_process(true)
		else:
			await _window(place + previous, 3200)
		if groups and previous == "alden":
			await _groups(place)
		previous = place
	if _coast_recording:
		if _coast_recording.count != CoastRecording.ARCS.size() * CoastRecording.FRAMES:
			push_error("Incomplete coast recording: %d frames" % _coast_recording.count)
			_failed = true
		else:
			print("PROFILE coast recording ", _coast_recording.count, " frames ", _coast_recording.bytes, " bytes ", _coast_recording.folder)
	print("PROFILE incomplete" if _failed else "PROFILE finished")
	if not OS.has_feature("web"):
		await game.shutdown(int(_failed))


class StrikeMark extends Node3D:
	var anchor_height := 2.36


func _native_motion(strides: bool, lap: int) -> bool:
	var roster = JSON.parse_string(FileAccess.get_file_as_string(OS.get_environment("FIELD_JUMP_ROSTER")))
	if not roster is Array or roster.size() != 9 or OS.get_environment("PROFILE_OUT").is_empty():
		push_error("Expected nine founders and a capture prefix")
		return false
	game.link.set_process(false)
	game.set_process(false)
	print("PROFILE revision ", ProjectSettings.get_setting("kithlands/benchmark_revision", "unknown"))
	print("PROFILE renderer ", RenderingServer.get_current_rendering_driver_name(), " ", RenderingServer.get_current_rendering_method())
	var endpoint: String = game.link.endpoint.get_slice("?", 0)
	var seen := {}
	var outfit := -1
	if strides and OS.has_environment("FIELD_STRIDE_PATH"):
		outfit = OS.get_environment("FIELD_STRIDE_PATH").to_int()
	for founder in roster:
		if outfit >= founder.paths.size():
			continue
		var career: String = founder.paths[outfit] if outfit >= 0 else founder.trait
		var hero: String = founder.id
		if seen.has(hero) or game.link.in_flight:
			push_error("Unexpected starter state for " + hero)
			return false
		seen[hero] = true
		game.link.endpoint = endpoint + "?slot=%d" % seen.size()
		game.link.initialized = false
		game.link.intent = {"action": "create:%s:%s" % [hero, career]} if lap == 1 else {}
		game.link._send(Vector2.ZERO)
		var deadline := Time.get_ticks_msec() + 30000
		while game.link.in_flight or not game.booted:
			if Time.get_ticks_msec() >= deadline:
				push_error("Missing native homeland for " + hero)
				return false
			await get_tree().process_frame
		game.link.set_process(false)
		var leader: Dictionary = game.state.party[int(game.state.leader)]
		if leader.hero_id != hero or game.state.story.id != hero:
			push_error("Wrong native founder for " + hero)
			return false
		game.curtain.hide()
		game.center = game.actors[leader.id].position
		game._follow_party(0.)
		if game.region._active_land != hero:
			push_error("Wrong terrain for " + hero)
			return false
		if strides and OS.get_environment("FIELD_LIVE_FRAMES") == "1":
			await _live_frames(hero, lap)
		elif strides:
			print("PROFILE outfit ", hero, " ", career, " ", leader.class_name, " ", leader.armor_type)
			await _stride_study(leader.duplicate(), career if outfit >= 0 else "")
		else:
			await _jump_study(["side", "rear", "play"], ["standing", "moving"])
		if _failed:
			return false
		print("PROFILE sampled ", hero, " travel" if strides else " standing and moving")
	return not seen.is_empty()


func _live_frames(hero: String, lap: int) -> void:
	game.set_process(true)
	game.link.set_process(true)
	await get_tree().create_timer(1.6).timeout
	var positions: Array[Vector2] = []
	var updates: Array[int] = []
	var record := func(data: Dictionary):
		updates.append(Time.get_ticks_usec())
		var lead: Dictionary = data.party[int(data.leader)]
		positions.append(Vector2(lead.x, lead.z))
	game.link.snapshot.connect(record)
	var label := "live-" + hero if lap == 1 else "live-%d-%s" % [lap, hero]
	await _window(label, 5000, [], true)
	game.link.snapshot.disconnect(record)
	game.link.set_process(false)
	game.set_process(false)
	while game.link.in_flight:
		await get_tree().process_frame
	var distance := 0.
	for point in positions:
		distance = maxf(distance, positions[0].distance_to(point))
	var gaps: Array[float] = []
	for i in range(1, updates.size()):
		gaps.append((updates[i] - updates[i - 1]) * .001)
	gaps.sort()
	var level: int = game.shelf.settings.values.graphics
	var size := get_viewport().get_visible_rect().size
	print("PROFILE movement ", hero, " ", JSON.stringify({
		"lap": lap, "time": Time.get_unix_time_from_system(), "pid": OS.get_process_id(),
		"orphans": Performance.get_monitor(Performance.OBJECT_ORPHAN_NODE_COUNT),
		"objects": Performance.get_monitor(Performance.OBJECT_COUNT),
		"snapshots": positions.size(), "distance": distance,
		"threaded": game.link.use_threads,
		"p95_update_ms": gaps[floori(.95 * gaps.size())] if gaps else 0.,
		"quality": preload("res://graphics_profile.gd").LABELS[level],
		"width": size.x, "height": size.y, "scale": get_viewport().scaling_3d_scale
	}))
	if positions.size() <= 20 or distance <= 1. or not game.hud.visible or game.region._active_land != hero:
		push_error("Missing live movement for " + hero)
		_failed = true


func _stride_study(lead: Dictionary, career: String) -> void:
	var actor = game.actors[lead.id]
	game.hud.hide()
	game.sky.hide()
	actor.set_process(false)
	var travel := Vector3.RIGHT
	actor.facing_target = false
	actor._pending_heading = Vector3.ZERO
	if not career.is_empty():
		var bank = actor.ground.grade(actor.position)
		var pass_center: Vector2 = bank.center + preload("res://homeland_vistas.gd").PASS[lead.hero_id]
		var road: Vector2 = bank.gradient.normalized()
		if OS.get_environment("FIELD_STRIDE_PATH").to_int() % 2:
			road = -road
		travel = Vector3(road.x, 0., road.y)
		lead.x = pass_center.x - road.x * 1.886
		lead.z = pass_center.y - road.y * 1.886
		actor.position = actor._position(lead)
		actor.goal = actor.position
	var across := travel.rotated(Vector3.UP, -PI * .5)
	actor.rotation.y = atan2(travel.x, travel.z)
	actor._stride.reset(actor.position)
	var label: String = lead.hero_id if career.is_empty() else lead.hero_id + "-" + career
	var restart := OS.get_environment("FIELD_STRIDE_RESTART") == "1"
	var departure := OS.get_environment("FIELD_FIRST_STEP") == "1" and not restart
	var turn := travel.rotated(Vector3.UP, -PI * .75)
	var stop := travel.rotated(Vector3.UP, PI * .5)
	var expected := travel * 3.772 + (turn * 1.38 if restart else Vector3.ZERO)
	var frames := [29, 35, 47, 59, 73, 89, 95, 101, 107, 113, 119, 125, 131, 137, 143, 180]
	if restart:
		label += "-restart"
		frames = [119, 125, 129, 133, 137, 141, 145, 149, 153, 157, 163, 169, 175, 181, 187, 216]
	elif departure:
		label += "-departure"
		frames = [5, 6, 8, 11, 17, 180]
		expected = travel * 4.692
	elif not career.is_empty():
		frames = [47, 73, 95, 107, 119, 131, 143, 180]
	var low := INF
	var high := -INF
	var start: Vector3 = actor.position
	var prior_yaw: float = actor.rotation.y
	var largest := 0.
	for tick in range(frames.back() + 1):
		if tick % 6 == 0:
			if departure and tick >= 6 and tick < 18:
				lead.x += travel.x * .46
				lead.z += travel.z * .46
			elif tick >= 30 and tick < 90:
				lead.x += travel.x * .1012
				lead.z += travel.z * .1012
			elif tick >= 90 and tick < 126:
				lead.x += travel.x * .46
				lead.z += travel.z * .46
			elif restart and tick >= 138 and tick < 156:
				lead.x += turn.x * .46
				lead.z += turn.z * .46
			actor.update(lead, true, 0., null, true)
		actor.manual_heading = travel if tick < 126 else across
		if restart and tick >= 126:
			actor.manual_heading = turn if tick < 156 else stop
		actor._process(1. / 60.)
		game._follow_party(1. / 60.)
		var level: float = actor.ground.resident_height(actor.position)
		low = minf(low, level)
		high = maxf(high, level)
		var yaw: float = actor.rotation.y
		largest = maxf(largest, absf(angle_difference(prior_yaw, yaw)))
		prior_yaw = yaw
		if tick not in frames:
			continue
		var play: Transform3D = game.camera.transform
		var center: Vector3 = actor.position + Vector3.UP * actor.anchor_height * .5
		var radius: float = (actor.anchor_height + .68) / (2. * tan(deg_to_rad(game.camera.fov * .5)))
		var sample := {"tick": tick, "yaw": yaw, "largest": largest, "motion": actor.motion,
			"distance": (actor.position - start).dot(travel), "phase": actor.bones._phase}
		for view in (["side", "rear", "play"] if career.is_empty() and not restart else ["side"]):
			game.camera.transform = play
			if view != "play":
				var axis := across if view == "side" else -travel
				game.camera.position = center + axis * radius + Vector3.UP * .32
				game.camera.look_at(center)
			game._clear_travel_view()
			if DisplayServer.get_name() == "headless":
				continue
			await RenderingServer.frame_post_draw
			await RenderingServer.frame_post_draw
			sample.camera = _benchmark_camera()
			_capture_motion("stride-%s-%s-%03d" % [label, view, tick], sample)
		game.camera.transform = play
		game._clear_travel_view()
	print("PROFILE travel ", label, " ", JSON.stringify({"rise": high - low, "distance": (actor.position - start).dot(travel), "motion": actor.motion, "yaw": actor.rotation.y, "largest": largest}))
	var finish := stop if restart else across
	var error: Vector3 = actor.position - start - expected
	if (
		(not career.is_empty() and high - low < .2)
		or Vector2(error.x, error.z).length() > .002 or actor.motion > .01
		or largest > .21 or absf(angle_difference(actor.rotation.y, atan2(finish.x, finish.z))) > .01
	):
		_failed = true
		push_error("Invalid stride or turn for " + lead.hero_id)


func _jump_study(views: Array, modes: Array) -> void:
	const JUMP := preload("res://field_jump.gd")
	var lead: Dictionary = game.state.party[int(game.state.leader)].duplicate()
	var actor = game.actors[lead.id]
	var profile: Dictionary = game.world.jumps[lead.hero_id]
	var duration: float = profile.duration
	var times := {
		"prep": 0., "load": .08, "takeoff": JUMP.TAKEOFF,
		"apex": (JUMP.TAKEOFF + JUMP.TOUCHDOWN) * .5, "reach": .74,
		"touchdown": JUMP.TOUCHDOWN, "compress": .89, "planted": 1.16,
	}
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	actor.set_process(false)
	actor.rotation.y = PI * .5
	actor.facing_target = false
	actor._pending_heading = Vector3.ZERO
	actor.bones._time = 0.
	actor.bones._phase = 0.
	actor._stride.reset(actor.position)
	for mode in ["standing", "moving"]:
		var previous := -1.
		var elapsed := -.6
		var packet := elapsed
		var events := []
		var start: Vector3
		for phase in times:
			events.clear()
			var target: float = duration * times[phase]
			if phase in ["takeoff", "touchdown"]:
				target += 1.e-9
			while target - elapsed > 1.e-10:
				if packet - elapsed < 1.e-10:
					if mode == "moving":
						lead.x += .42
					actor.update(lead, true, 0., null, true)
					packet += .1
				var span := minf(packet, target) - elapsed
				var ticks := maxi(1, ceili(60. * span - 1.e-7))
				for tick in ticks:
					actor.manual_heading = Vector3.RIGHT
					actor._process(span / ticks)
					game._follow_party(span / ticks)
				elapsed += span
			if phase == "prep":
				start = actor.position
				if not actor.jump(profile, false):
					push_error("Jump study refused for " + lead.hero_id)
					_failed = true
					return
				actor.bones.leap.contact.connect(func(land: bool): events.append("touchdown" if land else "takeoff"))
			if mode not in modes:
				continue
			var play: Transform3D = game.camera.transform
			var center: Vector3 = actor.position + Vector3.UP * (actor.anchor_height * .5 + profile.height * .4)
			var radius: float = (actor.anchor_height + profile.height + .48) / (2. * tan(deg_to_rad(game.camera.fov * .5)))
			var sample := {
				"hero": lead.hero_id, "home": game.state.story.id,
				"mode": mode, "phase": phase, "seconds": elapsed, "events": events,
				"distance": actor.position.distance_to(start), "jumping": actor.jumping,
				"lift": actor.bones.leap.lift if actor.jumping else 0.,
			}
			var expected := [phase] if phase in ["takeoff", "touchdown"] else []
			if (
				events != expected or actor.jumping != (phase != "planted")
				or (phase == "apex" and absf(sample.lift - profile.height) >= .001)
				or (phase in ["takeoff", "touchdown", "planted"] and absf(sample.lift) >= .001)
				or (mode == "standing" and sample.distance >= .001)
				or (mode == "moving" and sample.distance <= previous)
			):
				push_error("Invalid jump sample " + JSON.stringify(sample))
				_failed = true
				return
			previous = sample.distance
			for view in views:
				game.camera.transform = play
				if view != "play":
					var axis := Vector3.BACK if view == "side" else Vector3.LEFT
					game.camera.position = center + axis * radius + Vector3.UP * .35
					game.camera.look_at(center)
				game._clear_travel_view()
				var headless := DisplayServer.get_name() == "headless"
				if not headless:
					await RenderingServer.frame_post_draw
					await RenderingServer.frame_post_draw
				var label := "jump-%s-%s-%s-%s" % [lead.hero_id, mode, view, phase]
				sample.camera = _benchmark_camera()
				if headless:
					print("PROFILE dry ", label, " ", JSON.stringify(sample))
					continue
				_capture_motion(label, sample)
				if OS.has_feature("web"):
					await _wait_for_capture(label)
				if _failed:
					return
			game.camera.transform = play
			game._clear_travel_view()
		if modes == ["standing"]:
			return


func _gather_turn() -> void:
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var actor = game.actors[game.state.party[int(game.state.leader)].id]
	actor.set_process(false)
	actor.goal = actor.position
	actor.rotation.y = 0.
	actor.facing_target = false
	for tick in 60:
		actor._process(1. / 60.)
	var yaw := deg_to_rad(170.)
	var spot: Vector3 = actor.position + Vector3.BACK.rotated(Vector3.UP, yaw) * .84
	var center: Vector3 = actor.position.lerp(spot, .24) + Vector3.UP * .89
	game.camera.position = center + Vector3(3.25, 1.15, -1.65)
	game.camera.look_at(center)
	actor.collect({"kind": "gather", "work_spot": spot})
	var job = actor.bones.job
	var peak := 0.
	var weight := 0.
	var reach := 0.
	var aligned := true
	var frame := 0
	for tick in 121:
		if tick:
			var before: float = actor.rotation.y
			actor._process(1. / 60.)
			peak = maxf(peak, absf(angle_difference(before, actor.rotation.y)) * 60.)
			weight = maxf(weight, job.weight)
			reach = maxf(reach, job.pick * job.weight)
			if job.pick * job.weight > .01 and absf(angle_difference(actor.rotation.y, yaw)) > .1:
				aligned = false
		if tick not in [0, 4, 8, 12, 16, 20, 25, 32, 42, 54, 65, 82, 120]:
			continue
		await RenderingServer.frame_post_draw
		await RenderingServer.frame_post_draw
		var label := "gather%d" % frame
		_capture_motion(label, {
			"tick": tick, "yaw": actor.rotation.y, "peak": peak, "aligned": aligned,
			"weight": job.weight, "max_weight": weight, "reach": reach, "pick": job.pick
		})
		if OS.has_feature("web"):
			await _wait_for_capture(label)
		frame += 1
	if not OS.has_feature("web"):
		if not aligned or peak > 10.01 or weight < .99 or reach < .96 or job.weight > 0. or absf(angle_difference(actor.rotation.y, yaw)) > .1:
			push_error("Invalid gather turn")
			_failed = true
		await game.shutdown(int(_failed))


func _ankle_pair(actor, tick: int, index: int) -> void:
	await get_tree().process_frame
	await RenderingServer.frame_post_draw
	var bones: Skeleton3D = actor.bones
	var shaft := bones.get_node("DressBootR/FittedFeet") as MeshInstance3D
	var sole := bones.get_node("DressSoleR/FittedFeet") as MeshInstance3D
	if not shaft.mesh or not sole.mesh or not shaft.is_visible_in_tree() or not sole.is_visible_in_tree():
		push_error("Missing fitted boot")
		return
	var paint: ShaderMaterial = shaft.material_override
	var bend: Basis = paint.get_shader_parameter("ankle_bend")
	var pivot: Vector3 = paint.get_shader_parameter("ankle_pivot")
	var fit := shaft.basis
	var pose := bones.get_bone_pose(sole.get_parent().bone_idx)
	if not (fit * bend).is_equal_approx(pose.basis * fit) or not (shaft.transform * pivot).is_equal_approx(pose.origin):
		push_error("Fitted ankle out of step ", fit * bend, pose.basis * fit, shaft.transform * pivot, pose.origin)
		return
	var center: Vector3 = sole.global_position + actor.global_basis * Vector3(0., .035, .04)
	game.camera.fov = 25.
	game.camera.global_position = center + actor.global_basis * Vector3(.88, .095, .19)
	_focus_study(center)
	for mode in 2:
		var expected := bend if mode else Basis.IDENTITY
		paint.set_shader_parameter("ankle_bend", expected)
		await RenderingServer.frame_post_draw
		var applied: Basis = paint.get_shader_parameter("ankle_bend")
		if not applied.is_equal_approx(expected):
			push_error("Fitted boot pose changed during capture")
			return
		var label := "ankle%d" % (index * 2 + mode)
		var sample := {
			"tick": tick, "camera": _benchmark_camera(), "live": mode == 1,
			"width": shaft.scale.x, "armor": actor.attire._armor,
			"angle": bones.get_bone_pose_rotation(sole.get_parent().bone_idx).angle_to(Quaternion.IDENTITY),
			"sole": str(sole.global_transform), "shaft": str(shaft.global_transform),
		}
		_capture_motion(label, sample)
		await _wait_for_capture(label)


func _brake_turn(ankle_fit: bool) -> void:
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var sample: Dictionary = game.state.party[int(game.state.leader)].duplicate()
	var actor = game.actors[sample.id]
	actor.set_process(false)
	actor.rotation.y = 0.
	actor.facing_target = false
	if ankle_fit:
		var boots := {
			"id": "trial_boots", "slot": "feet", "role": sample.role,
			"equipped": true, "rarity": "common", "armor_type": sample.starter_armor,
		}
		actor.attire.refresh([boots], sample.role, sample.class_name, sample)
	var end: Vector3 = actor.position + Vector3.BACK * 2.1
	var play: Vector3 = game.camera.position - actor.position
	var index := 0
	var planted_angle := 0.
	for tick in 90:
		if ankle_fit:
			await get_tree().process_frame
		if tick % 6 == 0:
			if tick >= 30 and tick < 60:
				sample.z += .42
			actor.update(sample, true, 0., null, true)
		actor.manual_heading = Vector3.BACK.rotated(Vector3.UP, PI * .5 if tick >= 60 else 0.)
		actor._process(1. / 60.)
		if ankle_fit:
			var foot: int = actor.bones.find_bone("SoleR")
			var angle: float = actor.bones.get_bone_pose_rotation(foot).angle_to(Quaternion.IDENTITY)
			if tick == 29:
				planted_angle = angle
				await _ankle_pair(actor, tick, 0)
			elif tick >= 40:
				if angle > maxf(.52, planted_angle + .12) or tick == 59:
					await _ankle_pair(actor, tick, 1)
					return
			continue
		if tick not in [59, 63, 67, 71, 75, 79, 89]:
			continue
		var heights := []
		for leg in actor.bones._legs:
			heights.append(actor.bones.get_bone_global_pose(leg.foot).origin.y)
		for arm: Vector3 in [Vector3(3.2, .36, .45), Vector3(.05, .42, -3.2), play]:
			var center := end + Vector3.UP * .88
			game.camera.position = center + arm
			game.camera.look_at(center)
			await RenderingServer.frame_post_draw
			await RenderingServer.frame_post_draw
			var label := "brake%d" % index
			_capture_motion(label, {"tick": tick, "ankles": heights, "yaw": actor.rotation.y})
			await _wait_for_capture(label)
			index += 1


func _spell_study(chord: bool, frontline: bool, final_study: bool, contact: bool, pulse_study: bool) -> void:
	var ward := contact and OS.get_environment("FIELD_WARD_STUDY") == "1"
	var hostile := chord or frontline or (contact and not ward)
	game.set_process(false)
	game.hud.hide()
	var actor = game.actors[game.state.party[int(game.state.leader)].id]
	actor.set_process(false)
	var source := {"id": "2"}
	var hit := {"actor": source.id, "kind": "mend", "amount": -14}
	var roles := ["Springkeeper", "Oathkeeper", "Field Alchemist", "Fen Druid"]
	var schools := [0, 1, 2, 3]
	var prefix := "mend"
	var response := "CastImpact" if hostile or ward else "MendResponse"
	if ward:
		roles = ["Oathkeeper", "Mill Warden"]
		schools = [13, 13]
		prefix = "ward"
		hit = {"actor":"boss", "kind":"hit", "amount":50, "absorbed":50}
		var center: Vector3 = actor.position + Vector3.UP * actor.anchor_height * .55
		game.camera.position = center + Vector3(1.5, 2.6, 5.)
		_focus_study(center)
	if pulse_study:
		prefix = "pulse"
		response = "PulseResponse"
		roles = ["ripple", "nectar"]
		schools = [12, 13]
		hit.passive = true
		var focus: Vector3 = actor.global_position + Vector3.UP * .94
		game.camera.global_position = focus + Vector3(1.5, 2.5, 5.)
		_focus_study(focus)
	if final_study:
		prefix = "finisher"
		response = "TalentResponse"
		roles = ["recover", "shelter", "retort", "bulwark", "chorus", "well", "breach", "echo"]
		schools = range(4, 12)
		hit.kind = "technique"
		hit.amount = 0
	if hostile:
		var foe := preload("res://field_actor.gd").new()
		game.add_child(foe)
		foe.spawn(game.state.enemies[0], true)
		foe.set_process(false)
		foe.badge.hide()
		foe.ring.hide()
		foe.position = actor.position
		actor.hide()
		actor = foe
		var center: Vector3 = actor.position + Vector3.UP * actor.anchor_height * .55
		game.camera.position = center + Vector3(1.5, 3., 5.)
		_focus_study(center)
		roles = ["Pine Hunter", "Skald"]
		schools = [2, 5]
		hit.kind = "spark"
		hit.amount = 25
		prefix = "chord"
		if frontline:
			roles = ["Mill Warden", "Stonebreaker", "Dusk Knight", "Ironbound"]
			schools = [6, 7, 8, 9]
			hit.kind = "slash"
			prefix = "slash"
		if contact:
			roles = ["Mill Warden", "Mill Warden", "Pine Hunter", "Field Alchemist"]
			schools = [10, 10, 11, 12]
			hit.kind = "attack"
			prefix = "contact"
	for index in roles.size():
		if pulse_study:
			hit.pulse = roles[index]
		elif final_study:
			hit.finisher = roles[index]
		else:
			source.class_name = roles[index]
			if ward and index == 1:
				hit.amount = 0
				hit.absorbed = 1
			if contact and not ward:
				hit.kind = ["attack", "attack", "spark", "link"][index]
				hit.projectile = "arrow" if roles[index] == "Pine Hunter" else ""
		for stage in ["rise", "crest", "fade", "still"]:
			var age: float = {"rise": .24, "crest": .48, "fade": .72, "still": .32}[stage]
			if hostile or ward:
				preload("res://cast_impact.gd").land(actor, hit, [source], stage == "still", Vector3.RIGHT if contact and index == 1 else Vector3.LEFT)
			else:
				preload("res://support_bloom.gd").land(actor, hit, stage == "still", [source])
			var effect = actor.get_node(response)
			effect.set_process(false)
			effect._process(age * effect.duration)
			await RenderingServer.frame_post_draw
			var label := "%s-%d-%s" % [prefix, index, stage]
			var school: int = effect.paint.get_shader_parameter("style" if hostile or ward else "school")
			if school != schools[index]:
				_failed = true
			_capture_motion(label, {"school": school, "age": age, "camera": _benchmark_camera()})
			if OS.has_feature("web"):
				await _wait_for_capture(label)
			effect._process(effect.duration)
	print("PROFILE incomplete" if _failed else "PROFILE finished")
	if not OS.has_feature("web"):
		await game.shutdown(int(_failed))


func _strike_turn(rear_draw: bool, air_strike: bool, wrist_study: bool, grip_study: bool, strike_height: float, cuff_study: String, close_draw: bool, retarget: bool, cross_strike: bool) -> void:
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var actor = game.actors[game.state.party[int(game.state.leader)].id]
	actor.set_process(false)
	var cuff: MeshInstance3D
	if cuff_study:
		var member: Dictionary = game.state.party[int(game.state.leader)]
		var shoulders := {
			"id": "trial_shoulders", "slot": "shoulders", "role": member.role,
			"equipped": true, "rarity": "common", "armor_type": member.starter_armor,
		}
		actor.attire.refresh([shoulders], member.role, member.class_name, member)
		cuff = actor.attire._body.get_node("GloveL/FittedShoulders")
	actor.rotation.y = PI - .02 if rear_draw else 0.
	actor.facing_target = true
	actor.aim = actor.position + actor.basis.z * 2.
	for tick in 24:
		actor._process(1. / 24.)
	if air_strike:
		var jump: Dictionary = game.world.jumps[game.state.party[int(game.state.leader)].hero_id]
		if not actor.jump(jump, false):
			push_error("Strike study requires a standing hero")
			return
		for tick in roundi(jump.duration * .485 * 60.):
			actor._process(1. / 60.)
	var mark := StrikeMark.new()
	game.add_child(mark)
	if close_draw:
		strike_height = mark.anchor_height
	elif cross_strike and strike_height == 0.:
		strike_height = 1.8
	if strike_height > 0.:
		mark.anchor_height = strike_height
		var point := MeshInstance3D.new()
		var sphere := SphereMesh.new()
		sphere.radius = .07
		sphere.height = .14
		point.mesh = sphere
		point.position.y = strike_height * .57
		mark.add_child(point)
	var bow: bool = actor.bones.volley.active
	var flights: Array[Tween] = []
	var blade := {}
	if bow:
		var offset := Vector3.BACK if close_draw else Vector3.BACK * 5. + Vector3.UP * .65
		mark.global_position = actor.global_position + offset
		actor.spell_release.connect(func(point: Vector3, color: Color):
			if close_draw:
				blade.released = true
				var landed := func(_hit, _body):
					blade.contacts = blade.get("contacts", 0) + 1
					mark.get_child(0).scale = Vector3.ONE * 1.8
				game.feedback.linked_shot(point, {"target": "mark", "projectile": "arrow"}, mark, {"mark": mark}, landed, false)
				if blade.has("contacts"):
					return
			else:
				game.feedback.spell(point, mark.position + Vector3.UP * mark.anchor_height * .55, color, false, false, Callable(), mark, "arrow")
			var motion: Tween = get_tree().get_processed_tweens().back()
			motion.pause()
			flights.append(motion)
		, CONNECT_ONE_SHOT)
		actor.gesture("attack", "arrow")
		actor.spell_recipient = mark
	else:
		mark.global_position = actor.global_position + (Vector3.BACK if retarget or cross_strike else Vector3.FORWARD) * 1.6
		if retarget:
			actor.melee_contact.connect(func(point: Vector3):
				blade.contacts = blade.get("contacts", 0) + 1
				blade.aligned = point.is_finite() and actor.global_basis.z.normalized().dot(Vector3.BACK) > .999
			)
		if cross_strike or actor.bones.career == "Frostblade":
			actor.melee_contact.connect(func(point: Vector3):
				var hand: MeshInstance3D = actor.attire.relics.hand
				var wrist: Transform3D = actor.bones.get_bone_global_pose(actor.bones._ids.WristR)
				var model: Transform3D = actor.bones.global_transform * wrist * hand.transform
				var gap := INF
				var target := mark.global_position + Vector3.UP * mark.anchor_height * .57
				var target_gap := INF
				var vertex_gap := INF
				var faces: PackedVector3Array = model * hand.mesh.get_faces()
				for i in faces.size():
					var a := faces[i]
					gap = minf(gap, point.distance_to(a))
					if cross_strike:
						var b := faces[i - 2 if i % 3 == 2 else i + 1]
						var nearest := Geometry3D.get_closest_point_to_segment(target, a, b)
						target_gap = minf(target_gap, target.distance_to(nearest))
						vertex_gap = minf(vertex_gap, target.distance_to(a))
				if cross_strike:
					blade.target_gap = target_gap
					blade.vertex_gap = vertex_gap
					blade.tip_gap = point.distance_to(target)
					point = actor.attire.relics.contact_point(model, target)
					blade.flash_gap = point.distance_to(target)
				blade.gap = gap
				blade.hit_height = point.y - mark.global_position.y
				blade.target_height = mark.anchor_height * .57
				blade.offset = point.distance_to(model * (Vector3.UP * hand.get_aabb().end.y))
				var glint: Tween = game.feedback.spell(point, target, Color("ffe282"), false, true)
				glint.pause()
				flights.append(glint)
			, CONNECT_ONE_SHOT)
		actor.gesture("attack")
		actor.melee_recipient = mark
	actor.aim = mark.position
	var focus: Vector3 = actor.position + Vector3.UP * (1.48 if air_strike else .96)
	if bow and not rear_draw:
		focus += Vector3(.0, .38, .65)
	game.camera.position = focus + (Vector3(3.2, .48, -.2) if bow and not rear_draw else Vector3(3.8, 2.35, 1.8))
	if wrist_study:
		game.camera.position = focus + Vector3(-2.1, .32, -.25)
	game.camera.look_at(focus)
	var tick := 0
	var peak := 0.
	const RECOVERY := [0, 3, 6, 9, 11, 13, 15, 18, 22, 26, 30, 38, 60]
	for frame in 13:
		if retarget:
			while tick < RECOVERY[frame]:
				if tick == 3:
					actor.aim = actor.position + Vector3.FORWARD.rotated(Vector3.UP, -.08) * 1.6
				var before: float = actor.rotation.y
				actor._process(1. / 60.)
				peak = maxf(peak, absf(angle_difference(before, actor.rotation.y)) * 60.)
				tick += 1
			blade.peak = peak
			blade.tick = tick
		elif frame:
			if flights and flights[0].is_valid():
				flights[0].custom_step(1. / 24.)
			var slow := (air_strike and frame <= 3) or (wrist_study and frame <= 6)
			var step := 1. / 60. if slow else 1. / 24.
			if cross_strike:
				mark.global_position.x += 3. * step
				actor.aim = mark.position
			actor._process(step)
		if grip_study:
			var weapon: MeshInstance3D = actor.attire.relics.hand
			var elbow: Transform3D = actor.bones.get_bone_global_pose(actor.bones._ids.WristR)
			var grip: Vector3 = actor.bones.to_global(elbow * weapon.position)
			game.camera.global_position = grip + actor.global_basis * Vector3(.76, .13, .24)
			game.camera.look_at(grip)
		await RenderingServer.frame_post_draw
		var flex := Vector4.ZERO
		if cuff:
			var pivot: Node3D = cuff.get_parent().get_node("WristL")
			var finish := cuff.material_override as ShaderMaterial
			flex = finish.get_shader_parameter("elbow_flex")
			if cuff_study == "rigid":
				finish.set_shader_parameter("elbow_flex", Vector4(0., 0., 0., 1.))
			game.camera.global_position = pivot.global_position + actor.global_basis * Vector3(-.87, .17, -.18)
			game.camera.look_at(pivot.global_position)
		await RenderingServer.frame_post_draw
		var label := "strike%d" % frame
		var sample := {"yaw": actor.rotation.y, "attack": actor.attack, "fired": not flights.is_empty()}
		if cross_strike:
			sample.cross_x = mark.global_position.x - actor.global_position.x
		if cuff:
			sample.cuff = cuff_study if cuff.is_visible_in_tree() else ""
			sample.rotation = [flex.x, flex.y, flex.z, flex.w]
		if blade:
			sample.merge(blade)
		_capture_motion(label, sample)
		if OS.has_feature("web"):
			await _wait_for_capture(label)
	if not OS.has_feature("web"):
		if cross_strike and (not blade.has("target_gap") or not is_finite(blade.target_gap) or blade.gap >= .001):
			push_error("Missing crossing strike contact")
			_failed = true
		if retarget and (blade.get("contacts", 0) != 1 or not blade.aligned or peak > 12.01 or cos(actor.rotation.y + .08) >= -.995):
			push_error("Invalid strike recovery")
			_failed = true
		await game.shutdown(int(_failed))


func _bridge_center(actor: Node3D, landmark: Vector3) -> Vector3:
	var bank = actor.ground.grade(landmark)
	var nearest := INF
	var center := Vector3.INF
	for node in game.region._landscape_root.get_children():
		if not node is MultiMeshInstance3D or node.multimesh.mesh != game.region.library.get(bank.span):
			continue
		for i in node.multimesh.instance_count:
			var p: Vector3 = node.global_transform * node.multimesh.get_instance_transform(i).origin
			var distance := absf(p.x - landmark.x - 12.5)
			if distance < nearest:
				nearest = distance
				center = p
	return center if nearest <= 2. else Vector3.INF


func _tone_study() -> void:
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var layer := CanvasLayer.new()
	add_child(layer)
	var panel := preload("res://equipment.gd").new()
	layer.add_child(panel)
	panel.set_process(false)
	panel.left.hide()
	panel.right.hide()
	panel.figures.size = Vector2i(1280, 720)
	panel.figures.transparent_bg = false
	panel.camera.environment.background_color = Color("233542")
	var studio := TextureRect.new()
	layer.add_child(studio)
	studio.texture = panel.figures.get_texture()
	var packs = game.landscapes.heroes
	for id in ["rook", "fenn", "oren"]:
		if not packs.ensure(id, Callable()):
			while packs.requests.has(id):
				await get_tree().process_frame
			if packs.missing.has(id):
				_failed = true
				push_error("Missing inspection model " + id)
				break
		for code in ["000000", "003000"]:
			panel.who = id
			panel.current = {"appearance": code}
			panel.closeup = false
			panel.slot = "body"
			panel._spawn()
			panel.actor.set_process(false)
			panel.actor.bones._time = 0.
			panel.actor.bones._blink_due = 10.
			panel.actor.bones._look_due = 10.
			for slot in ["body", "head", "hands", "feet"]:
				panel.closeup = slot != "body"
				await _inspect_slot(panel, slot)
				var camera := panel.camera
				var pose := camera.get_camera_transform()
				var values := [camera.size, panel.figures.size.x, panel.figures.size.y]
				for axis in [pose.origin, pose.basis.x, pose.basis.y, pose.basis.z]:
					values.append_array([axis.x, axis.y, axis.z])
				var key := "%s-tone-%s-%s" % [id, slot, code]
				_capture_motion(key, {"camera": values, "hud": false, "model": panel.actor.kind, "style": panel.worn_style})
				if OS.has_feature("web"):
					await _wait_for_capture(key)
	layer.queue_free()


func _neck_fit(roster: Array) -> void:
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var camera: Camera3D = game.camera
	camera.fov = 27.
	var packs = game.landscapes.heroes
	for i in roster.size():
		var id: String = roster[i]
		if not packs.ensure(id, Callable()):
			while packs.requests.has(id):
				await get_tree().process_frame
			if packs.missing.has(id):
				_failed = true
				push_error("Missing founder " + id)
				return
		var actor := preload("res://field_actor.gd").new()
		game.add_child(actor)
		actor.set_process(false)
		actor.spawn({"id": "model", "hero_id": id, "x": 0., "z": 0.}, false)
		actor.position = Vector3.UP * 64.
		actor.rotation.y = -.36
		var rig: Skeleton3D = actor.bones
		var neck := rig.get_node_or_null("Throat") as MeshInstance3D
		if not neck:
			_failed = true
			push_error("Missing throat on " + id)
			actor.free()
			return
		var fitted := neck.skin
		var rigid := fitted.duplicate() as Skin
		rigid.set_bind_bone(1, fitted.get_bind_bone(0))
		rigid.set_bind_pose(1, Transform3D.IDENTITY)
		var skull := fitted.get_bind_bone(0)
		var focus := rig.to_global(rig.get_bone_global_pose(skull).origin) + Vector3.UP * .045
		camera.global_position = focus + Vector3.BACK * 1.2
		_focus_study(focus)
		for pose in [0, 1]:
			var side := -1. if pose == 0 else 1.
			rig.set_bone_pose_rotation(skull, Quaternion.from_euler(Vector3(.32, .65, -.18) * side))
			await get_tree().process_frame
			for flex in [false, true]:
				neck.skin = fitted if flex else rigid
				await RenderingServer.frame_post_draw
				var key := "rook-neck%02d" % (4 * i + pose * 2 + int(flex))
				_capture_motion(key, {"hero": id, "angle": pose, "fitted": flex, "camera": _benchmark_camera()})
				await _wait_for_capture(key)
		actor.free()


func _archive_phases(snapshot: Dictionary, frames: Array) -> void:
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var hero = game.actors[snapshot.party[int(snapshot.leader)].id]
	hero.set_process(false)
	var foe := preload("res://field_actor.gd").new()
	game.add_child(foe)
	foe.set_process(false)
	foe.ground = game.region.footing
	var point: Vector3 = hero.position + Vector3(.8, 0., -4.6)
	for frame in frames:
		frame.x = point.x
		frame.z = point.z
	foe.spawn(frames[0], true)
	foe.phase = 0.
	var tracked: Dictionary = game.actors.duplicate()
	tracked[foe.actor_id] = foe
	game.weather.track(snapshot.merged({"target": foe.actor_id}, true), tracked)
	if game.weather.sightlines[3].w <= 0.:
		_failed = true
		push_error("Missing selected enemy sightline")
	var orbit: Node3D = foe.rig.find_child("Orbit", true, false)
	var camera: Camera3D = game.camera
	camera.position = hero.position + Vector3(2., 4.3, 5.7)
	_focus_study(hero.position.lerp(foe.position, .56) + Vector3.UP * 1.6)
	for index in frames.size():
		var frame: Dictionary = frames[index]
		foe.update(frame, true, 4.7, hero.position)
		var mantle := 0
		for piece in foe.rig.find_children("*__Phase*", "MeshInstance3D", true, false):
			if piece.is_visible_in_tree():
				mantle += int(piece.get_meta("stage"))
		for step in 4:
			for tick in 12:
				foe._process(1. / 60.)
			foe.update_warning((step + 1) * .2)
			var sign = preload("res://field_sign.gd")
			sign.cast_caption(camera, foe.badge, [], game.hud.touch, foe)
			var caption: Rect2 = sign.caption_bounds(camera, foe.badge)
			if not foe.badge.visible or not get_viewport().get_visible_rect().encloses(caption):
				_failed = true
				push_error("Missing or cropped Archivist cast label")
			await RenderingServer.frame_post_draw
			var key := "fenn-archive%d" % (index * 4 + step)
			_capture_motion(key, {"camera": _benchmark_camera(), "hud": game.hud.visible, "stage": foe._battle_stage, "mantle": mantle, "yaw": orbit.rotation.y, "badge": foe.badge.text, "mark": game.weather.sightlines[3].w})
			await _wait_for_capture(key)
	foe.free()
	game.weather.track(game.state, game.actors)


func _form_bounds(rig: Node3D) -> AABB:
	var bounds := AABB()
	var local: Transform3D = rig.get_parent().get_parent().global_transform.affine_inverse()
	for part: MeshInstance3D in rig.find_children("*", "MeshInstance3D", true, false):
		if not part.is_visible_in_tree() or not part.layers or not part.mesh:
			continue
		var box := local * part.global_transform * part.get_aabb()
		bounds = bounds.merge(box) if bounds.has_volume() else box
	return bounds


func _enemy_forms(forms: Array) -> void:
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var camera: Camera3D = game.camera
	var stage := Node3D.new()
	game.add_child(stage)
	stage.position = Vector3(0., 64., 0.)
	var backdrop := MeshInstance3D.new()
	var panel := QuadMesh.new()
	panel.size = Vector2(14., 8.)
	var cloth := StandardMaterial3D.new()
	cloth.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	cloth.albedo_color = Color("485967")
	panel.material = cloth
	backdrop.mesh = panel
	backdrop.position.z = -4.
	stage.add_child(backdrop)
	camera.set_orthogonal(6., .1, 20.)
	camera.global_position = stage.global_position + Vector3.BACK * 7.
	_focus_study(stage.global_position)
	for start in range(0, forms.size(), 6):
		var subjects := []
		var records := []
		for info: Dictionary in forms.slice(start, start + 6):
			var pivot := Node3D.new()
			stage.add_child(pivot)
			var foe := preload("res://field_actor.gd").new()
			pivot.add_child(foe)
			foe.set_process(false)
			foe.spawn(info.merged({"x": 0., "z": 0.}, true), true)
			foe.ring.hide()
			foe.badge.hide()
			foe.shadow.hide()
			foe.phase = .32
			foe._creature.advance(foe, Vector3.ZERO, 1. / 60., 0., 0.)
			var trim := 0
			for part in foe.rig.find_children("*", "MeshInstance3D", true, false):
				if part.has_meta("regalia") and part.visible:
					trim += 1
			subjects.append(foe)
			records.append({"key": info.key, "model": foe.kind, "attachments": trim})
		for view in ["front", "side", "rear", "strike"]:
			for i in subjects.size():
				var foe = subjects[i]
				var pivot: Node3D = foe.get_parent()
				pivot.transform = Transform3D.IDENTITY
				foe.rotation.y = {"front": 0., "side": PI * .5, "rear": PI, "strike": -.72}[view]
				if view == "strike":
					for tick in 12:
						foe.phase += 1. / 60.
						foe._creature.advance(foe, Vector3.ZERO, 1. / 60., (tick + 1) / 12., 0.)
				var bounds := _form_bounds(foe.rig)
				var fit := minf(3.17 / bounds.size.x, 2.62 / bounds.size.y)
				pivot.scale = Vector3.ONE * fit
				var cell := Vector3((i % 3 - 1) * 32. / 9., 1.5 if i < 3 else -1.5, 0.)
				pivot.position = cell - bounds.get_center() * fit
				records[i].width = bounds.size.x
				records[i].height = bounds.size.y
			await RenderingServer.frame_post_draw
			var key := "rook-forms%s%02d" % [view, start / 6]
			_capture_motion(key, {"subjects": records})
			if OS.has_feature("web"):
				await _wait_for_capture(key)
		for foe in subjects:
			foe.get_parent().free()
	stage.free()


func _tide_frames(actor: Node3D, hero: Node3D, stream: MeshInstance3D, flight: Tween) -> void:
	var paint: ShaderMaterial = stream.material_override
	var origin := stream.global_position
	var eye: Node3D = actor.rig.find_child("Iris", true, false)
	var gap := origin.distance_to(eye.to_global(Vector3(0., 0., .24)))
	var start := hero.position
	var travel: Vector3 = paint.get_shader_parameter("travel")
	var duration := clampf(travel.length() * .056, .25, .46) / 1.36
	var camera: Camera3D = game.camera
	var center := origin + travel * .5 + Vector3.UP * .22
	camera.global_position = center + Vector3(-5.3, 2.35, .55)
	_focus_study(center)
	for step in 9:
		if step:
			hero.position = start + Vector3.RIGHT * (.075 * step)
			actor._process(duration / 8.)
			flight.custom_step(duration / 8. + (.0001 if step == 8 else 0.))
		game.weather.track({"party": [{"id": hero.actor_id}], "target": actor.actor_id},
			{hero.actor_id: hero, actor.actor_id: actor})
		await RenderingServer.frame_post_draw
		var aim: Vector3 = hero.position + Vector3.UP * hero.anchor_height * .55
		var key := "fenn-throwwide%d" % step
		travel = paint.get_shader_parameter("travel")
		_capture_motion(key, {
			"step": step, "shape": paint.get_shader_parameter("shape"),
			"release": gap, "gap": (origin + travel).distance_to(aim),
			"progress": 0. if step == 0 else paint.get_shader_parameter("age") * 1.36
		})
		await _wait_for_capture(key)


func _mist_study(snapshot: Dictionary) -> void:
	const Graphics := preload("res://graphics_profile.gd")
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var settings: Dictionary = game.shelf.settings.values.duplicate()
	settings.graphics = Graphics.Level.HIGH
	settings.shadows = 0
	settings.motion = 0
	Graphics.apply(game, settings)
	var sky: Dictionary = snapshot.sky.duplicate()
	sky.minute = 720
	sky.weather = "Mist"
	sky.look = "rain"
	game.climate.update(game.center, "brin", true, false, sky)
	var mist: MultiMeshInstance3D = game.weather.quarry_mist
	if not is_instance_valid(mist) or not mist.is_visible_in_tree() or not game.weather.sun.shadow_enabled:
		_failed = true
		push_error("Missing Splitstone mist or shadows")
		return
	var banks := mist.multimesh
	var centers: Array[Vector3] = []
	for i in range(0, banks.instance_count, 2):
		centers.append(mist.to_global(banks.get_instance_transform(i).origin))
	centers.sort_custom(func(a: Vector3, b: Vector3): return a.distance_squared_to(game.center) < b.distance_squared_to(game.center))
	var fixed := Shader.new()
	fixed.code = preload("res://quarry_mist.gdshader").code.replace("TIME", "6.0")
	var bright := Shader.new()
	bright.code = fixed.code.replace("vec3(ATTENUATION)", "vec3(1.)")
	var original: ShaderMaterial = mist.material_override
	var comparison: Array[ShaderMaterial] = []
	for shader in [bright, fixed]:
		var paint := ShaderMaterial.new()
		paint.shader = shader
		paint.set_shader_parameter("grain", original.get_shader_parameter("grain"))
		paint.set_shader_parameter("daylight", original.get_shader_parameter("daylight"))
		comparison.append(paint)
	var previous := Engine.time_scale
	Engine.time_scale = 0.
	for view in 3:
		var at := centers[view % centers.size()]
		game.camera.global_position = at + Vector3(0., 2.75, 6.1).rotated(Vector3.UP, [0., .87, 4.2][view])
		_focus_study(at)
		for mode in 3:
			mist.visible = mode != 0
			mist.material_override = comparison[maxi(0, mode - 1)]
			await RenderingServer.frame_post_draw
			await RenderingServer.frame_post_draw
			var key := "brin-mist%d" % (view * 3 + mode)
			_capture_motion(key, {"camera": _benchmark_camera(), "mode": mode, "center": at, "daylight": original.get_shader_parameter("daylight")})
			await _wait_for_capture(key)
	Engine.time_scale = previous
	mist.material_override = original


func _flame_study(snapshot: Dictionary) -> void:
	_at_rail(snapshot, true)
	await get_tree().create_timer(.5).timeout
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var packs = game.landscapes.heroes
	if not packs.ensure("rook", Callable()):
		while packs.requests.has("rook"):
			await get_tree().process_frame
		if packs.missing.has("rook"):
			_failed = true
			return
	var foe = _wildlife(snapshot, true)
	foe.rotation.y = 0.
	var hero := preload("res://field_actor.gd").new()
	game.add_child(hero)
	hero.set_process(false)
	hero.ground = game.region.footing
	hero.spawn({"id": "caster", "hero_id": "rook", "x": foe.position.x, "z": foe.position.z + 4.6}, false)
	for card in snapshot.roster:
		if card.id == "rook":
			hero.attire.refresh([], card.role, card.title, card)
			break
	hero.rotation.y = PI
	hero.ring.hide()
	hero.badge.hide()
	var releases: Array[Vector3] = []
	hero.spell_release.connect(func(at: Vector3, _color: Color): releases.append(at))
	hero.gesture("spark", "ember")
	hero.spell_recipient = foe
	for frame in 60:
		hero._process(1. / 60.)
		if releases:
			break
	if not releases or not releases[0].is_finite():
		_failed = true
		push_error("No fire released")
		hero.free()
		foe.free()
		return
	var origin := releases[0]
	var target: Vector3 = foe.position + Vector3.UP * foe.anchor_height * .55
	var center := origin.lerp(target, .5)
	game.camera.fov = 35.
	game.camera.global_position = center + Vector3(5.5, 1., .5)
	_focus_study(center)
	if not OS.has_feature("web"):
		await RenderingServer.frame_post_draw
	for mode in 3:
		var quiet := mode == 2
		var split := mode == 1
		var tween: Tween = game.feedback.spell(origin, target, Color.WHITE, false, false, Callable(), foe, "ember", false, quiet, split)
		tween.pause()
		var stream = game.feedback.get_node("Shot_ember")
		var paint: ShaderMaterial = stream.material_override
		var duration := .19 if quiet else clampf(origin.distance_to(target) * .056, .25, .46)
		for step in 3:
			tween.custom_step(duration * (.22 if step == 0 else .15))
			await RenderingServer.frame_post_draw
			var label := "rook-flame%d" % (3 * mode + step)
			var age: float = paint.get_shader_parameter("age")
			var shape: int = paint.get_shader_parameter("shape")
			if absf(age - (.22 + .15 * step)) > .001 or shape != (0 if split else 7):
				_failed = true
			_capture_motion(label, {"age": age, "shape": shape, "quiet": paint.get_shader_parameter("quiet"), "split": paint.get_shader_parameter("cinder") == true})
			await _wait_for_capture(label)
		tween.kill()
		stream.free()
	hero.free()
	foe.free()


func _shot_flight(snapshot: Dictionary, tide: bool) -> void:
	_at_rail(snapshot, true)
	await get_tree().create_timer(.5).timeout
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var projectile := "tide" if tide else "stone"
	var actor = _wildlife(snapshot, true, false, false, tide)
	var id = snapshot.party[int(snapshot.leader)].id
	var hero = game.actors[id]
	hero.show()
	hero.set_process(false)
	actor.rotation.y = 0.
	var start: Vector3 = actor.position + Vector3.BACK * 4.6
	hero.position = start
	hero.rotation.y = PI
	var camera: Camera3D = game.camera
	var center: Vector3 = actor.position.lerp(start, .5) + Vector3.UP
	camera.fov = 35.
	camera.global_position = center + Vector3(5.5, 1., .5)
	_focus_study(center)
	var flights: Array[Tween] = []
	actor.spell_release.connect(func(point: Vector3, color: Color):
		var hit := {"actor": actor.actor_id, "kind": "hit", "amount": 1, "target": id, "projectile": projectile}
		print("PROFILE release ", point)
		game._launch(point, color, hit, actor, hero)
		var flight: Tween = get_tree().get_processed_tweens().back()
		flight.pause()
		flights.append(flight)
	, CONNECT_ONE_SHOT)
	actor.gesture("hit", projectile)
	actor.spell_recipient = hero
	for tick in 60:
		actor._process(1. / 60.)
		if flights:
			break
	var stream = game.feedback.get_node_or_null("Shot_" + projectile)
	if not stream or flights.is_empty() or (not tide and not stream.has_node("ThrownStone")):
		push_error("Missing release for " + projectile)
		_failed = true
		return
	print("PROFILE flight ", stream.global_position)
	if tide:
		await _tide_frames(actor, hero, stream, flights[0])
		actor.free()
		return
	var stone: MeshInstance3D = stream.get_node("ThrownStone")
	var palm: MeshInstance3D = actor.throwing_stone()
	var release := palm.global_transform
	var travel: Vector3 = stream.material_override.get_shader_parameter("travel")
	var duration := clampf(travel.length() * .056, .25, .46) / 1.36
	for step in 9:
		if step:
			hero.position = start + Vector3.RIGHT * (.075 * step)
			actor._process(duration / 8.)
			flights[0].custom_step(duration / 8. + (.001 if step == 8 else 0.))
		var aim: Vector3 = hero.position + Vector3.UP * hero.anchor_height * .55
		for detail in [false, true]:
			if detail and step == 8:
				continue
			if detail:
				camera.global_position = stone.global_position + Vector3(1.1, .21, .32)
				_focus_study(stone.global_position)
			else:
				camera.global_position = center + Vector3(5.5, 1., .5)
				_focus_study(center)
			await RenderingServer.frame_post_draw
			var key := "rook-throw%s%d" % ["near" if detail else "wide", step]
			_capture_motion(key, {
				"step": step, "visible": stone.is_visible_in_tree(), "held": palm.visible,
				"same": stone.mesh == palm.mesh, "gap": stone.global_position.distance_to(aim),
				"aligned": stone.global_transform.is_equal_approx(release),
				"progress": 0. if step == 0 else stream.material_override.get_shader_parameter("age") * 1.36
			})
			await _wait_for_capture(key)
	actor.free()


func _limb_fit(snapshot: Dictionary, goblin: bool, newt: bool, lockjaw: bool, knees: bool, face: bool) -> void:
	_at_rail(snapshot, true)
	await get_tree().create_timer(.5).timeout
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var actor = _wildlife(snapshot, not newt, false, lockjaw)
	var camera: Camera3D = game.camera
	camera.fov = 31. if goblin else 35.
	actor.motion = 0. if goblin and not knees else 1.
	var prefix := "rook-newt" if newt else ("rook-goblin" if goblin else "fenn-wolf")
	if lockjaw:
		prefix = "fenn-lockjaw"
	var dt := 1. / 160. if face else 1. / 60.
	var eyes: MeshInstance3D = actor._creature._eyes if face else null
	if face:
		if not eyes:
			push_error("Missing kiln newt eyelids")
			_failed = true
			actor.free()
			return
		actor.phase = 3.60 - dt
		actor.motion = 0.
	for tick in 61:
		var delta := Vector3.BACK * (1.55 if tick < 27 else 3.8) * dt
		actor.phase += dt
		if newt and not face and tick >= (36 if knees else 24):
			delta = Vector3.ZERO
			actor.motion = 0.
			if not knees:
				actor._creature._vent_goal = Vector2.RIGHT if tick < 40 else Vector2.UP if tick < 49 else Vector2.ZERO
		if face:
			var recoil := smoothstep(48., 56., tick) * (1. - smoothstep(56., 60., tick))
			actor._creature.advance(actor, Vector3.ZERO, dt, 0., recoil)
		elif goblin and not knees:
			actor.throwing = tick < 40
			actor.attack = maxf(0., 1. - tick / 40.)
			actor._creature.advance(actor, Vector3.ZERO, dt, maxf(0., sin((tick - 40) * PI / 20.)) if tick >= 40 else 0., 0.)
			if tick == 21:
				actor._creature.drop_stone()
		else:
			var turn := .045 if newt and knees and tick >= 14 and tick < 32 else 0.
			actor.rotate_y(turn)
			actor.position += actor.basis * delta * actor._rest_scale.y
			actor.position.y = actor.ground.sample(actor.position)
			actor._creature.advance(actor, delta, dt, maxf(0., sin((tick - 38) * PI / 22.)), 0., false, turn)
		if tick not in [8, 16, 24, 32, 40, 48, 56, 60]:
			continue
		var target: Vector3 = actor.position + Vector3.UP * .69 * actor._rest_scale.y
		camera.global_position = target + actor.basis * Vector3(-3.15, .33, .24) * actor._rest_scale.y
		if knees and goblin:
			target = actor._creature._parts.ForeR.get_node("KneeR").global_position
			camera.global_position = target + actor.basis * Vector3(1.32, .14, .41) * actor._rest_scale.y
		elif goblin:
			target = actor._creature._parts.ElbowR.global_position
			camera.global_position = target + actor.basis * Vector3(1.52, .18, .38) * actor._rest_scale.y
		if face:
			target = eyes.to_global(Vector3(.10, .14, .41))
			camera.global_position = eyes.to_global(Vector3(.78, .31, 1.50))
		elif newt and knees:
			target = actor._creature._native.joint.AnkleL1.global_position
			camera.global_position = target + actor.basis * Vector3(-1.08, .52, .34) * actor._rest_scale.y
		elif newt:
			target = actor._creature._native.joint.Wake1.global_position
			camera.global_position = target + actor.basis * Vector3(-1.66, 1.22, -.91) * actor._rest_scale.y
		if lockjaw:
			target = actor._creature._guardian._joints.Scull1.global_position
			camera.global_position = target + actor.basis * Vector3(-1.8, 1.95, -.58) * actor._rest_scale.y
		_focus_study(target)
		var lid := eyes.get_blend_shape_value(0) if face else 0.
		for fitted in [false, true]:
			if face:
				eyes.set_blend_shape_value(0, lid if fitted else 0.)
			elif (newt and not knees) or lockjaw:
				var rig = actor._creature._guardian if lockjaw else actor._creature._native
				for bend in rig.tail:
					if fitted:
						bend.flex()
					else:
						bend.bones.reset_bone_poses()
			for bend in actor._creature._bends:
				if fitted or (newt and not knees) or (not newt and bend.pivot.name.begins_with("Knee") != knees):
					bend.flex()
				else:
					bend.bones.reset_bone_poses()
			for mark in actor._creature._tracks:
				if fitted:
					mark.flex()
				else:
					mark.shoulder.reset_bone_poses()
			if tick == 8 and not fitted and not OS.has_feature("web"):
				for frame in 3:
					await RenderingServer.frame_post_draw
			await RenderingServer.frame_post_draw
			var key := "%s%s%02d" % [prefix, "fit" if fitted else "rigid", tick]
			var sample := {"tick": tick, "camera": _benchmark_camera(), "fitted": fitted}
			if face:
				sample.lid = eyes.get_blend_shape_value(0)
			if goblin:
				sample.holding = actor._creature._stone.visible
			_capture_motion(key, sample)
			if OS.has_feature("web"):
				await _wait_for_capture(key)
	actor.free()
	if not (goblin or newt or lockjaw):
		await _bite_study(snapshot)


func _bite_study(snapshot: Dictionary) -> void:
	var wolf = _wildlife(snapshot, true)
	var hero = game.actors[snapshot.party[int(snapshot.leader)].id]
	var camera: Camera3D = game.camera
	hero.show()
	hero.set_process(false)
	hero.ring.hide()
	hero.badge.hide()
	hero.position = wolf.position + wolf.basis.z * 1.73
	hero.goal = hero.position
	hero.rotation.y = wolf.rotation.y + PI
	for i in 60:
		hero._process(1. / 60.)
		wolf._process(1. / 60.)
	var center: Vector3 = wolf.position.lerp(hero.position, .43) + Vector3.UP * .94
	camera.global_position = center + wolf.basis * Vector3(-4.92, .56, .39)
	_focus_study(center)
	var contacts := []
	wolf.melee_contact.connect(func(_edge): contacts.append(true))
	wolf.gesture("hit")
	wolf.strike_at(hero.position, hero)
	var captured := false
	for tick in 46:
		wolf._process(1. / 60.)
		var key := ""
		if tick == 1:
			key = "fenn-bite0"
		elif not captured and not contacts.is_empty():
			captured = true
			key = "fenn-bite1"
		elif tick == 45:
			key = "fenn-bite2"
		if key.is_empty():
			continue
		await RenderingServer.frame_post_draw
		_capture_motion(key, {"tick": tick, "contacts": contacts.size(), "camera": _benchmark_camera()})
		if OS.has_feature("web"):
			await _wait_for_capture(key)
		var snout: MeshInstance3D = wolf._creature._parts.Snout
		var previous := camera.global_transform
		var visible: bool = hero.visible
		hero.hide()
		camera.global_position = snout.to_global(Vector3(.96, .16, 1.34))
		_focus_study(snout.to_global(Vector3(.06, .073, .425)))
		await RenderingServer.frame_post_draw
		var detail := "fenn-bite%d" % (3 + int(key.right(1)))
		_capture_motion(detail, {"tick": tick, "curl": snout.get_blend_shape_value(1), "camera": _benchmark_camera()})
		if OS.has_feature("web"):
			await _wait_for_capture(detail)
		camera.global_transform = previous
		_focus_study(center)
		hero.visible = visible
	hero.set_process(true)
	wolf.free()


func _escape_study(place: String, court_flight := false) -> void:
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var camera: Camera3D = game.camera
	var wildlife = game.region.residents._wildlife
	for group in wildlife._flocks:
		if group.origin != place:
			continue
		var subject: Node3D = group.animals[0].body
		var center: Vector3 = group.root.global_position
		group.lift = 0.
		group.rise_speed = 0.
		if court_flight:
			var original := camera.global_transform
			var fov := camera.fov
			camera.fov = 19. if group.bird else 13.
			for tick in 241:
				camera.global_position = center + Vector3.UP * 12.
				var visitor := center if tick > 0 and tick <= 60 else center + Vector3.RIGHT * 5.
				var report := {"weather": "Rain"} if tick > 60 else {}
				wildlife.follow(visitor, tick / 60. - group.seed, report, 1. / 60.)
				if tick not in [0, 10, 60, 240]:
					continue
				camera.global_position = subject.global_position + Vector3(1.2, 1.9, 2.1)
				_focus_study(subject.global_position)
				await RenderingServer.frame_post_draw
				var key := "%s-flight%03d" % [place, tick]
				_capture_motion(key, {"tick": tick, "lift": group.lift, "pitch": subject.rotation.x})
				if OS.has_feature("web"):
					await _wait_for_capture(key)
			camera.global_transform = original
			camera.fov = fov
			return
		camera.fov = 28.
		for tick in 121:
			camera.global_position = center + Vector3.UP * 12.
			var visitor := center if tick > 0 and tick <= 60 else center + Vector3.RIGHT * 5.
			wildlife.follow(visitor, tick / 60. - group.seed, {}, 1. / 60.)
			if tick not in [0, 10, 20, 40, 60, 70, 80, 100, 120]:
				continue
			camera.global_position = subject.global_position + Vector3(.2, .28, 1.5)
			_focus_study(subject.global_position)
			await RenderingServer.frame_post_draw
			var key := "%s-escape%03d" % [place, tick]
			_capture_motion(key, {"tick": tick, "lift": group.lift, "pitch": subject.rotation.x})
			await _wait_for_capture(key)
		if place == "fenn" and group.workshop:
			var focus := center + Vector3(2.04, .08, -.85)
			camera.fov = 40.
			group.lift = 0.
			group.rise_speed = 0.
			for tick in [100, 120, 190, 220]:
				camera.global_position = center + Vector3.UP * 12.
				wildlife.follow(center + Vector3.RIGHT * 5., tick / 60. - group.seed, {}, 0.)
				for side in [false, true]:
					camera.global_position = focus + (Vector3(4.9, .7, 1.2) if side else Vector3(.4, .7, 5.))
					_focus_study(focus)
					await RenderingServer.frame_post_draw
					var key := "fenn-pass%s%d" % ["side" if side else "front", tick]
					_capture_motion(key, {"tick": tick, "height": subject.global_position.y - center.y})
					await _wait_for_capture(key)
		break
	if place != "fenn":
		return
	var den = game.region.residents._critters
	for animal: Dictionary in den.trails:
		if animal.id != place or animal.species != "Crab":
			continue
		animal.merge({"u": -.25, "goal": 1., "wait": 0., "alert": 0., "gait": 0., "pace": 0.}, true)
		animal.erase("yaw")
		for tick in 301:
			var visitor: Vector3 = animal.root.position + Vector3.RIGHT * (4. if tick < 24 else 1.)
			if tick > 48:
				visitor = animal.home + Vector3.BACK * (5. if tick > 240 else 0.)
				visitor.y = animal.root.position.y
			den._advance(visitor, tick / 60. - animal.seed, {}, 1. / 60.)
			if tick % 6 != 0 or (tick > 48 and tick not in [120, 180, 240, 300]):
				continue
			var target: Vector3 = animal.root.global_position + Vector3.UP * .14
			camera.global_position = target + Vector3(.18, .51, 1.55)
			if tick > 48:
				target.x = animal.home.x - .54
				target.z = animal.home.z
				camera.global_position = target + Vector3(.18, 1.3, 3.1)
			_focus_study(target)
			await RenderingServer.frame_post_draw
			var key := "fenn-crab%03d" % tick
			_capture_motion(key, {"tick": tick, "u": animal.u, "gait": animal.gait})
			await _wait_for_capture(key)
		break


func _quiver_study(snapshot: Dictionary) -> void:
	game.set_process(false)
	game.hud.hide()
	var layer := CanvasLayer.new()
	add_child(layer)
	var panel := preload("res://equipment.gd").new()
	layer.add_child(panel)
	panel.set_process(false)
	panel.position = Vector2(28., 54.)
	panel.right.hide()
	for row in snapshot.roster:
		var packs = game.landscapes.heroes
		if not packs.ensure(row.id, Callable()):
			while packs.requests.has(row.id):
				await get_tree().process_frame
			if packs.missing.has(row.id):
				_failed = true
				push_error("Missing inspection model " + row.id)
				return
		panel.who = row.id
		panel.current = row
		panel._spawn()
		panel.actor.set_process(false)
		panel.closeup = true
		var kit := []
		for slot in ["hands", "wrists", "shoulders"]:
			kit.append({"id": "study_" + slot, "slot": slot, "rarity": "epic", "equipped": true, "role": row.role, "armor_type": row.get("starter_armor", row.armor_type), "level": 9})
		panel.actor.attire.refresh(kit, row.role, row.title, row)
		for slot in ["hands", "wrists", "shoulders"]:
			await _inspect_slot(panel, slot)
			var key := "%s-%s" % [row.id, slot]
			var target: MeshInstance3D = panel._tracking
			_capture_motion(key, {"tracked": target != null and target.name.begins_with("Fitted") and target.is_visible_in_tree(), "span": panel.camera.size / panel.actor.rig.scale.y})
			if OS.has_feature("web"):
				await _wait_for_capture(key)
		for card in row.classes:
			if card.get("starter_prop") != "Longbow":
				continue
			var item := {"slot": "off_hand", "form": card.starter_prop, "rarity": "rare", "role": card.role, "equipped": true}
			panel.actor.attire.refresh([item], card.role, card.title, card)
			await _inspect_slot(panel, "off_hand")
			var key := "%s-quiver" % row.id
			var pin: MeshInstance3D = panel.actor.attire.relics.harness._left
			_capture_motion(key, {"back": cos(panel.actor.rotation.y) < -.5, "tracked": panel._tracking == pin and pin.is_visible_in_tree()})
			if OS.has_feature("web"):
				await _wait_for_capture(key)
	layer.queue_free()


func _inspect_slot(panel: Control, slot: String) -> void:
	panel._point_at(slot)
	for tick in 60:
		panel.actor._process(1. / 60.)
		for link in panel.actor.bones._links:
			link.on_skeleton_update()
		panel.actor.bones._apply()
		panel._process(1. / 60.)
	await get_tree().process_frame
	await RenderingServer.frame_post_draw


func _trail_study(place: String, blocked: bool) -> void:
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var den = game.region.residents._critters
	var camera: Camera3D = game.camera
	var fov := camera.fov
	for animal: Dictionary in den.trails:
		if animal.id != place:
			continue
		animal.merge({"u": 0., "goal": 1., "wait": 0., "alert": 1., "gait": 0., "pace": 0.}, true)
		for key in ["yaw", "hop", "ForeL", "ForeR", "RearL", "RearR"]:
			animal.erase(key)
		var hero = game.actors[game.state.party[int(game.state.leader)].id]
		var original: Transform3D = hero.transform
		var shown: bool = hero.visible
		var playing: bool = hero.is_processing()
		if blocked:
			hero.set_process(false)
		var samples := [0, 12, 30, 60, 165] if blocked else [0, 6, 12, 18, 24]
		animal.root.position = animal.home
		animal.alert = 0. if blocked else 1.
		for tick in range(samples.back() + 1):
			var visitor: Vector3 = animal.home + Vector3.LEFT * 4.
			if blocked:
				visitor = animal.home + (Vector3.LEFT if tick < 12 else Vector3(.94, 0., .15))
				visitor.y = den.elevation.call(visitor)
			den._advance(visitor, tick / 60. - animal.seed, {}, 1. / 60.)
			if tick not in samples:
				continue
			var target: Vector3 = animal.root.global_position
			target.y = game.region.residents.elevation.call(target) + (.32 if place == "kest" else .19)
			var heading := Basis(Vector3.UP, animal.yaw)
			var scale := 1.4 if place == "kest" else 1.
			for view in ["side", "rear", "play"]:
				var offset := Vector3(1.8, .39, -.22) if view == "side" else Vector3(.32, .6, -1.86)
				camera.fov = fov if view == "play" else 30.
				camera.global_position = target + (Vector3(3., 3.8, 4.) if view == "play" else heading * offset * scale)
				if blocked:
					hero.visible = view == "play"
					if hero.visible:
						hero.position = visitor
						hero.rotation.y = PI * (.5 if tick < 12 else -.5)
						target = animal.home + Vector3.UP * (visitor.y + .68)
						camera.global_position = target + Vector3(0., 1.21, 3.58)
					elif animal.species == "Hare":
						camera.fov = 44.
				_focus_study(target)
				await RenderingServer.frame_post_draw
				var key := "%s-trail%s%02d" % [place, view, tick]
				_capture_motion(key, {"tick": tick, "species": animal.species, "u": animal.u, "camera": camera.global_position})
				await _wait_for_capture(key)
		if blocked:
			hero.transform = original
			hero.visible = shown
			hero.set_process(playing)
		camera.fov = fov
		return
	push_error("Missing trail in " + place)
	_failed = true


func _forage_study() -> void:
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var den = game.region.residents._critters
	for animal: Dictionary in den.trails:
		if animal.id != "kest" or animal.species != "Fox":
			continue
		animal.u = 0.
		animal.goal = 1.
		animal.wait = 2.
		animal.alert = 0.
		animal.gait = 0.
		animal.erase("yaw")
		var center: Vector3 = animal.home
		center.y = .046 + game.region.residents.elevation.call(center)
		var camera: Camera3D = game.camera
		camera.global_position = center + Vector3(2.28, .86, -1.4)
		camera.fov = 30.
		_focus_study(center + Vector3(.18, .35, .18))
		for tick in 61:
			var visitor := center + Vector3.LEFT * (3. if tick < 45 else 1.)
			den._advance(visitor, tick / 60. + .2 - animal.seed, {}, 1. / 60.)
			if tick < 44 or tick % 2 != 0:
				continue
			await RenderingServer.frame_post_draw
			var key := "kest-forage%02d" % ((tick - 44) / 2)
			_capture_motion(key, {"tick": tick, "dip": animal.body.get_node("FoxHead").rotation.x, "u": animal.u})
			await _wait_for_capture(key)
		return
	push_error("Missing pine fox")
	_failed = true


func _trader_study(snapshot: Dictionary, landmark: Vector3) -> void:
	var lead: Dictionary = snapshot.party[int(snapshot.leader)]
	var center := _bridge_center(game.actors[lead.id], landmark)
	if not center.is_finite():
		push_error("Missing Brin bridge deck")
		_failed = true
		return
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var residents = game.region.residents
	center.y = residents.elevation.call(center)
	residents._person("brin", center, 0, "Trader")
	var trader: Dictionary = residents.locals.back()
	trader.speaking = true
	var camera: Camera3D = game.camera
	camera.global_position = center + Vector3(-1.33, .31, .53)
	camera.fov = 27.
	_focus_study(center + Vector3.UP * .18)
	for tick in 120:
		var visitor := center + Vector3.BACK * (2. if tick < 30 else -2.)
		trader.listener = visitor + Vector3.UP * 1.6
		residents._receive(trader, visitor, tick / 60., 1. / 60.)
		residents._ground(trader, center)
		if tick < 29 or (tick - 29) % 11 != 0:
			continue
		await RenderingServer.frame_post_draw
		var label := "brin-trader%02d" % ((tick - 29) / 11)
		_capture_motion(label, {"tick": tick, "yaw": trader.rig.rotation.y, "slope": trader.contact.gradient.x})
		await _wait_for_capture(label)


func _bridge_contact(actor, planted: Dictionary, peaks: Vector3, dt: float) -> Vector3:
	var bones: Skeleton3D = actor.bones
	var swimming: bool = actor.bones._legs.is_empty()
	var joint := bones.find_bone("Tail" if swimming else "Traveler")
	var pivot := Vector3.ZERO if swimming else Vector3.UP * float(actor.bones._hip)
	var contact := bones.to_global(bones.get_bone_global_pose(joint) * pivot)
	var expected := Vector3.UP * (.19 if swimming else .115)
	if not swimming:
		var push: float = actor.bones.leap.rider_rise if actor.jumping else 0.
		expected += actor.bones.stirrup_rise * lerpf(actor.mount.rider_lift, 1., push) * actor.rig.scale
	peaks.x = maxf(peaks.x, expected.distance_to(actor.mount._saddle.to_local(contact)))
	for leg in actor.mount._legs:
		if not leg.planted:
			planted.erase(leg)
			continue
		var sole: Vector3 = leg.foot.to_global(Vector3(0., -leg.rest.y, leg.SOLE_FORWARD))
		if planted.has(leg):
			peaks.y = maxf(peaks.y, sole.distance_to(planted[leg]) / (60. * dt))
			peaks.z += 1.
		planted[leg] = sole
	return peaks


func _backward_pass(actor, center: Vector3) -> void:
	actor.set_process(false)
	var dt := 1. / 60.
	var heading := Vector3.RIGHT
	for speed in [1.4674, 6.67]:
		actor.rotation.y = PI * .5
		actor.position = center + heading * speed * .43
		actor.position.y = actor._surface_height(actor.position)
		actor.goal = actor.position
		actor._stride.reset(actor.position)
		var planted := {}
		var peaks := Vector3.ZERO
		var slow: bool = speed < 2.
		var interval := 8 if slow else 3
		for tick in 120 + 6 * interval:
			if tick % 6 == 0:
				actor._stride.sample()
				actor.goal += heading * speed * (.1 if tick < 60 else -.1)
			actor.manual_heading = heading
			actor._process(dt)
			if tick < 120:
				continue
			peaks = _bridge_contact(actor, planted, peaks, dt)
			if (tick - 120) % interval != 0:
				continue
			game.weather.track(game.state, game.actors)
			var aim: Vector3 = actor.position + Vector3.UP * 1.4
			game.camera.position = aim + Vector3(-.92, .49, 6.2)
			_focus_study(aim)
			await RenderingServer.frame_post_draw
			var label := "back-%s-%d" % ["walk" if slow else "run", (tick - 120) / interval]
			var sample := {"camera": _benchmark_camera(), "speed": speed, "frame": tick, "seat_mm": peaks.x * 1000., "slip_mm": peaks.y * 1000., "mount": actor._mount_model, "backing": actor.mount._rein_back}
			if actor.mount._rein_back < .99:
				_failed = true
			_capture_motion(label, sample)
			if OS.has_feature("web"):
				await _wait_for_capture(label)


func _rider_grade(snapshot: Dictionary, landmark: Vector3, bound: bool) -> void:
	var lead: Dictionary = snapshot.party[int(snapshot.leader)]
	var actor = game.actors[lead.id]
	var center := _bridge_center(actor, landmark)
	if not center.is_finite() or not actor.mount:
		push_error("Missing mounted rider or bridge deck")
		_failed = true
		return
	lead.x = center.x
	lead.z = center.z
	game.receive(snapshot)
	game.center = actor.goal
	await get_tree().create_timer(1.).timeout
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	actor._pending_heading = Vector3.ZERO
	if _backing:
		await _backward_pass(actor, center)
		return
	if bound:
		actor.set_process(false)
		if _foot_bridge:
			actor.set_mount("")
		var step := .46 if _foot_bridge else .667
		var start := 4.6 * (1. + .48 * float(game.world.jumps[lead.hero_id].duration)) if _foot_bridge else 10.67
		if _bridge_turn:
			start = 2.6
		elif _bank_jump:
			start = 12.35
		for direction in [1., -1.]:
			var label := "climb" if direction > 0. else "descend"
			var planted := {}
			var peaks := Vector3.ZERO
			var edge: float = landmark.x + (8. if direction > 0. else 17.)
			var travel: Vector3 = Vector3.RIGHT * direction
			actor.rotation.y = direction * PI * .5
			actor.position = Vector3(edge, 0., center.z) - travel * start
			actor.goal = actor.position
			actor._stride.reset(actor.position)
			var bearing: float = actor.rotation.y
			for frame in range(-120 if _bridge_turn else -60, 109):
				var dt := 1. / 60.
				if _bank_jump:
					dt = (.6 if frame % 2 == 0 else 1.4) / 60.
					var seconds := (frame - .4 * posmod(frame, 2)) / 60.
					var turn := clampf(seconds - .35, 0., .85) * 1.7
					actor.manual_heading = travel.rotated(Vector3.UP, -direction * turn)
					if frame % 6 == 0:
						actor._stride.sample()
						actor.goal += actor.manual_heading * step
				elif _bridge_turn:
					dt = [.5, 1.75, .75][posmod(frame, 3)] / 120.
					if frame >= 0:
						bearing += direction * (2.4 if frame < 54 else -2.4) * dt
					actor.manual_heading = Vector3.BACK.rotated(Vector3.UP, bearing)
					if frame % 12 == 0:
						actor._stride.sample()
						actor.goal += actor.manual_heading * .25
				elif frame % 6 == 0:
					actor._stride.sample()
					actor.goal += travel * step
				if frame == 0 and not _bridge_turn and not actor.jump(game.world.jumps[lead.hero_id], false):
					_failed = true
					push_error("Bridge jump refused")
					return
				actor._process(dt)
				if _bridge_angles:
					game._follow_party(dt)
				else:
					game.weather.track(game.state, game.actors)
				if frame < 0:
					continue
				if actor.mount:
					peaks = _bridge_contact(actor, planted, peaks, dt)
				if frame % 9 != 0:
					await RenderingServer.frame_post_draw
					continue
				var play: Transform3D = game.camera.transform
				var aim: Vector3 = actor.position + Vector3.UP * (1.15 if _foot_bridge else 1.65)
				game.camera.position = aim + Vector3(0., 1., 5. if _foot_bridge else 7.3)
				game.camera.look_at(aim)
				await RenderingServer.frame_post_draw
				var key := "kest-%s%02d" % [label, frame / 9]
				var sample := {"frame": frame, "rider": actor.rig.global_position, "hero": lead.hero_id, "mount": actor._mount_model}
				if actor.mount:
					sample.saddle = actor.mount._saddle.global_position
					sample.seat_mm = peaks.x * 1000.
					sample.slip_mm = peaks.y * 1000.
					sample.planted = int(peaks.z)
				sample.camera = _benchmark_camera()
				_capture_motion(key, sample)
				if OS.has_feature("web"):
					await _wait_for_capture(key)
				if _bridge_angles:
					var rear: Vector3 = actor.basis.z if _bank_jump else travel
					game.camera.position = aim - rear * 7.6 + Vector3.UP * 1.5
					game.camera.look_at(aim)
					await RenderingServer.frame_post_draw
					sample.camera = _benchmark_camera()
					_capture_motion(key + "-rear", sample)
					if OS.has_feature("web"):
						await _wait_for_capture(key + "-rear")
					game.camera.transform = play
					await RenderingServer.frame_post_draw
					sample.camera = _benchmark_camera()
					_capture_motion(key + "-play", sample)
					if OS.has_feature("web"):
						await _wait_for_capture(key + "-play")
			if OS.has_feature("web"):
				await get_tree().create_timer(.6).timeout
		return
	var focus := center + Vector3.UP * 1.75
	for view in ["front", "rear", "uphill", "downhill"]:
		actor.rotation.y = 0. if view == "front" else PI if view == "rear" else PI * .5 if view == "uphill" else -PI * .5
		game.camera.position = focus + Vector3(0., .38, 5.35)
		game.camera.look_at(focus)
		await get_tree().create_timer(.8).timeout
		await _window("kest-" + view, 800)


func _ridge_sightline(label: String, deck: Vector3, road: Vector2) -> void:
	var lead: Dictionary = game.state.party[int(game.state.leader)]
	var actor = game.actors[lead.id]
	var original: Transform3D = actor.transform
	var processing: bool = actor.is_processing()
	actor.set_process(false)
	actor.position = Vector3(deck.x, actor._surface_height(deck), deck.z)
	actor.rotation.y = atan2(road.x, road.y)
	game.weather.track(game.state, game.actors)
	await RenderingServer.frame_post_draw
	await RenderingServer.frame_post_draw
	var ray: Vector4 = game.weather.sightlines[0]
	var chest := Vector3(ray.x, ray.y, ray.z)
	if ray.w <= 0. or not Vector2(ray.x, ray.z).is_equal_approx(Vector2(deck.x, deck.z)) or not game.camera.is_position_in_frustum(chest):
		_failed = true
		push_error("Missing bridge sightline for " + label)
	else:
		_capture_motion(label + "-lead", {"camera": _benchmark_camera(), "sightline": [ray.x, ray.y, ray.z, ray.w]})
	actor.transform = original
	actor.set_process(processing)
	game.weather.track(game.state, game.actors)


func _booth_walk(place: String, chapter: Dictionary) -> void:
	var host: Dictionary = chapter.outposts[0]
	var residents = game.region.residents
	var speakers: Array = residents.locals.filter(func(entry): return entry.get("talk_site") == host.id)
	if speakers.size() != 1:
		_failed = true
		push_error("Missing outpost host " + host.id)
		return
	var speaker: Node3D = speakers.front().rig
	var original_face: Vector3 = residents.visitor_face
	var stop := Vector2(host.x, host.z)
	var trail := {}
	var index := -1
	for room in chapter.rooms:
		if room.key.begins_with("trail_") and room.key.trim_prefix("trail_").is_valid_int():
			var number := int(room.key.trim_prefix("trail_"))
			var point: Vector2 = room.rect.get_center()
			trail[number] = point
			if point.is_equal_approx(stop):
				index = number
	if not trail.has(index - 1):
		_failed = true
		push_error("Missing approach to " + host.id)
		return
	var route := Curve2D.new()
	for node in range(maxi(0, index - 4), index + 1):
		route.add_point(trail[node])
	var start := route.get_point_position(0)
	var distance := route.get_baked_length() - 1.1
	var lead: Dictionary = game.state.party[int(game.state.leader)]
	var actor = game.actors[lead.id]
	var original: Transform3D = actor.transform
	var goal: Vector3 = actor.goal
	var processing: bool = actor.is_processing()
	var stride = actor._stride
	actor.set_process(false)
	actor.position = Vector3(start.x, 0., start.y)
	actor.position.y = actor._surface_height(actor.position)
	actor.goal = actor.position
	actor._stride = preload("res://field_stride.gd").new()
	actor._stride.reset(actor.position)
	var steps := maxi(1, roundi(distance / .46))
	var samples := [steps * 6 - 22, steps * 6 - 13, steps * 6 - 1]
	var observer: Vector3 = actor.position
	var final_leg: Vector2 = stop - trail[index - 1]
	var forward := Vector3(final_leg.x, 0., final_leg.y).normalized()
	residents.follow(observer)
	for frame in steps * 6:
		if frame % 6 == 0:
			actor._stride.sample()
			var target := route.sample_baked(distance * (frame / 6 + 1) / steps)
			var next := Vector3(target.x, actor.goal.y, target.y)
			if frame == 0:
				var initial: Vector3 = next - actor.goal
				actor.rotation.y = atan2(initial.x, initial.z)
			actor.goal = next
		actor._process(1. / 60.)
		observer = observer.lerp(actor.position, 1. - exp(-7. / 60.))
		residents.visitor_face = actor.bones.face_position()
		residents._greet(speakers.front(), observer, frame / 60., 1. / 60.)
		if frame not in samples:
			continue
		game.weather.track(game.state, game.actors)
		var focus: Vector3 = actor.position + Vector3.UP * .93 + forward * .65
		game.camera.global_position = focus - forward * 4.65 + forward.cross(Vector3.UP) * 3.25 + Vector3.UP * 2.4
		_focus_study(focus)
		await RenderingServer.frame_post_draw
		await RenderingServer.frame_post_draw
		if not speaker.is_visible_in_tree() or not game.camera.is_position_in_frustum(speaker.global_position + Vector3.UP):
			_failed = true
			push_error("Hidden outpost host " + host.id)
		var remaining := Vector2(actor.position.x, actor.position.z).distance_to(stop)
		var label := "%s-booth%d" % [place, samples.find(frame)]
		var toward: Vector3 = actor.global_position - speaker.global_position
		var facing_error := absf(angle_difference(speaker.rotation.y, atan2(toward.x, toward.z)))
		if not is_finite(facing_error) or (frame == samples.back() and facing_error >= .72):
			_failed = true
			push_error("Outpost host facing away at %s (%f radians)" % [label, facing_error])
		var sky: Environment = game.climate.environment.sky
		var layered := sky.fog_mode == Environment.FOG_MODE_DEPTH
		var camera := _benchmark_camera()
		if not layered:
			camera.resize(15)
		_capture_motion(label, {
			"camera": camera, "far": game.camera.far, "hud": game.hud.visible or game.sky.visible,
			"layered": layered, "density": sky.fog_density, "curve": sky.fog_depth_curve if layered else 0.,
			"host": host.id, "distance": remaining, "motion": actor.motion, "facing_error": facing_error,
		})
		if OS.has_feature("web"):
			await _wait_for_capture(label)
	actor.transform = original
	actor.goal = goal
	actor._stride = stride
	residents.visitor_face = original_face
	residents.follow(original.origin)
	actor.set_process(processing)
	game.weather.track(game.state, game.actors)


func _capture_climate(place: String, view: String, active: String) -> void:
	var key: String = "%s-climate-%s" % [place, view]
	var sky: Environment = game.climate.environment.sky
	var layered := sky.fog_mode == Environment.FOG_MODE_DEPTH
	var camera := _benchmark_camera()
	if not layered:
		camera.resize(15)
	_capture_motion(key, {
		"camera": camera, "far": game.camera.far,
		"layered": layered, "density": sky.fog_density, "curve": sky.fog_depth_curve if layered else 0., "front": game.climate.daylight.key[2],
		"sun": game.weather.sun.light_energy, "hour": game.climate.daylight.key[1],
		"hud": game.hud.visible or game.sky.visible, "active": active, "tide_clock": _tide_clock,
		"calls": Performance.get_monitor(Performance.RENDER_TOTAL_DRAW_CALLS_IN_FRAME),
	})
	if OS.has_feature("web"):
		await _wait_for_capture(key)


func _gallery_views(place: String, active: String, pose: Transform3D, chest: Vector3) -> void:
	var aim := chest + Vector3.UP * .82
	var views := {
		"wide": [pose * Vector3(24., 2.76, 1.9), aim],
		"near": [aim + pose.basis * Vector3(-2.53, 1.62, 3.89), aim],
		"wall": [pose * Vector3(1.2, 1.9, 0.), pose * Vector3(21., 1.77, 0.)]
	}
	for view in views:
		game.camera.global_position = views[view][0]
		_focus_study(views[view][1])
		await get_tree().create_timer(.75).timeout
		await RenderingServer.frame_post_draw
		await _capture_climate(place, view, active)


func _works_views(place: String, active: String, anchor: Vector2) -> void:
	var tree := preload("res://amber_court.gd").TREES.find(place + "_key")
	var center := Vector3(anchor.x, 0., anchor.y)
	var focus := Vector3(0., 1.88, -7.15)
	var approach := Vector3(.15, .18, 1.)
	if _wards:
		if place == "amber_lock_pier":
			focus = Vector3(-.2, 1.1, -.85)
			approach = Vector3(-.79, .48, .39)
		elif place == "amber_lock_sill":
			focus = Vector3(6.48, 1.73, 0.)
			approach = Vector3(-.89, .22, .4)
		elif place.begins_with("amber_lock_"):
			focus = Vector3(-3.82, 1.39, -5.77)
			approach = Vector3(.34, .26, .9)
		else:
			var objectives := {"rootstep": "amber_exit", "kiln": "amber_arch"}
			var site: Dictionary = game.sites[objectives.get(place, place + "_key")]
			focus = Vector3(site.x, 1., site.z) - center
			approach = Vector3(-focus.x, 0., -focus.z).normalized().rotated(Vector3.UP, .34)
			approach.y = .45
			if tree >= 0:
				if not game.region.orchard.shrines.has(tree) or not game.region.orchard.shrines[tree].is_visible_in_tree():
					push_error("Missing shrine in " + place)
					_failed = true
					return
				focus += Vector3(0., .78, -.76)
				approach = Vector3(.23, .21, 1.)
	elif place == "nave":
		focus = Vector3(5.08, 4., -7.)
		approach = Vector3(-.55, -.14, 1.)
	elif place == "flood":
		focus = Vector3(4.55, 5.32, -7.55)
		approach = Vector3(-.33, .16, 1.)
	elif place != "foyer":
		var heights := {"pool": 2.4, "seal": 2.22, "loom": 2.25, "dawn": 2.7, "dusk": 2.7, "toll": 2.14, "choir": 2.74}
		focus = Vector3(7.45, heights[place], 0.)
		approach = Vector3(-1., .35, .55) if place == "loom" else Vector3(-1., .16, .19)
	var views := {
		"wide": [Vector3(-5., 6., 6.), (Vector3(-4.8, 2.14, -7.25) if _wards else focus) * .42],
		"near": [focus + approach * 4., focus],
		"wall": [focus + approach * 7., focus],
	}
	for key in views:
		if tree >= 0:
			var state: Dictionary = game.state.duplicate(true)
			state.lights = (1 << tree) if key == "wall" else 0
			game.region.orchard.refresh(state)
			if game.region.orchard.lamps[tree].is_visible_in_tree() != (key == "wall"):
				push_error("Wrong shrine lamp in " + place)
				_failed = true
				return
		if place == "seal":
			var rings := {"wide": [], "near": ["dawn"], "wall": ["dawn", "dusk"]}
			game.region.show_bells(rings[key])
		game.camera.global_position = center + views[key][0]
		_focus_study(center + views[key][1])
		await get_tree().create_timer(.8).timeout
		await RenderingServer.frame_post_draw
		await _capture_climate(place, key, active)


const SIGIL_SITES := {"isle13": ["choir", 2.1], "isle8": ["forge", 2.6], "isle2": ["keel", 2.5]}


func _sigil_study(place: String, anchor: Vector2) -> void:
	if not game.frontier.is_visible_in_tree() or game.frontier._tiles.is_empty():
		push_error("Missing guardian island " + place)
		_failed = true
		return
	var site: Array = SIGIL_SITES[place]
	var center := Vector3(anchor.x, .38, anchor.y + 4.5)
	var hit := {"label": site[0], "radius": site[1], "x": center.x, "z": center.z}
	game.camera.fov = 39.
	game.camera.global_position = center + Vector3(1.8, 4.1, 5.6)
	_focus_study(center)
	await get_tree().create_timer(.4).timeout
	for step in 3:
		var wave := preload("res://rupture.gd").new()
		game.powers.add_child(wave)
		var motion := wave.release(hit, game.region.footing, step == 2)
		motion.pause()
		var age := .21 if step == 0 else .42
		motion.custom_step(.62 * age)
		await RenderingServer.frame_post_draw
		var paint: ShaderMaterial = wave.material_override
		var label := "%s-release%d" % [site[0], step]
		var sample := {"site": place, "age": paint.get_shader_parameter("age"), "reduced": paint.get_shader_parameter("reduced"), "sigil": paint.get_shader_parameter("sigil")}
		if absf(float(sample.age) - age) > .001 or sample.reduced != (step == 2) or sample.sigil != SIGIL_SITES.keys().find(place):
			_failed = true
			push_error("Incorrect release " + label)
		_capture_motion(label, sample)
		await _wait_for_capture(label)
		motion.kill()
		wave.free()


func _beyond_study() -> void:
	const Graphics := preload("res://graphics_profile.gd")
	var anchors := {
		"vale": Vector2(-6, -.45), "brine": Vector2(5, 164), "rowan": Vector2(-23, 246),
		"clinker": Vector2(15, 321), "rime": Vector2(-6, 397), "delta": Vector2(6, 486),
		"vault": Vector2(208, 0), "court": Vector2(350, 22),
	}
	var fronts := {
		"vale": Vector3(-25.7, 1.72, 7.3),
		"rowan": Vector3(-12., 1.4, 231.),
		"oren": Vector3(567.75, 1.34, -47.75),
		"rime": Vector3(7., 1.65, 409.),
		"clinker": Vector3(10., 1.84, 311.),
	}
	var galleries := {}
	if _road_doors:
		fronts = {
			"fenn_glass_west": Vector3(472.25, 2., -127.75),
			"fenn_kiln_mid": Vector3(567.75, 2., -127.75),
			"fenn_kiln_east": Vector3(712.25, 2., -127.75),
			"fenn_glass_east": Vector3(727.75, 2., -127.75),
			"rook_kiln_west": Vector3(472.25, 2., 32.25),
			"rook_kiln_east": Vector3(727.75, 2., 32.25),
			"brin_glass_east": Vector3(712.25, 2., 112.25),
			"brin_glass_mid": Vector3(567.75, 2., 112.25),
			"clinker_kiln": Vector3(28., 2., 311.),
			"rime_glass": Vector3(6., 2., 391.),
		}
	elif _landings:
		fronts.clear()
		for id in ["brine", "rowan", "clinker", "rime"]:
			var site: Dictionary = game.sites[id + "_back"]
			fronts[id] = Vector3(site.x - 1.9, .35, site.z - 1.1)
	elif _paving:
		fronts = {
			"vale": Vector3(-34., .16, -.67),
			"clinker": Vector3(12., .12, 325.58),
			"rime": Vector3(-10., .12, 405.58),
			"oren": Vector3(520., .12, -40.),
			"brin": Vector3(720., .12, 120.),
		}
	if _facades or _paving:
		anchors.clear()
		for id in fronts:
			var front: Vector3 = fronts[id]
			if _landings and _deck_walk:
				anchors[id] = Vector2(front.x + .25, front.z + 1.25)
			elif _paving and _deck_walk and id in ["brin", "oren"]:
				anchors[id] = Vector2(front.x, front.z + (.68 if id == "brin" else 0.))
			elif _landings:
				anchors[id] = Vector2(front.x + 3.9, front.z + 2.1)
			else:
				anchors[id] = Vector2(front.x, front.z + (-5. if id in ["vale", "rime"] else 5.))
	elif _galleries:
		anchors.clear()
		var districts := {"cave": "rowan", "mine": "clinker", "vault": "rime"}
		for area in game.world.areas:
			if not area.id.ends_with("_adit"):
				continue
			var kind: String = area.id.get_slice("_", 0)
			var district: String = districts[kind]
			var pose := preload("res://wild_passages.gd").gallery_pose(area)
			var id := kind + "_hoard"
			var site: Dictionary = game.sites[id]
			var chest := Vector3(site.x, 0., site.z)
			var start := chest + pose.basis * Vector3(1.4, 0., 1.67)
			anchors[district] = Vector2(start.x, start.z)
			galleries[district] = {"id": id, "pose": pose, "chest": chest}
		if anchors.size() != districts.size():
			push_error("Incomplete gallery routes")
			_failed = true
			return
	elif _caverns:
		anchors.clear()
		var chambers := {"hound": "hound", "belfry": "belfry", "amber_lock_boss": "lock"}
		if _works:
			chambers.clear()
			for id in ["foyer", "nave", "loom", "pool", "flood", "seal", "dawn", "dusk", "toll", "choir"]:
				chambers[id] = id
		elif _wards:
			chambers.clear()
			for id in ["rootstep", "kiln", "elm", "ash", "yew", "amber_lock_pier", "amber_lock_sill"]:
				chambers[id] = id
			for ward in ["clinic", "foundry", "records"]:
				var id := "amber_lock_" + str(ward)
				chambers[id] = id
				chambers[id + "_path"] = id + "_path"
		for room in game.world.vault:
			if chambers.has(room.id):
				anchors[chambers[room.id]] = Vector2(room.x, room.z)
		for id in chambers:
			if not anchors.has(chambers[id]):
				push_error("Missing cavern in the world packet: " + str(id))
				_failed = true
				return
	elif _sigils:
		anchors.clear()
		for area in game.world.areas:
			if SIGIL_SITES.has(area.id):
				anchors[area.id] = Vector2(area.x, area.z)
		if anchors.size() != SIGIL_SITES.size():
			push_error("Missing guardian release sites")
			_failed = true
			return
	elif _confluence:
		anchors.clear()
		for area in game.world.areas:
			if not area.get("frontier", false):
				continue
			var point := Vector2(area.x, area.z)
			if area.id.begins_with("isle"):
				anchors[area.id] = point
			elif area.id.begins_with("causeway") and area.d > area.w:
				var stride := Vector2.DOWN * (.05 if _causeways else 1.)
				anchors[area.id + "_approach"] = point - stride
				anchors[area.id] = point + stride
		if anchors.size() != 22:
			push_error("Expected sixteen Confluence islands and three paired crossings")
			_failed = true
			return
		if _causeways:
			for stop in anchors.keys():
				if not stop.begins_with("causeway"):
					anchors.erase(stop)
		if _tide_clock >= 0:
			RenderingServer.global_shader_parameter_set("field_tide_clock", float(_tide_clock))
			for stop in anchors.keys():
				if not stop.begins_with("isle") or game.frontier._district(anchors[stop].y) != 0:
					anchors.erase(stop)
	elif _hearths:
		anchors.clear()
		for site in game.world.sites:
			if site.kind == "rest" and site.id.ends_with("_camp"):
				var key: String = site.id.trim_suffix("_camp")
				anchors["delta" if key == "sun" else key] = Vector2(site.x, site.z)
		if anchors.size() != 5:
			_failed = true
			push_error("Expected five roadside hearths")
			return
	elif _road_seams:
		anchors = {
			"brine_200": Vector2(0, 199.95), "rowan_200": Vector2(0, 200.05),
			"rowan_280": Vector2(-21, 279.95), "clinker_280": Vector2(-21, 280.05),
			"clinker_360": Vector2(19, 359.95), "rime_360": Vector2(19, 360.05),
			"rime_448": Vector2(0, 447.95), "delta_448": Vector2(0, 448.05),
		}
	elif _quay:
		anchors = {"delta_quay": Vector2(0, 481), "delta_palm": Vector2(-4, 480)}
	elif _tracks:
		anchors = {
			"brine": Vector2(36, 160), "rowan": Vector2(28, 240), "clinker": Vector2(43, 320),
			"rime": Vector2(34, 400), "delta": Vector2(28, 482), "fenn": Vector2(520, -120),
			"oren": Vector2(520, -40), "rook": Vector2(520, 40), "brin": Vector2(520, 120),
		}
	var baseline: Dictionary = game.state.duplicate(true)
	var settings: Dictionary = game.shelf.settings.values.duplicate()
	settings.graphics = Graphics.Level.HIGH
	Graphics.apply(game, settings)
	for stop in anchors:
		var place: String = stop.trim_suffix("_approach")
		var anchor: Vector2 = anchors[stop]
		var packet := baseline.duplicate(true)
		_stage_region(packet, {"id": "", "name": ""})
		packet.erase("contract_id")
		if _paving and place == "brin":
			packet.frontier.repaired = ["cf13"]
		if _caverns and anchor.x > 310.:
			packet.court = place
			packet.lights = 0
		if _galleries:
			packet.available = [galleries[place].id]
		var district := place.get_slice("_", 0) if _road_doors or _road_seams or _quay else place
		packet.sky.place = "vale" if _caverns or place in ["vault", "court"] or anchor.x > 400. else district
		packet.sky.look = "sun"
		packet.sky.minute = 720
		packet.sky.weather = "Fair"
		for member in packet.party:
			member.x = anchor.x + 1.2 * (int(member.id) - int(packet.leader))
			member.z = anchor.y
		game.set_process(true)
		game.receive(packet)
		var deadline := Time.get_ticks_msec() + 60000
		while game.landscapes.pending or Vector2(game.center.x, game.center.z).distance_to(anchor) > .3:
			if Time.get_ticks_msec() > deadline:
				push_error("No arrival in " + place + " at " + str(game.center))
				_failed = true
				return
			await get_tree().process_frame
		game.link.set_process(false)
		game.curtain.hide()
		await get_tree().create_timer(.7).timeout
		game.set_process(false)
		game.hud.hide()
		game.sky.hide()
		var active: String = game.climate.district if game.climate.district else game.climate.active
		if active.is_empty():
			active = "vale"
		game.camera.far = 42.
		if place == "hound" and not game.region.orchard.roots:
			push_error("Missing roots in the Heartwood Den")
			_failed = true
			return
		if _sigils:
			await _sigil_study(place, anchor)
			continue
		if _works or _wards:
			await _works_views(place, active, anchor)
			continue
		if _galleries:
			var room: Dictionary = galleries[place]
			if not game.wilderness.harvest[room.id].is_visible_in_tree():
				push_error("Missing gallery chest in " + place)
				_failed = true
				return
			await _gallery_views(place, active, room.pose, room.chest)
			continue
		var target := Vector3(anchor.x, game.center.y + .93, anchor.y)
		var angles := ["wide", "near"]
		if _road_seams:
			target = Vector3(anchor.x, 1.1, roundf(anchor.y))
		if _facades or _paving:
			target = fronts[place]
			angles = ["near"]
		elif _confluence:
			if not game.frontier.is_visible_in_tree() or game.frontier._tiles.is_empty():
				push_error("Missing Confluence terrain at " + place)
				_failed = true
				return
			if place.begins_with("causeway"):
				angles = ["near" if place != stop else "wide"]
			else:
				var marker := "cf%02d" % int(place.trim_prefix("isle"))
				if not game.frontier._markers.has(marker):
					push_error("Missing landmark at " + place)
					_failed = true
					return
				target.z -= 1.4
		var walker = null
		var was_processing := false
		if _paving and _deck_walk and (_landings or place in ["brin", "oren"]):
			var lead: Dictionary = game.state.party[int(game.state.leader)]
			walker = game.actors[lead.id]
			was_processing = walker.is_processing()
			walker.set_process(false)
			walker.rotation.y = PI * .5
			walker._stride.reset(walker.position)
			for frame in 30:
				walker._process(1. / 60.)
			game.weather.track(game.state, game.actors)
			target = Vector3(anchor.x, .30, anchor.y)
			if _landings:
				target.y += walker.ground.resident_height(walker.position)
			print("PROFILE deck ", place, " at ", walker.position, " height ", walker.ground.sample(walker.position))
		for view in angles:
			var eye := Vector3(-6., 6., 9.) if view == "wide" else Vector3(2.4, 2., 4.)
			if _hearths:
				target = Vector3(anchor.x, game.center.y + .85, anchor.y - 1.26)
				eye = Vector3(-4.7, 3.4, 6.5)
				if view == "near":
					target += Vector3(-1.18, .18, -.18)
					eye = Vector3(-.63, .69, 3.84)
			elif _quay:
				if place == "delta_palm":
					target = Vector3(-5.55, 2.66, 478.) if view == "wide" else Vector3(-5.52, 3.9, 478.)
					eye = Vector3(2.1, .54, 6.9) if view == "wide" else Vector3(1.9, 1.45, 3.4)
				else:
					target = Vector3(0., 2.3, 478.) if view == "wide" else Vector3(-2.8, 1.05, 477.)
					eye = Vector3(.3, 4.5, 12.) if view == "wide" else Vector3(1.3, 1.15, 4.6)
			elif _foothills and place == "vale":
				eye = Vector3(-6., 1.4, 9.) if view == "wide" else Vector3(4., .75, 3.)
			elif walker:
				eye = Vector3(.66, .22, 1.6)
			elif _landings:
				eye = Vector3(5., 6.1, 8.4)
			elif _paving:
				eye = Vector3(-2.4, 2.8, 3.6) if place in ["brin", "oren", "vale"] else Vector3(1.6, 1.7, 2.1)
			elif _road_doors:
				var land = game.frontier if anchor.x > 400. else game.wilderness
				var kind := "Kiln" if "_kiln" in place else "Glasshouse"
				var houses: Array = land._thresholds.get([kind], [])
				if not houses.any(func(house: Transform3D): return Vector2(house.origin.x, house.origin.z).distance_to(Vector2(target.x, target.z)) < .1):
					push_error("Missing " + kind + " at " + place)
					_failed = true
					return
				eye = Vector3(-3.6 if place in ["fenn_glass_west", "brin_glass_east"] else 2.7, 1.65, 8.7)
			elif _facades:
				var facing := signf(anchor.y - target.z)
				eye = Vector3(-3.4, 5.7, 8.6 * facing)
			elif _confluence:
				if place.begins_with("causeway"):
					eye = Vector3(1.8, .92, -6.) if _causeways else Vector3(1.8, 3.6, -6.)
				else:
					eye = Vector3(-7., 8., 13.) if view == "wide" else Vector3(1.5, 2.4, 7.5)
			game.camera.global_position = target + eye
			_focus_study(target)
			await get_tree().create_timer(.8).timeout
			await RenderingServer.frame_post_draw
			await _capture_climate(place, view, active)
		if _caverns:
			game.camera.global_position = target + Vector3(-2., 3.1, 1.)
			_focus_study(target + Vector3(-4., 3.4, -10.))
			await get_tree().create_timer(.8).timeout
			await RenderingServer.frame_post_draw
			await _capture_climate(place, "wall", active)
		if _road_doors:
			var moon: Dictionary = packet.sky.duplicate()
			moon.look = "moon"
			game.climate.update(game.center, "", true, false, moon)
			await get_tree().create_timer(1.2).timeout
			await RenderingServer.frame_post_draw
			await _capture_climate(place, "moon", active)
		if _deck_stride:
			await _boarding_stride(walker, place, active, target)
		elif _track_weather:
			var report: Dictionary = packet.sky.duplicate()
			report.look = "auto"
			report.day = int(report.get("day", 1)) + 1
			report.change = 840
			if _road_seams:
				report.day = 1
				report.minute = 480
			report.weather = {"fenn": "Swell", "clinker": "Ash", "rime": "Snow", "rowan": "Rain"}.get(district, "Storm")
			if _road_seams:
				report.road_fronts = {}
				for road in ["brine", "rowan", "clinker", "rime", "delta"]:
					report.road_fronts[road] = game.world.almanac.places[road].weather[3]
				report.weather = report.road_fronts[district]
			game.climate.update(game.center, "", true, false, report)
			if walker:
				for frame in 12:
					if frame % 6 == 0:
						walker._stride.sample()
						walker.goal += Vector3.RIGHT * .23
					walker._process(1. / 60.)
				game.weather.track(game.state, game.actors)
			await get_tree().create_timer(1.2).timeout
			await RenderingServer.frame_post_draw
			await _capture_climate(place, "weather", active)
		if walker:
			walker.set_process(was_processing)


func _boarding_stride(walker, place: String, active: String, target: Vector3) -> void:
	var start: Vector3 = walker.position
	var eye: Vector3 = game.camera.global_position
	var legs: Array = walker.bones._legs
	for frame in 48:
		if frame % 6 == 0:
			walker._stride.sample()
			walker.goal += Vector3.RIGHT * .23
		walker._process(1. / 60.)
		var contacts := []
		for leg in legs:
			var boot: Transform3D = walker.bones.global_transform * walker.bones.get_bone_global_pose(leg.foot)
			var clearance := INF
			for vertex: Vector2 in leg.sole_profile:
				var at := boot * Vector3(0., vertex.y, vertex.x)
				clearance = minf(clearance, at.y - walker.ground.resident_height(at))
			contacts.append([leg.fixed, boot.origin.x - start.x, clearance])
		print("PROFILE steps ", place, " ", frame, " ", JSON.stringify(contacts))
		if frame % 4 == 3:
			var travel: Vector3 = walker.position - start
			game.weather.track(game.state, game.actors)
			game.camera.global_position = eye + travel
			_focus_study(target + travel)
			await RenderingServer.frame_post_draw
			await _capture_climate(place, "step%d" % (frame / 4), active)
	game.camera.global_position = eye
	_focus_study(target)


func _slope_camera(place: String, view: String) -> Vector3:
	var chapter: Dictionary = game.region.prologues[place]
	var grade = game.region.footing.grade(Vector3(chapter.center.x, 0., chapter.center.y))
	var bank: Vector2 = chapter.center
	for room in chapter.rooms:
		var bounds: Rect2 = room.rect
		if bounds.size.x >= 10. and bounds.end.x > bank.x:
			bank = Vector2(bounds.end.x, bounds.get_center().y)
	var target := Vector3(bank.x - .55, grade.height(bank) + .52, bank.y)
	var arm := Vector3(-4.4, 8.25, 11.65).rotated(Vector3.UP, -1.04)
	if view == "skyline":
		target += Vector3(6., 3.3, 0.)
		arm = Vector3(-8., .51, 1.4)
	elif view in ["moon", "weather"]:
		var deck: Vector2 = chapter.center + preload("res://homeland_vistas.gd").PASS[place]
		var road: Vector2 = grade.gradient.normalized()
		var side := road.orthogonal()
		var eye := side * 4.35 - road * 3.6
		target = Vector3(deck.x, grade.height(deck) + .8, deck.y)
		arm = Vector3(eye.x, 2.17, eye.y)
	game.camera.global_position = target + arm
	_focus_study(target)
	return target


func _outcrop_camera(place: String) -> Vector3:
	var score := -INF
	var focus := Vector3.INF
	var span := 0.
	for batch in game.region._landscape_root.get_children():
		if not batch is MultiMeshInstance3D or batch.material_override != game.region.materials.Boulder:
			continue
		var bounds: AABB = batch.multimesh.mesh.get_aabb()
		for index in batch.multimesh.instance_count:
			var pose: Transform3D = batch.global_transform * batch.multimesh.get_instance_transform(index)
			var center := pose * bounds.get_center()
			var size := (pose * bounds).size.length()
			if place == "rook" and pose.origin.y < .1:
				continue
			var weight := size / (5. + center.distance_to(game.center))
			if weight > score:
				score = weight
				focus = center
				span = size
	if not focus.is_finite():
		push_error("No exposed outcrop in " + place)
		_failed = true
		return game.center
	var approach: Vector3 = (game.center - focus).slide(Vector3.UP).normalized()
	if place == "oren":
		approach = -approach
	elif place == "rook":
		approach *= .38
	game.camera.global_position = focus + (approach + Vector3.UP * .84) * maxf(1.6, span * .94)
	_focus_study(focus)
	return focus


func _climate_study(place: String, snapshot: Dictionary, front: String) -> void:
	const Graphics := preload("res://graphics_profile.gd")
	var original: Dictionary = game.shelf.settings.values.duplicate()
	var settings := original.duplicate()
	settings.graphics = Graphics.Level.HIGH
	var report: Dictionary = snapshot.sky.duplicate()
	report.minute = 720
	report.change = 810
	report.weather = front
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	Graphics.apply(game, settings)
	var camera_pose: Transform3D = game.camera.global_transform
	var target: Vector3 = game.center + Vector3.UP * .93
	if _axles:
		var room = game.region._heritage
		room.set_process(false)
		room._running = true
		room._process(1.)
		target = room.to_global(room.BEARING)
		game.camera.global_position = room.to_global(Vector3(.69, 3.05, .94))
		_focus_study(target)
		room.follow(room.global_position)
	elif _interiors:
		var room: Node3D = game.region._hall
		if place in ["mira", "rook", "kest"]:
			room = game.region._workshop
		elif place in ["brin", "fenn", "oren"]:
			room = game.region._heritage
		target = room.to_global(Vector3(0., .56, -.52))
		game.camera.global_position = room.to_global(Vector3(2.1, 4.9, 5.4))
		_focus_study(target)
		room.follow(room.global_position)
	if _ridges:
		var chapter: Dictionary = game.region.prologues[place]
		var east: Vector2 = chapter.center
		for room in chapter.rooms:
			var bounds: Rect2 = room.rect
			if bounds.size.x >= 10. and bounds.end.x > east.x:
				east = Vector2(bounds.end.x - .25, bounds.get_center().y)
		if not OS.has_feature("web"):
			var grade = game.region.footing.grade(Vector3(chapter.center.x, 0., chapter.center.y))
			var span: Vector2 = chapter.center + preload("res://homeland_vistas.gd").PASS[place]
			var road: Vector2 = grade.gradient.normalized()
			var side := road.orthogonal()
			report.look = "sun"
			game.climate.update(game.center, place, true, false, report)
			for edge in [-1, 1]:
				var joint: Vector2 = span + road * edge * grade.rise / (2. * grade.gradient.length())
				var deck := Vector3(joint.x, grade.height(joint) + .28, joint.y)
				var eye: Vector2 = side * 4.9 - road * edge * 3.1
				game.camera.global_position = deck + Vector3(eye.x, 2.75, eye.y)
				_focus_study(deck)
				await RenderingServer.frame_post_draw
				await RenderingServer.frame_post_draw
				var label := place + ("-foot" if edge < 0 else "-crest")
				_capture_motion(label, {"camera": _benchmark_camera()})
				await _ridge_sightline(label, deck, road * -edge)
		target = Vector3(east.x + 6., 4.1, east.y)
		target.y += game.region.footing.height(target)
		game.camera.global_position = target + Vector3(-11., 2.65, 2.)
		_focus_study(target)
	if _outcrops and place != "fenn":
		target = _outcrop_camera(place)
	var views := ["house", "hall"] if _foundations else ["sun", "moon", "weather"]
	if _slopes:
		views = ["sun", "skyline", "moon", "weather"]
	if _roots:
		views = ["roots", "border"]
	if _rails:
		views = ["verge", "crossing"]
	if _banks:
		views = ["bank", "basin"]
		target = _bank_target(place)
		if not target.is_finite():
			push_error("Missing shoreline in " + place)
			_failed = true
			return
	if _axles:
		views = ["rest", "turn", "moon", "cutaway"]
	for view in views:
		if _axles:
			var room = game.region._heritage
			if view == "cutaway":
				target = room.to_global(Vector3(0., 2., -3.55))
				game.camera.global_position = room.to_global(Vector3(3.82, 4.3, -9.78))
				_focus_study(target)
				room.follow(room.global_position)
				if room._walls.Gallery.visible or not room._axle.visible:
					push_error("Missing cutaway at " + place)
					_failed = true
			room._phase = 0. if view == "rest" else .55
			room._process(0.)
			report.look = "moon" if view == "moon" else "sun"
		elif _slopes:
			target = _slope_camera(place, view)
			report.look = "auto" if view == "weather" else "moon" if view == "moon" else "sun"
		elif _roots:
			const BORDER := {
				"alden": Vector3(-279.2829, 0.772, 32.54043),
				"rook": Vector3(-418.6454, 1.022, 15.50366),
				"mira": Vector3(-477.0185, 0.392, -11.60972),
				"brin": Vector3(-584.3901, 1.242, -12.99158),
				"kest": Vector3(-686.6099, 1.108667, -51.00893),
				"fenn": Vector3(-786.6082, 0.728667, -45.95327),
				"vara": Vector3(-888.9153, 0.127714, 32.39591),
				"oren": Vector3(-1011.163, 0.942, -60.58787),
				"sol": Vector3(-1121.866, 1.262, -66.59511),
			}
			target = BORDER[place]
			var side: Vector3 = (target - game.center).slide(Vector3.UP).normalized()
			var eye := side * 2.6 + Vector3.UP * 1.22 if view == "roots" else side.rotated(Vector3.UP, 1.2) * 7. + Vector3.UP * 5.
			game.camera.global_position = target + eye
			_focus_study(target)
			report.look = "sun"
		elif _rails:
			var chapter: Dictionary = game.region.prologues[place]
			var grade = game.region.footing.grade(Vector3(chapter.center.x, 0., chapter.center.y))
			var span: Vector2 = chapter.center + preload("res://homeland_vistas.gd").PASS[place]
			var road: Vector2 = grade.gradient.normalized()
			var side := road.orthogonal()
			var edge := span + side * 2.49
			var lead = game.actors[game.state.party[int(game.state.leader)].id]
			lead.set_process(false)
			lead.position = Vector3(edge.x, 0., edge.y)
			lead.position.y = lead._surface_height(lead.position)
			lead.rotation.y = atan2(road.x, road.y)
			game.weather.track(game.state, game.actors)
			var focus := edge if view == "verge" else span
			var eye := road * -3.8 - side * 2.8 if view == "verge" else road * -8. + side * 4.
			target = Vector3(focus.x, grade.height(focus) + .85, focus.y)
			game.camera.global_position = target + Vector3(eye.x, 1.4 if view == "verge" else 6., eye.y)
			_focus_study(target)
			report.look = "sun"
		elif _banks:
			var eye := Vector3(2.6, 4.5, 6.2) if view == "bank" else Vector3(-5.5, 10., 9.)
			if view == "basin" and place != "rook":
				var basin := _bank_target(place, true)
				if not basin.is_finite():
					push_error("Missing open water in " + place)
					_failed = true
					return
				eye = Vector3(0., 3.6, 5.3).rotated(Vector3.UP, 3. * PI / 4.)
				target = basin
			game.camera.global_position = target + eye
			_focus_study(target)
			report.look = "sun"
		elif _shop_roofs:
			var shop: Node3D = game.region._workshop
			target = shop.to_global(Vector3(0., 3.6, 0.))
			var eye := Vector3(-5.8, 9., 8.) if view == "house" else Vector3(8., 6.9, -4.)
			if _shop_fronts:
				target = shop.to_global(Vector3(.3, 2.25, 4.15) if view == "house" else Vector3(3.12, 2.12, 4.8))
				eye = Vector3(-1.85, 2.25, 10.5) if view == "house" else Vector3(2.22, 2.53, 6.95)
			game.camera.global_position = shop.to_global(eye)
			_focus_study(target)
			report.look = "sun"
		elif _foundations:
			var kind: String = game.region.BIOMES[place][3 if view == "house" else 4]
			var building := _nearest_instance(kind, game.center)
			if not building.is_finite():
				push_error("Missing foundation for " + kind)
				_failed = true
				break
			target = building * Vector3(0., .43, 2.18)
			game.camera.global_position = building * Vector3(-2.35, 3.08, 6.81)
			_focus_study(target)
			report.look = "sun"
		else:
			report.look = "auto" if view == "weather" else view
		if _outcrops and view == "weather":
			report.day = int(report.get("day", 1)) + 1
		game.climate.update(game.center, place, true, _interiors, report)
		if _outcrops:
			var coat: Vector4 = game.region.materials.Boulder.get_shader_parameter("deposits")
			var expected: Vector4 = game.region.materials[place].get_shader_parameter("deposits") if place != "fenn" else Vector4.ZERO
			var channel := ["Storm", "Rain", "Snow", "Ash"].find(front)
			if coat != expected or (view == "weather" and channel >= 0 and coat[maxi(0, channel - 1)] <= 0.):
				push_error("Missing rock deposits in " + place + " " + view)
				_failed = true
			print("Outcrop ", place, " ", view, " ", coat)
		game.climate.camera_depth(game.camera.global_position.distance_to(target), game.camera.far)
		await get_tree().create_timer(.8).timeout
		await RenderingServer.frame_post_draw
		await _capture_climate(place, view, game.region._active_land)
	if _axles:
		game.region._heritage.set_process(true)
	if _rails:
		game.actors[game.state.party[int(game.state.leader)].id].set_process(true)
	if _ridges and _booths:
		report.look = "sun"
		game.climate.update(game.center, place, true, false, report)
		await _booth_walk(place, game.region.prologues[place])
	game.camera.global_transform = camera_pose
	Graphics.apply(game, original)
	game.climate.update(game.center, place, true, false, snapshot.sky)
	game.hud.show()
	game.sky.show()
	game.set_process(true)


func _far_plane_study(place: String, snapshot: Dictionary) -> void:
	const Graphics := preload("res://graphics_profile.gd")
	var camera: Camera3D = game.camera
	var saved_pose := camera.global_transform
	var original: Dictionary = game.shelf.settings.values.duplicate()
	var settings := original.duplicate()
	var report: Dictionary = snapshot.sky.duplicate()
	report.look = "sun"
	var target: Vector3 = game.center + Vector3.UP * .93
	var arm := Vector3(-4.4, 8.25, 11.65) * 1.38
	arm = arm.rotated(arm.cross(Vector3.UP).normalized(), -.4)
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	game.climate.update(game.center, place, true, false, report)
	for level in [Graphics.Level.PERFORMANCE, Graphics.Level.HIGH]:
		if place == "rook" and level == Graphics.Level.HIGH:
			continue
		settings.graphics = level
		settings.motion = 1
		Graphics.apply(game, settings)
		var baseline := camera.far
		for angle in [0, 180]:
			camera.global_position = target + arm.rotated(Vector3.UP, deg_to_rad(angle))
			_focus_study(target)
			var live := Graphics.homeland_depth(level, game.region._active_land, camera.global_transform)
			var prefix := "%s-%s-%d-" % [place, Graphics.LABELS[level].to_lower(), angle]
			for view in ["normal", "baseline", "repeat"]:
				camera.far = baseline if view == "baseline" else live
				for frame in 4:
					await RenderingServer.frame_post_draw
				var key: String = prefix + view
				_capture_motion(key, {
					"camera": _benchmark_camera(), "far": camera.far, "arm": camera.global_position.distance_to(target),
					"hud": game.hud.visible or game.sky.visible, "active": game.region._active_land,
					"primitives": Performance.get_monitor(Performance.RENDER_TOTAL_PRIMITIVES_IN_FRAME),
					"calls": Performance.get_monitor(Performance.RENDER_TOTAL_DRAW_CALLS_IN_FRAME),
				})
				await _wait_for_capture(key)
	camera.global_transform = saved_pose
	Graphics.apply(game, original)
	game.climate.update(game.center, place, true, false, snapshot.sky)
	game.hud.show()
	game.sky.show()
	game.set_process(true)


func _patrol_sites(place: String) -> void:
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	for site in game.region.prologues[place].evidence:
		if site.prop != "trail":
			continue
		var model := game.region._landscape_root.get_node_or_null(site.id) as MeshInstance3D
		if not model or not model.is_visible_in_tree():
			push_error("Missing patrol scenery " + site.id)
			_failed = true
			continue
		var aim := model.position + model.basis.x * .6 + Vector3.UP * .15
		game.camera.position = aim + Vector3(-2.3, 4.8, 5.8)
		game.camera.look_at(aim)
		await get_tree().create_timer(.32).timeout
		await _window(site.id, 750)
	game.sky.show()
	game.hud.show()
	game.set_process(true)


func _bank_target(place: String, deep := false) -> Vector3:
	const Terrain := preload("res://homeland_terrain.gd")
	var center: Vector2 = game.region.prologues[place].center
	var aim := center + Vector2(8.9 if place == "rook" else -7.8, -6.2)
	if deep:
		aim.x -= 8.
	var best := INF
	var target := Vector3.INF
	for tile in game.region._landscape_root.get_children():
		if not tile is MeshInstance3D or not tile.is_visible_in_tree():
			continue
		if place == "rook":
			if not tile.material_override is ShaderMaterial or tile.material_override.shader != preload("res://caldera.gdshader"):
				continue
		elif tile.material_override != game.region.materials.Pool:
			continue
		var data: Array = tile.mesh.surface_get_arrays(0)
		var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
		if not data[Mesh.ARRAY_TEX_UV] is PackedVector2Array or not data[Mesh.ARRAY_INDEX] is PackedInt32Array:
			continue
		var shore: PackedVector2Array = data[Mesh.ARRAY_TEX_UV]
		var indices: PackedInt32Array = data[Mesh.ARRAY_INDEX]
		if deep:
			for index in indices:
				if shore[index].y > Terrain.LEVEL - .35:
					continue
				var point: Vector3 = tile.to_global(points[index])
				var distance := aim.distance_squared_to(Vector2(point.x, point.z))
				if distance < best:
					best = distance
					target = point
			continue
		for i in range(0, indices.size(), 3):
			for side in 3:
				var a := indices[i + side]
				var b := indices[i + (side + 1) % 3]
				if shore[a].y > Terrain.LEVEL or shore[b].y <= Terrain.LEVEL:
					continue
				var point: Vector3 = tile.to_global(points[a].lerp(points[b], inverse_lerp(shore[a].y, shore[b].y, Terrain.LEVEL)))
				var distance := aim.distance_squared_to(Vector2(point.x, point.z))
				if distance < best:
					best = distance
					target = point
	return target


# Hold the same view through two time overrides, then stress the regional
# weather at the lowest graphics setting. Do not submit preference changes.
func _exposure_study(place: String, snapshot: Dictionary) -> void:
	var graphics := preload("res://graphics_profile.gd")
	var original: Dictionary = game.shelf.settings.values.duplicate()
	var report: Dictionary = snapshot.sky.duplicate()
	report.place = place
	for mode in ["noon", "night", "weather"]:
		report.look = {"noon": "sun", "night": "moon", "weather": "auto"}[mode]
		if mode == "weather":
			var lean := original.duplicate()
			lean.graphics = graphics.Level.PERFORMANCE
			graphics.apply(game, lean)
			report.minute = 720
			report.weather = "Swell" if place == "fenn" else "Ash"
		game.climate.update(game.center, place, true, false, report)
		await get_tree().create_timer(.7).timeout
		print("GRADE ", place, " ", game.climate.daylight.key, " glow=", game.weather.sky.glow_enabled)
		await _window(place + "-" + mode, 1200)
	graphics.apply(game, original)
	game.climate.update(game.center, place, true, false, snapshot.sky)


# Inspect the nearest actual bundle or vent without moving the world.
# The smoke direction is the mean lean of a sulfur plume, before gusts.
func _air_study(place: String, landmark: Vector3, report: Dictionary) -> void:
	var camera: Camera3D = game.camera
	var original := camera.transform
	var source := Vector3.INF
	var axis := Vector3(-.38, 1., -.12)
	if place == "fenn":
		for node in game.region.find_children("*", "MeshInstance3D", true, false):
			var material = node.material_override
			if material is ShaderMaterial and material.shader == preload("res://reef_light.gdshader"):
				if node.global_position.distance_to(landmark) < source.distance_to(landmark):
					source = node.global_position
	else:
		axis = Vector3(.46, 3.2, 0.)
		var vents := game.region.find_child("Fumaroles", true, false) as MultiMeshInstance3D
		if vents and vents.visible:
			for i in range(0, vents.multimesh.instance_count, 2):
				if vents.multimesh.get_instance_custom_data(i).b > .5:
					continue
				var pos := vents.to_global(vents.multimesh.get_instance_transform(i).origin)
				if pos.distance_to(landmark) < source.distance_to(landmark):
					source = pos
		source += axis * .5
	if not source.is_finite():
		_failed = true
		push_error("Missing scattering source in " + place)
		return
	print("PROFILE air ", place, " ", source)
	for view in ["axis", "side"]:
		var direction := axis if view == "axis" else Vector3(.65, .48, 1.)
		camera.position = source + direction.normalized() * 9.
		camera.look_at(source)
		await get_tree().create_timer(.32).timeout
		await _window(place + "-" + view, 950)
	# With both studies enabled, hold the side view across noon, night
	# and the performance preset. This exposes the distant seabed.
	if report:
		await _exposure_study(place, report)
	camera.transform = original


# Revisit the same focal point from both edges of the former light plane,
# from behind and from above. Keep range and focus haze fixed throughout.
# Inspect a two-metre patch in the actual opening square. A fixed world
# position makes it possible to compare the same patch across re-bakes.
func _sediment_study(place: String, landmark: Vector3) -> void:
	var camera: Camera3D = game.camera
	var original := camera.transform
	var at := landmark + (Vector3(-1.65, 0., 2.25) if place == "fenn" else Vector3(-4.6, 0., -2.9))
	camera.position = at + Vector3(.32, 2.27, 1.22)
	camera.look_at(at)
	await get_tree().create_timer(.32).timeout
	await _window(place + "-deposit", 800)
	camera.transform = original


func _nearest_instance(kind: String, landmark: Vector3) -> Transform3D:
	var nearest := INF
	var found := Transform3D(Basis.IDENTITY, Vector3.INF)
	for node in game.region._landscape_root.get_children():
		if not node is MultiMeshInstance3D or node.multimesh.mesh != game.region.library.get(kind):
			continue
		for i in node.multimesh.instance_count:
			var pose: Transform3D = node.global_transform * node.multimesh.get_instance_transform(i)
			var distance := pose.origin.distance_squared_to(landmark)
			if distance < nearest:
				nearest = distance
				found = pose
	return found


func _doorway_study(label: String, building: Transform3D) -> void:
	var actor: Node3D = game.actors[game.state.party[int(game.state.leader)].id]
	var saved := actor.global_transform
	var rig = game.region.bridge_lights
	var processing := actor.is_processing()
	actor.set_process(false)
	actor.global_position = building * Vector3(.38, .02, 3.52)
	actor.rotation.y = building.basis.get_euler().y + 2.58
	var camera: Camera3D = game.camera
	var focus := actor.global_position + Vector3.UP * 1.02
	camera.position = focus + building.basis.orthonormalized() * Vector3(2.85, .53, .94)
	_focus_study(focus)
	var view := _benchmark_camera()
	for stage in ["unlit", "lit"]:
		rig.follow(actor.global_position, stage == "unlit", .3)
		await get_tree().create_timer(.35).timeout
		await _window(label + "-" + stage, 950, view)
	actor.global_transform = saved
	actor.set_process(processing)
	rig.follow(actor.global_position, false, .3)


func _roof_study(place: String, landmark: Vector3, doorways: bool, crowns: bool) -> void:
	var camera: Camera3D = game.camera
	var original := camera.transform
	var angles := ["entry", "roof", "threshold"]
	if crowns:
		angles.append("crown")
	for kind in (["Glasshouse", "Dispensary"] if place == "fenn" else ["Kiln"]):
		var building := _nearest_instance(kind, landmark)
		if not building.is_finite():
			push_error("Missing " + kind)
			_failed = true
			return
		var clinic: bool = kind == "Dispensary"
		for angle in angles:
			var high: bool = angle == "roof"
			var target := Vector3(0., 4.65 if clinic else 3.55, 0.) if high else Vector3(.3, 1.72, 1.3)
			var view := Vector3(3.4, 2.95, 4.7) if high else Vector3(2.7, .58, 5.2)
			if angle == "threshold":
				target = Vector3(0., .54, 2.65)
				view = Vector3(-1.4, 2.7, 4.65)
			elif angle == "crown":
				target = Vector3.UP * (4.23 if clinic else 3.52)
				view = Vector3(6.9, 4.1, 9.54) if clinic else Vector3(5.35, 3.65, 7.4)
			camera.position = building * (target + view)
			_focus_study(building * target)
			await get_tree().create_timer(.35).timeout
			await _window(place + "-" + kind.to_lower() + "-" + angle, 900, _benchmark_camera())
		if doorways:
			await _doorway_study(place + "-" + kind.to_lower(), building)
	camera.transform = original


func _geology_study(place: String, kind: String, landmark: Vector3, sweep: bool, bounce: bool) -> void:
	var rock := _nearest_instance(kind, landmark).origin
	if not rock.is_finite():
		push_error("Missing formation " + kind)
		_failed = true
		return
	var camera: Camera3D = game.camera
	var original := camera.transform
	var focus := rock + Vector3.UP * 0.85
	var approach := (landmark - rock).slide(Vector3.UP).normalized()
	if kind == "Atoll":
		approach = -approach
	camera.position = focus + approach * 4.6 + Vector3.UP * 2.8
	_focus_study(focus)
	await get_tree().create_timer(.35).timeout
	await _window(place + "-" + kind.to_lower(), 1200, _benchmark_camera())
	if bounce and kind == "Basalt":
		await _lava_study()
	if _coast_motion:
		await _coast_arc(camera, focus, place, kind == "Caldera")
	if sweep and kind == "Atoll":
		await _reef_sweep(camera, focus)
	camera.transform = original


func _record_coast_frame(label: String, frame: int) -> void:
	var result := ERR_BUSY
	if not _sampling and not _timed_viewport.is_valid():
		result = _coast_recording.capture(label, frame, get_viewport().get_texture().get_image())
	if result != OK:
		push_error("Cannot record %s frame %d: %s" % [label, frame, error_string(result)])
		_failed = true
		_coast_recording = null


func _coast_arc(camera: Camera3D, focus: Vector3, place: String, vent: bool) -> void:
	var original := camera.transform
	if place == "fenn":
		var closest := INF
		for node in game.region._landscape_root.get_children():
			if not node is MultiMeshInstance3D or not node.material_override is ShaderMaterial or node.material_override.shader != preload("res://ribbon_kelp.gdshader"):
				continue
			for i in node.multimesh.instance_count:
				var tuft: Transform3D = node.global_transform * node.multimesh.get_instance_transform(i)
				if tuft.basis.x.length() < .8:
					continue
				var center := tuft.origin + Vector3.UP * .76
				var distance := camera.global_position.distance_to(center)
				if distance < closest and not camera.is_position_behind(center):
					closest = distance
					focus = center
		if closest == INF:
			push_error("Missing ribbon kelp")
			_failed = true
			return
	var arm := (camera.global_position - focus).slide(Vector3.UP).normalized()
	if place == "fenn":
		arm = -arm
	var label := place + ("-vent" if vent else "-coast")
	var poses: Array[Dictionary] = []
	for frame in 145:
		var t := frame / 144.
		var yaw := lerpf(-.6, .6, t)
		var distance := (3.8 if place == "fenn" else 5.3) - 1.2 * sin(t * PI)
		var elevation := .54
		if vent:
			distance = 5.3 - 2.9 * sin(t * PI)
			elevation += .97 * sin(t * PI)
		camera.global_position = focus + distance * (arm.rotated(Vector3.UP, yaw) + Vector3.UP * elevation)
		_focus_study(focus)
		await RenderingServer.frame_post_draw
		poses.append({"camera": _benchmark_camera(), "hud": game.hud.visible})
		if _coast_recording:
			_record_coast_frame(label, frame)
			if OS.has_feature("web") and _coast_recording:
				await _wait_for_capture("%s-%03d.jpg" % [label, frame])
				if _failed:
					return
		if game.hud.visible or game.sky.visible:
			_failed = true
		if frame % 18 == 0:
			var key := "%s%02d" % [label, frame / 18]
			_capture_motion(key, {
				"frame": frame, "yaw": yaw, "radius": distance, "elevation": elevation,
				"camera": _benchmark_camera(), "hud": game.hud.visible,
			})
			if OS.has_feature("web"):
				await _wait_for_capture(key)
	for i in poses.size():
		print("PROFILE path ", label, " ", i, " ", JSON.stringify(poses[i]))
	if OS.has_feature("web"):
		await get_tree().create_timer(.6).timeout
	camera.transform = original


func _lava_study() -> void:
	var material: ShaderMaterial = game.region.materials.HotBasalt
	var batches := 0
	for node in game.region._landscape_root.get_children():
		if node is MultiMeshInstance3D and node.material_override == material and node.is_visible_in_tree():
			batches += node.multimesh.instance_count
	if not batches or not material.get_shader_parameter("lava_bounce"):
		push_error("Expected lit basalt in Ashfall Orchard")
		_failed = true
		return
	print("PROFILE heated basalt instances ", batches)
	var browser = JavaScriptBridge.get_interface("window") if OS.has_feature("web") else null
	if browser and browser.lavaTimer:
		RenderingServer.frame_pre_draw.connect(_start_lava_frame)
		RenderingServer.frame_post_draw.connect(_end_lava_frame)
	elif not OS.has_feature("web"):
		_timed_viewport = get_viewport().get_viewport_rid()
		RenderingServer.viewport_set_measure_render_time(_timed_viewport, true)
	for i in 8:
		var lit := i in [1, 2, 4, 7]
		material.set_shader_parameter("lava_bounce", lit)
		await get_tree().create_timer(.45).timeout
		if browser and browser.lavaTimer:
			browser.lavaTimer.windowIndex = i
			browser.lavaTimer.lit = lit
		await _window("rook-heat%d" % i, 2000)
		if _timed_viewport.is_valid():
			var stats := _heat_stats(_gpu_times, _stamps.size(), lit)
			if not stats.has("median_ms"):
				push_warning("Insufficient GPU timestamps for rook-heat%d" % i)
			print("PROFILE gpu-heat", i, " ", JSON.stringify(stats))
	if _timed_viewport.is_valid():
		RenderingServer.viewport_set_measure_render_time(_timed_viewport, false)
		_timed_viewport = RID()
	material.set_shader_parameter("lava_bounce", true)
	if RenderingServer.frame_pre_draw.is_connected(_start_lava_frame):
		RenderingServer.frame_pre_draw.disconnect(_start_lava_frame)
		RenderingServer.frame_post_draw.disconnect(_end_lava_frame)


static func _heat_stats(samples: Array[float], frames: int, lit: bool) -> Dictionary:
	var n := samples.size()
	var stats := {"lit": lit, "samples": n, "frames": frames}
	if n >= 10 and n >= frames * .9:
		samples.sort()
		stats.median_ms = (samples[(n - 1) >> 1] + samples[n >> 1]) * .5
		stats.p95_ms = samples[ceili(n * .95) - 1]
	return stats


func _start_lava_frame() -> void:
	if _sampling:
		JavaScriptBridge.get_interface("window").lavaTimer.begin()


func _end_lava_frame() -> void:
	if _sampling:
		JavaScriptBridge.get_interface("window").lavaTimer.end()


func _reef_sweep(camera: Camera3D, focus: Vector3) -> void:
	var nearest := INF
	var center := Vector3.ZERO
	for node in game.region._landscape_root.get_children():
		if not node is MultiMeshInstance3D or node.multimesh.mesh != game.region.library.get("Coral"):
			continue
		for i in node.multimesh.instance_count:
			var base: Vector3 = node.global_transform * node.multimesh.get_instance_transform(i).origin
			var point := base + Vector3.UP * 1.6
			var distance := camera.global_position.distance_to(point)
			if distance < nearest and not camera.is_position_behind(point):
				nearest = distance
				center = point
	if nearest == INF:
		push_error("Missing foreground coral")
		_failed = true
		return
	var arm := (camera.global_position - center).normalized()
	for frame in range(181):
		camera.global_position = center + arm * lerpf(3.5, 5., frame / 180.)
		_focus_study(focus)
		await RenderingServer.frame_post_draw
		if frame % 12 != 0:
			continue
		var label := "fenn-sweep%02d" % (frame / 12)
		_capture_motion(label, {"distance": camera.global_position.distance_to(center)})
	if OS.has_feature("web"):
		await get_tree().create_timer(.6).timeout


func _capture_motion(label: String, sample: Dictionary) -> void:
	print("PROFILE ", label, " ", JSON.stringify(sample))
	if not OS.has_feature("web"):
		_save_capture(label)


func _conversation_study(place: String) -> void:
	var residents = game.region.residents
	var hosts: Array = residents.locals.filter(func(a): return a.get("origin") == place and a.has("talk_site") and not a.has("guide"))
	if hosts.is_empty():
		_failed = true
		push_error("Missing speaker in " + place)
		return
	var host: Dictionary = hosts.front()
	var camera: Camera3D = game.camera
	var original := camera.transform
	var rig: Node3D = host.rig
	var eyes: MeshInstance3D = host.eyes
	rig.show()
	var ahead := rig.global_basis.z.normalized()
	var right := rig.global_basis.x.normalized()
	var visitor := rig.global_position + ahead * 2. + right * .69
	residents._ground(host, visitor)
	var center := eyes.to_global(eyes.get_aabb().get_center())
	host.speaking = true
	var blink_cycle: float = 4. + host.phase * .16
	var blink_start: float = 2. * blink_cycle - host.phase - .25
	for frame in range(-40, 81):
		var clock := 6. + frame / 60.
		host.listener = Vector3(visitor.x, center.y + (1.22 if frame >= 0 and frame < 40 else -.58), visitor.z)
		residents._glance(host, visitor, blink_start + frame / 60., 1. - exp(-5. / 60.))
		residents._receive(host, visitor, clock, 1. / 60.)
		if frame == -12:
			center = eyes.to_global(eyes.get_aabb().get_center())
			camera.position = center + ahead * 1.24 - right * .37
			camera.look_at(center - Vector3.UP * .08)
		await RenderingServer.frame_post_draw
		if frame >= 0 and frame % 10 == 0:
			var key := place + "-speaker%02d" % frame
			var shut := eyes.get_blend_shape_value(0)
			if not is_equal_approx(shut, 1. if frame == 20 else 0.):
				push_error("Unexpected eyelid position at " + key)
				_failed = true
			_capture_motion(key, {"frame": frame, "site": host.talk_site, "blink": shut})
			if OS.has_feature("web"):
				await _wait_for_capture(key)
	host.erase("listener")
	host.erase("speaking")
	if OS.has_feature("web"):
		await get_tree().create_timer(.6).timeout
	camera.transform = original


func _pivot_study(place: String, leader: Node3D, goblin_turn: bool, slow_goblin: bool) -> void:
	var camera: Camera3D = game.camera
	var original := camera.transform
	var actor := preload("res://field_actor.gd").new()
	game.add_child(actor)
	leader.hide()
	var point := leader.global_position
	var kind := "reef_mantis" if place == "fenn" else "kiln_newt"
	if goblin_turn:
		kind = "goblin"
	actor.spawn({"id": "pivot", "kind": kind, "x": point.x, "z": point.z}, true)
	actor.set_process(false)
	actor.position = point
	actor._stride.reset(point)
	actor.rotation.y = 0.
	actor.goal = point + Vector3.BACK.rotated(Vector3.UP, -3.) * .3
	camera.global_position = point + Vector3(1.65, 1.42, 2.35)
	camera.look_at(point + Vector3(0., .55, -.15))
	var samples := [0, 6, 12, 18, 24, 36, 60]
	if goblin_turn:
		actor.goal = point
		actor._process(1. / 60.)
		actor.facing_target = true
		actor.aim = point + Vector3.BACK.rotated(Vector3.UP, deg_to_rad(179. if place == "fenn" else -179.)) * 3.
		camera.global_position = point + Vector3(1.18, .73, 3.1)
		_focus_study(point + Vector3.UP * .79)
		samples = [0, 3, 9, 15, 21, 27, 60]
	var hz := 12 if slow_goblin else 60
	if slow_goblin:
		samples = [0, 1, 2, 3, 4, 5, 12]
	for tick in hz + 1:
		if tick > 0:
			actor._process(1. / hz)
		if tick in samples:
			await RenderingServer.frame_post_draw
			var label := "%s-pivot%02d" % [place, tick]
			_capture_motion(label, {"heading": actor.rotation.y, "hz": hz})
			if OS.has_feature("web"):
				var browser = JavaScriptBridge.get_interface("window")
				var deadline := Time.get_ticks_msec() + 8000
				while browser.pivotCaptured != label:
					if Time.get_ticks_msec() >= deadline:
						push_error("Missing capture for " + label)
						_failed = true
						break
					await get_tree().process_frame
	actor.free()
	leader.show()
	camera.transform = original


func _school_shadows(view: Array) -> void:
	var schools: Dictionary[MultiMeshInstance3D, ShaderMaterial] = {}
	for node in game.region.find_children("*", "MultiMeshInstance3D", true, false):
		var paint = node.material_override
		if paint is ShaderMaterial and paint.shader == preload("res://reef_current.gdshader"):
			schools[node] = paint
	if schools.is_empty() or not game.weather.sun.shadow_enabled:
		push_error("Missing schools or directional shadows")
		_failed = true
		return
	var frozen := Shader.new()
	frozen.code = preload("res://reef_current.gdshader").code.replace("TIME", "6.0")
	var paused: Dictionary[ShaderMaterial, ShaderMaterial] = {}
	for school in schools:
		var original := schools[school]
		if not paused.has(original):
			var still: ShaderMaterial = original.duplicate()
			still.shader = frozen
			paused[original] = still
		school.material_override = paused[original]
	await get_tree().create_timer(.5).timeout
	var previous_scale := Engine.time_scale
	Engine.time_scale = 0.
	await _window("fenn-casting", 1500, view)
	for school in schools:
		school.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	await _window("fenn-unshadowed", 1500, view)
	Engine.time_scale = previous_scale
	for school in schools:
		school.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_ON
		school.material_override = schools[school]


func _lens_pass(landmark: Vector3) -> void:
	var school: MultiMeshInstance3D
	for node in game.region.find_children("*", "MultiMeshInstance3D", true, false):
		var material = node.material_override
		if material is ShaderMaterial and material.shader == preload("res://reef_current.gdshader"):
			school = node
			break
	if not school:
		push_error("Missing reef school")
		_failed = true
		return
	var camera: Camera3D = game.camera
	var original := camera.transform
	var specimen := MultiMeshInstance3D.new()
	specimen.multimesh = school.multimesh.duplicate()
	specimen.multimesh.visible_instance_count = 1
	specimen.multimesh.set_instance_transform(0, Transform3D.IDENTITY)
	specimen.multimesh.set_instance_custom_data(0, Color(0., 0., .5, .5))
	var paint: ShaderMaterial = school.material_override.duplicate()
	var frozen := Shader.new()
	frozen.code = paint.shader.code.replace("TIME", "0.")
	paint.shader = frozen
	specimen.material_override = paint
	game.add_child(specimen)
	var aim := landmark + Vector3(-3., 1.1, -3.)
	var phase := .15 - .11 * sin(2.1)
	var bob := .21 * cos(phase * 2. - .71 + .85) + .14 * sin(phase)
	var orbit := Vector3(2.71 * cos(phase), bob, 1.38 * sin(phase))
	specimen.global_position = aim + Vector3(3., .08, 0.) - orbit
	var gaps := [2.4, 1.9, 1.6, 1.3, 1., .7, .4]
	for i in gaps.size():
		camera.global_position = aim + Vector3(3. + gaps[i], 1.52, 0.)
		camera.look_at(aim)
		await RenderingServer.frame_post_draw
		var label := "fenn-lens%02d" % i
		_capture_motion(label, {"gap": gaps[i], "camera": _benchmark_camera(), "hud": game.hud.visible})
		if OS.has_feature("web"):
			await _wait_for_capture(label)
	specimen.free()
	camera.transform = original


func _roost_study() -> void:
	var wildlife = game.region.residents._wildlife
	var flock := {}
	for group in wildlife._flocks:
		if group.origin == "alden":
			flock = group
			break
	if flock.is_empty():
		push_error("Missing Alden swifts")
		_failed = true
		return
	game.set_process(false)
	game.hud.hide()
	game.sky.hide()
	var bird: Node3D = flock.animals[0].body
	var camera: Camera3D = game.camera
	var center: Vector3 = flock.root.global_position
	camera.fov = 17.
	for departing in [false, true]:
		var start: float = (1.16 if departing else .84) - flock.seed
		var action := "takeoff" if departing else "landing"
		var point := center if departing else center + Vector3.RIGHT * 5.
		flock.lift = -1. if departing else 0.
		for tick in 44:
			camera.global_position = center + Vector3.UP * 12.
			wildlife.follow(point, start + tick / 60., {"weather": "Rain"}, 0. if tick == 0 else 1. / 60.)
			var crossing := 12 if departing else 31
			if tick % 6 != 0 and abs(tick - crossing) > 1 and tick != 43:
				continue
			camera.global_position = bird.global_position + Vector3(.3, 3.6, 1.2)
			_focus_study(bird.global_position)
			await RenderingServer.frame_post_draw
			var label := "alden-%s%02d" % [action, tick]
			_capture_motion(label, {"tick": tick, "yaw": bird.rotation.y, "lift": flock.lift})
			await _wait_for_capture(label)


func _flight_study(place: String, landmark: Vector3, shoal := false) -> void:
	var camera: Camera3D = game.camera
	var original := camera.transform
	var center := Vector3.INF
	var wildlife = game.region.residents._wildlife
	var subject: Node3D
	var start := 0.
	var reef := place == "fenn" and not shoal
	if reef:
		for node in game.region.find_children("*", "MultiMeshInstance3D", true, false):
			var material = node.material_override
			if material is ShaderMaterial and material.shader == preload("res://reef_current.gdshader"):
				if node.global_position.distance_squared_to(landmark) < center.distance_squared_to(landmark):
					center = node.global_position
	else:
		for group in wildlife._flocks:
			if group.origin == place:
				center = group.root.global_position
				if group.bird or shoal:
					subject = group.animals[0].body
					start = -.35 - group.seed
	if not center.is_finite():
		push_error("Missing wildlife in " + place)
		_failed = true
		return
	camera.global_position = center + (Vector3(0., 1.2, 7.4) if reef else Vector3(2.8, 1.1, 1.9))
	camera.look_at(center - Vector3.UP * (.0 if reef else .24))
	for frame in 121:
		if not reef:
			wildlife.follow(center + Vector3.RIGHT * 5., start + frame / 60., {"watch": 1})
		if subject:
			var offset := Vector3(.15, .18, 1.42) if shoal else Vector3(1.7, .32, -1.22)
			camera.global_position = subject.global_position + offset
			camera.look_at(subject.global_position)
		await RenderingServer.frame_post_draw
		if frame % 20 == 0:
			var sample := {"frame": frame}
			if subject:
				sample.bank = rad_to_deg(subject.rotation.z)
				sample.pitch = rad_to_deg(subject.rotation.x)
			_capture_motion("%s-%s%02d" % [place, "shoal" if shoal else "flight", frame / 20], sample)
	await get_tree().create_timer(.5).timeout
	camera.transform = original


func _shell_study() -> void:
	var camera: Camera3D = game.camera
	var original := camera.global_transform
	for room in game.region.prologues.fenn.rooms:
		if room.key != "cut_0_1":
			continue
		var p: Vector2 = room.rect.get_center()
		var bend := Vector3(p.x, 0., p.y)
		bend.y = game.region.footing.grade(bend).height(p)
		camera.position = bend + original.basis.z * 7.8
		camera.look_at(bend)
		await get_tree().create_timer(.35).timeout
		await _window("fenn-bend", 950, _benchmark_camera())
		camera.global_transform = original
		return
	_failed = true
	push_error("Missing Glasshouse bend")


func _ash_study() -> void:
	var origin := game.camera.global_transform as Transform3D
	var hero: Node3D = game.actors[game.state.party[int(game.state.leader)].id]
	var bend := hero.global_position - origin.basis.x * 4.8
	game.camera.position = bend + origin.basis.z * 6.8
	game.camera.look_at(bend)
	await get_tree().create_timer(.35).timeout
	var view := _benchmark_camera()
	await _window("rook-bend", 950, view)
	for step in [2, 3]:
		game.region.set_orchard_chapter(step)
		await _window("rook-coals%d" % step, 950, view)
	game.region.set_orchard_chapter(int(game.state.get("origin_step", 0)))
	var grove: Vector2 = game.region.prologues.rook.center
	var graft := Vector3(grove.x - 3.94, 1.35, grove.y - 8.43)
	game.camera.position = graft + Vector3(1.26, 1.15, 5.42)
	game.camera.look_at(graft)
	await get_tree().create_timer(.35).timeout
	await _window("rook-graft", 950, _benchmark_camera())
	var jar := Vector3.ZERO
	var den := Vector3.ZERO
	for site in game.region.prologues.rook.evidence:
		if site.id == "origin_rook_0":
			jar = Vector3(site.x, 0., site.z)
		elif site.id == "origin_rook_1":
			den = Vector3(site.x, 0., site.z)
	for i in 3:
		var target: Vector3 = [jar + Vector3(-1., 0., 1.1), Vector3(den.x, 0., lerpf(jar.z, den.z, .45)), den - Vector3.BACK * 3.][i]
		game.camera.position = target + (Vector3(1.9, 6.5, -3.4) if i == 0 else Vector3(-.48, 3.4, -3.35))
		game.camera.look_at(target)
		await get_tree().create_timer(.35).timeout
		await _window("rook-prints%d" % i, 850)
	game.camera.global_transform = origin


func _kiln_sill_study() -> void:
	var camera: Camera3D = game.camera
	var original := camera.global_transform
	var rooms: Array = game.region.prologues.rook.rooms
	var court: Vector2
	for room in rooms:
		if room.key == "room_2":
			court = room.rect.get_center()
	for room in rooms:
		var lane: Rect2 = room.rect
		if not room.key.begins_with("path_") or not lane.grow(.01).has_point(court):
			continue
		var center := lane.get_center()
		var along := court.direction_to(center)
		var sections := ceili((maxf(lane.size.x, lane.size.y) - 14.) / 3.)
		var joint := center - along * (sections * 1.5 + .2)
		var at := Vector3(joint.x, 0., joint.y)
		at.y = game.region.footing.height(at)
		var axis := Vector3(along.x, 0., along.y)
		camera.position = at - axis * 3.7 + Vector3.UP * 3.9 + axis.cross(Vector3.UP) * .7
		camera.look_at(at)
		await get_tree().create_timer(.35).timeout
		await _window("rook-sill", 900)
		camera.global_transform = original
		return
	_failed = true
	push_error("Missing kiln crossing")


func _square_routes(routes: Dictionary) -> void:
	if routes.size() != 15:
		push_error("Expected 15 market routes")
		_failed = true
		return
	var baseline: Dictionary = game.state.duplicate(true)
	var travelers := []
	for id in ["alden", "kest", "fenn"]:
		var actor := preload("res://field_actor.gd").new()
		game.add_child(actor)
		actor.set_process(false)
		actor.ground = game.region.footing
		actor.spawn({"id": str(travelers.size()), "hero_id": id, "x": 0., "z": 0.}, false)
		actor.bones.footing = actor.shoe
		for row in baseline.roster:
			if row.id == id:
				actor.attire.refresh([], row.role, row.title, row)
		travelers.append(actor)
	for place in routes:
		var path: Array = routes[place].wedge
		if path.size() != 149:
			push_error("Expected a round trip through " + place)
			_failed = true
			return
		var packet := baseline.duplicate(true)
		var chapter := {"id": "", "name": ""}
		for zone in game.world.origins:
			if zone.id == place:
				chapter = zone
		_stage_region(packet, chapter)
		packet.erase("contract_id")
		packet.sky.place = place
		packet.sky.look = "sun"
		packet.sky.minute = 720
		packet.sky.weather = "Fair"
		var anchor := Vector2(path[0][0].x, path[0][0].z)
		for member in packet.party:
			member.x = anchor.x
			member.z = anchor.y
		game.set_process(true)
		game.receive(packet)
		var deadline := Time.get_ticks_msec() + 30000
		while game.landscapes.pending or Vector2(game.center.x, game.center.z).distance_to(anchor) > .3:
			if Time.get_ticks_msec() > deadline:
				push_error("Missing market " + place)
				_failed = true
				return
			await get_tree().process_frame
		await get_tree().create_timer(.3).timeout
		game.set_process(false)
		game.curtain.hide()
		game.hud.hide()
		game.sky.hide()
		for actor in game.actors.values():
			if not actor.hostile:
				actor.hide()
		var residents = game.region.residents if chapter.id or place == "vale" else game.wilderness.residents
		var workers: Array = residents.locals.filter(func(a): return a.get("square") == place)
		if workers.size() != 2:
			push_error("Missing workers in " + place)
			_failed = true
			continue
		await _market_crossing(place, residents, workers, travelers, path)
		await _market_stand(place, travelers)
	for actor in travelers:
		actor.free()


func _market_stand(place: String, travelers: Array) -> void:
	var id := "origin_" + place + "_9"
	var site: Dictionary = game.sites.get(id, {})
	if not site.has("solid"):
		return
	var block: Dictionary = site.solid
	var size := Vector2(block.w, block.d)
	var footprint := Rect2(Vector2(block.x, block.z) - size * .5, size)
	var bounds: AABB = game.region.story_bounds.get(id, AABB())
	var art := Rect2(Vector2(bounds.position.x, bounds.position.z), Vector2(bounds.size.x, bounds.size.z))
	if not art.has_area() or not footprint.encloses(art):
		print("Outside stand footprint ", place, " ", art, " ", footprint)
		_failed = true
	var focus := bounds.get_center()
	var side := signf(site.z - block.z)
	for actor in travelers:
		actor.hide()
	var leader = travelers.front()
	leader.update({"x": site.x, "z": site.z + side * .32, "hp": 1}, true, 0., null)
	leader.rotation.y = PI if side > 0. else 0.
	leader._process(1. / 60.)
	game.camera.global_position = focus + Vector3(3.6, 3.5, side * 5.2)
	_focus_study(focus)
	await RenderingServer.frame_post_draw
	_save_capture(place + "-stand")
	if game.region.renewal:
		game.region.restore_site(3, 1)
		await get_tree().create_timer(.95).timeout
		var position: Vector3 = game.region.renewal.position
		if Vector2(position.x - focus.x, position.z - focus.z).length() > .02:
			print("Misaligned restored stand ", place, " ", position, " ", focus)
			_failed = true
		await RenderingServer.frame_post_draw
		_save_capture(place + "-restored")


func _market_crossing(place: String, residents, workers: Array, travelers: Array, path: Array) -> void:
	var center: Vector3 = (workers[0].home + workers[1].home) * .5
	if residents.elevation.is_valid():
		center.y = residents.elevation.call(center)
	var focus := center + Vector3(.15, .87, .48)
	game.camera.global_position = focus + Vector3(0., 4.75, 6.25)
	_focus_study(focus)
	var nearest := INF
	var gap := INF
	var report := {"watch": 1, "place": place}
	const DT := 1. / 60.
	for actor in travelers:
		actor.hide()
	for tick in range(-30, path.size() * 3):
		var visitors: Array[Rect2] = []
		for index in travelers.size():
			var actor = travelers[index]
			if tick % 6 == 0:
				var sample: Dictionary = path[maxi(0, tick / 3)][index]
				actor.update({"x": sample.x, "z": sample.z, "hp": 1}, index == 0, 0., null)
			actor._process(DT)
			visitors.append(residents.visitor_bounds(actor.position))
			for other in index:
				gap = minf(gap, actor.position.distance_to(travelers[other].position))
		var leader: Vector3 = travelers[0].position
		residents.visitor_face = travelers[0].bones.face_position()
		for worker in workers:
			worker.rig.show()
			var t := 60. + tick * DT
			residents._glance(worker, leader, t, .08)
			residents._resume_head(worker)
			residents._work_shift(worker, leader, t, DT, report, visitors)
			residents._ground(worker, leader)
			for i in [1, 2]:
				nearest = minf(nearest, worker.rig.position.distance_to(travelers[i].position))
		if tick in [210, 432]:
			for actor in travelers:
				if actor.position.distance_to(actor.goal) > .03 or actor.motion > .05:
					print("Unsettled ", place, " ", tick, " ", actor.position, " ", actor.goal, " ", actor.motion)
					_failed = true
		if tick in [0, 42, 63, 144, 252, 285, 370]:
			await RenderingServer.frame_post_draw
			_save_capture("%s-%03d" % [place, tick])
	print("MARKET ", place, " worker ", nearest, " party ", gap)
	if nearest < .82 or gap < .7:
		_failed = true


func _square_study(place: String, shift: bool) -> void:
	var residents = game.region.residents
	var pair: Array = residents.locals.filter(func(a): return a.get("square") == place)
	if pair.size() != 2 or not pair[0].has("custom"):
		_failed = true
		push_error("Missing workers in " + place)
		return
	var camera: Camera3D = game.camera
	var original := camera.transform
	var focus: Vector3 = (pair[0].home + pair[1].home) * .5 + Vector3.UP
	camera.position = focus + Vector3(.3, .42, 3.75)
	camera.look_at(focus)
	var original_face: Vector3 = residents.visitor_face
	var visitor := focus + Vector3.BACK * 5. - Vector3.UP
	var report := {"watch": pair[0].custom.watch, "openings": [place], "place": place}
	if shift:
		report.openings = []
		for watch in pair[0].watchlist.hours.size():
			if pair[0].watchlist.hours[watch].act == "measure":
				report.watch = watch
				break
	var crossing := focus + Vector3(-4.5, -1., -.55)
	residents._person(place, crossing, 2, "Courier")
	var courier: Dictionary = residents.locals.back()
	courier.stride = 0.
	courier.rig.rotation.y = PI * .5
	for frame in range(-60, 241):
		var clock := (frame / 60. - absf(pair[0].home.z) * .17 / 1.54)
		if shift and frame == 64:
			report.watch = (int(report.watch) + 1) % pair[0].watchlist.hours.size()
		if frame == 72:
			visitor = focus + Vector3.BACK * 1.2 - Vector3.UP
		residents.visitor_face = visitor + Vector3.UP * (2.67 if place == "fenn" else 1.35)
		var target := crossing + Vector3.RIGHT * (frame + 60) / 30.
		residents._pursue(courier, {}, target, visitor, clock, 1. / 60., true)
		residents._ground(courier, visitor)
		var visitors: Array[Rect2] = []
		var crowd: Array[Rect2] = residents._square_visitors(visitors, visitor)
		for worker in pair:
			worker.rig.show()
			residents._resume_head(worker)
			residents._glance(worker, visitor, clock, .1)
			residents._work_shift(worker, visitor, clock, 1. / 60., report, crowd)
			residents._ground(worker, visitor)
		if frame < 0:
			continue
		await RenderingServer.frame_post_draw
		if frame % 16 == 0:
			var label := "%s-square%02d" % [place, frame / 16]
			_capture_motion(label, {"frame": frame, "act": pair[0].work_act, "pause": pair[0].work_pause})
	residents.visitor_face = original_face
	residents.locals.pop_back()
	courier.rig.free()
	if OS.has_feature("web"):
		await get_tree().create_timer(.6).timeout
	camera.transform = original


func _orbit_study(place: String) -> void:
	var camera: Camera3D = game.camera
	var original := camera.transform
	var focus: Vector3 = game.center + Vector3(0, .52, -.45)
	var arm := original.origin - focus
	for yaw in [-80, 120, 180, 0]:
		var offset := arm.rotated(Vector3.UP, deg_to_rad(yaw))
		if yaw == 0:
			offset = Vector3(.38, 1, .15).normalized() * arm.length()
		camera.position = focus + offset
		camera.look_at(focus)
		await get_tree().create_timer(.3).timeout
		await _window(place + "-orbit" + str(yaw), 800)
	camera.transform = original


# Estimate contribution by toggling geometry after each timed sample.
# Draw calls include depth and shadow passes. Batching and particle variance
# mean that a difference is a diagnostic estimate, not an additive budget.
func _groups(place: String) -> void:
	var paused := get_tree().paused
	get_tree().paused = true
	var groups := {}
	for node: GeometryInstance3D in game.find_children("*", "GeometryInstance3D", true, false):
		if node.is_visible_in_tree() and node.layers:
			var label := _category(node)
			if not groups.has(label):
				groups[label] = {}
			groups[label][node] = node.layers
	var scene := await _counts()
	for label in groups:
		var masks: Dictionary = groups[label]
		for node in masks:
			if is_instance_valid(node):
				node.layers = 0
		var delta := scene - await _counts()
		for node in masks:
			if is_instance_valid(node):
				node.layers = masks[node]
		print("PROFILE group ", place, " ", label, " calls ", delta.x, " primitives ", delta.y)
	get_tree().paused = paused


func _category(node: GeometryInstance3D) -> String:
	var parent: Node = node
	while parent != game:
		if parent.get_script() == preload("res://field_actor.gd"):
			return "enemies" if parent.get("hostile") else "party"
		if parent == game.region.residents:
			return "residents"
		if parent == game.mill:
			return "mill"
		if parent == game.weather:
			return "atmosphere"
		parent = parent.get_parent()
	return "instanced" if node is MultiMeshInstance3D else "other"


func _counts() -> Vector2i:
	# Allow queued draw lists to drain before reading the counters.
	for frame in 4:
		await RenderingServer.frame_post_draw
	return Vector2i(
		Performance.get_monitor(Performance.RENDER_TOTAL_DRAW_CALLS_IN_FRAME),
		Performance.get_monitor(Performance.RENDER_TOTAL_PRIMITIVES_IN_FRAME)
	)


## Opt in with FIELD_PROFILE=1 FIELD_TRAVEL_LAPS=8 scripts/expedition.command mac
## Web profile exports default to eight laps. Use ?travel=1&laps=20 for more.
## Use the same live actors and terrain renderer. No campaign or server travel.
## The snapshot source is disconnected before entering this loop.
func _travel(laps: int) -> void:
	var baseline: Dictionary = game.state.duplicate(true)
	var failed := false
	var checkpoint := false
	var recording := false
	var browser
	if OS.has_feature("web"):
		browser = JavaScriptBridge.get_interface("window")
		checkpoint = "checkpoint=1" in str(browser.location.search).trim_prefix("?").split("&")
		recording = "recordAudio=1" in str(browser.location.search).trim_prefix("?").split("&")
	if recording:
		var ready_by := Time.get_ticks_msec() + 30000
		while not browser.travelAudioReady:
			if Time.get_ticks_msec() > ready_by:
				push_error("Travel recorder did not start")
				print("PROFILE incomplete")
				return
			await get_tree().process_frame
	for lap in laps:
		for zone in game.world.origins:
			var start := Time.get_ticks_msec()
			var packet := baseline.duplicate(true)
			_stage_region(packet, zone)
			packet.sky.look = ""
			for actor in packet.party:
				actor.x = zone.x + 1.2 * int(actor.id)
				actor.z = zone.z
			if recording:
				browser.recordArrival(zone.id)
			game.receive(packet)
			# Web can fetch both the homeland and its resident rig. Do not
			# time the first loading overlay as the destination frame.
			while game.region._active_land != zone.id and Time.get_ticks_msec() - start < 60000:
				await get_tree().process_frame
			game.link.set_process(false)
			game.curtain.hide()
			await RenderingServer.frame_post_draw
			var first := Time.get_ticks_msec() - start
			for frame in 11:
				await RenderingServer.frame_post_draw
			if recording:
				var until := Time.get_ticks_msec() + 17000
				var next_observation := Time.get_ticks_msec()
				while Time.get_ticks_msec() < until:
					if Time.get_ticks_msec() >= next_observation:
						game.feedback.observe(packet, game.climate.active, game.weather.current)
						next_observation = Time.get_ticks_msec() + 250
					await get_tree().process_frame
				var score = game.feedback.score
				browser.recordDeparture(game.climate.active, score.PARTS[score.LEADS[score.movement]], score.pack == null)
			if game.region._active_land != zone.id:
				push_error("Missed destination " + zone.id)
				failed = true
			var resident := 0
			var distant := 0
			var here: Vector3 = game.point(packet.party[int(packet.leader)])
			for actor in game.actors.values():
				if actor.hostile:
					resident += 1
					var flat := Vector3(actor.goal.x, 0., actor.goal.z)
					if flat.distance_to(here) > game.RELEASE_RADIUS + .01:
						distant += 1
			if distant:
				push_error("Stale enemies in " + zone.id)
				failed = true
			print(
				"TRAVEL ",
				JSON.stringify(
					{
						"lap": lap + 1,
						"id": zone.id,
						"first_ms": first,
						"resident_foes": resident,
						"distant_foes": distant,
						"objects": Performance.get_monitor(Performance.OBJECT_COUNT),
						"nodes": Performance.get_monitor(Performance.OBJECT_NODE_COUNT),
						"orphans": Performance.get_monitor(Performance.OBJECT_ORPHAN_NODE_COUNT),
						"resources": Performance.get_monitor(Performance.OBJECT_RESOURCE_COUNT),
						"static_bytes": Performance.get_monitor(Performance.MEMORY_STATIC),
						"gpu_bytes": Performance.get_monitor(Performance.RENDER_VIDEO_MEM_USED),
						"texture_bytes": Performance.get_monitor(Performance.RENDER_TEXTURE_MEM_USED),
						"buffer_bytes": Performance.get_monitor(Performance.RENDER_BUFFER_MEM_USED),
						"voices": game.feedback.voices
					}
				)
			)
			# A memory study stops at the same landmark until the browser
			# has collected and measured. Normal timing runs never pause.
			if checkpoint and zone.id == game.world.origins.back().id:
				var deadline := Time.get_ticks_msec() + 15000
				while browser.completedLap != lap + 1:
					if Time.get_ticks_msec() > deadline:
						push_error("Browser checkpoint timed out")
						failed = true
						break
					await get_tree().process_frame
	print("PROFILE incomplete" if failed else "PROFILE finished")
	if not OS.has_feature("web"):
		await game.shutdown(int(failed))

# Choose a real paired railing and frame the party leader beside one fitting.
# Only the disconnected rendering rehearsal uses this local snapshot.
func _at_rail(snapshot: Dictionary, wildlife: bool) -> void:
	var lights: MultiMesh = game.region._landscape_root.get_node("BridgeLights").multimesh
	var lead: Dictionary = snapshot.party[int(snapshot.leader)]
	var start := Vector3(lead.x, 0., lead.z)
	var nearest := INF
	var destination := start
	var span: String = preload("res://homeland_trades.gd").SPANS[snapshot.story.id]
	var deck: Mesh = game.region.library[span]
	var setback := float(deck.get_meta("rail_setback"))
	var width := (5.124 if span == "NacreSpan" else 5.668) + 2. * setback
	for i in lights.instance_count:
		var at := lights.get_instance_transform(i).origin
		for j in range(i + 1, lights.instance_count):
			var other := lights.get_instance_transform(j).origin
			var delta := other - at
			if absf(Vector2(delta.x, delta.z).length() - width) > .01:
				continue
			var d := start.distance_squared_to(at)
			if d < nearest:
				nearest = d
				destination = at.lerp(other, .5) if wildlife else at.move_toward(other, 1.12)
	if is_inf(nearest):
		_failed = true
		push_error("No paired bridge posts")
		return
	lead.x = destination.x
	lead.z = destination.z
	game.lens = .46 if wildlife else .43
	if wildlife:
		game.tilt = .39
	game.receive(snapshot)
	game.center = game.actors[lead.id].goal
	game.actors[lead.id].rotation.y = -.35
	print("PROFILE rail ", snapshot.story.id, " ", game.center)


# Place the actual regional rig in the same lighting as the hero test.
# Keep this isolated from selection, combat, drops and the server save.
func _wildlife(snapshot: Dictionary, footing := false, wings := false, lockjaw := false, archivist := false) -> Node3D:
	var lead: Dictionary = snapshot.party[int(snapshot.leader)]
	game.actors[lead.id].hide()
	var visitor := preload("res://field_actor.gd").new()
	game.add_child(visitor)
	visitor.ground = game.region.footing
	var model := "reef_mantis" if snapshot.story.id == "fenn" else "kiln_newt"
	if lockjaw:
		model = "lockjaw"
		visitor.spawn({"id": "visitor", "kind": "sun_lockjaw", "model": model, "x": lead.x, "z": lead.z}, true)
	elif wings:
		model = "bat"
		var tide: bool = snapshot.story.id == "fenn"
		visitor.spawn({
			"id": "brine_pack1" if tide else "rime_pack0", "kind": model, "variant": "regional",
			"livery": "428597" if tide else "7493bd", "x": lead.x, "z": lead.z
		}, true)
	elif footing:
		model = "archivist" if archivist else "wolf" if snapshot.story.id == "fenn" else "goblin"
		var center := Vector3(lead.x, 0., lead.z)
		var best := center
		var support := -1.
		for x in range(-8, 9):
			for z in range(-8, 9):
				var at := center + Vector3(x, 0., z) * .125
				var level: float = visitor.ground.sample(at) - .001 * at.distance_to(center)
				if level > support:
					best = at
					support = level
		visitor.spawn({"id": "visitor", "kind": model, "x": best.x, "z": best.z}, true)
		print("PROFILE deck ", model, " ", visitor.ground.sample(best))
	else:
		visitor.spawn({
			"id": "visitor", "kind": "slime", "model": model, "variant": "guardian",
			"x": lead.x, "z": lead.z
		}, true)
	visitor.rotation.y = -.89
	visitor.ring.hide()
	visitor.badge.hide()
	visitor.phase = 0.
	visitor._process(1. / 60.)
	visitor.set_process(false)
	print("PROFILE wildlife ", model, " ", visitor.position)
	return visitor


func _wing_probe(limb: MeshInstance3D, lateral: float) -> Vector3:
	var target := Vector3(.93 * lateral, .18, -.17)
	var vertices := limb.mesh.get_faces()
	var best := INF
	var face := -1
	for index in range(0, vertices.size(), 3):
		var center := (vertices[index] + vertices[index + 1] + vertices[index + 2]) / 3.
		var distance := center.distance_squared_to(target)
		if distance < best:
			face = index
			best = distance
	assert(face >= 0 and best < .01)
	var lag := float(limb.get_instance_shader_parameter(&"wing_lag"))
	var lift := clampf(limb.global_basis.x.normalized().y + lag, -1., 1.)
	var point := Vector3.ZERO
	for index in range(face, face + 3):
		var vertex := vertices[index]
		var wrist := Vector3(.39 * lateral, .35, vertex.z)
		var angle := -lift * maxf(0., absf(vertex.x) - .39) * 1.37
		point += wrist + (vertex - wrist).rotated(Vector3.BACK, angle)
	return limb.to_global(point / 3.)


func _wing_study(place: String, actor) -> void:
	var camera: Camera3D = game.camera
	var original := camera.transform
	var center: Vector3 = actor.position + Vector3.UP * 1.23
	camera.position = center + actor.basis * Vector3(-1.36 if place == "fenn" else 1.36, .72, 3.14)
	camera.look_at(center)
	var wing: Node3D = actor.rig.find_child("WingR", true, false)
	var low := INF
	var high := -INF
	for tick in 49:
		actor.phase = TAU * tick / (48. * 13.8)
		actor._creature.advance(actor, Vector3.ZERO, TAU / (48. * 13.8), 0., 0.)
		if tick % 4 != 0:
			continue
		await RenderingServer.frame_post_draw
		var key := "%s-flap%02d" % [place, tick / 4]
		var lift := wing.global_basis.x.normalized().y
		low = minf(low, lift)
		high = maxf(high, lift)
		var contacts := []
		for side in ["WingL", "WingR"]:
			var limb: MeshInstance3D = actor.body.get_node(side)
			var lateral := -1. if side == "WingL" else 1.
			var pixel := camera.unproject_position(_wing_probe(limb, lateral))
			var start := Time.get_ticks_usec()
			var found := preload("res://field_pick.gd").enemy(camera, [actor], pixel, 1., tick % 8 == 0)
			contacts.append([pixel.x, pixel.y, found, Time.get_ticks_usec() - start])
			if found != actor.actor_id:
				push_error("Missed " + side + " during " + key)
				_failed = true
		_capture_motion(key, {"id": actor.actor_id, "phase": actor.phase, "lift": lift, "lag": wing.get_meta(&"wing_lag"), "contacts": contacts})
		if OS.has_feature("web"):
			await _wait_for_capture(key)
	if low > -.4 or high < .4:
		push_error("Incomplete wingbeat for " + actor.actor_id)
		_failed = true
	camera.transform = original


func _guardian_contact(place: String, group: Node3D, mark: Vector3, newt: bool, lockjaw: bool) -> void:
	var target := preload("res://field_actor.gd").new()
	var keeper := preload("res://field_actor.gd").new()
	for model in [target, keeper]:
		group.add_child(model)
		model.ground = game.region.footing
		model.set_process(false)
		model.ring.hide()
		model.badge.hide()
	target.spawn({"id": "receiver", "hero_id": place, "x": mark.x, "z": mark.z}, false)
	if lockjaw:
		keeper.spawn({
			"id": "sun_lockjaw", "kind": "sun_lockjaw", "model": "lockjaw",
			"x": mark.x, "z": mark.z + 1.85
		}, true)
	elif place == "fenn":
		keeper.spawn({
			"id": "reef_mantis", "kind": "slime", "model": "reef_mantis", "variant": "hatchling",
			"x": mark.x, "z": mark.z + 1.42
		}, true)
	elif newt:
		keeper.spawn({
			"id": "bellows_newt", "kind": "slime", "model": "kiln_newt", "variant": "hunter",
			"x": mark.x, "z": mark.z + 1.42
		}, true)
	else:
		keeper.spawn({
			"id": "relay_keeper", "kind": "relay_keeper", "model": "tollkeeper",
			"x": mark.x, "z": mark.z + 1.55
		}, true)
	target.rotation.y = 0.
	keeper.rotation.y = -PI + 2.90
	target.phase = 0.
	keeper.phase = 0.
	target.facing_target = true
	target.aim = keeper.position
	for tick in 30:
		target._process(1. / 60.)
	await _guardian_stride(place, group, true, true, -1, false, false, false, target)


func _guardian_stride(
	place: String, group: Node3D, turning: bool, lunging: bool, model := -1,
	braking := false, slow_pivot := false, pursuit := false, target = null
) -> void:
	var actor = group.get_child(model)
	actor.show()
	for other in group.get_children():
		if other != actor and other != target:
			other.hide()
	var camera: Camera3D = game.camera
	var original := camera.transform
	var stride := .588 if actor.kind == "lockjaw" else .412
	var step := stride / (.57 * 100.)
	var center: Vector3 = actor.position + Vector3.UP * .57
	var side := 3.1 if actor.kind == "lockjaw" else -3.6
	if model == 0:
		center.y += .46 if actor.kind == "bat" else 1.03
		side = 3.1 if actor.kind == "bat" else 6.6
		if actor.kind == "boss":
			actor.rotation.y += PI
	elif actor.kind in actor.NATIVE_FAUNA:
		side = -4.7
	camera.position = center + actor.basis * Vector3(side, 2.6 if actor.kind == "boss" else .78, 1.18)
	var impact := {}
	if target:
		center = actor.position.lerp(target.position, .4) + Vector3.UP * 1.07
		camera.position = center + Vector3(4.7, 1.42, -1.06)
		var newt: bool = actor.kind == "kiln_newt"
		var mantis: bool = actor.kind == "reef_mantis"
		if newt or mantis:
			center.y -= .36
			camera.position = center + Vector3(3.65, .6, -.48)
		actor.melee_contact.connect(func(_edge):
			if actor.kind == "lockjaw":
				var jaw: Node3D = actor._creature._guardian._joints.Jaw
				var a := jaw.to_global(Vector3(0., .048, .236))
				var b := jaw.to_global(Vector3(0., .048, .804))
				var at := Vector2(target.global_position.x, target.global_position.z)
				impact.gap = at.distance_to(Geometry2D.get_closest_point_to_segment(at, Vector2(a.x, a.z), Vector2(b.x, b.z)))
				target.recoil = 1.
				return
			var edges: Array[MeshInstance3D] = []
			if mantis:
				edges.assign([actor._creature._native.joint.HammerL, actor._creature._native.joint.HammerR])
			else:
				edges.append(actor._creature._native.joint.Chin if newt else actor._creature._guardian._joints.ClawL)
			var gap := INF
			for edge in edges:
				for vertex in edge.mesh.get_faces():
					var delta: Vector3 = edge.to_global(vertex) - target.global_position
					delta.y -= clampf(delta.y, .12 if newt or mantis else .55, 1.35)
					gap = minf(gap, delta.length())
			impact.gap = gap
			target.recoil = 1.
		)
	camera.look_at(center)
	if braking and slow_pivot:
		actor.motion = 1.
		for i in 60:
			actor._creature.advance(actor, Vector3.BACK * actor._creature._native.span * 1.04 / 60., 1. / 60., 0., 0.)
	elif slow_pivot or pursuit:
		actor.motion = 0.
	elif braking:
		actor.motion = 1.
		actor._creature.advance(actor, Vector3.BACK * actor._creature._native.span * .04, .004, 0., 0.)
	elif turning:
		actor.facing_target = true
		actor.aim = actor.position + actor.basis * Vector3(signf(side) * 2., 0., -.7)
		if lunging:
			actor.gesture("hit")
			if target:
				actor.aim = target.position
				actor.strike_at(target.position, target)
			else:
				actor.strike_at(actor.position + actor.basis * Vector3(signf(side) * .6, 0., -1.85))
	elif not lunging:
		actor.motion = 1.
	else:
		actor.motion = 0.
		actor.gesture("hit")
	var frames := 170 if target or (actor.kind == "tollkeeper" and turning and lunging) else 100
	for tick in range(0 if turning or lunging else -300, frames):
		if pursuit:
			var dt := 1. / 120.
			var angle: float = actor.LUNGE_TURN_RATE[actor.kind] * dt if tick < 40 else 0.
			var delta := Vector3.ZERO if tick < 40 else Vector3.BACK * 1.65 * dt
			actor.phase += dt
			actor.rotation.y += angle
			actor.position += actor.basis * delta * actor._rest_scale.y
			if tick >= 40:
				actor.motion = lerpf(actor.motion, 1., 1. - exp(-dt * 17.))
			actor._creature.advance(actor, delta, dt, 0., 0., false, angle)
		elif braking and slow_pivot:
			var dt := .006
			var angle := .72 * dt if tick > 4 and tick < 60 else 0.
			actor.phase += dt
			actor.motion *= exp(-11. * dt)
			actor.rotation.y += angle
			if tick > 4:
				actor._creature.advance(actor, Vector3.ZERO, dt, 0., 0., false, angle)
		elif slow_pivot:
			actor.phase += .015
			actor.rotation.y += .35 * .015
			actor._creature.advance(actor, Vector3.ZERO, .015, 0., 0., false, .35 * .015)
		elif braking:
			actor.phase += .004
			actor.motion = exp(-11. * (tick + 1) * .004)
			actor._creature.advance(actor, Vector3.ZERO, .004, 0., 0.)
		elif turning or lunging:
			if target:
				target._process(.007)
			actor._process(.007)
		else:
			actor.phase += .005
			actor._creature.advance(actor, Vector3.BACK * step, .005, 0., 0.)
		if tick < 0 or tick % 5 != 4:
			continue
		await RenderingServer.frame_post_draw
		var key := "%s-stride%02d" % [place, tick / 5 + (20 if model == 0 else 0)]
		var phase: float = actor._creature._guardian._time if actor._creature._guardian else actor.phase
		var sample := {"kind": actor.kind, "phase": phase, "yaw": actor.rotation.y, "attack": actor.attack}
		if target:
			sample.target = target.kind
			sample.scale = actor._rest_scale.y
			var delta: Vector3 = actor.position - target.position
			sample.range_m = Vector2(delta.x, delta.z).length()
			if actor.kind == "kiln_newt":
				sample.jaw_rad = actor._creature._native.joint.Chin.rotation.x
			if impact.has("gap") and not impact.has("frame"):
				impact.frame = key
				sample.contact_gap_m = impact.gap
		_capture_motion(key, sample)
		await _wait_for_capture(key)
	var tolerance := .025 if actor.kind == "lockjaw" else (.12 if actor.kind == "reef_mantis" else .18)
	if target and (not impact.has("frame") or impact.gap > tolerance):
		push_error("%s missed %s during the contact study" % [actor.kind, place])
		_failed = true
	camera.transform = original


func _pack(snapshot: Dictionary) -> Node3D:
	var lead: Dictionary = snapshot.party[int(snapshot.leader)]
	game.actors[lead.id].hide()
	game.lens = .66
	game.orbit = .36
	game.tilt = .29
	var group := Node3D.new()
	game.add_child(group)
	var models := (
		["bat", "archivist", "wolf", "lockjaw"] if snapshot.story.id == "fenn"
		else ["boss", "slime", "goblin", "tollkeeper"]
	)
	for i in range(models.size()):
		var visitor := preload("res://field_actor.gd").new()
		group.add_child(visitor)
		visitor.ground = game.region.footing
		var side := -1. if i % 2 == 0 else 1.
		visitor.spawn({
			"id": "visitor", "kind": models[i],
			"x": lead.x + side * 1.58, "z": lead.z + (-1.05 if i < 2 else 1.08)
		}, true)
		visitor.rotation.y = -side * .67
		visitor.ring.hide()
		visitor.badge.hide()
		visitor.phase = 0.
		visitor._process(1. / 60.)
		visitor.set_process(false)
		print("PROFILE wildlife ", visitor.kind, " ", visitor.position)
	return group


# These two visitors normally appear only after the player crosses the frontier.
# Use the same hashed archives without changing the benchmark party or region.
func _guardian_pack(land: String) -> bool:
	var packs = game.landscapes
	var archive: Dictionary = packs.index[land]
	var fetch := HTTPRequest.new()
	add_child(fetch)
	fetch.body_size_limit = int(archive.bytes)
	fetch.timeout = 35
	fetch.download_chunk_size = 512 * 1024
	var origin := str(JavaScriptBridge.get_interface("window").location.origin)
	var started := fetch.request(origin + "/packs/" + archive.hash + ".zip")
	if started != OK:
		fetch.queue_free()
		return false
	var response: Array = await fetch.request_completed
	fetch.queue_free()
	if response[0] != HTTPRequest.RESULT_SUCCESS or response[1] != 200:
		print("PROFILE pack failure ", land, " ", response[0], " ", response[1])
		return false
	var path: String = packs.CACHE + archive.hash + ".zip"
	var file := FileAccess.open(path, FileAccess.WRITE)
	if not file:
		return false
	file.store_buffer(response[3])
	file.close()
	return FileAccess.get_sha256(path) == archive.hash and ProjectSettings.load_resource_pack(path, false)


# Review every cache from the standard play camera and then frame the
# adjoining landmark. Leave the two resource nodes at their world positions.
func _cache_study(snapshot: Dictionary, place: String) -> void:
	_at_cache(snapshot, true)
	if _failed:
		return
	await get_tree().create_timer(1.2).timeout
	game.set_process(false)
	await _window(place + "0", 430)
	var lead: Node3D = game.actors[snapshot.party[int(snapshot.leader)].id]
	lead.hide()
	game.hud.hide()
	game.sky.hide()
	var landmark := game.region._landscape_root.get_node("Hollow") as MeshInstance3D
	var target := landmark.global_position + Vector3.UP * 1.55
	game.camera.position = target + Vector3(-2.1, 2.1, 8.8)
	game.camera.look_at(target)
	await _window(place + "1", 430)
	lead.show()
	game.hud.show()
	game.sky.show()
	game.set_process(true)


# In the disconnected rehearsal, arrange the local specimens on either
# side of their real cache. Use the existing materials and terrain.
func _at_cache(snapshot: Dictionary, in_place := false) -> Vector3:
	var land: Dictionary = game.region.prologues[snapshot.story.id]
	var lead: Dictionary = snapshot.party[int(snapshot.leader)]
	var chest: MeshInstance3D
	var specimens: Array[MeshInstance3D] = []
	for site in land.hollows:
		var item: MeshInstance3D = game.region.harvest[site.id]
		if site.kind == "chest":
			chest = item
		else:
			specimens.append(item)
		if site.id not in snapshot.available:
			snapshot.available.append(site.id)
	if not chest or specimens.size() != 2:
		_failed = true
		push_error("Missing hollow specimens")
		return Vector3.ZERO
	lead.x = chest.position.x - .9
	lead.z = chest.position.z + 1.38
	game.lens = 1. if in_place else .4
	game.tilt = 0. if in_place else .28
	game.orbit = 0. if in_place else .33
	game.receive(snapshot)
	game.center = chest.position + Vector3.BACK * .34
	game.actors[lead.id].rotation.y = 2.48
	if in_place:
		return chest.position
	for i in 2:
		var prop := specimens[i]
		prop.position = chest.position + Vector3(-1.54 if i == 0 else 1.48, 0., .21)
		prop.position.y = game.region.footing.height(prop.position)
	print("PROFILE cache ", snapshot.story.id, " ", chest.position, " ", specimens.size())
	return chest.position + Vector3(0., .35, .16)


# Exercise the normal snapshot reader on a disconnected profile only. Compare
# three camp crops and bring the three distant beds together at Sunspool.
func _garden() -> void:
	var snapshot: Dictionary = game.state.duplicate(true)
	snapshot.events = []
	snapshot.combat = false
	game.set_process(false)
	for label: String in ["sprout", "apple", "squash", "terrace"]:
		var terrace := label == "terrace"
		var target := Vector3(-4., .46, -1.65)
		var offset := Vector3(-.54, 1.72, 2.51)
		if terrace:
			target = game.region.beds.farm.bed.position + Vector3.UP * .51
			offset = Vector3(.08, 3.66, 5.84)
			for i in 2:
				var record: Dictionary = game.region.beds[["orchard", "herbbed"][i]]
				var point := target + Vector3(-2.19 if i == 0 else 2.19, -.51, 0.)
				record.bed.position = point
				record.plant.position = point + Vector3.UP * .112
		var ripe := label != "sprout"
		snapshot.crops = []
		snapshot.planted = not ripe
		snapshot.ripe = ripe
		for plot in ["plot", "orchard", "farm", "herbbed"]:
			var seed: String = {
				"plot": "pumpkin" if label == "squash" else "apple",
				"orchard": "blossom", "farm": "sunroot", "herbbed": "sage"
			}[plot]
			snapshot.crops.append({
				"id": seed, "plot": plot, "name": seed.capitalize(), "icon": seed,
				"duration": 45., "remaining": 0. if ripe else 25.,
				"ripe": ripe, "watered": ripe, "forecast": ""
			})
		game.receive(snapshot)
		for actor in game.actors.values():
			actor.hide()
		game.camera.position = target + offset
		game.camera.look_at(target)
		await get_tree().create_timer(.65).timeout
		await _window(label, 1700)
		game.hud.hide()
		game.sky.hide()
		await _window(label + "-clean", 1250)
		game.hud.show()
		game.sky.show()
