extends Node

var game
var prefix: String
var film := false
var start_ms := 0
var frame_number := 0
var exposures := {}


func _process(_dt: float) -> void:
	if not film:
		return
	var due := int((Time.get_ticks_msec() - start_ms) * 0.012)
	if due < frame_number:
		return
	frame_number = due + 1
	await RenderingServer.frame_post_draw
	if is_inside_tree():
		get_viewport().get_texture().get_image().save_jpg(prefix + "-film/%06d.jpg" % due, 0.88)


func shot(label: String) -> void:
	if DisplayServer.get_name() == "headless":
		return
	await RenderingServer.frame_post_draw
	var image := get_viewport().get_texture().get_image()
	var code := image.save_png(prefix + "-" + label + ".png")
	print(
		"FIELD PROOF ",
		label,
		" ",
		code,
		" position ",
		game.center,
		" ",
		game.state.get("message", "")
	)


func pause(seconds: float) -> void:
	await get_tree().create_timer(seconds).timeout


# A cold renderer and the first full server snapshot can both take
# longer than the short exposure delays used for the screenshots.
func _await_snapshot(ready: Callable, stage: String) -> bool:
	var deadline := Time.get_ticks_msec() + 20000
	while not ready.call():
		if Time.get_ticks_msec() >= deadline:
			await shot(stage + "-timeout")
			push_error("Missing expedition snapshot for " + stage)
			get_tree().quit(1)
			return false
		await get_tree().process_frame
	return true


func key(code: Key) -> void:
	for down in [true, false]:
		var input := InputEventKey.new()
		input.keycode = code
		input.pressed = down
		Input.parse_input_event(input)
		await get_tree().process_frame


# Use actual controls and let the actor advance on the normal render clock.
func _lessons(creator) -> bool:
	for i in creator.roster.size():
		creator._choose(i)
		if not await _await_snapshot(func(): return creator.actor != null, "practice-model"):
			return false
		var hero: Dictionary = creator.roster[i]
		for j in hero.classes.size():
			var path: Dictionary = hero.classes[j]
			var label: String = hero.id + "-" + path.id
			creator.classes[j].pressed.emit()
			await pause(.12)
			creator.practice.pressed.emit()
			await pause(.31)
			if (
				not creator.actor.practicing
				or creator.actor.healing != (path.role == "Healer")
				or creator.actor.bones.career != path.title
				or creator.actor.attire._armor != path.starter_armor
				or game.booted
			):
				push_error("Wrong lesson or equipment for " + label)
				return false
			await shot("practice-" + label)
			if not await _await_snapshot(func(): return not creator.actor.practicing, label):
				return false
		# Switch immediately after starting another lesson.
		creator.practice.pressed.emit()
		creator.classes[0].pressed.emit()
		if creator.actor.practicing or creator.actor.attack > 0. or creator.actor.bones.support.mending():
			push_error("Lesson survived a class change")
			return false
	creator._choose(0)
	if not await _await_snapshot(func(): return creator.actor != null, "practice-return"):
		return false
	# The creator receives the setting on every server refresh. Change
	# the in-memory preference only inside this disposable tour.
	var settings = game.shelf.settings
	var original: int = settings.values.motion
	settings.values.motion = 1
	if not await _await_snapshot(func(): return creator.reduced_motion, "practice-motion"):
		return false
	creator.armor_button.pressed.emit()
	if creator.zoom != creator.ARMOR_VIEW:
		return false
	creator._specialize(1)
	if creator.zoom != creator.ARMOR_VIEW:
		return false
	creator._specialize(0)
	creator.practice.pressed.emit()
	await pause(.25)
	if creator.zoom != 1. or creator.framing != 0.:
		push_error("Reduced motion added an automatic turn")
		return false
	if not await _await_snapshot(func(): return creator.zoom == creator.ARMOR_VIEW, "practice-zoom"):
		return false
	settings.values.motion = 0
	if not await _await_snapshot(func(): return not creator.reduced_motion, "practice-normal"):
		return false
	creator.zoom_button.pressed.emit()
	if creator.zoom != 5.:
		return false
	creator.zoom_button.pressed.emit()
	if creator.zoom != 1.:
		return false
	creator._spin(1)
	await pause(.5)
	creator.practice.pressed.emit()
	await pause(.32)
	settings.values.motion = original
	if absf(angle_difference(creator.actor.rotation.y, creator.turn)) > .01:
		push_error("Overrode manual orientation")
		return false
	return true


func _check_first_quest() -> bool:
	var story: Dictionary = game.state.story
	var site_id: String = story.get("action", "").trim_prefix("use:")
	if not story.get("offer") or not game.sites.has(site_id):
		push_error("Missing first quest site for " + story.id)
		return false
	if game.curtain.visible:
		await key(KEY_SPACE)
	var site: Dictionary = game.sites[site_id]
	game.link.navigate(Vector2(site.x, site.z))
	var in_reach := func():
		return not game.state.get("path") and game.hud.options and game.hud.options[0].id == site_id
	if not await _await_snapshot(in_reach, "first quest in reach " + story.id):
		return false
	await key(KEY_F)
	var offered := func():
		var replies = game.council.card.get("replies")
		return game.council.visible and replies and replies[0].id == "opening:" + story.id
	if not await _await_snapshot(offered, "first quest offer " + story.id):
		return false
	await key(KEY_ENTER)
	var accepted := func():
		var current: Dictionary = game.state.story
		return not game.council.visible and current.id == story.id and not current.get("offer") and current.action != story.action
	if not await _await_snapshot(accepted, "first quest acceptance " + story.id):
		return false
	return await _check_story_map()


func _check_story_map() -> bool:
	var story: Dictionary = game.state.story
	var speaker: String = story.get("reminder_site", "")
	var link := "reminder:" + speaker
	var chart = game.atlas
	var book = game.bag
	var start: Vector2 = chart.center
	var guidance: String = game.state.guidance
	await key(KEY_J)
	if not speaker or not book.visible or book.selection != "quests/" + story.id or ("[url=" + link + "]") not in book.lore.text:
		push_error("Missing story help in first quest journal for " + story.id)
		return false
	book.lore.meta_clicked.emit(link)
	await get_tree().process_frame
	chart.compass.inspect(chart)
	if book.visible or not chart.expanded or chart.service.get("id") != speaker or chart.compass.target_id != speaker:
		push_error("Missing story speaker on map for " + story.id)
		return false
	await key(KEY_ESCAPE)
	if chart.expanded or book.visible or chart.service or chart.center != start or game.state.get("path") or game.state.guidance != guidance:
		push_error("Story help changed position, guidance or open panels for " + story.id)
		return false
	return true


