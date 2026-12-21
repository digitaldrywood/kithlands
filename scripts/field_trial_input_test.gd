extends SceneTree

var trial := preload("res://field_trial.gd").new()
var commands: Array[String] = []
var failures := 0


func _initialize() -> void:
	call_deferred("_run")


func check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failures += 1


func key(code: Key) -> void:
	for down in [true, false]:
		var input := InputEventKey.new()
		input.keycode = code
		input.pressed = down
		root.push_input(input)


func snapshot(serial: int, needle: int = 0, xp := 0, guided := false) -> void:
	trial.refresh({
		"story": {"id": "oren", "name": "The mill below the water"},
		"trial": {
			"serial": "trial:origin_oren_0:%d:" % serial, "kind": "signal",
			"status": "Load to target · 1 east, 1 north",
			"needle": needle, "manual": true, "goal": "421", "board": "", "count": 0,
			"tint": "b5e38a", "title": "A woven cradle", "task": "Catch",
			"note": "", "guided": guided, "award": 0 if guided else 3, "xp": xp,
		}
	})


func _run() -> void:
	root.add_child(trial)
	trial.ordered.connect(func(id: String): commands.append(id))
	snapshot(1)
	await process_frame
	check(trial.header.get_line_count() == 1 and trial.status.get_line_count() == 1, "Trial directions need their own line")
	check(trial.status.text.contains("1 east, 1 north") and trial.status.position.y >= trial.title.get_rect().end.y, "Trial title must clear the directions")
	key(KEY_3)
	await create_timer(.13).timeout
	key(KEY_3)
	await create_timer(.13).timeout
	key(KEY_1)
	snapshot(1, 1)
	check(commands == ["trial:origin_oren_0:1:3"], "No early resend on clock update")
	snapshot(2, 2)
	snapshot(3, 3)
	check(commands == ["trial:origin_oren_0:1:3", "trial:origin_oren_0:2:3", "trial:origin_oren_0:3:1"], "Keep manual inputs in order")
	snapshot(4)
	key(KEY_G)
	snapshot(4, 1)
	check(commands.size() == 3 and trial.message.text.contains("3 mastery"), "Warn before forfeiting mastery")
	key(KEY_ESCAPE)
	check(commands.size() == 3 and not trial.confirming_guide, "Cancel without leaving")
	trial.guide_button.pressed.emit()
	trial.guide_button.pressed.emit()
	check(commands.size() == 4 and commands.back().ends_with(":4:guide"), "Confirm one guided move")
	snapshot(5, 0, 0, true)
	key(KEY_G)
	key(KEY_G)
	snapshot(6, 0, 0, true)
	check(commands.size() == 6 and commands.back().ends_with(":6:guide"), "Keep guided inputs")
	key(KEY_G)
	key(KEY_ESCAPE)
	snapshot(7)
	check(commands.size() == 7 and commands.back().ends_with(":7:close"), "Close supersedes pending inputs")
	key(KEY_G)
	trial.refresh({})
	snapshot(8)
	check(commands.size() == 7, "Drop pending inputs after completion")
	key(KEY_3)
	key(KEY_3)
	snapshot(11)
	check(commands.size() == 8, "Drop pending inputs after an unrelated board revision")
	check(not trial.reward.text.contains("XP"), "Ordinary trials must not promise XP")
	snapshot(12, 0, 19)
	check(trial.reward.text.contains("+19 XP") and trial.reward.text.contains("+3 mastery"), "Show rescue rewards")
	snapshot(13, 0, 19, true)
	check(trial.reward.text.contains("+19 XP") and trial.reward.text.contains("No mastery"), "Keep guided XP")
	snapshot(14, 0, 0, true)
	check(not trial.reward.text.contains("XP"), "Clear paid rescue XP")
	var view: Dictionary = trial.data.duplicate()
	view.status = "2/3 caught"
	view.blocked = 2
	trial.refresh({"story": {"id": "oren", "name": "Test"}, "trial": view})
	check(trial.status.text.ends_with(view.status), "Show current board progress")
	check(not trial.buttons[0].disabled and trial.buttons[1].disabled, "Dim blocked controls only")
	snapshot(15)
	check(not trial.buttons[1].disabled, "Clear blocked controls on a new board")
	trial.refresh({})
	commands.clear()
	trial.expect("origin_oren_0")
	key(KEY_2)
	trial.refresh({}, ["use:origin_oren_0"])
	key(KEY_3)
	key(KEY_8)
	check(commands.is_empty(), "Wait for the board serial")
	snapshot(16)
	snapshot(17)
	snapshot(18)
	check(commands == ["trial:origin_oren_0:16:2", "trial:origin_oren_0:17:3"], "Route early keys only to the requested board")
	for reason in ["timeout", "rejected", "different", "combat"]:
		trial.refresh({})
		trial.expect("elsewhere" if reason == "different" else "origin_oren_0")
		key(KEY_1)
		if reason == "timeout":
			trial.opening_until = 0
		elif reason == "rejected":
			trial.refresh({})
		elif reason == "combat":
			trial.refresh({"combat": true}, ["use:origin_oren_0"])
		snapshot(19)
		check(commands.size() == 2, "Drop early input after " + reason)
	trial.refresh({})
	trial.expect("origin_oren_0")
	key(KEY_2)
	key(KEY_ESCAPE)
	key(KEY_1)
	snapshot(20)
	check(commands.size() == 3 and commands.back().ends_with(":20:close"), "Escape cancels queued opening moves")
	var near := {"nearby": [{"id": "origin_oren_0", "trial": true}]}
	for reason in ["resume", "combat", "world", "timeout", "different"]:
		commands.clear()
		snapshot(21)
		key(KEY_ESCAPE)
		key(KEY_F)
		key(KEY_F)
		var after := near.duplicate(true)
		if reason == "timeout":
			trial.ack_deadline = 0
		elif reason == "different":
			after.nearby[0].id = "elsewhere"
		elif reason != "resume":
			after[reason] = true
		trial.refresh(after)
		trial.refresh(near)
		var expected := ["trial:origin_oren_0:21:close"]
		if reason == "resume":
			expected.append("use:origin_oren_0")
		check(commands == expected, "Quick resume after " + reason)
	commands.clear()
	snapshot(22)
	key(KEY_3)
	key(KEY_ESCAPE)
	key(KEY_F)
	snapshot(23)
	trial.refresh(near)
	check(commands == ["trial:origin_oren_0:22:3", "trial:origin_oren_0:23:close", "use:origin_oren_0"], "Reopen after a pending move")
	commands.clear()
	snapshot(24)
	key(KEY_F)
	key(KEY_ESCAPE)
	trial.refresh(near)
	check(commands == ["trial:origin_oren_0:24:close"], "Ignore F before closing")
	print("Trial input failures: ", failures)
	quit(failures)
