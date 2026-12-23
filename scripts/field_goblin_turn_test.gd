extends SceneTree

const ACTOR := preload("res://field_actor.gd")
var failed := false


func _initialize() -> void:
	_run.call_deferred()


func check(ok: bool, issue: String) -> void:
	if not ok:
		push_error(issue)
		failed = true


func _run() -> void:
	for hz in [12, 15, 30, 60, 120]:
		for side in [-1., 1.]:
			_turn(hz, side)
	var out := OS.get_environment("STUDIO_OUT")
	for hz in [30, 60, 120]:
		for large in [false, true]:
			for strike in [false, true]:
				for speed in [1.6, 2.25, 2.7, 3.2, 3.8]:
					await _approach(hz, large, strike, speed, out)
					if not strike:
						await _approach(hz, large, false, speed, "", .08)
						await _approach(hz, large, false, speed, "", .19)
	quit(int(failed))


func _turn(hz: int, side: float) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.spawn({"id": "patrol", "kind": "goblin", "x": 0., "z": 0.}, true)
	actor.set_process(false)
	actor.rotation = Vector3.ZERO
	var boots: Array[Node3D] = [
		actor.rig.find_child("BootL", true, false), actor.rig.find_child("BootR", true, false)
	]
	var dt := 1. / hz
	for tick in hz:
		actor._process(dt)
	var rest := [boots[0].global_position, boots[1].global_position]
	var previous := rest.duplicate()
	var yaw := side * deg_to_rad(179.)
	actor.facing_target = true
	actor.aim = Vector3.BACK.rotated(Vector3.UP, yaw) * 3.
	var lift := Vector2.ZERO
	var drift := Vector2.ZERO
	var unsupported := 0.
	var unsettled := 0.
	var excursion := 0.
	var sweep := 0.
	for tick in 2 * hz:
		var prior := actor.rotation.y
		actor._process(dt)
		sweep += angle_difference(prior, actor.rotation.y)
		excursion = maxf(excursion, actor.position.length())
		var lower := INF
		for i in 2:
			var p := boots[i].global_position
			var origin: Vector3 = rest[i]
			var last: Vector3 = previous[i]
			var height := p.y - origin.y
			lower = minf(lower, height)
			lift[i] = maxf(lift[i], height)
			if maxf(height, last.y - origin.y) < .01:
				drift[i] += Vector2(p.x - last.x, p.z - last.z).length()
			if tick >= hz:
				unsettled = maxf(unsettled, p.distance_to(origin.rotated(Vector3.UP, yaw)))
			previous[i] = p
		unsupported = maxf(unsupported, lower)
	var label := "Goblin %d Hz side %d" % [hz, int(side)]
	print(label, " sweep ", sweep, " lift ", lift, " drift ", drift, " unsupported ", unsupported, " unsettled ", unsettled)
	check(absf(sweep - yaw) < .005, label + " missed turn")
	check(excursion < .001, label + " moved the actor during a stationary turn")
	check(minf(lift.x, lift.y) > .025, label + " dragged a boot through the turn")
	check(maxf(drift.x, drift.y) < .035, label + " slid too far during stance")
	check(unsupported < .018, label + " lifted both boots together")
	check(unsettled < .005, label + " failed to return to resting stance")
	actor.free()


func _approach(hz: int, large: bool, strike: bool, speed: float, out: String, resume := 0.) -> void:
	var stage := SubViewport.new()
	stage.size = Vector2i(440, 370)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	root.add_child(stage)
	var actor := ACTOR.new()
	stage.add_child(actor)
	var info := {"id": "patrol", "kind": "goblin", "x": 0., "z": 0.}
	if large:
		info.model = "goblin"
	actor.spawn(info, true)
	actor.set_process(false)
	var scale_y := actor._rest_scale.y
	var yaw := 1.13 if large else 0.
	actor.rotation.y = yaw
	actor.phase = 0.
	var forward := actor.basis.z
	var boots: Array[Node3D] = [actor.rig.find_child("BootL", true, false), actor.rig.find_child("BootR", true, false)]
	var dt := 1. / hz
	actor._process(dt)
	var rest := [boots[0].global_position, boots[1].global_position]
	for tick in hz:
		if tick % roundi(.1 * hz) == 0:
			actor._stride.sample()
			actor.goal += forward * (.1 * speed)
		actor._process(dt)
	var camera: Camera3D
	if out and hz == 60 and large and speed == 2.7:
		DirAccess.make_dir_recursive_absolute(out)
		camera = Camera3D.new()
		stage.add_child(camera)
		camera.projection = Camera3D.PROJECTION_ORTHOGONAL
		camera.size = 1.2 * scale_y
		preload("res://hero_stage.gd").portrait_lights(stage, camera, Color("354351"))
		var center := actor.position + Vector3.UP * .46 * scale_y
		camera.position = center + actor.basis * Vector3(1., .13, .28)
		camera.look_at(center)
		actor.ring.hide()
	var previous := [boots[0].global_position, boots[1].global_position]
	var slip := Vector2.ZERO
	var peak := 0.
	var support := 0.
	var restart := 0.
	var deviation := 0.
	if strike:
		actor.attack = 1.
	for tick in hz:
		var restarting := resume > 0. and tick == roundi(resume * hz)
		if restarting:
			actor._stride.sample()
			actor.goal += forward * (.1 * speed)
		actor._process(dt)
		var lowest := INF
		for i in 2:
			var now := boots[i].global_position
			var last: Vector3 = previous[i]
			var origin: Vector3 = rest[i]
			var height := now.y - origin.y
			if maxf(height, last.y - origin.y) < .01:
				slip[i] += Vector2(now.x - last.x, now.z - last.z).length()
			for z in [-.103, .216]:
				lowest = minf(lowest, boots[i].to_global(Vector3(0., -.115, z)).y)
			var velocity := last.distance_to(now) * hz / scale_y
			if restarting:
				restart = maxf(restart, velocity)
			peak = maxf(peak, velocity)
			previous[i] = now
			if tick == hz - 1:
				deviation = maxf(deviation, now.distance_to(origin + actor.position))
		support = maxf(support, lowest / scale_y)
		if camera and tick in [0, 2, 4, 6, 8, 10, 12, 16, 23, 26, 31]:
			await process_frame
			await RenderingServer.frame_post_draw
			var file := out.path_join("%s-%02d.png" % ["strike" if strike else "stop", tick])
			check(stage.get_texture().get_image().save_png(file) == OK, file)
	var label := "Approach %d %s %s %.2f" % [hz, large, strike, speed]
	if resume > 0.:
		print("Resume ", hz, " ", speed, " ", resume, " ", restart, " ", peak)
		check(restart < 3. and peak < 8., label + " snapped on restart at %.2f" % resume)
	else:
		print(label, " slip ", maxf(slip.x, slip.y), " peak ", peak, " support ", support, " rest ", deviation)
		check(maxf(slip.x, slip.y) < .035, label + " dragged a planted boot")
		check(peak < 4.5 and support < .031, label + " lost support or snapped")
	check(actor.position.distance_to(actor.goal) < .001 and deviation < .002, label + " missed stop")
	stage.free()