func run(parent: Node, file: String) -> void:
	game = parent
	prefix = file
	if OS.get_environment("FIELD_FILM"):
		DirAccess.make_dir_recursive_absolute(prefix + "-film")
		start_ms = Time.get_ticks_msec()
		film = true
	var desktop_check := DisplayServer.get_name() == "headless" and OS.has_environment("FIELD_SMOKE_ORIGIN")
	if not desktop_check:
		await pause(3)
	if OS.get_environment("FIELD_FOUNDER") and not game.booted:
		if not await _await_snapshot(
			func(): return game.founding and game.founding.actor, "creation"
		):
			return
		assert(game.get_viewport().disable_3d, "World rendering behind the creator")
		await shot("creation")
		if OS.get_environment("FIELD_PRACTICE"):
			var passed := await _lessons(game.founding)
			await game.shutdown(0 if passed else 1)
			return
		if OS.get_environment("FIELD_HOMELANDS"):
			var creator = game.founding
			creator.homeland_button.pressed.emit()
			for i in creator.roster.size():
				creator._choose(i)
				var id: String = creator.roster[i].id
				if not creator.workshops.has(id) or not creator.artisans.has(id) or creator.begin.visible:
					push_error("Missing workshop or exposed Begin for " + id)
					await game.shutdown(1)
					return
				await pause(.25)
				await shot("home-" + id)
			creator.back_to_classes.pressed.emit()
		var hunt := OS.get_environment("FIELD_RUPTURE")
		var index := 4
		var smoke_origin := OS.get_environment("FIELD_SMOKE_ORIGIN")
		if DisplayServer.get_name() == "headless" and smoke_origin:
			index = game.founding.roster.find_custom(func(hero): return hero.id == smoke_origin)
			if index < 0:
				push_error("Unknown starting hero " + smoke_origin)
				await game.shutdown(1)
				return
		elif hunt:
			index = game.founding.roster.find_custom(func(hero): return hero.id == hunt)
			if index < 0 or hunt not in ["rook", "fenn"]:
				push_error("FIELD_RUPTURE expects rook or fenn")
				await game.shutdown(1)
				return
		game.founding._choose(index)
		var options: Array = game.founding.roster[index].classes
		var choice := 0
		var requested := OS.get_environment("FIELD_SMOKE_CLASS") if desktop_check else ""
		if requested:
			choice = options.find_custom(func(option): return option.id == requested)
			if choice < 0:
				push_error("Unavailable class " + requested + " for " + smoke_origin)
				await game.shutdown(1)
				return
		game.founding._specialize(choice)
		game.founding.nickname.text = "Robin"
		if desktop_check:
			var option: Dictionary = options[choice]
			var model := preload("res://field_actor.gd").model({"hero_id": game.founding.roster[index].id})
			var equipped := func():
				var preview = game.founding.actor
				return preview and preview.kind == model and preview.attire._armor == option.starter_armor and preview.attire._title == option.title
			if not await _await_snapshot(equipped, "creator equipment " + smoke_origin):
				return
		else:
			await pause(1)
		await shot("chosen")
		game.founding._enter()
		if not await _await_snapshot(
			func(): return game.booted and game.state.get("party"), "opening"
		):
			return
		await pause(1)
		assert(not game.get_viewport().disable_3d, "Field still hidden after creation")
		if DisplayServer.get_name() == "headless":
			var ready: bool = (
				not game.get_viewport().disable_3d
				and game.state.party.size() == 1
				and game.state.party[0].name == "Robin"
				and game.state.level == 1
				and game.state.story.id == game.state.party[0].hero_id
			)
			if ready and desktop_check:
				var kit: Dictionary = options[choice]
				var member: Dictionary = game.state.party[0]
				ready = (
					member.class_name == kit.title and member.role == kit.role
					and member.starter_armor == kit.starter_armor and member.starter_prop == kit.starter_prop
					and member.starter_weapon == kit.lesson.weapon and member.max_hp == kit.lesson.max_hp
					and member.armor == kit.lesson.armor and member.power == kit.lesson.power
				)
				if not ready:
					push_error("Starting kit differs from preview for " + member.hero_id + " " + kit.id)
				else:
					ready = await _check_first_quest()
			if ready:
				print("Kithlands headless arrival passed")
			await game.shutdown(0 if ready else 1)
			return
		await shot("opening")
		if game.curtain.visible:
			await key(KEY_SPACE)
		await pause(1)
		assert(game.state.party.size() == 1 and game.state.party[0].name == "Robin")
		await shot("homeland")
		if hunt:
			await _first_cast(hunt)
			return
		game.order("story:leave")
		if not await _await_snapshot(func(): return not game.state.story.id, "camp"):
			return
		await pause(1)
		if game.curtain.visible:
			await key(KEY_SPACE)
		await pause(.6)
	await _tour()


func _pointer(button: MouseButton, down: bool, at: Vector2) -> void:
	var event := InputEventMouseButton.new()
	event.position = at
	event.button_index = button
	event.pressed = down
	Input.parse_input_event(event)
	await get_tree().process_frame
	await get_tree().process_frame


func _hold(code: Key, down: bool) -> void:
	var input := InputEventKey.new()
	input.keycode = code
	input.pressed = down
	Input.parse_input_event(input)
	await get_tree().process_frame
	await get_tree().process_frame


func _mount_check() -> bool:
	await key(KEY_M)
	await pause(.3)
	await shot("stable-map")
	await key(KEY_M)
	await key(KEY_O)
	await pause(.3)
	await shot("mount-party")
	if not game.bag.shortcut.is_visible_in_tree():
		return false
	game.bag.shortcut.grab_focus()
	await key(KEY_ENTER)
	await pause(.35)
	if not game.stable.curtain.visible:
		return false
	await key(KEY_ESCAPE)
	if not game.bag.visible or game.bag.page != "party":
		return false
	await key(KEY_ESCAPE)
	var actor = game.actors[game.state.party[int(game.state.leader)].id]
	await key(KEY_F)
	if not await _await_snapshot(func(): return game.bag.visible, "trade"):
		return false
	await pause(.3)
	await shot("merchant")
	if not game.bag.shortcut.is_visible_in_tree() or game.bag.page != "shop":
		return false
	game.bag.shortcut.grab_focus()
	await key(KEY_ENTER)
	await pause(.5)
	await shot("stable")
	if not game.stable.curtain.visible or game.stable.action.disabled:
		return false
	var gold: int = game.state.gold
	game.stable.gait.grab_focus()
	await key(KEY_ENTER)
	await pause(.35)
	if not game.stable.running:
		return false
	game.stable.jump.grab_focus()
	await key(KEY_ENTER)
	if not game.stable.leap:
		return false
	while game.stable.leap and game.stable.leap.flight < .48:
		await get_tree().process_frame
	await shot("stable-jump")
	while game.stable.leap:
		await get_tree().process_frame
	game.stable.gait.grab_focus()
	await key(KEY_ENTER)
	if game.stable.running or game.stable.reviewing or game.state.gold != gold or actor.mount:
		return false
	game.stable.action.grab_focus()
	await key(KEY_ENTER)
	await shot("price")
	await key(KEY_ESCAPE)
	if game.stable.reviewing or game.state.mount.owned:
		return false
	for i in 2:
		game.stable.action.grab_focus()
		await key(KEY_ENTER)
	if not await _await_snapshot(func(): return game.state.mount.owned, "owned"):
		return false
	await pause(.25)
	await shot("owned")
	game.stable.action.grab_focus()
	await key(KEY_ENTER)
	if not await _await_snapshot(func(): return actor.mount != null, "saddle"):
		return false
	game.lens = .42
	game.orbit = actor.rotation.y + 1.6
	await pause(.8)
	await shot("ride")
	var marker = game.markers[game.state.mount.vendor]
	if not marker.is_visible_in_tree() or not marker.badge or not marker.badge.visible:
		return false
	var click: Vector2 = game.camera.unproject_position(marker.click_point())
	if preload("res://field_sign.gd").raised_head(game.camera, actor).has_point(click):
		return false
	await _pointer(MOUSE_BUTTON_LEFT, true, click)
	await _pointer(MOUSE_BUTTON_LEFT, false, click)
	if not await _await_snapshot(func(): return game.bag.visible, "mounted-trade"):
		return false
	if game.bag.page != "shop" or actor.mount:
		return false
	await key(KEY_ESCAPE)
	await key(KEY_F4)
	if not await _await_snapshot(func(): return actor.mount != null, "remount"):
		return false
	await pause(.45)
	await _hold(KEY_W, true)
	await key(KEY_SPACE)
	if not actor.jumping:
		return false
	var bound = actor.bones.leap
	while actor.jumping and bound.flight < .48:
		await get_tree().process_frame
	await shot("leap")
	while actor.jumping and bound.flight < .82:
		await get_tree().process_frame
	await shot("reach")
	await _hold(KEY_W, false)
	await pause(.75)
	await key(KEY_F4)
	if not await _await_snapshot(func(): return actor.mount == null, "dismount"):
		return false
	await pause(.4)
	await shot("walk")
	return not actor.mount and not actor.jumping and absf(actor.rig.position.y) < .15


