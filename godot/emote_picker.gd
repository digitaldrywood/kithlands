extends Control

signal requested(command: String)

const COMMANDS := ["sit", "stand", "laugh", "wave", "bow", "cheer", "dance"]
const GOLD := Color("f3ce87")
const PAPER := Color("eee5d0")
const HINT := "Try /wave or /emotes to see all gestures."

var field := LineEdit.new()
var card := PanelContainer.new()
var commands := {}
var _frames := preload("res://field_panels.gd").new()
var _row := HBoxContainer.new()
var _choices := GridContainer.new()
var _hint := Label.new()


func _init() -> void:
	hide()


func _ready() -> void:
	set_anchors_and_offsets_preset(PRESET_FULL_RECT)
	add_child(card)
	card.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	card.mouse_filter = MOUSE_FILTER_STOP
	card.add_theme_stylebox_override("panel", _frames.panel(Color("b78b52"), Color("0d1725fa"), 8))
	var content := VBoxContainer.new()
	card.add_child(content)
	content.add_theme_constant_override("separation", 6)
	var heading := HBoxContainer.new()
	content.add_child(heading)
	var title := Label.new()
	title.text = "Emotes"
	title.add_theme_color_override("font_color", GOLD)
	title.add_theme_font_size_override("font_size", 21)
	title.size_flags_horizontal = SIZE_EXPAND_FILL
	heading.add_child(title)
	var close := _button(heading, "×", dismiss)
	close.accessibility_name = "Close emotes"
	close.custom_minimum_size.x = 48
	close.size_flags_horizontal = SIZE_SHRINK_END
	content.add_child(_row)
	_row.add_child(field)
	field.size_flags_horizontal = SIZE_EXPAND_FILL
	field.accessibility_name = "Emote command"
	field.max_length = 32
	field.keep_editing_on_text_submit = true
	field.context_menu_enabled = false
	field.add_theme_font_size_override("font_size", 19)
	field.add_theme_color_override("font_color", PAPER)
	field.add_theme_color_override("caret_color", GOLD)
	field.add_theme_stylebox_override("normal", _frames.panel(Color("876244"), Color("080f19"), 6))
	field.text_submitted.connect(_submit)
	field.text_changed.connect(func(_word): _hint.text = HINT)
	var list := _button(_row, "Show all", show_picker)
	list.custom_minimum_size.x = 108
	list.size_flags_horizontal = SIZE_SHRINK_END
	content.add_child(_hint)
	_hint.add_theme_font_size_override("font_size", 15)
	_hint.add_theme_color_override("font_color", Color("bccec9"))
	_hint.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	content.add_child(_choices)
	for command in COMMANDS:
		commands[command] = _button(_choices, "/" + command, _submit.bind(command))
	_button(_choices, "Type…", show_entry).add_theme_color_override("font_color", GOLD)
	resized.connect(_layout)
	card.minimum_size_changed.connect(_layout)


func _button(parent: Container, caption: String, action: Callable) -> Button:
	var button := Button.new()
	parent.add_child(button)
	button.text = caption
	button.custom_minimum_size = Vector2(90, 48)
	button.size_flags_horizontal = SIZE_EXPAND_FILL
	button.mouse_default_cursor_shape = CURSOR_POINTING_HAND
	button.add_theme_font_size_override("font_size", 17)
	button.add_theme_color_override("font_color", PAPER)
	button.add_theme_stylebox_override("normal", _frames.panel(Color("53677a"), Color("192c3e"), 5))
	button.add_theme_stylebox_override("hover", _frames.panel(GOLD, Color("254453"), 5))
	button.add_theme_stylebox_override("pressed", _frames.panel(GOLD, Color("134946"), 5))
	button.pressed.connect(action)
	return button


func _layout() -> void:
	if not visible:
		return
	var factor := 1.
	if size.y > size.x * 1.25:
		var width := preload("res://field_hud.gd").screen_width(get_window())
		factor = maxf(1., minf(size.x / maxf(1., width), size.y / 560.))
	var available := size / factor
	_choices.columns = 2 if available.x < 440 else 4
	card.scale = Vector2.ONE * factor
	card.size = Vector2(minf(468., available.x - 24.), card.get_combined_minimum_size().y)
	card.position = (Vector2((available.x - card.size.x) * .5, maxf(8., available.y - card.size.y - 150.)) * factor).round()


func show_entry() -> void:
	_choices.hide()
	_row.show()
	_hint.show()
	_hint.text = HINT
	field.text = "/"
	show()
	_layout()
	field.grab_focus()
	field.edit()
	field.caret_column = 1


func show_picker() -> void:
	_row.hide()
	_hint.hide()
	_choices.show()
	show()
	_layout()
	commands.sit.grab_focus()


func dismiss() -> void:
	hide()
	field.clear()


func _submit(text: String) -> void:
	var command := text.strip_edges().to_lower().trim_prefix("/")
	if command == "emotes" or command.is_empty():
		show_picker()
	elif commands.has(command):
		dismiss()
		requested.emit(command)
	else:
		_hint.text = "Unknown emote. Choose Show all to see the list."
		field.grab_focus()
		field.edit()
		field.select_all()


func _input(event: InputEvent) -> void:
	if visible and event.is_action_pressed("ui_cancel"):
		get_viewport().set_input_as_handled()
		dismiss()


func _gui_input(event: InputEvent) -> void:
	if (event is InputEventMouseButton or event is InputEventScreenTouch) and event.pressed:
		accept_event()
		dismiss()
