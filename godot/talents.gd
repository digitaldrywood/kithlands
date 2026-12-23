extends ScrollContainer

signal ordered(command: String)

const ICONS := preload("res://field_hud.gd").ICONS
const GOLD := Color("ffda8c")
const PAPER := Color("fff1d0")
const IVORY := Color("fff3c4")
const GREEN := Color("83efcc")
const BRONZE := Color("a77540")
const DARK := Color("120f0d")
const FADED := Color("c4b9aa")
const BRANCHES := {
	"Tank": ["Fortitude", "Retaliation"],
	"DPS": ["Finesse", "Assault"],
	"Healer": ["Restoration", "Focus"],
}
const CORE := {
	"Tank": ["guard", "bedrock", "slash", "interrupt"],
	"DPS": ["gale", "rush", "slash", "leech"],
	"Healer": ["mend", "rally", "moonwell", "tide"],
}
const SPECIALTY := {
	"oath": ["guard", "oath", "ward", "barrier"],
	"song": ["song", "interrupt", "rally", "moonwell"],
	"anchor": ["anchor", "quake", "chain", "ward"],
	"cleave": ["rush", "quake", "slash", "rally"],
	"flame": ["spark", "caldera", "caldera", "spark"],
	"spring": ["bloom", "gale", "tide", "bloom"],
	"ward": ["ward", "barrier", "guard", "quake"],
	"chain": ["chain", "roots", "anchor", "chain"],
	"barrier": ["barrier", "ward", "guard", "potion"],
	"frost": ["frost", "rime", "quake", "frost"],
	"bloom": ["roots", "bloom", "roots", "bloom"],
	"leech": ["moonwell", "leech", "mend", "leech"]
}
var current := ""
var selected := 0
var data: Dictionary
var role := "Tank"
var career := "cleave"
var specialty := "Mastery"
var options: Array[Button] = []
var progress := Label.new()
var description := Label.new()
var learn: Button
var refund: Button
var confirming := false
var advanced := false
var swap: Button
var paths := Control.new()
var techniques := Control.new()
var milestone := Label.new()
var xp := ProgressBar.new()
var forks: Array[Button] = []
var summary := Label.new()
var body := Control.new()
var inspect := Control.new()
var narrow := false
var heading_face: Font
var full_milestone := ""


func _ready() -> void:
	set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	horizontal_scroll_mode = ScrollContainer.SCROLL_MODE_DISABLED
	follow_focus = true
	add_child(body)
	body.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	body.resized.connect(_layout)
	resized.connect(_layout)
	for section in [paths, techniques, inspect]:
		body.add_child(section)
		section.mouse_filter = Control.MOUSE_FILTER_IGNORE
	paths.draw.connect(_branches)
	inspect.draw.connect(_details)
	for label in [progress, milestone, summary]:
		body.add_child(label)
		_label(label, 14)
	progress.add_theme_color_override("font_color", IVORY)
	progress.add_theme_constant_override("outline_size", 3)
	preload("res://folio.gd").heading(progress, true)
	heading_face = progress.get_theme_font("font")
	progress.add_theme_font_size_override("font_size", 17)
	summary.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	summary.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	body.add_child(xp)
	xp.show_percentage = false
	xp.mouse_filter = Control.MOUSE_FILTER_IGNORE
	xp.add_theme_stylebox_override("background", _panel(DARK, BRONZE))
	xp.add_theme_stylebox_override("fill", _panel(Color("279e97"), GREEN))
	swap = _button(body, _switch)
	for i in 6:
		options.append(_choice(paths, i, false))
	for i in 2:
		forks.append(_choice(techniques, i, true))
	inspect.add_child(description)
	_label(description, 16)
	description.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	description.add_theme_constant_override("line_spacing", 4)
	learn = _button(inspect, _learn)
	refund = _button(inspect, _refund)
	visibility_changed.connect(_close_prompt)


func _label(label: Label, px: int) -> void:
	label.mouse_filter = Control.MOUSE_FILTER_IGNORE
	label.add_theme_font_size_override("font_size", px)
	label.add_theme_color_override("font_color", PAPER)
	label.add_theme_color_override("font_outline_color", Color("080907"))
	label.add_theme_constant_override("outline_size", 3)


func _close_prompt() -> void:
	if confirming and not is_visible_in_tree():
		_select(selected)