func _jump_check() -> bool:
	var hero: Dictionary = game.state.party[int(game.state.leader)]
	var actor = game.actors[hero.id]
	var start: Vector3 = actor.position
	await key(KEY_B)
	await key(KEY_SPACE)
	if actor.jumping:
		return false
	await key(KEY_ESCAPE)
	await key(KEY_HOME)
	await key(KEY_SPACE)
	if not actor.jumping:
		return false
	await pause(.32)
	await shot("jump")
	if actor.rig.position.y < .25 or actor.position.distance_to(start) > .05:
		return false
	await pause(.8)
	if actor.jumping or absf(actor.rig.position.y) > .15:
		return false
	await shot("land")
	await _hold(KEY_W, true)
	await key(KEY_SPACE)
	await pause(.31)
	await shot("stride")
	await _hold(KEY_W, false)
	await pause(.9)
	return not actor.jumping and actor.position.distance_to(start) > .5


func _controls() -> bool:
	var at := get_viewport().get_visible_rect().size * .5
	var delta := Vector2(144, 40)
	for button in [MOUSE_BUTTON_LEFT, MOUSE_BUTTON_RIGHT]:
		await _hold(KEY_W, true)
		var forward: Vector2 = game.link.axis
		await _pointer(button, true, at)
		var move := InputEventMouseMotion.new()
		move.position = at + delta
		move.relative = delta
		Input.parse_input_event(move)
		await pause(.22)
		if not game.looking or is_finite(game.travel_bearing) != (button == MOUSE_BUTTON_LEFT):
			return false
		if button == MOUSE_BUTTON_LEFT:
			await _pointer(button, false, at + delta)
			await _pointer(button, true, at)
			Input.parse_input_event(move)
			await pause(.12)
			if not game.looking or forward.dot(game.link.axis) < .99:
				return false
		var alignment: float = forward.dot(game.link.axis)
		await _hold(KEY_W, false)
		if button == MOUSE_BUTTON_LEFT and alignment < .99:
			return false
		if button == MOUSE_BUTTON_RIGHT and alignment > .90:
			return false
		await _pointer(button, false, at + delta)
		var reverse: bool = button == MOUSE_BUTTON_RIGHT
		game.shelf.settings.values.wheel = int(reverse)
		var closer := MOUSE_BUTTON_WHEEL_UP if reverse else MOUSE_BUTTON_WHEEL_DOWN
		var farther := MOUSE_BUTTON_WHEEL_DOWN if reverse else MOUSE_BUTTON_WHEEL_UP
		await _pointer(farther, true, at)
		await _pointer(farther, false, at)
		if game.lens <= 1.:
			return false
		for i in 2:
			await _pointer(closer, true, at)
			await _pointer(closer, false, at)
		game.shelf.settings.values.wheel = 0
		await pause(.22)
		await shot("look-" + str(button))
		if game.looking or game.orbit == 0. or game.tilt == 0. or game.lens >= 1. or game.state.path:
			return false
		await key(KEY_BACKSLASH)
		if absf(game.orbit) > .001 or game.tilt != 0. or game.lens != 1.:
			return false
	await _pointer(MOUSE_BUTTON_LEFT, true, at)
	await _pointer(MOUSE_BUTTON_RIGHT, true, at)
	if game.link.axis.length() < .9:
		return false
	await _pointer(MOUSE_BUTTON_LEFT, false, at)
	await _pointer(MOUSE_BUTTON_RIGHT, false, at)
	if not game.link.axis.is_zero_approx():
		return false
	await _pointer(MOUSE_BUTTON_MIDDLE, true, at)
	await _pointer(MOUSE_BUTTON_MIDDLE, false, at)
	if not game.auto_run or game.link.axis.length() < .9:
		return false
	await _hold(KEY_S, true)
	await _hold(KEY_S, false)
	if game.auto_run:
		return false
	for item in [[KEY_B, "bag"], [KEY_K, "craft"], [KEY_I, "equipment"], [KEY_J, "quests"], [KEY_O, "party"], [KEY_R, "roster"]]:
		await key(item[0])
		await pause(.25)
		await shot(item[1])
		if not game.bag.visible or game.bag.page != item[1]:
			return false
		await key(KEY_ESCAPE)
	await key(KEY_M)
	await pause(.25)
	await shot("atlas")
	if not game.atlas.expanded or game.bag.visible:
		return false
	await key(KEY_ESCAPE)
	return not game.atlas.expanded and not game.bag.visible


