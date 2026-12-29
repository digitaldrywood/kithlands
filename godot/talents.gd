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
var murals: ImageTexture
var preview_art := false
const PALETTES := {
	"cleave": [0, 1, 4], "ward": [2, 0, 1], "anchor": [4, 2, 0],
	"oath": [0, 5, 2], "song": [5, 4, 0], "chain": [3, 0, 5],
	"flame": [1, 0, 5], "spring": [3, 4, 2], "barrier": [3, 1, 4],
	"frost": [2, 4, 5], "bloom": [3, 5, 4], "leech": [5, 1, 4]
}
const TREE_SIZE := 18
var dormant := ShaderMaterial.new()
const GLYPHS := {
	"restore": [0, 25, 50, 64],
	"rescue": [1, 26, 51, 65],
	"tempo": [2, 27, 52],
	"shielded": [3, 28, 53],
	"ambush": [4, 29, 54],
	"heavy": [5, 30, 55],
	"control": [6, 31, 56],
	"wound": [7, 32, 57],
	"threat": [8, 33, 58],
	"spark": [9, 34, 59],
	"far": [10, 35, 60],
	"guard": [11, 36, 61],
	"slash": [12, 37, 62],
	"brace": [13, 38, 63],
	"resolve": [14, 39],
	"cooldown": [15, 40],
	"veil": [16, 41],
	"cost": [17, 42],
	"close": [18, 43],
	"fury": [19, 44],
	"slayer": [20, 45],
	"block": [21, 46],
	"interrupt": [22, 47],
	"rush": [23, 48],
	"freeze": [24, 49],
	"bloom": [66, 71],
	"siphon": [67, 72],
	"cast": [68],
	"attack": [69],
	"stun": [70],
}
var portraits: Array[AtlasTexture] = []
var sigils: Array[Texture2D] = []
const SPECIALTY := {
	"oath": ["ward", "barrier"],
	"song": ["rally", "moonwell"],
	"anchor": ["chain", "ward"],
	"cleave": ["slash", "rally"],
	"flame": ["caldera", "spark"],
	"spring": ["tide", "bloom"],
	"ward": ["guard", "quake"],
	"chain": ["anchor", "chain"],
	"barrier": ["guard", "potion"],
	"frost": ["quake", "frost"],
	"bloom": ["roots", "bloom"],
	"leech": ["mend", "leech"]
}
var current := ""
var selected := 0
var data: Dictionary
var career := "cleave"
var guide := Label.new()
var totals := [0, 0, 0]
var options: Array[Button] = []
var progress := Label.new()
var description := Label.new()
var learn: Button
var refund: Button
var stance_button: Button
var stance_note := Label.new()
var review_button: Button
var review: VBoxContainer
const DECISIONS := {
	"rebuild": ["Try a free rebuild", "Start trial", "Your current build stays saved. Spend your new points at camp or restore the original build later."],
	"restore": ["Review original build", "Restore build", "Your trial build stays saved. You can return to it once."],
	"resume": ["Review trial build", "Keep trial", "This is your final choice. Returning to the trial permanently removes the original build."],
}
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
var touch_selection := false
var pinned_choice := false
var heading_face: Font
var full_milestone := ""


func _ready() -> void:
	visibility_changed.connect(func():
		if preview_art and is_visible_in_tree():
			_request_art()
	)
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
	dormant.shader = Shader.new()
	dormant.shader.code = """
shader_type canvas_item;
void fragment() {
	float light = dot(COLOR.rgb, vec3(.3, .59, .11));
	COLOR.rgb = vec3(.91, .95, 1.) * light;
}
"""
	for i in TREE_SIZE * 3:
		options.append(_choice(paths, i, false))
	for tree_id in 3:
		tabs.append(_button(paths, _open_tree.bind(tree_id)))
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
	review_button = _button(inspect, func(): ordered.emit(data.conversion.open))
	review_button.add_theme_color_override("font_color", GREEN)
	review_button.hide()
	inspect.add_child(stance_note)
	_label(stance_note, 15)
	stance_note.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	stance_note.add_theme_color_override("font_color", GREEN)
	stance_note.hide()
	stance_button = _button(inspect, _change_stance)
	stance_button.hide()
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
	if compare:
		b.pressed.connect(_select.bind(index))
	else:
		b.gui_input.connect(_pointing_device)
		b.mouse_entered.connect(_preview.bind(index, true))
		b.focus_entered.connect(_preview.bind(index))
		b.pressed.connect(_activate.bind(index))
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


