extends SceneTree

var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _check(condition: bool, label: String) -> void:
	if not condition:
		failed = true
		push_error(label)


func _run() -> void:
	create_timer(60.).timeout.connect(func(): quit(1))
	change_scene_to_file("res://expedition.tscn")
	while not current_scene or not current_scene.booted:
		await process_frame
	var game = current_scene
	while not game._field_open():
		await process_frame
	_bag_transitions(game)
	_hidden_map(game)
	if "--hidden-map" in OS.get_cmdline_user_args():
		unload_current_scene()
		await create_timer(.35).timeout
		print("Hidden map checks complete")
		quit(int(failed))
		return
	if game.state.party.size() != 3 or not game.state.mount.owned or game.state.mount.riding:
		push_error("Expected a fresh three-member mount fixture")
		quit(1)
		return
	game.stable.toggle()
	while not game.state.mount.riding:
		await process_frame
	await create_timer(1.).timeout
	var slot := int(game.state.leader)
	var hero = game.actors[game.state.party[slot].id]
	var next := (slot + 1) % 3
	var ally = game.actors[game.state.party[next].id]
	var direction: Vector3 = ally.position - hero.position
	var align := Vector3(-4.4, 0., 11.65).signed_angle_to(direction.slide(Vector3.UP), Vector3.UP)
	game.lens = .315
	game.tilt = -.4
	game.orbit = align
	await create_timer(.45).timeout
	_check(hero.rig.visible and not ally.rig.visible and not ally.shadow.visible, "Blocked rider")
	game.orbit += PI / 2.
	await create_timer(.3).timeout
	_check(ally.rig.visible and ally.shadow.visible, "Missing companion after orbit")
	game.orbit = align
	await create_timer(.3).timeout
	_check(not ally.rig.visible, "Failed to clear the return view")
	game.stable.toggle()
	while game.state.mount.riding:
		await process_frame
	var landing := create_timer(1.)
	while not hero._seat_pose.is_empty() and landing.time_left > 0.:
		await process_frame
	_check(hero._seat_pose.is_empty(), "Dismount never landed")
	await create_timer(.45).timeout
	_check(game.orbit == align, "Dismount changed orbit")
	direction = ally.position - hero.position
	align = Vector3(-4.4, 0., 11.65).signed_angle_to(direction.slide(Vector3.UP), Vector3.UP)
	game.orbit = align
	await create_timer(.3).timeout
	_check(hero.rig.visible and hero.shadow.visible and not ally.rig.visible, "Blocked pedestrian")
	var space := InputEventKey.new()
	space.pressed = true
	space.keycode = KEY_SPACE
	game._select_member(next)
	game._unhandled_input(space)
	game.link.intent.leader = game.state.party.size()
	while game.hud.incoming_hero:
		await process_frame
	_check(int(game.state.leader) == slot and not hero.jumping and not ally.jumping, "Rejected handoff started a jump")
	game._select_member(next)
	game._unhandled_input(space)
	game._select_member(slot)
	while game.hud.incoming_hero:
		await process_frame
	_check(not hero.jumping and not ally.jumping, "Cancelled handoff transferred Space")
	game._select_member(next)
	game._unhandled_input(space)
	_check(not hero.jumping and not ally.jumping, "Jump preceded confirmation of the new leader")
	while int(game.state.leader) != next:
		await process_frame
	_check(ally.jumping and not hero.jumping, "Space did not follow the selected hero")
	while hero.jumping or ally.jumping:
		await process_frame
	await create_timer(.3).timeout
	_check(ally.rig.visible and ally.shadow.visible, "New leader remained hidden")
	_check(game.lens == .315 and game.orbit == align, "Changed manual camera controls")
	_market_clicks(game)
	_bystanders(game)
	_zoom(game)
	_study_orbit(game)
	_reset_course(game)
	_mouse_exit(game, false)
	_mouse_exit(game, true)
	_relative_view(game)
	_trackpad_view(game)
	_touch_view(game)
	_guard_positions(game, game.state.party[slot].hero_id)
	unload_current_scene()
	await create_timer(.35).timeout
	print("Travel sightline checks complete")
	quit(int(failed))


