extends SceneTree

const Council := preload("res://council.gd")


func _initialize() -> void:
	_run.call_deferred()


func _local_stories() -> void:
	var panel := preload("res://almanac.gd").new()
	root.add_child(panel)
	var commands := []
	panel.ordered.connect(func(value): commands.append(value))
	var almanac: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_almanac.json"))
	almanac.circles = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_circles.json"))
	almanac.traditions = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_traditions.json"))
	for id in almanac.circles:
		var story: Dictionary = almanac.circles[id]
		var state := {"place": id, "watch": story.begin, "gather": true, "minute": 480, "shelter": true, "look": ""}
		panel.refresh(state.duplicate(true), almanac)
		panel.direct = "circle"
		panel.paper.hide()
		panel.open("circle")
		var sheet := panel.dialogue
		assert(sheet.visible and not panel.paper.visible and sheet.lead_buttons.size() == 2)
		for view in [Vector2(1280, 720), Vector2(390, 844), Vector2(844, 390)]:
			sheet.layout(view, view.x < 1000)
			assert(Rect2(Vector2.ZERO, view).encloses(Rect2(sheet.position, sheet.size * sheet.scale)))
			assert(sheet.lead_buttons[1].get_rect().end.y < sheet.back.position.y)
		commands.clear()
		sheet.lead_buttons[1].pressed.emit()
		sheet.lead_buttons[0].pressed.emit()
		assert(commands == ["sky:circle:" + id + ":2"])
		state.mementos = {id: 2}
		panel.refresh(state.duplicate(true), almanac)
		assert(sheet.lead_buttons.is_empty() and panel.note.text.contains(story.choices[1].label))
		state.shelter = false
		panel.refresh(state.duplicate(true), almanac)
		assert(not sheet.accept.visible)
		state.shelter = true
		panel.refresh(state.duplicate(true), almanac)
		assert(sheet.accept.visible and not sheet.accept.get_rect().intersects(sheet.back.get_rect()))
		sheet.accept.pressed.emit()
		assert(panel.paper.visible and panel.visible and not sheet.visible and commands.size() == 1)
		panel.hide()
		panel.direct = "circle"
		panel.paper.hide()
		panel.open("circle")
		state.watch = story.end
		panel.refresh(state.duplicate(true), almanac)
		assert(not sheet.accept.visible and sheet.lead_buttons.size() == 1 and panel.note.text == story.choices[1].reply)
		sheet.lead_buttons[0].pressed.emit()
		assert(commands.back() == "sky:circle:" + id + ":return")
		state.mementos[id] = -2
		panel.refresh(state.duplicate(true), almanac)
		assert(sheet.lead_buttons.is_empty())
		sheet.back.pressed.emit()
		assert(not panel.visible and panel.paper.visible and not sheet.visible)
	panel.free()
	print("Local conversations passed ", almanac.circles.size())


func _keeper_punches() -> void:
	var council := Council.new()
	root.add_child(council)
	var orders := []
	council.ordered.connect(func(id): orders.append(id))
	var book: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_chronicles.json"))
	var ring: Dictionary = book.vara.ring
	var proof: Dictionary = ring.proofs[1]
	var card := {
		"hero_id": "", "name": "Linn", "quest": "A ring without a hand", "selected": "bond_vara_2",
		"clue": proof.question, "question": ring.cuts[1].voice,
		"errand": {"level": 4, "status": "active", "count": 4, "goal": 4, "gold": 18, "xp": 17},
		"replies": []
	}
	for i in proof.choices.size():
		card.replies.append({"id": "punch:bond_vara_2:%d" % i, "label": proof.choices[i]})
	council.refresh({"council": card})
	council.show_dialogue()
	var sheet := council.sheet
	assert(sheet.visible and sheet.lead_buttons.size() == 2 and not sheet.accept.visible)
	for view in [Vector2(1087, 843), Vector2(390, 844), Vector2(844, 390)]:
		council._layout(view)
		assert(sheet.lead_buttons[0].get_rect().end.y <= sheet.lead_buttons[1].position.y)
	sheet.lead_buttons[1].pressed.emit()
	assert(orders == ["reply:punch:bond_vara_2:1"])
	council.free()