func _text_height(label: Label) -> float:
	var lines := label.get_line_count()
	var gap := label.get_theme_constant("line_spacing")
	return maxf(label.get_minimum_size().y, lines * label.get_line_height() + maxi(0, lines - 1) * gap)


func _layout() -> void:
	if not body.visible or not learn or body.size.x < 1. or data.is_empty():
		return
	var w := body.size.x
	narrow = size.x < 740.
	var tree := w if narrow else minf(528., w - 300.)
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
	_box(milestone, 13., 23., space, 18.)
	_box(xp, 13., 42., space, 3.)
	_box(swap, tree - toggle - 10., 2., toggle, 41.)
	swap.add_theme_font_size_override("font_size", 14 if toggle < 154. else 16)
	_box(summary, 8., 68., tree - 16., 42.)
	var band := tree / 3.
	var end := clampf(size.y - 275., 460., 540.) if narrow else maxf(490., size.y)
	_box(paths, 0., 0., tree, end)
	var row := (end - 104.) / 7.
	var stride := (tree - 48.) / 4.
	for tree_id in 3:
		var tab := tabs[tree_id]
		_box(tab, band * tree_id + 2., end - 50., band - 4., 46.)
		var rows := {}
		for slot in TREE_SIZE:
			var index := _index(tree_id, slot)
			var cell: Dictionary = data.choices[index]
			if not rows.has(cell.tier):
				rows[cell.tier] = []
			rows[cell.tier].append(options[index])
			var edge := minf(row - 2., stride - 3.)
			_box(options[index], 24. + (cell.column + .5) * stride - edge * .5, 48. + (cell.tier + .5) * row - edge * .5, edge, edge)
		for peers in rows.values():
			peers.sort_custom(func(a, b): return a.position.x < b.position.x)
			for j in range(1, peers.size()):
				var a: Button = peers[j - 1]
				var b: Button = peers[j]
				a.focus_neighbor_right = a.get_path_to(b)
				b.focus_neighbor_left = b.get_path_to(a)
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
	var detail_top := 86. if narrow or stance_note.visible else 185.
	_box(description, 24., detail_top, right - 48., 0.)
	var baseline := detail_top + _text_height(description) + 8.
	_box(guide, 24., baseline, right - 48., 0.)
	var paired := narrow and not advanced and right >= 495.
	var min_height := baseline + (_text_height(guide) if guide.visible else 0.) + (78. if paired else 132.)
	var extra := 54. if review_button.visible else 0.
	var stance_height := 0.
	if stance_note.visible:
		_box(stance_note, 24., 0., right - 48., 0.)
		stance_height = _text_height(stance_note) + (66. if stance_button.visible else 12.)
	var height := maxf(min_height + extra + stance_height, size.y - start)
	if not narrow:
		height = maxf(height, end)
	_box(inspect, 0. if narrow else tree, start, right, height)
	if review_button.visible:
		_box(review_button, 22., height - 70., right - 44., 46.)
	var bottom := height - extra
	if stance_button.visible:
		_box(stance_button, 22., bottom - 70., right - 44., 46.)
	if stance_note.visible:
		bottom -= stance_height
		stance_note.position.y = bottom - 14.
	if paired:
		var half := floorf(right * .5)
		_box(learn, 16., bottom - 70., half - 22., 46.)
		_box(refund, half + 6., bottom - 70., half - 22., 46.)
	else:
		_box(learn, 22., bottom - 124., right - 44., 46.)
		_box(refund, 22., bottom - 70., right - 44., 46.)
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
	if slot >= 12:
		return 36 + tree_id * 6 + slot - 12
	return tree_id * 2 + slot if slot < 2 else 6 + tree_id * 10 + slot - 2


func _tree(index: int) -> int:
	if index >= 36:
		return floori((index - 36) / 6.)
	return floori(index / 2.) if index < 6 else floori((index - 6) / 10.)