func _press_key(game, key: Key) -> void:
	var event := InputEventKey.new()
	event.pressed = true
	event.keycode = key
	game._unhandled_input(event)


func _bag_transitions(game) -> void:
	_press_key(game, KEY_B)
	game.bag.capacity.pressed.emit()
	_check(game.bag.report.visible, "Could not open bag space")
	_press_key(game, KEY_M)
	_check(game.atlas.expanded and not game.bag.visible and not game.bag.report.visible, "Bags covered map")
	_press_key(game, KEY_ESCAPE)
	_check(game._field_open(), "Escape from map did not restore gameplay")
	_press_key(game, KEY_B)
	game.bag.capacity.pressed.emit()
	game.hud.show_map.emit()
	_check(game.atlas.expanded and not game.bag.visible and not game.bag.report.visible, "Bags covered HUD map")
	_press_key(game, KEY_ESCAPE)
	_press_key(game, KEY_I)
	game.bag.equipment.appearance_button.pressed.emit()
	_check(game.bag.equipment.stylist.visible, "Could not open Appearance")
	_press_key(game, KEY_M)
	_check(game.atlas.expanded and not game.bag.visible and not game.bag.equipment.panel_open(), "Appearance covered map")
	_press_key(game, KEY_ESCAPE)
	_press_key(game, KEY_B)
	game.bag.capacity.pressed.emit()
	game.play_event({"kind": "council"})
	_check(not game.bag.visible and not game.bag.report.visible, "Bags covered conversation")
	_press_key(game, KEY_B)
	game.bag.capacity.pressed.emit()
	var prior: Dictionary = game.state
	var combat := prior.duplicate(true)
	combat.combat = true
	combat.events = []
	game.receive(combat)
	_check(game.state.combat and not game.bag.visible and not game.bag.report.visible, "Bags covered combat")
	game.receive(prior)


func _hidden_map(game) -> void:
	_press_key(game, KEY_H)
	_check(not game.hud.visible and not game.sky.visible, "Clean view kept the minimap")
	_press_key(game, KEY_M)
	_check(not game.hud.visible and game.sky.visible and game.atlas.expanded and not game._field_open(), "Hidden HUD concealed the open map")
	_press_key(game, KEY_ESCAPE)
	_check(not game.sky.visible and game._field_open(), "Escape failed to restore clean view")
	game.atlas.toggle({}, false)
	_check(game.sky.visible and game.atlas.expanded, "Journal map stayed hidden")
	_press_key(game, KEY_M)
	_check(not game.sky.visible and game._field_open(), "M failed to restore clean view")
	_map_revival(game, false)
	_press_key(game, KEY_H)
	_check(game.sky.visible and game.hud.visible, "H failed to restore the minimap")
	_map_revival(game, true)
	game._start_photo()
	_press_key(game, KEY_M)
	_check(not game.touch_photo and game.hud.visible and game.sky.visible and game.atlas.expanded, "Map failed to leave touch photo mode")
	_press_key(game, KEY_ESCAPE)
	_check(game.sky.visible and game._field_open(), "Closing the map hid the restored minimap")


func _map_revival(game, show_hud: bool) -> void:
	var hero: Dictionary = game.state.party[int(game.state.leader)]
	var info := {"stage": "fallen", "x": hero.x, "z": hero.z, "grave_x": hero.x, "grave_z": hero.z, "can_reclaim": true}
	var data := {"party": game.state.party, "leader": game.state.leader, "recovery": info}
	_press_key(game, KEY_M)
	game.spirits.refresh(data)
	_check(not game.atlas.expanded and not game.sky.visible and game.spirits.visible, "Defeat retained the map")
	info.stage = "spirit"
	game.spirits.refresh(data)
	_press_key(game, KEY_M)
	game.spirits.refresh(data)
	_check(game.sky.visible and game.atlas.expanded and not game.spirits.visible, "Spirit map stayed hidden")
	game.spirits.refresh({})
	_check(not game.atlas.expanded and game.hud.visible == show_hud and game.sky.visible == show_hud, "Revival changed HUD preference")