func _first_preparation() -> void:
	for keycode in [KEY_ENTER, KEY_2, KEY_NONE]:
		var council := Council.new()
		root.add_child(council)
		var orders := []
		council.ordered.connect(func(id): orders.append(id))
		var card := {
			"hero_id": "alden", "name": "Elin", "quest": "First watch", "clue": "We can help.",
			"question": "Take the towpath.",
			"errand": {"level": 1, "status": "offer", "count": 0, "goal": 1, "gold": 0, "xp": 0},
			"replies": [{"id": "opening:alden", "label": "Accept quest"}, {"id": "kit:alden", "label": "Accept + prepare · River knots", "preview": "Pick more time to dodge or a smaller danger zone for both fights."}]
		}
		council.refresh({"council": card})
		council.show_dialogue()
		var sheet := council.sheet
		assert(sheet.visible and sheet.lead_buttons.size() == 1 and sheet.accept.visible)
		if keycode == KEY_NONE:
			sheet.lead_buttons[0].pressed.emit()
		else:
			var key := InputEventKey.new()
			key.keycode = keycode
			key.pressed = true
			council._input(key)
		assert(orders == ["reply:opening:alden" if keycode == KEY_ENTER else "reply:kit:alden"])
		council.free()


func _regroup_map() -> void:
	var council := Council.new()
	root.add_child(council)
	var orders := []
	var locations := []
	council.ordered.connect(func(id): orders.append(id))
	council.sheet.locate_clue.connect(func(site): locations.append(site))
	var shoals: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_shoals.json"))
	var bunk: Dictionary = shoals.sites.filter(func(site): return site.id == "shoal_bunk").front()
	var card := {
		"hero_id": "", "name": "Aster", "quest": "A star at both ends", "clue": "Raise the lights.",
		"question": "Guard the ship.",
		"errand": {"level": 19, "status": "active", "count": 0, "goal": 4, "gold": 0, "xp": 0},
		"replies": []
	}
	card.errand.regroup = {"site": bunk, "notice": shoals.lightship.recovery.down % "Alden"}
	council.refresh({"council": card.duplicate(true)})
	council.show_dialogue()
	var sheet := council.sheet
	var button: Button = sheet.batch_buttons.front()
	assert("Alden" in button.text and bunk.name in button.text)
	for view in [Vector2(1280, 720), Vector2(390, 844)]:
		sheet.layout(view, view.x < 1000)
		assert(Rect2(Vector2.ZERO, view).encloses(button.get_global_rect()))
	sheet.set_pending(true)
	assert(button.disabled)
	sheet.set_pending(false)
	button.pressed.emit()
	assert(locations == [bunk] and orders.is_empty())
	card.errand.erase("regroup")
	council.refresh({"council": card})
	assert(sheet.batch_buttons.is_empty())
	council.free()


