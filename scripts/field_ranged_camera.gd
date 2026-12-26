extends SceneTree
## Private TestHybridDrill save. Verify the projected endpoints after a handoff.
var failed := false
var out := OS.get_environment("STUDIO_OUT")


func _initialize() -> void:
	call_deferred("_run")


func _check_compass(game) -> void:
	var original: float = game.atlas.mini_scale
	for factor in [.85, 1., 1.2]:
		game.atlas.mini_scale = factor
		game.atlas.layout()
		game.hud._layout()
		var bounds: Rect2 = game.atlas.get_global_rect()
		for button in [game.hud.target, game.hud.pursue]:
			if button.visible and bounds.intersects(button.get_global_rect()):
				push_error("Map %s covers target %s" % [bounds, button.get_global_rect()])
				failed = true
	game.atlas.mini_scale = original
	game.atlas.layout()
	game.hud._layout()


func _check_touch_bar(hud) -> void:
	var original: Array = hud.skills
	var was_touch: bool = hud.touch
	hud.touch = true
	for count in range(1, 10):
		hud.skills = original.duplicate(true)
		for i in hud.skills.size():
			hud.skills[i].learned = i < count
		hud._layout()
		var seen: Array[Rect2] = [hud.joystick.get_rect(), hud._cast_rect("Intercede")]
		for focus in [hud.target, hud.pursue]:
			if focus.visible:
				seen.append(focus.get_rect())
		for member in hud.members:
			for control in [member, member.intercept, member.mend]:
				if not control.visible:
					continue
				var rect: Rect2 = control.get_rect()
				var height: float = rect.size.y * hud.sheet.scale.y * root.size.y / root.get_visible_rect().size.y
				if height < 44.:
					push_error("Small party control %s" % rect)
					failed = true
				for occupied in seen:
					if rect.intersects(occupied):
						push_error("Party control overlaps %s" % occupied)
						failed = true
				seen.append(rect)
		var buttons := 0
		for button in hud.hotkeys + [hud.pack]:
			if not button.visible:
				continue
			var bounds: Rect2 = button.get_rect()
			var pixels: Vector2 = bounds.size * hud.sheet.scale * Vector2(root.size) / root.get_visible_rect().size
			if pixels.x < 44. or pixels.y < 44. or not Rect2(Vector2.ZERO, hud.sheet.size).encloses(bounds):
				push_error("Undersized or clipped touch button %s" % bounds)
				failed = true
			for occupied in seen:
				if bounds.intersects(occupied):
					push_error("Touch button collided with %s" % occupied)
					failed = true
			seen.append(bounds.grow_individual(0., 0., 0., 25.))
			buttons += 1
		if buttons != count + 1:
			push_error("Missing learned ability or bag")
			failed = true
	hud.skills = original
	hud.touch = was_touch
	hud._layout()


func _check_depth(game) -> void:
	var level: int = game.shelf.settings.values.graphics
	var orbit: float = game.orbit
	var original: Vector3 = game.center
	var profile := preload("res://graphics_profile.gd")
	var checks := 0
	for tier in [profile.Level.PERFORMANCE, profile.Level.HIGH, profile.Level.ULTRA]:
		game.shelf.settings.values.graphics = tier
		for angle in 8:
			game.orbit = PI * .25 * angle
			for frame in 24:
				game._follow_party(.05)
			var camera: Camera3D = game.camera
			for wall: AABB in game.region.cavern_bounds:
				if not wall.has_point(game.center):
					continue
				for index in 8:
					var point := camera.to_local(wall.get_endpoint(index))
					if -point.z >= camera.far:
						push_error("Cavern clipped at tier %d, angle %d, depth %.2f" % [tier, angle, -point.z])
						failed = true
					checks += 1
				var outside := wall.end + Vector3.ONE * 8.
				if profile.cavern_depth(tier, camera.global_transform, outside, [wall]) != profile.FAR_PLANES[tier]:
					push_error("Cavern range persisted outside the chamber")
					failed = true
	if checks != 192:
		push_error("Missing boss chamber bounds")
		failed = true
	print("Checked ", checks, " cavern corners")
	game.shelf.settings.values.graphics = level
	game.orbit = orbit
	game.center = original


