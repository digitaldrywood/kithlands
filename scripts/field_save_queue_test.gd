extends SceneTree
const Shelf := preload("res://company_shelf.gd")


class LocalOptions extends "res://preferences.gd":
	func _request(_body: Dictionary) -> void:
		pass

	func _apply() -> void:
		pass


class Adventure extends Node:
	signal changed
	var atlas := {"options": self}
	var opacity := .75
	var spirits = self
	var hud := {"cameos": self}
	var state := {}

	func remember(_card: Dictionary, _button: Button) -> void:
		pass

	func departed() -> bool:
		return false


func _key(shelf: Shelf, code: Key) -> void:
	var event := InputEventKey.new()
	event.pressed = true
	event.keycode = code
	shelf._input(event)


func _load_cards(shelf: Shelf, slots: int, filled: int, unavailable := 0) -> void:
	var cards := []
	for slot in range(1, slots + 1):
		var card := {"slot": slot}
		if slot == unavailable:
			card.unavailable = true
		elif slot <= filled:
			card.merge({"hero": "alden", "name": "Hero %02d" % slot, "career": "Mill Warden", "level": 1, "objective": "Find Elin"})
		cards.append(card)
	shelf._received(HTTPRequest.RESULT_SUCCESS, 200, [], JSON.stringify(cards).to_utf8_buffer())


func _check_pages() -> void:
	var host := Adventure.new()
	var viewport := SubViewport.new()
	viewport.size = Vector2i(1280, 720)
	root.add_child(viewport)
	viewport.add_child(host)
	var shelf := Shelf.new(LocalOptions.new())
	host.add_child(shelf)
	shelf.set_process(false)
	shelf.veil.show()
	_load_cards(shelf, 9, 4)
	assert(not shelf.previous_page.visible and not shelf.next_page.visible)
	assert(shelf.empty_slot == 5 and shelf.first == 0)
	_load_cards(shelf, 18, 9)
	assert(shelf.previous_page.disabled and not shelf.next_page.disabled)
	assert(shelf.empty_slot == 10 and not shelf.fresh.disabled)
	assert(shelf.next_page.get_rect().has_point(Vector2(880, 54)))
	shelf.fresh.pressed.emit()
	assert(shelf.first == 9 and shelf.fresh.text == "Confirm slot 10")
	assert(shelf.rows[0].disabled and shelf.rows[0].accessibility_name.begins_with("Slot 10"))
	_key(shelf, KEY_PAGEUP)
	assert(shelf.first == 9 and shelf.confirming)
	viewport.size = Vector2i(360, 740)
	assert(shelf.page.size.x == 530. and shelf.confirming)
	assert(shelf.next_page.get_rect().has_point(Vector2(469, 54)))
	assert(shelf.previous_page.get_rect().has_point(Vector2(61, 54)))
	assert(shelf.previous_page.size.y * shelf.page.scale.y >= 44.)
	assert(shelf.next_page.get_rect().end.y < shelf.saved.position.y)
	for label in shelf.page.get_children():
		if label is Label and label.text == "Your adventures":
			var font: Font = label.get_theme_font("font")
			var width := font.get_string_size(label.text, HORIZONTAL_ALIGNMENT_LEFT, -1, 32).x
			assert(width <= shelf.next_page.position.x - shelf.previous_page.get_rect().end.x)
	_key(shelf, KEY_F9)
	assert(shelf.settings.visible)
	_key(shelf, KEY_ESCAPE)
	assert(shelf.confirming and shelf.first == 9)
	shelf.back.pressed.emit()
	assert(shelf.first == 0 and not shelf.confirming)
	shelf.duplicate_save.pressed.emit()
	assert(shelf.first == 9 and shelf.selecting_copy)
	shelf.previous_page.pressed.emit()
	assert(shelf.first == 0 and shelf.rows.all(func(row): return row.disabled))
	shelf._choose(2)
	assert(not shelf.loading and not shelf.destination)
	shelf.next_page.pressed.emit()
	shelf.destination = 10
	_load_cards(shelf, 18, 10)
	assert(shelf.first == 9 and shelf.note.text.contains("Copied to 10"))
	assert(shelf.rows[0].accessibility_name.contains("Hero 10"))
	_key(shelf, KEY_1)
	assert(shelf.rows[0].has_focus() and shelf.place.text == "Hero 10")
	_key(shelf, KEY_9)
	assert(shelf.rows[8].has_focus() and shelf.note.text.contains("18"))
	_key(shelf, KEY_PAGEUP)
	assert(shelf.first == 0)
	_key(shelf, KEY_PAGEDOWN)
	assert(shelf.page_label.text == "Page 2 of 2")
	viewport.size = Vector2i(1280, 720)
	assert(shelf.first == 9 and shelf.rows[0].accessibility_name.contains("Hero 10"))
	_load_cards(shelf, 18, 9, 10)
	shelf.fresh.pressed.emit()
	assert(shelf.empty_slot == 11 and shelf.fresh.text == "Confirm slot 11")
	shelf.back.pressed.emit()
	shelf.duplicate_save.pressed.emit()
	assert(shelf.rows[0].disabled and not shelf.rows[1].disabled)
	shelf._choose(10)
	assert(not shelf.destination and not shelf.loading)
	shelf._close()
	shelf.active = 99
	_load_cards(shelf, 99, 99)
	assert(shelf.first == 90 and shelf.rows[8].accessibility_name.contains("99   CURRENT"))
	assert(shelf.fresh.disabled and shelf.duplicate_save.disabled and shelf.next_page.disabled)
	for offset in range(90, -1, -9):
		assert(shelf.first == offset)
		for key in [KEY_1, KEY_2, KEY_3, KEY_4, KEY_5, KEY_6, KEY_7, KEY_8, KEY_9]:
			var index := int(key) - KEY_1
			_key(shelf, key)
			assert(shelf.rows[index].has_focus())
			assert(shelf.rows[index].accessibility_name.contains("Hero %02d" % (offset + index + 1)))
		_key(shelf, KEY_PAGEUP)
	shelf._invalidate_cards()
	assert(not shelf.previous_page.visible and not shelf.next_page.visible)
	shelf.active = 1
	for count in [10, 108]:
		_load_cards(shelf, count, 0)
		assert(shelf.cards.is_empty() and shelf.retry.visible)
	_load_cards(shelf, 1, 1)
	assert(not shelf.next_page.visible and not shelf.rows[1].visible and shelf.fresh.disabled)
	viewport.free()


