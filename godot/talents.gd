extends ScrollContainer

signal ordered(command: String)
signal show_camp(id: String)

var find_camp: Callable
var camp: Dictionary

const ICONS := preload("res://field_hud.gd").ICONS
const GOLD := Color("ffda8c")
const PAPER := Color("fff1d0")
const IVORY := Color("fff3c4")
const GREEN := Color("83efcc")
const BRONZE := Color("a77540")
const DARK := Color("120f0d")
const WARNING := Color("ffad88")
const FADED := Color("c4b9aa")
const TINT := [Color("87cbff"), Color("ffad73"), Color("9be0ab")]
const GROUNDS := [
	preload("res://gallery/vara.webp"),
	preload("res://gallery/rook.webp"),
	preload("res://gallery/oren.webp")
]
const GLYPHS := {
	"guard":"guard", "block":"bedrock", "heavy":"ward", "threat":"anchor",
	"cost":"moonwell", "veil":"barrier", "shielded":"oath", "freeze":"rime",
	"tempo":"gale", "cooldown":"song", "siphon":"leech", "wound":"slash",
	"rescue":"rally", "restore":"mend", "far":"chain", "close":"rush",
	"ambush":"roots", "bloom":"bloom", "spark":"spark", "cast":"tide",
	"stun":"interrupt", "control":"frost", "brace":"quake", "fury":"caldera"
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
var sigils: Array[Texture2D] = []
var guide := Label.new()
var totals := [0, 0, 0]
var options: Array[Button] = []
var progress := Label.new()
var description := Label.new()
var learn: Button
var refund: Button
var confirming := false
var advanced := false
var swap: Button
var active_tree := 0
var remembered := [0, 2, 4]
var tabs: Array[Button] = []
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
	for i in 36:
		options.append(_choice(paths, i, false))
	for tree_id in 3:
		var tab := _button(paths, _open_tree.bind(tree_id))
		tabs.append(tab)
		for slot in range(0, 10, 2):
			var left := options[_index(tree_id, slot)]
			var right := options[_index(tree_id, slot + 1)]
			left.focus_neighbor_right = left.get_path_to(right)
			right.focus_neighbor_left = right.get_path_to(left)
	for i in 2:
		forks.append(_choice(techniques, i, true))
	inspect.add_child(guide)
	_label(guide, 16)
	guide.add_theme_color_override("font_color", GOLD)
	guide.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	inspect.add_child(description)
	_label(description, 18)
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
	var tree := w if narrow else w - clampf(w * .35, 296., 332.)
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
	var end := clampf(size.y - 275., 460., 540.) if narrow else maxf(490., size.y)
	_box(paths, 0., 0., tree, end)
	var row := (end - 114.) / 7.
	for tree_id in 3:
		var tab := tabs[tree_id]
		_box(tab, band * tree_id + 3., 65., band - 6., 43.)
		for slot in 12:
			var index := _index(tree_id, slot)
			var tier := floori(slot / 2.) if slot < 10 else slot - 5
			var half := tree * .5
			var width := half - 36. if slot < 10 else tree - 16.
			var left := 6. if slot % 2 == 0 else half + 30.
			_box(options[index], left if slot < 10 else 8., 114. + row * tier, width, row - 2.)
	if advanced:
		end = 342. if narrow else 456.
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
	var detail_top := 86. if narrow else 185.
	_box(description, 24., detail_top, right - 48., 0.)
	var baseline := detail_top + description.get_combined_minimum_size().y + 8.
	_box(guide, 24., baseline, right - 48., 0.)
	var paired := narrow and not advanced and right >= 495.
	var min_height := baseline + (guide.get_combined_minimum_size().y if guide.visible else 0.) + (78. if paired else 132.)
	var height := maxf(min_height, size.y - start)
	if not narrow:
		height = maxf(height, end)
	_box(inspect, 0. if narrow else tree, start, right, height)
	if paired:
		var half := floorf(right * .5)
		_box(learn, 16., height - 70., half - 22., 46.)
		_box(refund, half + 6., height - 70., half - 22., 46.)
	else:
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


func _index(tree_id: int, slot: int) -> int:
	return tree_id * 2 + slot if slot < 2 else 6 + tree_id * 10 + slot - 2


func _tree(index: int) -> int:
	return floori(index / 2.) if index < 6 else floori((index - 6) / 10.)


func _open_tree(i: int) -> void:
	if advanced or data.is_empty():
		return
	scroll_vertical = 0
	_select(remembered[i])


func _pin(i: int) -> Vector2:
	var b := options[i]
	var slot := i - active_tree * 2 if i < 6 else (i - 6) % 10 + 2
	var mid := paths.size.x * .5
	var spread := paths.size.x * (.188 - .018 * floori(slot / 2.))
	var x := mid if slot >= 10 else mid + spread * (-1. if slot % 2 == 0 else 1.)
	return Vector2(roundf(x), floorf(b.get_rect().get_center().y))


func _branches() -> void:
	if data.is_empty() or advanced:
		return
	var w := paths.size.x
	var bounds := Rect2(3., 109., w - 6., paths.size.y - 111.)
	var image: Texture2D = GROUNDS[active_tree]
	var crop := image.get_size()
	var factor := minf(crop.x / bounds.size.x, crop.y / bounds.size.y)
	var extent := bounds.size * factor
	paths.draw_texture_rect_region(image, bounds, Rect2((crop - extent) * .5, extent))
	paths.draw_rect(bounds, Color("090a13c1"))
	paths.draw_rect(bounds, BRONZE, false, 1.)
	for slot in 12:
		var index := _index(active_tree, slot)
		var node: Dictionary = data.choices[index]
		var finish := _pin(index)
		for requirement in node.get("requires", []):
			var parent := int(requirement)
			var begin := _pin(parent)
			var direction := (finish - begin).normalized()
			var tint := GREEN if data.choices[parent].learned else GOLD if index == selected or selected == parent else FADED
			if _excluded(node) or _excluded(data.choices[parent]):
				tint = WARNING.darkened(.55)
			_line(paths, begin, finish, tint)
			var distance := (_edge(options[index]) * .5 + 4.) / maxf(absf(direction.x), absf(direction.y))
			var point := finish - direction * distance
			var stem := point - direction * 9.
			var wing := direction.orthogonal() * 6.
			paths.draw_colored_polygon([point, stem + wing, stem - wing], tint)
	for tier in range(1, 7):
		var y := _pin(_index(active_tree, tier * 2 if tier < 5 else tier + 5)).y
		var x := w * .5 if tier < 5 else w * .5 - 85.
		var color := GOLD if totals[active_tree] >= tier * 5 else FADED
		_caption(paths, "%d pts" % (tier * 5), Vector2(x, y - 9. if tier == 4 else y), 64., 16, color)
		if tier == 4:
			_caption(paths, "OR", Vector2(x, y + 10.), 56., 15, GOLD, true)


func _sigils() -> void:
	sigils.resize(data.choices.size())
	for tree_id in 3:
		var used := []
		for slot in 12:
			var i := _index(tree_id, slot)
			var kind: String = data.choices[i].get("kind", "")
			var glyph: String = GLYPHS.get(kind, kind)
			if i < 6:
				glyph = CORE[role][i] if i < 4 else SPECIALTY[career][i - 4]
			if not ICONS.has(glyph) or glyph in used:
				var keys := ICONS.keys()
				var start := (tree_id * 7 + slot * 3) % keys.size()
				for step in keys.size():
					var candidate: String = keys[(start + step) % keys.size()]
					if candidate not in used and candidate not in ["potion", "retreat", "bag"]:
						glyph = candidate
						break
			used.append(glyph)
			sigils[i] = ICONS[glyph]


func _art(i: int, compare: bool) -> Texture2D:
	return ICONS[SPECIALTY[career][i + 2]] if compare else sigils[i]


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


func _excluded(entry: Dictionary) -> bool:
	for index in entry.get("excludes", []):
		if data.choices[int(index)].learned and not entry.learned:
			return true
	return false


func _edge(b: Button) -> float:
	return minf(49., b.size.y - 21.)


func _node(b: Button, i: int, compare: bool) -> void:
	if data.is_empty() or advanced != compare:
		return
	var entry: Dictionary = data.techniques[i] if compare else data.choices[i]
	var ready: bool = entry.has("action")
	var chosen := selected == i
	var available: bool = entry.learned or ready
	var tint := GREEN if entry.learned else GOLD if ready else FADED
	var highlight := chosen or b.is_hovered() or b.has_focus()
	var center := Vector2(roundf(b.size.x * .5), 63.) if compare else _pin(i) - b.position
	var edge := 90. if compare else _edge(b)
	if not compare:
		var left := _pin(i).x < floorf(paths.size.x * .5)
		var width := center.x - edge * .5 - 27. if left else b.size.x - center.x - edge * .5 - 27.
		var x := center.x - edge * .5 - 19. - width * .5 if left else center.x + edge * .5 + 19. + width * .5
		var label := Rect2(x - width * .5, center.y - 19., width, 36.)
		var ink := GOLD if highlight else PAPER if available else Color("dbd6cb")
		b.draw_rect(label, Color("472911ec") if highlight else Color("0c0d13de"))
		if highlight:
			b.draw_rect(label, GOLD, false, 1.)
		_caption(b, entry.name, label.get_center(), width - 6., 18, ink)
	_tile(b, center, edge, _art(i, compare), GOLD if highlight else tint if available else BRONZE, chosen, not available and not highlight)
	var y := center.y + edge * .5
	if compare:
		_caption(b, entry.name, Vector2(center.x, y + 19.), b.size.x - 5., 19, GOLD if chosen else PAPER, true)
	else:
		if _excluded(entry):
			var diagonal := Vector2(1., -1.) * edge * .5
			_line(b, center - diagonal, center + diagonal, WARNING)
		elif ready:
			_jewel(b, center + Vector2(-edge * .5, -edge * .5), 6., GREEN)
		var badge_side := -1. if _pin(i).x < floorf(paths.size.x * .5) else 1.
		var badge := Rect2(center.x + badge_side * (edge * .5 - 2.) - 20., y - 14., 40., 21.)
		b.draw_rect(badge, DARK)
		b.draw_rect(badge, tint if available else BRONZE, false, 1.)
		_caption(b, "%d/%d" % [entry.rank, entry.max_rank], badge.get_center(), 39., 16, tint)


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
	_caption(inspect, "Reset talents?" if confirming else entry.name, title, width, 22, GOLD, true)
	var state := "Learned" if entry.learned else "Ready" if entry.has("action") else "Locked"
	var rank := "Rank %d" % int(data.get("technique_rank", 0)) if advanced else "Passive   ·   Rank %d/%d" % [entry.rank, entry.max_rank]
	if not advanced and selected == _index(_tree(selected), 11):
		rank = "Keystone"
	if not advanced and entry.has("action"):
		state = "Ready"
	if advanced and not data.get("technique_rank", 0):
		rank = "Unranked"
	if confirming:
		_caption(inspect, "%d gold available" % data.gold, title + Vector2(0., 24.), width, 15, GREEN)
	else:
		_caption(inspect, rank + "   ·   " + state, title + Vector2(0., 24.), width, 15, GREEN if entry.learned or entry.has("action") else FADED)
	var y := 80. if narrow else 178.
	_line(inspect, Vector2(24., y), Vector2(inspect.size.x - 24., y), BRONZE)
	_jewel(inspect, Vector2(x, y), 5., GOLD)


func _select(i: int) -> void:
	if not advanced:
		active_tree = _tree(i)
		remembered[active_tree] = i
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
	_select(_initial(data.techniques) if advanced else remembered[active_tree])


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
	if camp:
		show_camp.emit(camp.id)
		return
	if refund.disabled:
		return
	var send := confirming
	confirming = not confirming
	_paint()
	if send and data.get("reset"):
		ordered.emit(data.reset)


func refresh(hero: Dictionary) -> void:
	var path: String = hero.get("class_id", hero.get("trait", "cleave"))
	var key: String = hero.get("id", "") + "/" + path
	var update: Dictionary = hero.get("talents", {})
	var nearby: Dictionary = find_camp.call() if find_camp.is_valid() and not update.get("at_camp", false) else {}
	if key == current and update == data and camp == nearby:
		return
	camp = nearby
	if key != current or data.is_empty():
		selected = _initial(update.get("choices", []))
		active_tree = _tree(selected)
		remembered = [0, 2, 4]
		remembered[active_tree] = selected
		advanced = false
		scroll_vertical = 0
	role = hero.get("role", "Tank")
	if not CORE.has(role):
		role = "Tank"
	career = path if SPECIALTY.has(path) else "cleave"
	current = key
	data = update.duplicate(true)
	if not data.is_empty():
		_sigils()
		totals.fill(0)
		for i in data.choices.size():
			totals[_tree(i)] += int(data.choices[i].rank)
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
	if not advanced:
		active_tree = _tree(selected)
		for i in 3:
			var tab := tabs[i]
			var active := i == active_tree
			tab.text = "%s  (%d)" % [data.trees[i], totals[i]]
			tab.add_theme_color_override("font_color", GOLD if active else PAPER)
			tab.add_theme_stylebox_override("normal", _panel(Color("58331c") if active else Color("171518"), GOLD if active else BRONZE))
			for slot in 12:
				options[_index(i, slot)].visible = active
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
	_explain(entry)
	_commands(entry)
	_layout()
	_layout.call_deferred()


func _explain(entry: Dictionary) -> void:
	guide.visible = not advanced
	guide.add_theme_color_override("font_color", GOLD)
	if advanced:
		description.text = entry.get("reason", "No talent point needed.")
		if not narrow:
			description.text = entry.detail + "\n" + description.text
		return
	description.text = entry.detail
	if entry.learned and entry.get("next_detail"):
		description.text += "\nNext rank   " + entry.next_detail
	var branch := _tree(selected)
	var name: String = data.trees[branch]
	if not confirming and entry.get("warning") and entry.has("action"):
		guide.text = entry.warning
		guide.add_theme_color_override("font_color", WARNING)
		return
	if _excluded(entry):
		guide.text = entry.reason
		guide.add_theme_color_override("font_color", WARNING)
		return
	if entry.rank == entry.max_rank:
		guide.text = "Active in combat. No hotkey needed."
	elif not entry.get("action"):
		guide.text = entry.get("reason", "")
		if entry.get("required_points", 0) > totals[branch] and entry.get("requires") and not entry.requires.any(func(i): return data.choices[int(i)].learned):
			guide.text += " and %d points in %s." % [entry.required_points, name]
		if not data.available and data.next:
			guide.text += " Earn %d XP with this hero for another point." % (data.next - data.xp)
		elif not data.at_camp and not guide.text.contains("camp"):
			guide.text += " Train at camp."
	else:
		guide.text = "Applies automatically."
	if not data.spent and not data.available and data.next:
		guide.text += " Gain XP from quests and combat."
	elif data.available and not data.at_camp:
		guide.text += " Stand near a rest or recruitment site outside combat."
	elif totals[branch] < 30 and not guide.text.begins_with("Requires"):
		guide.text += " Next row at %d points in %s." % [(floori(totals[branch] / 5.) + 1) * 5, name]


func _commands(entry: Dictionary) -> void:
	learn.disabled = not entry.get("action") and not confirming
	learn.text = "Spend 1 point" if entry.has("action") else "Unavailable"
	if not advanced:
		if entry.rank == entry.max_rank:
			learn.text = "Fully trained"
		elif entry.has("action"):
			learn.text = "Train rank %d   ·   1 point" % (entry.rank + 1)
		elif not data.available:
			learn.text = "No points left"
		elif not data.at_camp:
			learn.text = "Return to camp"
	if advanced:
		learn.text = "Choose " + entry.name if not entry.learned else "Chosen"
	var primary := refund if confirming else learn
	var secondary := learn if confirming else refund
	primary.add_theme_stylebox_override("normal", _panel(Color("801e17"), GOLD))
	primary.add_theme_stylebox_override("hover", _panel(Color("a32d1e"), GOLD))
	secondary.add_theme_stylebox_override("normal", _panel(Color("301f16"), BRONZE))
	secondary.add_theme_stylebox_override("hover", _panel(Color("613622"), GOLD))
	var fee := int(data.get("reset_cost", 0))
	var balance := int(data.get("gold", 0))
	refund.disabled = camp.is_empty() and (not data.get("reset") or fee <= 0 or balance < fee or not data.has("next_reset_cost"))
	refund.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	refund.text = "Reset talents"
	if camp:
		refund.text = "Map   ·   " + camp.name
	elif confirming:
		learn.text = "Cancel"
		refund.text = "Pay %d gold to reset" % fee
		description.text = "Return all points and clear the technique for this build only?"
		guide.show()
		guide.text = "Next reset for this hero   ·   %d gold" % data.next_reset_cost
	elif fee > 0:
		refund.text = "Reset talents   ·   %d gold" % fee
		if data.get("at_camp") and data.get("spent") and balance < fee:
			refund.text = "Need %d gold   ·   Have %d" % [fee, balance]


func _progress() -> void:
	var rank := int(data.get("technique_rank", 0))
	var core := not advanced
	var goal := int(data.next if core else data.get("technique_next", 0))
	var points := "1 point" if data.available == 1 else "%d points" % data.available
	progress.text = "%s left   ·   %d/%d spent" % [points, data.spent, data.max_points]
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
	if not advanced:
		b.accessibility_name += " %d of %d" % [entry.rank, entry.max_rank]
	b.accessibility_description = entry.detail
	b.tooltip_text = "" if advanced or chosen else "%s   ·   %d/%d\n%s" % [entry.name, entry.rank, entry.max_rank, entry.detail]
	if b.tooltip_text:
		if entry.learned and entry.get("next_detail"):
			b.tooltip_text += "\nNext rank   " + entry.next_detail
		if entry.get("reason"):
			b.tooltip_text += "\n" + entry.reason
		if entry.get("warning"):
			b.tooltip_text += "\n" + entry.warning
	b.refresh_hint()
	b.queue_redraw()