func _tour() -> void:
	if not game.booted:
		await shot("failed")
		get_tree().quit(1)
		return
	if OS.get_environment("FIELD_GRAVEYARD"):
		if game.curtain.visible:
			await key(KEY_SPACE)
		if not await _await_snapshot(func(): return game.spirits.stage == "fallen", "fall"):
			return
		await shot("fallen")
		await key(KEY_ESCAPE)
		if not await _await_snapshot(func(): return not game.shelf.cards.is_empty(), "fallen saves"):
			return
		await shot("fallen-saves")
		await key(KEY_ESCAPE)
		await pause(.3)
		if OS.get_environment("FIELD_GRAVEYARD") == "revive":
			game.spirits.revive.pressed.emit()
			if not await _await_snapshot(func(): return game.spirits.stage == "weak", "weak"):
				return
			await pause(.6)
			await shot("weak")
		else:
			await key(KEY_F)
			if not await _await_snapshot(func(): return game.spirits.stage == "spirit", "spirit"):
				return
			await pause(.6)
			await shot("spirit")
			await key(KEY_F)
			if not await _await_snapshot(func(): return game.spirits.action == "reclaim", "reclaim"):
				return
			await shot("body")
			await key(KEY_F)
			if not await _await_snapshot(func(): return not game.spirits.visible, "alive"):
				return
			await shot("alive")
		await game.shutdown()
		return
	if OS.get_environment("FIELD_MOUNT"):
		if game.curtain.visible:
			await key(KEY_SPACE)
		var passed := await _mount_check()
		if not passed:
			push_error("Field riding failed")
		await game.shutdown(0 if passed else 1)
		return
	if OS.get_environment("FIELD_JUMP"):
		if game.curtain.visible:
			await key(KEY_SPACE)
		var passed := await _jump_check()
		if not passed:
			push_error("Field jump failed")
		await game.shutdown(0 if passed else 1)
		return
	if OS.get_environment("FIELD_CONTROLS"):
		if game.curtain.visible:
			await key(KEY_SPACE)
		var passed := await _controls()
		if not passed:
			push_error("Field controls failed")
		await game.shutdown(0 if passed else 1)
		return
	if OS.get_environment("FIELD_COUNCIL"):
		if game.curtain.visible:
			await key(KEY_SPACE)
		await key(KEY_F)
		if not await _await_snapshot(func(): return game.council.visible, "discussion"):
			return
		await shot("paths")
		await key(KEY_UP)
		await pause(.25)
		await shot("review")
		await key(KEY_ESCAPE)
		await key(KEY_F)
		if not await _await_snapshot(func(): return game.council.visible, "revisit"):
			return
		if game.council.selected or game.council.card.solved:
			push_error("Escape retained or committed a choice")
			get_tree().quit(1)
			return
		await key(KEY_DOWN)
		await key(KEY_DOWN)
		await key(KEY_ENTER)
		if not await _await_snapshot(func(): return game.council.card.get("solved", false), "pledge"):
			return
		await pause(.6)
		await shot("promised")
		await key(KEY_ENTER)
		await finish()
		return
	if OS.get_environment("FIELD_SETTINGS"):
		var prefs = game.shelf.settings
		if not await _await_snapshot(func(): return prefs.loaded and not prefs.busy, "preferences"):
			return
		await key(KEY_F9)
		await pause(.35)
		await shot("preferences")
		var initial: Dictionary = prefs.values.duplicate()
		prefs.buttons.motion.pressed.emit()
		await pause(.3)
		await shot("motion-preview")
		await key(KEY_ESCAPE)
		await pause(.2)
		if prefs.visible or prefs.values != initial:
			push_error("Failed to restore settings on Escape")
			get_tree().quit(1)
			return
		await key(KEY_F9)
		prefs.buttons.motion.pressed.emit()
		prefs.finish.pressed.emit()
		if not await _await_snapshot(func(): return not prefs.visible, "preferences-save"):
			return
		await key(KEY_F9)
		await pause(.35)
		await shot("motion-saved")
		if not prefs.visible or prefs.values.motion == initial.motion:
			push_error("Missing motion setting after reopening")
			get_tree().quit(1)
			return
		await finish()
		return
	if OS.get_environment("FIELD_SHELF"):
		await key(KEY_F8)
		if not await _await_snapshot(func(): return game.shelf.cards.size() == 9, "shelf"):
			return
		await pause(.45)
		await shot("menu")
		await key(KEY_3)
		await pause(.2)
		await shot("focus")
		await key(KEY_ESCAPE)
		await pause(.4)
		await shot("resumed")
		await finish()
		return
	if OS.get_environment("FIELD_REEFGLASS"):
		var ready := func(): return game.state.get("frontier", {}).get("aftermath", false) and not game.curtain.visible
		if not await _await_snapshot(ready, "reefglass"):
			return
		await pause(.45)
		await shot("reefglass")
		var shard: MeshInstance3D = game.frontier._markers[game.state.frontier.next_site].shard
		var click := InputEventMouseButton.new()
		click.position = game.camera.unproject_position(shard.to_global(shard.get_aabb().get_center()))
		click.button_index = MOUSE_BUTTON_RIGHT
		click.pressed = true
		game.handle_click(click)
		if not await _await_snapshot(func(): return game.state.frontier.next_site == "cf17" and not shard.visible, "collected"):
			return
		await pause(.45)
		await shot("collected")
		await finish()
		return
	if OS.get_environment("FIELD_DEN"):
		await key(KEY_TAB)
		if not await _await_snapshot(func(): return game.state.target == "vault_hound", "den"):
			return
		await pause(.45)
		await shot("den")
		if OS.get_environment("FIELD_COUNTER"):
			game.order("engage:vault_hound")
			var ready := func(): return game.state.skills.any(func(s): return s.get("counter", false))
			if not await _await_snapshot(ready, "counter"):
				return
			await shot("counter")
			await finish()
			return
		await key(KEY_H)
		await pause(.25)
		await shot("clean")
		await finish()
		return
	if OS.get_environment("FIELD_VISUAL"):
		var visual := preload("res://visual_benchmark.gd").new()
		add_child(visual)
		await visual.record(game, self)
		return
	await shot("camp")
	if OS.get_environment("FIELD_SPECIMENS"):
		await specimens()
		await finish()
		return
	if OS.get_environment("FIELD_PICK"):
		await check_picking()
		await finish()
		return
	if OS.get_environment("FIELD_FIND"):
		await discovery()
		await finish()
		return
	if OS.get_environment("FIELD_CLASSES"):
		await choose_classes()
	if OS.get_environment("FIELD_ADVENTURE") and not OS.get_environment("FIELD_ORIGINS"):
		await adventure()
		await finish()
		return
	if OS.get_environment("FIELD_ORIGINS"):
		await explore_origins()
		return
	await key(KEY_M)
	await pause(0.3)
	await shot("atlas")
	await key(KEY_M)
	await key(KEY_TAB)
	await pause(0.3)
	await shot("selected")
	game.navigate(Vector2(2.4, 0))
	await pause(1.55)
	await shot("bridge")
	await pause(1.2)
	await key(KEY_2)
	await pause(0.18)
	await key(KEY_1)
	await pause(0.4)
	await shot("combat")
	for i in range(8):
		await pause(1)
		if game.state.combat:
			if game.state.skills[0].remaining <= 0:
				await key(KEY_1)
		else:
			break
	await shot("reward")
	if not game.state.get("loot", []).is_empty():
		var gold_before := int(game.state.gold)
		await key(KEY_Y)
		if not await _await_snapshot(func(): return game.spoils.visible, "open-loot"):
			return
		await shot("inspect-loot")
		for item in game.spoils._shown.get("items", []):
			if item.slot:
				game.spoils._read(item.id)
				await pause(.35)
				await shot("compare-drop")
				await key(KEY_ESCAPE)
				if not game.spoils.visible or game.spoils._reading != "" or int(game.state.gold) != gold_before:
					push_error("Reading an item changed the loot")
					get_tree().quit(1)
					return
				break
		game.spoils._request("all")
		if not await _await_snapshot(
			func(): return not game.spoils.visible and game.state.gold > gold_before,
			"take-loot"
		):
			return
		await shot("collected")
	game.order("use:recruit")
	await pause(4)
	await shot("roster")
	game.bag.handle_escape()
	await key(KEY_B)
	await pause(0.25)
	await shot("bag")
	await key(KEY_ESCAPE)
	game.order("use:warden")
	await pause(6)
	await shot("journal")
	await key(KEY_ESCAPE)
	await pause(0.4)
	await shot("village")
	await finish()