func _check_tail_room(game) -> void:
	var leader = game.actors[game.state.party[int(game.state.leader)].id]
	var screen := root.get_visible_rect().size
	var target: String = game.state.target
	var previous = game.actors[target]
	var checks := 0
	var misses := 0
	var margin := 1.
	for kind in ["kiln_newt", "lockjaw"]:
		var foe := preload("res://field_actor.gd").new()
		game.add_child(foe)
		foe.set_process(false)
		var info := {"kind": "sun_lockjaw", "model": kind, "id": target, "x": 0., "z": 0.}
		if kind == "kiln_newt":
			info.kind = "slime"
			info.variant = "guardian"
		foe.spawn(info, true)
		game.actors[target] = foe
		var tip := foe.body.find_child("Wake3" if kind == "kiln_newt" else "Scull2", true, false) as MeshInstance3D
		var point := Vector3(0., 0., tip.mesh.get_aabb().position.z)
		for gap in [2.1, 4., 5.7, 7.]:
			foe.position = leader.position + Vector3.RIGHT * gap
			foe.rotation.y = -PI * .5
			for zoom in [.45, 1.]:
				game.lens = zoom
				for bearing in 12:
					game.orbit = wrapf(PI / 6. * bearing, -PI, PI)
					for frame in 20:
						game._follow_party(.065)
					for at in [tip.to_global(point), leader.position, foe.position, leader.position + Vector3.UP * 1.8]:
						var uv: Vector2 = game.camera.unproject_position(at) / screen
						var room := minf(minf(uv.x, 1. - uv.x), minf(uv.y, 1. - uv.y))
						margin = minf(margin, room)
						var depth: float = -(game.camera.global_transform.affine_inverse() * at).z
						if room < .025 or depth <= game.camera.near or depth >= game.camera.far - 1.:
							if misses < 3:
								print("Clipped ", kind, " at ", gap, " zoom ", zoom, " bearing ", bearing, " uv ", uv)
							misses += 1
					checks += 1
		game.actors[target] = previous
		foe.free()
	print("Tail framing ", checks, " views, ", misses, " missed projections, minimum margin ", margin)
	if misses or checks != 192:
		failed = true


func _check_boss_view(game) -> void:
	var tank = game.actors[game.state.party[0].id]
	var boss = game.actors[game.state.target]
	var position: Vector3 = tank.position
	var height: float = boss.anchor_height
	var lens: float = game.lens
	var orbit: float = game.orbit
	var screen := root.get_visible_rect().size
	var safe := Rect2(.025, .19, .95, .64)
	var checks := 0
	for size in [height, 5.1]:
		boss.anchor_height = size
		var crest: Vector3 = boss.position + Vector3.UP * (size - .2)
		for gap in [1., 1.5, 3., 6.]:
			tank.position = boss.position + Vector3(1, 0, 1).normalized() * gap
			for zoom in [.315, .65, 1.]:
				game.lens = zoom
				for bearing in 8:
					game.orbit = wrapf(PI * .25 * bearing, -PI, PI)
					for frame in 20:
						game._follow_party(.065)
					var shoulder: Vector3 = game.camera.global_basis.x * size * .25
					for point in [crest - shoulder, crest + shoulder, tank.position]:
						var uv: Vector2 = game.camera.unproject_position(point) / screen
						if game.camera.is_position_behind(point) or not safe.has_point(uv):
							push_error("Boss view at height %s, gap %s, zoom %s, bearing %d lost %s" % [size, gap, zoom, bearing, uv])
							failed = true
					checks += 1
					if size == 5.1 and gap == 1. and bearing == 0:
						var distance: float = game.camera.position.distance_to(boss.position)
						game.lens = .65 if zoom < .65 else .315
						var travel := 0.
						var previous := distance
						for frame in 60:
							game._follow_party(1. / 60.)
							var current: float = game.camera.position.distance_to(boss.position)
							travel += absf(current - previous)
							previous = current
						var bounce := travel - absf(previous - distance)
						if bounce > .1:
							push_error("Boss zoom reversed by %s metres from lens %s" % [bounce * .5, zoom])
							failed = true
						game.lens = zoom
	print("Checked ", checks, " boss views")
	tank.position = position
	boss.anchor_height = height
	game.lens = lens
	game.orbit = orbit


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