func _guard_positions(game, hero: String) -> void:
	var camera: Camera3D = game.camera
	var click := InputEventMouseButton.new()
	click.button_index = MOUSE_BUTTON_LEFT
	click.pressed = true
	var banks: Array = game.region.footing.grades
	_check(banks.size() == 9, "Expected nine homeland slopes")
	for bank in banks:
		var uphill: Vector2 = bank.gradient.normalized()
		for fraction in [0., .5, 1.]:
			var distance: float = (bank.offset + bank.rise * fraction) / bank.gradient.length()
			var point: Vector2 = bank.center + uphill * distance
			var target := Vector3(point.x, bank.height(point), point.y)
			camera.look_at_from_position(target + Vector3(-4.4, 8.25, 11.65), target)
			click.position = camera.unproject_position(target)
			game.tactics._post(hero, "Set position")
			game.handle_click(click)
			var order: Dictionary = game.link.intent.get("order", {})
			_check(order.get("hero") == hero and order.get("mode") == "guard", "Guard order missing")
			var aim := Vector2(order.get("x", INF), order.get("z", INF))
			_check(aim.distance_to(point) < .002, "Guard missed %s by %.3f m" % [point, aim.distance_to(point)])
			game.link.intent.erase("order")


func _market_clicks(game) -> void:
	for entry in game.region.residents.locals:
		var rig: Node3D = entry.rig
		if entry.get("talk_site") != "market":
			continue
		var camera: Camera3D = game.camera
		var original := camera.transform
		var feet := rig.global_position
		var eyes: Vector3 = entry.eyes.to_global(entry.eyes.get_aabb().get_center())
		var chest := feet.lerp(eyes, .65)
		camera.position = chest + Vector3(1., .3, 2.6)
		camera.look_at(chest)
		var was_visible: bool = entry.body.visible
		entry.body.show()
		for target in [eyes, chest, feet.lerp(eyes, .12)]:
			var click := camera.unproject_position(target)
			var picked: Dictionary = game._pick_field(click, "")
			_check(picked.get("order") == "use:market", "Missed Bram at %s, selected %s" % [click, picked])
		var press := InputEventMouseButton.new()
		press.button_index = MOUSE_BUTTON_RIGHT
		press.position = camera.unproject_position(chest)
		var closeup := camera.transform
		for key in [KEY_A, KEY_D]:
			press.pressed = true
			game._unhandled_input(press)
			var strafe := InputEventKey.new()
			strafe.keycode = key
			strafe.pressed = true
			Input.parse_input_event(strafe)
			Input.flush_buffered_events()
			game._process(.016)
			_check(game.link.axis.length() > .9, "Right-button strafe failed")
			var release := strafe.duplicate() as InputEventKey
			release.pressed = false
			Input.parse_input_event(release)
			Input.flush_buffered_events()
			game._process(.016)
			camera.transform = closeup
			entry.body.show()
			press.pressed = false
			game._input(press)
			_check(game.link.orders.is_empty(), "Right-button strafe interacted with Bram")
		var controlled = game.actors[game.state.party[int(game.state.leader)].id]
		controlled.manual_heading = Vector3.ZERO
		press.pressed = true
		game._unhandled_input(press)
		for step in 3:
			game._process(.016)
			_check(controlled.manual_heading == Vector3.ZERO, "Holding a right click turned the hero")
		camera.transform = closeup
		entry.body.show()
		press.pressed = false
		game._input(press)
		_check(game.link.orders.has("use:market"), "Ordinary right click stopped interacting")
		game.link.orders.clear()
		var orbit: float = game.orbit
		press.pressed = true
		game._unhandled_input(press)
		game._drag_view(press.position + Vector2(30., 0.))
		game._process(.016)
		_check(game.looking and controlled.manual_heading != Vector3.ZERO, "Right drag did not steer")
		press.pressed = false
		game._input(press)
		_check(game.link.orders.is_empty(), "Right drag interacted with Bram")
		controlled.manual_heading = Vector3.ZERO
		game.orbit = orbit
		camera.transform = closeup
		entry.body.show()
		game.link.orders.clear()
		var touch: bool = game.hud.touch
		game.hud.touch = true
		game.hud.finger = 0
		game.hud.stick = Vector2.UP
		for canceled in [true, false]:
			var tap := InputEventScreenTouch.new()
			tap.position = press.position
			tap.index = 1
			tap.pressed = true
			game._unhandled_input(tap)
			tap.pressed = false
			tap.canceled = canceled
			tap.position += Vector2(4, 2)
			game._input(tap)
			_check(game.hud.finger == 0 and game.hud.stick == Vector2.UP, "Touching Bram interrupted movement")
			_check(game.link.orders == ([] if canceled else ["use:market"]), "Unexpected trader tap orders %s" % [game.link.orders])
			game.link.orders.clear()
		game.hud._release_stick()
		game.hud.touch = touch
		entry.body.visible = was_visible
		camera.transform = original
		return
	_check(false, "No trader at Bram's Provisions")


