extends Control

signal ordered(id: String)
const HUD := preload("res://field_hud.gd")
var toggle := Button.new()
var body := PanelContainer.new()
var scroll := ScrollContainer.new()
var choices := VBoxContainer.new()
var buttons: Array[Button] = []
var legend := Label.new()
var party := Label.new()
var data_cache: Dictionary = {}
var hero_id := ""
var current: Dictionary = {}


static func describe(option: Dictionary, selected: bool) -> String:
	var label := "%s, %s, %s armor" % [option.title, option.role, option.starter_armor]
	if option.get("armor_type") and option.armor_type != option.starter_armor:
		label += ", up to " + option.armor_type
	return "%s%s. %s. %s" % [
		"Selected, " if selected else "", label, option.difficulty, option.playstyle
	]


static func recruitment(role: String, members: Array) -> String:
	for member in members:
		if member.role == role:
			return "Reserve · %s fills %s" % [member.name, role]
	return "Joins party · Open " + role + " slot"


func _plate(color: Color, edge: Color) -> StyleBoxFlat:
	var plate := StyleBoxFlat.new()
	plate.bg_color = color
	plate.border_color = edge
	plate.set_border_width_all(1)
	plate.set_corner_radius_all(6)
	plate.set_content_margin_all(6)
	plate.content_margin_top = 3.
	plate.content_margin_bottom = 3.
	return plate


func _style(b: Button) -> void:
	b.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	b.focus_mode = Control.FOCUS_ALL
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.add_theme_font_size_override("font_size", 16)
	b.add_theme_stylebox_override("normal", _plate(Color("302634"), Color("bf985c")))
	b.add_theme_stylebox_override("hover", _plate(Color("463034"), Color("ffdd92")))
	b.add_theme_stylebox_override("pressed", _plate(Color("2c2321"), Color("ffdd92")))
	b.add_theme_color_override("font_color", Color("ffdf9f"))
	b.add_theme_color_override("font_disabled_color", Color("bcd3c9"))


func _ready() -> void:
	mouse_filter = Control.MOUSE_FILTER_IGNORE
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	add_child(toggle)
	_style(toggle)
	toggle.set_anchors_preset(Control.PRESET_TOP_RIGHT)
	toggle.offset_left = -136
	toggle.offset_right = -12
	toggle.offset_top = 12
	toggle.offset_bottom = 56
	toggle.pressed.connect(func(): _expand(not body.visible))
	add_child(body)
	body.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	body.offset_top = 103
	body.add_theme_stylebox_override("panel", _plate(Color("0e151f"), Color("70593d")))
	var stack := VBoxContainer.new()
	body.add_child(stack)
	stack.add_theme_constant_override("separation", 6)
	for label in [legend, party]:
		label.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
		label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		label.add_theme_font_size_override("font_size", 15)
		label.add_theme_color_override("font_color", Color("c9d9dc"))
	stack.add_child(legend)
	stack.add_child(scroll)
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	scroll.size_flags_vertical = Control.SIZE_EXPAND_FILL
	scroll.follow_focus = true
	scroll.add_child(choices)
	choices.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	choices.size_flags_vertical = Control.SIZE_EXPAND_FILL
	choices.add_theme_constant_override("separation", 5)
	stack.add_child(party)
	_expand(false)
	hide()


func _expand(open: bool) -> void:
	body.visible = open
	toggle.text = "Done" if open else "Classes  ›"
	toggle.accessibility_name = "Close class choices" if open else "Choose a class"
	if open:
		scroll.scroll_vertical = 0
		refresh(current, data_cache)


func _choose(index: int) -> void:
	if current and index < current.classes.size():
		ordered.emit("class:" + hero_id + ":" + current.classes[index].id)


func refresh(hero: Dictionary, data: Dictionary) -> void:
	if hero_id != hero.get("id", ""):
		_expand(false)
	hero_id = hero.get("id", "")
	current = hero
	data_cache = data
	visible = hero.has("classes") and not hero.classes.is_empty()
	if not visible or not body.visible:
		return
	legend.text = (
		"Choose a class before starting the story."
		if not hero.available
		else "Choose a class for " + hero.name + "."
	)
	if hero.get("checkpoint"):
		legend.text = "Your story progress carries over when you change class."
	if not data.can_swap:
		legend.text = "Return to camp or an inn to change class."
	var names := PackedStringArray()
	for m in data.party:
		names.append(m.name + " (" + m.role + ")")
	party.text = "Party    " + "   ·   ".join(names)
	while buttons.size() < hero.classes.size():
		var button := Button.new()
		choices.add_child(button)
		button.size_flags_vertical = Control.SIZE_EXPAND_FILL
		button.icon_alignment = HORIZONTAL_ALIGNMENT_LEFT
		button.add_theme_constant_override("icon_max_width", 36)
		button.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		_style(button)
		button.pressed.connect(_choose.bind(buttons.size()))
		buttons.append(button)
	for i in buttons.size():
		var b := buttons[i]
		b.visible = i < hero.classes.size()
		if not b.visible:
			continue
		var c: Dictionary = hero.classes[i]
		b.icon = HUD.class_icon(c.id)
		var selected: bool = c.id == hero.class_id
		b.disabled = selected or not data.can_swap
		var detail: String = "Signature   ·   " + c.signature
		if not hero.available:
			detail = recruitment(c.role, data.party)
		elif hero.active and not selected:
			for m in data.party:
				if m.role == c.role and m.hero_id != hero.id:
					detail += "   ·   Reserves " + m.name
		var armor: String = c.starter_armor
		if c.get("armor_type") and c.armor_type != armor:
			armor += " → " + c.armor_type
		var line := "%s%s   ·   %s   ·   %s" % ["•  " if selected else "", c.title, c.role, armor]
		var compact: bool = hero.classes.size() > 3
		b.custom_minimum_size.y = 48. if compact else 70.
		b.text = line + "\n" + detail
		if not compact:
			b.text += "\n" + c.description
		b.accessibility_name = describe(c, selected) + ". " + detail + ". " + c.description
		b.tooltip_text = c.playstyle + "\n" + c.description + ("\nSignature · " + c.signature if not hero.available else "")
		b.add_theme_font_size_override("font_size", 15)
		b.add_theme_stylebox_override(
			"disabled",
			_plate(
				Color("193336") if selected else Color("171a22"),
				Color("69bc9c") if selected else Color("53636d")
			)
		)


# Prefer a reserve member who can fill a missing role immediately.
func recommend(data: Dictionary) -> String:
	for unlocked in [true, false]:
		for hero in data.roster:
			if hero.active or hero.available != unlocked:
				continue
			if data.party.size() < 3 and data.party.any(func(m): return m.role == hero.role):
				continue
			return hero.id
	return ""


func swap_label(hero: Dictionary, party: Array) -> String:
	for member in party:
		if member.role == hero.role:
			return "Replace " + member.name
	return "Join party"