func _choice(row: Control, index: int, compare: bool) -> Button:
	var b := preload("res://field_hint_button.gd").new()
	row.add_child(b)
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	for state in ["normal", "hover", "pressed", "focus", "hover_pressed"]:
		b.add_theme_stylebox_override(state, StyleBoxEmpty.new())
	b.pressed.connect(_select.bind(index))
	b.draw.connect(_node.bind(b, index, compare))
	if compare:
		var copy := VBoxContainer.new()
		copy.name = "Card"
		copy.mouse_filter = Control.MOUSE_FILTER_IGNORE
		b.add_child(copy)
		copy.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
		copy.offset_top = 142
		copy.offset_left = 9
		copy.offset_right = -9
		copy.add_theme_constant_override("separation", 7)
		var title := VBoxContainer.new()
		title.name = "Title"
		title.mouse_filter = Control.MOUSE_FILTER_IGNORE
		copy.add_child(title)
		for id in ["State", "Effect"]:
			var label := Label.new()
			label.name = id
			(title if id == "State" else copy).add_child(label)
			_label(label, 14 if id == "State" else 15)
			label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
			label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	return b


func _button(row: Control, callback: Callable) -> Button:
	var b := preload("res://field_hint_button.gd").new()
	row.add_child(b)
	b.add_theme_font_size_override("font_size", 16)
	b.add_theme_color_override("font_color", PAPER)
	b.add_theme_color_override("font_hover_color", Color.WHITE)
	b.add_theme_color_override("font_disabled_color", Color("a99d8c"))
	b.add_theme_stylebox_override("normal", _panel(Color("301f16"), BRONZE))
	b.add_theme_stylebox_override("hover", _panel(Color("613622"), GOLD))
	b.add_theme_stylebox_override("pressed", _panel(Color("38130e"), GOLD))
	b.add_theme_stylebox_override("disabled", _panel(Color("1f1b1a"), Color("5e4930")))
	b.add_theme_stylebox_override("focus", _panel(Color.TRANSPARENT, GOLD))
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.pressed.connect(callback)
	return b


func _panel(color: Color, border: Color) -> StyleBoxFlat:
	var p := StyleBoxFlat.new()
	p.bg_color = color
	p.border_color = border
	p.set_border_width_all(1)
	p.set_corner_radius_all(3)
	return p


func _box(item: Control, x: float, y: float, w: float, h: float) -> void:
	item.position = Vector2(x, y).round()
	item.size = Vector2(w, h).round()


func _layout() -> void:
	if not learn or body.size.x < 1. or data.is_empty():
		return
	var w := body.size.x
	narrow = size.x < 740.
	var tree := w if narrow else w - clampf(w * .367, 300., 348.)
	var toggle := minf(166., tree * .42)
	var space := tree - toggle - 36.
	var font_size := 12 if space < 200. else 15 if space < 240. else 18
	progress.add_theme_font_size_override("font_size", font_size)
	milestone.text = full_milestone
	milestone.add_theme_font_size_override("font_size", 12 if space < 235. else 14)
	if milestone.get_minimum_size().x > space:
		milestone.text = milestone.text.get_slice("  ·  ", 0)
		if milestone.get_minimum_size().x > space:
			milestone.text = milestone.text.replace("training ", "").replace("technique ", "")

	_box(progress, 13., 2., space, 25.)
	_box(milestone, 13., 27., space, 20.)
	_box(xp, 13., 52., space, 6.)
	_box(swap, tree - toggle - 12., 10., toggle, 44.)
	swap.add_theme_font_size_override("font_size", 14 if toggle < 154. else 16)
	_box(summary, 8., 68., tree - 16., 42.)
	var band := tree / 3.
	var end := 342. if narrow else 456.
	_box(paths, 0., 0., tree, end)
	for i in options.size():
		var y := (95. if i % 2 == 0 else 227.) if narrow else (111. if i % 2 == 0 else 284.)
		_box(options[i], floori(i / 2.) * band + 1., y, band - 2., 111. if narrow else 136.)
	if advanced:
		var top := maxf(114., summary.position.y + summary.size.y + 5.)
		for i in forks.size():
			var b := forks[i]
			_box(b, i * tree / 2. + 2., top, tree / 2. - 4., 250.)
			var card := b.get_node("Card") as Control
			end = maxf(end, top + card.offset_top + card.get_combined_minimum_size().y + 12.)
		_box(techniques, 0., 0., tree, end)
		for b in forks:
			b.size.y = end - top
	var right := w if narrow else w - tree
	var start := end + 6. if narrow else 0.
	var detail_top := 90. if narrow else 192.
	_box(description, 24., detail_top, right - 48., 0.)
	var min_height := detail_top + description.get_combined_minimum_size().y + 145.
	var height := maxf(min_height, size.y - start)
	if not narrow:
		height = maxf(height, end)
	_box(inspect, 0. if narrow else tree, start, right, height)
	_box(learn, 22., height - 124., right - 44., 46.)
	_box(refund, 22., height - 70., right - 44., 46.)
	body.custom_minimum_size.y = start + height
	paths.queue_redraw()
	inspect.queue_redraw()

func _line(c: Control, a: Vector2, b: Vector2, tint: Color) -> void:
	c.draw_line(a, b, DARK, 5., true)
	c.draw_line(a, b, tint.darkened(.44), 3., true)
	c.draw_line(a, b, tint, 1., true)