func _bystanders(game) -> void:
	var rig := Node3D.new()
	var person := {"rig": rig, "body": Node3D.new(), "contact": Node3D.new(), "role": "Courier"}
	rig.add_child(person.body)
	rig.add_child(person.contact)
	var anchor: Vector3 = game.camera.position + Vector3(1.386, -.82, -3.67)
	rig.position = game.camera.position + Vector3(-.14, -1.64, -1.17)
	rig.scale = Vector3(1.24, 1.25, 1.25)
	game._clear_bystanders([person], anchor, true)
	_check(rig.visible and not person.body.visible and not person.contact.visible, "Courier blocked portrait")
	rig.position.x += 2.
	game._clear_bystanders([person], anchor, true)
	_check(person.body.visible and person.contact.visible, "Courier missing after crossing")
	rig.position.x -= 2.
	person.talk_site = "host"
	game._clear_bystanders([person], anchor, true)
	_check(person.body.visible, "Hid interactive host")
	var nearby := rig.position
	root.add_child(rig)
	var item := MeshInstance3D.new()
	item.mesh = BoxMesh.new()
	person.body.add_child(item)
	person.prop = item
	item.global_position = game.camera.position.lerp(anchor, .25)
	game._clear_bystanders([person], anchor, true)
	_check(not person.body.visible, "Held basket blocked the hero")
	item.global_position += Vector3.RIGHT * 2.
	game._clear_bystanders([person], anchor, true)
	_check(person.body.visible, "Host hidden after moving basket")
	person.erase("prop")
	rig.position = anchor - Vector3.UP * .84
	game._clear_bystanders([person], anchor, true)
	_check(not person.body.visible, "Trainer intersects the hero")
	game._clear_bystanders([person], anchor + Vector3.UP, true)
	_check(not person.body.visible, "Trainer intersects the airborne hero")
	rig.position += Vector3.RIGHT * 1.4
	game._clear_bystanders([person], anchor, true)
	_check(person.body.visible, "Trainer missing after landing")
	rig.position = game.camera.position - Vector3.UP * 1.5
	game._clear_bystanders([person], anchor, true)
	_check(not person.body.visible and not person.contact.visible, "Camera inside host")
	rig.position = nearby + Vector3.RIGHT * 2.
	game._clear_bystanders([person], anchor, true)
	_check(person.body.visible and person.contact.visible, "Host missing after orbit")
	rig.position = nearby
	var face := anchor + Vector3(.18, .40, .1)
	game._clear_bystanders([person], anchor, true, face)
	_check(not person.body.visible and not person.contact.visible, "Host obscured a seated hero")
	person.speaking = true
	game._clear_bystanders([person], anchor, true, face)
	_check(person.body.visible, "Lost the speaker during dialogue")
	person.erase("speaking")
	game.hud.hide()
	game._clear_bystanders([person], anchor, true)
	_check(not person.body.visible, "Host blocked photo mode")
	game.hud.show()
	game._clear_bystanders([person], anchor, false)
	_check(person.body.visible and person.contact.visible, "Resident missing in combat")
	rig.free()


