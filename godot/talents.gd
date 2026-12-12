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
var techniques := HBoxContainer.new()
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
	body.add_theme_constant_override("separation", 7)
	var header := HBoxContainer.new()
	body.add_child(header)
	header.add_child(progress)
	progress.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	progress.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	swap = _button(header, _switch)
	swap.size_flags_horizontal = Control.SIZE_SHRINK_END
	swap.custom_minimum_size.x = 130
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
				arrow.text = " > "
				arrow.add_theme_color_override("font_color", GOLD)
				pair.add_child(arrow)
			options.append(_button(pair, _select.bind(branch * 2 + step)))
	body.add_child(summary)
	summary.add_theme_color_override("font_color", GOLD)
	summary.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	summary.add_theme_font_size_override("font_size", 15)
	body.add_child(techniques)
	for i in 2:
		var fork := _button(techniques, _select.bind(i))
		fork.custom_minimum_size.y = 54
		forks.append(fork)
	body.add_child(description)
	description.add_theme_font_size_override("font_size", 16)
	description.add_theme_color_override("font_color", PAPER)
	description.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	description.custom_minimum_size.y = 68
	var commands := HBoxContainer.new()
	body.add_child(commands)
	learn = _button(commands, _learn)
	refund = _button(commands, _refund)


func _button(row: HBoxContainer, callback: Callable) -> Button:
	var b := Button.new()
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


func _switch() -> void:
	advanced = not advanced
	var entries: Array = data.techniques if advanced else data.choices
	var equipped := entries.find_custom(func(e: Dictionary): return e.learned)
	scroll_vertical = 0
	_select(maxi(0, equipped))


func _learn() -> void:
	var entries: Array = data.techniques if advanced else data.choices
	var action: String = entries[selected].get("action", "")
	if action:
		ordered.emit(action)


func _refund() -> void:
	if confirming and data.get("reset"):
		ordered.emit(data.reset)
	confirming = not confirming
	_paint()


func refresh(hero: Dictionary) -> void:
	var key: String = hero.get("id", "") + "/" + hero.get("trait", "")
	var update: Dictionary = hero.get("talents", {})
	if key == current and update == data:
		return
	if key != current:
		selected = 0
		advanced = false
		scroll_vertical = 0
	current = key
	data = update
	confirming = false
	_paint()


func _paint() -> void:
	if data.is_empty():
		hide()
		return
	var unlocked: bool = data.get("technique_rank", 0) > 0
	swap.visible = data.has("techniques")
	swap.text = "Core talents" if advanced else "Techniques"
	paths.visible = not advanced
	techniques.visible = advanced
	summary.visible = advanced
	if advanced:
		var rank: int = data.technique_rank
		progress.text = "Rank %d" % rank if rank else "Training"
		if data.technique_next:
			progress.text += "  ·  %d / %d XP" % [data.xp, data.technique_next]
		summary.text = "Choose one way to improve your party signature."
	else:
		progress.text = "%d free  ·  %d learned" % [data.available, data.spent]
		if data.next:
			progress.text += "  ·  %d/%d XP" % [data.xp, data.next]
		elif not unlocked and data.get("technique_next"):
			progress.text += "  ·  %d/%d XP" % [data.xp, data.technique_next]
		elif unlocked:
			for fork in data.techniques:
				if fork.learned:
					progress.text += "  ·  " + fork.name
				elif fork.get("action"):
					swap.text = "Techniques  •"
	var entries: Array = data.techniques if advanced else data.choices
	var buttons := forks if advanced else options
	for i in buttons.size():
		var c: Dictionary = entries[i]
		var b := buttons[i]
		b.text = ("•  " if c.learned else "") + c.name
		b.tooltip_text = c.detail
		var tint := GREEN if c.learned else (PAPER if c.get("action") else Color("9aabb7"))
		b.add_theme_color_override("font_color", tint)
		var bg := Color("1d403b") if c.learned else Color("192b35")
		var border := GOLD if i == selected else Color("40505a")
		b.add_theme_stylebox_override("normal", _panel(bg, border))
	var entry: Dictionary = entries[selected]
	description.text = entry.detail + "\n" + entry.get("reason", "Spend one point to learn.")
	if advanced:
		description.text = entry.detail
		if entry.get("preview"):
			description.text += "\nNext rank  ·  " + entry.preview
		description.text += "\n" + entry.get("reason", "No extra talent points needed.")
	elif data.get("lesson"):
		description.text += "\n" + data.lesson
	learn.disabled = not entry.get("action")
	learn.text = "Learn talent" if not entry.learned else "Learned"
	if advanced:
		learn.text = "Specialize" if not entry.learned else "Active"
	refund.disabled = not data.get("reset")
	refund.text = "Confirm refund" if confirming else "Refund points"
	if confirming:
		description.text = "Clear these talents and technique? Other builds stay unchanged."
