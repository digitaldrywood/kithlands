extends SceneTree
## On an isolated range drill, verify the crossing without changing party orders.
## Use -- --baseline only to capture a build from before Brokenwatch.
var out := OS.get_environment("STUDIO_OUT")
var failed := false


func _initialize() -> void:
	_run.call_deferred()


func _run() -> void:
	if (
		not DirAccess.dir_exists_absolute(out)
		or not OS.get_environment("FIELD_PORT").is_valid_int()
	):
		quit(1)
		return
	create_timer(60.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	game.link.set_process(false)
	while game.link.in_flight:
		await process_frame
	if game.state.target != "watch":
		push_error("Expected the range drill")
		quit(1)
		return
	if not "--baseline" in OS.get_cmdline_user_args():
		_verify(game.region)
	game.hud.hide()
	game.sky.hide()
	for i in range(5):
		game.orbit = wrapf(PI * .5 * i, -PI, PI)
		game.lens = .5 if i < 4 else .99
		await create_timer(.8).timeout
		await RenderingServer.frame_post_draw
		_capture("orbit%d" % i)
	var start := Time.get_ticks_usec()
	for i in 90:
		await RenderingServer.frame_post_draw
	print(
		"Mean ms ",
		(Time.get_ticks_usec() - start) / 90000.,
		" calls ",
		Performance.get_monitor(Performance.RENDER_TOTAL_DRAW_CALLS_IN_FRAME),
		" tris ",
		Performance.get_monitor(Performance.RENDER_TOTAL_PRIMITIVES_IN_FRAME)
	)
	game.set_process(false)
	game.camera.position = Vector3(62.6, 2.1, 1.57)
	game.camera.look_at(Vector3(61.2, .25, -1.1))
	await create_timer(.5).timeout
	await RenderingServer.frame_post_draw
	_capture("cart")
	await game.shutdown(int(failed))


func _capture(label: String) -> void:
	if root.get_texture().get_image().save_png(out.path_join(label + ".png")) != OK:
		failed = true


func _verify(region: Node3D) -> void:
	var road := region.get_node_or_null("OldEastRoad") as MeshInstance3D
	var wreck := region.get_node_or_null("LostConsignment") as MeshInstance3D
	var doors := region.get_node_or_null("WatchDoors") as MeshInstance3D
	if not (road and wreck and doors):
		push_error("Missing road, cart or doors")
		failed = true
		return
	var top := road.mesh.get_aabb().end.y
	if top > 0. or top <= -.018:
		push_error("Pavers must stay between the dirt and the soles")
		failed = true
	var count := region.get_child_count()
	var rig := road.get_instance_id()
	for i in 3:
		region.follow(Vector3(-4., 0., 1.))
		region.follow(road.position)
	if count != region.get_child_count() or rig != region.get_node("OldEastRoad").get_instance_id():
		push_error("Crossing rebuilt on return")
		failed = true
	print(
		"Paving top ",
		top,
		" m. Three returns, scene nodes ",
		count,
		" to ",
		region.get_child_count()
	)