func _zoom(game) -> void:
	var reference := 0.
	for hz in [30, 60, 120]:
		game.lens = 1.
		game._advance_zoom(0., false)
		game.lens = .315
		for i in int(hz / 10):
			var before: float = game.zoom_distance
			game._advance_zoom(1. / hz, false)
			_check(game.zoom_distance < before and game.zoom_distance > game.lens, "Zoom skipped or overshot")
		if reference:
			_check(is_equal_approx(reference, game.zoom_distance), "Zoom depends on frame rate")
		reference = game.zoom_distance
		game.lens = 1.38
		game._advance_zoom(1. / hz, false)
		_check(game.zoom_distance > reference, "Wheel reversal moved the wrong way")
		game._advance_zoom(.6, false)
		_check(is_equal_approx(game.zoom_distance, game.lens), "Zoom did not settle")
	game.lens = .315
	game._advance_zoom(.01, true)
	_check(game.zoom_distance == game.lens, "Reduced motion animated zoom")


func _study_orbit(game) -> void:
	var hero = game.actors[game.state.party[int(game.state.leader)].id]
	var site := {"id": "study", "prop": "altar", "work_spot": hero.position + Vector3.RIGHT * 4.}
	game.study_site = site
	for i in 60:
		game._follow_party(1. / 60.)
	_check(game.study_pull > .98, "Approaching a tracked prop did not frame it")
	game._orbit_view(.5, 0.)
	for i in 60:
		game._follow_party(1. / 60.)
	_check(game.study_pull < .01 and game.study_bias.length() < .02, "Tracked prop pulled the view back after manual orbit")
	game._reset_view()
	game.lens = .315
	for i in 60:
		game._follow_party(1. / 60.)
	_check(game.study_pull > .98, "Reset did not restore automatic framing")
	game._reset_view()
	game.opening_site = true
	game.study_site = {"id": "speaker", "prop": "npc", "work_spot": hero.position + Vector3.RIGHT * 5.}
	game._orbit_view(.5, 0.)
	_check(game.manual_study_site == "speaker", "Opening speaker retained camera control after orbit")
	game._reset_view()
	_check(game.manual_study_site.is_empty(), "Reset did not release the manual camera override")
	game.opening_site = false
	game.study_site = {}


func _reset_course(game) -> void:
	var reset := InputEventKey.new()
	reset.keycode = KEY_HOME
	reset.pressed = true
	game._turn_view(2.9 - game.orbit, 0.)
	var bearing: float = game.atlas.bearing
	game.lens = .315
	game.link.axis = Vector2.RIGHT.rotated(-bearing)
	game.looking = true
	game.view_button = MOUSE_BUTTON_LEFT
	game.travel_bearing = bearing
	game._turn_view(PI, .2)
	game._unhandled_input(reset)
	_check(is_equal_approx(game.orbit, 2.9) and is_zero_approx(game.tilt) and game.lens == 1., "Reset steered a strafing hero")
	_check(is_equal_approx(game.travel_bearing, bearing), "Reset released free look")
	game.orbit_finger = 1
	game.view_button = MOUSE_BUTTON_NONE
	game._turn_view(1., .1)
	game._unhandled_input(reset)
	_check(is_equal_approx(game.travel_bearing, bearing), "Reset released second finger look")
	game._end_look()
	game.view_button = MOUSE_BUTTON_LEFT
	game.looking = true
	game.running_with_mouse = true
	game.link.axis = Vector2.ZERO
	game.travel_bearing = INF
	game._unhandled_input(reset)
	_check(is_inf(game.travel_bearing) and is_equal_approx(game.orbit, 2.9), "Reset locked two-button steering")
	game._end_look()
	game._unhandled_input(reset)
	_check(is_zero_approx(game.orbit) and is_inf(game.travel_bearing), "Idle reset lost the default bearing")


