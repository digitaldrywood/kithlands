extends SceneTree

const Council := preload("res://council.gd")


func _initialize() -> void:
	_run.call_deferred()


func _run() -> void:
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
	for view in [Vector2(1087, 843), Vector2(390, 844), Vector2(844, 390)]:
		sheet.layout(view, view.x < 1000)
		assert(Rect2(Vector2.ZERO, view).encloses(Rect2(sheet.position, sheet.size * sheet.scale)))
		assert(sheet.back.position.y > sheet.prize_y + 56)
	council._layout()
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
	await _topics(council, orders)
	card.erase("errand")
	card.erase("quest")
	card.replies = []
	council.refresh({"council": card})
	council.show_dialogue()
	assert(council.scroll.visible and sheet.visible and council.shade.color.a == 0)
	council.free()
	print("Quest sheet sizing, paging, selection, rewards, turn-in, dismissal and conversation switching passed")
	quit()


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
	council.refresh({"council": card.duplicate(true), "level": 9})
	council.show_dialogue()
	var sheet = council.sheet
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
	for view in [Vector2(1087, 843), Vector2(390, 844), Vector2(844, 390)]:
		sheet.layout(view, view.x < 1000)
		assert(Rect2(Vector2.ZERO, view).encloses(Rect2(sheet.position, sheet.size * sheet.scale)))
	council._layout()
	await _proof("equipment")
	sheet.accept.pressed.emit()
	assert(orders.back() == "reply:accept:" + quest.id)
	card.topics = [topics[4]]
	card.errand.quantity = 0
	card.replies = null
	council.refresh({"council": card.duplicate(true)})
	assert(not sheet.item.visible and not sheet.rows[0].visible and not sheet.next.visible)
	assert(not sheet.accept.visible)
	council.handle_escape()


func _proof(tag: String) -> void:
	var folder := OS.get_environment("QUEST_PROOF")
	if folder.is_empty():
		return
	await create_timer(.35).timeout
	await RenderingServer.frame_post_draw
	root.get_texture().get_image().save_png(folder.path_join(tag + ".png"))
