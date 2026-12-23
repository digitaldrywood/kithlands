extends ScrollContainer
## Each row is a separate branch. All costs, restrictions and actions come from Go.
signal ordered(command: String)

const GOLD := Color("f2cc85")
const PAPER := Color("eee5d0")
const GREEN := Color("9ce0b9")
var current := ""
var selected := 0
var data: Dictionary
var options: Array[Button] = []
var progress := Label.new()
var description := Label.new()
var learn: Button
var refund: Button
var confirming := false
var advanced := false
var swap: Button
var paths := VBoxContainer.new()
var techniques := VBoxContainer.new()
var milestone := Label.new()
var xp := ProgressBar.new()
var forks: Array[Button] = []
var summary := Label.new()


func _ready() -> void:
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	offset_top = 105
	offset_left = 18
	offset_right = -18
	offset_bottom = -14
	horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	var body := VBoxContainer.new()
	add_child(body)
	body.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	body.add_theme_constant_override("separation", 5)
	var header := HBoxContainer.new()
	body.add_child(header)
	var meter := VBoxContainer.new()
	header.add_child(meter)
	meter.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	meter.add_theme_constant_override("separation", 0)
	meter.add_child(progress)
	meter.add_child(milestone)
	milestone.add_theme_font_size_override("font_size", 14)
	milestone.add_theme_color_override("font_color", PAPER)
	meter.add_child(xp)
	xp.show_percentage = false
	xp.custom_minimum_size.y = 4
	xp.add_theme_stylebox_override("background", _panel(Color("263841"), Color("263841")))
	xp.add_theme_stylebox_override("fill", _panel(GREEN, GREEN))
	swap = _button(header, _switch)
	swap.size_flags_horizontal = Control.SIZE_SHRINK_END
	swap.custom_minimum_size.x = 150
	body.add_child(paths)
	paths.add_theme_constant_override("separation", 6)
	progress.add_theme_color_override("font_color", GOLD)
	progress.add_theme_font_size_override("font_size", 16)
	for branch in 3:
		var pair := HBoxContainer.new()
		paths.add_child(pair)
		for step in 2:
			if step == 1:
				var arrow := Label.new()
				arrow.text = " › "
				arrow.add_theme_color_override("font_color", GOLD)
				pair.add_child(arrow)
			options.append(_choice(pair, branch * 2 + step, false))
	body.add_child(summary)
	summary.add_theme_color_override("font_color", GOLD)
	summary.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	summary.add_theme_font_size_override("font_size", 15)
	body.add_child(techniques)
	for i in 2:
		forks.append(_choice(techniques, i, true))
	body.add_child(description)
	description.add_theme_font_size_override("font_size", 16)
	description.add_theme_color_override("font_color", PAPER)
	description.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	description.custom_minimum_size.y = 68
	var commands := HBoxContainer.new()
	body.add_child(commands)
	learn = _button(commands, _learn)
	refund = _button(commands, _refund)
	visibility_changed.connect(_close_prompt)


func _close_prompt() -> void:
	# Never leave a destructive confirmation armed across menu visits.
	if confirming and not is_visible_in_tree():
		_select(selected)


func _choice(row: BoxContainer, index: int, compare: bool) -> Button:
	var b := _button(row, _select.bind(index))
	var copy := VBoxContainer.new()
	b.add_child(copy)
	copy.name = "Card"
	copy.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	copy.offset_left = 10
	copy.offset_right = -10
	copy.alignment = BoxContainer.ALIGNMENT_CENTER
	copy.mouse_filter = Control.MOUSE_FILTER_IGNORE
	copy.add_theme_constant_override("separation", 0)
	var title := HBoxContainer.new()
	copy.add_child(title)
	title.name = "Title"
	title.mouse_filter = Control.MOUSE_FILTER_IGNORE
	var label := _caption(title, "Name", 16)
	label.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	_caption(title, "State", 14)
	if compare:
		b.custom_minimum_size.y = 78
		var detail := _caption(copy, "Effect", 15)
		detail.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	return b


func _caption(row: BoxContainer, id: String, size_px: int) -> Label:
	var label := Label.new()
	label.name = id
	row.add_child(label)
	label.add_theme_font_size_override("font_size", size_px)
	label.add_theme_color_override("font_color", PAPER)
	return label


func _button(row: BoxContainer, callback: Callable) -> Button:
	var b := preload("res://field_hint_button.gd").new()
	row.add_child(b)
	b.custom_minimum_size.y = 44
	b.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	b.add_theme_font_size_override("font_size", 16)
	b.add_theme_color_override("font_color", PAPER)
	b.add_theme_color_override("font_disabled_color", Color("9aabb7"))
	b.add_theme_stylebox_override("normal", _panel(Color("192b35"), Color("40505a")))
	b.add_theme_stylebox_override("hover", _panel(Color("29434b"), GOLD))
	b.add_theme_stylebox_override("pressed", _panel(Color("173738"), GOLD))
	b.add_theme_stylebox_override("disabled", _panel(Color("141c25"), Color("37424a")))
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.pressed.connect(callback)
	return b


func _panel(color: Color, border: Color) -> StyleBoxFlat:
	var p := StyleBoxFlat.new()
	p.bg_color = color
	p.border_color = border
	p.set_border_width_all(1)
	p.set_corner_radius_all(6)
	return p


func _select(i: int) -> void:
	selected = i
	confirming = false
	_paint()


func inspect_technique(index: int) -> void:
	if index >= 0 and index < data.get("techniques", []).size():
		advanced = true
		scroll_vertical = 0
		_select(index)


func _switch() -> void:
	advanced = not advanced
	scroll_vertical = 0
	_select(_initial(data.techniques if advanced else data.choices))


