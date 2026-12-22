extends SceneTree
## Exercise menu suspension and transport failure without a player save.
class Probe extends "res://field_link.gd":
	var sent: Array = []
	var fail_at := 0

	func _send(direction: Vector2) -> void:
		assert(direction == Vector2.ZERO)
		var payload := _take_intent()
		var row := [payload.get("leader", -1), orders.pop_front()]
		if payload.has("order"):
			row.append(payload.order)
		sent.append(row)
		in_flight = true
		call_deferred("_complete_step")

	func _complete_step() -> void:
		if sent.size() == fail_at:
			retry()
		else:
			receive(RESULT_SUCCESS, 200, PackedStringArray(), '{"party":[{}]}'.to_utf8_buffer())


func _initialize() -> void:
	call_deferred("_test")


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
	var link := Probe.new()
	root.add_child(link)
	link.intent.target = "scout:fox"
	assert(link.pending_scout() == "fox")
	link._take_intent()
	link.in_flight = true
	assert(link.pending_scout() == "fox")
	link.intent.target = "clear"
	assert(link.pending_scout().is_empty())
	link.intent.target = "scout:bat"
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
	print("PASS · Pending commands, profile saves, idle menu, handoff and failed pickup")
	quit()