func _run() -> void:
	_regroup_map()
	_first_preparation()
	_keeper_punches()
	_local_stories()
	var council := Council.new()
	root.add_child(council)
	var orders := []
	council.ordered.connect(func(id): orders.append(id))
	var plan: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_detours.json")).alden
	var data := {
		"level": plan.level, "count": 0, "goal": 3, "status": "offer", "lit": 0,
		"gold": plan.gold, "xp": plan.xp, "item": "Trout", "quantity": 2,
		"description": "Fresh trout", "icon": "fish", "steps": []
	}
	for stop in plan.stops.slice(1):
		data.steps.append(stop.name)
	var card := {
		"hero_id": "alden", "quest": plan.name, "name": plan.host, "clue": plan.hook,
		"question": plan.help, "response": "", "solved": false, "reward": "Trout",
		"errand": data, "replies": [{"id": "detour:alden:accept", "label": "Accept quest"}]
	}
	council.refresh({"council": card.duplicate(true)})
	council.show_dialogue()
	var sheet := council.sheet
	assert(sheet.visible and not council.scroll.visible and council.shade.color.a == 0)
	var combat_key := InputEventKey.new()
	combat_key.keycode = KEY_1
	combat_key.pressed = true
	council._input(combat_key)
	assert(orders.is_empty() and sheet.visible and not sheet.accept.disabled)
	for view in [Vector2(1087, 843), Vector2(390, 844), Vector2(844, 390)]:
		sheet.layout(view, view.x < 1000)
		assert(Rect2(Vector2.ZERO, view).encloses(Rect2(sheet.position, sheet.size * sheet.scale)))
		assert(sheet.back.position.y > sheet.prize_y + 56)
		assert(sheet.accept.text == ("Accept quest" if view.x < 1000 else "Accept quest  [Enter]"))
		assert(sheet.back.text == ("Not now" if view.x < 1000 else "Not now  [Esc]"))
	for view in [Vector2(720, 1280), Vector2(1280, 2276)]:
		sheet.layout(view, true)
		var bounds := Rect2(sheet.position, sheet.size * sheet.scale)
		assert(bounds.size.x >= view.x * .85 and bounds.size.x <= view.x * .95)
		assert(absf(bounds.get_center().x - view.x * .5) < 1.)
		assert(Rect2(Vector2.ZERO, view).encloses(bounds))
	council._layout()
	assert(not sheet.writing.get_children().any(func(line): return line is Label and line.text == "0 / 3"))
	await _proof("offer")
	sheet.accept.pressed.emit()
	sheet.accept.pressed.emit()
	assert(orders == ["reply:detour:alden:accept"])
	data.status = "active"
	data.lit = 1
	data.count = 1
	data.work = "Cut wheat   2 / 3"
	card.clue = plan.active
	card.replies = []
	council.refresh({"council": card.duplicate(true)})
	assert(not sheet.accept.visible and sheet.checks[0].y == 1)
	assert(sheet.writing.get_children().any(func(line): return line is Label and line.text == "1 / 3"))
	await _proof("active")
	var key := InputEventKey.new()
	key.pressed = true
	key.keycode = KEY_ESCAPE
	council._input(key)
	assert(not council.visible)
	data.status = "ready"
	card.clue = plan.ready
	card.question = ""
	data.lit = 7
	data.count = 3
	data.erase("work")
	card.replies = [{"id": "detour:alden:complete", "label": "Complete quest"}]
	council.refresh({"council": card.duplicate(true)})
	council.show_dialogue()
	key.keycode = KEY_ENTER
	council._input(key)
	assert(orders.back() == "reply:detour:alden:complete")
	council.handle_escape()
	var risk := card.duplicate(true)
	risk.question = "Night reed · 4 to 0. Need 1 for Night of the Lanterns."
	risk.replies = [{"id": "complete:archive:review:reed:4", "label": "Use supplies"}]
	council.refresh({"council": risk})
	council.show_dialogue()
	assert(sheet.writing.get_children().any(func(node): return node is Label and node.text == "Also needed for another quest"))
	assert(sheet.accept.text == "Use supplies")
	council.handle_escape()
	await _rewards(council, orders, card.duplicate(true))
	await _topics(council, orders)
	await _service(council, orders)
	card.erase("errand")
	card.erase("quest")
	card.replies = []
	council.refresh({"council": card})
	council.show_dialogue()
	assert(council.scroll.visible and sheet.visible and council.shade.color.a == 0)
	council.handle_escape()
	var ledger: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_vault.json")).reprise
	var replies := []
	for i in 2:
		var route: Dictionary = ledger.routes[i]
		replies.append({
			"id": "bell:0:route:%d" % i, "label": "Accept %s · %s" % [route.name, ledger.verses[i].name],
			"preview": route.warning + "\nReward · Silver ore + 2 Rusted fern"
		})
	card = card.duplicate(true)
	card.merge({
		"name": ledger.host, "place": ledger.name, "clue": ledger.offer, "approach": true,
		"question": "Level %d · Which contract will you take?" % ledger.level, "replies": replies,
		"reward": "15 company XP · 24 gold\nTraining · Mira 36 XP\nBoth verses add 18g"
	}, true)
	council.refresh({"council": card})
	council.show_dialogue()
	for view in [Vector2(1280, 720), Vector2(720, 1440)]:
		council._layout(view)
		assert(not council.pledge_note.visible and council.farewell.visible)
		assert(council.farewell.position.y >= council.pledge_rows.get_rect().end.y)
		print("Ledger ", view, " payout ends ", council.gift.get_rect().end.y, " body ", council.scroll.size.y)
		assert(council.gift.visible and council.gift.get_rect().end.y <= council.scroll.size.y, "Ledger reward below fold")
	council.free()
	print("Quest sheet sizing, paging, selection, rewards, turn-in, dismissal and conversation switching passed")
	quit()