## Exercise menu suspension and transport failure without a player save.
class Probe extends "res://field_link.gd":
	var sent: Array = []
	var targets: Array[String] = []
	var shapes: Array[String] = []
	var fail_at := -1
	var reply := '{"party":[{}]}'

	func _send(direction: Vector2) -> void:
		assert(direction == Vector2.ZERO)
		var payload := _take_intent()
		targets.append(payload.get("target", ""))
		shapes.append(payload.get("formation", ""))
		var row := [payload.get("leader", -1), payload.get("action")]
		if payload.has("order"):
			row.append(payload.order)
		sent.append(row)
		in_flight = true
		call_deferred("_complete_step")

	func _complete_step() -> void:
		if sent.size() == fail_at:
			retry()
		else:
			receive(RESULT_SUCCESS, 200, PackedStringArray(), reply.to_utf8_buffer())


func _initialize() -> void:
	call_deferred("_test")


func _check_target_dispatch() -> void:
	var link := Probe.new()
	root.add_child(link)
	link.retry()
	link.select_target("wolf")
	link._process(1.)
	link._process(.2)
	assert(link.targets.is_empty())
	link.initialized = true
	link.delay = link.POLL_INTERVAL
	link.menu_open = true
	link._process(.01)
	link.menu_open = false
	link.in_flight = true
	link.select_target("next")
	link._process(.01)
	assert(link.targets.is_empty())
	link.in_flight = false
	link._process(.01)
	assert(link.targets == ["next"] and link.sent == [[-1, null]])
	link.select_target("clear")
	link._process(.01)
	assert(link.targets == ["next"])
	link.in_flight = false
	link._process(.01)
	assert(link.targets == ["next", "clear"])
	link.free()


