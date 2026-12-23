extends VBoxContainer

signal inspect_technique(index: int)

const HUD := preload("res://field_hud.gd")
const GUIDE := preload("res://power_guide.gd")
const GOLD := Color("f3ce87")
const LIGHT := Color("eee5d0")
const GREEN := Color("99e4bf")
const MUTED := Color("afc3d0")
var tabs := HBoxContainer.new()
var prompt := Label.new()
var scroll := ScrollContainer.new()
var path := VBoxContainer.new()
var entries: Array = []
var techniques: Array = []
var subject := ""
var track := 0
var expanded := -1
var open_card: Button
var bindings := {}
var training := 0


func _ready() -> void:
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	offset_left = 16
	offset_right = -16
	offset_top = 102
	offset_bottom = -12
	add_child(tabs)
	for title in ["By level", "Class tree", "Training", "Lessons"]:
		var tab := Button.new()
		tab.text = title
		tab.add_theme_font_size_override("font_size", 15)
		tab.custom_minimum_size.y = 40
		tab.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		tab.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
		tab.add_theme_stylebox_override("hover", _style(Color("29434b"), GOLD))
		tab.pressed.connect(_open.bind(tabs.get_child_count()))
		tabs.add_child(tab)
	add_child(prompt)
	prompt.add_theme_color_override("font_color", GOLD)
	prompt.add_theme_font_size_override("font_size", 15)
	prompt.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	add_child(scroll)
	scroll.horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	scroll.size_flags_vertical = Control.SIZE_EXPAND_FILL
	scroll.follow_focus = true
	scroll.add_child(path)
	path.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	path.add_theme_constant_override("separation", 0)


func _open(index: int) -> void:
	track = index
	expanded = -1
	scroll.scroll_vertical = 0
	_render()


func refresh(hero: Dictionary, skills: Array, keys: String) -> void:
	var talents: Dictionary = hero.get("talents", {})
	var updated: Array = talents.get("roadmap", [])
	var choices: Array = talents.get("techniques", [])
	var id: String = hero.get("id", "") + "/" + hero.get("trait", "")
	var hotkeys := {}
	for i in mini(skills.size(), keys.length()):
		if skills[i].get("learned", false):
			hotkeys[skills[i].name] = keys[i]
	var xp := int(talents.get("xp", 0))
	if id == subject and entries == updated and techniques == choices and bindings == hotkeys and training == xp:
		return
	var changed := id != subject
	subject = id
	entries = updated
	techniques = choices
	bindings = hotkeys
	training = xp
	if changed:
		_open(0)
	else:
		_render()


func _style(fill: Color, edge: Color) -> StyleBoxFlat:
	var plate := StyleBoxFlat.new()
	plate.bg_color = fill
	plate.border_color = edge
	plate.set_border_width_all(1)
	plate.set_corner_radius_all(5)
	return plate


func _render() -> void:
	open_card = null
	for row in path.get_children():
		path.remove_child(row)
		row.queue_free()
	for i in tabs.get_child_count():
		var button := tabs.get_child(i)
		button.add_theme_stylebox_override("normal", _style(Color("19444a"), GOLD) if i == track else _style(Color("182a38"), Color("40505a")))
		button.add_theme_color_override("font_color", GOLD if i == track else LIGHT)
	prompt.text = "Loading abilities…" if entries.is_empty() else "Tap an ability to inspect it."
	if entries.is_empty():
		return
	if track == 1:
		prompt.text = "Select a technique to see its effect and requirements."
	elif track == 2:
		prompt.text = "%d training XP   ·   Spend points in Talents" % training
	elif track == 3:
		prompt.text = "Class lessons   ·   Choose one at your homeland council"
	var next := -1
	for i in entries.size():
		var e: Dictionary = entries[i]
		if track == 1:
			if e.kind in ["basic", "apprentice", "signature"]:
				_row(e, i, e.get("next", false))
			continue
		var group := 3 if e.kind == "lesson" else 2 if e.kind in ["talent", "technique"] else 0
		if group != track:
			continue
		if e.get("next", false) or track == 2 and next < 0 and not e.learned:
			next = i
			if track == 0:
				prompt.text = "Next    " + e.name + "    ·    " + _gate(e)
		_row(e, i, next == i)
	if track == 1 and techniques.size() == 2:
		_fork()
	elif track == 0 and next < 0:
		prompt.text = "No further level unlocks in this party"


func _fork() -> void:
	var joint := Control.new()
	joint.custom_minimum_size.y = 14
	path.add_child(joint)
	joint.draw.connect(func():
		var line := Color("ad894e")
		var left := joint.size.x * .25
		var right := joint.size.x * .75
		joint.draw_line(Vector2(17, 0), Vector2(17, 5), line, 2.)
		joint.draw_line(Vector2(17, 5), Vector2(right, 5), line, 2.)
		for x in [left, right]:
			joint.draw_line(Vector2(x, 5), Vector2(x, 14), line, 2.)
	)
	var pair := HBoxContainer.new()
	path.add_child(pair)
	for i in techniques.size():
		var option: Dictionary = techniques[i]
		var button := Button.new()
		button.text = option.name
		button.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		button.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		button.custom_minimum_size.y = 46
		button.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
		button.add_theme_font_size_override("font_size", 15)
		button.add_theme_color_override("font_color", GREEN if option.learned else GOLD)
		button.add_theme_stylebox_override("normal", _style(Color("193536") if option.learned else Color("1a2935"), GREEN if option.learned else Color("ad894e")))
		button.tooltip_text = option.detail
		button.pressed.connect(inspect_technique.emit.bind(i))
		pair.add_child(button)


