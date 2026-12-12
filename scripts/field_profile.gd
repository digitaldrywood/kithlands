extends Node
## Only for an isolated expedition build with a disposable save.
## Measure actual rendered frame intervals. Timers, dt and displayed average
## FPS cannot capture loading stalls or infrequent slow frames.
var game
var _stamps: Array[int] = []
var _draws: Array[int] = []
var _triangles: Array[int] = []
var _fighting := 0
var _sampling := false
var _failed := false


func _ready() -> void:
	game = get_parent()
	RenderingServer.frame_post_draw.connect(_sample)
	call_deferred("_tour")


func _sample() -> void:
	if not _sampling:
		return
	_stamps.append(Time.get_ticks_usec())
	_draws.append(int(Performance.get_monitor(Performance.RENDER_TOTAL_DRAW_CALLS_IN_FRAME)))
	_triangles.append(int(Performance.get_monitor(Performance.RENDER_TOTAL_PRIMITIVES_IN_FRAME)))
	if game.state.get("combat", false):
		_fighting += 1


func _window(label: String, ms: int) -> void:
	_stamps.clear()
	_draws.clear()
	_triangles.clear()
	_fighting = 0
	_sampling = true
	var start := Time.get_ticks_msec()
	# A fully occluded desktop window may stop presenting altogether.
	# Count from the first actual draw and allow a brief foreground recovery.
	while Time.get_ticks_msec() - start < ms + 12000:
		await get_tree().process_frame
		if _stamps.size() > 1 and _stamps.back() - _stamps.front() >= ms * 1000:
			break
	_sampling = false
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
	print(
		"PROFILE ",
		label,
		" ",
		JSON.stringify(
			{
				"frames": n + 1,
				"combat_frames": _fighting,
				"fps": snappedf(1e6 * n / (_stamps.back() - _stamps.front()), .1),
				"median_ms": intervals[n >> 1] * .001,
				"p95_ms": intervals[floori(.95 * n)] * .001,
				"slowest_ms": intervals.back() * .001,
				"calls": _draws[n >> 1],
				"primitives": _triangles[n >> 1],
				"nodes": Performance.get_monitor(Performance.OBJECT_NODE_COUNT),
				"static_bytes": OS.get_static_memory_usage(),
				"gpu_bytes": Performance.get_monitor(Performance.RENDER_VIDEO_MEM_USED)
			}
		)
	)
	if OS.has_feature("web"):
		await get_tree().create_timer(.6).timeout
	elif OS.get_environment("PROFILE_OUT"):
		var image := get_viewport().get_texture().get_image()
		image.save_png(OS.get_environment("PROFILE_OUT") + "-" + label + ".png")


func _tour() -> void:
	while not game.booted:
		await get_tree().process_frame
	await RenderingServer.frame_post_draw
	print("PROFILE first_frame_ms ", Time.get_ticks_msec())
	game.curtain.hide()
	await get_tree().create_timer(2.).timeout
	await _window("fight", 15000)
	# Reuse real world data for a controlled rendering-only transition.
	# Disconnect input and block further world updates during the tour.
	game.link.set_process(false)
	while game.link.in_flight:
		await get_tree().process_frame
	game.link.delay = 3600.
	var previous := ""
	for place in ["alden", "mira", "alden"]:
		var start := Time.get_ticks_msec()
		var snapshot: Dictionary = game.state.duplicate(true)
		for zone in game.world.origins:
			if zone.id == place:
				snapshot.story.id = zone.id
				snapshot.story.name = zone.name
				for member in snapshot.party:
					member.x = zone.x + 1.2 * int(member.id)
					member.z = zone.z
		snapshot.events = []
		snapshot.combat = false
		game.receive(snapshot)
		while game.region._active_land != place:
			await get_tree().process_frame
		game.link.set_process(false)
		await RenderingServer.frame_post_draw
		print("PROFILE transition ", place, " ", Time.get_ticks_msec() - start, " ms")
		game.curtain.hide()
		await get_tree().create_timer(.7).timeout
		await _window(place + previous, 3200)
		previous = place
	print("PROFILE incomplete" if _failed else "PROFILE finished")
	if not OS.has_feature("web"):
		get_tree().quit(int(_failed))