func _mouse_exit(game, touch: bool) -> void:
	game.hud.touch = touch
	var press := InputEventMouseButton.new()
	press.position = Vector2(510, 376)
	press.pressed = true
	press.button_index = MOUSE_BUTTON_LEFT
	game._unhandled_input(press)
	press.button_index = MOUSE_BUTTON_RIGHT
	game._input(press)
	_check(game.running_with_mouse and game.looking, "Two-button movement did not start")
	game._notification(Node.NOTIFICATION_WM_MOUSE_EXIT)
	var orbit: float = game.orbit
	var motion := InputEventMouseMotion.new()
	motion.position = Vector2(17, 310)
	game._input(motion)
	_check(not game.running_with_mouse and not game.looking and game.orbit == orbit, "Mouse exit left a drag active")
	game._end_look()
	press.button_index = MOUSE_BUTTON_LEFT
	game._unhandled_input(press)
	press.button_index = MOUSE_BUTTON_RIGHT
	game._input(press)
	press.pressed = false
	press.canceled = true
	game._input(press)
	_check(not game.looking and not game.running_with_mouse and game.view_button == MOUSE_BUTTON_NONE, "Canceled chord kept looking")
	game._end_look()
	press.pressed = true
	press.canceled = false
	press.button_index = MOUSE_BUTTON_MIDDLE
	game._unhandled_input(press)
	press.pressed = false
	press.canceled = true
	game._input(press)
	_check(not game.auto_run, "Canceled middle click started running")
	game.auto_run = true
	game._notification(Node.NOTIFICATION_WM_MOUSE_EXIT)
	_check(game.auto_run, "Mouse exit canceled intentional running")
	game.auto_run = false


func _relative_view(game) -> void:
	var start: float = game.orbit
	game.view_start = Vector2(50, 400)
	game.view_button = MOUSE_BUTTON_RIGHT
	game.looking = true
	game._return_mouse = game.view_start
	var motion := InputEventMouseMotion.new()
	motion.position = Vector2(640, 360)
	motion.relative = Vector2(-90, 0)
	for i in 16:
		game._input(motion)
		var expected := wrapf(start + .54 * (i + 1), -PI, PI)
		_check(absf(angle_difference(expected, game.orbit)) < .001, "Captured turn ignored relative motion")
	game._return_mouse = Vector2.INF
	game.running_with_mouse = true
	game.auto_run = true
	game._notification(Node.NOTIFICATION_APPLICATION_FOCUS_OUT)
	_check(not game.looking and not game.running_with_mouse and not game.auto_run, "Lost focus kept steering")
	_check(game.view_button == MOUSE_BUTTON_NONE, "Lost focus retained the mouse button")
	game._reset_view()


func _trackpad_view(game) -> void:
	var gesture := InputEventMagnifyGesture.new()
	game.lens = 1.
	var orbit: float = game.orbit
	gesture.factor = 2.
	var atlas: Control = game.atlas
	gesture.position = atlas.get_global_transform_with_canvas() * (atlas.size * .5)
	root.push_input(gesture, true)
	_check(game.lens == 1., "Minimap pinch reached field camera")
	game.atlas.options.display()
	var panel: Control = game.atlas.options
	gesture.position = panel.get_global_transform_with_canvas() * game.atlas.options.panel.get_center()
	root.push_input(gesture, true)
	_check(game.lens == 1., "Tracking options pinch reached field camera")
	panel.hide()
	for pair in [[2., .5], [1.25, .4], [0., .4], [2., .315], [.1, 1.38]]:
		gesture.factor = pair[0]
		game._unhandled_input(gesture)
		_check(is_equal_approx(game.lens, pair[1]), "Trackpad distance %s" % pair[1])
	_check(game.orbit == orbit and not game.link.intent.has("go"), "Trackpad pinch moved the party or rotated the camera")
	game.lens = 1.