func _click(button: Button) -> void:
	for down in [true, false]:
		var event := InputEventMouseButton.new()
		event.position = root.get_final_transform() * button.get_global_rect().get_center()
		event.button_index = MOUSE_BUTTON_LEFT
		event.pressed = down
		Input.parse_input_event(event)
		await process_frame


func _rewards(council, orders: Array, card: Dictionary) -> void:
	var sheet = council.sheet
	var start := orders.size()
	card.errand.choices = [
		{"id":"feet", "name":"Barley Narrows Trail Boots of the Rising Dawn", "icon":"armor", "summary":"Uncommon · Feet · Mail", "comparison":"+2 armor  ·  +1 power"},
		{"id":"hands", "name":"Rivermill gloves", "icon":"armor", "summary":"Uncommon · Hands · Mail", "comparison":"+1 armor  ·  +2 power"}
	]
	var offer := card.duplicate(true)
	var plan: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_detours.json")).alden
	offer.clue = plan.hook
	offer.question = plan.help
	offer.errand.status = "offer"
	offer.errand.lit = 0
	offer.errand.count = 0
	offer.replies = [{"id":"detour:alden:accept","label":"Accept quest"}]
	council.refresh({"council":offer})
	council.show_dialogue()
	assert(not sheet.picking and sheet.reward_buttons[0].disabled and not sheet.accept.disabled)
	await _proof("preview")
	var hard := offer.duplicate(true)
	hard.errand.level = 10
	hard.errand.party_guide = "3 heroes advised"
	council.refresh({"council":hard, "level":1})
	var subtitle: Label = sheet.writing.get_child(1)
	assert(subtitle.text == "Lv 10 · 3 heroes advised · Dangerous")
	assert(subtitle.get_line_count() == 1 and subtitle.position.y + subtitle.get_minimum_size().y < 92)
	card.replies = [
		{"id":"detour:alden:complete:feet","label":"Boots"},
		{"id":"detour:alden:complete:hands","label":"Gloves"}
	]
	var fittings := card.duplicate(true)
	fittings.batch = [
		{"id":"fit:lift:alden", "label":"Fit Alden", "active":true, "preview":"Main hand · Lv 10"},
		{"id":"fit:lift:rook", "label":"Fit Rook", "preview":"Main hand · empty", "task":"Suggested · Rook · 1 worn · +8 power"},
		{"id":"fit:lift:mira", "label":"Fit Mira", "preview":"Main hand · Lv 1"},
		{"id":"accept_all:myra", "label":"Accept all (2)"}
	]
	council.refresh({"council":fittings})
	var hints: Array = sheet.writing.get_children().filter(func(node): return node is Label and node.text == fittings.batch[1].task)
	assert(hints.size() == 1)
	var hint: Label = hints[0]
	sheet.set_pending(true)
	assert(sheet.batch_buttons.all(func(b): return b.disabled))
	sheet.set_pending(false)
	assert(sheet.batch_buttons[0].disabled and not sheet.batch_buttons[1].disabled)
	for view in [Vector2(390, 844), Vector2(844, 390), Vector2(1280, 720)]:
		sheet.layout(view, view.x < 1000)
		assert(Rect2(Vector2.ZERO, view).encloses(Rect2(sheet.position, sheet.size * sheet.scale)))
		assert(hint.get_line_count() == 1 and hint.position.y >= sheet.batch_buttons[1].get_rect().end.y)
		assert(hint.position.y + hint.get_minimum_size().y <= sheet.batch_buttons[3].position.y)
		for i in 3:
			var fit: Button = sheet.batch_buttons[i]
			assert(fit.get_rect().end.x <= sheet.WIDTH and fit.get_rect().end.y < sheet.batch_buttons[3].position.y)
			assert(fit.get_theme_font("font").get_string_size(fit.text.get_slice("\n", 1), HORIZONTAL_ALIGNMENT_LEFT, -1, fit.get_theme_font_size("font_size")).x < fit.size.x - 4)
		assert(sheet.reward_buttons[1].get_rect().end.y < sheet.accept.position.y)
	await _proof("fittings")
	council.refresh({"council":card})
	assert(sheet.picking and sheet.accept.disabled and sheet.reward_index == -1)
	for view in [Vector2(1087, 843), Vector2(390, 844), Vector2(844, 390)]:
		sheet.layout(view, view.x < 1000)
		assert(Rect2(Vector2.ZERO, view).encloses(Rect2(sheet.position, sheet.size * sheet.scale)))
		assert(sheet.reward_buttons[0].get_rect().end.y < sheet.reward_buttons[1].position.y)
		assert(sheet.reward_buttons[1].get_rect().end.y < sheet.accept.position.y)
	council._layout()
	var key := InputEventKey.new()
	key.pressed = true
	key.keycode = KEY_ENTER
	council._input(key)
	sheet.accept.pressed.emit()
	assert(orders.size() == start)
	key.keycode = KEY_1
	council._input(key)
	assert(sheet.reward_index == 0 and orders.size() == start)
	sheet.back.pressed.emit()
	council.show_dialogue()
	assert(sheet.reward_index == -1 and sheet.accept.disabled)
	sheet.reward_buttons[0].pressed.emit()
	assert(sheet.reward_index == 0 and not sheet.accept.disabled)
	key.keycode = KEY_2
	council._input(key)
	assert(sheet.reward_index == 1 and orders.size() == start)
	for view in [Vector2(1558, 720), Vector2(1280, 2770), Vector2(844, 390), Vector2(390, 844), Vector2(844, 390)]:
		sheet.layout(view, true)
		assert(sheet.reward_index == 1 and sheet.accept.text == "Claim reward 2")
		assert(sheet.close.get_rect().end.x < sheet.size.x)
		assert(Rect2(Vector2.ZERO, view).encloses(Rect2(sheet.position, sheet.size * sheet.scale)))
		assert(sheet.accept.get_rect().end.x < sheet.back.position.x)
		assert(sheet.accept.position.x == (sheet.WIDTH if sheet.split else 0) + 22)
		if view.x == 1558:
			for button in [sheet.close, sheet.accept, sheet.back]:
				assert(button.size.y * sheet.scale.y * 390 / view.y >= 44.)
		assert(sheet.reward_buttons[1].get_rect().end.y < sheet.accept.position.y)
		if view.x > view.y:
			assert(sheet.reward_buttons[0].position.x > sheet.WIDTH)
			assert(sheet.accept.size.y * sheet.scale.y >= 32.)
			assert(sheet.item.position.x > sheet.WIDTH)
		else:
			assert(sheet.reward_buttons[0].position.x < sheet.MARGIN)
			assert(sheet.item.position.x < sheet.WIDTH)
	council._layout()
	await _proof("choice")
	key.keycode = KEY_ENTER
	council._input(key)
	sheet.accept.pressed.emit()
	assert(orders.size() == start + 1 and orders.back() == "reply:detour:alden:complete:hands")
	council.handle_escape()
	council.show_dialogue()
	await _click(sheet.reward_buttons[0])
	await _click(sheet.accept)
	assert(orders.back() == "reply:detour:alden:complete:feet")
	council.handle_escape()

	var multiple := card.duplicate(true)
	multiple.topics = [
		{"id":"a","name":"A","status":"ready","level":1},
		{"id":"b","name":"B","status":"offer","level":1}
	]
	multiple.selected = "a"
	council.refresh({"council":multiple})
	council.show_dialogue()
	council._process(1.)
	assert(sheet.accept.disabled and sheet.rows[0].disabled and not sheet.rows[1].disabled)
	start = orders.size()
	await _click(sheet.rows[1])
	assert(orders.size() == start + 1 and orders.back() == "reply:topic:b")
	assert(sheet.rows[1].disabled and sheet.reward_buttons[0].disabled)
	council.handle_escape()

	var voyage: Dictionary = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_reckoning.json"))
	var landing := card.duplicate(true)
	landing.replies = []
	landing.errand.choices = []
	landing.quest = voyage.tierNames[0]
	landing.clue = voyage.stages.back().text
	for ring in voyage.rewards:
		landing.errand.choices.append({"id":ring.base, "name":ring.name, "icon":ring.icon, "summary":"Level 10", "comparison":""})
		landing.replies.append({"id":"frontier:claim:" + ring.base, "label":"Claim"})
		assert(Council.HUD.ART.has(ring.icon))
	council.refresh({"council":landing})
	council.show_dialogue()
	start = orders.size()
	key.keycode = KEY_3
	council._input(key)
	assert(sheet.reward_index == 2 and orders.size() == start)
	key.keycode = KEY_ENTER
	council._input(key)
	assert(orders.size() == start + 1 and orders.back() == "reply:frontier:claim:" + voyage.rewards[2].base)
	council.handle_escape()