func _open_tree(i: int) -> void:
	if advanced or data.is_empty():
		return
	scroll_vertical = 0
	_select(remembered[i])


func _pin(i: int) -> Vector2:
	return options[i].get_rect().get_center().round()


func _branches() -> void:
	if data.is_empty() or advanced:
		return
	var bounds := Rect2(4., 48., paths.size.x - 8., paths.size.y - 104.)
	var mural: int = PALETTES[career][active_tree]
	var origin := Vector2(mural % 3, floori(mural / 3.)) * 512.
	var scale_factor := murals.get_width() / 1536.
	paths.draw_texture_rect_region(murals, bounds, Rect2((origin + Vector2.ONE * 3.) * scale_factor, Vector2.ONE * 506. * scale_factor))
	paths.draw_rect(bounds, Color("120c185e"))
	paths.draw_rect(bounds, Color("15100d"), false, 6.)
	paths.draw_rect(bounds.grow(2.), BRONZE, false, 1.)
	for slot in TREE_SIZE:
		var index := _index(active_tree, slot)
		var node: Dictionary = data.choices[index]
		for requirement in node.get("requires", []):
			var parent := int(requirement)
			var from := _pin(parent)
			var to := _pin(index)
			var source: Dictionary = data.choices[parent]
			var met: bool = source.rank >= node.get("required_rank", 1)
			var tint := Color("ffca47") if met else Color("999592")
			if _excluded(node) or _excluded(source):
				tint = Color("683c37")
			elif selected == index or selected == parent:
				tint = GOLD if met else Color("e7e5df")
			var direction := (to - from).normalized()
			var distance := (_edge(options[index]) * .5 + 4.) / maxf(absf(direction.x), absf(direction.y))
			var start := from + direction * distance
			var point := to - direction * distance
			var stem := point - direction * 10.
			var wing := direction.orthogonal() * 7.
			paths.draw_line(start, stem, DARK, 9., true)
			paths.draw_line(start, stem, tint.darkened(.36), 6., true)
			paths.draw_line(start, stem, tint, 3., true)
			paths.draw_colored_polygon([point + direction * 2., stem + wing * 1.38, stem - wing * 1.38], DARK)
			paths.draw_colored_polygon([point, stem + wing, stem - wing], tint)


func _art(i: int, compare: bool) -> Texture2D:
	if compare:
		return ICONS[SPECIALTY[career][i]]
	return sigils[i]


func _art_ready(_id: String, success: bool) -> void:
	if not success or not preview_art:
		return
	_load_art(false)
	if not data.is_empty():
		_illustrate()
		paths.queue_redraw()
		inspect.queue_redraw()
		for button in options:
			button.queue_redraw()


func _request_art() -> void:
	var packs = get_tree().get_first_node_in_group("hero_packs")
	var pending: bool = packs != null and not packs.ensure("talent_art", _art_ready)
	if portraits.is_empty() or pending != preview_art:
		_load_art(pending)


func _load_art(preview: bool) -> void:
	preview_art = preview
	var suffix := ".preview" if preview else ""
	murals = preload("res://field_panels.gd").artwork("res://gallery/talents.webp" + suffix)
	var art := preload("res://field_panels.gd").artwork("res://gallery/talent_icons.webp" + suffix)
	var scale_factor := art.get_width() / 560.
	portraits.clear()
	for i in 75:
		var portrait := AtlasTexture.new()
		portrait.atlas = art
		portrait.region = Rect2(Vector2((i % 5) * 112 + 3, floori(i / 5.) * 112 + 3) * scale_factor, Vector2.ONE * 106. * scale_factor)
		portrait.filter_clip = true
		portraits.append(portrait)


func _illustrate() -> void:
	if portraits.is_empty():
		_request_art()
	sigils.resize(data.choices.size())
	for tree_id in 3:
		var used := {}
		for slot in TREE_SIZE:
			var i := _index(tree_id, slot)
			var kind: String = data.choices[i].get("kind", "")
			if kind == "opening":
				kind = "ambush"
			var options_for_effect: Array = GLYPHS.get(kind, [73, 74])
			var count: int = used.get(kind, 0)
			sigils[i] = portraits[options_for_effect[count % options_for_effect.size()]]
			used[kind] = count + 1