# Watch a real cast from a new founder. Only use ordinary movement and
# engagement commands. Measure the release from the first visible wave.
func _first_cast(id: String) -> void:
	if OS.get_environment("FIELD_CLEAN") == "1":
		await key(KEY_H)
		if game.hud.visible:
			push_error("HUD still visible in combat proof")
			await game.shutdown(1)
			return
	var foe := "origin_" + id + "_1"
	var find_foe := func():
		for enemy in game.state.enemies:
			if enemy.id == foe:
				return enemy
		return {}
	if not await _await_snapshot(func(): return not find_foe.call().is_empty(), "opponent"):
		return
	var target: Dictionary = find_foe.call()
	var at := Vector2(target.x, target.z)
	game.navigate(at)
	var ready := func():
		var hero: Dictionary = game.state.party[0]
		return Vector2(hero.x, hero.z).distance_to(at) < 19.
	if not await _await_snapshot(ready, "approach"):
		return
	game.order("engage:" + foe)
	if not await _await_snapshot(func(): return find_foe.call().get("radius", 0.) > 0., "warning"):
		return
	await shot("warning")
	var wave := {}
	var released := func():
		for effect in game.powers.get_children():
			if effect.get_script() == preload("res://rupture.gd"):
				wave.node = effect
				return true
		return false
	if not await _await_snapshot(released, "impact"):
		return
	# Capture the material phase that was drawn. Encoding the first PNG
	# in the middle of the release used to push the second past its peak.
	var frames := {}
	var sampled := {}
	var phases := {"impact": .16, "crest": .45}
	for label in phases:
		while is_instance_valid(wave.node):
			await RenderingServer.frame_post_draw
			if not is_instance_valid(wave.node):
				break
			var age: float = wave.node.material_override.get_shader_parameter("age")
			if age < phases[label] - .025:
				continue
			if age <= phases[label] + .10:
				frames[label] = get_viewport().get_texture().get_image()
				sampled[label] = age
			break
		if not frames.has(label):
			push_error("Missed release phase " + label)
			await game.shutdown(1)
			return
	for label in frames:
		if frames[label].save_png(prefix + "-" + label + ".png") != OK:
			await game.shutdown(1)
			return
	var report := FileAccess.open(prefix + "-phases.json", FileAccess.WRITE)
	if not report:
		await game.shutdown(1)
		return
	report.store_string(JSON.stringify(sampled))
	report.close()
	await pause(.60)
	await shot("recovery")
	await finish()


func explore_origins() -> void:
	await key(KEY_R)
	await pause(0.45)
	await shot("roster")
	game.bag.handle_escape()
	for id in OS.get_environment("FIELD_ORIGINS").split(","):
		game.order("story:" + id)
		# A slow stream can leave the previous chapter's farewell on screen.
		# Wait for the requested chapter before timing its opening card.
		if not await _await_snapshot(func(): return game.state.story.id == id, id + "-enter"):
			return
		await pause(1.4)
		await shot(id + "-intro")
		if game.curtain.visible:
			await key(KEY_SPACE)
		await pause(0.45)
		if OS.get_environment("FIELD_RAIN"):
			game.order("sky:look:rain")
			if not await _await_snapshot(func(): return game.state.sky.look == "rain", "rain"):
				return
			await pause(.62)
		await shot(id + "-arrival")
		if id in ["rook", "fenn"] and OS.get_environment("FIELD_RENEWAL"):
			await compare_restoration(id)
		if id == "rook" and OS.get_environment("FIELD_BANK"):
			await compare_lava()
		if OS.get_environment("FIELD_ORBIT"):
			await orbit_review(id)
		if OS.get_environment("FIELD_OBJECTS"):
			await preload("res://story_gallery.gd").capture(self, game, id)
		if OS.get_environment("FIELD_GALLERY"):
			await photograph(id)
		if OS.get_environment("FIELD_VISTA"):
			await vista(id)
		if game.state.story.id != id:
			push_error("Failed to enter " + id)
			get_tree().quit(1)
			return
		await key(KEY_M)
		await pause(0.4)
		await shot(id + "-map")
		await key(KEY_M)
		if OS.get_environment("FIELD_SHORT"):
			game.order("story:leave")
			if not await _await_snapshot(func(): return not game.state.story.id, id + "-leave"):
				return
			await pause(.45)
			if game.curtain.visible:
				await key(KEY_SPACE)
			continue
		var previous := ""
		var seen := {}
		# Keep a stall limit on each chapter, but don't stop a slow device
		# on the final walk home. Repeating actions cannot buy extra time.
		var milestones := {}
		var deadline := 420
		for tick in range(1260):
			var frame: Dictionary = game.state
			if not frame.story.id:
				break
			var task: String = frame.story.action
			if not milestones.has(task):
				milestones[task] = true
				deadline = tick + 420
			if tick >= deadline:
				break
			if frame.combat:
				if not seen.has(task):
					await shot(id + "-battle-" + str(seen.size()))
					seen[task] = true
				await act(frame)
			elif game.council.visible:
				var scene := "decision-" + str(seen.size())
				seen[scene] = true
				await shot(id + "-" + scene)
				if not game.council.card.solved:
					var before: Dictionary = game.council.card
					var result := id + "-" + scene + "-result"
					await key(KEY_2 if before.get("dismiss") == "unpledged:" + id + ":decline" else KEY_1)
					if game.council.confirm.visible:
						await key(KEY_ENTER)
					if not await _await_snapshot(func(): return game.council.card != before, result):
						return
					await pause(.25)
					await shot(result)
				await key(KEY_ESCAPE)
			elif frame.has("trial"):
				if not seen.has(task + "trial"):
					await shot(id + "-trial-" + str(task.right(1)))
					seen[task + "trial"] = true
				game.order(frame.trial.serial + "guide")
			elif previous != task or (not frame.path and tick % 6 == 0):
				if previous != task:
					await shot(id + "-step-" + str(task.right(1)))
				previous = task
				game.order(task)
			await pause(0.55)
		await pause(1.3)
		if game.curtain.visible:
			await key(KEY_SPACE)
		await pause(0.35)
		await shot(id + "-company")
		print(
			"CHAPTER ",
			id,
			" ",
			game.state.party.size(),
			" ",
			game.state.level,
			" ",
			game.state.message
		)
		if (
			game.state.story.id
			or not game.state.roster.any(func(h): return h.id == id and h.available)
		):
			push_error("Incomplete " + id)
			get_tree().quit(1)
			return
	if OS.get_environment("FIELD_ADVENTURE"):
		await adventure()
	await finish()


func act(frame: Dictionary) -> void:
	if OS.get_environment("FIELD_EXPOSURE"):
		var count: int = frame.party.filter(func(m): return m.get("impact", 0) > 0).size()
		if count > 0 and not exposures.has(count):
			exposures[count] = true
			await shot("threat-" + str(count))
	if frame.remaining > 0:
		return
	var windup: bool = frame.enemies.any(func(e): return e.id == frame.target and e.remaining > 0)
	var urgent: bool = frame.party.any(func(m): return m.hp > 0 and m.hp < m.max_hp * 0.45)
	for i in [4, 1, 3, 6, 8, 0, 2, 5]:
		if i in [4, 1] and not windup:
			continue
		if i in [3, 6] and not urgent:
			continue
		var skill: Dictionary = frame.skills[i]
		if skill.locked or skill.get("reason", "") or skill.remaining > 0:
			continue
		await key(KEY_1 + i)
		return


# Take proof after the authoritative response, even when shader compilation
# or low frame rates delay the request. Never infer delivery from elapsed time.
func acknowledged(id: String) -> Dictionary:
	game.order(id)
	for attempt in 5:
		var frame: Dictionary = await game.link.snapshot
		if game.link.orders.is_empty():
			return frame
	push_error("Delivery timeout for " + id)
	get_tree().quit(1)
	return {}


func ripe_crop(plot: String) -> bool:
	for tick in 300:
		var crops: Array = game.state.get("crops", [])
		if not crops.any(func(c): return c.plot == plot):
			return false
		if crops.any(func(c): return c.plot == plot and c.ripe):
			return true
		await pause(.4)
	return false