func _check_party_dispatch() -> void:
	var link := Probe.new()
	root.add_child(link)
	link.retry()
	link.cycle_formation("wedge")
	link._process(1.2)
	assert(link.sent.is_empty())
	link.initialized = true
	link.delay = link.POLL_INTERVAL
	link.menu_open = true
	link._process(.01)
	link.menu_open = false
	assert(link.sent.is_empty())
	link._process(.01)
	assert(link.shapes == ["column"])
	link.cycle_formation("wedge")
	link.queue_tactic({"order": {"mode": "guard", "hero": "rook"}})
	link.queue_tactic({"order": {"mode": "party_profiles", "hero": "alden", "switch": "boss"}})
	link.select_leader(2, "mira")
	link._process(.01)
	assert(link.sent.size() == 1)
	for i in 3:
		link.in_flight = false
		link.delay = link.POLL_INTERVAL
		link._process(.01)
		assert(link.sent.size() == i + 2)
	assert(link.shapes == ["column", "spread", "", ""])
	assert(link.sent[1] == [2, null])
	assert(link.sent[2][2] == {"mode": "guard", "hero": "rook"})
	assert(link.sent[3][2] == {"mode": "party_profiles", "hero": "mira", "switch": "boss"})
	link.in_flight = false
	link._process(.01)
	assert(link.sent.size() == 4)
	link.free()


func _check_party_save() -> void:
	for fail in [-1, 1]:
		var link := Probe.new()
		root.add_child(link)
		link.fail_at = fail
		link.pending_profile = {"mode": "profile", "hero": "mira"}
		link.queue_tactic({"order": {"mode": "follow", "hero": "rook"}})
		link.cycle_formation("column")
		link.queue_tactic({"order": {"mode": "hold", "hero": "mira"}})
		assert(await link.prepare_save() == (fail == -1))
		assert(await link.prepare_save())
		if fail == -1:
			assert(link.shapes == ["", "", "spread", ""])
			assert(link.sent[0][2].mode == "profile")
			assert(link.sent[1][2].mode == "follow")
			assert(link.sent[3][2].mode == "hold")
		else:
			assert(link.sent.size() == 1 and link._party_queue.is_empty())
		link.free()


func _check_pursuit() -> void:
	for selected in ["thief", "quarry", ""]:
		for targeting in ["next", "attacker:mira"]:
			var link := Probe.new()
			root.add_child(link)
			link.reply = JSON.stringify({"party": [{}], "target": selected, "enemies": [{"id": selected, "hp": 1}]})
			link.select_target(targeting)
			link.enqueue("engage:quarry")
			link.enqueue("potion")
			assert(await link.prepare_save())
			assert(link.targets[0] == targeting and link.sent[0] == [-1, null])
			if selected:
				assert(link.sent == [[-1, null], [-1, "engage:" + selected], [-1, "potion"]])
			else:
				assert(link.sent == [[-1, null], [-1, "potion"]])
			link.free()
	for cancel in ["", "clear", "bat", "walk", "retry"]:
		var link := Probe.new()
		root.add_child(link)
		link.reply = '{"party":[{}],"target":"thief","enemies":[{"id":"thief","hp":12}]}'
		link.select_target("next")
		link._send(Vector2.ZERO)
		link.enqueue("engage:quarry")
		match cancel:
			"walk":
				link.navigate(Vector2(1, 3))
			"retry":
				link.fail_at = 1
			"clear", "bat":
				link.select_target(cancel)
		assert(await link.prepare_save() == (cancel != "retry"))
		assert(link.sent[0] == [-1, null] and link.orders.is_empty())
		if cancel:
			assert(link.sent.all(func(row): return row[1] == null))
		else:
			assert(link.sent == [[-1, null], [-1, "engage:thief"]])
		link.free()


func _check_retargeting() -> void:
	var link := Probe.new()
	root.add_child(link)
	for target in ["bat", "clear", "next", "attacker:mira", "scout:bat"]:
		link.menu_open = false
		link.in_flight = true
		link.call_deferred("_complete_step")
		link.intent.leader = 1
		link.enqueue("loot:a:gold")
		link.select_target("wolf")
		link.enqueue("engage:wolf")
		link.enqueue("potion")
		assert(link.target_pending())
		link.select_target(target)
		assert(link.target_pending() == (target != "clear"))
		assert(await link.prepare_save())
		assert(link.sent == [[1, "loot:a:gold"], [-1, "potion"]])
		assert(link.targets == [target, ""])
		link.targets.clear()
		link.sent.clear()
	for same in ["wolf", "scout:wolf"]:
		link.enqueue("engage:wolf")
		assert(link.target_pending())
		link.select_target(same)
		assert(await link.prepare_save())
		assert(link.sent.pop_back() == [-1, "engage:wolf"])
		assert(link.targets.pop_back() == same)
	link.navigate(Vector2(8, 5))
	link.select_target("bat")
	assert(link.intent == {"go": true, "x": 8., "z": 5., "target": "bat"})
	link._take_intent()
	link.in_flight = true
	assert(link.target_pending())
	link.in_flight = false
	assert(not link.target_pending())
	link.free()


