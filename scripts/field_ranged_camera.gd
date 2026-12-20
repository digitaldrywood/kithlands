extends SceneTree
## Private TestHybridDrill save. Verify the projected endpoints after a handoff.
var failed := false
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _check_handoffs(game) -> void:
	var original: Dictionary = game.state
	var lens: float = game.lens
	var orbit: float = game.orbit
	game.state = original.duplicate()
	var reference := 0.
	for hz in [30, 60, 120]:
		game.state.leader = 0
		game._combat_ease(1.)
		game.state.leader = 2
		var blend := 0.
		for frame in int(hz / 5.):
			blend = lerpf(blend, 1., game._combat_ease(1. / hz))
		if reference and not is_equal_approx(reference, blend):
			push_error("Combat camera response changes with frame rate")
			failed = true
		reference = blend
	var target: Vector3 = game.actors[game.state.target].position + Vector3.UP
	var screen := root.get_visible_rect().size
	var safe := Rect2(.08, .13, .84, .72)
	for zoom in [1., .315]:
		game.lens = zoom
		var peak := 0.
		for bearing in 8:
			game.orbit = wrapf(PI * .25 * bearing, -PI, PI)
			game.state.leader = 0
			for frame in 25:
				game._follow_party(.05)
			for slot in [2, 0]:
				game.state.leader = slot
				var previous: Vector2 = game.camera.unproject_position(target) / screen
				for frame in 36:
					game._follow_party(1. / 30.)
					var point: Vector2 = game.camera.unproject_position(target) / screen
					peak = maxf(peak, previous.distance_to(point))
					if game.camera.is_position_behind(target) or not safe.has_point(point):
						push_error("Lost target at bearing %d, slot %d, frame %d: %s" % [bearing, slot, frame, point])
						failed = true
						break
					previous = point
		print("Handoff lens ", zoom, " peak step ", peak)
		if peak > .055:
			push_error("Target jumped during handoff")
			failed = true
	game.state = original
	game.lens = lens
	game.orbit = orbit


func _run() -> void:
	var narrow := OS.get_environment("PARTY_PORTRAIT") == "1"
	var headless := DisplayServer.get_name() == "headless"
	if headless:
		root.size = Vector2i(720, 1152) if narrow else Vector2i(768, 1024)
	elif out.is_empty():
		quit(1)
		return
	create_timer(40.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	game.hud.use_slot(0)
	var early := OS.get_environment("EARLY_HANDOFF") == "1"
	var healer = game.actors[game.state.party[2].id]
	var threshold := 2.85 if early else 5.
	while healer.position.distance_to(game.actors[game.state.target].position) < threshold:
		await process_frame
	var reduced := OS.get_environment("REDUCED_HANDOFF") == "1"
	game.shelf.settings.values.motion = int(reduced)
	print("Viewport ", root.get_visible_rect().size, " reduced ", reduced)
	if narrow:
		game.link.set_process(false)
		while game.link.in_flight:
			await process_frame
		if headless and not early:
			_check_handoffs(game)
		for i in 4:
			game.orbit = wrapf(PI * .5 * i, -PI, PI)
			await create_timer(1.).timeout
			for member in game.state.party + [{"id": game.state.target}]:
				var point: Vector3 = game.actors[member.id].position + Vector3.UP
				var uv: Vector2 = game.camera.unproject_position(point) / root.get_visible_rect().size
				print("Party ", i, " ", member.id, " ", uv)
				if game.camera.is_position_behind(point) or not Rect2(.06, .1, .88, .8).has_point(uv):
					push_error("Party member outside the portrait frame")
					failed = true
		game.link.set_process(true)
	game._select_member(2)
	while int(game.state.leader) != 2:
		await process_frame
	if early:
		game.link.set_process(false)
	for i in range(4):
		var angle := wrapf(PI * .5 * i, -PI, PI)
		var lens := 1. if i < 2 else .315
		if reduced and i == 3:
			var across: Vector3 = game.actors[game.state.target].position - healer.position
			angle = Vector3(-4.4, 0., 11.65).signed_angle_to(across.cross(Vector3.UP), Vector3.UP)
		game.orbit = angle
		game.lens = lens
		await create_timer(1.).timeout
		if not headless:
			await RenderingServer.frame_post_draw
		var hero = game.actors[game.state.party[2].id]
		var foe = game.actors[game.state.target]
		var distance: float = hero.position.distance_to(foe.position)
		print("Distance ", distance, " lens ", game.lens, " orbit ", game.orbit)
		if distance < threshold or game.lens != lens or game.orbit != angle:
			failed = true
			push_error("Expected a ranged exchange with unchanged camera settings")
		for body in [hero, foe]:
			var point: Vector3 = body.position + Vector3.UP
			var uv: Vector2 = game.camera.unproject_position(point) / root.get_visible_rect().size
			print(i, " ", body.name, " ", uv)
			if game.camera.is_position_behind(point) or not Rect2(.08, .13, .84, .72).has_point(uv):
				push_error("Combatant outside safe frame")
				failed = true
		if not headless and root.get_texture().get_image().save_png(out.path_join("angle%d.png" % i)) != OK:
			failed = true
	var hud = game.hud
	if root.size.y > root.size.x * 1.25:
		if hud.power_button.visible or hud.journal_button.visible or hud.fold.visible:
			push_error("Portrait combat kept exploration controls over the fight")
			failed = true
		hud.tracked = {"wave": {"number": 1, "total": 2, "left": 3}}
		hud._layout()
		if not hud.journal_button.visible or hud.power_button.visible:
			push_error("Portrait combat lost the wave counter")
			failed = true
		hud.tracked = {}
		hud.info = hud.info.duplicate()
		hud.info.combat = false
		hud._layout()
		if not hud.power_button.visible or not hud.journal_button.visible or not hud.fold.visible:
			push_error("Exploration controls stayed hidden after combat")
			failed = true
	if reduced:
		game.hud.hide()
		game._follow_party(0.)
		if game.steady_span != 0. or game.ranged_view != 0.:
			push_error("Hidden HUD kept the ranged camera floor")
			failed = true
	unload_current_scene()
	await create_timer(.35).timeout
	quit(int(failed))