func _gate(e: Dictionary) -> String:
	var parts := PackedStringArray()
	if e.get("level", 0) > 0:
		parts.append("Lv %d" % e.level)
	if e.get("xp", 0) > 0:
		parts.append("%d XP" % e.xp)
	if e.get("party", 0) > 1:
		parts.append("%d heroes" % e.party)
	return "  ·  ".join(parts)


func _text(parent: Control, value: String, color: Color, points: int) -> Label:
	var label := Label.new()
	label.text = value
	label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	label.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	label.add_theme_font_size_override("font_size", points)
	label.add_theme_color_override("font_color", color)
	parent.add_child(label)
	return label


func _row(e: Dictionary, index: int, next: bool) -> void:
	var row := HBoxContainer.new()
	path.add_child(row)
	var tint := GREEN if e.learned else GOLD if next else MUTED
	var rail := Control.new()
	rail.custom_minimum_size.x = 36
	row.add_child(rail)
	var first := row.get_index() == 0
	rail.draw.connect(func():
		var center := Vector2(17, 33)
		var top := center if first else Vector2(17, 0)
		var bottom := center if row.get_index() == path.get_child_count() - 1 else Vector2(17, rail.size.y)
		rail.draw_line(top, bottom, Color("50636a"), 2.)
		rail.draw_circle(center, 8., tint)
		rail.draw_circle(center, 6., Color("11202a"))
		if e.learned or next:
			rail.draw_circle(center, 4., tint)
	)
	var gap := MarginContainer.new()
	gap.add_theme_constant_override("margin_bottom", 6)
	gap.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	row.add_child(gap)
	var card := Button.new()
	if index == expanded:
		open_card = card
	card.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	card.accessibility_name = e.name + " " + _gate(e)
	card.accessibility_description = e.detail
	card.add_theme_stylebox_override("normal", _style(Color("173338") if e.learned else Color("152533"), GOLD if next or expanded == index else Color("344957")))
	card.add_theme_stylebox_override("hover", _style(Color("213e49"), GOLD))
	gap.add_child(card)
	var body := HBoxContainer.new()
	body.mouse_filter = Control.MOUSE_FILTER_IGNORE
	body.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT, Control.PRESET_MODE_MINSIZE, 9)
	body.add_theme_constant_override("separation", 10)
	card.add_child(body)
	var icon := TextureRect.new()
	icon.mouse_filter = Control.MOUSE_FILTER_IGNORE
	icon.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	icon.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	icon.custom_minimum_size = Vector2(42, 42)
	icon.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	var fallback := {"passive": "roots", "duet": "chain", "link": "song", "technique": "oath", "lesson": "pearl_return"}
	var key: String = e.get("icon", fallback.get(e.kind, ""))
	icon.texture = HUD.ICONS.get(key, HUD.ART.get(key, HUD.ART.gem))
	body.add_child(icon)
	var text := VBoxContainer.new()
	text.mouse_filter = Control.MOUSE_FILTER_IGNORE
	text.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	text.add_theme_constant_override("separation", 1)
	body.add_child(text)
	var title := _text(text, e.name, LIGHT, 17)
	var gate := _gate(e)
	var status := "Learned" if e.learned else "Locked"
	if e.learned and e.kind in ["basic", "apprentice"] and entries.any(func(item): return item.get("replaces") == e.name and item.learned):
		status = "Upgraded"
	if e.kind == "talent":
		status = "Earned" if e.learned else "Locked"
	if e.kind == "lesson":
		status = "Chosen" if e.learned else "Class lesson"
	if e.kind in ["passive", "racial", "signature", "duet", "link", "rhythm"]:
		status = e.kind.capitalize() + "   ·   " + status
	var shortcut: String = bindings.get(e.name, "") if e.learned else ""
	if shortcut:
		status = ("Signature   ·   " if e.kind == "signature" else "Racial   ·   " if e.kind == "racial" else "") + "Key " + shortcut
	_text(text, (gate + "   ·   " if gate else "") + status, tint, 14)
	var detail := VBoxContainer.new()
	detail.mouse_filter = Control.MOUSE_FILTER_IGNORE
	text.add_child(detail)
	var lines := PackedStringArray()
	if e.get("replaces"):
		lines.append("Replaces " + e.replaces)
	if e.detail:
		lines.append(e.detail)
	if e.get("requirement"):
		lines.append(e.requirement)
	_text(detail, "\n".join(lines), LIGHT, 15)
	var stats := {"cost": 0, "cooldown": 0, "duration": 0}
	stats.merge(e, true)
	var costs := GUIDE.costs(stats)
	if costs:
		_text(detail, "   ·   ".join(costs), GOLD, 14)
	detail.visible = expanded == index
	var arrow := _text(body, "−" if detail.visible else "+", tint, 20)
	arrow.autowrap_mode = TextServer.AUTOWRAP_OFF
	arrow.size_flags_horizontal = Control.SIZE_SHRINK_END
	arrow.size_flags_vertical = Control.SIZE_SHRINK_BEGIN
	var resize := func(): card.custom_minimum_size.y = maxf(64., body.get_combined_minimum_size().y + 18.)
	body.minimum_size_changed.connect(resize)
	resize.call()
	card.pressed.connect(func():
		if not detail.visible and open_card:
			open_card.pressed.emit()
		open_card = null if detail.visible else card
		expanded = -1 if detail.visible else index
		detail.visible = not detail.visible
		arrow.text = "−" if detail.visible else "+"
		title.add_theme_color_override("font_color", GOLD if detail.visible else LIGHT)
		if detail.visible:
			scroll.ensure_control_visible.call_deferred(card)
	)