func _topics(council, orders: Array) -> void:
	var quests: Array = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_quests.json"))
	var first: Dictionary = quests[0]
	var topics := []
	var statuses := ["offer", "active", "ready", "done"]
	for i in 7:
		var quest: Dictionary = quests[i]
		topics.append({
			"id": quest.id, "name": quest.name, "status": statuses[i % 4], "level": quest.level
		})
	var card := {
		"hero_id": "", "name": "Warden Elin", "selected": first.id, "topics": topics,
		"quest": first.name, "clue": first.description.get_slice(" • ", 1), "question": first.objective,
		"errand": {"status": "offer", "level": first.level, "count": 0, "goal": first.goal, "xp": first.xp, "gold": first.gold},
		"replies": [{"id": "accept:" + first.id, "label": "Accept quest"}]
	}
	var choice := card.duplicate(true)
	var ferry: Dictionary = quests.filter(func(q): return q.get("originPartyStart", false)).front()
	choice.topics = [
		{"id": first.id, "name": first.name, "status": "offer", "level": first.level, "party_guide": first.partyGuide},
		{"id": ferry.id, "name": ferry.name, "status": "offer", "level": ferry.level, "party_guide": ferry.partyGuide, "party_start": true}
	]
	choice.errand.party_guide = first.partyGuide
	council.refresh({"council": choice, "level": ferry.level})
	council.show_dialogue()
	var sheet = council.sheet
	assert("Solo" in sheet.rows[0].text and "Party" in sheet.rows[1].text)
	assert(sheet.stars[1].visible and not sheet.stars[0].visible)
	assert("Recommended for your party" in sheet.rows[1].accessibility_name)
	await _proof("party-choice")
	council.refresh({"council": card.duplicate(true), "level": 9})
	council.show_dialogue()
	assert(not sheet.stars[1].visible)
	assert(sheet.rows[0].get_theme_color("font_disabled_color") == Color("a6afb6"))
	council.refresh({"council": card.duplicate(true), "level": 1})
	assert(sheet.rows[0].get_theme_color("font_disabled_color") == Color("ffe165"))
	assert(sheet.rows[0].disabled and sheet.rows[1].visible and sheet.rows[2].visible)
	assert(sheet.face.texture == Council.HUD.SCROLL and not sheet.item.visible)
	assert(sheet.next.visible and not sheet.next.disabled and sheet.previous.disabled)
	await _proof("topics")
	var before := orders.size()
	sheet.next.pressed.emit()
	assert(sheet.page == 1 and not sheet.previous.disabled)
	sheet.next.pressed.emit()
	assert(sheet.page == 2 and not sheet.rows[1].visible and sheet.next.disabled)
	sheet.previous.pressed.emit()
	sheet.rows[1].pressed.emit()
	sheet.accept.pressed.emit()
	assert(orders.size() == before + 1 and orders.back() == "reply:topic:" + topics[4].id)
	var quest: Dictionary = quests[4]
	card.selected = quest.id
	card.quest = quest.name
	card.clue = quest.description
	card.question = quest.objective
	card.errand.merge({"level": quest.level, "item": "Equipment", "quantity": 1, "icon": "armor"}, true)
	card.replies[0].id = "accept:" + quest.id
	council.refresh({"council": card.duplicate(true)})
	council._process(1.)
	assert(sheet.page == 1 and sheet.rows[1].disabled and not sheet.rows[2].disabled)
	assert(sheet.rows[0].disabled)
	assert(sheet.item.visible and sheet.item.texture == Council.HUD.ART.armor)
	assert(sheet.writing.get_children().any(func(label): return label.text.contains("Dangerous at level 1")))
	for view in [Vector2(1087, 843), Vector2(390, 844), Vector2(844, 390)]:
		sheet.layout(view, view.x < 1000)
		assert(Rect2(Vector2.ZERO, view).encloses(Rect2(sheet.position, sheet.size * sheet.scale)))
	council._layout()
	await _proof("equipment")
	var cycle := InputEventKey.new()
	cycle.pressed = true
	for sample in [[KEY_TAB, false, 5], [KEY_UP, false, 2], [KEY_DOWN, false, 5], [KEY_TAB, true, 2]]:
		cycle.keycode = sample[0]
		cycle.shift_pressed = sample[1]
		var count := orders.size()
		council._input(cycle)
		council._input(cycle)
		assert(orders.size() == count + 1 and orders.back() == "reply:topic:" + topics[sample[2]].id)
		council._process(1.)
	assert(not sheet.writing.get_children().any(func(label): return label.text.contains("company XP")))
	card.errand.training = "Brin 10 XP · Rook 8 XP"
	card.errand.xp = 2
	council.refresh({"council": card.duplicate(true)})
	council._process(1.)
	assert(sheet.writing.get_children().any(func(label): return label.text.contains("2 company XP")))
	assert(sheet.writing.get_children().any(func(label): return label.text.contains(card.errand.training)))
	for view in [Vector2(1087, 843), Vector2(390, 844), Vector2(844, 390)]:
		sheet.layout(view, view.x < 1000)
		assert(Rect2(Vector2.ZERO, view).encloses(Rect2(sheet.position, sheet.size * sheet.scale)))
		assert(sheet.back.position.y > sheet.prize_y + 56)
	for view in [Vector2(1558, 720), Vector2(1280, 2770), Vector2(1558, 720)]:
		sheet.layout(view, true)
		assert(sheet.split == (view.x > view.y))
		assert(sheet.back.position.y > sheet.prize_y + 56)
		assert(sheet.item.position.x > sheet.WIDTH if sheet.split else sheet.item.position.x < sheet.WIDTH)
		if sheet.split:
			print("Quest scale ", sheet.scale.y, " height ", sheet.height, " button ", sheet.accept.size.y * sheet.scale.y * 390 / view.y)
			for button in [sheet.accept, sheet.back, sheet.close]:
				assert(button.size.y * sheet.scale.y * 390 / view.y >= 44.)
	sheet.accept.pressed.emit()
	assert(orders.back() == "reply:accept:" + quest.id)
	card.errand.status = "done"
	card.replies = [{"id": "track:" + first.id, "label": "Track next quest"}]
	council.refresh({"council": card.duplicate(true)})
	council._process(1.)
	assert(sheet.accept.text == "Ask about it")
	sheet.accept.pressed.emit()
	assert(orders.back() == "reply:topic:" + first.id)
	card.topics = [topics[4]]
	council.refresh({"council": card.duplicate(true)})
	council._process(1.)
	assert(sheet.accept.text == "Track next quest")
	sheet.accept.pressed.emit()
	assert(orders.back() == "reply:track:" + first.id)
	card.errand.quantity = 0
	card.replies = null
	council.refresh({"council": card.duplicate(true)})
	assert(not sheet.item.visible and not sheet.rows[0].visible and not sheet.next.visible)
	assert(not sheet.accept.visible)
	card.errand.next_story = "The stopped wheel\nSpeak to the miller"
	council.refresh({"council": card.duplicate(true)})
	council._process(1.)
	assert(sheet.accept.visible and sheet.accept.text == "Track story")
	assert(sheet.accept.position.y == sheet.back.position.y)
	assert(Rect2(Vector2.ZERO, sheet.size).encloses(sheet.accept.get_rect()))
	assert(sheet.checks.is_empty())
	assert(sheet.writing.get_children().any(func(label): return label.text == card.errand.next_story))
	sheet.accept.pressed.emit()
	assert(orders.back() == "track:opening:" + card.hero_id and not council.visible)