func _initial(entries: Array) -> int:
	var ready := entries.find_custom(func(e: Dictionary): return e.has("action"))
	if ready >= 0:
		return ready
	return maxi(0, entries.find_custom(func(e: Dictionary): return e.learned))


func _learn() -> void:
	if confirming:
		confirming = false
		_paint()
		return
	var entries: Array = data.techniques if advanced else data.choices
	var action: String = entries[selected].get("action", "")
	if action:
		ordered.emit(action)


func _refund() -> void:
	var send := confirming
	confirming = not confirming
	_paint()
	if send and data.get("reset"):
		ordered.emit(data.reset)


func refresh(hero: Dictionary) -> void:
	var key: String = hero.get("id", "") + "/" + hero.get("trait", "")
	var update: Dictionary = hero.get("talents", {})
	if key == current and update == data:
		return
	if key != current or data.is_empty():
		selected = _initial(update.get("choices", []))
		advanced = false
		scroll_vertical = 0
	current = key
	data = update
	confirming = false
	visible = not data.is_empty()
	_paint()


func _paint() -> void:
	if data.is_empty():
		hide()
		return
	var special: Array = data.get("techniques", [])
	advanced = advanced and not special.is_empty()
	swap.visible = not special.is_empty()
	paths.visible = not advanced
	techniques.visible = advanced
	summary.visible = advanced
	var trained := special.find_custom(func(e: Dictionary): return e.learned)
	summary.text = (
		"Your technique improves your signature in a full party."
		if trained >= 0
		else "Choose one signature bonus. It applies in a full party."
	)
	var ready := special.any(func(e: Dictionary): return e.has("action"))
	swap.text = "Core talents" if advanced else ("Choose technique" if ready else "Techniques")
	_progress()
	var entries: Array = special if advanced else data.choices
	var buttons := forks if advanced else options
	for i in buttons.size():
		_choice_state(buttons[i], entries[i], i == selected)
	var entry: Dictionary = entries[selected]
	_explain(entry, ready, special[trained].name if trained >= 0 else "")
	_commands(entry)


func _explain(entry: Dictionary, ready: bool, technique: String) -> void:
	description.custom_minimum_size.y = 24 if advanced else 72
	description.text = entry.get(
		"reason", "No talent point needed." if advanced else "Costs 1 talent point."
	)
	if not advanced:
		if entry.learned:
			if ready:
				description.text = "Choose a technique to improve your signature."
			elif data.choices.any(func(c: Dictionary): return c.has("action")):
				description.text = "Select a ready talent to spend a point."
			elif technique:
				description.text = "Technique  ·  " + technique
			elif data.get("reset"):
				description.text = "Refund to change this build."
			else:
				description.text = "Visit camp to change this build."
		description.text = entry.detail + "\n" + description.text
		if data.get("lesson"):
			description.text += "\n" + data.lesson


func _commands(entry: Dictionary) -> void:
	learn.disabled = not entry.get("action") and not confirming
	learn.text = "Learn " + entry.name if not entry.learned else "Learned"
	if advanced:
		learn.text = "Choose " + entry.name if not entry.learned else "Chosen"
	if entry.get("action") and not confirming:
		learn.add_theme_stylebox_override("normal", _panel(Color("20544a"), GREEN))
	else:
		learn.add_theme_stylebox_override("normal", _panel(Color("192b35"), Color("40505a")))
	refund.disabled = not data.get("reset")
	refund.text = "Confirm refund" if confirming else "Refund points"
	if confirming:
		learn.text = "Cancel"
		description.text = "Clear talents and technique for this build only?"


func _progress() -> void:
	var rank := int(data.get("technique_rank", 0))
	var core: bool = not advanced and data.next > 0
	var goal := int(data.next if core else data.get("technique_next", 0))
	progress.text = "%d points left   ·   %d learned" % [data.available, data.spent]
	if data.available == 1:
		progress.text = "1 point left   ·   %d learned" % data.spent
	if advanced:
		progress.text = "Technique rank %d" % rank if rank else "Technique preview"
	xp.visible = goal > 0
	if goal:
		var reward := "next point" if core else "techniques"
		if not core and rank:
			reward = "rank %d" % (rank + 1) if advanced else "technique rank %d" % (rank + 1)
		milestone.text = "%d XP to %s  ·  %d/%d" % [goal - data.xp, reward, data.xp, goal]
		xp.max_value = goal
		xp.value = data.xp
	else:
		milestone.text = "%d training XP   ·   Maximum rank" % data.xp


func _choice_state(b: Button, entry: Dictionary, chosen: bool) -> void:
	var title := b.get_node("Card/Title")
	var label := title.get_node("Name") as Label
	var state := title.get_node("State") as Label
	label.text = entry.name
	var tint := GREEN if entry.learned else (GOLD if entry.get("action") else Color("b4c3cc"))
	state.add_theme_color_override("font_color", tint)
	if advanced:
		state.text = "Chosen" if entry.learned else ""
		if entry.get("preview"):
			var next := "Rank %d  ·  %s" % [data.technique_rank + 1, entry.preview]
			state.text += ("    " if state.text else "") + next
		var effect := b.get_node("Card/Effect") as Label
		effect.text = entry.detail
	else:
		state.text = "Learned" if entry.learned else ("Ready" if entry.get("action") else "Locked")
	b.accessibility_name = label.text + " " + state.text
	b.accessibility_description = entry.detail
	b.tooltip_text = "" if advanced or chosen else entry.detail
	b.refresh_hint()
	var bg := Color("1d403b") if entry.learned else Color("192b35")
	var border := GOLD if chosen else Color("40505a")
	if chosen:
		bg = Color("245049") if entry.learned else Color("273e49")
	b.add_theme_stylebox_override("normal", _panel(bg, border))