func _tile(c: Control, center: Vector2, edge: float, image: Texture2D, tint: Color, chosen: bool, muted: bool) -> void:
	var rect := Rect2(center - Vector2.ONE * edge * .5, Vector2.ONE * edge)
	if chosen:
		for i in range(12, 1, -1):
			c.draw_rect(rect.grow(i), Color("ffba39", .035 + (.12 if i < 5 else 0.)), false, 2.)
	c.draw_rect(rect.grow(5.), DARK)
	c.draw_rect(rect.grow(4.), tint, false, 1.5)
	c.draw_rect(rect.grow(2.), BRONZE.darkened(.35), false, 2.)
	c.draw_texture_rect(image, rect, false, Color("aaa39b") if muted else Color.WHITE)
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
	return minf(55., b.size.y - 19.)


func _node(b: Button, i: int, compare: bool) -> void:
	if data.is_empty() or advanced != compare:
		return
	var entry: Dictionary = data.techniques[i] if compare else data.choices[i]
	var chosen := selected == i
	if compare:
		var center := Vector2(roundf(b.size.x * .5), 63.)
		_tile(b, center, 90., _art(i, true), GOLD if chosen else BRONZE, chosen, not entry.learned and not entry.has("action"))
		_caption(b, entry.name, center + Vector2(0., 64.), b.size.x - 5., 19, GOLD if chosen else PAPER, true)
		return
	var edge := _edge(b)
	var center := _pin(i) - b.position
	var face := Rect2(center - Vector2.ONE * edge * .5, Vector2.ONE * edge)
	var ready := entry.has("action")
	var maxed: bool = entry.rank == entry.max_rank
	var tint := Color("ffdc64") if maxed else Color("66ff7f") if ready or entry.learned else Color("888483")
	if chosen:
		for ring in range(10, 4, -1):
			b.draw_rect(face.grow(ring), Color("ffe39642"), false, 2.)
	b.draw_style_box(_panel(Color("080707"), GOLD if chosen else Color("161313")), face.grow(5.))
	b.draw_rect(face.grow(3.), tint.darkened(.55), false, 3.)
	b.draw_rect(face.grow(2.), tint, false, 1.5)
	b.draw_texture_rect(_art(i, false), face, false, Color.WHITE if ready or entry.learned else Color("b8b8b8"))
	if _excluded(entry):
		_line(b, face.position, face.end, WARNING)
		_line(b, Vector2(face.end.x, face.position.y), Vector2(face.position.x, face.end.y), WARNING)
	elif ready or entry.learned or chosen:
		var badge := Rect2(face.end - Vector2(15., 12.), Vector2(36., 21.))
		b.draw_style_box(_panel(Color("080906"), tint.darkened(.48)), badge)
		_caption(b, "%d/%d" % [entry.rank, entry.max_rank], badge.get_center(), 34., 16, tint)


func _pointing_device(event: InputEvent) -> void:
	if event is InputEventScreenTouch and event.pressed:
		touch_selection = true
	elif event is InputEventMouseButton and event.pressed:
		touch_selection = event.device == InputEvent.DEVICE_ID_EMULATION
	elif event is InputEventKey:
		touch_selection = false


func _preview(i: int, hover := false) -> void:
	if hover and pinned_choice:
		return
	if not confirming and not advanced and not data.is_empty() and not narrow and selected != i and _tree(i) == active_tree:
		_select(i)


func _activate(i: int) -> void:
	if confirming:
		return
	_select(i)
	pinned_choice = data.choices[i].has("action") and (data.spent == 0 or not data.choices[i].get("warning", "").is_empty())
	if not narrow and not touch_selection and not pinned_choice:
		_learn()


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
	var compact := narrow or stance_note.visible
	var icon := Vector2(56., 49.) if compact else Vector2(x, 69.)
	_tile(inspect, icon, 48. if compact else 78., _art(selected, advanced), GOLD, false, false)
	var title := Vector2(x + 36., 36.) if compact else Vector2(x, 137.)
	var width := inspect.size.x - (126. if compact else 40.)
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
	var y := 80. if compact else 178.
	_line(inspect, Vector2(24., y), Vector2(inspect.size.x - 24., y), BRONZE)
	_jewel(inspect, Vector2(x, y), 5., GOLD)