func _proof(tag: String) -> void:
	var folder := OS.get_environment("QUEST_PROOF")
	if folder.is_empty():
		return
	await create_timer(.35).timeout
	await RenderingServer.frame_post_draw
	root.get_texture().get_image().save_png(folder.path_join(tag + ".png"))


func _service(council, orders: Array) -> void:
	var lessons: Array = JSON.parse_string(FileAccess.get_file_as_string("res://../shared/field_supply_lessons.json"))
	var sheet = council.sheet
	for lesson in lessons:
		if not lesson.has("service"):
			continue
		var service: Dictionary = lesson.service
		var quest: Dictionary = lesson.quest
		var id: String = quest.id + "_alden"
		var card := {
			"hero_id": "", "name": quest.npc, "selected": id,
			"quest": quest.name, "clue": service.line, "question": service.hint,
			"errand": {"status": "active", "level": quest.level, "count": 1, "goal": 2, "xp": quest.xp, "gold": quest.gold},
			"replies": []
		}
		for i in service.choices.size():
			card.replies.append({"id": "practice:%s:%d" % [id, i], "label": service.choices[i]})
		card.replies[0].label += " · Follow the prints and choose a stone for your charm"
		council.refresh({"council": card.duplicate(true), "level": 2})
		council.show_dialogue()
		council._process(1.)
		assert(sheet.lead_buttons.size() == 2 and not sheet.accept.visible)
		assert(sheet.writing.get_children().any(func(label): return label is Label and label.text == service.hint))
		for view in [Vector2(1280, 720), Vector2(390, 844), Vector2(844, 390)]:
			sheet.layout(view, view.x < 1000)
			assert(Rect2(Vector2.ZERO, view).encloses(Rect2(sheet.position, sheet.size * sheet.scale)))
			assert(not sheet.lead_buttons[0].get_rect().intersects(sheet.lead_buttons[1].get_rect()))
			for button in sheet.lead_buttons:
				for label in button.get_children():
					assert(label.position.y + label.get_minimum_size().y <= button.size.y)
		await _proof(id + "-hint")
		var index := int(service.correct)
		sheet.lead_buttons[index].pressed.emit()
		assert(orders.back() == "reply:" + card.replies[index].id)
		card.clue = service.confirm
		card.replies = [{"id": "serve:" + id, "label": service.action}]
		council.refresh({"council": card, "level": 2})
		council._process(1.)
		assert(sheet.lead_buttons.is_empty() and sheet.accept.visible and sheet.accept.text == service.action)
		assert(sheet.accept.get_combined_minimum_size().x <= 246)
		await _proof(id + "-confirm")
		sheet.accept.pressed.emit()
		assert(orders.back() == "reply:serve:" + id)
		council.handle_escape()
