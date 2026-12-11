extends Control

signal ordered(id: String)
var toggle := Button.new()
var body := PanelContainer.new()
var buttons: Array[Button] = []
var legend := Label.new()
var party := Label.new()
var data_cache: Dictionary = {}
var hero_id := ""
var current: Dictionary = {}


func _plate(color: Color, edge: Color) -> StyleBoxFlat:
	var plate := StyleBoxFlat.new()
	plate.bg_color = color
	plate.border_color = edge
	plate.set_border_width_all(1)
	plate.set_corner_radius_all(6)
	plate.set_content_margin_all(6)
	return plate


func _style(b: Button) -> void:
	b.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	b.focus_mode = Control.FOCUS_NONE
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
	for index in 3:
		var b := Button.new()
		buttons.append(b)
		stack.add_child(b)
		b.size_flags_vertical = Control.SIZE_EXPAND_FILL
		b.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		_style(b)
		b.pressed.connect(_choose.bind(index))
	stack.add_child(party)
	_expand(false)
	hide()


func _expand(open: bool) -> void:
	body.visible = open
	toggle.text = "Done" if open else "Classes  ›"
	if open:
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
	if not data.can_swap:
		legend.text = "Return to camp or an inn to change class."
	var names := PackedStringArray()
	for m in data.party:
		names.append(m.name + " (" + m.role + ")")
	party.text = "Party    " + "   ·   ".join(names)
	for i in buttons.size():
		var b := buttons[i]
		b.visible = i < hero.classes.size()
		if not b.visible:
			continue
		var c: Dictionary = hero.classes[i]
		var selected: bool = c.id == hero.class_id
		b.disabled = selected or not data.can_swap
		var detail: String = "Signature   ·   " + c.signature
		if hero.active and not selected:
			for m in data.party:
				if m.role == c.role and m.hero_id != hero.id:
					detail += "   ·   Reserves " + m.name
		var armor: String = "    ·    Up to " + c.armor_type if c.get("armor_type") else ""
		var line: String = ("•  " if selected else "") + c.title + "    ·    " + c.role + armor
		b.text = line + "\n" + detail + "\n" + c.description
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