func _select(i: int) -> void:
	pinned_choice = false
	if not advanced:
		active_tree = _tree(i)
		remembered[active_tree] = i
	selected = i
	confirming = false
	_paint()


func inspect_technique(index: int) -> void:
	if index >= 0 and index < _specialties(data).size():
		advanced = true
		scroll_vertical = 0
		_select(index)


func _switch() -> void:
	advanced = not advanced
	scroll_vertical = 0
	_select(_initial(data.techniques) if advanced else remembered[active_tree])


func _initial(entries: Array) -> int:
	var ready := entries.find_custom(func(e: Dictionary): return e.has("action") and not e.get("requirement"))
	if ready < 0:
		ready = entries.find_custom(func(e: Dictionary): return e.has("action"))
	if ready >= 0:
		return ready
	var learned := entries.find_custom(func(e: Dictionary): return e.learned)
	if learned >= 0:
		return learned
	return maxi(0, entries.find_custom(func(e: Dictionary): return e.get("tier") == 0 and not e.get("requirement")))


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
	var nearby: Dictionary = find_camp.call() if find_camp.is_valid() and not update.get("at_camp", false) and not update.get("training_hint") else {}
	if key == current and update == data and camp == nearby:
		return
	camp = nearby
	pinned_choice = false
	if key != current or data.is_empty():
		selected = _initial(update.get("choices", []))
		active_tree = _tree(selected)
		remembered = [0, 2, 4]
		remembered[active_tree] = selected
		advanced = false
		scroll_vertical = 0
	career = path if SPECIALTY.has(path) else "cleave"
	current = key
	data = update.duplicate(true)
	if not data.is_empty():
		_illustrate()
		totals.fill(0)
		for i in data.choices.size():
			totals[_tree(i)] += int(data.choices[i].rank)
	confirming = false
	visible = not data.is_empty()
	if review:
		remove_child(review)
		review.queue_free()
		review = null
		scroll_vertical = 0
	body.show()
	var offer: Dictionary = data.get("conversion", {})
	if DECISIONS.has(offer.get("mode")) and offer.get("confirm") and offer.get("cancel") and offer.get("before") and offer.get("after"):
		body.hide()
		_review(offer, hero.get("name", hero.get("id", "").capitalize()))
		return
	_paint()


func _paint() -> void:
	if data.is_empty():
		hide()
		return
	var special := _specialties(data)
	advanced = advanced and not special.is_empty()
	swap.visible = not special.is_empty()
	paths.visible = not advanced
	if not advanced:
		active_tree = _tree(selected)
		for i in 3:
			var tab := tabs[i]
			var active := i == active_tree
			tab.text = "%s  (%d)" % [data.trees[i], totals[i]]
			tab.tooltip_text = "%s\n%s\n%s" % [data.trees[i], data.choices[_index(i, 0)].detail, data.choices[_index(i, 1)].detail]
			tab.add_theme_color_override("font_color", GOLD if active else PAPER)
			tab.add_theme_stylebox_override("normal", _panel(Color("50371e") if active else Color("191511"), GOLD if active else BRONZE))
			tab.add_theme_font_size_override("font_size", 16 if size.x > 485. else 13)
			for slot in TREE_SIZE:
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
	if entry.get("rank_values"):
		var ranks := PackedStringArray(entry.rank_values)
		if entry.rank > 0:
			ranks[int(entry.rank) - 1] = "[" + ranks[int(entry.rank) - 1] + "]"
		description.text += "\nRanks   " + "  ›  ".join(ranks)
	elif entry.learned and entry.get("next_detail"):
		description.text += "\nNext rank   " + entry.next_detail
	if entry.get("combined"):
		description.text += "\nCombined bonus   " + entry.combined
	if entry.get("requirement"):
		description.text += "\n" + entry.requirement
	var branch := _tree(selected)
	var name: String = data.trees[branch]
	if not confirming and entry.get("warning") and entry.has("action"):
		guide.text = entry.warning + " Use Train to confirm."
		guide.add_theme_color_override("font_color", WARNING)
		return
	if _excluded(entry):
		guide.text = entry.reason
		guide.add_theme_color_override("font_color", WARNING)
		return
	if entry.rank < entry.max_rank and not entry.get("action"):
		var reason: String = entry.get("reason", "").trim_suffix(".")
		if entry.get("required_points", 0) > totals[branch] and entry.get("requires") and not entry.requires.any(func(i): return data.choices[int(i)].rank >= entry.get("required_rank", 1)):
			reason += " and %d points in %s" % [entry.required_points, name]
		guide.text = reason + "." if reason else ""
		if not data.available and data.next:
			guide.text += " Earn %d XP with this hero for another point." % (data.next - data.xp)
			if not data.spent:
				guide.text += " Gain XP from quests and combat."
		elif not data.at_camp:
			if reason.contains("camp"):
				guide.text = ""
			guide.text = (guide.text + " " + data.get("training_hint", "Train at a rest or recruitment site outside combat.")).strip_edges()
		return
	if not data.spent and data.available and entry.has("action"):
		guide.text = "Compare the three trees. Select a top icon, then Train to spend your first point. Resets cost gold."
		return
	guide.text = "Fully trained." if entry.rank == entry.max_rank else "Use Train to spend a point." if narrow or touch_selection else "Click the icon to spend a point."
	if totals[branch] < 30:
		guide.text += " Next row at %d points in %s." % [(floori(totals[branch] / 5.) + 1) * 5, name]