func _check_steward(game) -> void:
	var screen := root.get_visible_rect().size
	var party: Array = game.state.party
	var center: Vector3 = game.actors[party[1].id].position
	var enemy = game.actors.lock_captain
	game.state.leader = 1
	game.state.target = "lock_scribe"
	game.actors[party[0].id].position = center + Vector3(-.2, 0., -1.2)
	game.actors[party[2].id].position = center + Vector3(5.1, 0., 1.4)
	game.actors.lock_scribe.position = center + Vector3(1.1, 0., -.5)
	enemy.position = center - Vector3.RIGHT
	for mode in [0, 1]:
		game.shelf.settings.values.motion = mode
		var margin := 1.
		var party_margin := 1.
		for bearing in 16:
			game.orbit = PI * bearing / 8.
			for step in 24:
				game._follow_party(.05)
			for side in [-1., 1.]:
				var point: Vector3 = enemy.position + game.camera.global_basis.x * side * enemy.anchor_height * .6
				var x: float = game.camera.unproject_position(point).x / screen.x
				margin = minf(margin, minf(x, 1. - x))
			for hero in party + [{"id": game.state.target}]:
				var x: float = game.camera.unproject_position(game.actors[hero.id].position + Vector3.UP).x / screen.x
				party_margin = minf(party_margin, minf(x, 1. - x))
		print("Steward motion ", mode, " margin ", margin, " party and target ", party_margin)
		if margin < .06 or party_margin < .06:
			push_error("Portrait camera clipped the Steward or his opponents")
			failed = true


func _run() -> void:
	var phone := OS.get_environment("PARTY_PHONE") == "1"
	var touch := OS.get_environment("PARTY_TOUCH") == "1"
	var narrow := phone or touch or OS.get_environment("PARTY_PORTRAIT") == "1"
	var headless := DisplayServer.get_name() == "headless"
	if headless:
		root.size = Vector2i(720, 1152) if narrow else Vector2i(768, 1024)
		if phone:
			root.size = Vector2i(390, 844)
		elif touch:
			root.size = Vector2i(840, 1020)
	elif out.is_empty():
		quit(1)
		return
	create_timer(40.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	if headless and "--steward" in OS.get_cmdline_user_args():
		game.link.set_process(false)
		while game.link.in_flight:
			await process_frame
		_check_steward(game)
		unload_current_scene()
		await create_timer(.35).timeout
		quit(int(failed))
		return
	game.hud.use_slot(0)
	var early := OS.get_environment("EARLY_HANDOFF") == "1"
	var healer = game.actors[game.state.party[2].id]
	var threshold := 2.85 if early else 5.
	while healer.position.distance_to(game.actors[game.state.target].position) < threshold:
		await process_frame
	var reduced := OS.get_environment("REDUCED_HANDOFF") == "1"
	game.shelf.settings.values.motion = int(reduced)
	if phone:
		game.tilt = -.4 if reduced else .63
	print("Viewport ", root.get_visible_rect().size, " reduced ", reduced)
	if narrow:
		game.link.set_process(false)
		while game.link.in_flight:
			await process_frame
		if headless and "--tails" in OS.get_cmdline_user_args():
			_check_tail_room(game)
			unload_current_scene()
			await create_timer(.35).timeout
			quit(int(failed))
			return
		if headless and not early:
			_check_compass(game)
			if phone:
				_check_touch_bar(game.hud)
			_check_depth(game)
			_check_boss_view(game)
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