func _check_card() -> void:
	var shelf := preload("res://company_shelf.gd")
	var button := Button.new()
	root.add_child(button)
	for screen: Vector2 in [Vector2(390, 844), Vector2(360, 740), Vector2(720, 1152)]:
		var unit := 1280. / screen.x
		shelf.place_creator_shortcut(button, screen * unit, screen.x, 3)
		var box := Rect2(button.position / unit, button.size * button.scale / unit)
		assert(box.has_point(Vector2(75, 35)) and box.size.y >= 44.)
		assert(box.end.x < screen.x * .25 and box.end.y < 50.)
		assert(button.text.contains("3"))
	shelf.place_creator_shortcut(button, Vector2(1280, 720), 0., 1)
	assert(button.scale == Vector2.ONE and button.position == Vector2(14, 12))
	assert(button.size == Vector2(158, 38) and button.text.contains("F8"))
	button.free()
	for width in [320., 360., 390., 540.]:
		var view := Vector2(1280., 2560.) / 1.86
		for offset in [22., 150.]:
			var saves := shelf.HUD.phone_shortcut(view, width, offset, false)
			var orders := shelf.HUD.phone_shortcut(view, width, offset, true)
			assert(saves.size.y * width / view.x >= 44.)
			assert(not saves.intersects(orders))
			assert(orders.end.x <= view.x - 372.)
			assert(orders.end.y <= view.y - offset - 114.)
	var row := preload("res://adventure_card.gd").new()
	for state in ["normal", "hover", "pressed", "disabled"]:
		row.add_theme_stylebox_override(state, StyleBoxFlat.new())
	root.add_child(row)
	var card := {
		"slot": 6, "hero": "rook", "name": "Rook", "career": "Ember Mage", "level": 6,
		"party": 3, "chapter": "A Furnace for Winter",
		"objective": "Far Roads ferry · Meet Brann the glasswright"
	}
	for extent in [Vector2(298, 120), Vector2(478, 80), Vector2(298, 120)]:
		row.size = extent
		row.present(card, true, false)
		await process_frame
		var task: Label = row._lines[5 if extent.x < 400 else 4]
		assert(task.visible and task.text.replace("\n", " · ") == card.objective)
		assert(task.get_line_count() == (2 if extent.x < 400 else 1))
		assert(task.get_visible_line_count() == task.get_line_count())
		assert(task.get_rect().end.y <= extent.y)
		for label in row._lines:
			if label.visible and label != task:
				assert(not task.get_rect().intersects(label.get_rect()))
		row.present({"slot": 6}, false, false)
		assert(not task.visible)
	for objective in ["Speak to Warden Elin", "Return to the watch post above the northern bridge"]:
		card.objective = objective
		row.present(card, false, false)
		await process_frame
		var task: Label = row._lines[5]
		assert(task.text == objective and task.get_line_count() == task.get_visible_line_count())
		assert(task.get_rect().end.y <= row.size.y)
	card.location = card.chapter
	card.recap = "The glasswright left a message on the dock."
	row.present(card, false, false, false, true)
	assert(row.tooltip_text.is_empty())
	assert(row.accessibility_description == "\n".join([card.chapter, card.recap, card.objective]))
	row.present(card, false, false)
	assert(row.tooltip_text == row.accessibility_description)
	var hint := row._make_custom_tooltip(row.tooltip_text)
	var copy: Label = hint.get_child(0)
	assert(copy.autowrap_mode == TextServer.AUTOWRAP_WORD_SMART and copy.custom_minimum_size.x <= 385.)
	hint.free()
	row.free()