func _change_stance() -> void:
	if stance_button.is_visible_in_tree() and not stance_button.disabled:
		ordered.emit(data.stance.switch)


func _commands(entry: Dictionary) -> void:
	var stance: Dictionary = data.get("stance", {})
	stance_button.visible = not confirming and not stance.is_empty()
	var lesson: Dictionary = data.get("drill", {})
	stance_note.visible = stance_button.visible or (not confirming and not lesson.is_empty())
	if stance_button.visible:
		var active: String = stance.name if stance.chosen else stance.original
		var alternate: String = stance.original if stance.chosen else stance.name
		var state := "Selected" if not stance.chosen else ("Active" if stance.get("active") else "Waiting for a full party")
		var effect: String = stance.effect if stance.chosen else stance.name + "   ·   " + stance.effect
		stance_note.text = "%s   ·   %s\n%s" % [active, state, effect]
		stance_button.disabled = not stance.has("switch")
		stance_button.text = "Change at camp" if stance_button.disabled else "Use " + alternate
	elif stance_note.visible:
		stance_note.text = "%s   ·   Level %d\n%s\n%s" % [lesson.name, lesson.level, lesson.effect, lesson.guide]
	var offer: Dictionary = data.get("conversion", {})
	review_button.visible = not confirming and DECISIONS.has(offer.get("mode")) and offer.has("open")
	if review_button.visible:
		review_button.text = DECISIONS[offer.mode][0]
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
			learn.text = "Preview only" if data.get("training_hint") else "Return to camp"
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
			reward = "rank %d" % (rank + 1)
		milestone.text = "%d XP to %s  ·  %d/%d" % [goal - data.xp, reward, data.xp, goal]
		xp.max_value = goal
		xp.value = data.xp
	else:
		var earned := "All %d points earned" % data.max_points if core else "Max technique rank"
		milestone.text = "%s  ·  %d training XP" % [earned, data.xp]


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
	b.tooltip_text = ""
	b.material = dormant if not advanced and not entry.learned and not entry.has("action") and not _excluded(entry) and not chosen else null
	b.refresh_hint()
	b.queue_redraw()


func _note(row: Control, text: String, px: int, tint: Color, centered := true) -> void:
	var label := Label.new()
	row.add_child(label)
	_label(label, px)
	label.text = text
	label.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	label.add_theme_color_override("font_color", tint)
	if centered:
		label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	if px >= 20:
		label.add_theme_font_override("font", heading_face)


func _specialties(book: Dictionary) -> Array:
	return book.techniques if book.get("techniques") else []