func _jewel(c: Control, center: Vector2, r: float, tint: Color) -> void:
	var points := PackedVector2Array([Vector2.UP, Vector2.RIGHT, Vector2.DOWN, Vector2.LEFT, Vector2.UP])
	for i in points.size():
		points[i] = center + points[i] * r
	c.draw_colored_polygon(points.slice(0, 4), tint.darkened(.38))
	c.draw_polyline(points, BRONZE, 2., true)
	c.draw_polyline(points.slice(3), GOLD, 1., true)
	c.draw_circle(center, r * .42, tint, true, -1, true)


func _caption(c: Control, text: String, center: Vector2, width: float, px: int, tint: Color, heading := false) -> void:
	var font := heading_face if heading else c.get_theme_default_font()
	while px > 11 and font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1., px).x > width:
		px -= 1
	var origin := (center + Vector2(-width / 2., (font.get_ascent(px) - font.get_descent(px)) / 2.)).round()
	c.draw_string_outline(font, origin, text, HORIZONTAL_ALIGNMENT_CENTER, width, px, 3, DARK)
	c.draw_string(font, origin, text, HORIZONTAL_ALIGNMENT_CENTER, width, px, tint)


func _branches() -> void:
	if data.is_empty() or advanced:
		return
	var w := paths.size.x / 3.
	var y := 78. if narrow else 84.
	for i in 3:
		var x := (i + .5) * w
		var name: String = specialty if i == 2 else BRANCHES[role][i]
		_caption(paths, name, Vector2(x, y), w - 12., 16 if narrow else 19, IVORY, true)
		var from := options[i * 2]
		var to := options[i * 2 + 1]
		var first: Dictionary = data.choices[i * 2]
		var second: Dictionary = data.choices[i * 2 + 1]
		var tint := GREEN if second.learned else GOLD if first.learned else BRONZE
		var top := from.position.y + (103. if narrow else 131.)
		var bottom := to.position.y - 3.
		_line(paths, Vector2(x, top), Vector2(x, bottom), tint)
		_jewel(paths, Vector2(x, (top + bottom) / 2.), 5. if narrow else 7., tint)
		if not narrow:
			_line(paths, Vector2(x - 33., y + 17.), Vector2(x + 33., y + 17.), BRONZE)
			_jewel(paths, Vector2(x, y + 17.), 4., GOLD)


func _art(i: int, compare: bool) -> Texture2D:
	var id: String = SPECIALTY[career][i + 2] if compare else (
		CORE[role][i] if i < 4 else SPECIALTY[career][i - 4]
	)
	return ICONS[id]


func _tile(c: Control, center: Vector2, edge: float, image: Texture2D, tint: Color, chosen: bool, muted: bool) -> void:
	var rect := Rect2(center - Vector2.ONE * edge * .5, Vector2.ONE * edge)
	if chosen:
		for i in range(12, 1, -1):
			c.draw_rect(rect.grow(i), Color("ffba39", .035 + (.12 if i < 5 else 0.)), false, 2.)
	c.draw_rect(rect.grow(5.), DARK)
	c.draw_rect(rect.grow(4.), tint, false, 1.5)
	c.draw_rect(rect.grow(2.), BRONZE.darkened(.35), false, 2.)
	c.draw_texture_rect(image, rect, false, Color("978d88") if muted else Color.WHITE)
	c.draw_rect(rect, tint.lightened(.23), false, 1.)
	for dx in [-1., 1.]:
		for dy in [-1., 1.]:
			var at := center + Vector2(dx, dy) * (edge * .5 + 2.)
			c.draw_polyline([at - Vector2(dx * 11., 0.), at, at - Vector2(0., dy * 11.)], tint, 2., true)
			_jewel(c, at, 4., tint)
	if chosen:
		_jewel(c, center + Vector2.UP * (edge * .5 + 3.), 6., Color("77f4eb"))


func _node(b: Button, i: int, compare: bool) -> void:
	if data.is_empty() or advanced != compare:
		return
	var entry: Dictionary = data.techniques[i] if compare else data.choices[i]
	var ready: bool = entry.has("action")
	var chosen := selected == i
	var available: bool = entry.learned or ready
	var tint := GREEN if entry.learned else GOLD if ready else FADED
	var highlight := chosen or b.is_hovered() or b.has_focus()
	var center := Vector2(roundf(b.size.x * .5), 63. if compare else 33. if narrow else 42.)
	var edge := 90. if compare else 50. if narrow else 68.
	_tile(b, center, edge, _art(i, compare), GOLD if highlight else tint if available else BRONZE, chosen, not available and not highlight)
	var y := center.y + edge * .5
	if not compare:
		var badge := Rect2(center.x + edge * .5 - 26., y - 13., 35., 20.)
		b.draw_rect(badge, DARK)
		b.draw_rect(badge, tint if available else BRONZE, false, 1.)
		_caption(b, "1/1" if entry.learned else "0/1", badge.get_center(), 31., 13, tint)
	_caption(b, entry.name, Vector2(center.x, y + 19.), b.size.x - 5., 19 if compare else 16, GOLD if chosen else PAPER, compare)
	if not compare:
		var state := "Learned" if entry.learned else "Ready" if ready else "Locked"
		_caption(b, state, Vector2(center.x, y + 39.), b.size.x, 14, tint)


