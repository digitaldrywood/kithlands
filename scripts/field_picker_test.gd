extends SceneTree

var picked: Array[String] = []
var picker := preload("res://emote_picker.gd").new()


func _initialize() -> void:
	_run.call_deferred()


func _key(code: Key, unicode := 0) -> void:
	var key := InputEventKey.new()
	key.keycode = code
	key.unicode = unicode
	key.pressed = true
	root.push_input(key)
	key.pressed = false
	root.push_input(key)


func _click(at: Vector2) -> void:
	var click := InputEventMouseButton.new()
	click.position = at
	click.button_index = MOUSE_BUTTON_LEFT
	click.pressed = true
	root.push_input(click, true)
	click.pressed = false
	root.push_input(click, true)


func _run() -> void:
	root.add_child(picker)
	picker.set_anchors_preset(Control.PRESET_TOP_LEFT)
	picker.requested.connect(func(command): picked.append(command))
	assert(not picker.visible)
	for area in [Vector2(1280, 720), Vector2(375, 680), Vector2(1280, 2048), Vector2(720, 360)]:
		picker.size = area
		picker.show_entry()
		await process_frame
		await process_frame
		assert(picker.field.has_focus() and picker.field.text == "/")
		assert(Rect2(Vector2.ZERO, area).encloses(picker.card.get_global_rect()))
		_key(KEY_W, 119)
		_key(KEY_ENTER)
		assert(picker.visible and picked.is_empty() and picker.field.has_focus())
		assert(picker._hint.text.begins_with("Unknown"))
		picker.field.text = "/emotes"
		_key(KEY_ENTER)
		await process_frame
		await process_frame
		assert(picker.commands.sit.has_focus())
		assert(Rect2(Vector2.ZERO, area).encloses(picker.card.get_global_rect()))
		for choice in picker.commands.values():
			assert(choice.size.y >= 48 and picker.card.get_global_rect().encloses(choice.get_global_rect()))
		_key(KEY_ESCAPE)
		assert(not picker.visible and picked.is_empty())
	for command in picker.COMMANDS:
		picker.show_entry()
		picker.field.text = " /" + command.to_upper() + " "
		_key(KEY_ENTER)
		assert(not picker.visible and picked.pop_back() == command and picked.is_empty())
		picker.show_picker()
		await process_frame
		await process_frame
		_click(picker.commands[command].get_global_rect().get_center())
		assert(not picker.visible and picked.pop_back() == command and picked.is_empty())
	picker.show_picker()
	_click(Vector2(2., 2.))
	assert(not picker.visible and picked.is_empty())
	picker.show_entry()
	_key(KEY_ESCAPE)
	assert(not picker.visible and picked.is_empty())
	print("PASS emote entry, picker, cancellation and sizing")
	quit()