func _test() -> void:
	var folio := preload("res://folio.gd")
	var body := folio.small_print()
	assert(body == folio.small_print() and body != ThemeDB.fallback_font)
	assert(body.oversampling == 1.5 and body.get_string_size("Rest").x > 0.)
	var note := Label.new()
	root.add_child(note)
	note.clip_text = true
	note.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	note.add_theme_font_override("font", body)
	note.size.x = 490.
	note.text = "Rowan   ·   0/24 rested XP\nLog out at an inn or camp to earn more"
	preload("res://company_shelf.gd").place_note(note, 992., true)
	await process_frame
	assert(note.get_visible_line_count() == 2 and note.get_line_count() == 2)
	assert(note.position.y > 932. and note.get_rect().end.y < 992.)
	note.free()
	var title := Label.new()
	for scaled in [true, false, true]:
		folio.heading(title, scaled)
		var display := title.get_theme_font("font") as FontVariation
		assert(display.base_font != body)
		assert((display.base_font == preload("res://type/Cinzel.ttf")) != scaled)
		assert(display.get_string_size("Your adventures").x > 0.)
	title.free()
	await _check_card()
	_check_target_dispatch()
	_check_party_dispatch()
	await _check_party_save()
	await _check_pursuit()
	await _check_retargeting()
	_check_pages()
	var link := Probe.new()
	set_meta("company_slot", 99)
	root.add_child(link)
	remove_meta("company_slot")
	assert(link.endpoint.ends_with("/step?slot=99&pages=1"))
	link.select_target("scout:fox")
	assert(link.pending_scout() == "fox")
	link._take_intent()
	link.in_flight = true
	assert(link.pending_scout() == "fox")
	link.select_target("clear")
	assert(link.pending_scout().is_empty())
	link.select_target("scout:bat")
	assert(link.pending_scout() == "bat")
	link._take_intent()
	link.in_flight = false
	assert(link.pending_scout().is_empty())
	var frame := {"step_limit": .4}
	assert(link.frame_age(frame, .1, 3.) == .1)  # Disconnected.
	link.initialized = true
	assert(link.frame_age(frame, .1, 3.) == .4)
	link.set_process(false)
	assert(link.frame_age(frame, .1, 3.) == .1)
	link.set_process(true)
	link.axis = Vector2.RIGHT
	link.intent.leader = 1
	link.enqueue("loot:a:gold")
	link.enqueue("loot:a:gear-1")
	link.enqueue("loot:b:all")
	link._warming = true
	assert(link.frame_age(frame, .1, 3.) == .1)
	link._process(15.)
	assert(link.sent.is_empty() and not link.in_flight)
	assert(link.orders.size() == 3 and link.intent.leader == 1)
	link._warming = false
	assert(await link.prepare_save())
	assert(link.frame_age(frame, .1, 3.) == 0.)
	link.menu_open = false
	link.intent.resume_menu = true
	assert(link.frame_age(frame, .1, 3.) == 0.)
	link.intent.clear()
	link.menu_open = true
	assert(link.frame_age({"drill_attempt": 1}, .1, 3.) == 0.)
	assert(link.sent == [[1, "loot:a:gold"], [-1, "loot:a:gear-1"], [-1, "loot:b:all"]])
	await process_frame
	assert(link.sent.size() == 3)
	link.menu_open = false
	link.intent.leader = 2
	assert(await link.prepare_save())
	assert(link.sent.back() == [2, null])
	link.menu_open = false
	link.initialized = false
	link.fail_at = 5
	link.enqueue("loot:c:gold")
	link.enqueue("loot:c:all")
	assert(not await link.prepare_save())
	assert(link.sent.size() == 5 and link.orders.is_empty())
	assert(await link.prepare_save())
	assert(link.sent.size() == 5)
	link.pending_profile = {"mode": "profile", "hero": "mira"}
	link.intent.order = {"mode": "party_profiles", "hero": "alden"}
	assert(await link.prepare_save())
	assert(link.sent.size() == 7)
	assert(link.sent[5][2].mode == "profile" and link.sent[6][2].mode == "party_profiles")
	link.pending_profile = {"mode": "profile", "hero": "mira"}
	link.fail_at = 8
	assert(not await link.prepare_save())
	assert(await link.prepare_save() and link.sent.size() == 8)
	print("PASS · Adventures pages, pending commands, profile saves, idle menu, handoff and failed pickup")
	quit()
