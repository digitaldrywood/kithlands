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
	assert(sheet.visible and not council.panel.visible and council.shade.color.a == 0)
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
	card.erase("errand")
	card.erase("quest")
	card.replies = []
	council.refresh({"council": card})
	council.show_dialogue()
	assert(council.panel.visible and not sheet.visible and council.shade.color.a > 0)
	council.free()
	print("Quest sheet sizing, status, acceptance, turn-in, dismissal and legacy council passed")
	quit()


func _proof(tag: String) -> void:
	var folder := OS.get_environment("QUEST_PROOF")
	if folder.is_empty():
		return
	await create_timer(.35).timeout
	await RenderingServer.frame_post_draw
	root.get_texture().get_image().save_png(folder.path_join(tag + ".png"))