func _details() -> void:
	if data.is_empty():
		return
	var rect := Rect2(Vector2(6., 6.), inspect.size - Vector2(12., 12.))
	inspect.draw_rect(rect, Color("100f10ed"))
	inspect.draw_rect(rect, BRONZE, false, 2.)
	inspect.draw_rect(rect.grow(-5.), Color("684626"), false, 1.)
	for corner in [rect.position, rect.end, Vector2(rect.end.x, rect.position.y), Vector2(rect.position.x, rect.end.y)]:
		_jewel(inspect, corner, 5., GOLD)
	var entry: Dictionary = data.techniques[selected] if advanced else data.choices[selected]
	var x := inspect.size.x * .5
	var icon := Vector2(56., 49.) if narrow else Vector2(x, 69.)
	_tile(inspect, icon, 48. if narrow else 78., _art(selected, advanced), GOLD, false, false)
	var title := Vector2(x + 36., 36.) if narrow else Vector2(x, 137.)
	var width := inspect.size.x - (126. if narrow else 40.)
	_caption(inspect, entry.name, title, width, 22, GOLD, true)
	var state := "Learned" if entry.learned else "Ready" if entry.has("action") else "Locked"
	var rank := "Rank %d" % int(data.get("technique_rank", 0)) if advanced else ("1/1" if entry.learned else "0/1")
	if advanced and not data.get("technique_rank", 0):
		rank = "Unranked"
	_caption(inspect, rank + "   ·   " + state, title + Vector2(0., 24.), width, 15, GREEN if entry.learned or entry.has("action") else FADED)
	var y := 80. if narrow else 178.
	_line(inspect, Vector2(24., y), Vector2(inspect.size.x - 24., y), BRONZE)
	_jewel(inspect, Vector2(x, y), 5., GOLD)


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
	var path: String = hero.get("class_id", hero.get("trait", "cleave"))
	var key: String = hero.get("id", "") + "/" + path
	var update: Dictionary = hero.get("talents", {})
	if key == current and update == data:
		return
	if key != current or data.is_empty():
		selected = _initial(update.get("choices", []))
		advanced = false
		scroll_vertical = 0
	role = hero.get("role", "Tank")
	if not CORE.has(role):
		role = "Tank"
	career = path if SPECIALTY.has(path) else "cleave"
	specialty = hero.get("title", "Mastery")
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
	full_milestone = milestone.text
	var entries: Array = special if advanced else data.choices
	var buttons := forks if advanced else options
	for i in buttons.size():
		_choice_state(buttons[i], entries[i], i == selected)
	var entry: Dictionary = entries[selected]
	_explain(entry, ready, special[trained].name if trained >= 0 else "")
	_commands(entry)
	_layout()
	_layout.call_deferred()


func _explain(entry: Dictionary, ready: bool, technique: String) -> void:
	description.text = entry.get(
		"reason", "No talent point needed." if advanced else "Costs 1 talent point."
	)
	if advanced and not narrow:
		description.text = entry.detail + "\n" + description.text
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
	var primary := refund if confirming else learn
	var secondary := learn if confirming else refund
	primary.add_theme_stylebox_override("normal", _panel(Color("801e17"), GOLD))
	primary.add_theme_stylebox_override("hover", _panel(Color("a32d1e"), GOLD))
	secondary.add_theme_stylebox_override("normal", _panel(Color("301f16"), BRONZE))
	secondary.add_theme_stylebox_override("hover", _panel(Color("613622"), GOLD))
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
	var state := "Learned" if entry.learned else ("Ready" if entry.has("action") else "Locked")
	if advanced:
		var preview := b.get_node("Card/Title/State") as Label
		preview.text = "Chosen" if entry.learned else ""
		if entry.get("preview"):
			var next := "Rank %d  ·  %s" % [data.technique_rank + 1, entry.preview]
			preview.text += ("    " if preview.text else "") + next
		preview.add_theme_color_override("font_color", GREEN if entry.learned else GOLD)
		var effect := b.get_node("Card/Effect") as Label
		effect.text = entry.detail
	b.accessibility_name = entry.name + " " + state
	b.accessibility_description = entry.detail
	b.tooltip_text = "" if advanced or chosen else entry.detail
	b.refresh_hint()
	b.queue_redraw()