# Exercise a return trip through the live roster, with no advance, kit or currency grants.
func return_contract(hero: String) -> bool:
	var initial := -1
	for job in game.state.contracts:
		if job.id == hero and job.available:
			initial = job.clears
	if initial < 0:
		return false
	await acknowledged("swap:" + hero)
	await pause(.5)
	if not game.state.party.any(func(member): return member.hero_id == hero):
		return false
	await acknowledged("contract:" + hero)
	await acknowledged("contract:depart:" + hero)
	await pause(.8)
	var seen := {}
	var label := hero + "-trip-" + str(initial + 1)
	for tick in 700:
		var frame: Dictionary = game.state
		if game.curtain.visible:
			await key(KEY_SPACE)
		if not frame.contract_id:
			await shot(label + "-home")
			return frame.contracts.any(func(c): return c.id == hero and c.clears == initial + 1)
		var stage: String = (
			frame.story.progress.replace(" / ", "-").replace(" • Wave ", "w").replace("/", "-")
		)
		if game.council.visible and frame.get("council") and frame.council.replies.any(func(r): return r.id == "contract:claim"):
			await key(KEY_1)
			await key(KEY_ENTER)
		elif frame.combat:
			if not seen.has(stage + "fight"):
				seen[stage + "fight"] = true
				await shot(label + "-" + stage + "-fight")
			await act(frame)
		elif not frame.path and not frame.gathering:
			if not seen.has(stage):
				seen[stage] = true
				await shot(label + "-" + stage)
			if frame.nearby.any(func(option): return "use:" + option.id == frame.story.action):
				game.order(frame.story.action)
			elif tick % 5 == 0 and not game.council.visible:
				var site: Dictionary = game.sites[frame.story.action.trim_prefix("use:")]
				game.navigate(Vector2(site.x, site.z))
		await pause(.4)
	return false


func adventure() -> void:
	var road := OS.get_environment("FIELD_ADVENTURE").split(",")
	var combat_index := 0
	var stop_index := 0
	var scene := ""
	for id in road:
		stop_index += 1
		if game.curtain.visible:
			await key(KEY_SPACE)
		game.bag.handle_escape()
		if id == "orders-guide":
			await key(KEY_QUESTION)
			await pause(.35)
			for topic in ["rally", "mend", "food"]:
				game.bag._select("quests/guide_" + topic)
				if game.bag.selection != "quests/guide_" + topic:
					push_error("Could not open guide " + topic)
					get_tree().quit(1)
					return
				await pause(.32)
				await shot("help-" + topic)
			await key(KEY_ESCAPE)
			continue
		if id == "salute":
			await key(KEY_T)
			await pause(.25)
			await shot("orders-gestures")
			await key(KEY_T)
			game.lens = .42
			game._turn_view(-2.35, 0.)
			await pause(.8)
			for code in [KEY_F6, KEY_F7]:
				await key(code)
				await pause(.65)
				await shot("bow" if code == KEY_F6 else "cheer")
				await pause(1.6)
			continue
		if id == "mobile":
			for member in game.state.party:
				if member.hero_id == game.state.party[int(game.state.leader)].hero_id:
					continue
				for cycle in 3:
					game.link.intent.order = {"hero": member.hero_id, "mode": "tactics"}
					await pause(.55)
			game.link.intent.formation = "spread"
			await pause(.5)
			await key(KEY_T)
			await pause(.4)
			await shot("mobile")
			await key(KEY_ESCAPE)
			continue
		if id in ["belfry", "hound", "rescue", "flotilla"] or id.begins_with("return:"):
			var resolved: bool
			if id == "flotilla":
				resolved = await flotilla()
			elif id == "rescue":
				resolved = await rescue()
			elif id.begins_with("return:"):
				resolved = await return_contract(id.trim_prefix("return:"))
			else:
				resolved = await defeat(id)
			if not resolved:
				push_error("Unfinished encounter " + id + " " + game.state.message)
				get_tree().quit(1)
				return
			continue
		if id.begins_with("harvest:"):
			id = id.trim_prefix("harvest:")
			if not await ripe_crop(id):
				push_error("No ripe crop at " + id)
				get_tree().quit(1)
				return
		if ":" in id:
			var turn_in := id.begins_with("quest:")
			var quest := id.get_slice(":", 1)
			var reply := await acknowledged("quest:" + quest if turn_in else id)
			if turn_in:
				var choice := "complete:" + id.trim_prefix("quest:")
				var card: Dictionary = reply.get("council", {})
				if card.get("selected") != quest or not card.replies.any(func(a): return a.id == choice):
					push_error("Missing turn-in choice for " + id)
					get_tree().quit(1)
					return
				if card.errand.get("choices"):
					var selected: int = card.replies.find_custom(func(a): return a.id == choice)
					await pause(.4)
					await key(KEY_1 if selected == 0 else KEY_2)
					await pause(.25)
					await shot("choice-" + quest)
					await key(KEY_ENTER)
					if not await _await_snapshot(func(): return game.state.quests.any(func(q): return q.id == quest and q.done), quest):
						return
					reply = game.state
				else:
					reply = await acknowledged("reply:" + choice)
				if not reply.quests.any(func(q): return q.id == quest and q.done):
					push_error("Turn-in failed for " + id + "  " + reply.message)
					get_tree().quit(1)
					return
			if id.begins_with("make:") and not reply.events.any(func(e): return e.kind == "craft"):
				push_error("Craft failed for " + id + "  " + reply.message)
				get_tree().quit(1)
				return
			await pause(.35)
			await shot(id.replace(":", "-") + "-" + str(stop_index))
			continue
		if id == "wear":
			for gear in game.state.inventory:
				if gear.slot and not gear.equipped:
					await acknowledged("equip:" + gear.id)
			await key(KEY_O)
			await pause(.4)
			await shot("sheet-" + str(stop_index))
			continue
		var site: Dictionary = {}
		for node in game.world.sites:
			if node.id == id:
				site = node
		if not site:
			push_error("Unknown test site " + id)
			return
		var dest := Vector3(site.x, 0, site.z)
		var moving := false
		var landing := Vector3.INF
		if site.get("to"):
			for node in game.world.sites:
				if node.id == site.to:
					landing = Vector3(node.x, 0, node.z)
		var arrived := false
		for tick in 340:
			var state: Dictionary = game.state
			if landing.is_finite() and game.center.distance_to(landing) < 9:
				arrived = true
				break
			if state.combat:
				if moving:
					combat_index += 1
					await shot("encounter-" + str(combat_index))
				moving = false
				if 285 < game.center.x and game.center.x < 400 and state.target and tick % 3 == 0:
					var foe: Dictionary = {}
					for e in state.enemies:
						if e.id == state.target:
							foe = e
					if (
						foe
						and (
							str(foe.phase) != scene or (foe.radius > 0 and not scene.ends_with("!"))
						)
					):
						scene = str(foe.phase) + ("!" if foe.radius > 0 else "")
						await shot("queen-" + scene + "-" + str(tick))
				await act(state)
			elif not moving:
				await acknowledged("use:" + id)
				moving = true
			elif not state.path and not state.gathering:
				if (
					id == "vault_seal" and game.center.x > 285
					or id == "gateway" and game.center.x > 150
					or id == "amber_gate" and game.center.x > 310
					or id == "amber_arch" and game.center.z < -34
					or id in ["amber_return", "amber_exit"] and game.center.x < 150
					or id in ["vault_return", "vault_exit"] and game.center.x < 150
				):
					break
				if game.center.distance_to(dest) < 2.7 and site.kind != "dungeon":
					if site.get("hint") and state.message != site.hint:
						moving = false
					elif site.kind == "secret" and id in state.available:
						moving = false
					elif not landing.is_finite():
						break
				if tick % 5 == 0:
					moving = false
			await pause(0.45)
		await pause(0.75)
		await shot("stop-" + id + "-" + str(stop_index))
		if (
			(site.get("hint") and game.state.message != site.hint)
			or (site.kind == "secret" and not game.state.message.begins_with(site.name))
			or (landing.is_finite() and not arrived)
			or (not arrived and game.center.distance_to(dest) > 3 and site.kind != "dungeon")
		):
			push_error("Missed " + id)
			return
		if id == "vault_seal":
			await pause(1)
	print("END TOUR ", game.state.level, " ", game.state.gold, " ", game.state.message)


