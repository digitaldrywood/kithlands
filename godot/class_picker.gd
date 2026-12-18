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
var review := VBoxContainer.new()
var gear := RichTextLabel.new()
var actions := HBoxContainer.new()
var lineup: Array[Label] = []
var change := Button.new()
var cancel := Button.new()
var pending := ""
var proposal := {}
var joining := false
var hero_id := ""
var current: Dictionary = {}


static func describe(option: Dictionary, selected: bool) -> String:
	var label := "%s, %s, %s armor" % [option.title, option.role, option.starter_armor]
	if option.get("armor_type") and option.armor_type != option.starter_armor:
		label += ", up to " + option.armor_type
	return "%s%s. %s. %s" % [
		"Selected, " if selected else "", label, option.difficulty, option.playstyle
	]


static func suggested_class(hero: Dictionary, data: Dictionary) -> Dictionary:
	if not data.get("can_swap"):
		return {}
	var path: String = hero.get("open_class", "")
	if not path and hero.get("id") == data.get("recruit_pick"):
		path = data.get("recruit_class", "")
	if not path:
		return {}
	for option in hero.get("classes", []):
		if option.id == path:
			return option
	return {}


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
	stack.add_child(review)
	review.size_flags_vertical = Control.SIZE_EXPAND_FILL
	review.add_theme_constant_override("separation", 5)
	for i in 3:
		var row := Label.new()
		row.size_flags_vertical = Control.SIZE_EXPAND_FILL
		row.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		row.add_theme_font_size_override("font_size", 16)
		row.add_theme_stylebox_override("normal", _plate(Color("1b2835"), Color("36465a")))
		row.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
		lineup.append(row)
		review.add_child(row)
	gear.custom_minimum_size.y = 62
	gear.add_theme_font_size_override("normal_font_size", 15)
	gear.add_theme_color_override("default_color", Color("ffda99"))
	gear.add_theme_stylebox_override("normal", _plate(Color("302634"), Color("996b42")))
	gear.focus_mode = Control.FOCUS_ALL
	gear.hide()
	review.add_child(gear)
	stack.add_child(party)
	stack.add_child(actions)
	for b in [cancel, change]:
		actions.add_child(b)
		b.custom_minimum_size.y = 44
		b.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		_style(b)
	cancel.text = "Cancel"
	change.text = "Change class"
	change.add_theme_stylebox_override("normal", _plate(Color("164448"), Color("e4b773")))
	cancel.pressed.connect(cancel_review)
	change.pressed.connect(_confirm)
	_expand(false)
	hide()


func _expand(open: bool) -> void:
	_clear_review()
	body.visible = open
	toggle.text = "Done" if open else "Classes  ›"
	toggle.accessibility_name = "Close class choices" if open else "Choose a class"
	if open:
		scroll.scroll_vertical = 0
		refresh(current, data_cache)
		var suggestion := suggested_class(current, data_cache)
		if suggestion:
			var index: int = current.classes.find(suggestion)
			await get_tree().process_frame
			if body.visible and scroll.visible and index >= 0 and index < buttons.size() and suggestion == suggested_class(current, data_cache):
				scroll.ensure_control_visible(buttons[index])


func _clear_review() -> void:
	joining = false
	change.text = "Change class"
	pending = ""
	proposal = {}
	toggle.show()
	review.hide()
	actions.hide()
	scroll.show()


func cancel_review() -> bool:
	if pending.is_empty():
		return false
	if joining:
		_expand(false)
		return true
	var previous := pending
	_clear_review()
	refresh(current, data_cache)
	for i in current.classes.size():
		if current.classes[i].id == previous:
			buttons[i].grab_focus()
	return true


func _confirm() -> void:
	if pending.is_empty() or not data_cache.can_swap:
		return
	var command := ("join-class:" if joining else "class:") + hero_id + ":" + pending
	_expand(false)
	ordered.emit(command)


func _choose(index: int) -> void:
	if not current or index >= current.classes.size() or not data_cache.can_swap:
		return
	var option: Dictionary = current.classes[index]
	var plan: Dictionary = current.get("class_previews", {}).get(option.id, {})
	if plan.is_empty():
		ordered.emit("class:" + hero_id + ":" + option.id)
		return
	_review(option, plan)


func review_join(id: String) -> void:
	if id != hero_id or not data_cache.get("can_swap") or not current.get("join_preview"):
		return
	var option := suggested_class(current, data_cache)
	if not option:
		return
	_expand(true)
	joining = true
	change.text = "Change and join"
	_review(option, current.join_preview)