func _build_card(row: Control, title: String, book: Dictionary, tint: Color) -> void:
	var card := PanelContainer.new()
	card.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	row.add_child(card)
	var frame := _panel(Color("151313ef"), tint)
	frame.set_content_margin_all(8)
	card.add_theme_stylebox_override("panel", frame)
	var stack := VBoxContainer.new()
	card.add_child(stack)
	_note(stack, title, 16, tint)
	_note(stack, "%d points" % (book.spent + book.available), 21, IVORY)
	_note(stack, "%d spent  ·  %d left" % [book.spent, book.available], 15, PAPER)
	var chosen := "No technique"
	for technique in _specialties(book):
		if technique.learned:
			chosen = "%s  ·  Rank %d" % [technique.name, book.technique_rank]
	_note(stack, chosen, 15, tint)


func _change_row(title: String, effect: String, tint: Color, art: Texture2D) -> void:
	var row := HBoxContainer.new()
	review.add_child(row)
	row.add_theme_constant_override("separation", 12)
	var icon := TextureRect.new()
	icon.texture = art
	icon.custom_minimum_size = Vector2(42., 42.)
	icon.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	icon.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_CENTERED
	row.add_child(icon)
	var stack := VBoxContainer.new()
	stack.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	row.add_child(stack)
	_note(stack, title, 16, tint, false)
	_note(stack, effect, 15, PAPER, false)


func _review(offer: Dictionary, hero_name: String) -> void:
	var decision: Array = DECISIONS[offer.mode]
	review = VBoxContainer.new()
	review.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	review.add_theme_constant_override("separation", 10)
	add_child(review)
	_note(review, "%s   ·   %s" % [hero_name, decision[0]], 22, GOLD)
	var cards := HBoxContainer.new()
	cards.add_theme_constant_override("separation", 10)
	review.add_child(cards)
	_build_card(cards, "Current build", offer.before, GOLD)
	_build_card(cards, "Original build" if offer.mode == "restore" else "Trial build", offer.after, GREEN)
	_note(review, decision[2], 17, WARNING if offer.mode == "resume" else PAPER)
	_note(review, "Free change   ·   Paid resets still cost %d gold, then %d gold." % [data.reset_cost, data.next_reset_cost], 15, GOLD)
	var buttons := HBoxContainer.new()
	buttons.add_theme_constant_override("separation", 10)
	review.add_child(buttons)
	for key in ["cancel", "confirm"]:
		var button := _button(buttons, ordered.emit.bind(offer[key]))
		button.name = key.capitalize()
		button.text = "Cancel" if key == "cancel" else decision[1]
		button.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		button.custom_minimum_size.y = 46
		if key == "confirm":
			button.add_theme_stylebox_override("normal", _panel(Color("801e17"), GOLD))
	review.add_child(HSeparator.new())
	var previous := _specialties(offer.before)
	var proposed := _specialties(offer.after)
	for i in maxi(previous.size(), proposed.size()):
		var old: Dictionary = previous[i] if i < previous.size() else {}
		var new: Dictionary = proposed[i] if i < proposed.size() else {}
		if old.get("learned") and not new.get("learned"):
			_change_row("Lose " + old.name, old.detail, WARNING, _art(i, true))
		elif new.get("learned") and not old.get("learned"):
			_change_row("Gain " + new.name, new.detail, GREEN, _art(i, true))
		elif old.get("learned") and offer.before.technique_rank != offer.after.technique_rank:
			var tint := WARNING if offer.before.technique_rank > offer.after.technique_rank else GREEN
			_change_row(new.name + "   ·   Rank %d → %d" % [offer.before.technique_rank, offer.after.technique_rank], new.detail, tint, _art(i, true))
	for i in offer.before.choices.size():
		var old: Dictionary = offer.before.choices[i]
		var new: Dictionary = offer.after.choices[i]
		if old.rank == new.rank:
			continue
		var title := "%s   ·   Rank %d → %d" % [old.name, old.rank, new.rank]
		var effect: String = new.detail if new.rank else "Lost effect   ·   " + old.detail
		_change_row(title, effect, WARNING if new.rank < old.rank else GREEN, _art(i, false))
	scroll_vertical = 0