func defeat(id: String) -> bool:
	var last := ""
	var engaged := false
	for tick in 240:
		var frame: Dictionary = game.state
		for enemy in frame.enemies:
			if enemy.id != "vault_" + id:
				continue
			if enemy.hp <= 0:
				await shot(id + "-defeated")
				return true
			if not engaged or (not frame.combat and not frame.path and tick % 8 == 0):
				game.order("engage:" + enemy.id)
				engaged = true
			var phase := str(enemy.phase)
			if last != phase:
				last = phase
				await shot(id + "-" + phase + "-" + str(tick))
		if frame.combat:
			await act(frame)
		elif engaged and not frame.path and game.center.x < 150:
			return false
		await pause(.35)
	return false


# Follow the same objective command offered by the journal. Keep gathering
# uninterrupted and re-evaluate the selected enemy when a warden falls.
func rescue() -> bool:
	var last := ""
	var seen := {}
	# A whole return voyage can outlast the initial rescue. Bound each
	# objective independently and report a nonzero exit if it stalls.
	var since := 0
	for tick in 6000:
		if tick - since > 1000:
			break
		var state: Dictionary = game.state
		var mission: Dictionary = state.frontier
		if mission.done:
			await pause(1)
			await shot("home")
			return true
		if game.curtain.visible:
			await key(KEY_SPACE)
		if game.council.visible and state.get("council") and state.council.replies.any(func(r): return r.id.begins_with("frontier:claim")):
			if game.council.sheet.picking:
				await key(KEY_1)
			await key(KEY_ENTER)
		elif not mission.active:
			if tick % 10 == 0:
				game.order(mission.action)
		elif state.combat:
			for e in state.enemies:
				if e.id == state.target:
					var tag := str(e.id) + "-" + str(e.phase) + ("-cast" if e.radius > 0 else "")
					if not seen.has(tag):
						await shot(tag)
						seen[tag] = true
					if e.id == "cf_boss":
						for enemy in state.enemies:
							if enemy.id in ["cf_left", "cf_right"] and enemy.hp > 0:
								game.order("engage:" + enemy.id)
								break
			await act(state)
		elif not state.gathering:
			if last != mission.next_site:
				since = tick
				last = mission.next_site
				await shot(last)
				if last == "cf01":
					await key(KEY_J)
					await pause(.35)
					await shot("rescue-journal")
					game.bag.handle_escape()
					await key(KEY_M)
					await pause(.35)
					await shot("rescue-map")
					await key(KEY_M)
			if not state.path and tick % 4 == 0:
				if state.nearby.any(func(o): return o.id == mission.next_site):
					game.order(mission.action)
				elif game.sites.has(mission.next_site):
					var site: Dictionary = game.sites[mission.next_site]
					game.navigate(Vector2(site.x, site.z))
		elif not seen.has(state.gathering):
			seen[state.gathering] = true
			await shot("work-" + state.gathering)
		await pause(.47)
	push_error("Unfinished expedition at " + last)
	return false


func choose_classes() -> void:
	game.bag.show_page("powers")
	await pause(.6)
	await shot("basics")
	game.bag.handle_escape()
	for id in OS.get_environment("FIELD_CLASSES").split(","):
		await key(KEY_R)
		await pause(.4)
		game.bag._select("roster/" + id)
		await pause(.6)
		await shot(id + "-ancestry")
		game.bag.picker.toggle.pressed.emit()
		await pause(1.4)
		await shot(id + "-options")
		game.bag.picker.buttons[1].pressed.emit()
		await pause(1.3)
		await shot(id + "-changed")
		game.bag.handle_escape()
		if game.bag.visible:
			game.bag.handle_escape()
		await pause(.4)


func discovery() -> void:
	if "options" in game.atlas:
		game.atlas.options.display()
		await pause(.6)
		await shot("settings")
		game.atlas.options.hide()
	if game.state.party.size() == 1:
		game.hud.march.pressed.emit()
		await pause(.5)
		await shot("recruit")
		game.bag.handle_escape()
	for i in game.hud.options.size():
		if game.hud.options[i].id == "@roster":
			game.hud.nearby[i].button_down.emit()
			game.hud.nearby[i].pressed.emit()
			await pause(.5)
			await shot("recruit")
			game.bag.handle_escape()
			break
	for id in ["mint", "plot", "millrace"]:
		var event := InputEventMouseButton.new()
		event.button_index = MOUSE_BUTTON_LEFT
		event.pressed = true
		event.position = game.camera.unproject_position(game.resources[id])
		game.handle_click(event)
		await pause(2.5)
		await shot("found-" + id)
	await key(KEY_M)
	await pause(.6)
	await shot("big-map")


# Render the homeland backplates from the shipped models and environment.
func photograph(id: String) -> void:
	game.link.set_process(false)
	while game.link.in_flight:
		await get_tree().process_frame
	game.set_process(false)
	game.sky.hide()
	game.hud.hide()
	var hidden: Array[Node3D] = []
	for node in game.actors.values() + game.markers.values():
		if node is Node3D and node.visible:
			hidden.append(node)
			node.hide()
	game.camera.position = game.center + Vector3(-3.6, 3.55, 7.2)
	game.camera.look_at(game.center + Vector3(0, 1.88, -3.85))
	await pause(.55)
	await RenderingServer.frame_post_draw
	var render := get_viewport().get_texture().get_image()
	var side := mini(render.get_width(), render.get_height())
	var start := (render.get_size() - Vector2i(side, side)) / 2
	var plate := render.get_region(Rect2i(start.x, start.y, side, side))
	plate.resize(208, 208, Image.INTERPOLATE_LANCZOS)
	var path := OS.get_environment("FIELD_GALLERY").path_join(id + ".webp")
	if plate.save_webp(path, true, .86) != OK:
		push_error("Cannot render " + path)
		get_tree().quit(1)
	game.link.set_process(true)
	for node in hidden:
		node.show()
	game.sky.show()
	game.hud.show()
	game.set_process(true)


# Same arrival state, using a lower camera for the architectural review.
func vista(id: String) -> void:
	game.set_process(false)
	game.sky.hide()
	game.hud.hide()
	var eye: Vector3 = game.center + Vector3(-3.6, 3.55, 7.2)
	game.camera.position = eye
	game.camera.look_at(game.center + Vector3(0, 1.38, -3.85))
	await pause(.55)
	await shot(id + "-vista")
	game.sky.show()
	game.hud.show()
	game.set_process(true)


func finish() -> void:
	await game.shutdown()