func _review(option: Dictionary, plan: Dictionary) -> void:
	pending = option.id
	proposal = plan
	legend.text = current.name + "   ·   " + option.title + "   ·   " + option.role
	var reserve := PackedStringArray()
	for member in data_cache.party:
		if member.hero_id not in plan.slots:
			reserve.append(member.name)
	party.text = "Party unchanged."
	if reserve:
		party.text = "To reserve   ·   " + ", ".join(reserve)
	elif joining or plan.slots.count("") < 3 - data_cache.party.size():
		party.text = "A reserve hero joins your party."
	gear.visible = plan.has("stow")
	if gear.visible:
		var items: Array = plan.stow.names
		var overflow := int(plan.stow.get("overflow", 0))
		var heading := "To company bag   ·   %d" % items.size()
		if overflow:
			heading += "   ·   %d over capacity" % overflow
		gear.text = heading + "\n" + "\n".join(items)
		gear.accessibility_name = gear.text
		gear.scroll_to_line(0)
	for i in 3:
		var id: String = plan.slots[i]
		var role: String = ["Tank", "DPS", "Healer"][i]
		var row := lineup[i]
		var label := "Open slot"
		for hero in data_cache.roster:
			if hero.id == id:
				label = hero.name
				if not hero.active:
					label += "   ·   Joins"
				if id == plan.leader:
					label += "   ·   Leader"
				break
		row.text = role + "     " + label
		row.tooltip_text = row.text
		var color := Color("a2ead2") if id == plan.leader else Color("f2e7cd")
		row.add_theme_color_override("font_color", Color("ffcb83") if id.is_empty() else color)
	toggle.hide()
	scroll.hide()
	review.show()
	actions.show()
	cancel.grab_focus()


func refresh(hero: Dictionary, data: Dictionary) -> void:
	if hero_id != hero.get("id", ""):
		_expand(false)
	hero_id = hero.get("id", "")
	current = hero
	data_cache = data
	visible = hero.has("classes") and not hero.classes.is_empty()
	if not visible or not body.visible:
		return
	if pending:
		if joining:
			if data.can_swap and hero.get("open_class") == pending and hero.get("join_preview") == proposal:
				return
			_expand(false)
			return
		if data.can_swap and hero.get("class_previews", {}).get(pending, {}) == proposal:
			return
		_clear_review()
	legend.text = (
		"Choose a class before starting the story."
		if not hero.available
		else "Choose a class for " + hero.name + "."
	)
	if hero.get("checkpoint"):
		legend.text = "Your story progress carries over when you change class."
	var suggestion := suggested_class(hero, data)
	if suggestion:
		legend.text = "%s fills the open %s slot." % [suggestion.title, suggestion.role]
	elif hero.available and not hero.get("active", false) and data.get("recruit_pick") == hero.id:
		legend.text = "To fill the %s slot, choose Done, then Join party." % hero.role
	if not data.can_swap:
		legend.text = "Return to camp or an inn to change class."
	var home: Array = data.get("roster", []).filter(func(h): return h.get("at_camp", false))
	var members: Array = data.party if home.is_empty() else home
	var names := PackedStringArray()
	for m in members:
		names.append(m.name + " (" + m.role + ")")
	party.text = ("Party    " if home.is_empty() else "At camp    ") + "   ·   ".join(names)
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
			detail = recruitment(c.role, members)
		elif not hero.get("active", false) and not hero.get("at_camp", false):
			detail = "Open " + c.role + " slot"
			for member in members:
				if member.role == c.role:
					detail = "Shares " + c.role + " with " + member.name
		elif hero.get("class_previews", {}).has(c.id):
			detail = "Review party changes  ›"
			for m in data.party:
				if m.role == c.role and m.hero_id != hero.id:
					detail = "Review   ·   " + m.name + " moves to reserve  ›"
		if suggestion and suggestion.id == c.id:
			detail = "Suggested   ·   Open " + c.role + " slot"
		var stow: Dictionary = hero.get("class_previews", {}).get(c.id, {}).get("stow", {})
		if stow:
			detail = "Review gear   ·   %d to company bag  ›" % stow.names.size()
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
		b.tooltip_text = c.playstyle + "\n" + c.description + ("\nSignature · " + c.signature if not hero.available or not hero.get("active", false) else "")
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