func _touch_view(game) -> void:
	game.hud.touch = true
	for stick in [Vector2.DOWN, Vector2.RIGHT]:
		game.auto_run = true
		game.hud.stick = stick
		game._process(.016)
		_check(not game.auto_run and game.link.axis.is_equal_approx(stick.rotated(-game.atlas.bearing)), "Stick did not take over auto-run")
		game.hud.stick = Vector2.ZERO
		game._process(.016)
		_check(game.link.axis.is_zero_approx(), "Auto-run resumed on stick release")
		game.auto_run = false
	game.tilt = 0.
	game.orbit = 0.
	var press := InputEventMouseButton.new()
	press.button_index = MOUSE_BUTTON_LEFT
	press.device = InputEvent.DEVICE_ID_EMULATION
	press.position = Vector2(530, 427)
	press.pressed = true
	game._unhandled_input(press)
	game._notification(Node.NOTIFICATION_WM_MOUSE_EXIT)
	_check(game.view_button == MOUSE_BUTTON_LEFT and not game.link.intent.has("go"), "Touch moved on press")
	var drag := InputEventMouseMotion.new()
	drag.position = press.position + Vector2(8, 0)
	game._input(drag)
	_check(not game.looking, "Small tap jitter moved the camera")
	drag.position = press.position + Vector2(202, -162)
	drag.relative = Vector2(404, -324)
	game._input(drag)
	game._input(drag)
	press.position = drag.position
	press.pressed = false
	game._input(press)
	var lower := maxf(-.4, .12 - game._orbit_elevation)
	_check(is_equal_approx(game.orbit, -1.212) and is_equal_approx(game.tilt, lower), "Drag missed yaw -1.212 or pitch %s at %s, %s" % [lower, game.orbit, game.tilt])
	_check(not game.looking and not game.link.intent.has("go"), "Orbit became a movement order")
	game.hud.finger = 0
	var second := InputEventScreenTouch.new()
	second.index = 1
	second.pressed = true
	second.position = Vector2(510, 360)
	game._unhandled_input(second)
	var swipe := InputEventScreenDrag.new()
	swipe.index = 1
	swipe.position = second.position + Vector2(-202, 100)
	game._input(swipe)
	_check(game.looking and is_zero_approx(game.orbit), "Second finger failed to look around")
	game._notification(Node.NOTIFICATION_WM_MOUSE_EXIT)
	_check(game.orbit_finger == 1, "Mouse exit interrupted a touch drag")
	second.pressed = false
	game._input(second)
	_check(game.hud.finger == 0 and game.orbit_finger == -1, "Camera release took the stick")
	game.hud._release_stick()
	var first := InputEventScreenTouch.new()
	first.pressed = true
	first.position = Vector2(410, 360)
	press.pressed = true
	press.position = first.position
	game.lens = 1.
	game._unhandled_input(press)
	game._unhandled_input(first)
	second.pressed = true
	game._unhandled_input(second)
	swipe.position = Vector2(610, 360)
	game._input(swipe)
	var magnify := InputEventMagnifyGesture.new()
	magnify.factor = 2.
	game._unhandled_input(magnify)
	_check(is_equal_approx(game.lens, .5), "Pinch did not zoom or counted twice")
	_check(is_zero_approx(game.orbit) and not game.looking, "Pinch turned the camera")
	press.pressed = false
	game._input(press)
	first.pressed = false
	game._input(first)
	swipe.position = Vector2(616, 360)
	game._input(swipe)
	_check(not game.looking and is_zero_approx(game.orbit), "Lifting a finger nudged the view")
	swipe.position = Vector2(660, 360)
	game._input(swipe)
	_check(game.looking and is_equal_approx(game.orbit, -.3), "Remaining finger did not orbit from release position")
	first.index = 2
	first.pressed = true
	first.position = Vector2(360, 360)
	game._unhandled_input(first)
	_check(is_equal_approx(game.lens, .5), "Replacing a finger jumped the camera")
	swipe.position = Vector2(510, 360)
	game._input(swipe)
	_check(is_equal_approx(game.lens, 1.), "Second pinch failed to use the new span")
	second.pressed = false
	game._input(second)
	first.pressed = false
	game._input(first)
	_check(game._view_points.is_empty() and not game.link.intent.has("go"), "Pinch moved the party")
	game.hud.zoom.button_down.emit()
	game.hud.zoom_started -= 600
	game.hud.zoom.pressed.emit()
	_check(game.touch_photo and not game.hud.visible and not game.sky.visible, "Photo kept the interface")
	press.pressed = true
	game._unhandled_input(press)
	press.pressed = false
	game._input(press)
	_check(not game.touch_photo and game.hud.visible and game.sky.visible, "Tap did not restore controls")
	_check(not game.link.intent.has("go"), "Photo dismissal moved the party")
	game._start_photo()
	var cancel := InputEventKey.new()
	cancel.pressed = true
	cancel.keycode = KEY_ESCAPE
	game._unhandled_input(cancel)
	_check(game.hud.visible and game._field_open(), "Back opened another menu")