# Photograph field specimens where players find them, with the live terrain,
# neighbouring vegetation and lighting. No commands or save edits.
func specimens() -> void:
	game.link.set_process(false)
	while game.link.in_flight:
		await get_tree().process_frame
	game.set_process(false)
	game.sky.hide()
	game.hud.hide()
	for node in game.actors.values() + game.markers.values():
		node.hide()
	if OS.get_environment("FIELD_SPECIMENS") == "weather":
		var report: Dictionary = game.state.sky.duplicate(true)
		report.look = "auto"
		report.minute = 790
		for sky in ["Fair", "Rain", "Storm", "Mist", "Snow", "Ash", "Fair"]:
			report.weather = sky
			game.climate.update(game.center, "", true, false, report)
			await pause(1.)
			await shot("weather-" + sky + "-" + str(frame_number))
			frame_number += 1
		return
	if OS.get_environment("FIELD_SPECIMENS") == "water":
		var targets := {
			"wheel": Vector3(.22, -.22, -2.9),
			"shallows": Vector3(-.85, -.22, 3.8),
			"current": Vector3(.34, -.22, 1.8)
		}
		for key in targets:
			var at: Vector3 = targets[key]
			game.camera.position = at + Vector3(-1.85, 2.75, 2.1)
			game.camera.look_at(at)
			await pause(.45)
			await shot(key)
		return
	for id in game.resources:
		var site: Dictionary = game.sites[id]
		if site.kind == "plant":
			continue
		var point: Vector3 = game.resources[id]
		game.region.follow(point)
		game.wilderness.follow(point)
		for dist in [1., .24]:
			game.camera.position = point + Vector3(-4.4, 8.25, 11.65) * dist
			game.camera.look_at(point)
			await pause(.2)
			await shot(id + ("-field" if dist == 1. else "-near"))


# Follow the currently offered lock objective, including return visits from a checkpoint.
func flotilla() -> bool:
	var seen := {}
	var last := ""
	var since := 0
	for tick in 3600:
		var frame: Dictionary = game.state
		var mission: Dictionary = {}
		for q in frame.quests:
			if q.id == "ninth_lock":
				mission = q
		if not mission or tick - since > 360:
			return false
		if mission.done:
			await shot("lock-home")
			return true
		if game.curtain.visible:
			await key(KEY_SPACE)
		var tag: String = mission.objective
		if frame.combat:
			tag = "battle-" + frame.target
		elif game.council.visible:
			tag = game.council.card.question
		if not seen.has(tag) and not tag.begins_with("Hold the wheel"):
			seen[tag] = true
			print("FLOTILLA ", tag)
			await shot("lock-" + str(seen.size()))
			since = tick
		if frame.combat:
			await act(frame)
			last = ""
		elif game.council.visible:
			await key(KEY_1)
			if game.council.card.get("pilots"):
				await key(KEY_ENTER)
			last = ""
		elif not frame.gathering and not frame.path and frame.remaining <= 0:
			if last != mission.action or tick % 12 == 0:
				last = mission.action
				game.order(last)
		await pause(.45)
	return false


func orbit_review(id: String) -> void:
	await key(KEY_H)
	await key(KEY_Z)
	for step in 6:
		await key(KEY_BRACKETLEFT)
	await pause(.48)
	var atlas = game.atlas
	var sample: Vector2 = atlas.center + Vector2(3., -2.)
	if (
		absf(game.orbit - .84) > .001
		or game.camera.get_cull_mask_value(game.Sign.HUD_LAYER)
		or atlas.unproject(atlas.project(sample)).distance_to(sample) > .001
	):
		push_error("Orbit, marker visibility or minimap inverse failed in " + id)
		get_tree().quit(1)
		return
	await shot(id + "-orbit")
	await key(KEY_HOME)
	await key(KEY_H)
	await pause(.4)
	if not is_zero_approx(game.orbit) or not game.camera.get_cull_mask_value(game.Sign.HUD_LAYER):
		push_error("Camera reset failed")
		get_tree().quit(1)

func check_picking() -> void:
	if OS.get_environment("FIELD_PICK") == "recovery":
		game.navigate(Vector2(1.6, 0))
		if not await _await_snapshot(func(): return game.center.x > 1.3, "reach"):
			return
	await key(KEY_TAB)
	if not await _await_snapshot(func(): return not game.state.target.is_empty(), "cycle"):
		return
	var id: String = game.state.target
	var enemy = game.actors[id]
	await shot("edge")
	if OS.get_environment("FIELD_PICK") == "recovery":
		game.order("rush")
		if not await _await_snapshot(
			func(): return game.state.skills.any(func(s): return s.get("recovering", false)),
			"recovery"
		):
			return
		await shot("recovery")
		await pause(.76)
		await shot("recovered")
		return
	game.navigate(Vector2(-.8, 0))
	if not await _await_snapshot(func(): return game.center.x > -1.25, "approach"):
		return
	for turn in [0., -.38]:
		await key(KEY_ESCAPE)
		if not await _await_snapshot(func(): return game.state.target.is_empty(), "clear"):
			return
		game._turn_view(turn, 0.)
		await pause(.36)
		var click := InputEventMouseButton.new()
		click.pressed = true
		click.button_index = MOUSE_BUTTON_LEFT
		click.position = game.camera.unproject_position(
			enemy.position + Vector3.UP * enemy.anchor_height * .75
		)
		if not get_viewport().get_visible_rect().has_point(click.position):
			push_error("The pick is outside the viewport")
			get_tree().quit(1)
			return
		game.handle_click(click)
		print("Click ", click.position, " selected ", game.link.intent.get("target"), " expected ", id)
		if not await _await_snapshot(func(): return game.state.target == id, "pick"):
			return
		await pause(.22)
		await shot("selected" if turn == 0. else "rotated")

# Photograph a single live bank with the same camera and exposure.
func compare_lava() -> void:
	var bank = get_tree().get_first_node_in_group(preload("res://graphics_profile.gd").SHIMMER)
	if not bank or bank._spill.is_empty() or not bank._smoke:
		push_error("Missing live lava bank")
		return
	game.set_process(false)
	game.sky.hide()
	game.hud.hide()
	var lamp = bank._spill[0]
	for item in bank._spill:
		if item.global_position.distance_to(game.center) < lamp.global_position.distance_to(game.center):
			lamp = item
	var center: Vector3 = lamp.global_position
	var back: Vector3 = (game.center - center).normalized()
	game.camera.position = center + back.rotated(Vector3.UP, 2.6) * 4.5 + Vector3.UP * 4.6
	game.camera.look_at(center)
	var original: bool = bank._smoke.visible
	for stage in ["bare", "spill", "smoke", "drift"]:
		for item in bank._spill:
			item.visible = stage != "bare"
		bank._smoke.visible = stage in ["smoke", "drift"]
		await pause(.73)
		print("Bank ", stage, " energy ", lamp.light_energy, " at ", center)
		await shot("bank-" + stage)
	bank._smoke.visible = original
	game.sky.show()
	game.hud.show()
	game.set_process(true)


# QA-only art review. Exercise every appearance without advancing a save.
func compare_restoration(id: String) -> void:
	game.link.set_process(false)
	while game.link.in_flight:
		await get_tree().process_frame
	game.set_process(false)
	game.sky.hide()
	game.hud.hide()
	var item: MeshInstance3D = game.region.renewal
	if not item:
		push_error("Restoration prop missing in " + id)
		return
	var prev: Transform3D = game.camera.global_transform
	var point := item.global_position + Vector3.UP * (1.8 if id == "rook" else 1.32)
	game.camera.position = point + Vector3(-1.35, 1.67, 7.1 if id == "rook" else 5.95)
	game.camera.look_at(point)
	for stage in 4:
		game.region.restore_site(stage)
		await pause(1.)
		await shot(id + "-season-" + str(stage))
	game.region.restore_site(int(game.state.get("renewal", 0)))
	game.camera.global_transform = prev
	game.sky.show()
	game.hud.show()
	game.set_process(true)
	game.link.set_process(true)
